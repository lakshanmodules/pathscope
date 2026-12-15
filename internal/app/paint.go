package app

import (
	"fmt"
	"strconv"
	"strings"

	"pathscope/internal/tools"
)

// Geometry constants. One 4 point rhythm, as in the DevLang kit.
const (
	topBarH  = 52
	railW    = 160
	statusH  = 30
	pad      = 20
	rowH     = 52
	btnH     = 28
	pillH    = 30
	radius   = 8
	radiusLg = 12
)

type painter struct {
	c     Canvas
	st    *State
	t     Theme
	hits  []Hit
	focus []string
}

// Paint draws the whole window and returns the interactive rectangles.
func Paint(c Canvas, st *State) []Hit {
	p := &painter{c: c, st: st, t: ThemeFor(st.Dark)}
	w, h := st.Width, st.Height
	if w < 320 || h < 240 {
		return nil
	}

	p.fill(Rect{0, 0, w, h}, p.t.Bg)

	rail := Rect{0, topBarH, railW, h - topBarH - statusH}
	content := Rect{railW, topBarH, w - railW, h - topBarH - statusH}
	status := Rect{0, h - statusH, w, statusH}

	p.topBar(Rect{0, 0, w, topBarH})
	p.rail(rail)
	p.statusBar(status)

	switch st.Section {
	case SecCommands:
		p.commands(content)
	case SecTools:
		p.toolsSection(content)
	case SecAbout:
		p.aboutSection(content)
	}

	st.mu.Lock()
	st.hits = p.hits
	st.focus = p.focus
	if st.Focus >= len(p.focus) {
		st.Focus = 0
	}
	st.mu.Unlock()
	return p.hits
}

func (p *painter) add(h Hit) {
	p.hits = append(p.hits, h)
	switch h.Kind {
	case KindButton, KindPill, KindEdit, KindEditMulti:
		p.focus = append(p.focus, h.ID)
	}
}

func (p *painter) fill(r Rect, c Color)           { p.c.FillRect(r, c) }
func (p *painter) round(r Rect, rad int, c Color) { p.c.FillRound(r, rad, c) }
func (p *painter) text(s string, r Rect, t Text)  { p.c.Text(s, r, t) }
func (p *painter) line(x1, y1, x2, y2, w int, c Color) {
	p.c.Line(x1, y1, x2, y2, w, c)
}
func (p *painter) m(s string, t Text) int { w, _ := p.c.Measure(s, t); return w }
func (p *painter) hover(id string) bool   { return p.st.Hover == id }
func (p *painter) focused(id string) bool { return p.st.FocusID() == id }

// btnW is the width a button needs for its label.
func (p *painter) btnW(label string) int {
	w := p.m(label, Text{Size: 12, Weight: 500}) + 28
	if w < 64 {
		w = 64
	}
	return w
}

// button draws a pill button and registers it.
func (p *painter) button(id, label string, x, y int, primary bool) Rect {
	st := Text{Size: 12, Weight: 500, Align: AlignCenter, VCenter: true}
	r := Rect{x, y, p.btnW(label), btnH}
	bg, fg := p.t.Surface, p.t.Text
	border := p.t.Border
	if primary {
		bg, fg, border = p.t.Accent, p.t.OnAccent, p.t.Accent
		if p.hover(id) {
			bg = p.t.AccentText
		}
	} else if p.hover(id) {
		bg = p.t.Surface2
	}
	p.round(r, radius, bg)
	p.c.StrokeRound(r, radius, 1, border)
	st.Color = fg
	p.text(label, r, st)
	if p.focused(id) {
		p.c.StrokeRound(r.Inset(-3), radius+3, 2, p.t.Accent)
	}
	p.add(Hit{ID: id, Rect: r, Kind: KindButton})
	return r
}

