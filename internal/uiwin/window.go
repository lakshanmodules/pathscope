//go:build windows

package uiwin

import (
	"fmt"
	"math"
	"syscall"
	"time"
	"unsafe"

	uiapp "pathscope/internal/app"
)

// application owns the window, the state and the native controls.
type application struct {
	st     *uiapp.State
	hwnd   syscall.Handle
	hinst  syscall.Handle
	scale  float64
	dark   bool
	canvas *gdiCanvas
	edits  map[string]*editBox
	byID   map[int]*editBox
	tray   bool
	hotkey bool
	quit   bool

	version         string
	smokePath       string
	lastPaint       time.Time
	droveRefresh    bool
	lastPanic       string
	lastPanicMsg    uint32
	paintMessages   int
	paintEarly      int
	lastCW          int
	lastCH          int
	paints          int
	paintsAfterScan int
}

var running *application

// Run starts the program and blocks until the window closes.
func Run(version, built, smoke string) (code int) {
	a := &application{scale: 1, edits: map[string]*editBox{}, byID: map[int]*editBox{},
		version: version, smokePath: smoke}
	running = a
	defer func() { running = nil }()
	defer func() {
		if rec := recover(); rec != nil {
			a.writeSmoke(6, fmt.Sprintf("panic: %v", rec))
			code = 6
		}
	}()

	setDpiAwareness()
	a.scale = systemScale()
	mod, _, _ := pGetModule.Call(0)
	a.hinst = syscall.Handle(mod)
	loadFonts()
	a.canvas = newCanvas(0, a.scale)

	className, _ := syscall.UTF16PtrFromString("PathscopeWindow")
	title, _ := syscall.UTF16PtrFromString("Pathscope")
	cursor, _, _ := pLoadCursor.Call(0, idcArrow)
	icon := loadAppIcon()

	wc := wndClassEx{
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     syscall.Handle(a.hinst),
		hIcon:         icon,
		hCursor:       syscall.Handle(cursor),
		lpszClassName: className,
		hIconSm:       icon,
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	if r, _, err := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		a.writeSmoke(3, fmt.Sprintf("RegisterClassEx failed: %v", err))
		return 3
	}

	cw := int(math.Round(900 * a.scale))
	ch := int(math.Round(620 * a.scale))
	frame := winRect{0, 0, int32(cw), int32(ch)}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&frame)), wsOverlappedWindow, 0, 0)
	ww := int(frame.right - frame.left)
	wh := int(frame.bottom - frame.top)
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	x := (int(sw) - ww) / 2
	y := (int(sh) - wh) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}

	hwnd, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)), wsOverlappedWindow,
		uintptr(x), uintptr(y), uintptr(ww), uintptr(wh),
		0, 0, uintptr(a.hinst), 0)
	if hwnd == 0 {
		a.writeSmoke(3, "CreateWindowEx returned 0")
		return 3
	}
	a.hwnd = syscall.Handle(hwnd)

	a.st = uiapp.NewState(a, version, built)
	a.dark = osDark()
	a.st.SetTheme(0)
	a.st.SetDark(a.dark)
	a.applyDarkTitle()

	a.editFor("edit:host", false)
	a.editFor("edit:extra", false)
	a.editFor("edit:json", true)

	a.addTray(icon)
	a.hotkey = a.registerHotkey()
	a.st.SetHotkeyOK(a.hotkey)
	pSetTimer.Call(hwnd, 1, 1500, 0)

	pShowWindow.Call(hwnd, swShow)
	pInvalidateRect.Call(hwnd, 0, 1)
	pUpdateWindow.Call(hwnd)
	a.st.StartScan()

	if a.smokePath != "" {
		return a.runSmoke()
	}

	var m winMsg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	a.cleanup()
	return 0
}

func defProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wparam, lparam)
	return r
}

