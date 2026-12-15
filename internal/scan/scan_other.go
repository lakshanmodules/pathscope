//go:build !windows

package scan

import (
	"os"
	"os/exec"
	"strings"
)

// pathEntries on a non Windows machine is just the process PATH, so the
// preview build shows real content while the Windows build reads the registry.
func pathEntries() []Entry {
	var entries []Entry
	seen := map[string]bool{}
	for _, part := range strings.Split(os.Getenv("PATH"), string(os.PathListSeparator)) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		key := strings.ToLower(part)
		if seen[key] {
			continue
		}
		seen[key] = true
		st, err := os.Stat(part)
		entries = append(entries, Entry{
			Index:    len(entries),
			Raw:      part,
			Expanded: part,
			Source:   SourceProcess,
			Exists:   err == nil && st.IsDir(),
		})
	}
	return entries
}

func pathExts() []string { return []string{""} }

func hideWindow(cmd *exec.Cmd) {}

func isAlias(p string, size int64) bool { return false }
