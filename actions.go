package main

import (
	"bytes"
	"errors"
	"fmt"
	"image/jpeg"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// One worker serializes input injection across all model editors. Report
// failures to the model that submitted the action, even after a USB swap.
type actionJob struct {
	owner *app
	steps []Step
}
type Step struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}
type Key struct {
	Step
	Steps   []Step `json:"steps,omitempty"`
	Label   string `json:"label"`
	Color   string `json:"color"`
	Icon    string `json:"icon"`
	AppIcon *bool  `json:"appIcon,omitempty"`
	Art     string `json:"art,omitempty"`
	JPEG    []byte `json:"jpeg,omitempty"`
}
type Page struct {
	ID   string `json:"id"`
	Keys []Key  `json:"keys"`
}
type Profile struct {
	Name  string `json:"name"`
	Pages []Page `json:"pages"`
}
type Config struct {
	Model      string    `json:"model,omitempty"`
	Legacy     bool      `json:"legacy,omitempty"`
	AutoFormat bool      `json:"autoFormat,omitempty"` // display format guessed without a dock
	Profiles   []Profile `json:"profiles"`
	Active     string    `json:"active"`
	Brightness int       `json:"brightness"`
	Rotation   int       `json:"rotation"`
}

func (c *Config) page(id string) *Page {
	for _, p := range c.Profiles {
		for i := range p.Pages {
			if p.Pages[i].ID == id {
				return &p.Pages[i]
			}
		}
	}
	return nil
}

var playbackKeys = map[string]uint16{"Play / pause": 0xb3, "Next track": 0xb0, "Previous track": 0xb1, "Stop": 0xb2}

func isOutputVolume(value string) bool {
	return value == "Volume up" || value == "Volume down" || value == "Mute"
}

var vk = map[string]uint16{"Ctrl": 17, "Alt": 18, "Shift": 16, "Win": 91, "Enter": 13, "Esc": 27, "Space": 32, "Tab": 9, "Backspace": 8, "Delete": 46, "Insert": 45, "Home": 36, "End": 35, "PageUp": 33, "PageDown": 34, "Left": 37, "Up": 38, "Right": 39, "Down": 40, "PrintScreen": 44, "Minus": 189, "Equal": 187, "Comma": 188, "Period": 190, "Slash": 191, "Semicolon": 186, "Quote": 222, "BracketLeft": 219, "BracketRight": 221, "Backslash": 220, "Backquote": 192}

func chord(v string) ([]uint16, error) {
	parts := strings.Split(v, "+")
	var keys []uint16
	seen := map[uint16]bool{}
	for i, s := range parts {
		s = strings.TrimSpace(s)
		k := vk[s]
		if len(s) == 1 && (s[0] >= 'A' && s[0] <= 'Z' || s[0] >= '0' && s[0] <= '9') {
			k = uint16(s[0])
		}
		if strings.HasPrefix(s, "F") && len(s) > 1 {
			if n, err := strconv.Atoi(s[1:]); err == nil && n >= 1 && n <= 24 {
				k = uint16(n + 111)
			}
		}
		modifier := k == 17 || k == 18 || k == 16 || k == 91
		if k == 0 || seen[k] || modifier != (i < len(parts)-1) {
			return nil, errors.New("record a shortcut with one main key")
		}
		keys = append(keys, k)
		seen[k] = true
	}
	return keys, nil
}

// Start apps in their own folder, as Explorer does. Shortcuts keep the
// "Start in" folder saved inside them.
func workingFolder(path string) string {
	if strings.HasSuffix(strings.ToLower(path), ".lnk") {
		return ""
	}
	i := strings.LastIndexAny(path, `\/`)
	if i < 0 {
		return ""
	}
	return path[:i+1]
}
func (s Step) valid(macro bool) error {
	if len(s.Value) > 4096 || strings.ContainsRune(s.Value, 0) {
		return errors.New("invalid action value")
	}
	switch s.Kind {
	case "obs":
		_, err := parseOBS(s.Value)
		return err
	case "media":
		if isOutputVolume(s.Value) || playbackKeys[s.Value] != 0 {
			return nil
		}
	case "hotkey":
		_, err := chord(s.Value)
		return err
	case "web":
		u, err := url.Parse(s.Value)
		if err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" {
			return nil
		}
		return errors.New("enter a full http or https address")
	case "open":
		if len(s.Value) > 2 && s.Value[1] == ':' && (s.Value[2] == '\\' || s.Value[2] == '/') && !strings.Contains(s.Value[2:], ":") {
			return nil
		}
		return errors.New("choose a local app, file or folder")
	case "text":
		if s.Value != "" {
			return nil
		}
	case "delay":
		if n, err := strconv.Atoi(s.Value); macro && err == nil && n >= 0 && n <= 10000 {
			return nil
		}
	case "none", "page", "next", "prev", "macro":
		if !macro {
			return nil
		}
	}
	return fmt.Errorf("check the %s action", s.Kind)
}
func (k *Key) valid(c *Config) error {
	if err := k.Step.valid(false); err != nil {
		return err
	}
	if k.Kind == "page" && c.page(k.Value) == nil {
		return errors.New("choose a destination page")
	}
	if k.Kind == "macro" {
		if len(k.Steps) < 1 || len(k.Steps) > 24 {
			return errors.New("use 1 to 24 steps")
		}
		for i, s := range k.Steps {
			if err := s.valid(true); err != nil {
				return fmt.Errorf("step %d: %w", i+1, err)
			}
		}
	}
	return nil
}

