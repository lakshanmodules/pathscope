package tools

import (
	"strings"
	"testing"
)

func TestFormatJSONFormatsAndReports(t *testing.T) {
	out, res := FormatJSON(`{"a":1,"b":[1,2]}`, false)
	if out == "" {
		t.Fatalf("expected formatted output, got none: %+v", res)
	}
	if !strings.Contains(out, "\n") {
		t.Fatalf("expected indented output, got %q", out)
	}
	if res.Tone != ToneGood {
		t.Fatalf("want ToneGood, got %v", res.Tone)
	}
	if !strings.Contains(res.Rows[1].Value, "2 keys") {
		t.Fatalf("want key count, got %q", res.Rows[1].Value)
	}
}

func TestFormatJSONMinify(t *testing.T) {
	out, _ := FormatJSON("{\n  \"a\": 1\n}\n", true)
	if strings.Contains(out, "\n") {
		t.Fatalf("minified output still has newlines: %q", out)
	}
}

func TestFormatJSONRejectsBadInput(t *testing.T) {
	out, res := FormatJSON(`{"a": }`, false)
	if out != "" {
		t.Fatalf("bad input should not produce output, got %q", out)
	}
	if res.Tone != ToneBad {
		t.Fatalf("want ToneBad, got %v", res.Tone)
	}
	if !strings.Contains(res.Rows[1].Note, "line") {
		t.Fatalf("want a line number, got %q", res.Rows[1].Note)
	}
}

func TestFormatJSONEmpty(t *testing.T) {
	out, res := FormatJSON("   ", false)
	if out != "" || res.Tone != ToneWarn {
		t.Fatalf("empty input should warn, got %q %v", out, res.Tone)
	}
}

func TestResultPlain(t *testing.T) {
	r := &Result{
		Title: "Test",
		Rows:  []Row{{Label: "Status", Value: "Valid"}},
		Mono:  []string{"line one"},
		Note:  "a note",
	}
	text := r.Plain()
	for _, want := range []string{"Test", "Status", "Valid", "line one", "a note"} {
		if !strings.Contains(text, want) {
			t.Fatalf("plain text missing %q: %s", want, text)
		}
	}
}
