package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

func systemDLL(name string) *syscall.LazyDLL {
	return syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", name))
}

var (
	kernel    = systemDLL("kernel32.dll")
	user      = systemDLL("user32.dll")
	shell     = systemDLL("shell32.dll")
	cfgmgr    = systemDLL("cfgmgr32.dll")
	hid       = systemDLL("hid.dll")
	makeEvent = kernel.NewProc("CreateEventW")
	resultEx  = kernel.NewProc("GetOverlappedResultEx")
)

type usb struct {
	h         syscall.Handle
	event     syscall.Handle
	inputSize int
}

func (d *usb) close() { syscall.CloseHandle(d.h); syscall.CloseHandle(d.event) }

func devicePaths() ([]string, error) {
	var guid syscall.GUID
	hid.NewProc("HidD_GetHidGuid").Call(uintptr(unsafe.Pointer(&guid)))
	var count uint32
	code, _, _ := cfgmgr.NewProc("CM_Get_Device_Interface_List_SizeW").Call(uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&guid)), 0, 0)
	if code != 0 || count == 0 {
		return nil, fmt.Errorf("HID enumeration failed (%d)", code)
	}
	buf := make([]uint16, count)
	code, _, _ = cfgmgr.NewProc("CM_Get_Device_Interface_ListW").Call(uintptr(unsafe.Pointer(&guid)), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(count), 0)
	if code != 0 {
		return nil, fmt.Errorf("HID enumeration changed (%d)", code)
	}
	var paths []string
	for len(buf) > 0 && buf[0] != 0 {
		n := 0
		for n < len(buf) && buf[n] != 0 {
			n++
		}
		if n == len(buf) {
			break
		}
		paths = append(paths, syscall.UTF16ToString(buf[:n]))
		buf = buf[n+1:]
	}
	return paths, nil
}
func caps(h syscall.Handle) (int, int) {
	var pp uintptr
	ok, _, _ := hid.NewProc("HidD_GetPreparsedData").Call(uintptr(h), uintptr(unsafe.Pointer(&pp)))
	if ok == 0 {
		return 0, 0
	}
	defer hid.NewProc("HidD_FreePreparsedData").Call(pp)
	var c [32]uint16
	result, _, _ := hid.NewProc("HidP_GetCaps").Call(pp, uintptr(unsafe.Pointer(&c)))
	if uint32(result) != 0x110000 {
		return 0, 0
	}
	return int(c[2]), int(c[3])
}
func openDock() (dock, string, error) {
	paths, err := devicePaths()
	if err != nil {
		return nil, "", err
	}
	msg := offline
	found := ""
	for _, path := range paths {
		id := matchID(path)
		if id == "" {
			continue
		}
		found = id
		name, _ := syscall.UTF16PtrFromString(path)
		h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OVERLAPPED, 0)
		if err != nil {
			msg = fmt.Errorf("MiraBox detected. Exit the other controller and reconnect USB. %w", err)
			continue
		}
		in, out := caps(h)
		if out != byUSB(id).packet+1 || in < 12 || in > 4097 {
			syscall.CloseHandle(h)
			if msg == offline {
				msg = fmt.Errorf("MiraBox detected but no compatible HID interface (reports %d / %d)", in, out)
			}
			continue
		}
		event, _, e := makeEvent.Call(0, 1, 0, 0)
		if event == 0 {
			syscall.CloseHandle(h)
			return nil, id, e
		}
		return &usb{h, syscall.Handle(event), in}, id, nil
	}
	return nil, found, msg
}

// Never reuse a buffer or OVERLAPPED until completion, even on timeout.
func (d *usb) transfer(b []byte, write bool) (uint32, error) {
	var count uint32
	ov := &syscall.Overlapped{HEvent: d.event}
	var pin runtime.Pinner
	pin.Pin(ov)
	pin.Pin(&b[0])
	defer pin.Unpin()
	op, ms := syscall.ReadFile, uintptr(120)
	if write {
		op = syscall.WriteFile
		ms = 2000
	}
	err := op(d.h, b, &count, ov)
	if err != syscall.ERROR_IO_PENDING {
		return count, err
	}
	wait := func(timeout uintptr) error {
		ok, _, e := resultEx.Call(uintptr(d.h), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(&count)), timeout, 0)
		if ok == 0 {
			return e
		}
		return nil
	}
	err = wait(ms)
	if err == syscall.Errno(258) {
		syscall.CancelIoEx(d.h, ov)
		err = wait(0xffffffff)
		if !write && err == syscall.ERROR_OPERATION_ABORTED {
			return 0, nil
		}
	}
	return count, err
}
func (d *usb) read() ([]byte, error) {
	b := make([]byte, d.inputSize)
	n, e := d.transfer(b, false)
	if e != nil || n < 2 {
		return nil, e
	}
	return b[1:n], nil
}
func (d *usb) write(b []byte) error {
	n, e := d.transfer(b, true)
	if e == nil && int(n) != len(b) {
		return errors.New("short USB write")
	}
	return e
}
