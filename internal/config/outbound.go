package config

import (
	"net/netip"
	"strings"
)

// localBlocks are the address ranges of the local network.
var localBlocks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("192.168.0.0/16"),
}

// OpensLocalNetwork reports whether an outbound rule "target[:port][/udp]"
// opens the local network: an address or a range that touches a private,
// loopback or link-local block, or a domain made for local use (.local,
// .internal...).
func OpensLocalNetwork(rule string) bool {
	t := strings.TrimSuffix(rule, "/udp")
	if i := strings.LastIndex(t, ":"); i >= 0 {
		t = t[:i]
	}
	host, bits, _ := strings.Cut(t, "/")
	if a, err := netip.ParseAddr(host); err == nil {
		if bits == "" {
			bits = "32"
		}
		pfx, err := netip.ParsePrefix(a.String() + "/" + bits)
		if err != nil {
			return false
		}
		for _, b := range localBlocks {
			if pfx.Overlaps(b) {
				return true
			}
		}
		return false
	}
	for _, suf := range []string{".local", ".internal", ".lan", ".home.arpa", ".localhost", ".localdomain"} {
		if strings.HasSuffix(t, suf) {
			return true
		}
	}
	return false
}
