package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

type obsStatus struct {
	Port                                    int
	Enabled, Connected, Remembered          bool
	Scene, Problem                          string
	Live, Recording, Paused, Replay, Studio bool
}

type obsLogin struct {
	Port     int
	Password string
}

type obsClient struct {
	mu      sync.Mutex
	session *obsSession
	login   obsLogin
	path    string
	status  atomic.Pointer[obsStatus]
}

func (c *obsClient) state() obsStatus {
	if p := c.status.Load(); p != nil {
		return *p
	}
	return obsStatus{Port: 4455}
}

func (c *obsClient) load(dir string) {
	c.path = filepath.Join(dir, "obs.dat")
	data, err := os.ReadFile(c.path)
	if os.IsNotExist(err) {
		return
	}
	status := obsStatus{Port: 4455, Remembered: true}
	var login obsLogin
	if err == nil {
		data, err = unsealOBS(data)
	}
	if err != nil || json.Unmarshal(data, &login) != nil || login.Port < 1 || login.Port > 65535 {
		status.Problem = "Saved OBS settings unavailable. Reconnect or forget this connection."
	} else {
		status.Port = login.Port
		status.Enabled = true
		c.login = login
	}
	c.status.Store(&status)
}

func (c *obsClient) save(login obsLogin, remember bool) error {
	if !remember {
		if err := os.Remove(c.path); err != nil && !os.IsNotExist(err) {
			return errors.New("could not forget saved OBS settings")
		}
		return nil
	}
	data, err := json.Marshal(login)
	if err != nil {
		return err
	}
	encrypted, err := sealOBS(data)
	if err != nil {
		return errors.New("Windows could not protect the OBS password. Try a session-only connection")
	}
	if err = os.WriteFile(c.path+".new", encrypted, 0600); err == nil {
		err = os.Rename(c.path+".new", c.path)
	}
	if err != nil {
		return errors.New("could not save OBS settings")
	}
	return nil
}

func (c *obsClient) configure(enable bool, login obsLogin, remember bool) (obsStatus, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var conn *obsSession
	var err error
	if enable {
		conn, err = openOBS(login.Port, login.Password)
		if err != nil {
			return c.state(), err
		}
	} else {
		login = obsLogin{Port: 4455}
		remember = false
	}
	if err = c.save(login, remember); err != nil {
		conn.close()
		return c.state(), err
	}
	c.session.close()
	c.session = conn
	c.login = login
	st := obsStatus{Port: login.Port, Enabled: enable, Connected: enable, Remembered: remember}
	c.status.Store(&st)
	return st, nil
}

// Refresh independently of the editor. A physical control still works when
// the browser is closed, and launching OBS after Dialtone is supported.
func (c *obsClient) monitor(stop <-chan struct{}) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		c.refresh()
		select {
		case <-stop:
			c.mu.Lock()
			c.session.close()
			c.mu.Unlock()
			return
		case <-ticker.C:
		}
	}
}

func (c *obsClient) refresh() {
	c.mu.Lock()
	defer c.mu.Unlock()
	prev := c.state()
	if !prev.Enabled {
		return
	}
	st := obsStatus{Enabled: true, Port: prev.Port, Remembered: prev.Remembered}
	if c.session == nil || c.session.conn == nil {
		var err error
		c.session, err = openOBS(c.login.Port, c.login.Password)
		if err != nil {
			st.Problem = err.Error()
			c.status.Store(&st)
			return
		}
	}
	s := c.session
	var scene struct{ SceneName, CurrentProgramSceneName string }
	var live, record, replay struct{ OutputActive, OutputPaused bool }
	var studio struct{ StudioModeEnabled bool }
	// Some OBS setups have no replay buffer. An unavailable status query
	// should not disable unrelated controls on a healthy connection.
	if err := s.call("GetCurrentProgramScene", nil, &scene); err == nil {
		st.Scene = scene.SceneName
		if st.Scene == "" {
			st.Scene = scene.CurrentProgramSceneName
		}
	}
	s.call("GetStreamStatus", nil, &live)
	s.call("GetRecordStatus", nil, &record)
	s.call("GetReplayBufferStatus", nil, &replay)
	s.call("GetStudioModeEnabled", nil, &studio)
	st.Connected = s.conn != nil
	if st.Connected {
		st.Live = live.OutputActive
		st.Recording, st.Paused = record.OutputActive, record.OutputPaused
		st.Replay, st.Studio = replay.OutputActive, studio.StudioModeEnabled
	} else {
		st.Problem = "Lost connection to OBS. Reconnecting…"
		st.Scene = ""
	}
	c.status.Store(&st)
}