func wndProc(hwnd, msg, wparam, lparam uintptr) (ret uintptr) {
	a := running
	defer func() {
		if rec := recover(); rec != nil {
			a.lastPanic = fmt.Sprintf("%v", rec)
			a.lastPanicMsg = uint32(msg)
			ret = defProc(hwnd, msg, wparam, lparam)
		}
	}()
	if a == nil {
		return defProc(hwnd, msg, wparam, lparam)
	}
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		a.onPaint()
		return 0
	case wmSize:
		a.onSize()
		return 0
	case wmRefresh:
		pInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmMouseMove:
		a.onMouseMove(lparam)
		return 0
	case wmLButtonDown:
		a.onClick(lparam)
		return 0
	case wmMouseWheel:
		a.onWheel(wparam)
		return 0
	case wmKeyDown, wmSysKeyDown:
		a.onKey(wparam)
		return 0
	case wmCommand:
		a.onCommand(wparam)
		return 0
	case wmCtlColorEdit:
		return a.onCtlColor(wparam)
	case wmHotkey:
		a.toggleWindow()
		return 0
	case wmTrayCallback:
		a.onTray(lparam)
		return 0
	case wmTimer:
		a.onTimer()
		return 0
	case wmSettingChange:
		a.onSettingChange()
		return 0
	case wmGetMinMaxInfo:
		// The struct is copied in and out rather than cast from lparam, so the
		// program never turns a uintptr back into a pointer.
		var mmi minMaxInfo
		size := unsafe.Sizeof(mmi)
		pRtlMoveMemory.Call(uintptr(unsafe.Pointer(&mmi)), lparam, size)
		mmi.ptMinTrackSize.x = int32(a.px(700))
		mmi.ptMinTrackSize.y = int32(a.px(480))
		pRtlMoveMemory.Call(lparam, uintptr(unsafe.Pointer(&mmi)), size)
		return 0
	case wmDpiChanged:
		if a.st != nil {
			if dpi, _, _ := pGetDpiForWindow.Call(hwnd); dpi > 0 {
				a.scale = float64(dpi) / 96
				a.canvas.scale = a.scale
			}
		}
		pInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmClose:
		// The close box hides to the tray. Alt F4 quits.
		if s, _, _ := pGetKeyState.Call(vkMenu); int16(s) < 0 {
			pDestroyWindow.Call(hwnd)
			return 0
		}
		a.hideWindow()
		return 0
	case wmDestroy:
		pKillTimer.Call(hwnd, 1)
		pPostQuitMessage.Call(0)
		return 0
	}
	return defProc(hwnd, msg, wparam, lparam)
}

func (a *application) px(v int) int { return int(math.Round(float64(v) * a.scale)) }

func (a *application) onPaint() {
	a.paintMessages++
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(&ps)))
	var rc winRect
	pGetClientRect.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(&rc)))
	w := int(rc.right)
	h := int(rc.bottom)
	a.lastCW, a.lastCH = w, h
	if w <= 0 || h <= 0 || a.st == nil {
		a.paintEarly++
		pEndPaint.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(&ps)))
		return
	}
	memDC, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
	old, _, _ := pSelectObject.Call(memDC, bmp)

	a.canvas.dc = syscall.Handle(memDC)
	a.canvas.scale = a.scale
	a.st.SetSize(int(math.Round(float64(w)/a.scale)), int(math.Round(float64(h)/a.scale)))
	hits := uiapp.Paint(a.canvas, a.st)

	pBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), memDC, 0, 0, srcCopy)
	pSelectObject.Call(memDC, old)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(memDC)
	a.canvas.dc = 0
	pEndPaint.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(&ps)))

	a.paints++
	a.lastPaint = time.Now()
	a.syncEdits(hits)
}

func (a *application) onSize() {
	if a.st == nil {
		return
	}
	var rc winRect
	pGetClientRect.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(&rc)))
	a.st.SetSize(int(math.Round(float64(rc.right)/a.scale)), int(math.Round(float64(rc.bottom)/a.scale)))
	pInvalidateRect.Call(uintptr(a.hwnd), 0, 0)
}

func (a *application) point(lparam uintptr) (int, int) {
	x := int(int16(lparam & 0xffff))
	y := int(int16((lparam >> 16) & 0xffff))
	return int(math.Round(float64(x) / a.scale)), int(math.Round(float64(y) / a.scale))
}

func (a *application) onMouseMove(lparam uintptr) {
	if a.st == nil {
		return
	}
	x, y := a.point(lparam)
	a.st.HoverAt(x, y)
}

func (a *application) onClick(lparam uintptr) {
	if a.st == nil {
		return
	}
	x, y := a.point(lparam)
	if h, ok := a.st.HitAt(x, y); ok {
		a.act(h.ID)
	}
}

func (a *application) onWheel(wparam uintptr) {
	if a.st == nil {
		return
	}
	delta := int(int16((wparam >> 16) & 0xffff))
	step := 3 * 40
	if delta > 0 {
		step = -step
	}
	// The pane under the pointer scrolls.
	var pt winPoint
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pScreenToClient.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(&pt)))
	x := int(math.Round(float64(pt.x) / a.scale))
	pane := "detail"
	if x < 420 {
		pane = "list"
	}
	a.st.ScrollBy(pane, step)
}

