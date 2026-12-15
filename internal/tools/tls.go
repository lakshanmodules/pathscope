package tools

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"

	"bytes"
)

// TLSCheck reads the certificate a host presents and reports when it expires.
func TLSCheck(host string) *Result {
	host = strings.TrimSpace(host)
	res := &Result{
		Title: "Certificate " + host,
		Note:  "Reads the certificate the server presents and checks it against this machine's trust store.",
	}
	if host == "" {
		res.Rows = append(res.Rows, Row{Label: "Host", Value: "Type a host name first", Tone: ToneWarn})
		return res
	}
	name, port := host, "443"
	if h, p, err := net.SplitHostPort(host); err == nil {
		name, port = h, p
	}
	addr := net.JoinHostPort(name, port)
	dialer := &net.Dialer{Timeout: 8 * time.Second}

	conn, err := tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: name})
	verified := true
	if err != nil {
		// A trust failure still leaves the certificate readable, so the
		// expiry can be reported with the reason it failed.
		verified = false
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: name, InsecureSkipVerify: true})
		if err != nil {
			res.Rows = append(res.Rows, Row{Label: "Result", Value: "Could not connect", Tone: ToneBad})
			res.Note = err.Error()
			return res
		}
	}
	defer conn.Close()

	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		res.Rows = append(res.Rows, Row{Label: "Result", Value: "No certificate presented", Tone: ToneBad})
		return res
	}
	cert := state.PeerCertificates[0]
	days := int(time.Until(cert.NotAfter).Hours() / 24)

	res.Rows = append(res.Rows, Row{Label: "Subject", Value: cert.Subject.CommonName, Mono: true})
	res.Rows = append(res.Rows, Row{Label: "Issuer", Value: cert.Issuer.CommonName, Mono: true})

	tone := ToneGood
	switch {
	case days < 0:
		tone = ToneBad
	case days < 14:
		tone = ToneBad
	case days < 30:
		tone = ToneWarn
	}
	left := fmt.Sprintf("%d days left", days)
	if days < 0 {
		left = fmt.Sprintf("expired %d days ago", -days)
	}
	res.Rows = append(res.Rows, Row{Label: "Expires", Value: cert.NotAfter.Format("2 Jan 2006 15:04 MST"), Mono: true})
	res.Rows = append(res.Rows, Row{Label: "Days left", Value: left, Tone: tone, Note: "issued " + cert.NotBefore.Format("2 Jan 2006")})

	if verified {
		res.Rows = append(res.Rows, Row{Label: "Trusted", Value: "Yes, chain verified", Tone: ToneGood})
	} else {
		res.Rows = append(res.Rows, Row{Label: "Trusted", Value: "No, chain did not verify", Tone: ToneBad, Note: "the certificate was still read"})
	}
	res.Rows = append(res.Rows, Row{Label: "Protocol", Value: tlsName(state.Version) + ", " + tls.CipherSuiteName(state.CipherSuite), Mono: true})

	if len(cert.DNSNames) > 0 {
		res.Mono = append(res.Mono, cert.DNSNames...)
	}
	return res
}

func tlsName(v uint16) string {
	switch v {
	case tls.VersionTLS13:
		return "TLS 1.3"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS10:
		return "TLS 1.0"
	}
	return "unknown"
}

// FormatJSON formats or minifies JSON and reports what is wrong when it is not
// valid. The returned text is empty when the input cannot be parsed.
func FormatJSON(in string, minify bool) (string, *Result) {
	res := &Result{Title: "JSON", Tone: TonePlain}
	trimmed := strings.TrimSpace(in)
	if trimmed == "" {
		res.Tone = ToneWarn
		res.Rows = append(res.Rows, Row{Label: "Status", Value: "Nothing to check", Tone: ToneWarn})
		res.Note = "Paste JSON into the box, then press Format."
		return "", res
	}

	var out bytes.Buffer
	var err error
	if minify {
		err = json.Compact(&out, []byte(trimmed))
	} else {
		err = json.Indent(&out, []byte(trimmed), "", "  ")
	}
	if err != nil {
		res.Tone = ToneBad
		res.Rows = append(res.Rows, Row{Label: "Status", Value: "Not valid", Tone: ToneBad})
		line, col := 1, 1
		if se, ok := err.(*json.SyntaxError); ok {
			for i, r := range trimmed {
				if int64(i) >= se.Offset {
					break
				}
				if r == '\n' {
					line++
					col = 1
				} else {
					col++
				}
			}
		}
		res.Rows = append(res.Rows, Row{Label: "Problem", Value: err.Error(), Mono: true,
			Note: fmt.Sprintf("around line %d, column %d", line, col)})
		return "", res
	}

	var any interface{}
	kind := "value"
	if err := json.Unmarshal([]byte(trimmed), &any); err == nil {
		switch v := any.(type) {
		case map[string]interface{}:
			kind = fmt.Sprintf("object, %d keys", len(v))
		case []interface{}:
			kind = fmt.Sprintf("array, %d items", len(v))
		}
	}
	res.Tone = ToneGood
	res.Rows = append(res.Rows, Row{Label: "Status", Value: "Valid", Tone: ToneGood})
	res.Rows = append(res.Rows, Row{Label: "Top level", Value: kind})
	res.Rows = append(res.Rows, Row{Label: "Size", Value: fmt.Sprintf("%d bytes in, %d bytes out", len(trimmed), out.Len()), Mono: true})
	res.Note = "Formatted in place. The box now holds the result."
	return out.String(), res
}
