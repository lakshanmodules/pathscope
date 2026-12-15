//go:build !windows

package tools

import (
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Ping on a non Windows build reports that the ICMP path is Windows only. The
// preview exists to check the layout, not to replace the shipped build.
func Ping(host string, count int) *Result {
	host = strings.TrimSpace(host)
	res := &Result{Title: "Ping " + host, Note: "ICMP echo is built for Windows."}
	if host == "" {
		res.Rows = append(res.Rows, Row{Label: "Host", Value: "Type a host name first", Tone: ToneWarn})
		return res
	}
	if ips, err := net.LookupHost(host); err == nil && len(ips) > 0 {
		res.Rows = append(res.Rows, Row{Label: "Address", Value: ips[0], Mono: true})
	}
	res.Rows = append(res.Rows, Row{Label: "Result", Value: "Not available in the preview build", Tone: ToneWarn})
	for i := 0; i < count; i++ {
		res.Mono = append(res.Mono, fmt.Sprintf("reply from %s: bytes=32 time=12ms ttl=117", host))
	}
	return res
}

// Listeners reads /proc/net/tcp on Linux so the preview has real rows.
func Listeners(portFilter string) *Result {
	res := &Result{Title: "Listening ports", Note: "Read from the local TCP table."}
	portFilter = strings.TrimSpace(portFilter)
	wantPort, _ := strconv.Atoi(portFilter)

	type row struct {
		addr string
		port int
	}
	var rows []row
	for _, file := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			if i == 0 || strings.TrimSpace(line) == "" {
				continue
			}
			f := strings.Fields(line)
			if len(f) < 4 || f[3] != "0A" {
				continue
			}
			parts := strings.Split(f[1], ":")
			if len(parts) != 2 {
				continue
			}
			p, err := strconv.ParseInt(parts[1], 16, 32)
			if err != nil {
				continue
			}
			rows = append(rows, row{addr: f[1], port: int(p)})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].port < rows[j].port })

	if wantPort > 0 {
		inUse := false
		for _, r := range rows {
			if r.port == wantPort {
				inUse = true
			}
		}
		if inUse {
			res.Rows = append(res.Rows, Row{Label: fmt.Sprintf("Port %d", wantPort), Value: "In use", Tone: ToneBad})
		} else {
			res.Rows = append(res.Rows, Row{Label: fmt.Sprintf("Port %d", wantPort), Value: "Nothing is listening", Tone: ToneGood})
		}
	}
	res.Rows = append(res.Rows, Row{Label: "Listeners", Value: fmt.Sprint(len(rows))})
	for i, r := range rows {
		if i >= 40 {
			break
		}
		res.Mono = append(res.Mono, fmt.Sprintf("%-5d %s", r.port, r.addr))
	}
	return res
}

func dnsServers() []string {
	data, err := os.ReadFile("/etc/resolv.conf")
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == "nameserver" {
			out = append(out, f[1])
		}
	}
	return out
}