func (p *painter) topBar(r Rect) {
	p.fill(r, p.t.Bg)
	p.line(0, r.H-1, r.W, r.H-1, 1, p.t.Border)

	// Mark: a rounded tile with a path glyph, drawn from primitives.
	mark := Rect{pad, 15, 22, 22}
	p.round(mark, 6, p.t.Accent)
	p.line(mark.X+5, mark.Y+15, mark.X+9, mark.Y+7, 2, p.t.OnAccent)
	p.line(mark.X+9, mark.Y+7, mark.X+14, mark.Y+13, 2, p.t.OnAccent)
	p.line(mark.X+14, mark.Y+13, mark.X+18, mark.Y+7, 2, p.t.OnAccent)

	p.text("Pathscope", Rect{pad + 32, 10, 260, 20},
		Text{Size: 14, Weight: 600, Color: p.t.Text})
	p.text("a KStudio tool", Rect{pad + 32, 29, 260, 14},
		Text{Size: 10.5, Color: p.t.Faint})

	// Theme control: one icon button with the mode name beside it.
	btn := Rect{r.W - pad - 28, 12, 28, 28}
	p.round(btn, radius, p.t.Bg)
	if p.hover("theme") {
		p.round(btn, radius, p.t.Surface2)
	}
	p.c.StrokeRound(btn, radius, 1, p.t.Border)
	cx, cy := btn.X+14, btn.Y+14
	switch p.st.Theme {
	case 0: // system: half filled circle
		p.c.FillCircle(cx, cy, 6, p.t.Faint)
		p.c.FillCircle(cx, cy, 4, p.t.Bg)
		p.c.FillCircle(cx-2, cy, 4, p.t.Text)
	case 1: // light: filled circle
		p.c.FillCircle(cx, cy, 5, p.t.Text)
	case 2: // dark: crescent
		p.c.FillCircle(cx, cy, 6, p.t.Text)
		p.c.FillCircle(cx+3, cy-2, 5, p.t.Bg)
	}
	if p.focused("theme") {
		p.c.StrokeRound(btn.Inset(-3), radius+3, 2, p.t.Accent)
	}
	p.add(Hit{ID: "theme", Rect: btn, Kind: KindButton})
	label := p.st.ThemeName()
	lw := p.m(label, Text{Size: 10.5})
	p.text(label, Rect{btn.X - lw - 8, 12, lw, 28},
		Text{Size: 10.5, Color: p.t.Faint, Align: AlignRight, VCenter: true})
}

func (p *painter) rail(r Rect) {
	p.fill(r, p.t.Rail)
	p.line(r.W-1, r.Y, r.W-1, r.Y+r.H, 1, p.t.Border)

	y := r.Y + 16
	for i, name := range SectionNames {
		item := Rect{12, y, r.W - 24, 36}
		id := "nav:" + strconv.Itoa(i)
		active := p.st.Section == i
		if active {
			p.round(item, radius, p.t.AccentSoft)
			p.round(Rect{item.X, item.Y + 9, 3, 18}, 2, p.t.Accent)
		} else if p.hover(id) {
			p.round(item, radius, p.t.Surface)
		}
		col := p.t.Muted
		weight := 500
		if active {
			col = p.t.AccentText
			weight = 600
		}
		p.text(name, Rect{item.X + 14, item.Y, item.W - 44, item.H},
			Text{Size: 13, Weight: weight, Color: col, VCenter: true})
		p.text(strconv.Itoa(i+1), Rect{item.X + item.W - 26, item.Y, 18, item.H},
			Text{Size: 10.5, Color: p.t.Faint, Align: AlignRight, VCenter: true})
		p.add(Hit{ID: id, Rect: item, Kind: KindNav})
		y += 40
	}

	// Footer: what the last scan cost.
	snap, scanning, progress := p.st.ScanSnapshot()
	foot := Rect{16, r.Y + r.H - 56, r.W - 32, 40}
	line1, line2 := "No scan yet", ""
	switch {
	case scanning:
		line1, line2 = "Scanning", progress
	case snap != nil:
		line1 = fmt.Sprintf("%d commands", len(snap.Commands))
		line2 = fmt.Sprintf("%d PATH entries, %s", len(snap.Entries), snap.Elapsed())
	}
	p.text(line1, Rect{foot.X, foot.Y, foot.W, 16},
		Text{Size: 10.5, Weight: 500, Color: p.t.Muted})
	p.text(line2, Rect{foot.X, foot.Y + 16, foot.W, 16},
		Text{Size: 10, Color: p.t.Faint, Ellipsis: true})
	if p.st.HotkeyOK {
		p.text("Ctrl Alt P to summon", Rect{foot.X, r.Y + r.H - 16, foot.W, 14},
			Text{Size: 10, Color: p.t.Faint, Ellipsis: true})
	}
}

