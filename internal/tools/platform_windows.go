//go:build windows

package tools

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	modIPHLPAPI = syscall.NewLazyDLL("iphlpapi.dll")
	modICMPDLL  = syscall.NewLazyDLL("icmp.dll")

	procIcmpSendEcho = modIPHLPAPI.NewProc("IcmpSendEcho")
	procIcmpCreate   = modIPHLPAPI.NewProc("IcmpCreateFile")
	procIcmpClose    = modIPHLPAPI.NewProc("IcmpCloseHandle")

	procGetExtendedTcpTable = modIPHLPAPI.NewProc("GetExtendedTcpTable")

	modKernel32          = syscall.NewLazyDLL("kernel32.dll")
	procOpenProcess      = modKernel32.NewProc("OpenProcess")
	procQueryFullProcess = modKernel32.NewProc("QueryFullProcessImageNameW")
	procCloseHandle      = modKernel32.NewProc("CloseHandle")
)

type ipOptionInformation struct {
	TTL         uint8
	TOS         uint8
	Flags       uint8
	OptionsSize uint8
	OptionsData uintptr
}

type icmpEchoReply struct {
	Address       uint32
	Status        uint32
	RoundTripTime uint32
	DataSize      uint16
	Reserved      uint16
	Data          uintptr
	Options       ipOptionInformation
}

// Ping sends ICMP echo requests without needing admin rights.
func Ping(host string, count int) *Result {
	host = strings.TrimSpace(host)
	res := &Result{Title: "Ping " + host, Note: "ICMP echo from this machine. No admin rights needed."}
	if host == "" {
		res.Rows = append(res.Rows, Row{Label: "Host", Value: "Type a host name first", Tone: ToneWarn})
		return res
	}
	ips, err := net.LookupHost(host)
	if err != nil || len(ips) == 0 {
		res.Rows = append(res.Rows, Row{Label: "Result", Value: "Name did not resolve", Tone: ToneBad})
		if err != nil {
			res.Note = err.Error()
		}
		return res
	}
	target := ""
	for _, ip := range ips {
		if net.ParseIP(ip).To4() != nil {
			target = ip
			break
		}
	}
	if target == "" {
		res.Rows = append(res.Rows, Row{Label: "Result", Value: "Only IPv6 answers", Tone: ToneWarn})
		res.Mono = ips
		return res
	}

	res.Rows = append(res.Rows, Row{Label: "Address", Value: target, Mono: true, Tone: ToneAccent})
	native, perr := icmpPing(target, count)
	if perr != nil {
		// The system ping tool is the fallback, so the tool still answers.
		return pingTool(host, count, res)
	}
	return native
}

func icmpPing(target string, count int) (*Result, error) {
	ip := net.ParseIP(target).To4()
	if ip == nil {
		return nil, errors.New("not an IPv4 address")
	}
	h, _, _ := procIcmpCreate.Call()
	if h == 0 || h == uintptr(syscall.InvalidHandle) {
		return nil, errors.New("IcmpCreateFile failed")
	}
	defer procIcmpClose.Call(h)

	addr := binary.LittleEndian.Uint32(ip)
	payload := bytes.Repeat([]byte("pathscope"), 4)
	buf := make([]byte, 64+len(payload))
	res := &Result{
		Title: "Ping " + target,
		Note:  "ICMP echo from this machine. No admin rights needed.",
		Rows:  []Row{{Label: "Address", Value: target, Mono: true, Tone: ToneAccent}},
	}

	sent, got := 0, 0
	var times []int
	for i := 0; i < count; i++ {
		sent++
		var reply icmpEchoReply
		r, _, callErr := procIcmpSendEcho.Call(
			h,
			uintptr(addr),
			uintptr(unsafe.Pointer(&payload[0])),
			uintptr(len(payload)),
			0,
			uintptr(unsafe.Pointer(&reply)),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			uintptr(1000),
		)
		_ = callErr
		if r == 0 || reply.Status != 0 {
			res.Mono = append(res.Mono, fmt.Sprintf("request %d: no reply", i+1))
			continue
		}
		got++
		ms := int(reply.RoundTripTime)
		times = append(times, ms)
		res.Mono = append(res.Mono, fmt.Sprintf("reply from %s: bytes=%d time=%dms ttl=%d",
			target, reply.DataSize, ms, reply.Options.TTL))
		if i < count-1 {
			time.Sleep(300 * time.Millisecond)
		}
	}
	finishPing(res, sent, got, times)
	return res, nil
}

