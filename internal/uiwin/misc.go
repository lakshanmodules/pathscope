//go:build windows

package uiwin

import (
	"embed"
	"encoding/binary"
	"syscall"
	"unsafe"
)

//go:embed fonts/*.ttf
var fontFS embed.FS

//go:embed assets/pathscope.ico
var icoData []byte

// keepFonts holds the font bytes for the life of the process: GDI reads them
// directly, so they must not be collected.
var keepFonts [][]byte

// loadFonts registers Inter with GDI. If the call fails the font call falls
// back to a system face, which is why no error is fatal here.
func loadFonts() {
	for _, name := range []string{
		"fonts/Inter-Regular.ttf",
		"fonts/Inter-Medium.ttf",
		"fonts/Inter-SemiBold.ttf",
	} {
		data, err := fontFS.ReadFile(name)
		if err != nil || len(data) == 0 {
			continue
		}
		keepFonts = append(keepFonts, data)
		var num uint32
		pAddFontMemResource.Call(uintptr(unsafe.Pointer(&data[0])),
			uintptr(len(data)), 0, uintptr(unsafe.Pointer(&num)))
	}
}

// setDpiAwareness keeps text sharp on scaled displays.
func setDpiAwareness() {
	if r, _, _ := pSetDpiAwareness.Call(uintptr(dpiAwarenessPerMonitorV2)); r != 0 {
		return
	}
	if p := user32.NewProc("SetProcessDPIAware"); p.Find() == nil {
		p.Call()
	}
}

// systemScale is the primary monitor scale factor.
func systemScale() float64 {
	dpi, _, _ := pGetDpiForSystem.Call()
	if dpi == 0 {
		return 1
	}
	return float64(dpi) / 96
}

// osDark reports whether Windows apps are set to the dark theme.
func osDark() bool {
	v, err := regDword(syscall.HKEY_CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme")
	if err != nil {
		return false
	}
	return v == 0
}

func regDword(root syscall.Handle, sub, name string) (uint32, error) {
	var key syscall.Handle
	sp, err := syscall.UTF16PtrFromString(sub)
	if err != nil {
		return 0, err
	}
	if err := syscall.RegOpenKeyEx(root, sp, 0, syscall.KEY_READ, &key); err != nil {
		return 0, err
	}
	defer syscall.RegCloseKey(key)
	np, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	var typ uint32
	var data [4]byte
	size := uint32(len(data))
	if err := syscall.RegQueryValueEx(key, np, nil, &typ, &data[0], &size); err != nil {
		return 0, err
	}
	if size < 4 {
		return 0, syscall.EINVAL
	}
	return binary.LittleEndian.Uint32(data[:]), nil
}

// loadAppIcon reads the embedded ico so the window and the tray carry the
// same mark. A failure falls back to the stock application icon.
func loadAppIcon() syscall.Handle {
	if h := iconFromICO(icoData, 32); h != 0 {
		return h
	}
	h, _, _ := pLoadIcon.Call(0, idiApplication)
	return syscall.Handle(h)
}

func iconFromICO(data []byte, want int) syscall.Handle {
	if len(data) < 6 {
		return 0
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	type entry struct {
		width, size, offset int
	}
	var entries []entry
	for i := 0; i < count; i++ {
		off := 6 + i*16
		if off+16 > len(data) {
			break
		}
		w := int(data[off])
		if w == 0 {
			w = 256
		}
		size := int(binary.LittleEndian.Uint32(data[off+8:]))
		start := int(binary.LittleEndian.Uint32(data[off+12:]))
		if start+size > len(data) || size <= 0 {
			continue
		}
		entries = append(entries, entry{w, size, start})
	}
	best := -1
	for i, e := range entries {
		if e.width == want {
			best = i
			break
		}
	}
	if best < 0 && len(entries) > 0 {
		best = 0
	}
	if best < 0 {
		return 0
	}
	e := entries[best]
	h, _, _ := pCreateIconRes.Call(uintptr(unsafe.Pointer(&data[e.offset])),
		uintptr(e.size), 1, 0x00030000, uintptr(e.width), uintptr(e.width), 0)
	return syscall.Handle(h)
}

// setClipboard puts text on the clipboard as UTF-16.
func setClipboard(hwnd syscall.Handle, text string) {
	u := syscall.StringToUTF16(text)
	if r, _, _ := pOpenClipboard.Call(uintptr(hwnd)); r == 0 {
		return
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	h, _, _ := pGlobalAlloc.Call(gmemMoveable, uintptr(len(u)*2))
	if h == 0 {
		return
	}
	ptr, _, _ := pGlobalLock.Call(h)
	if ptr == 0 {
		return
	}
	// Copy through RtlMoveMemory so no uintptr is turned back into a Go
	// pointer anywhere in this program.
	pRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)*2))
	pGlobalUnlock.Call(h)
	pSetClipboardData.Call(cfUnicodeText, h)
}
