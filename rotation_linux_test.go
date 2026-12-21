package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Optional Playwright fixture. Only compiled into the Linux test executable.
// Each stdin line is a USB control byte in hexadecimal, or "connect" and a
// USB ID. No OS actions run.
func TestRotaryEditor(t *testing.T) {
	id := os.Getenv("DIALTONE_TEST_MODEL")
	if id == "" {
		t.Skip("started by tests/rotation.py")
	}
	m := byName(id)
	if m == nil {
		t.Fatal(id)
	}
	root, err := newController(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := root.editor(id)
	root.pause(true)
	if os.Getenv("DIALTONE_TEST_OFFLINE") == "" {
		root.connection(true, m.USB[0], "")
	}
	go root.obs.monitor(root.stop)
	go root.worker()
	defer close(root.stop)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	host := l.Addr().String()
	srv := http.Server{Handler: root.routes(host, "test")}
	go srv.Serve(l)
	defer srv.Close()
	fmt.Printf("http://%s/#test\n", host)
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		if device, ok := strings.CutPrefix(s.Text(), "connect "); ok {
			root.connection(true, device, "")
			continue
		}
		v, err := strconv.ParseUint(s.Text(), 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		payload := make([]byte, 512)
		payload[9] = byte(v)
		payload[10] = 1
		i := m.decode(payload)
		if i < 0 {
			t.Fatal("unmapped control")
		}
		c := a.snapshot()
		if c == nil {
			t.Fatal("no active page")
		}
		a.trigger(i, c)
	}
}
