//go:build windows

package uiwin

import (
	"syscall"
	"unsafe"
)

// toggleWindow shows or hides the window, the way a tray app behaves.
func (a *application) toggleWindow() {
	vis, _, _ := pIsWindowVisible.Call(uintptr(a.hwnd))
	if vis != 0 {
		a.hideWindow()
		return
	}
	pShowWindow.Call(uintptr(a.hwnd), swShow)
	pSetForegroundWindow.Call(uintptr(a.hwnd))
	pInvalidateRect.Call(uintptr(a.hwnd), 0, 0)
}

// hideWindow hides to the tray. If neither the tray icon nor the hotkey is
// available the window is closed instead, so it can never be lost.
func (a *application) hideWindow() {
	if !a.tray && !a.hotkey {
		pDestroyWindow.Call(uintptr(a.hwnd))
		return
	}
	pShowWindow.Call(uintptr(a.hwnd), swHide)
}

// addTray puts the mark in the notification area.
func (a *application) addTray(icon syscall.Handle) {
	var nid notifyIconData
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = a.hwnd
	nid.uID = 1
	nid.uFlags = nifMessage | nifIcon | nifTip
	nid.uCallbackMessage = wmTrayCallback
	nid.hIcon = icon
	tip := syscall.StringToUTF16("Pathscope")
	copy(nid.szTip[:], tip)
	r, _, _ := pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	a.tray = r != 0
}

// onTray handles a click on the notification icon.
func (a *application) onTray(lparam uintptr) {
	switch lparam & 0xffff {
	case wmLButtonUp, 0x0203: // left click or double click
		a.toggleWindow()
	case 0x0205: // right click
		a.showMenu()
	}
}

func (a *application) showMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)

	vis, _, _ := pIsWindowVisible.Call(uintptr(a.hwnd))
	label := "Hide Pathscope"
	if vis == 0 {
		label = "Show Pathscope"
	}
	appendMenu(menu, mfString, 1, label)
	appendMenu(menu, mfString, 2, "Rescan")
	appendMenu(menu, mfSeparator, 0, "")
	appendMenu(menu, mfString, 3, "Quit")

	var pt winPoint
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(uintptr(a.hwnd))
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightButton,
		uintptr(pt.x), uintptr(pt.y), 0, uintptr(a.hwnd), 0)
	switch cmd {
	case 1:
		a.toggleWindow()
	case 2:
		a.act("btn:rescan")
	case 3:
		pDestroyWindow.Call(uintptr(a.hwnd))
	}
}

func appendMenu(menu, flags, id uintptr, label string) {
	ptr, err := syscall.UTF16PtrFromString(label)
	if err != nil {
		return
	}
	pAppendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(ptr)))
}

// registerHotkey claims Ctrl Alt P. A clash leaves the app usable, the About
// page reports it.
func (a *application) registerHotkey() bool {
	r, _, _ := pRegisterHotKey.Call(uintptr(a.hwnd), 1, modControl|modAlt, 'P')
	return r != 0
}