func (a *application) onKey(vk uintptr) {
	if a.st == nil {
		return
	}
	ctrl := false
	if s, _, _ := pGetKeyState.Call(vkControl); int16(s) < 0 {
		ctrl = true
	}
	shift := false
	if s, _, _ := pGetKeyState.Call(0x10); int16(s) < 0 {
		shift = true
	}
	switch int(vk) {
	case vkTab:
		a.st.FocusNext(shift)
	case vkReturn:
		if id := a.st.FocusID(); id != "" {
			a.act(id)
		}
	case vkEscape:
		a.hideWindow()
	case vkF5:
		a.act("btn:rescan")
	case vkUp:
		a.st.MoveSelection(-1)
	case vkDown:
		a.st.MoveSelection(1)
	case vkPrior:
		a.st.ScrollBy("detail", -120)
	case vkNext:
		a.st.ScrollBy("detail", 120)
	case '1', '2', '3':
		a.st.SetSection(int(vk) - '1')
		pInvalidateRect.Call(uintptr(a.hwnd), 0, 0)
	case 'C':
		if ctrl {
			a.act("btn:copyresult")
		}
	}
}

func (a *application) onCommand(wparam uintptr) {
	if a.st == nil {
		return
	}
	code := int(wparam >> 16)
	if code != enChange {
		return
	}
	id := int(wparam & 0xffff)
	if eb, ok := a.byID[id]; ok {
		a.readEdit(eb)
	}
}

func (a *application) onCtlColor(hdc uintptr) uintptr {
	if a.canvas == nil {
		return 0
	}
	theme := uiapp.ThemeFor(a.dark)
	pSetTextColor.Call(hdc, uintptr(colourRef(theme.Text)))
	pSetBkColor.Call(hdc, uintptr(colourRef(theme.Surface)))
	return uintptr(a.canvas.brush(theme.Surface))
}

func (a *application) onTimer() {
	if a.st == nil {
		return
	}
	dark := osDark()
	if dark != a.dark {
		a.dark = dark
		a.st.SetDark(dark)
		a.applyDarkTitle()
		a.syncEditTheme()
		pInvalidateRect.Call(uintptr(a.hwnd), 0, 0)
	}
}

func (a *application) onSettingChange() {
	if a.st == nil {
		return
	}
	dark := osDark()
	if dark != a.dark {
		a.dark = dark
		a.st.SetDark(dark)
		a.applyDarkTitle()
		a.syncEditTheme()
		pInvalidateRect.Call(uintptr(a.hwnd), 0, 0)
	}
}

// act runs a hit id and keeps the native controls in step.
func (a *application) act(id string) {
	a.st.Action(id)
	if id == "btn:format" || id == "btn:minify" {
		a.pushJSON()
	}
	if id == "btn:rescan" || id == "btn:copy" || id == "btn:copyresult" {
		a.pushJSON()
	}
	pInvalidateRect.Call(uintptr(a.hwnd), 0, 0)
}

func (a *application) applyDarkTitle() {
	v := int32(0)
	if a.dark {
		v = 1
	}
	pDwmSetAttribute.Call(uintptr(a.hwnd), dwmwaUseImmersiveDarkMode,
		uintptr(unsafe.Pointer(&v)), 4)
	pDwmSetAttribute.Call(uintptr(a.hwnd), dwmwaUseImmersiveDarkModeOld,
		uintptr(unsafe.Pointer(&v)), 4)
	a.syncEditTheme()
}

func (a *application) cleanup() {
	if a.tray {
		var nid notifyIconData
		nid.cbSize = uint32(unsafe.Sizeof(nid))
		nid.hWnd = a.hwnd
		nid.uID = 1
		pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	}
	if a.hotkey {
		pUnregisterHotKey.Call(uintptr(a.hwnd), 1)
	}
	if a.canvas != nil {
		a.canvas.close()
	}
}

// Host implementation.

func (a *application) RunBackground(fn func()) { go fn() }

func (a *application) Clipboard(text string) { setClipboard(a.hwnd, text) }

func (a *application) Repaint() {
	if a.hwnd != 0 {
		pPostMessage.Call(uintptr(a.hwnd), wmRefresh, 0, 0)
	}
}

func (a *application) SetTitle(sub string) {
	if a.hwnd == 0 {
		return
	}
	t, err := syscall.UTF16PtrFromString("Pathscope")
	if err != nil {
		return
	}
	pSetWindowText.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(t)))
	_ = sub
}
