package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func modelLayout(m *model) *Config {
	page := Page{ID: "studio"}
	for i := range m.codes {
		key := Key{Step: Step{"none", ""}, Color: "#abc123", Icon: "none"}
		if o := m.output(i); o != nil {
			buf := new(bytes.Buffer)
			jpeg.Encode(buf, image.NewRGBA(image.Rect(0, 0, o.Width, o.Height)), nil)
			key.JPEG = buf.Bytes()
		}
		page.Keys = append(page.Keys, key)
	}
	return &Config{Model: m.ID, Profiles: []Profile{{Name: m.Name, Pages: []Page{page}}}, Active: page.ID, Brightness: 86, Rotation: m.Rotation}
}
func TestAllDevices(t *testing.T) {
	dir := t.TempDir()
	root, err := newController(dir)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	counts := map[string]int{"n3": 18, "n1": 20, "n4": 28, "n4pro": 28, "m18": 18, "m3": 24, "293": 15, "293v3": 15, "293s": 18, "293sv3": 18, "xl": 38, "mini": 12, "k1pro": 15, "h1pro": 12}
	if len(models) != len(counts) {
		t.Fatal(len(models))
	}
	for _, m := range models {
		t.Run(m.ID, func(t *testing.T) {
			if len(m.codes) != counts[m.ID] || len(m.codes) != len(m.Screens)+len(m.Buttons)+3*len(m.Dials) {
				t.Fatal("control count")
			}
			for _, id := range m.USB {
				path := "HID#VID_" + id[:4] + "&PID_" + id[5:] + "&MI_00"
				if ids[id] || byUSB(matchID(path)) != m {
					t.Fatal("bad USB mapping", id)
				}
				ids[id] = true
			}
			c := modelLayout(m)
			if err := root.editor(m.ID).save(c, 0); err != nil {
				t.Fatal(err)
			}
			if m.ID != "n3" && root.save(c, root.status.Revision) == nil {
				t.Fatal("allowed cross-device write")
			}
			d := &fake{}
			for i, code := range m.codes {
				event := make([]byte, 11)
				event[9] = code
				event[10] = 1
				if (m.ID == "n4" || m.ID == "n4pro") && (code == 0x38 || code == 0x39) {
					event[10] = 0
				}
				if m.decode(event) != i {
					t.Fatal("input map", i)
				}
				d.events = append(d.events, event)
			}
			root.session(d, m.USB[0])
			if root.editor(m.ID).status.Event != len(m.codes) {
				t.Fatal("input not routed")
			}
			slots := map[int]bool{}
			for _, b := range d.packets {
				if len(b) != m.packet+1 || b[0] != m.report {
					t.Fatal("wrong HID report length or ID")
				}
				if string(b[6:9]) == "BAT" {
					slots[int(b[13])] = true
				}
			}
			for i := range m.codes {
				if o := m.output(i); o != nil {
					if !slots[o.Slot] {
						t.Fatal("missing or duplicate output", o.Slot)
					}
					delete(slots, o.Slot)
				}
			}
			if len(slots) > 0 {
				t.Fatal("unexpected image sent")
			}
		})
	}
	restored, err := newController(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range models {
		target := restored.editor(m.ID)
		if target.cfg.Model != m.ID || target.cfg.Profiles[0].Name != m.Name {
			t.Fatal("wrong restored profile")
		}
	}
	if filepath.Base(restored.path) != "layout.json" {
		t.Fatal("N3 compatibility")
	}
}
func TestModelSpecificReports(t *testing.T) {
	for _, v := range []struct {
		id          string
		code, state byte
		index       int
	}{
		{"n4", 0x38, 0, 14}, {"n4pro", 0x39, 0, 15}, {"n4pro", 0x38, 1, -1}, {"n4", 0x37, 1, 17},
		{"n1", 0x23, 1, 18}, {"n1", 0x33, 0, 19}, {"xl", 0x26, 1, 37}, {"mini", 0x24, 1, 6},
		{"m3", 0x37, 1, 16}, {"m18", 0x25, 1, 15}, {"k1pro", 0x25, 1, 7}, {"293sv3", 13, 1, 0},
	} {
		b := make([]byte, 11)
		b[9] = v.code
		b[10] = v.state
		if i := byName(v.id).decode(b); i != v.index {
			t.Fatalf("%s %x: %d, expected %d", v.id, v.code, i, v.index)
		}
	}
	if byName("293").packet != 512 || byName("293s").packet != 512 || byName("k1pro").report != 4 {
		t.Fatal("protocol variant")
	}
	for id, slot := range map[string]int{"xl": 25, "293": 11, "293s": 13, "m18": 11, "n4": 11, "k1pro": 5, "mini": 1} {
		if byName(id).Screens[0].Slot != slot {
			t.Fatal(id)
		}
	}
}
func TestAutoDetectAndDraft(t *testing.T) {
	a, _ := newController(t.TempDir())
	a.connection(true, "5548:1031", "")
	h := a.routes("localhost", "test")
	for _, tc := range []struct {
		request, model string
		online         bool
	}{
		{"{}", "xl", true}, {`{"model":"n3"}`, "n3", false},
	} {
		r := httptest.NewRequest("POST", "/state", strings.NewReader(tc.request))
		r.Host = "localhost"
		r.Header.Set("Origin", "http://localhost")
		r.Header.Set("X-Dialtone", "test")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var st struct {
			Model  model
			Status Status
		}
		if json.Unmarshal(w.Body.Bytes(), &st) != nil || st.Model.ID != tc.model || st.Status.Online != tc.online || st.Status.Attached != "xl" {
			t.Fatal("incorrect model selection")
		}
	}
}
