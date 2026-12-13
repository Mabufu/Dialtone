package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppearance(t *testing.T) {
	dir := t.TempDir()
	p := new(appearance)
	p.load(dir)
	on, off := true, false
	if s := p.get("n3"); s.Dark || s.White {
		t.Fatalf("expected light theme and black shell, got %+v", s)
	}
	if _, err := p.set("n3", nil, &on); err != nil {
		t.Fatal(err)
	}
	if _, err := p.set("n1", &on, nil); err != nil {
		t.Fatal(err)
	}
	restored := new(appearance)
	restored.load(dir)
	if s := restored.get("n3"); !s.Dark || !s.White {
		t.Fatalf("lost N3 preferences: %+v", s)
	}
	if s := restored.get("n1"); !s.Dark || s.White {
		t.Fatalf("wrong N1 preferences: %+v", s)
	}
	if err := os.Mkdir(restored.path+".new", 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := restored.set("n3", &off, &off); err == nil {
		t.Fatal("expected write error")
	}
	if s := restored.get("n3"); !s.Dark || !s.White {
		t.Fatal("failed save changed preferences")
	}
}

func TestInvalidPreferencesDoNotBlockStartup(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "appearance.json"), []byte(`{"Dark":true,"White":[}`), 0600); err != nil {
		t.Fatal(err)
	}
	a, err := newController(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s := a.appearance.get("n3"); s.Dark || s.White {
		t.Fatal("expected defaults")
	}
}