func (p *painter) statusBar(r Rect) {
	p.fill(r, p.t.Bg)
	p.line(0, r.Y, r.W, r.Y, 1, p.t.Border)
	p.text(p.st.Status, Rect{pad, r.Y, r.W - 260, r.H},
		Text{Size: 10.5, Color: p.t.Muted, VCenter: true, Ellipsis: true})
	p.text("Local only. Nothing is uploaded.", Rect{r.W - 240 - pad, r.Y, 240, r.H},
		Text{Size: 10.5, Color: p.t.Faint, Align: AlignRight, VCenter: true})
}

// ----------------------------------------------------------------- commands

func (p *painter) commands(r Rect) {
	head := Rect{r.X, r.Y, r.W, 60}
	p.text("Commands", Rect{head.X + pad, head.Y + 14, 300, 22},
		Text{Size: 16, Weight: 600, Color: p.t.Text})
	p.text("Every copy on PATH, which one runs, and why.", Rect{head.X + pad, head.Y + 36, 460, 16},
		Text{Size: 11, Color: p.t.Muted})

	right := r.X + r.W - pad
	copyW := p.btnW("Copy report")
	scanW := p.btnW("Rescan")
	p.button("btn:copy", "Copy report", right-copyW, head.Y+16, false)
	p.button("btn:rescan", "Rescan", right-copyW-8-scanW, head.Y+16, true)

	body := Rect{r.X, r.Y + 60, r.W, r.H - 60}
	listW := 244
	if body.W < 620 {
		listW = 220
	}
	list := Rect{body.X, body.Y, listW, body.H}
	detail := Rect{body.X + listW, body.Y, body.W - listW, body.H}
	p.line(detail.X, body.Y, detail.X, body.Y+body.H, 1, p.t.Border)
	p.cmdList(list)
	p.cmdDetail(detail)
}

func (p *painter) cmdList(r Rect) {
	snap, scanning, _ := p.st.ScanSnapshot()
	restore := p.c.Clip(r)
	defer restore()

	// Search field sits under the list, so the list keeps the height.
	extra := Rect{r.X + 12, r.Y + r.H - 12 - 30, r.W - 24, 30}
	listArea := Rect{r.X, r.Y + 8, r.W, r.H - 8 - 50}

	if snap == nil {
		msg := "Reading PATH"
		if !scanning {
			msg = "Nothing scanned yet"
		}
		p.text(msg, Rect{listArea.X + 16, listArea.Y + 16, listArea.W - 32, 20},
			Text{Size: 12, Color: p.t.Muted})
		if scanning {
			for i := 0; i < 6; i++ {
				yy := listArea.Y + 48 + i*rowH
				p.round(Rect{listArea.X + 16, yy + 12, 90, 10}, 5, p.t.Surface2)
				p.round(Rect{listArea.X + 16, yy + 30, 150, 8}, 4, p.t.Surface2)
			}
		}
		p.editBox(extra, "edit:extra", "Add a command", p.st.ExtraCmd, false, 12)
		return
	}

	y := listArea.Y - p.st.ScrollList
	contentH := len(snap.Commands) * rowH
	for i := range snap.Commands {
		c := &snap.Commands[i]
		row := Rect{listArea.X + 8, y, listArea.W - 16, rowH}
		if row.Y+row.H > listArea.Y && row.Y < listArea.Y+listArea.H {
			id := "cmd:" + strconv.Itoa(i)
			active := p.st.SelCmd == i
			if active {
				p.round(row.Inset(0), radius, p.t.AccentSoft)
				p.round(Rect{row.X, row.Y + 12, 3, row.H - 24}, 2, p.t.Accent)
			} else if p.hover(id) {
				p.round(row.Inset(0), radius, p.t.Surface2)
			}
			nameCol := p.t.Text
			if active {
				nameCol = p.t.AccentText
			}
			p.text(c.Name, Rect{row.X + 14, row.Y + 9, row.W - 70, 18},
				Text{Size: 13, Weight: 500, Mono: true, Color: nameCol})
			p.text(c.ShortPath(), Rect{row.X + 14, row.Y + 28, row.W - 30, 15},
				Text{Size: 10.5, Mono: true, Color: p.t.Faint, Ellipsis: true})
			badgeTone := p.t.Muted
			switch {
			case len(c.Installs) == 0:
				badgeTone = p.t.Bad
			case len(c.Installs) > 1:
				badgeTone = p.t.Warn
			}
			p.text(c.BadgeText(), Rect{row.X + row.W - 56, row.Y + 9, 44, 18},
				Text{Size: 10.5, Weight: 500, Mono: true, Color: badgeTone, Align: AlignRight})
			p.add(Hit{ID: id, Rect: row, Kind: KindRow})
		}
		y += rowH
	}
	p.scrollbar(listArea, contentH, p.st.ScrollList)
	p.st.MaxList = clamp(contentH-listArea.H, 0, contentH)
	p.editBox(extra, "edit:extra", "Add a command", p.st.ExtraCmd, false, 12)
}

