package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"
)

var (
	ole           = systemDLL("ole32.dll")
	gdi           = systemDLL("gdi32.dll")
	extractIcon   = shell.NewProc("SHDefExtractIconW")
	shellFileInfo = shell.NewProc("SHGetFileInfoW")
	drawIcon      = user.NewProc("DrawIconEx")
)

// Read the primary icon resource without launching the application. For
// shortcuts and other shell items ask Windows for the associated icon.
func fileIcon(path string) string {
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2) // COINIT_APARTMENTTHREADED
	if int32(hr) >= 0 {
		defer ole.NewProc("CoUninitialize").Call()
	} else if uint32(hr) != 0x80010106 {
		return ""
	}
	name := wide(filepath.Clean(path))
	ext := strings.ToLower(filepath.Ext(path))
	if (ext == ".exe" || ext == ".ico") && extractIcon.Find() == nil {
		var h uintptr
		extractIcon.Call(uintptr(unsafe.Pointer(name)), 0, 0, uintptr(unsafe.Pointer(&h)), 0, iconSize)
		if h != 0 {
			if art := renderIcon(h); art != "" {
				return art
			}
		}
	}
	var info struct {
		Icon        uintptr
		Index       int32
		Attributes  uint32
		DisplayName [260]uint16
		TypeName    [80]uint16
	}
	shellFileInfo.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), 0x100) // SHGFI_ICON
	if info.Icon == 0 {
		return ""
	}
	return renderIcon(info.Icon)
}

func renderIcon(h uintptr) string {
	defer user.NewProc("DestroyIcon").Call(h)
	dc, _, _ := gdi.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		return ""
	}
	defer gdi.NewProc("DeleteDC").Call(dc)
	// A top-down, 32-bit BI_RGB bitmap. Each row is already DWORD aligned.
	header := struct {
		Size          uint32
		Width, Height int32
		Planes, Bits  uint16
		Rest          [6]uint32
	}{Size: 40, Width: iconSize, Height: -iconSize, Planes: 1, Bits: 32}
	var bits *byte
	bitmap, _, _ := gdi.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		return ""
	}
	defer gdi.NewProc("DeleteObject").Call(bitmap)
	selectObject := gdi.NewProc("SelectObject")
	prev, _, _ := selectObject.Call(dc, bitmap)
	if prev == 0 {
		return ""
	}
	defer selectObject.Call(dc, prev)
	pixels := unsafe.Slice(bits, iconSize*iconSize*4)
	draw := func(background byte) bool {
		for i := range pixels {
			pixels[i] = background
		}
		ok, _, _ := drawIcon.Call(dc, 0, 0, h, iconSize, iconSize, 0, 0, 3) // DI_NORMAL
		gdi.NewProc("GdiFlush").Call()
		return ok != 0
	}
	if !draw(0) {
		return ""
	}
	black := append([]byte(nil), pixels...)
	if !draw(255) {
		return ""
	}
	return iconPNG(black, pixels)
}
