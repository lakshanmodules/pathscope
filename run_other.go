//go:build !windows

package main

import (
	"flag"
	"fmt"
	"os"

	"pathscope/internal/app"
	"pathscope/internal/preview"
)

// syncHost runs background work inline, so the preview renders a settled
// state in one pass.
type syncHost struct{}

func (syncHost) RunBackground(fn func()) { fn() }
func (syncHost) Clipboard(string)        {}
func (syncHost) Repaint()                {}
func (syncHost) SetTitle(string)         {}

// run on a non Windows machine renders the interface to a PNG. It is a
// development path for checking the layout, not the shipped program.
func run() int {
	out := flag.String("out", "/tmp/pathscope.png", "png to write")
	w := flag.Int("w", 820, "window width in dp")
	h := flag.Int("h", 600, "window height in dp")
	scale := flag.Float64("scale", 2, "pixels per dp")
	section := flag.Int("section", 0, "0 commands, 1 tools, 2 about")
	tool := flag.Int("tool", 0, "tool index")
	theme := flag.Int("theme", 1, "0 system, 1 light, 2 dark")
	selectName := flag.String("select", "", "command to select")
	noScan := flag.Bool("noscale", false, "leave the scan out")
	report := flag.Bool("report", false, "print the scan report and exit")
	flag.Parse()

	st := app.NewState(syncHost{}, Version, Built)
	st.SetTheme(*theme)
	st.SetDark(*theme == 2)
	st.SetHotkeyOK(true)
	if !*noScan {
		st.StartScan()
	}
	if *report {
		fmt.Print(st.Report())
		return 0
	}
	st.SetSection(*section)
	st.SetTool(*tool)
	if *selectName != "" {
		st.SelectCommand(*selectName)
	}
	if *section == app.SecTools {
		st.Action(fmt.Sprintf("pill:%d", *tool))
	}

	c, err := preview.Render(st, *w, *h, *scale)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := c.Save(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("wrote", *out)
	return 0
}
