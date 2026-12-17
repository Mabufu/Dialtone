package main

import "errors"

// Windows endpoint scalars are audio-tapered and range from silence (0) to full (1).
type audioOutput interface {
	level() (float32, error)
	setLevel(float32) error
	muted() (bool, error)
	setMuted(bool) error
}

func changeVolume(output audioOutput, action string) error {
	var delta float32
	switch action {
	case "Mute":
		muted, err := output.muted()
		if err != nil {
			return err
		}
		return output.setMuted(!muted)
	case "Volume up":
		delta = 0.02
	case "Volume down":
		delta = -0.02
	default:
		return errors.New("unknown volume action")
	}
	current, err := output.level()
	if err != nil {
		return err
	}
	// Leave mute under the user's explicit control, even at the endpoints.
	return output.setLevel(min(float32(1), max(float32(0), current+delta)))
}
