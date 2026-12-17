package main

import (
	"math"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// Exercise the native call layout without changing the tester's sound settings.
// Slots are the IAudioEndpointVolume indices from endpointvolume.h.
func TestEndpointVolumeCalls(t *testing.T) {
	var methods [21]uintptr
	volume := float32(0.5)
	var muted int32
	methods[9] = syscall.NewCallback(func(_ uintptr, out *float32) uintptr {
		*out = volume
		return 0
	})
	// On x64 SyscallN duplicates the float bits in the integer argument register.
	methods[7] = syscall.NewCallback(func(_ uintptr, scalar, context uintptr) uintptr {
		if context != 0 {
			return 0x80070057
		}
		volume = math.Float32frombits(uint32(scalar))
		return 0
	})
	methods[15] = syscall.NewCallback(func(_ uintptr, out *int32) uintptr {
		*out = muted
		return 0
	})
	methods[14] = syscall.NewCallback(func(_ uintptr, value, context uintptr) uintptr {
		if context != 0 || value > 1 {
			return 0x80070057
		}
		muted = int32(value)
		return 0
	})
	// Use a pointer to the mock vtable as the first field of a COM object.
	table := &methods
	output := (*endpointVolume)(unsafe.Pointer(&table))
	for _, want := range []struct {
		action string
		level  float32
		muted  int32
	}{
		{"Volume down", 0.48, 0},
		{"Mute", 0.48, 1},
		{"Volume up", 0.50, 1},
		{"Mute", 0.50, 0},
	} {
		if err := changeVolume(output, want.action); err != nil {
			t.Fatal(err)
		}
		if volume != want.level || muted != want.muted {
			t.Fatalf("%s: level %v, mute %d", want.action, volume, muted)
		}
	}
	methods[7] = syscall.NewCallback(func(_, _, _ uintptr) uintptr { return 0x88890004 })
	if err := changeVolume(output, "Volume down"); err == nil || !strings.Contains(err.Error(), "0x88890004") {
		t.Fatalf("expected device invalidated error, got %v", err)
	}
}
