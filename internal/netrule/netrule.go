// Package netrule maps an outbound rule of the configuration to a msb rule.
package netrule

import (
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
