package app

import (
	"strings"
	"testing"
	"time"

	"pathscope/internal/scan"
	"pathscope/internal/tools"
)

// stubCanvas records that drawing happened and gives text a predictable size.
type stubCanvas struct{ ops int }

func (s *stubCanvas) FillRect(r Rect, c Color)                       { s.ops++ }
func (s *stubCanvas) FillRound(r Rect, radius int, c Color)          { s.ops++ }
func (s *stubCanvas) StrokeRound(r Rect, radius, width int, c Color) { s.ops++ }
func (s *stubCanvas) FillCircle(cx, cy, radius int, c Color)         { s.ops++ }
func (s *stubCanvas) Line(x1, y1, x2, y2, width int, c Color)        { s.ops++ }
func (s *stubCanvas) Text(text string, r Rect, t Text)               { s.ops++ }
func (s *stubCanvas) Clip(r Rect) func()                             { return func() {} }
func (s *stubCanvas) Measure(text string, t Text) (int, int) {
	size := t.Size
	if size == 0 {
		size = 11
	}
	return int(float64(len([]rune(text))) * size * 0.55), int(size * 1.35)
}

type stubHost struct{}

func (stubHost) RunBackground(fn func()) { fn() }
func (stubHost) Clipboard(string)        {}
func (stubHost) Repaint()                {}
func (stubHost) SetTitle(string)         {}

func fixture() *scan.Snapshot {
	return &scan.Snapshot{
		Platform: "windows",
		Started:  time.Now(),
		Duration: 1200 * time.Millisecond,
		Entries: []scan.Entry{
			{Index: 0, Expanded: `C:\Program Files\nodejs`, Source: scan.SourceMachine, Exists: true},
			{Index: 1, Expanded: `C:\Users\me\AppData\Roaming\npm`, Source: scan.SourceUser, Exists: true},
			{Index: 2, Expanded: `C:\Program Files\Git\cmd`, Source: scan.SourceMachine, Exists: false},
		},
		Commands: []scan.Command{
			{Name: "node", Installs: []scan.Install{
				{Path: `C:\Program Files\nodejs\node.exe`, EntryIndex: 0, Version: "v22.11.0"},
				{Path: `C:\Users\me\AppData\Roaming\npm\node.exe`, EntryIndex: 1, Version: "v18.20.4"},
			}},
			{Name: "php"},
			{Name: "git", Installs: []scan.Install{
				{Path: `C:\Program Files\Git\cmd\git.exe`, EntryIndex: 2, Version: "git version 2.44.0"},
			}},
		},
	}
}

func stateWithFixture(t *testing.T) *State {
	t.Helper()
	st := NewState(stubHost{}, "V0.10", "test")
	st.SetSize(900, 620)
	st.Scan = fixture()
	st.HotkeyOK = true
	return st
}

// TestPaintProducesEveryHit checks the layout wires up the controls the shell
// needs, on every section.
func TestPaintProducesEveryHit(t *testing.T) {
	st := stateWithFixture(t)
	c := &stubCanvas{}
	hits := Paint(c, st)
	ids := map[string]bool{}
	for _, h := range hits {
		ids[h.ID] = true
	}
	for _, want := range []string{"nav:0", "nav:1", "nav:2", "theme", "btn:rescan", "btn:copy", "cmd:0", "edit:extra"} {
		if !ids[want] {
			t.Errorf("commands view missing hit %q", want)
		}
	}
	if c.ops == 0 {
		t.Fatal("nothing was drawn")
	}

	st.SetSection(SecTools)
	st.SetTool(ToolDNS)
	hits = Paint(c, st)
	ids = map[string]bool{}
	for _, h := range hits {
		ids[h.ID] = true
	}
	for _, want := range []string{"pill:0", "pill:5", "edit:host", "btn:run:dns"} {
		if !ids[want] {
			t.Errorf("tools view missing hit %q", want)
		}
	}

	st.SetTool(ToolJSON)
	hits = Paint(c, st)
	ids = map[string]bool{}
	for _, h := range hits {
		ids[h.ID] = true
	}
	for _, want := range []string{"edit:json", "btn:format", "btn:minify"} {
		if !ids[want] {
			t.Errorf("json view missing hit %q", want)
		}
	}

	st.SetSection(SecAbout)
	hits = Paint(c, st)
	ids = map[string]bool{}
	for _, h := range hits {
		ids[h.ID] = true
	}
	if !ids["btn:copy"] {
		t.Error("about view missing the copy button")
	}
}

// TestHitsAreInsideTheWindow guards against layout that escapes the client
// area at the smallest supported size.
func TestHitsAreInsideTheWindow(t *testing.T) {
	st := stateWithFixture(t)
	st.SetSize(700, 480)
	c := &stubCanvas{}
	for _, section := range []int{SecCommands, SecTools, SecAbout} {
		st.SetSection(section)
		for _, h := range Paint(c, st) {
			if h.Rect.X < 0 || h.Rect.Y < 0 || h.Rect.X+h.Rect.W > 700 || h.Rect.Y+h.Rect.H > 480 {
				t.Errorf("section %d: hit %q escapes the window: %+v", section, h.ID, h.Rect)
			}
		}
	}
}

func TestReportListsCopies(t *testing.T) {
	st := stateWithFixture(t)
	report := st.Report()
	for _, want := range []string{"Pathscope report", "node: 2 found", "wins", "shadowed", "php: not found on PATH"} {
		if !strings.Contains(report, want) {
			t.Errorf("report missing %q:\n%s", want, report)
		}
	}
}

func TestActionSwitchesSectionAndTool(t *testing.T) {
	st := stateWithFixture(t)
	st.Action("nav:1")
	if st.Section != SecTools {
		t.Fatalf("section not switched: %d", st.Section)
	}
	st.Action("pill:3")
	if st.Tool != ToolTLS {
		t.Fatalf("tool not switched: %d", st.Tool)
	}
	st.Action("cmd:1")
	if st.SelCmd != 1 {
		t.Fatalf("selection not switched: %d", st.SelCmd)
	}
}

func TestThemeCyclesSystemLightDark(t *testing.T) {
	st := stateWithFixture(t)
	if st.ThemeName() != "System" {
		t.Fatalf("want System, got %s", st.ThemeName())
	}
	st.Action("theme")
	if st.ThemeName() != "Light" {
		t.Fatalf("want Light, got %s", st.ThemeName())
	}
	st.Action("theme")
	if st.ThemeName() != "Dark" {
		t.Fatalf("want Dark, got %s", st.ThemeName())
	}
	st.Action("theme")
	if st.ThemeName() != "System" {
		t.Fatalf("want System again, got %s", st.ThemeName())
	}
}

func TestToolResultIsStored(t *testing.T) {
	st := stateWithFixture(t)
	st.Results[ToolJSON] = &tools.Result{Note: "Valid", Tone: tools.ToneGood}
	if _, ok := st.Result(ToolJSON); !ok {
		t.Fatal("result not stored")
	}
}
