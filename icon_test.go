package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"net/http/httptest"
	"strings"
	"testing"
)

func decodeArt(t *testing.T, data string) image.Image {
	t.Helper()
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(data, prefix) {
		t.Fatal("missing PNG icon")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(data, prefix))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil || img.Bounds() != image.Rect(0, 0, iconSize, iconSize) {
		t.Fatal("bad PNG", err)
	}
	return img
}

func TestIconTransparency(t *testing.T) {
	black := make([]byte, iconSize*iconSize*4)
	white := bytes.Repeat([]byte{255}, len(black))
	if iconPNG(black, white) != "" {
		t.Fatal("empty icon must use the fallback")
	}
	copy(black, []byte{17, 101, 255, 0, 0, 0, 128, 0})
	copy(white, []byte{17, 101, 255, 255, 127, 127, 255, 255})
	img := decodeArt(t, iconPNG(black, white))
	for i, want := range []color.NRGBA{{255, 101, 17, 255}, {255, 0, 0, 128}, {0, 0, 0, 0}} {
		got := color.NRGBAModel.Convert(img.At(i, 0))
		if got != want {
			t.Fatalf("pixel %d: got %v, want %v", i, got, want)
		}
	}
}

func TestIconEndpoint(t *testing.T) {
	h := (&app{}).routes("localhost", "secret")
	for _, test := range []struct {
		token, body string
		code        int
	}{
		{"", `{"path":"C:/Example.exe"}`, 403},
		{"secret", `{"path":"https://example.org/app.exe"}`, 400},
		{"secret", `{"path":"//host/share/app.exe"}`, 400},
		{"secret", `{"path":"C:/DialtoneTestMissing/App.exe"}`, 200},
	} {
		r := httptest.NewRequest("POST", "/icon", strings.NewReader(test.body))
		r.Host = "localhost"
		r.Header.Set("Origin", "http://localhost")
		r.Header.Set("X-Dialtone", test.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != test.code {
			t.Fatal(w.Code, test.code)
		}
		if w.Code == 200 && strings.TrimSpace(w.Body.String()) != `""` {
			t.Fatal("unexpected icon")
		}
	}
}
