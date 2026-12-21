// Package netrule maps an outbound rule of the configuration to a msb rule,
// and tells which rules open the local network.
package netrule

import (
	"net/netip"
	"strings"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// Rule maps "target[:port][/udp]" to a msb allow rule. No port: all ports. No
// "/udp": TCP. msb writes a wildcard as a leading dot: "*.example.org" is
// ".example.org".
func Rule(r string) ms.PolicyRule {
	p := ms.PolicyRule{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress,
		Protocols: []ms.PolicyProtocol{ms.PolicyProtocolTCP}}
	if t, ok := strings.CutSuffix(r, "/udp"); ok {
		r, p.Protocols = t, []ms.PolicyProtocol{ms.PolicyProtocolUDP}
	}
	// The target is a domain or an IPv4 with an optional "/prefix": the only
	// colon is the one of the port.
	if i := strings.LastIndex(r, ":"); i >= 0 {
		r, p.Port = r[:i], r[i+1:]
	}
	p.Destination = strings.TrimPrefix(r, "*")
	return p
}

// Rules maps a list of rules.
func Rules(rs []string) []ms.PolicyRule {
	out := make([]ms.PolicyRule, 0, len(rs))
	for _, r := range rs {
		out = append(out, Rule(r))
	}
	return out
}

// localBlocks are the address ranges of the local network.
var localBlocks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("192.168.0.0/16"),
}

// Local reports whether a rule opens the local network: an address or a range
// that touches a private, loopback or link-local block, or a domain made for
// local use (.local, .internal...).
func Local(rule string) bool {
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
