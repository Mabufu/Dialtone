package main

import (
	"os"
	"testing"
)

func TestWindowsAppIcon(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// The test executable is linked with the same .syso icon as the app.
	img := decodeArt(t, fileIcon(exe))
	_, _, _, corner := img.At(0, 0).RGBA()
	_, _, _, center := img.At(iconSize/2, iconSize/2).RGBA()
	if corner != 0 || center == 0 {
		t.Fatal("expected the embedded rounded Dialtone icon")
	}
}