func (p *painter) cmdDetail(r Rect) {
	snap, scanning, _ := p.st.ScanSnapshot()
	if snap == nil || len(snap.Commands) == 0 {
		p.empty(Rect{r.X, r.Y, r.W, r.H}, "Reading the machine",
			"PATH entries and installs will appear here.")
		_ = scanning
		return
	}
	sel := p.st.SelCmd
	if sel < 0 || sel >= len(snap.Commands) {
		sel = 0
	}
	c := &snap.Commands[sel]

	restore := p.c.Clip(r)
	defer restore()
	x := r.X + pad
	w := r.W - pad*2
	y := r.Y + 18 - p.st.ScrollDetail

	p.text(c.Name, Rect{x, y, w, 24}, Text{Size: 17, Weight: 600, Mono: true, Color: p.t.Text})
	y += 26
	p.text(c.SummaryLine(), Rect{x, y, w, 18}, Text{Size: 11, Color: p.t.Muted})
	y += 30

	if len(c.Installs) == 0 {
		p.text("Not found on this machine.", Rect{x, y, w, 20},
			Text{Size: 12, Weight: 500, Color: p.t.Warn})
		y += 24
		p.text("No folder on PATH holds it. Install it, or add its folder to PATH, then rescan.",
			Rect{x, y, w, 36}, Text{Size: 11, Color: p.t.Muted, Wrap: true})
		p.st.MaxDetail = 0
		return
	}

	win := c.Installs[0]
	card := Rect{x, y, w, 84}
	p.round(card, radiusLg, p.t.Surface2)
	p.c.StrokeRound(card, radiusLg, 1, p.t.Border)
	p.round(Rect{card.X, card.Y + 12, 3, card.H - 24}, 2, p.t.Accent)
	p.text("RUNS", Rect{card.X + 16, card.Y + 12, 60, 14},
		Text{Size: 9.5, Weight: 600, Color: p.t.Accent})
	ver := win.Version
	if ver == "" {
		ver = win.VersionNote
	}
	p.text(ver, Rect{card.X + card.W - 160, card.Y + 10, 144, 16},
		Text{Size: 10.5, Mono: true, Color: p.t.Muted, Align: AlignRight})
	p.text(win.Path, Rect{card.X + 16, card.Y + 30, card.W - 32, 18},
		Text{Size: 11.5, Mono: true, Color: p.t.Text, Ellipsis: true})
	p.text(fmt.Sprintf("First match on PATH, entry %d of %d.", win.EntryIndex+1, len(snap.Entries)),
		Rect{card.X + 16, card.Y + 52, card.W - 32, 16},
		Text{Size: 10.5, Color: p.t.Muted})
	y += card.H + 22

	p.text("PATH ORDER", Rect{x, y, w, 14},
		Text{Size: 9.5, Weight: 600, Color: p.t.Faint})
	y += 20

	holds := map[int]int{}
	for i, in := range c.Installs {
		holds[in.EntryIndex] = i
	}
	for _, e := range snap.Entries {
		row := Rect{x, y, w, 26}
		i, isCopy := holds[e.Index]
		if isCopy {
			p.round(row, 6, p.t.Surface)
			p.c.StrokeRound(row, 6, 1, p.t.Border)
		}
		col := p.t.Muted
		if isCopy {
			col = p.t.Text
		}
		p.text(strconv.Itoa(e.Index+1), Rect{row.X + 4, row.Y, 22, row.H},
			Text{Size: 10, Mono: true, Color: p.t.Faint, Align: AlignRight, VCenter: true})
		p.text(e.Source.Short(), Rect{row.X + 32, row.Y, 56, row.H},
			Text{Size: 9.5, Color: p.t.Faint, VCenter: true})
		verW := 0
		if isCopy {
			verW = 78
		}
		p.text(e.Expanded, Rect{row.X + 92, row.Y, row.W - 92 - verW - 66, row.H},
			Text{Size: 10.5, Mono: true, Color: col, Ellipsis: true, VCenter: true})
		if isCopy {
			in := c.Installs[i]
			v := in.Version
			if v == "" {
				v = in.VersionNote
			}
			if v == "" {
				v = "no version"
			}
			p.text(v, Rect{row.X + row.W - 150, row.Y, 84, row.H},
				Text{Size: 10, Mono: true, Color: p.t.Muted, Align: AlignRight, VCenter: true, Ellipsis: true})
			tone := p.t.Warn
			label := "shadowed"
			if i == 0 {
				tone = p.t.Accent
				label = "wins"
			}
			p.text(label, Rect{row.X + row.W - 62, row.Y, 54, row.H},
				Text{Size: 9.5, Weight: 600, Color: tone, Align: AlignRight, VCenter: true})
		}
		y += 28
	}

	if len(c.Installs) > 1 {
		y += 6
		p.text(fmt.Sprintf("%d copies sit further down PATH. A shell never reaches them while entry %d holds the name.",
			len(c.Installs)-1, win.EntryIndex+1),
			Rect{x, y, w, 34}, Text{Size: 10.5, Color: p.t.Faint, Wrap: true})
		y += 36
	}
	p.scrollbar(Rect{r.X, r.Y, r.W - 8, r.H}, y+p.st.ScrollDetail-r.Y+16, p.st.ScrollDetail)
	p.st.MaxDetail = clamp(y+p.st.ScrollDetail-(r.Y+r.H)+20, 0, 4000)
}

