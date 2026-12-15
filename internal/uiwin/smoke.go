//go:build windows

package uiwin

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"
	"unsafe"
)

// The smoke path is a hidden flag used by the Windows CI job: it creates the
// window, runs one real scan, writes what it saw and exits. It is not part of
// the interface.
const pmRemove = 0x0001

type smokeResult struct {
	OK              bool    `json:"ok"`
	ExitCode        int     `json:"exit_code"`
	Error           string  `json:"error,omitempty"`
	RanAt           string  `json:"ran_at"`
	AppVersion      string  `json:"app_version"`
	OS              string  `json:"os"`
	GoVersion       string  `json:"go_version"`
	WindowCreated   bool    `json:"window_created"`
	Hwnd            string  `json:"hwnd"`
	PaintMessages   int     `json:"paint_messages"`
	Panic           string  `json:"recovered_panic,omitempty"`
	PanicMessage    uint32  `json:"recovered_panic_message,omitempty"`
	PaintEarly      int     `json:"paint_early_returns"`
	ClientW         int     `json:"client_w"`
	ClientH         int     `json:"client_h"`
	WindowVisible   bool    `json:"window_visible"`
	StateReady      bool    `json:"state_ready"`
	Paints          int     `json:"paints"`
	PaintsAfterScan int     `json:"paints_after_scan"`
	DroveRefresh    bool    `json:"refresh_was_forced"`
	DPIScale        float64 `json:"dpi_scale"`
	ThemeDark       bool    `json:"theme_dark"`
	TrayIcon        bool    `json:"tray_icon_registered"`
	Hotkey          bool    `json:"hotkey_registered"`
	ScanDone        bool    `json:"scan_done"`
	ScanMS          int64   `json:"scan_ms"`
	PathEntries     int     `json:"path_entries"`
	CommandsTotal   int     `json:"commands_total"`
	CommandsFound   int     `json:"commands_found"`
	ShadowedCopies  int     `json:"shadowed_copies"`
	FirstCommand    string  `json:"first_command,omitempty"`
	FirstWinner     string  `json:"first_winner,omitempty"`
	FirstVersion    string  `json:"first_version,omitempty"`
	Report          string  `json:"report"`
}

// pump drains the message queue without blocking, so paints and the refresh
// messages the scan posts are handled while the smoke run waits.
func (a *application) pump() {
	for {
		var m winMsg
		r, _, _ := pPeekMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove)
		if r == 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (a *application) smokeResult(code int, errText string) *smokeResult {
	res := &smokeResult{
		ExitCode:        code,
		Error:           errText,
		RanAt:           time.Now().UTC().Format(time.RFC3339),
		AppVersion:      a.version,
		OS:              runtime.GOOS + "/" + runtime.GOARCH,
		GoVersion:       runtime.Version(),
		WindowCreated:   a.hwnd != 0,
		Hwnd:            fmt.Sprintf("0x%x", uintptr(a.hwnd)),
		PaintMessages:   a.paintMessages,
		Panic:           a.lastPanic,
		PanicMessage:    a.lastPanicMsg,
		PaintEarly:      a.paintEarly,
		ClientW:         a.lastCW,
		ClientH:         a.lastCH,
		StateReady:      a.st != nil,
		Paints:          a.paints,
		PaintsAfterScan: a.paintsAfterScan,
		DroveRefresh:    a.droveRefresh,
		DPIScale:        a.scale,
		TrayIcon:        a.tray,
		Hotkey:          a.hotkey,
	}
	if vis, _, _ := pIsWindowVisible.Call(uintptr(a.hwnd)); vis != 0 {
		res.WindowVisible = true
	}
	if a.st != nil {
		res.ThemeDark = a.st.DarkMode()
		if snap, scanning, _ := a.st.ScanSnapshot(); snap != nil {
			res.ScanDone = !scanning
			res.ScanMS = snap.Duration.Milliseconds()
			res.PathEntries = len(snap.Entries)
			res.CommandsTotal = len(snap.Commands)
			res.CommandsFound = snap.Found()
			res.ShadowedCopies = snap.Shadowed()
			for _, c := range snap.Commands {
				if len(c.Installs) == 0 {
					continue
				}
				res.FirstCommand = c.Name
				res.FirstWinner = c.Installs[0].Path
				res.FirstVersion = c.Installs[0].Version
				if res.FirstVersion == "" {
					res.FirstVersion = c.Installs[0].VersionNote
				}
				break
			}
			res.Report = a.st.Report()
		}
	}
	res.OK = code == 0
	return res
}

// writeSmoke records the outcome. It never fails the program on its own.
func (a *application) writeSmoke(code int, errText string) {
	if a.smokePath == "" {
		return
	}
	b, err := json.MarshalIndent(a.smokeResult(code, errText), "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(a.smokePath, b, 0o644)
}

// runSmoke waits for the window, the scan and a repaint that carries the scan
// result, then writes the file. Any of those missing is a failure, never a
// pass.
func (a *application) runSmoke() int {
	deadline := time.Now().Add(120 * time.Second)

	scanDone := false
	for time.Now().Before(deadline) {
		a.pump()
		if snap, scanning, _ := a.st.ScanSnapshot(); snap != nil && !scanning {
			scanDone = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !scanDone {
		a.writeSmoke(5, "the PATH scan did not finish within 120 s")
		return 5
	}

	// The repaint that carries the finished scan can land while the loop above
	// is still pumping, so wait for a paint that is newer than the scan being
	// done. If none arrives, drive the app's own refresh path once and wait for
	// that, and say which of the two happened.
	scanDoneAt := time.Now()
	base := a.paints
	painted := false
	for i := 0; i < 60 && time.Now().Before(deadline); i++ {
		a.pump()
		if a.lastPaint.After(scanDoneAt) {
			painted = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !painted {
		a.droveRefresh = true
		a.Repaint()
		scanDoneAt = time.Now()
		for i := 0; i < 100 && time.Now().Before(deadline); i++ {
			a.pump()
			if a.lastPaint.After(scanDoneAt) {
				painted = true
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	a.paintsAfterScan = a.paints - base

	if a.paintMessages == 0 {
		a.writeSmoke(4, "no WM_PAINT message was ever delivered, so Windows never asked the window to draw")
		return 4
	}
	if a.paints == 0 {
		a.writeSmoke(4, "a WM_PAINT arrived but the paint returned early, most likely a zero size client area")
		return 4
	}
	if !painted {
		a.writeSmoke(4, "no paint carried the finished scan, even after the app was asked to refresh")
		return 4
	}
	a.writeSmoke(0, "")
	return 0
}
