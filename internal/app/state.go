package app

import (
	"fmt"
	"strings"
	"sync"

	"pathscope/internal/scan"
	"pathscope/internal/tools"
)

// Sections and tools are addressed by index so number keys and the rail share
// one source of truth.
const (
	SecCommands = iota
	SecTools
	SecAbout
)

const (
	ToolIP = iota
	ToolDNS
	ToolPing
	ToolTLS
	ToolJSON
	ToolPort
)

var (
	SectionNames = []string{"Commands", "Tools", "About"}
	ToolNames    = []string{"IP", "DNS", "Ping", "TLS", "JSON", "Port"}
	ToolHints    = []string{
		"This machine's addresses",
		"Resolve a name",
		"ICMP echo",
		"Certificate expiry",
		"Format or validate",
		"Who is listening",
	}
)

// Watchlist is the set of commands the scanner looks for. It is deliberately
// fixed and short so a full scan finishes in about a second.
var Watchlist = []string{
	"node", "npm", "npx", "yarn", "pnpm", "bun", "deno",
	"php", "composer", "python", "python3", "py", "pip",
	"git", "go", "java", "docker", "kubectl", "gh", "code",
	"ffmpeg", "rg", "curl", "wsl", "aws", "az", "dotnet", "cargo",
}

// Rect is in device independent pixels (96 per inch).
type Rect struct{ X, Y, W, H int }

