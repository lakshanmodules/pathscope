// Package tools holds the small utilities beside the PATH inspector.
package tools

import (
	"fmt"
	"strings"
)

// Tone colours a value by meaning.
type Tone int

const (
	TonePlain Tone = iota
	ToneGood
	ToneWarn
	ToneBad
	ToneAccent
)

// Row is one label and value line.
type Row struct {
	Label string
	Value string
	Note  string
	Tone  Tone
	Mono  bool
}

// Result is everything one tool has to show.
type Result struct {
	Title string
	Rows  []Row
	Mono  []string
	Note  string
	Tone  Tone
}

// Plain renders the result as text for the clipboard.
func (r *Result) Plain() string {
	var b strings.Builder
	if r.Title != "" {
		b.WriteString(r.Title)
		b.WriteString("\n\n")
	}
	for _, row := range r.Rows {
		fmt.Fprintf(&b, "%-16s %s\n", row.Label, row.Value)
		if row.Note != "" {
			fmt.Fprintf(&b, "%-16s %s\n", "", row.Note)
		}
	}
	if len(r.Mono) > 0 {
		b.WriteString("\n")
		for _, ln := range r.Mono {
			b.WriteString(ln)
			b.WriteString("\n")
		}
	}
	if r.Note != "" {
		b.WriteString("\n")
		b.WriteString(r.Note)
		b.WriteString("\n")
	}
	return b.String()
}