// -------------------------------------------------------------------- tools

func (p *painter) toolsSection(r Rect) {
	head := Rect{r.X, r.Y, r.W, 60}
	p.text("Tools", Rect{head.X + pad, head.Y + 14, 300, 22},
		Text{Size: 16, Weight: 600, Color: p.t.Text})
	p.text("Each one runs only when you press Run. No account, no telemetry.", Rect{head.X + pad, head.Y + 36, 560, 16},
		Text{Size: 11, Color: p.t.Muted})

	// Pills.
	px := r.X + pad
	py := r.Y + 64
	for i, name := range ToolNames {
		st := Text{Size: 12, Weight: 500, Align: AlignCenter, VCenter: true}
		w := p.m(name, st) + 30
		pill := Rect{px, py, w, pillH}
		id := "pill:" + strconv.Itoa(i)
		active := p.st.Tool == i
		bg, fg, border := p.t.Surface, p.t.Muted, p.t.Border
		if active {
			bg, fg, border = p.t.AccentSoft, p.t.AccentText, p.t.AccentSoft
		} else if p.hover(id) {
			bg = p.t.Surface2
		}
		p.round(pill, pillH/2, bg)
		p.c.StrokeRound(pill, pillH/2, 1, border)
		st.Color = fg
		p.text(name, pill, st)
		if p.focused(id) {
			p.c.StrokeRound(pill.Inset(-3), pillH/2+3, 2, p.t.Accent)
		}
		p.add(Hit{ID: id, Rect: pill, Kind: KindPill})
		px += w + 8
	}

	body := Rect{r.X + pad, py + pillH + 18, r.W - pad*2, r.H - (py + pillH + 18 - r.Y) - 12}
	p.toolBody(body)
}

