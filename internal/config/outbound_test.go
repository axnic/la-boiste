package config

import (
	"slices"
	"testing"
)

func TestOpensLocalNetwork(t *testing.T) {
	t.Parallel()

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
		"100.101.102.103":      true, // Tailscale
		"100.64.0.0/10:22":     true,
		"100.128.0.1":          false,
		"*.tail1234.ts.net":    true,
		"nas.tail1234.ts.net":  true,
	} {
		if got := OpensLocalNetwork(rule); got != want {
			t.Errorf("OpensLocalNetwork(%q) = %v, want %v", rule, got, want)
		}
	}
}

func TestNeedsRelaxed(t *testing.T) {
	for rule, want := range map[string]bool{
		"github.com:443": false, "github.com": false, "*.github.com": false, "github.com:22": true, "imap.gmail.com:993": true,
		"time.cloudflare.com:123/udp": true, "104.131.112.139:22": false, "10.0.0.0/8:22": false, "162.159.200.123:123/udp": false,
	} {
		if got := NeedsRelaxed(rule); got != want {
			t.Errorf("NeedsRelaxed(%q) = %v, want %v", rule, got, want)
		}
	}
}

func TestRelaxed(t *testing.T) {
	yes, no := true, false

	for _, tt := range []struct {
		name   string
		rules  []string
		strict *bool
		want   bool
	}{
		{"https only", []string{"github.com:443", "10.0.0.1:22"}, nil, false},
		{"domain on port 22, auto", []string{"github.com:443", "github.com:22"}, nil, true},
		{"domain on port 22, strict true", []string{"github.com:22"}, &yes, false},
		{"https only, strict false", []string{"github.com:443"}, &no, true},
	} {
		if got := Relaxed(tt.rules, tt.strict); got != tt.want {
			t.Errorf("%s: Relaxed = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// The last level that writes a rule decides: true allows, false denies, null
// erases what the wider levels say. The keys "@public" and "@private" do the same by group.
func TestEffective(t *testing.T) {
	t.Parallel()

	root := map[string]any{"a.com": true, "b.com": true, "c.com": false, "@public": true, "@private": true}
	own := map[string]any{"a.com": false, "b.com": nil, "c.com": true, "d.com": true, "@private": nil}

	allow, deny, prof := effective(root, own)
	if !slices.Equal(allow, Set{"c.com", "d.com"}) || !slices.Equal(deny, Set{"a.com"}) || !slices.Equal(prof, Set{"public"}) {
		t.Errorf("allow %v, deny %v, profiles %v", allow, deny, prof)
	}
}
