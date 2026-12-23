package config

import "testing"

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