func (p *painter) toolBody(r Rect) {
	tool := p.st.Tool
	p.text(ToolHints[tool], Rect{r.X, r.Y, r.W - 130, 18},
		Text{Size: 11, Color: p.t.Muted})
	y := r.Y + 26

	// Input row where the tool needs one.
	needsInput := tool == ToolDNS || tool == ToolPing || tool == ToolTLS || tool == ToolPort
	if tool == ToolIP {
		// The address tool has no field, so it carries its own button on the
		// hint line.
		p.button(runID(tool), "Read again", r.X+r.W-p.btnW("Read again"), r.Y-5, false)
	}
	if needsInput {
		label := "Host"
		value, placeholder := p.st.Host_, "example.com"
		if tool == ToolPort {
			label = "Port"
			value, placeholder = p.st.PortText, "3000"
		}
		p.text(label, Rect{r.X, y, 44, 30}, Text{Size: 11, Color: p.t.Muted, VCenter: true})
		fieldW := 260
		if tool == ToolPort {
			fieldW = 100
		}
		field := Rect{r.X + 48, y, fieldW, 30}
		p.editBox(field, "edit:host", placeholder, value, false, 11.5)
		p.button(runID(tool), "Run", field.X+field.W+10, y+1, true)
		y += 44
	}

	if tool == ToolJSON {
		p.jsonBody(Rect{r.X, y, r.W, r.H - (y - r.Y)})
		return
	}

	res, ok := p.st.Result(tool)
	if p.st.RunningTool(tool) {
		p.text("Running", Rect{r.X, y, r.W, 20}, Text{Size: 11, Color: p.t.Muted})
		for i := 0; i < 3; i++ {
			p.round(Rect{r.X, y + 26 + i*26, 200 + i*40, 10}, 5, p.t.Surface2)
		}
		return
	}
	if !ok || res == nil {
		p.empty(Rect{r.X, y, r.W, r.H - (y - r.Y)}, "Nothing run yet", "Press Run to read this from the machine.")
		return
	}
	p.resultBlock(Rect{r.X, y, r.W, r.H - (y - r.Y)}, res)
}

func runID(tool int) string {
	switch tool {
	case ToolDNS:
		return "btn:run:dns"
	case ToolPing:
		return "btn:run:ping"
	case ToolTLS:
		return "btn:run:tls"
	case ToolPort:
		return "btn:run:port"
	case ToolIP:
		return "btn:run:ip"
	}
	return "btn:run:json"
}

func (p *painter) jsonBody(r Rect) {
	// Toolbar.
	bx := r.X
	format := p.button("btn:format", "Format", bx, r.Y, true)
	bx += format.W + 8
	min := p.button("btn:minify", "Minify", bx, r.Y, false)
	bx += min.W + 8
	p.button("btn:copyresult", "Copy", bx, r.Y, false)

	res, _ := p.st.Result(ToolJSON)
	if res != nil && res.Note != "" {
		tone := p.t.Muted
		if res.Tone == tools.ToneBad {
			tone = p.t.Bad
		} else if res.Tone == tools.ToneGood {
			tone = p.t.Good
		}
		p.text(res.Note, Rect{bx + 90, r.Y, r.W - (bx + 90 - r.X), btnH},
			Text{Size: 10.5, Color: tone, VCenter: true, Ellipsis: true})
	}

	box := Rect{r.X, r.Y + btnH + 12, r.W, r.H - btnH - 12}
	p.round(box, radius, p.t.Surface)
	p.c.StrokeRound(box, radius, 1, p.t.Border)
	inner := box.Inset(10)
	p.add(Hit{ID: "edit:json", Rect: inner, Kind: KindEditMulti,
		Value: p.st.JSONText, Placeholder: "Paste JSON here", Mono: true, Size: 11.5})
	if p.st.JSONText == "" {
		p.text("Paste JSON here", Rect{inner.X, inner.Y, inner.W, 18},
			Text{Size: 11.5, Mono: true, Color: p.t.Faint})
	} else {
		y := inner.Y
		for _, ln := range strings.Split(p.st.JSONText, "\n") {
			if y > inner.Y+inner.H-14 {
				break
			}
			p.text(ln, Rect{inner.X, y, inner.W, 16},
				Text{Size: 11.5, Mono: true, Color: p.t.Text, Ellipsis: true})
			y += 17
		}
	}
}

