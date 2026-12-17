package main

import (
	"fmt"
	"math"
	"runtime"
	"syscall"
	"unsafe"
)

// Core Audio uses the default playback device, independent of keyboard focus.
var (
	clsidDeviceEnumerator = syscall.GUID{Data1: 0xbcde0395, Data2: 0xe52f, Data3: 0x467c, Data4: [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
	iidDeviceEnumerator   = syscall.GUID{Data1: 0xa95664d2, Data2: 0x9614, Data3: 0x4f35, Data4: [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
	iidEndpointVolume     = syscall.GUID{Data1: 0x5cdf2c82, Data2: 0x841e, Data3: 0x4546, Data4: [8]byte{0x97, 0x22, 0x0c, 0xf7, 0x40, 0x78, 0x22, 0x9a}}
)

// The leading vtable entries follow mmdeviceapi.h and endpointvolume.h.
type unknownMethods struct {
	queryInterface, addRef, release uintptr
}
type deviceEnumerator struct {
	methods *struct {
		unknownMethods
		enumAudioEndpoints, getDefaultAudioEndpoint uintptr
	}
}
type audioDevice struct {
	methods *struct {
		unknownMethods
		activate uintptr
	}
}
type endpointVolume struct {
	methods *struct {
		unknownMethods
		registerNotify, unregisterNotify, getChannelCount              uintptr
		setMasterDB, setMasterScalar, getMasterDB, getMasterScalar     uintptr
		setChannelDB, setChannelScalar, getChannelDB, getChannelScalar uintptr
		setMute, getMute                                               uintptr
	}
}

func audioResult(operation string, hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("Windows audio could not %s (0x%08X). Check your default output in Sound settings.", operation, uint32(hr))
	}
	return nil
}

// Resolve the default on each action so headset changes and device reconnects
// take effect immediately. All COM calls and releases stay on the same thread.
func withDefaultOutput(use func(*endpointVolume) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const (
		coinitApartmentThreaded = 2
		changedMode             = 0x80010106
		inprocServer            = 1
		render                  = 0
		console                 = 0
	)
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, coinitApartmentThreaded)
	if int32(hr) >= 0 {
		defer ole.NewProc("CoUninitialize").Call()
	} else if uint32(hr) != changedMode {
		return audioResult("initialize COM", hr)
	}

	var devices *deviceEnumerator
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsidDeviceEnumerator)), 0,
		inprocServer, uintptr(unsafe.Pointer(&iidDeviceEnumerator)), uintptr(unsafe.Pointer(&devices)))
	if err := audioResult("list devices", hr); err != nil {
		return err
	}
	defer syscall.SyscallN(devices.methods.release, uintptr(unsafe.Pointer(devices)))

	var device *audioDevice
	hr, _, _ = syscall.SyscallN(devices.methods.getDefaultAudioEndpoint, uintptr(unsafe.Pointer(devices)),
		render, console, uintptr(unsafe.Pointer(&device)))
	if err := audioResult("find the default output", hr); err != nil {
		return err
	}
	defer syscall.SyscallN(device.methods.release, uintptr(unsafe.Pointer(device)))

	var output *endpointVolume
	hr, _, _ = syscall.SyscallN(device.methods.activate, uintptr(unsafe.Pointer(device)),
		uintptr(unsafe.Pointer(&iidEndpointVolume)), inprocServer, 0, uintptr(unsafe.Pointer(&output)))
	if err := audioResult("open volume control", hr); err != nil {
		return err
	}
	defer syscall.SyscallN(output.methods.release, uintptr(unsafe.Pointer(output)))
	return use(output)
}

func (v *endpointVolume) level() (float32, error) {
	var value float32
	hr, _, _ := syscall.SyscallN(v.methods.getMasterScalar, uintptr(unsafe.Pointer(v)), uintptr(unsafe.Pointer(&value)))
	return value, audioResult("read volume", hr)
}

func (v *endpointVolume) setLevel(value float32) error {
	// On Windows x64 SyscallN passes the FLOAT bits in the corresponding XMM register.
	hr, _, _ := syscall.SyscallN(v.methods.setMasterScalar, uintptr(unsafe.Pointer(v)), uintptr(math.Float32bits(value)), 0)
	return audioResult("set volume", hr)
}

func (v *endpointVolume) muted() (bool, error) {
	var muted int32
	hr, _, _ := syscall.SyscallN(v.methods.getMute, uintptr(unsafe.Pointer(v)), uintptr(unsafe.Pointer(&muted)))
	return muted != 0, audioResult("read mute", hr)
}

func (v *endpointVolume) setMuted(muted bool) error {
	var value uintptr
	if muted {
		value = 1
	}
	hr, _, _ := syscall.SyscallN(v.methods.setMute, uintptr(unsafe.Pointer(v)), value, 0)
	return audioResult("set mute", hr)
}