var idPattern = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")
var colorPattern = regexp.MustCompile("^#[A-Fa-f0-9]{6}$")

func (c *Config) validate() error {
	if c.Brightness < 1 || c.Brightness > 100 || c.Rotation%90 != 0 || c.Rotation < 0 || c.Rotation > 270 {
		return errors.New("invalid display settings")
	}
	m := byName(c.Model)
	if m == nil {
		return errors.New("unknown dock model")
	}
	seen := map[string]bool{}
	for _, profile := range c.Profiles {
		if strings.TrimSpace(profile.Name) == "" || len(profile.Pages) == 0 {
			return errors.New("each profile needs a name and a page")
		}
		for n, p := range profile.Pages {
			if seen[p.ID] || !idPattern.MatchString(p.ID) || len(p.Keys) != len(m.codes) {
				return errors.New("invalid page")
			}
			seen[p.ID] = true
			for i, k := range p.Keys {
				if err := k.valid(c); err != nil {
					return fmt.Errorf("%s, page %d, control %d: %w", profile.Name, n+1, i+1, err)
				}
				if !colorPattern.MatchString(k.Color) || !idPattern.MatchString(k.Icon) || len(k.Label) > 128 || len(k.Art) > 150000 || k.Art != "" && !strings.HasPrefix(k.Art, "data:image/png;base64,") {
					return errors.New("invalid key design")
				}
				if m.output(i) != nil {
					width, height := m.dimensions(i, c.Legacy)
					cfg, e := jpeg.DecodeConfig(bytes.NewReader(k.JPEG))
					if e != nil || cfg.Width != width || cfg.Height != height || len(k.JPEG) > 10240 {
						return errors.New("invalid LCD image")
					}
					if _, e = jpeg.Decode(bytes.NewReader(k.JPEG)); e != nil {
						return e
					}
				}
			}
		}
	}
	if !seen[c.Active] {
		return errors.New("select a page")
	}
	return nil
}
func (a *app) trigger(i int, c *Config) {
	a.mu.Lock()
	a.status.Input = i
	a.status.Event++
	a.inputs.record(a.status.Event, i)
	paused := a.status.Paused
	a.mu.Unlock()
	if paused {
		return
	}
	if err := a.run(c.page(c.Active).Keys[i], c); err != nil {
		a.notice(err.Error())
	}
}
func (a *app) run(k Key, c *Config) error {
	if err := k.valid(c); err != nil {
		return err
	}
	switch k.Kind {
	case "none":
		return nil
	case "page", "next", "prev":
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.cfg != c {
			return errors.New("layout changed, try again")
		}
		nc := *c
		if k.Kind == "page" {
			nc.Active = k.Value
		} else {
			for _, p := range c.Profiles {
				for n, pg := range p.Pages {
					if pg.ID == c.Active {
						delta := 1
						if k.Kind == "prev" {
							delta = -1
						}
						nc.Active = p.Pages[(n+delta+len(p.Pages))%len(p.Pages)].ID
					}
				}
			}
		}
		a.cfg = &nc
		return nil
	}
	steps := []Step{k.Step}
	if k.Kind == "macro" {
		steps = k.Steps
	}
	select {
	case a.queue <- actionJob{a, steps}:
		return nil
	default:
		return errors.New("action queue full")
	}
}
func (a *app) worker() {
	for {
		select {
		case <-a.stop:
			return
		case job := <-a.queue:
			for _, s := range job.steps {
				if s.Kind == "delay" {
					ms, _ := strconv.Atoi(s.Value)
					select {
					case <-a.stop:
						return
					case <-time.After(time.Duration(ms) * time.Millisecond):
					}
				} else if s.Kind == "obs" {
					if err := a.obs.perform(s.Value); err != nil {
						job.owner.notice(err.Error())
						break
					}
				} else if err := perform(s); err != nil {
					job.owner.notice(err.Error())
					break
				}
			}
		}
	}
}