func (r Rect) In(x, y int) bool {
	return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

func (r Rect) Inset(n int) Rect { return Rect{r.X + n, r.Y + n, r.W - 2*n, r.H - 2*n} }

// Text is one run of text drawn inside a box.
type Text struct {
	Size     float64
	Weight   int // 400, 500, 600
	Mono     bool
	Color    Color
	Align    int
	Ellipsis bool
	Wrap     bool
	VCenter  bool
}

const (
	AlignLeft = iota
	AlignCenter
	AlignRight
)

// Canvas is everything the painter needs from a drawing surface. Coordinates
// are device independent; each backend scales them.
type Canvas interface {
	FillRect(r Rect, c Color)
	FillRound(r Rect, radius int, c Color)
	StrokeRound(r Rect, radius, width int, c Color)
	FillCircle(cx, cy, radius int, c Color)
	Line(x1, y1, x2, y2, width int, c Color)
	Text(s string, r Rect, t Text)
	Measure(s string, t Text) (w, h int)
	Clip(r Rect) func()
}

// Hit kinds tell the shell what to do with a rectangle.
const (
	KindNone = iota
	KindButton
	KindRow
	KindNav
	KindPill
	KindEdit
	KindEditMulti
)

// Hit is one interactive rectangle produced by painting.
type Hit struct {
	ID          string
	Rect        Rect
	Kind        int
	Value       string
	Placeholder string
	Mono        bool
	Size        float64
}

// Host is what the state needs from the window that owns it.
type Host interface {
	RunBackground(fn func())
	Clipboard(text string)
	Repaint()
	SetTitle(sub string)
}

// State is the whole interface model. It is guarded by mu because scans and
// tool runs finish on a background goroutine.
type State struct {
	mu sync.Mutex

	h    Host
	Dark bool

	Version string
	Built   string

	Section int
	Tool    int
	Theme   int // 0 system, 1 light, 2 dark

	Scan     *scan.Snapshot
	Scanning bool
	Progress string

	SelCmd int

	ScrollList   int
	ScrollDetail int
	MaxList      int
	MaxDetail    int

	Hover string
	Focus int
	focus []string

	Host_    string
	PortText string
	ExtraCmd string
	JSONText string

	Results  map[int]*tools.Result
	Running  map[int]bool
	JSONNote string

	Status   string
	HotkeyOK bool

	Width, Height int
	hits          []Hit
}

// NewState returns a state wired to a host.
func NewState(h Host, version, built string) *State {
	return &State{
		h:        h,
		Version:  version,
		Built:    built,
		Results:  map[int]*tools.Result{},
		Running:  map[int]bool{},
		Host_:    "example.com",
		PortText: "3000",
		Status:   "Ready",
		Theme:    0,
	}
}

// Lock and Unlock expose the guard so a shell can hold it while painting.
func (st *State) Lock()   { st.mu.Lock() }
func (st *State) Unlock() { st.mu.Unlock() }

// SetDark sets the effective mode after the shell resolves System.
func (st *State) SetDark(d bool) { st.mu.Lock(); st.Dark = d; st.mu.Unlock() }

// SetTheme sets the mode index: 0 system, 1 light, 2 dark.
func (st *State) SetTheme(i int) {
	st.mu.Lock()
	st.Theme = ((i % 3) + 3) % 3
	st.mu.Unlock()
}

// SetSection moves to a section.
func (st *State) SetSection(i int) {
	st.mu.Lock()
	if i >= 0 && i < len(SectionNames) {
		st.Section = i
	}
	st.mu.Unlock()
}

// SetTool moves to a tool.
func (st *State) SetTool(i int) {
	st.mu.Lock()
	if i >= 0 && i < len(ToolNames) {
		st.Tool = i
	}
	st.mu.Unlock()
}

// SetHotkeyOK records whether the global hotkey was registered.
func (st *State) SetHotkeyOK(ok bool) { st.mu.Lock(); st.HotkeyOK = ok; st.mu.Unlock() }

// SelectCommand selects a command by name.
func (st *State) SelectCommand(name string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.Scan == nil {
		return
	}
	for i := range st.Scan.Commands {
		if st.Scan.Commands[i].Name == name {
			st.SelCmd = i
			return
		}
	}
}

// DarkMode reports the effective mode.
func (st *State) DarkMode() bool { st.mu.Lock(); defer st.mu.Unlock(); return st.Dark }

// HoverAt records which rectangle the pointer is over.
func (st *State) HoverAt(x, y int) {
	st.mu.Lock()
	prev := st.Hover
	st.Hover = ""
	for i := len(st.hits) - 1; i >= 0; i-- {
		if st.hits[i].Rect.In(x, y) {
			st.Hover = st.hits[i].ID
			break
		}
	}
	changed := prev != st.Hover
	st.mu.Unlock()
	if changed {
		st.h.Repaint()
	}
}

// HitAt returns the topmost hit at a point.
func (st *State) HitAt(x, y int) (Hit, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	for i := len(st.hits) - 1; i >= 0; i-- {
		if st.hits[i].Rect.In(x, y) {
			return st.hits[i], true
		}
	}
	return Hit{}, false
}

// HoverID reports the current hover id.
func (st *State) HoverID() string { st.mu.Lock(); defer st.mu.Unlock(); return st.Hover }

// FocusNext moves keyboard focus through the focusable rectangles.
func (st *State) FocusNext(back bool) {
	st.mu.Lock()
	if len(st.focus) == 0 {
		st.mu.Unlock()
		return
	}
	if back {
		st.Focus = (st.Focus - 1 + len(st.focus)) % len(st.focus)
	} else {
		st.Focus = (st.Focus + 1) % len(st.focus)
	}
	id := st.focus[st.Focus]
	st.mu.Unlock()
	st.h.Repaint()
	_ = id
}

// FocusID returns the id currently focused.
func (st *State) FocusID() string {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.Focus < 0 || st.Focus >= len(st.focus) {
		return ""
	}
	return st.focus[st.Focus]
}

// ScrollBy moves a pane's scroll offset.
func (st *State) ScrollBy(pane string, delta int) {
	st.mu.Lock()
	switch pane {
	case "list":
		st.ScrollList = clamp(st.ScrollList+delta, 0, st.MaxList)
	case "detail":
		st.ScrollDetail = clamp(st.ScrollDetail+delta, 0, st.MaxDetail)
	}
	st.mu.Unlock()
	st.h.Repaint()
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// SetSize records the client size in device independent pixels.
func (st *State) SetSize(w, h int) {
	st.mu.Lock()
	st.Width, st.Height = w, h
	st.mu.Unlock()
}

// EffectiveDark resolves System against the OS setting.
func (st *State) EffectiveDark(osDark bool) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	switch st.Theme {
	case 1:
		return false
	case 2:
		return true
	}
	return osDark
}

// ThemeName is the label shown beside the theme button.
func (st *State) ThemeName() string {
	st.mu.Lock()
	defer st.mu.Unlock()
	return [...]string{"System", "Light", "Dark"}[st.Theme%3]
}

// Action runs the interaction for a hit id. It is the single entry point for
// clicks, Enter on a focused control and keyboard shortcuts.
func (st *State) Action(id string) {
	switch {
	case id == "":
		return
	case id == "theme":
		st.mu.Lock()
		st.Theme = (st.Theme + 1) % 3
		st.mu.Unlock()
		st.h.Repaint()
	case strings.HasPrefix(id, "nav:"):
		n := atoi(id[4:])
		st.mu.Lock()
		st.Section = n
		st.ScrollDetail = 0
		st.ScrollList = 0
		st.mu.Unlock()
		st.h.Repaint()
	case strings.HasPrefix(id, "pill:"):
		n := atoi(id[5:])
		st.mu.Lock()
		st.Tool = n
		st.ScrollDetail = 0
		st.mu.Unlock()
		st.ensureTool(n)
		st.h.Repaint()
	case strings.HasPrefix(id, "cmd:"):
		n := atoi(id[4:])
		st.mu.Lock()
		st.SelCmd = n
		st.ScrollDetail = 0
		st.mu.Unlock()
		st.h.Repaint()
	case id == "btn:rescan":
		st.StartScan()
	case id == "btn:copy":
		st.h.Clipboard(st.Report())
		st.note("Report copied to the clipboard")
	case id == "btn:copyresult":
		st.copyResult()
	case id == "btn:run:ip", id == "btn:run:dns", id == "btn:run:ping",
		id == "btn:run:tls", id == "btn:run:json", id == "btn:run:port":
		st.runTool(st.Tool)
	case id == "btn:format":
		st.formatJSON(false)
	case id == "btn:minify":
		st.formatJSON(true)
	}
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return n
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// note writes the status line.
func (st *State) note(s string) {
	st.mu.Lock()
	st.Status = s
	st.mu.Unlock()
	st.h.Repaint()
}

// SetJSONText stores the JSON box contents as the user types.
func (st *State) SetJSONText(s string) { st.mu.Lock(); st.JSONText = s; st.mu.Unlock() }

// JSONValue returns the JSON box contents.
func (st *State) JSONValue() string { st.mu.Lock(); defer st.mu.Unlock(); return st.JSONText }

// MoveSelection walks the command list.
func (st *State) MoveSelection(d int) {
	st.mu.Lock()
	if st.Scan != nil && len(st.Scan.Commands) > 0 {
		st.SelCmd = clamp(st.SelCmd+d, 0, len(st.Scan.Commands)-1)
		st.ScrollDetail = 0
	}
	st.mu.Unlock()
	st.h.Repaint()
}

// SetExtraCmd records the "check another command" field.
func (st *State) SetExtraCmd(s string) { st.mu.Lock(); st.ExtraCmd = s; st.mu.Unlock() }

// SetHostField records the host input.
func (st *State) SetHostField(s string) { st.mu.Lock(); st.Host_ = s; st.mu.Unlock() }

// SetPortField records the port input.
func (st *State) SetPortField(s string) { st.mu.Lock(); st.PortText = s; st.mu.Unlock() }

// Values returns the current field values.
func (st *State) Values() (host, port, extra string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.Host_, st.PortText, st.ExtraCmd
}

// StartScan reads PATH and probes every command on the watchlist.
func (st *State) StartScan() {
	st.mu.Lock()
	if st.Scanning {
		st.mu.Unlock()
		return
	}
	st.Scanning = true
	st.Progress = "reading PATH"
	names := append([]string{}, Watchlist...)
	if extra := strings.TrimSpace(st.ExtraCmd); extra != "" {
		names = append(names, extra)
	}
	st.mu.Unlock()
	st.h.Repaint()

	st.h.RunBackground(func() {
		snap := scan.Scan(names, func(done, total int, name string) {
			st.mu.Lock()
			st.Progress = fmt.Sprintf("%d of %d, %s", done, total, name)
			st.mu.Unlock()
			st.h.Repaint()
		})
		st.mu.Lock()
		st.Scan = snap
		st.Scanning = false
		st.Progress = ""
		if st.SelCmd >= len(snap.Commands) {
			st.SelCmd = 0
		}
		st.Status = snap.Summary()
		st.mu.Unlock()
		st.h.Repaint()
	})
}

// ensureTool runs a tool the first time it is opened.
func (st *State) ensureTool(i int) {
	if i == ToolJSON {
		return
	}
	st.mu.Lock()
	_, done := st.Results[i]
	running := st.Running[i]
	st.mu.Unlock()
	if done || running {
		return
	}
	if i == ToolIP || i == ToolDNS || i == ToolPing || i == ToolTLS || i == ToolPort {
		st.runTool(i)
	}
}

// runTool executes the selected tool on a background goroutine.
func (st *State) runTool(i int) {
	st.mu.Lock()
	if st.Running[i] {
		st.mu.Unlock()
		return
	}
	st.Running[i] = true
	host, port := st.Host_, st.PortText
	prev := st.Results[i]
	st.mu.Unlock()
	st.h.Repaint()

	st.h.RunBackground(func() {
		var res *tools.Result
		switch i {
		case ToolIP:
			res = tools.LocalIPs()
		case ToolDNS:
			res = tools.LookupDNS(host)
		case ToolPing:
			res = tools.Ping(host, 4)
		case ToolTLS:
			res = tools.TLSCheck(host)
		case ToolPort:
			res = tools.Listeners(port)
		}
		st.mu.Lock()
		st.Running[i] = false
		if res != nil {
			st.Results[i] = res
		} else if prev != nil {
			st.Results[i] = prev
		}
		st.mu.Unlock()
		st.h.Repaint()
	})
}

// formatJSON formats the JSON text handed in by the shell and stores the
// result for display. The shell rewrites the edit box from the returned text.
func (st *State) formatJSON(minify bool) {
	in := st.JSONValue()
	out, res := tools.FormatJSON(in, minify)
	st.mu.Lock()
	st.Results[ToolJSON] = res
	if out != "" {
		st.JSONText = out
	}
	st.JSONNote = res.Note
	st.mu.Unlock()
	st.h.Repaint()
}

// Result returns a tool result for painting.
func (st *State) Result(i int) (*tools.Result, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	r, ok := st.Results[i]
	return r, ok
}

// RunningTool reports whether a tool is mid run.
func (st *State) RunningTool(i int) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.Running[i]
}

// ScanSnapshot returns the current scan.
func (st *State) ScanSnapshot() (*scan.Snapshot, bool, string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.Scan, st.Scanning, st.Progress
}

// copyResult copies the visible tool result as plain text.
func (st *State) copyResult() {
	st.mu.Lock()
	r := st.Results[st.Tool]
	st.mu.Unlock()
	if r == nil {
		st.note("Nothing to copy yet")
		return
	}
	st.h.Clipboard(r.Plain())
	st.note("Result copied to the clipboard")
}

// Report renders the whole scan as plain text for the clipboard.
func (st *State) Report() string {
	st.mu.Lock()
	snap := st.Scan
	st.mu.Unlock()
	var b strings.Builder
	b.WriteString("Pathscope report\n")
	if snap == nil {
		b.WriteString("No scan has finished yet.\n")
		return b.String()
	}
	b.WriteString(snap.Summary())
	b.WriteString("\n\nPATH order\n")
	for _, e := range snap.Entries {
		mark := " "
		if !e.Exists {
			mark = "!"
		}
		fmt.Fprintf(&b, "%2d %s %-7s %s\n", e.Index+1, mark, e.Source.String(), e.Expanded)
	}
	b.WriteString("\nCommands\n")
	for _, c := range snap.Commands {
		if len(c.Installs) == 0 {
			fmt.Fprintf(&b, "\n%s: not found on PATH\n", c.Name)
			continue
		}
		fmt.Fprintf(&b, "\n%s: %d found, runs from entry %d\n", c.Name, len(c.Installs), c.Installs[0].EntryIndex+1)
		for i, in := range c.Installs {
			state := "shadowed"
			if i == 0 {
				state = "wins"
			}
			v := in.Version
			if v == "" {
				v = in.VersionNote
			}
			fmt.Fprintf(&b, "  %-8s entry %2d  %s  %s\n", state, in.EntryIndex+1, v, in.Path)
		}
	}
	return b.String()
}
