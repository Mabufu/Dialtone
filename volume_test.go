package main

import (
	"errors"
	"math"
	"testing"
)

type fakeOutput struct {
	value             float32
	mute              bool
	readErr, writeErr error
	writes            int
}

func (f *fakeOutput) level() (float32, error) { return f.value, f.readErr }
func (f *fakeOutput) muted() (bool, error)    { return f.mute, f.readErr }
func (f *fakeOutput) setLevel(level float32) error {
	f.writes++
	f.value = level
	return f.writeErr
}
func (f *fakeOutput) setMuted(muted bool) error {
	f.writes++
	f.mute = muted
	return f.writeErr
}

func TestWindowsVolumeActions(t *testing.T) {
	for _, tc := range []struct {
		action   string
		from, to float32
	}{
		{"Volume up", 0.4, 0.42}, {"Volume down", 0.4, 0.38},
		{"Volume up", 0.99, 1}, {"Volume down", 0.01, 0},
		{"Volume up", 1, 1}, {"Volume down", 0, 0}, {"Mute", 0.42, 0.42},
	} {
		step := Step{Kind: "media", Value: tc.action}
		if !isOutputVolume(tc.action) || playbackKeys[tc.action] != 0 || step.valid(false) != nil || step.valid(true) != nil {
			t.Fatalf("unexpected route for %s", tc.action)
		}
		for _, muted := range []bool{false, true} {
			output := &fakeOutput{value: tc.from, mute: muted}
			err := changeVolume(output, tc.action)
			if err != nil || output.writes != 1 || math.Abs(float64(output.value-tc.to)) > 0.00001 || output.mute != (muted != (tc.action == "Mute")) {
				t.Errorf("%+v, muted %t: got %+v, %v", tc, muted, output, err)
			}
		}
	}
	for _, name := range []string{"Play / pause", "Next track", "Previous track", "Stop"} {
		if isOutputVolume(name) || playbackKeys[name] == 0 {
			t.Errorf("incorrect playback route for %q", name)
		}
	}
}

func TestVolumeErrors(t *testing.T) {
	failure := errors.New("audio device disconnected")
	for _, action := range []string{"Volume up", "Volume down", "Mute"} {
		output := &fakeOutput{readErr: failure}
		if changeVolume(output, action) != failure || output.writes != 0 {
			t.Fatal("failed read must stop the action", action)
		}
		output = &fakeOutput{writeErr: failure}
		if changeVolume(output, action) != failure || output.writes != 1 {
			t.Fatal("failed write must propagate once", action)
		}
	}
}