func (p *painter) resultBlock(r Rect, res *tools.Result) {
	restore := p.c.Clip(r)
	defer restore()
	y := r.Y - p.st.ScrollDetail
	x := r.X
	w := r.W

	if res.Title != "" {
		p.text(res.Title, Rect{x, y, w, 20},
			Text{Size: 13, Weight: 600, Color: p.t.Text})
		y += 26
	}
	for _, row := range res.Rows {
		h := 22
		if row.Note != "" {
			h = 38
		}
		p.text(row.Label, Rect{x, y, 148, h},
			Text{Size: 11, Color: p.t.Muted})
		col := p.t.Text
		switch row.Tone {
		case tools.ToneGood:
			col = p.t.Good
		case tools.ToneWarn:
			col = p.t.Warn
		case tools.ToneBad:
			col = p.t.Bad
		case tools.ToneAccent:
			col = p.t.Accent
		}
		p.text(row.Value, Rect{x + 152, y, w - 152, h},
			Text{Size: 11.5, Mono: row.Mono, Color: col, Wrap: true})
		if row.Note != "" {
			p.text(row.Note, Rect{x + 152, y + 18, w - 152, 16},
				Text{Size: 10.5, Color: p.t.Faint, Ellipsis: true})
		}
		y += h
	}

	if len(res.Mono) > 0 {
		y += 6
		lineH := 17
		box := Rect{x, y, w, len(res.Mono)*lineH + 20}
		p.round(box, radius, p.t.Surface)
		p.c.StrokeRound(box, radius, 1, p.t.Border)
		ly := y + 10
		for _, ln := range res.Mono {
			p.text(ln, Rect{x + 12, ly, w - 24, lineH},
				Text{Size: 11, Mono: true, Color: p.t.Text, Ellipsis: true})
			ly += lineH
		}
		y = box.Y + box.H
	}

	if res.Note != "" {
		y += 10
		p.text(res.Note, Rect{x, y, w, 32},
			Text{Size: 10.5, Color: p.t.Faint, Wrap: true})
		y += 34
	}
	p.st.MaxDetail = clamp(y+p.st.ScrollDetail-(r.Y+r.H)+20, 0, 4000)
}

// -------------------------------------------------------------------- about

