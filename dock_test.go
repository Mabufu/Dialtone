package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func fixture() *Config {
	var buf bytes.Buffer
	jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 64, 64)), nil)
	pages := []Page{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	for n := range pages {
		for range models[0].codes {
			pages[n].Keys = append(pages[n].Keys, Key{Step: Step{"none", ""}, Color: "#ffaaff", Icon: "none", JPEG: buf.Bytes()})
		}
	}
	return &Config{Profiles: []Profile{{Name: "Studio", Pages: pages[:2]}, {Name: "Other", Pages: pages[2:]}}, Active: "a", Brightness: 80, Rotation: 90}
}

type fake struct {
	packets [][]byte
	events  [][]byte
	closed  bool
}

func (d *fake) write(b []byte) error { d.packets = append(d.packets, b); return nil }
func (d *fake) read() ([]byte, error) {
	if len(d.events) == 0 {
		return nil, io.EOF
	}
	b := d.events[0]
	d.events = d.events[1:]
	return b, nil
}
func (d *fake) close() { d.closed = true }

func TestDisplay(t *testing.T) {
	d := &fake{}
	c := fixture()
	s := display{bright: -1}
	k := &c.page("a").Keys[0]
	k.JPEG = bytes.Repeat([]byte{42}, 1025)
	if err := s.sync(d, c); err != nil {
		t.Fatal(err)
	}
	p := d.packets
	for _, b := range p {
		if len(b) != 1025 || b[0] != 0 {
			t.Fatal("HID report framing")
		}
	}
	if string(p[0][:12]) != "\x00CRT\x00\x00LIG\x00\x00P" || string(p[1][6:9]) != "BAT" || binary.BigEndian.Uint32(p[1][9:13]) != 1025 || p[1][13] != 1 {
		t.Fatal("wrong command")
	}
	if !bytes.Equal(p[2][1:], k.JPEG[:1024]) || p[3][1] != 42 || p[3][2] != 0 || string(p[4][6:9]) != "STP" {
		t.Fatal("JPEG chunking")
	}
	s.sync(d, c)
	if len(d.packets) != len(p) {
		t.Fatal("redundant writes")
	}
	c.Brightness = 40
	s.sync(d, c)
	if len(d.packets) != len(p)+1 || d.packets[len(p)][11] != 40 {
		t.Fatal("brightness only")
	}
}
func TestInput(t *testing.T) {
	if matchID("HID#VID_6603&PID_1003&MI_00") != "6603:1003" || matchID("HID#VID_6603&PID_1001") != "" {
		t.Fatal("unexpected device")
	}
	if models[0].decode([]byte{0}) != -1 {
		t.Fatal("short input")
	}
	for i, code := range []byte{1, 2, 3, 4, 5, 6, 37, 48, 49, 80, 53, 81, 144, 51, 145, 96, 52, 97} {
		b := make([]byte, 512)
		b[9] = code
		b[10] = 1
		if models[0].decode(b) != i {
			t.Fatalf("control %d", i)
		}
		if i < 9 || i%3 == 1 {
			for _, state := range []byte{0, 2} {
				b[10] = state
				if models[0].decode(b) != -1 {
					t.Fatal("release")
				}
			}
		} else {
			b[10] = 0
			if models[0].decode(b) != i {
				t.Fatal("rotation")
			}
		}
	}
}
func TestDeviceSession(t *testing.T) {
	c := fixture()
	c.page("a").Keys[0].Step = Step{"next", ""}
	c.page("b").Keys[2].Step = Step{"hotkey", "Ctrl+C"}
	c.page("b").Keys[3].Step = Step{"page", "c"}
	d := &fake{}
	for _, code := range []byte{1, 3, 4} {
		b := make([]byte, 11)
		b[9] = code
		b[10] = 1
		d.events = append(d.events, b)
	}
	a := &app{cfg: c, queue: make(chan actionJob, 3)}
	if err := a.session(d, "6603:1003"); err != io.EOF || !d.closed {
		t.Fatal(err)
	}
	if len(a.queue) != 1 || (<-a.queue).steps[0].Value != "Ctrl+C" || a.cfg.Active != "c" || c.Active != "a" || a.status.Event != 3 {
		t.Fatal("action routing")
	}
	a.status.Paused = true
	a.trigger(0, c)
	if a.cfg.Active != "c" || a.status.Event != 4 {
		t.Fatal("diagnostic mode")
	}
}
func TestConfig(t *testing.T) {
	a := &app{path: filepath.Join(t.TempDir(), "cfg")}
	c := fixture()
	if err := a.save(c, 0); err != nil {
		t.Fatal(err)
	}
	bad := fixture()
	bad.page("a").Keys[5].Step = Step{"page", "missing"}
	if a.save(bad, 1) == nil || a.save(fixture(), 0) == nil {
		t.Fatal("accepted invalid or stale save")
	}
	b, _ := os.ReadFile(a.path)
	var got Config
	if json.Unmarshal(b, &got) != nil || !reflect.DeepEqual(c, &got) {
		t.Fatal("disk config changed")
	}
}
func TestActions(t *testing.T) {
	if keys, e := chord("Win+Shift+S"); e != nil || !reflect.DeepEqual(keys, []uint16{91, 16, 83}) {
		t.Fatal(keys)
	}
	for _, s := range []Step{{"web", "file:///C:/a"}, {"hotkey", "Ctrl+Ctrl+K"}, {"hotkey", "Shift"}, {"open", "invalid"}, {"delay", "10001"}, {"macro", ""}} {
		if s.valid(true) == nil {
			t.Fatal(s)
		}
	}
	for _, s := range []Step{{"web", "https://example.org"}, {"hotkey", "Ctrl+F10"}, {"open", "C:\\My Files\\test.txt"}, {"delay", "200"}, {"media", "Play / pause"}} {
		if e := s.valid(true); e != nil {
			t.Fatal(e)
		}
	}
}
func TestAPIBoundary(t *testing.T) {
	a := &app{}
	h := a.routes("127.0.0.1:5000", "test")
	for i, v := range []struct {
		host, origin, token string
		want                int
	}{
		{"127.0.0.1:5000", "http://127.0.0.1:5000", "test", 200},
		{"127.0.0.1:5000", "http://127.0.0.1:5000", "", 403},
		{"localhost", "http://127.0.0.1:5000", "test", 403},
		{"127.0.0.1:5000", "http://localhost", "test", 403},
	} {
		r := httptest.NewRequest("POST", "/status", strings.NewReader("{}"))
		r.Host = v.host
		r.Header.Set("Origin", v.origin)
		r.Header.Set("X-Dialtone", v.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != v.want {
			t.Fatal(i, w.Code)
		}
	}
}
