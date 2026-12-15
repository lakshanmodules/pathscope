//go:build windows

package uiwin

import (
	"syscall"
	"unsafe"

	uiapp "pathscope/internal/app"
)

// editBox wraps one native EDIT control.
type editBox struct {
	id      string
	hwnd    syscall.Handle
	control int
	multi   bool
	last    string
}

// editFor creates the control the first time it is needed.
func (a *application) editFor(id string, multi bool) *editBox {
	if eb, ok := a.edits[id]; ok {
		return eb
	}
	control := 100 + len(a.edits)
	style := uintptr(wsChild | esAutoHScroll)
	if multi {
		style = uintptr(wsChild | esMultiline | esAutoVScroll | esWantReturn | wsVScroll)
	}
	cls, _ := syscall.UTF16PtrFromString("EDIT")
	hwnd, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), 0, style,
		0, 0, 10, 10, uintptr(a.hwnd), uintptr(control), uintptr(a.hinst), 0)
	if hwnd == 0 {
		return nil
	}
	eb := &editBox{id: id, hwnd: syscall.Handle(hwnd), control: control, multi: multi}
	a.edits[id] = eb
	a.byID[control] = eb
	pSendMessage.Call(hwnd, emSetLimitText, 200000, 0)
	return eb
}

// place moves a control onto the rectangle the painter reserved for it.
func (eb *editBox) place(a *application, h uiapp.Hit) {
	padX, padY := 9, 5
	if eb.multi {
		padX, padY = 8, 7
	}
	x := a.px(h.Rect.X + padX)
	y := a.px(h.Rect.Y + padY)
	w := a.px(h.Rect.W - padX*2)
	hh := a.px(h.Rect.H - padY*2)
	if w < 10 {
		w = 10
	}
	if hh < 10 {
		hh = 10
	}
	pMoveWindow.Call(uintptr(eb.hwnd), uintptr(x), uintptr(y), uintptr(w), uintptr(hh), 1)
	pShowWindow.Call(uintptr(eb.hwnd), swShow)

	size := h.Size
	if size == 0 {
		size = 11.5
	}
	f := a.canvas.font(uiapp.Text{Size: size, Mono: h.Mono})
	pSendMessage.Call(uintptr(eb.hwnd), 0x0030 /*WM_SETFONT*/, uintptr(f), 1)

	if h.Placeholder != "" {
		cue, err := syscall.UTF16PtrFromString(h.Placeholder)
		if err == nil {
			pSendMessage.Call(uintptr(eb.hwnd), emSetCueBanner, 1, uintptr(unsafe.Pointer(cue)))
		}
	}

	focus, _, _ := pGetFocus.Call()
	if syscall.Handle(focus) != eb.hwnd && !eb.multi && eb.last != h.Value {
		txt, err := syscall.UTF16PtrFromString(h.Value)
		if err == nil {
			pSetWindowText.Call(uintptr(eb.hwnd), uintptr(unsafe.Pointer(txt)))
			eb.last = h.Value
		}
	}
}

// syncEdits shows, hides and positions every control from the last paint.
func (a *application) syncEdits(hits []uiapp.Hit) {
	seen := map[string]bool{}
	for _, h := range hits {
		if h.Kind != uiapp.KindEdit && h.Kind != uiapp.KindEditMulti {
			continue
		}
		eb := a.editFor(h.ID, h.Kind == uiapp.KindEditMulti)
		if eb == nil {
			continue
		}
		seen[h.ID] = true
		eb.place(a, h)
	}
	for id, eb := range a.edits {
		if !seen[id] {
			pShowWindow.Call(uintptr(eb.hwnd), swHide)
		}
	}
}

// readEdit copies the control text into the state.
func (a *application) readEdit(eb *editBox) {
	n, _, _ := pGetWindowTextLength.Call(uintptr(eb.hwnd))
	if int(n) < 0 {
		return
	}
	buf := make([]uint16, int(n)+1)
	pGetWindowText.Call(uintptr(eb.hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	text := syscall.UTF16ToString(buf)
	eb.last = text
	switch eb.id {
	case "edit:host":
		a.st.SetHostField(text)
	case "edit:extra":
		a.st.SetExtraCmd(text)
	case "edit:json":
		a.st.SetJSONText(text)
	}
}

// pushJSON rewrites the JSON box from the state after a format.
func (a *application) pushJSON() {
	eb := a.edits["edit:json"]
	if eb == nil {
		return
	}
	text := a.st.JSONValue()
	if eb.last == text {
		return
	}
	txt, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	pSetWindowText.Call(uintptr(eb.hwnd), uintptr(unsafe.Pointer(txt)))
	eb.last = text
}

// syncEditTheme makes the native scrollbars follow the window theme.
func (a *application) syncEditTheme() {
	name := "Explorer"
	if a.dark {
		name = "DarkMode_Explorer"
	}
	ptr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return
	}
	for _, eb := range a.edits {
		pSetWindowTheme.Call(uintptr(eb.hwnd), uintptr(unsafe.Pointer(ptr)), 0)
	}
}
