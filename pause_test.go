package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPauseCoversConnectedDock(t *testing.T) {
	a, err := newController(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.connection(true, "6603:1003", "")
	h := a.routes("127.0.0.1:5000", "test")
	c := fixture()
	c.page("a").Keys[0].Step = Step{"hotkey", "Ctrl+C"}
	a.cfg = c
	// The editor shows an N4 layout while an N3 is connected.
	for i, body := range []string{`{"model":"n4","paused":true}`, `{"model":"n4","paused":false}`} {
		r := httptest.NewRequest("POST", "/pause", strings.NewReader(body))
		r.Host = "127.0.0.1:5000"
		r.Header.Set("Origin", "http://127.0.0.1:5000")
		r.Header.Set("X-Dialtone", "test")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal(w.Body)
		}
		a.trigger(0, c)
		if len(a.queue) != i {
			t.Fatalf("%s queued %d actions", body, len(a.queue))
		}
		for id, peer := range a.peers {
			if peer.status.Paused != a.status.Paused {
				t.Fatal("pause differs on", id)
			}
		}
	}
}

func TestWorkingFolder(t *testing.T) {
	for path, want := range map[string]string{
		`C:\Games\FFXI\launcher.exe`: `C:\Games\FFXI\`,
		`C:/Games/launcher.exe`:      `C:/Games/`,
		`C:\app.exe`:                 `C:\`,
		`C:\Links\Game.LNK`:          "",
	} {
		if got := workingFolder(path); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
}
