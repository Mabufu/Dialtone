package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestIndependentInputCursors(t *testing.T) {
	root, err := newController(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root.status.Paused = true
	c := fixture()
	c.page("a").Keys[9].Step = Step{"hotkey", "Ctrl+C"}
	for _, idx := range []int{9, 9, 11, 10, 12, 17} {
		root.trigger(idx, c)
	}
	if len(root.queue) > 0 {
		t.Fatal("paused actions ran")
	}
	handler := root.routes("localhost", "test")
	for _, tc := range []struct {
		req  string
		want []int
	}{
		{`{"model":"n3","after":0}`, []int{9, 9, 11, 10, 12, 17}},
		{`{"model":"n3","after":3}`, []int{10, 12, 17}},
		{`{"model":"n3","after":5}`, []int{17}},
		{`{"model":"n3","after":6}`, nil},
		{`{"model":"n4","after":0}`, nil},
	} {
		req := httptest.NewRequest("POST", "/status", strings.NewReader(tc.req))
		req.Host = "localhost"
		req.Header.Set("Origin", "http://localhost")
		req.Header.Set("X-Dialtone", "test")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		var st Status
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &st) != nil || !slices.Equal(st.Inputs, tc.want) {
			t.Fatalf("request %s returned %s", tc.req, w.Body)
		}
	}
}
func TestInputBufferWrap(t *testing.T) {
	var h inputHistory
	for n := 1; n <= 300; n++ {
		h.record(n, n%18)
	}
	got := h.since(0, 300)
	if len(got) != len(h.recent) {
		t.Fatal(len(got))
	}
	for i, v := range got {
		if v != (301-len(got)+i)%18 {
			t.Fatal("out of sequence")
		}
	}
	if !slices.Equal(h.since(298, 300), []int{11, 12}) {
		t.Fatal("bad tail")
	}
}
func TestInputNotification(t *testing.T) {
	a := &app{}
	a.status.Paused = true
	done := make(chan struct{})
	go func() { a.waitInput(context.Background(), 0); close(done) }()
	deadline := time.Now().Add(time.Second)
	for {
		a.mu.Lock()
		waiting := a.inputs.changed != nil
		a.mu.Unlock()
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no listener")
		}
		time.Sleep(time.Millisecond)
	}
	a.trigger(11, fixture())
	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("input did not wake listener")
	}
}