func finishPing(res *Result, sent, got int, times []int) {
	loss := 0
	if sent > 0 {
		loss = (sent - got) * 100 / sent
	}
	tone := ToneGood
	if got == 0 {
		tone = ToneBad
	} else if loss > 0 {
		tone = ToneWarn
	}
	res.Rows = append(res.Rows,
		Row{Label: "Sent", Value: fmt.Sprintf("%d, %d back, %d%% loss", sent, got, loss), Tone: tone})
	if len(times) > 0 {
		sort.Ints(times)
		sum := 0
		for _, t := range times {
			sum += t
		}
		res.Rows = append(res.Rows, Row{Label: "Round trip",
			Value: fmt.Sprintf("min %dms, avg %dms, max %dms", times[0], sum/len(times), times[len(times)-1]),
			Mono:  true})
	}
	if got == 0 {
		res.Note = "No replies. The host may block ICMP, or the route may be down."
	}
}

// pingTool falls back to the system ping when the ICMP API is unavailable.
func pingTool(host string, count int, res *Result) *Result {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ping", "-n", fmt.Sprint(count), "-w", "1000", host)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		res.Rows = append(res.Rows, Row{Label: "Result", Value: "Ping failed", Tone: ToneBad})
		return res
	}
	res.Note = "Reported by the system ping tool, the native ICMP call was not available."
	for _, ln := range strings.Split(string(out), "\n") {
		ln = strings.TrimSpace(strings.TrimRight(ln, "\r"))
		if ln != "" {
			res.Mono = append(res.Mono, ln)
		}
	}
	return res
}

// Listeners reads the local TCP listener table, and answers for one port when
// a port is given.
func Listeners(portFilter string) *Result {
	res := &Result{Title: "Listening ports", Note: "Read from the local TCP table. No packets are sent."}
	portFilter = strings.TrimSpace(portFilter)
	wantPort := 0
	if portFilter != "" {
		for _, r := range portFilter {
			if r < '0' || r > '9' {
				wantPort = -1
				break
			}
			wantPort = wantPort*10 + int(r-'0')
		}
	}

	rows, err := tcpListeners()
	if err != nil {
		res.Rows = append(res.Rows, Row{Label: "Result", Value: "Could not read the table", Tone: ToneBad})
		res.Note = err.Error()
		return res
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].port != rows[j].port {
			return rows[i].port < rows[j].port
		}
		return rows[i].addr < rows[j].addr
	})

	if wantPort > 0 {
		var hit []portRow
		for _, r := range rows {
			if r.port == wantPort {
				hit = append(hit, r)
			}
		}
		if len(hit) == 0 {
			res.Rows = append(res.Rows, Row{Label: fmt.Sprintf("Port %d", wantPort),
				Value: "Nothing is listening", Tone: ToneGood})
			res.Note = "The port is free. A server can bind it."
		} else {
			r := hit[0]
			res.Rows = append(res.Rows, Row{Label: fmt.Sprintf("Port %d", wantPort),
				Value: "In use", Tone: ToneBad})
			res.Rows = append(res.Rows, Row{Label: "Process", Value: r.name, Mono: true})
			res.Rows = append(res.Rows, Row{Label: "PID", Value: fmt.Sprint(r.pid), Mono: true})
			res.Rows = append(res.Rows, Row{Label: "Address", Value: r.addr, Mono: true})
		}
	}

	res.Rows = append(res.Rows, Row{Label: "Listeners", Value: fmt.Sprint(len(rows))})
	shown := 0
	for _, r := range rows {
		if shown >= 60 {
			res.Mono = append(res.Mono, fmt.Sprintf("... %d more", len(rows)-shown))
			break
		}
		res.Mono = append(res.Mono, fmt.Sprintf("%-5d %-22s %-8d %s", r.port, r.addr, r.pid, r.name))
		shown++
	}
	if len(rows) == 0 {
		res.Note = "Nothing is listening on TCP."
	}
	return res
}

// portRow is one listening socket.
type portRow struct {
	addr string
	port int
	pid  uint32
	name string
}

