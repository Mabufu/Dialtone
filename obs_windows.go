package main

import (
	"errors"
	"syscall"
	"unsafe"
)

// DPAPI without CRYPTPROTECT_LOCAL_MACHINE binds the secret to the Windows
// user. CRYPTPROTECT_UI_FORBIDDEN also allows login from the tray.
type dataBlob struct {
	size uint32
	data *byte
}

func protectOBS(proc string, input []byte) ([]byte, error) {
	if len(input) == 0 || len(input) > 65536 {
		return nil, errors.New("invalid OBS settings")
	}
	src := dataBlob{uint32(len(input)), &input[0]}
	var out dataBlob
	ok, _, err := systemDLL("crypt32.dll").NewProc(proc).Call(
		uintptr(unsafe.Pointer(&src)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	if ok == 0 {
		return nil, err
	}
	defer syscall.LocalFree(syscall.Handle(unsafe.Pointer(out.data)))
	data := unsafe.Slice(out.data, out.size)
	defer clear(data)
	return append([]byte(nil), data...), nil
}

func sealOBS(data []byte) ([]byte, error)   { return protectOBS("CryptProtectData", data) }
func unsealOBS(data []byte) ([]byte, error) { return protectOBS("CryptUnprotectData", data) }
