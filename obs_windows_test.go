package main

import (
	"bytes"
	"os"
	"testing"
)

func TestOBSWindowsCredentials(t *testing.T) {
	dir := t.TempDir()
	var first, next obsClient
	first.load(dir)
	login := obsLogin{Port: 4457, Password: "local test password"}
	if err := first.save(login, true); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(first.path)
	if err != nil || len(data) == 0 || bytes.Contains(data, []byte(login.Password)) {
		t.Fatal("invalid encrypted settings")
	}
	next.load(dir)
	if !next.state().Remembered || next.login != login {
		t.Fatal("settings did not round-trip")
	}
	if _, err := next.configure(false, obsLogin{}, false); err != nil {
		t.Fatal(err)
	}
}
