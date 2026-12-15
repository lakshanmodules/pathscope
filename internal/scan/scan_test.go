package scan

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeExe(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho demo 1.2.3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestFindKeepsOrderAndShadowedCopies proves the first copy on PATH wins and
// the later copies are still reported.
func TestFindKeepsOrderAndShadowedCopies(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	for _, d := range []string{first, second} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeExe(t, filepath.Join(first, "demo"))
	writeExe(t, filepath.Join(second, "demo"))

	entries := []Entry{
		{Index: 0, Expanded: first, Exists: true},
		{Index: 1, Expanded: filepath.Join(root, "missing"), Exists: false},
		{Index: 2, Expanded: second, Exists: true},
	}
	got := find("demo", entries, []string{""})
	if len(got) != 2 {
		t.Fatalf("want 2 copies, got %d: %+v", len(got), got)
	}
	if got[0].EntryIndex != 0 || got[1].EntryIndex != 2 {
		t.Fatalf("copies out of PATH order: %+v", got)
	}
}

// TestFindStopsAtFirstExtensionInAFolder matches how a shell resolves a name.
func TestFindStopsAtFirstExtensionInAFolder(t *testing.T) {
	root := t.TempDir()
	writeExe(t, filepath.Join(root, "demo.exe"))
	writeExe(t, filepath.Join(root, "demo.cmd"))
	entries := []Entry{{Index: 0, Expanded: root, Exists: true}}
	got := find("demo", entries, []string{".exe", ".cmd"})
	if len(got) != 1 {
		t.Fatalf("want one copy per folder, got %d", len(got))
	}
	if got[0].Ext != ".exe" {
		t.Fatalf("want .exe to win, got %q", got[0].Ext)
	}
}

func TestFirstVersionLine(t *testing.T) {
	cases := map[string]string{
		"v22.24.0\n":                                         "v22.24.0",
		"\r\nPHP 8.2.1 (cli)\r\nmore text":                   "PHP 8.2.1 (cli)",
		"no digits here\nsecond 1.0":                         "second 1.0",
		"ripgrep 14.1.0 (rev abc)\nPCRE2 10.43 is available": "ripgrep 14.1.0 (rev abc)",
		"notice: 2 files\nphp 8.2.1 (cli)":                   "php 8.2.1 (cli)",
		"":                                                   "",
	}
	for in, want := range cases {
		if got := firstVersionLine(in); got != want {
			t.Errorf("firstVersionLine(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestScanFindsARealCommandOnThisMachine is a live check that a scan returns
// entries and at least one command, on whichever platform runs the test.
func TestScanFindsARealCommandOnThisMachine(t *testing.T) {
	snap := Scan([]string{"go", "definitely-not-a-command-xyz"}, nil)
	if len(snap.Entries) == 0 {
		t.Fatal("no PATH entries read")
	}
	if snap.Duration <= 0 {
		t.Fatal("duration not recorded")
	}
	if len(snap.Commands) != 2 {
		t.Fatalf("want 2 commands, got %d", len(snap.Commands))
	}
	if len(snap.Commands[1].Installs) != 0 {
		t.Fatalf("a made up command should not be found: %+v", snap.Commands[1].Installs)
	}
	if runtime.GOOS != "windows" && len(snap.Commands[0].Installs) == 0 {
		t.Skip("go is not on PATH here")
	}
	if snap.Summary() == "" {
		t.Fatal("empty summary")
	}
}
