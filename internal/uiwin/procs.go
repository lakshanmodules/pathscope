//go:build windows

// Package uiwin is the native Windows shell: one plain Win32 window, GDI
// drawing, native edit controls. No webview, no browser, no runtime.
package uiwin

import "syscall"

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	uxtheme  = syscall.NewLazyDLL("uxtheme.dll")

	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pShowWindow          = user32.NewProc("ShowWindow")
	pUpdateWindow        = user32.NewProc("UpdateWindow")
	pGetMessage          = user32.NewProc("GetMessageW")
	pPeekMessage         = user32.NewProc("PeekMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pPostMessage         = user32.NewProc("PostMessageW")
	pSendMessage         = user32.NewProc("SendMessageW")
	pBeginPaint          = user32.NewProc("BeginPaint")
	pEndPaint            = user32.NewProc("EndPaint")
	pGetClientRect       = user32.NewProc("GetClientRect")
	pInvalidateRect      = user32.NewProc("InvalidateRect")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pMoveWindow          = user32.NewProc("MoveWindow")
	pLoadCursor          = user32.NewProc("LoadCursorW")
	pLoadIcon            = user32.NewProc("LoadIconW")
	pGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	pSetFocus            = user32.NewProc("SetFocus")
	pGetFocus            = user32.NewProc("GetFocus")
	pSetTimer            = user32.NewProc("SetTimer")
	pKillTimer           = user32.NewProc("KillTimer")
	pRegisterHotKey      = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey    = user32.NewProc("UnregisterHotKey")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pGetKeyState         = user32.NewProc("GetKeyState")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pScreenToClient      = user32.NewProc("ScreenToClient")
	pAdjustWindowRectEx  = user32.NewProc("AdjustWindowRectEx")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenu          = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pSetWindowText       = user32.NewProc("SetWindowTextW")
	pGetWindowText       = user32.NewProc("GetWindowTextW")
	pGetWindowTextLength = user32.NewProc("GetWindowTextLengthW")
	pGetDpiForWindow     = user32.NewProc("GetDpiForWindow")
	pGetDpiForSystem     = user32.NewProc("GetDpiForSystem")
	pSetDpiAwareness     = user32.NewProc("SetProcessDpiAwarenessContext")
	pOpenClipboard       = user32.NewProc("OpenClipboard")
	pCloseClipboard      = user32.NewProc("CloseClipboard")
	pEmptyClipboard      = user32.NewProc("EmptyClipboard")
	pSetClipboardData    = user32.NewProc("SetClipboardData")
	pEnableWindow        = user32.NewProc("EnableWindow")
	pIsWindowVisible     = user32.NewProc("IsWindowVisible")
	pGetForegroundWindow = user32.NewProc("GetForegroundWindow")

	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pRectangle              = gdi32.NewProc("Rectangle")
	pEllipse                = gdi32.NewProc("Ellipse")
	pMoveToEx               = gdi32.NewProc("MoveToEx")
	pLineTo                 = gdi32.NewProc("LineTo")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetBkColor             = gdi32.NewProc("SetBkColor")
	pGetTextExtent          = gdi32.NewProc("GetTextExtentPoint32W")
	pDrawText               = gdi32.NewProc("DrawTextW")
	pCreateFont             = gdi32.NewProc("CreateFontW")
	pGetStockObject         = gdi32.NewProc("GetStockObject")
	pSaveDC                 = gdi32.NewProc("SaveDC")
	pRestoreDC              = gdi32.NewProc("RestoreDC")
	pIntersectClipRect      = gdi32.NewProc("IntersectClipRect")
	pAddFontMemResource     = gdi32.NewProc("AddFontMemResourceEx")
	pRemoveFontMemResource  = gdi32.NewProc("RemoveFontMemResourceEx")

	pDwmSetAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	pSetWindowTheme  = uxtheme.NewProc("SetWindowTheme")

	pGlobalAlloc   = kernel32.NewProc("GlobalAlloc")
	pGlobalLock    = kernel32.NewProc("GlobalLock")
	pGlobalUnlock  = kernel32.NewProc("GlobalUnlock")
	pGetModule     = kernel32.NewProc("GetModuleHandleW")
	pRtlMoveMemory = kernel32.NewProc("RtlMoveMemory")
	pCreateIconRes = user32.NewProc("CreateIconFromResourceEx")
)

