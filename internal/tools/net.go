package tools

import (
	"fmt"
	"net"
	"sort"
	"strings"
)

// LocalIPs lists this machine's own addresses. No lookup leaves the machine.
func LocalIPs() *Result {
	res := &Result{
		Title: "This machine",
		Note:  "Read from the network adapters directly. No lookup is made.",
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		res.Rows = append(res.Rows, Row{Label: "Error", Value: err.Error(), Tone: ToneBad})
		return res
	}
	type line struct{ iface, addr string }
	var lines []line
	primary := ""
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipnet.IP
			bits, _ := ipnet.Mask.Size()
			lines = append(lines, line{ifc.Name, fmt.Sprintf("%s/%d", ip.String(), bits)})
			if primary == "" && ip.To4() != nil {
				primary = ip.String()
			}
		}
	}
	if primary == "" {
		primary = "no IPv4 address on an active adapter"
	}
	res.Rows = append(res.Rows, Row{Label: "Primary IPv4", Value: primary, Mono: true, Tone: ToneAccent})
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		res.Rows = append(res.Rows, Row{Label: "Adapter", Value: ifc.Name + "  " + ifc.HardwareAddr.String(), Mono: true})
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i].iface < lines[j].iface })
	for _, ln := range lines {
		res.Mono = append(res.Mono, fmt.Sprintf("%-18s %s", ln.iface, ln.addr))
	}
	return res
}

// LookupDNS resolves a name with the resolver this machine is configured with.
func LookupDNS(host string) *Result {
	host = strings.TrimSpace(host)
	res := &Result{Title: "Resolve " + host, Note: "Uses this machine's configured resolver."}
	if host == "" {
		res.Rows = append(res.Rows, Row{Label: "Host", Value: "Type a host name first", Tone: ToneWarn})
		return res
	}
	addrs, err := net.LookupHost(host)
	if err != nil {
		res.Rows = append(res.Rows, Row{Label: "Result", Value: "No answer", Tone: ToneBad})
		res.Note = err.Error()
	} else {
		v4, v6 := 0, 0
		for _, a := range addrs {
			if strings.Contains(a, ":") {
				v6++
			} else {
				v4++
			}
		}
		res.Rows = append(res.Rows, Row{Label: "Addresses", Value: fmt.Sprintf("%d A, %d AAAA", v4, v6), Tone: ToneGood})
		for _, a := range addrs {
			res.Mono = append(res.Mono, a)
		}
	}
	if cname, err := net.LookupCNAME(host); err == nil && strings.TrimSuffix(cname, ".") != host {
		res.Rows = append(res.Rows, Row{Label: "CNAME", Value: cname, Mono: true})
	}
	if mx, err := net.LookupMX(host); err == nil && len(mx) > 0 {
		var parts []string
		for _, m := range mx {
			if strings.TrimSuffix(m.Host, ".") == "" {
				parts = append(parts, "none, null MX")
				continue
			}
			parts = append(parts, fmt.Sprintf("%d %s", m.Pref, strings.TrimSuffix(m.Host, ".")))
		}
		res.Rows = append(res.Rows, Row{Label: "Mail", Value: strings.Join(parts, ", "), Mono: true})
	}
	if servers := dnsServers(); len(servers) > 0 {
		res.Rows = append(res.Rows, Row{Label: "Resolvers", Value: strings.Join(servers, ", "), Mono: true, Note: "configured on this machine"})
	}
	return res
}
