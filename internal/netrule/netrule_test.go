package netrule

import "testing"

func TestRule(t *testing.T) {
	for in, want := range map[string]struct{ dest, port, proto string }{
		"github.com":        {"github.com", "", "tcp"},
		"*.example.org":     {".example.org", "", "tcp"},
		"a.example.com:443": {"a.example.com", "443", "tcp"},
		"10.0.0.0/8:80/udp": {"10.0.0.0/8", "80", "udp"},
		"192.168.1.5":       {"192.168.1.5", "", "tcp"},
	} {
		got := Rule(in)
		if got.Destination != want.dest || got.Port != want.port || string(got.Protocols[0]) != want.proto {
			t.Errorf("%s: got %+v", in, got)
		}
	}
}

func TestLocal(t *testing.T) {
	for rule, want := range map[string]bool{
		"api.example.com":      false,
		"8.8.8.8":              false,
		"8.8.8.0/24:53/udp":    false,
		"192.168.1.10":         true,
		"10.0.0.0/8:443":       true,
		"172.16.4.4":           true,
		"172.32.0.1":           false,
		"127.0.0.1:8080":       true,
		"169.254.169.254":      true,
		"0.0.0.0/0":            true, // covers the local network too
		"printer.local":        true,
		"*.corp.internal:443":  true,
		"host.docker.internal": true,
		"example.com:443/udp":  false,
		"1.1.1.1/32":           false,
	} {
		if got := Local(rule); got != want {
			t.Errorf("Local(%q) = %v, want %v", rule, got, want)
		}
	}
}