// Window messages.
const (
	wmDestroy       = 0x0002
	wmSize          = 0x0005
	wmPaint         = 0x000F
	wmClose         = 0x0010
	wmEraseBkgnd    = 0x0014
	wmSetFocus      = 0x0007
	wmKillFocus     = 0x0008
	wmSettingChange = 0x001A
	wmGetMinMaxInfo = 0x0024
	wmTimer         = 0x0113
	wmCommand       = 0x0111
	wmKeyDown       = 0x0100
	wmSysKeyDown    = 0x0104
	wmChar          = 0x0102
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmMouseWheel    = 0x020A
	wmMouseLeave    = 0x02A3
	wmCtlColorEdit  = 0x0133
	wmHotkey        = 0x0312
	wmDpiChanged    = 0x02E0
	wmApp           = 0x8000
	wmTrayCallback  = wmApp + 1
	wmRefresh       = wmApp + 2
)

const (
	wsOverlappedWindow           = 0x00CF0000
	wsChild                      = 0x40000000
	wsVisible                    = 0x10000000
	wsVScroll                    = 0x00200000
	esLeft                       = 0x0000
	esMultiline                  = 0x0004
	esAutoVScroll                = 0x0040
	esAutoHScroll                = 0x0080
	esWantReturn                 = 0x1000
	swShow                       = 5
	swHide                       = 0
	cwUseDefault                 = 0x80000000
	swpNoZOrder                  = 0x0004
	swpNoActivate                = 0x0010
	idcArrow                     = 32512
	idiApplication               = 32512
	srcCopy                      = 0x00CC0020
	dtLeft                       = 0x0000
	dtCenter                     = 0x0001
	dtRight                      = 0x0002
	dtVCenter                    = 0x0004
	dtSingleLine                 = 0x0020
	dtWordBreak                  = 0x0010
	dtEndEllipsis                = 0x8000
	dtNoPrefix                   = 0x0800
	transparent                  = 1
	psSolid                      = 0
	nullPen                      = 8
	nullBrush                    = 5
	defaultCharset               = 1
	cleartypeQuality             = 5
	enChange                     = 0x0300
	emSetCueBanner               = 0x1501
	emSetLimitText               = 0x00C5
	nimAdd                       = 0
	nimDelete                    = 2
	nifMessage                   = 0x00000001
	nifIcon                      = 0x00000002
	nifTip                       = 0x00000004
	modAlt                       = 0x0001
	modControl                   = 0x0002
	tpmRightButton               = 0x0002
	tpmReturnCmd                 = 0x0100
	mfString                     = 0x00000000
	mfSeparator                  = 0x00000800
	gmemMoveable                 = 0x0002
	cfUnicodeText                = 13
	dwmwaUseImmersiveDarkMode    = 20
	dwmwaUseImmersiveDarkModeOld = 19
	dpiAwarenessPerMonitorV2     = 0xFFFFFFFFFFFFFFFC
	monitorDefaultToNearest      = 2
	vkTab                        = 0x09
	vkReturn                     = 0x0D
	vkEscape                     = 0x1B
	vkUp                         = 0x26
	vkDown                       = 0x28
	vkPrior                      = 0x21
	vkNext                       = 0x22
	vkF5                         = 0x74
	vkControl                    = 0x11
	vkMenu                       = 0x12
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     syscall.Handle
	hIcon         syscall.Handle
	hCursor       syscall.Handle
	hbrBackground syscall.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       syscall.Handle
}

type winMsg struct {
	hwnd     syscall.Handle
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       winPoint
	lPrivate uint32
}

type winPoint struct{ x, y int32 }

type winRect struct{ left, top, right, bottom int32 }

type paintStruct struct {
	hdc         syscall.Handle
	fErase      int32
	rcPaint     winRect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type sizeT struct{ cx, cy int32 }

type minMaxInfo struct {
	ptReserved     winPoint
	ptMaxSize      winPoint
	ptMaxPosition  winPoint
	ptMinTrackSize winPoint
	ptMaxTrackSize winPoint
}

type notifyIconData struct {
	cbSize           uint32
	hWnd             syscall.Handle
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            syscall.Handle
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     syscall.Handle
}
