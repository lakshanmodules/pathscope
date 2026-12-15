// Package scan reads PATH and finds every installed copy of a command.
package scan

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Source says where a PATH entry came from.
type Source int

const (
	SourceMachine Source = iota
	SourceUser
	SourceProcess
)

func (s Source) String() string {
	switch s {
	case SourceMachine:
		return "Machine"
	case SourceUser:
		return "User"
	}
	return "Process"
}

// Short is the label used in the narrow PATH list.
func (s Source) Short() string { return s.String() }

// Entry is one folder on PATH, in the order the shell reads them.
type Entry struct {
	Index    int
	Raw      string
	Expanded string
	Source   Source
	Exists   bool
}

// Install is one copy of a command found on disk.
type Install struct {
	Path        string
	EntryIndex  int
	Version     string
	VersionNote string
	Alias       bool
	Ext         string
}

// Command is one name from the watchlist with every copy found.
type Command struct {
	Name     string
	Installs []Install
}

// ShortPath is the path shown under the name in the list.
func (c *Command) ShortPath() string {
	if len(c.Installs) == 0 {
		return "not found on PATH"
	}
	return c.Installs[0].Path
}

// BadgeText is the small count at the right of a list row.
func (c *Command) BadgeText() string {
	switch len(c.Installs) {
	case 0:
		return "none"
	case 1:
		return "1"
	}
	return fmt.Sprint(len(c.Installs))
}

// SummaryLine describes the copies in one sentence.
func (c *Command) SummaryLine() string {
	n := len(c.Installs)
	switch n {
	case 0:
		return "No copy on PATH"
	case 1:
		return "1 copy, and it wins"
	}
	return fmt.Sprintf("%d copies, %d shadowed", n, n-1)
}

// Snapshot is one completed scan.
type Snapshot struct {
	Entries  []Entry
	Commands []Command
	Pathext  []string
	Platform string
	Started  time.Time
	Duration time.Duration
}

// Shadowed counts copies that exist but never run.
func (s *Snapshot) Shadowed() int {
	n := 0
	for i := range s.Commands {
		if len(s.Commands[i].Installs) > 1 {
			n += len(s.Commands[i].Installs) - 1
		}
	}
	return n
}

// Found counts commands with at least one copy.
func (s *Snapshot) Found() int {
	n := 0
	for i := range s.Commands {
		if len(s.Commands[i].Installs) > 0 {
			n++
		}
	}
	return n
}

// Summary is the status line after a scan.
func (s *Snapshot) Summary() string {
	return fmt.Sprintf("%d of %d commands found, %d PATH entries, %d shadowed copies",
		s.Found(), len(s.Commands), len(s.Entries), s.Shadowed())
}

// Elapsed is the scan time, rounded for display.
func (s *Snapshot) Elapsed() string {
	d := s.Duration
	if d < time.Second {
		return fmt.Sprintf("%d ms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1f s", d.Seconds())
}

// Scan reads PATH and probes every name. progress is called once per name and
// may be nil.
func Scan(names []string, progress func(done, total int, name string)) *Snapshot {
	start := time.Now()
	entries := pathEntries()
	exts := pathExts()
	snap := &Snapshot{
		Entries:  entries,
		Pathext:  exts,
		Platform: runtime.GOOS,
		Started:  start,
		Commands: make([]Command, len(names)),
	}
	for i := range names {
		snap.Commands[i].Name = names[i]
	}
	for i, name := range names {
		snap.Commands[i].Installs = find(name, entries, exts)
		if progress != nil {
			progress(i+1, len(names), name)
		}
	}

	// Versions are read four at a time so a slow tool does not hold the scan.
	type job struct {
		cmd, inst  int
		path, name string
	}
	jobs := make(chan job)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				v, note := probe(j.path, j.name)
				snap.Commands[j.cmd].Installs[j.inst].Version = v
				snap.Commands[j.cmd].Installs[j.inst].VersionNote = note
			}
		}()
	}
	for ci := range snap.Commands {
		for ii := range snap.Commands[ci].Installs {
			jobs <- job{ci, ii, snap.Commands[ci].Installs[ii].Path, snap.Commands[ci].Name}
		}
	}
	close(jobs)
	wg.Wait()
	snap.Duration = time.Since(start)
	return snap
}

// find walks the PATH entries in order and keeps every copy it meets. The
// first copy found is the one a shell would run.
func find(name string, entries []Entry, exts []string) []Install {
	var out []Install
	seen := map[string]bool{}
	for _, e := range entries {
		if !e.Exists {
			continue
		}
		for _, ext := range exts {
			p := filepath.Join(e.Expanded, name+ext)
			st, err := os.Stat(p)
			if err != nil || st.IsDir() {
				continue
			}
			if runtime.GOOS != "windows" && st.Mode()&0111 == 0 {
				continue
			}
			key := strings.ToLower(p)
			if seen[key] {
				break
			}
			seen[key] = true
			out = append(out, Install{
				Path:       p,
				EntryIndex: e.Index,
				Ext:        strings.ToLower(ext),
				Alias:      isAlias(p, st.Size()),
			})
			// One match per folder: the first extension that exists is what
			// the shell would run there.
			break
		}
	}
	return out
}

// probe runs the command once to read its version. Failures are reported, not
// hidden.
func probe(path, name string) (string, string) {
	if isAlias(path, sizeOf(path)) {
		return "", "Microsoft Store alias, not installed"
	}
	args := versionArgs(name)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	switch strings.ToLower(filepath.Ext(path)) {
	case ".cmd", ".bat":
		full := append([]string{"/c", path}, args...)
		cmd = exec.CommandContext(ctx, "cmd", full...)
	default:
		cmd = exec.CommandContext(ctx, path, args...)
	}
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(strings.ReplaceAll(string(out), "\x00", ""))
	if err != nil && text == "" {
		if ctx.Err() != nil {
			return "", "timed out"
		}
		return "", "could not run"
	}
	v := firstVersionLine(text)
	if v == "" {
		return "", "ran, printed no version"
	}
	return v, ""
}

// versionArgs is the flag each tool understands for a version.
func versionArgs(name string) []string {
	switch name {
	case "go":
		return []string{"version"}
	case "java":
		return []string{"-version"}
	case "py":
		return []string{"-V"}
	case "kubectl":
		return []string{"version", "--client=true"}
	}
	return []string{"--version"}
}

// firstVersionLine returns the first line that carries a version number, so a
// tool that prints a banner first still reports its real version.
func firstVersionLine(out string) string {
	lines := strings.Split(out, "\n")
	for _, ln := range lines {
		ln = strings.TrimSpace(strings.TrimRight(ln, "\r"))
		if ln != "" && hasVersion(ln) {
			return trimVersion(ln)
		}
	}
	for _, ln := range lines {
		ln = strings.TrimSpace(strings.TrimRight(ln, "\r"))
		if ln != "" && strings.ContainsAny(ln, "0123456789") {
			return trimVersion(ln)
		}
	}
	return ""
}

// hasVersion reports a major.minor number, which every version string carries
// and most prose does not.
func hasVersion(s string) bool {
	for i := 0; i < len(s)-2; i++ {
		if s[i] < '0' || s[i] > '9' {
			continue
		}
		j := i
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j < len(s) && s[j] == '.' && j+1 < len(s) && s[j+1] >= '0' && s[j+1] <= '9' {
			return true
		}
	}
	return false
}

func trimVersion(s string) string {
	if len(s) > 64 {
		return s[:64] + "..."
	}
	return s
}

func sizeOf(p string) int64 {
	st, err := os.Stat(p)
	if err != nil {
		return -1
	}
	return st.Size()
}
