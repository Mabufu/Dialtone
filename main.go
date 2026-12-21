package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

//go:embed ui/*
var assets embed.FS

type Status struct {
	OBS                                       obsStatus
	Inputs                                    []int `json:"Inputs,omitempty"`
	Online, Paused                            bool
	Device, Detail, Active, Message, Attached string
	Revision, Event, Input, Alert             int
}
type app struct {
	obs        obsClient
	appearance appearance
	peers      map[string]*app
	modelID    string
	mu         sync.Mutex
	cfg        *Config // immutable after validation
	status     Status
	inputs     inputHistory
	path       string
	queue      chan actionJob
	stop, done chan struct{}
}

func (a *app) editor(id string) *app {
	if id == "" || id == "n3" {
		return a
	}
	return a.peers[id]
}
func newController(dir string) (*app, error) {
	a := &app{peers: make(map[string]*app), stop: make(chan struct{}), done: make(chan struct{}), queue: make(chan actionJob, 32)}
	a.appearance.load(dir)
	a.obs.load(dir)
	for _, m := range models {
		target := a
		file := "layout.json"
		if m.ID != "n3" {
			target = &app{queue: a.queue}
			a.peers[m.ID] = target
			file = "layout-" + m.ID + ".json"
		}
		target.modelID = m.ID
		target.path = filepath.Join(dir, file)
		data, e := os.ReadFile(target.path)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return nil, e
		}
		if json.Unmarshal(data, &target.cfg) != nil || target.cfg == nil || byName(target.cfg.Model) != m || target.cfg.validate() != nil {
			return nil, fmt.Errorf("Cannot load %s. Move the damaged file aside to start fresh.", target.path)
		}
	}
	return a, nil
}
func (a *app) connection(ok bool, id, msg string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.status.Online = ok
	a.status.Device = id
	a.status.Detail = msg
}
func (a *app) snapshot() *Config { a.mu.Lock(); defer a.mu.Unlock(); return a.cfg }
func (a *app) notice(msg string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.status.Alert++
	a.status.Message = msg
}

