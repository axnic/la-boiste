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