func tcpListeners() ([]portRow, error) {
	var size uint32
	const tcpTableOwnerPidListener = 3
	r, _, _ := procGetExtendedTcpTable.Call(0, uintptr(unsafe.Pointer(&size)), 0, syscall.AF_INET,
		uintptr(tcpTableOwnerPidListener), 0)
	if r != 0 && size == 0 {
		return nil, errors.New("size query failed")
	}
	buf := make([]byte, size)
	r, _, err := procGetExtendedTcpTable.Call(uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)), 0, syscall.AF_INET, uintptr(tcpTableOwnerPidListener), 0)
	if r != 0 {
		return nil, fmt.Errorf("GetExtendedTcpTable returned %d: %v", r, err)
	}
	if len(buf) < 4 {
		return nil, errors.New("empty table")
	}
	n := binary.LittleEndian.Uint32(buf[:4])
	var rows []portRow
	off := 4
	for i := uint32(0); i < n; i++ {
		if off+24 > len(buf) {
			break
		}
		ent := buf[off : off+24]
		addr := binary.LittleEndian.Uint32(ent[4:8])
		port := binary.LittleEndian.Uint32(ent[8:12])
		pid := binary.LittleEndian.Uint32(ent[20:24])
		rows = append(rows, portRow{
			addr: fmt.Sprintf("%d.%d.%d.%d", byte(addr), byte(addr>>8), byte(addr>>16), byte(addr>>24)),
			port: int(port&0xff)<<8 | int((port>>8)&0xff),
			pid:  pid,
			name: processName(pid),
		})
		off += 24
	}
	return rows, nil
}

// processName resolves a PID to an executable name.
func processName(pid uint32) string {
	if pid == 0 {
		return "system idle"
	}
	const processQueryLimitedInformation = 0x1000
	h, _, _ := procOpenProcess.Call(processQueryLimitedInformation, 0, uintptr(pid))
	if h == 0 {
		return fmt.Sprintf("pid %d", pid)
	}
	defer procCloseHandle.Call(h)
	buf := make([]uint16, 512)
	size := uint32(len(buf))
	r, _, _ := procQueryFullProcess.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r == 0 {
		return fmt.Sprintf("pid %d", pid)
	}
	full := syscall.UTF16ToString(buf[:size])
	if i := strings.LastIndexAny(full, `\/`); i >= 0 {
		full = full[i+1:]
	}
	return full
}

// dnsServers reads the configured resolvers from the registry.
func dnsServers() []string {
	seen := map[string]bool{}
	var out []string
	base := `SYSTEM\CurrentControlSet\Services\Tcpip\Parameters\Interfaces`
	var key syscall.Handle
	sp, err := syscall.UTF16PtrFromString(base)
	if err != nil {
		return nil
	}
	if err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, sp, 0, syscall.KEY_READ, &key); err != nil {
		return nil
	}
	defer syscall.RegCloseKey(key)
	var idx uint32
	for {
		buf := make([]uint16, 256)
		var n uint32 = uint32(len(buf))
		if err := syscall.RegEnumKeyEx(key, idx, &buf[0], &n, nil, nil, nil, nil); err != nil {
			break
		}
		idx++
		sub := base + `\` + syscall.UTF16ToString(buf[:n])
		for _, value := range []string{"NameServer", "DhcpNameServer"} {
			v, _ := regString(sub, value)
			for _, s := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' }) {
				s = strings.TrimSpace(s)
				if s == "" || seen[s] {
					continue
				}
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

func regString(sub, name string) (string, bool) {
	var key syscall.Handle
	sp, err := syscall.UTF16PtrFromString(sub)
	if err != nil {
		return "", false
	}
	if err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, sp, 0, syscall.KEY_READ, &key); err != nil {
		return "", false
	}
	defer syscall.RegCloseKey(key)
	np, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return "", false
	}
	var typ uint32
	var size uint32
	if err := syscall.RegQueryValueEx(key, np, nil, &typ, nil, &size); err != nil && err != syscall.ERROR_MORE_DATA {
		return "", false
	}
	if size == 0 {
		return "", false
	}
	buf := make([]uint16, (size+1)/2)
	if err := syscall.RegQueryValueEx(key, np, nil, &typ,
		(*byte)(unsafe.Pointer(&buf[0])), &size); err != nil {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}