// Pausing covers every model. The editor may show a different layout from the
// connected dock, which must stop as well.
func (a *app) pause(paused bool) {
	set := func(editor *app) {
		editor.mu.Lock()
		defer editor.mu.Unlock()
		editor.status.Paused = paused
	}
	set(a)
	for _, peer := range a.peers {
		set(peer)
	}
}
func (a *app) save(c *Config, rev int) error {
	if err := c.validate(); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if byName(c.Model) != byName(a.modelID) {
		return fmt.Errorf("layout belongs to another model")
	}
	if a.status.Revision != rev {
		return fmt.Errorf("another editor saved changes. Reload before editing again")
	}
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if len(data) > 16<<20 {
		return fmt.Errorf("layout exceeds 16 MB")
	}
	if err = os.WriteFile(a.path+".new", data, 0600); err != nil {
		return err
	}
	if err = os.Rename(a.path+".new", a.path); err != nil {
		return err
	}
	a.cfg = c
	a.status.Revision++
	return nil
}
func (a *app) routes(host, token string) http.Handler {
	files, _ := fs.Sub(assets, "ui")
	static := http.FileServer(http.FS(files))
	// Supply the theme before first paint, including on model switches.
	index, _ := fs.ReadFile(files, "index.html")
	darkIndex := bytes.Replace(index, []byte("<html "), []byte(`<html data-theme="dark" `), 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != host {
			http.Error(w, "Invalid host", 403)
			return
		}
		if r.Method == "GET" {
			if r.URL.Path == "/" {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				if a.appearance.get("").Dark {
					w.Write(darkIndex)
				} else {
					w.Write(index)
				}
				return
			}
			switch filepath.Ext(r.URL.Path) {
			case ".js":
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			case ".css":
				w.Header().Set("Content-Type", "text/css; charset=utf-8")
			case ".svg":
				w.Header().Set("Content-Type", "image/svg+xml")
			}
			static.ServeHTTP(w, r)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != "http://"+host || r.Header.Get("X-Dialtone") != token {
			http.Error(w, "Reopen Dialtone from the tray.", 403)
			return
		}
		var req struct {
			Config      *Config
			Revision    int
			Key         Key
			Paused      bool
			Path        string
			Model       string
			Enabled     *bool
			Dark, White *bool
			After       *int
			Wait        bool
			Login       obsLogin
			Remember    bool
			List, Scene string
		}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 17<<20)).Decode(&req)
		if err != nil {
			http.Error(w, "Invalid data or layout too large", 400)
			return
		}
		if r.URL.Path == "/status" && req.After != nil && req.Wait {
			if editor := a.editor(req.Model); editor != nil {
				editor.waitInput(r.Context(), *req.After)
				if r.Context().Err() != nil {
					return
				}
			}
		}
		a.mu.Lock()
		connection := a.status
		a.mu.Unlock()
		if m := byUSB(connection.Device); m != nil && connection.Online {
			connection.Attached = m.ID
			if req.Model == "" {
				req.Model = m.ID
			}
		}
		target := a.editor(req.Model)
		if target == nil {
			http.Error(w, "Unknown model", 400)
			return
		}
		var result any = true
		switch r.URL.Path {
		case "/state", "/status":
			target.mu.Lock()
			st := target.status
			st.OBS = a.obs.state()
			if r.URL.Path == "/status" && req.After != nil {
				st.Inputs = target.inputs.since(*req.After, st.Event)
			}
			st.Attached = connection.Attached
			st.Online = connection.Online && connection.Attached == target.modelID
			st.Device, st.Detail = connection.Device, connection.Detail
			if connection.Online && !st.Online {
				st.Detail = "Editing offline. Connected device: " + byName(connection.Attached).Name
			}
			if target.cfg != nil {
				st.Active = target.cfg.Active
			}
			result = st
			if r.URL.Path == "/state" {
				result = map[string]any{"config": target.cfg, "status": st, "model": byName(target.modelID), "models": models, "appearance": a.appearance.get(target.modelID)}
			}
			target.mu.Unlock()
		case "/obs/connect":
			if req.Enabled == nil {
				err = fmt.Errorf("choose Connect or Disconnect")
			} else {
				result, err = a.obs.configure(*req.Enabled, req.Login, req.Remember)
			}
		case "/obs/list":
			result, err = a.obs.choices(req.List, req.Scene)
		case "/appearance":
			result, err = a.appearance.set(target.modelID, req.Dark, req.White)
		case "/startup":
			result, err = startup(req.Enabled)
		case "/save":
			if req.Config == nil {
				err = fmt.Errorf("missing layout")
			} else {
				err = target.save(req.Config, req.Revision)
			}
		case "/test":
			c := target.snapshot()
			if c == nil || req.Key.Kind == "page" || req.Key.Kind == "next" || req.Key.Kind == "prev" {
				err = fmt.Errorf("save the layout first")
			} else {
				err = target.run(req.Key, c)
			}
		case "/pause":
			a.pause(req.Paused)
		case "/icon":
			if err = (Step{Kind: "open", Value: req.Path}).valid(false); err == nil {
				result = fileIcon(req.Path)
			}
		case "/browse":
			result, err = browse()
		case "/quit":
			go func() { time.Sleep(200 * time.Millisecond); quit() }()
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
}
func start() error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "Dialtone")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	a, err := newController(dir)
	if err != nil {
		return err
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	var secret [24]byte
	rand.Read(secret[:])
	token := hex.EncodeToString(secret[:])
	host := l.Addr().String()
	srv := http.Server{Handler: a.routes(host, token), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	go srv.Serve(l)
	started := false
	err = tray("http://"+host+"/#"+token, func() {
		started = true
		go a.watch()
		go a.worker()
		go a.obs.monitor(a.stop)
	})
	srv.Close()
	if !started {
		return err
	}
	close(a.stop)
	select {
	case <-a.done:
	case <-time.After(2 * time.Second):
	}
	return err
}
func main() {
	if err := start(); err != nil {
		fatal(err.Error())
	}
}
