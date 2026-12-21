package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func fatal(s string) {
	user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("Dialtone"))), 0x10)
}
func launch(s, folder string) error {
	var dir *uint16
	if folder != "" {
		dir = wide(folder)
	}
	ret, _, _ := shell.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(s))), 0, uintptr(unsafe.Pointer(dir)), 1)
	if ret <= 32 {
		return fmt.Errorf("Windows could not open this target (code %d). Check its location.", ret)
	}
	return nil
}

// Win64 INPUT contains an aligned union whose largest member is MOUSEINPUT.
type input struct {
	Type        uint32
	_           uint32
	VK, Scan    uint16
	Flags, Time uint32
	Extra       uintptr
	_           [8]byte
}

func perform(s Step) error {
	var events []input
	add := func(v uint16, flags uint32) {
		if v >= 0x21 && v <= 0x2e || v >= 0xb0 && v <= 0xb3 || v == 91 {
			flags |= 1
		}
		events = append(events, input{Type: 1, VK: v, Flags: flags})
	}
	switch s.Kind {
	case "web":
		return launch(s.Value, "")
	case "open":
		return launch(s.Value, workingFolder(s.Value))
	case "media":
		if isOutputVolume(s.Value) {
			return withDefaultOutput(func(output *endpointVolume) error {
				return changeVolume(output, s.Value)
			})
		}
		v := playbackKeys[s.Value]
		if v == 0 {
			return errors.New("unknown media action")
		}
		add(v, 0)
		add(v, 2)
	case "hotkey":
		keys, err := chord(s.Value)
		if err != nil {
			return err
		}
		for _, k := range keys {
			add(k, 0)
		}
		for n := len(keys) - 1; n >= 0; n-- {
			add(keys[n], 2)
		}
	case "text":
		value := strings.ReplaceAll(strings.ReplaceAll(s.Value, "\r\n", "\n"), "\n", "\r")
		for _, u := range utf16.Encode([]rune(value)) {
			events = append(events, input{Type: 1, Scan: u, Flags: 4}, input{Type: 1, Scan: u, Flags: 6})
		}
	default:
		return errors.New("unknown action")
	}
	if len(events) == 0 {
		return nil
	}
	n, _, _ := user.NewProc("SendInput").Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(input{}))
	if int(n) != len(events) {
		return errors.New("Windows blocked input. Select a non-elevated window.")
	}
	return nil
}

type fileDialog struct {
	Size                           uint32
	Owner, Instance                uintptr
	Filter, Custom                 *uint16
	MaxCustom, FilterIndex         uint32
	File                           *uint16
	MaxFile                        uint32
	Title                          *uint16
	MaxTitle                       uint32
	InitialDir, Caption            *uint16
	Flags                          uint32
	Offset, Ext                    uint16
	DefExt                         *uint16
	Data, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx             uint32
}

// Explorer-style, existing files and folders only, keep the current directory.
// Return a chosen shortcut itself, so its arguments are preserved.
const browseFlags = 0x00080000 | 0x1000 | 0x800 | 0x8 | 0x00100000

func browse() (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	buf := make([]uint16, 32768)
	f := fileDialog{File: &buf[0], MaxFile: uint32(len(buf)), Flags: browseFlags, Caption: wide("Choose an app or file")}
	f.Size = uint32(unsafe.Sizeof(f))
	dlg := systemDLL("comdlg32.dll")
	ok, _, _ := dlg.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&f)))
	if ok == 0 {
		code, _, _ := dlg.NewProc("CommDlgExtendedError").Call()
		if code != 0 {
			return "", fmt.Errorf("file chooser failed (%d)", code)
		}
	}
	return syscall.UTF16ToString(buf), nil
}

type windowClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type trayIcon struct {
	Size                uint32
	HWND                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, Mask         uint32
	Info                [256]uint16
	Version             uint32
	Caption             [64]uint16
	InfoFlags           uint32
	GUID                syscall.GUID
	Balloon             uintptr
}

var window atomic.Uintptr
var post = user.NewProc("PostMessageW")

func quit() { post.Call(window.Load(), 0x10, 0, 0) }
func tray(url string, begin func()) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const notify = 0x8001
	quiet := len(os.Args) == 2 && os.Args[1] == "--tray"
	title := wide("Dialtone.MiraBox.N3")
	mutex, _, e := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(wide("Local\\Dialtone.MiraBox.N3"))))
	if mutex == 0 {
		return e
	}
	defer syscall.CloseHandle(syscall.Handle(mutex))
	if e == syscall.ERROR_ALREADY_EXISTS {
		hwnd, _, _ := user.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(title)), 0)
		if hwnd != 0 && !quiet {
			post.Call(hwnd, notify, 0, 0x202)
		}
		return nil
	}
	open := func() {
		if err := launch(url, ""); err != nil {
			fatal(err.Error())
		}
	}
	ni := trayIcon{ID: 1, Flags: 7, Callback: notify}
	ni.Size = uint32(unsafe.Sizeof(ni))
	copy(ni.Tip[:], utf16.Encode([]rune("Dialtone  •  MiraBox")))
	instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	loadIcon := user.NewProc("LoadIconW")
	ni.Icon, _, _ = loadIcon.Call(instance, 1)
	if ni.Icon == 0 {
		ni.Icon, _, _ = loadIcon.Call(0, 32512)
	}
	shellNotify := shell.NewProc("Shell_NotifyIconW")
	taskbar, _, _ := user.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	proc := syscall.NewCallback(func(hwnd, msg, w, l uintptr) uintptr {
		switch msg {
		case taskbar:
			shellNotify.Call(0, uintptr(unsafe.Pointer(&ni)))
		case notify:
			switch l {
			case 0x202:
				go open()
			case 0x205:
				menu, _, _ := user.NewProc("CreatePopupMenu").Call()
				defer user.NewProc("DestroyMenu").Call(menu)
				insert := user.NewProc("AppendMenuW")
				insert.Call(menu, 0, 1, uintptr(unsafe.Pointer(wide("Open Dialtone"))))
				insert.Call(menu, 0, 2, uintptr(unsafe.Pointer(wide("Quit"))))
				var pos [2]int32
				user.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pos)))
				user.NewProc("SetForegroundWindow").Call(hwnd)
				choice, _, _ := user.NewProc("TrackPopupMenu").Call(menu, 0x102, uintptr(pos[0]), uintptr(pos[1]), 0, hwnd, 0)
				post.Call(hwnd, 0, 0, 0)
				if choice == 1 {
					go open()
				} else if choice == 2 {
					quit()
				}
			}
		case 0x10:
			user.NewProc("PostQuitMessage").Call(0)
		default:
			r, _, _ := user.NewProc("DefWindowProcW").Call(hwnd, msg, w, l)
			return r
		}
		return 0
	})
	wc := windowClass{Name: title, Instance: instance, Proc: proc}
	wc.Size = uint32(unsafe.Sizeof(wc))
	if ok, _, err := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc))); ok == 0 {
		return err
	}
	hwnd, _, err := user.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(title)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		return err
	}
	window.Store(hwnd)
	ni.HWND = hwnd
	shellNotify.Call(0, uintptr(unsafe.Pointer(&ni)))
	defer shellNotify.Call(2, uintptr(unsafe.Pointer(&ni)))
	begin()
	if !quiet {
		go open()
	}
	var message [6]uintptr

	get := user.NewProc("GetMessageW")
	dispatch := user.NewProc("DispatchMessageW")
	for {
		r, _, _ := get.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		dispatch.Call(uintptr(unsafe.Pointer(&message)))
	}
	return nil
}
