package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOBSActions(t *testing.T) {
	for _, value := range []string{
		`{"op":"StartStream"}`, `{"op":"SetCurrentProgramScene","scene":"My scene"}`,
		`{"op":"ToggleInputMute","input":"Mic/Aux"}`, `{"op":"ShowSource","scene":"A","source":"Camera"}`,
		`{"op":"AdjustVolume","input":"Game","db":-2}`, `{"op":"SaveReplayBuffer"}`,
		`{"op":"SetCurrentSceneTransition","transition":"Cut"}`, `{"op":"ToggleStudioMode"}`,
	} {
		for _, macro := range []bool{true, false} {
			if err := (Step{"obs", value}).valid(macro); err != nil {
				t.Errorf("%s: %v", value, err)
			}
		}
	}
	for _, value := range []string{
		"bad json", `{}`, `{"op":"CallVendorRequest"}`, `{"op":"SetCurrentProgramScene","scene":" "}`,
		`{"op":"AdjustVolume","input":"Game","db":0}`, `{"op":"AdjustVolume","input":"Game","db":21}`,
		`{"op":"AdjustVolume","input":"Game","db":-21}`, `{"op":"AdjustVolume","db":1}`,
		`{"op":"ToggleSource","scene":"a"}`, `{"op":"ToggleSource","source":"b"}`,
		`{"op":"SetCurrentSceneTransition"}`,
	} {
		if err := (Step{"obs", value}).valid(true); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
}

func TestOBSSettings(t *testing.T) {
	dir := t.TempDir()
	var c obsClient
	c.load(dir)
	if s := c.state(); s.Enabled || s.Connected || s.Remembered || s.Port != 4455 {
		t.Fatal(s)
	}
	if err := c.perform(`{"op":"StartStream"}`); err != errOBSOffline {
		t.Fatal(err)
	}
	for _, port := range []int{-1, 0, 65536} {
		if _, err := openOBS(port, ""); err == nil {
			t.Fatal(port)
		}
	}
	path := filepath.Join(dir, "obs.dat")
	if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	c.load(dir)
	if st := c.state(); st.Enabled || st.Problem == "" {
		t.Fatal(st)
	}
	if _, err := c.configure(false, obsLogin{}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