func (p *painter) aboutSection(r Rect) {
	head := Rect{r.X, r.Y, r.W, 60}
	p.text("About", Rect{head.X + pad, head.Y + 14, 300, 22},
		Text{Size: 16, Weight: 600, Color: p.t.Text})
	p.text("What this build is, and what it will not do.", Rect{head.X + pad, head.Y + 36, 460, 16},
		Text{Size: 11, Color: p.t.Muted})
	copyW := p.btnW("Copy report")
	p.button("btn:copy", "Copy report", r.X+r.W-pad-copyW, head.Y+16, false)

	body := Rect{r.X, r.Y + 60, r.W, r.H - 60}
	restore := p.c.Clip(body)
	defer restore()
	x := r.X + pad
	w := r.W - pad*2
	y := body.Y + 6 - p.st.ScrollDetail

	rows := [][2]string{
		{"Version", p.st.Version},
		{"Built", p.st.Built},
		{"Hotkey", hotkeyText(p.st.HotkeyOK)},
		{"Theme", p.st.ThemeName()},
		{"Reads", "PATH from the machine and user environment, and the folders it points at"},
		{"Writes", "Nothing outside this window"},
		{"Network", "Only the DNS, ping and TLS tools, and only when you press Run"},
	}
	for _, kv := range rows {
		p.text(kv[0], Rect{x, y, 90, 20}, Text{Size: 11, Color: p.t.Muted})
		p.text(kv[1], Rect{x + 96, y, w - 96, 20},
			Text{Size: 11.5, Color: p.t.Text, Ellipsis: true})
		y += 23
	}

	y += 12
	p.text("Unsigned build", Rect{x, y, w, 18},
		Text{Size: 12, Weight: 600, Color: p.t.Text})
	y += 20
	p.text("There is no code signing certificate behind this exe, so Windows SmartScreen shows "+
		"\"Windows protected your PC\" the first time you open it. Choose More info, then Run anyway. "+
		"Signing costs money and needs an identity check; this build avoids both.",
		Rect{x, y, w, 60}, Text{Size: 11, Color: p.t.Muted, Wrap: true})
	y += 44

	p.text("What it does not do", Rect{x, y, w, 18},
		Text{Size: 12, Weight: 600, Color: p.t.Text})
	y += 20
	p.text("No account, no telemetry, no background service, no admin rights, no bundled browser. "+
		"It reads what is already on the machine and closes when you close it.",
		Rect{x, y, w, 48}, Text{Size: 11, Color: p.t.Muted, Wrap: true})
	y += 44

	p.text("Keys", Rect{x, y, w, 18}, Text{Size: 12, Weight: 600, Color: p.t.Text})
	y += 20
	for _, line := range []string{
		"1, 2, 3 switch sections",
		"Tab moves focus, Enter presses the focused control",
		"Up and Down walk the command list, F5 rescans",
		"Ctrl C copies the current result",
		"Ctrl Alt P opens or hides the window, Esc hides it",
	} {
		p.text(line, Rect{x, y, w, 18}, Text{Size: 11, Color: p.t.Muted})
		y += 19
	}
	p.st.MaxDetail = clamp(y+p.st.ScrollDetail-(body.Y+body.H)+20, 0, 4000)
	p.scrollbar(Rect{body.X, body.Y, body.W - 8, body.H}, y+p.st.ScrollDetail-body.Y, p.st.ScrollDetail)
}

func hotkeyText(ok bool) string {
	if ok {
		return "Ctrl Alt P opens or hides the window"
	}
	return "Not registered, another app holds it"
}

// ------------------------------------------------------------------ shared

// editBox draws the frame for a text field. The Windows shell places a real
// edit control inside the same rectangle; the preview draws the text.
func (p *painter) editBox(r Rect, id, placeholder, value string, multi bool, size float64) {
	p.round(r, radius, p.t.Surface)
	border := p.t.Border
	if p.focused(id) {
		border = p.t.Accent
	}
	p.c.StrokeRound(r, radius, 1, border)
	kind := KindEdit
	if multi {
		kind = KindEditMulti
	}
	if value == "" {
		p.text(placeholder, Rect{r.X + 10, r.Y, r.W - 20, r.H},
			Text{Size: size, Color: p.t.Faint, VCenter: true, Ellipsis: true})
	} else {
		p.text(value, Rect{r.X + 10, r.Y, r.W - 20, r.H},
			Text{Size: size, Color: p.t.Text, VCenter: true, Ellipsis: true})
	}
	p.add(Hit{ID: id, Rect: r, Kind: kind, Value: value, Placeholder: placeholder, Size: size})
}

func (p *painter) empty(r Rect, title, body string) {
	p.text(title, Rect{r.X + 4, r.Y + 4, r.W - 8, 20},
		Text{Size: 12, Weight: 500, Color: p.t.Muted})
	p.text(body, Rect{r.X + 4, r.Y + 26, r.W - 8, 40},
		Text{Size: 11, Color: p.t.Faint, Wrap: true})
}

// scrollbar draws a thin indicator when content overflows.
func (p *painter) scrollbar(r Rect, contentH, offset int) {
	if contentH <= r.H {
		return
	}
	track := Rect{r.X + r.W - 4, r.Y + 4, 3, r.H - 8}
	p.round(track, 2, p.t.Surface2)
	frac := float64(r.H) / float64(contentH)
	thumbH := int(frac * float64(track.H))
	if thumbH < 24 {
		thumbH = 24
	}
	maxOff := contentH - r.H
	pos := 0
	if maxOff > 0 {
		pos = int(float64(track.H-thumbH) * float64(offset) / float64(maxOff))
	}
	p.round(Rect{track.X, track.Y + pos, 3, thumbH}, 2, p.t.Faint)
}

var _ = strings.TrimSpace
