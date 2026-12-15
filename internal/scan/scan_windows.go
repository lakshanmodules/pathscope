//go:build windows

package scan

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

// pathEntries builds PATH the way a new process receives it: machine first,
// then user, then anything the current process added on top.
func pathEntries() []Entry {
	machine, mtyp := regPath(syscall.HKEY_LOCAL_MACHINE,
		`SYSTEM\CurrentControlSet\Control\Session Manager\Environment`)
	user, utyp := regPath(syscall.HKEY_CURRENT_USER, `Environment`)
	machine = expandVars(machine, mtyp == syscall.REG_EXPAND_SZ)
	user = expandVars(user, utyp == syscall.REG_EXPAND_SZ)
	proc := os.Getenv("PATH")

	var entries []Entry
	seen := map[string]bool{}
	add := func(raw string, src Source) {
		for _, part := range strings.Split(raw, ";") {
			part = strings.TrimSpace(strings.Trim(part, `"`))
			if part == "" {
				continue
			}
			p := strings.TrimRight(part, `\/`)
			if p == "" {
				continue
			}
			key := strings.ToLower(p)
			if seen[key] {
				continue
			}
			seen[key] = true
			entries = append(entries, Entry{
				Index:    len(entries),
				Raw:      part,
				Expanded: p,
				Source:   src,
			})
		}
	}
	add(machine, SourceMachine)
	add(user, SourceUser)
	add(proc, SourceProcess)

	for i := range entries {
		st, err := os.Stat(entries[i].Expanded)
		entries[i].Exists = err == nil && st.IsDir()
	}
	return entries
}

// pathExts reads PATHEXT so the scan checks the same extensions a shell does.
func pathExts() []string {
	raw := os.Getenv("PATHEXT")
	if strings.TrimSpace(raw) == "" {
		raw = ".COM;.EXE;.BAT;.CMD"
	}
	var out []string
	for _, e := range strings.Split(raw, ";") {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		out = append(out, strings.ToLower(e))
	}
	if len(out) == 0 {
		out = []string{".exe"}
	}
	return out
}

// regPath reads a string value from the registry.
func regPath(root syscall.Handle, sub string) (string, uint32) {
	var key syscall.Handle
	sp, err := syscall.UTF16PtrFromString(sub)
	if err != nil {
		return "", 0
	}
	if err := syscall.RegOpenKeyEx(root, sp, 0, syscall.KEY_READ, &key); err != nil {
		return "", 0
	}
	defer syscall.RegCloseKey(key)

	np, err := syscall.UTF16PtrFromString("Path")
	if err != nil {
		return "", 0
	}
	var typ uint32
	var size uint32
	if err := syscall.RegQueryValueEx(key, np, nil, &typ, nil, &size); err != nil && err != syscall.ERROR_MORE_DATA {
		return "", 0
	}
	if size == 0 {
		return "", typ
	}
	buf := make([]uint16, (size+1)/2)
	if err := syscall.RegQueryValueEx(key, np, nil, &typ,
		(*byte)(unsafe.Pointer(&buf[0])), &size); err != nil {
		return "", typ
	}
	return syscall.UTF16ToString(buf), typ
}

// expandVars replaces %NAME% with the environment value.
func expandVars(s string, do bool) string {
	if !do || s == "" {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '%' {
			if j := strings.IndexByte(s[i+1:], '%'); j > 0 {
				name := s[i+1 : i+1+j]
				if v, ok := os.LookupEnv(name); ok {
					b.WriteString(v)
					i += j + 2
					continue
				}
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// hideWindow stops a console window flashing when a version is read.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

// isAlias spots the zero byte reparse points the Store leaves on PATH.
func isAlias(p string, size int64) bool {
	return size == 0 && strings.Contains(strings.ToLower(p), "windowsapps")
}
