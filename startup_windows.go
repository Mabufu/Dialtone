package main

import (
	"errors"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// Keep the setting per user. The editor may only toggle this executable,
// never choose a program, registry path, or command line.
func startup(enabled *bool) (bool, error) {
	exe, err := os.Executable()
	if err != nil {
		return false, err
	}
	command := `"` + exe + `" --tray`
	const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
	name := wide("Dialtone")
	var key syscall.Handle
	access := uint32(syscall.KEY_QUERY_VALUE)
	if enabled != nil {
		access |= syscall.KEY_SET_VALUE
	}
	adv := systemDLL("advapi32.dll")
	err = syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, wide(runKey), 0, access, &key)
	if err == syscall.ERROR_FILE_NOT_FOUND {
		if enabled == nil || !*enabled {
			return false, nil
		}
		code, _, _ := adv.NewProc("RegCreateKeyExW").Call(syscall.HKEY_CURRENT_USER, uintptr(unsafe.Pointer(wide(runKey))), 0, 0, 0, uintptr(access), 0, uintptr(unsafe.Pointer(&key)), 0)
		if code != 0 {
			return false, syscall.Errno(code)
		}
	} else if err != nil {
		return false, err
	}
	defer syscall.RegCloseKey(key)
	var buf [32768]uint16
	var kind uint32
	n := uint32(unsafe.Sizeof(buf))
	err = syscall.RegQueryValueEx(key, name, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &n)
	if err != nil && err != syscall.ERROR_FILE_NOT_FOUND {
		return false, err
	}
	saved := syscall.UTF16ToString(buf[:])
	match := err == nil && kind == syscall.REG_SZ && strings.EqualFold(saved, command)
	if enabled == nil || match == *enabled {
		return match, nil
	}
	if err == nil && !match && (kind != syscall.REG_SZ || !strings.HasSuffix(saved, `" --tray`)) {
		return false, errors.New("A different startup entry already uses the name Dialtone")
	}
	var code uintptr
	if *enabled {
		data, e := syscall.UTF16FromString(command)
		if e != nil {
			return false, e
		}
		if len(data) > 260 {
			return false, errors.New("Move Dialtone to a shorter folder path before enabling startup")
		}
		code, _, _ = adv.NewProc("RegSetValueExW").Call(uintptr(key), uintptr(unsafe.Pointer(name)), 0, syscall.REG_SZ, uintptr(unsafe.Pointer(&data[0])), uintptr(2*len(data)))
	} else {
		code, _, _ = adv.NewProc("RegDeleteValueW").Call(uintptr(key), uintptr(unsafe.Pointer(name)))
	}
	if code != 0 {
		return false, syscall.Errno(code)
	}
	return *enabled, nil
}
