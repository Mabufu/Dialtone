package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// The editor runs on a new port each time. Keep preferences with the Windows
// user, separate from layouts so a cosmetic change never sends a USB update.
type appearance struct {
	mu    sync.Mutex
	path  string
	Dark  bool
	White map[string]bool
}

func (p *appearance) load(dir string) {
	p.path = filepath.Join(dir, "appearance.json")
	var saved appearance
	if data, err := os.ReadFile(p.path); err == nil && json.Unmarshal(data, &saved) == nil {
		p.Dark, p.White = saved.Dark, saved.White
	}
	if p.White == nil {
		p.White = make(map[string]bool)
	}
}

type editorStyle struct {
	Dark  bool `json:"dark"`
	White bool `json:"white"`
}

func (p *appearance) get(id string) editorStyle {
	p.mu.Lock()
	defer p.mu.Unlock()
	return editorStyle{p.Dark, p.White[id]}
}

// Update only the requested preference, preserving changes from other tabs.
func (p *appearance) set(id string, dark, white *bool) (editorStyle, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if dark == nil && white == nil {
		return editorStyle{}, fmt.Errorf("missing appearance setting")
	}
	old := editorStyle{p.Dark, p.White[id]}
	if dark != nil {
		p.Dark = *dark
	}
	if white != nil {
		p.White[id] = *white
	}
	data, err := json.Marshal(p)
	tmp := p.path + ".new"
	if err == nil {
		err = os.WriteFile(tmp, data, 0600)
	}
	if err == nil {
		err = os.Rename(tmp, p.path)
	}
	if err != nil {
		p.Dark, p.White[id] = old.Dark, old.White
		return old, fmt.Errorf("could not save appearance preferences: %w", err)
	}
	return editorStyle{p.Dark, p.White[id]}, nil
}
