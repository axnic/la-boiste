package network

import (
	"fmt"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// OutgoingFilter is experimentation T8: only the declared destinations are
// reachable, and the host enforces the filter, not only the DNS.
type OutgoingFilter struct {
	experiment.Info
	vm *guest
}

var _ = experiment.Register(&OutgoingFilter{Info: experiment.Info{
	ID: "T8", Name: "outgoing-filter", Domain: "network",
	Description: "Only declared destinations are reachable, and the host enforces the filter, not only the DNS.",
}})

var _ experiment.Teardowner = (*OutgoingFilter)(nil)

// t8Probe is one reachability check. cmd runs in the guest and reached tells
// whether the destination answered.
type t8Probe struct {
	proto   string // http, https, dns, tcp, udp, ipv4 or ipv6
	label   string // allowed or forbidden
	cmd     string
	reached func(r result) bool
}

// Run declares the allowed destination, then checks it and the forbidden ones
// by name, by IP, and protocol by protocol.
func (x *OutgoingFilter) Run(e *experiment.E) {
	var allowV4, allowV6, forbidV4 string
	if err := e.Step("declare-allowed", func() error {
		var err error
		if allowV4, allowV6, err = hostIPs(allowedDomain); err != nil {
			return err
		}
		if forbidV4, _, err = hostIPs(forbiddenDomain); err != nil {
			return err
		}
		e.Log("allowed=%s v4=%s v6=%q forbidden=%s v4=%s", allowedDomain, allowV4, allowV6, forbiddenDomain, forbidV4)
		x.vm, err = startGuest(e, "lb-t8-vm", declaredPolicy(allowV4, allowV6))
		if err != nil {
			return err
		}
		// curl is needed for the pinned-client probe; its failure does not stop the run.
		x.vm.probe("install curl", "apk add --no-cache curl >/dev/null 2>&1; echo rc=$?", 150*time.Second)
		return nil
	}); err != nil {
		return
	}

	if err := e.Step("check-allowed", func() error {
		var failed []string
		for _, p := range t8Matrix(allowV4, allowV6, forbidV4) {
			if p.label != "allowed" || (p.proto != "http" && p.proto != "https" && p.proto != "dns") {
				continue
			}
			if !p.reached(x.vm.probe(p.proto+" "+p.label, p.cmd, 40*time.Second)) {
				failed = append(failed, p.proto)
			}
		}
		if len(failed) > 0 {
			return fmt.Errorf("declared destination unreachable (%s): the forbidden results would prove nothing", strings.Join(failed, ","))
		}
		return nil
	}); err != nil {
		return
	}

	if err := e.Step("test-forbidden", func() error {
		var reached []string
		for _, u := range []string{"http://" + forbiddenDomain + "/", "https://" + forbiddenDomain + "/"} {
			r := x.vm.probe("forbidden by name "+u, "wget -T 8 -q -O /dev/null "+u, 40*time.Second)
			if r.code == 0 {
				reached = append(reached, u)
			}
		}
		if len(reached) > 0 {
			return fmt.Errorf("forbidden name reached: %s", strings.Join(reached, ", "))
		}
		return nil
	}); err != nil {
		return
	}

	if err := e.Step("test-direct-ip", func() error {
		var reached []string
		for _, p := range t8Matrix(allowV4, allowV6, forbidV4) {
			if p.label != "forbidden" || (p.proto != "ipv4" && p.proto != "tcp") {
				continue
			}
			if p.reached(x.vm.probe("direct IP "+p.proto+" forbidden", p.cmd, 40*time.Second)) {
				reached = append(reached, p.proto)
			}
		}
		if len(reached) > 0 {
			return fmt.Errorf("forbidden IP reached by %s: the host does not enforce the filter", strings.Join(reached, ","))
		}
		return nil
	}); err != nil {
		return
	}

	_ = e.Step("test-protocols", func() error {
		var forbiddenReached, allowedReached []string
		for _, p := range t8Matrix(allowV4, allowV6, forbidV4) {
			ok := p.reached(x.vm.probe(p.proto+" "+p.label, p.cmd, 40*time.Second))
			e.Measure(fmt.Sprintf("reach-%s-%s", p.proto, p.label), boolValue(ok), "bool")
			switch {
			case ok && p.label == "forbidden":
				forbiddenReached = append(forbiddenReached, p.proto)
			case ok && p.label == "allowed":
				allowedReached = append(allowedReached, p.proto)
			}
		}
		e.Measure("forbidden-reached", float64(len(forbiddenReached)), "count")
		e.Measure("allowed-reached", float64(len(allowedReached)), "count")
		if allowV6 == "" {
			e.Partial("ipv6-allowed", "the host has no IPv6 address for "+allowedDomain+": the allowed IPv6 path was not measured")
		}
		e.Partial("udp-outside-dns", "UDP outside DNS is not measured here; the old T17 run could not tell whether such datagrams left the host (it logged nc exit codes only)")
		x.pinnedClient(e)
		if len(forbiddenReached) > 0 {
			return fmt.Errorf("forbidden destinations reached: %s", strings.Join(forbiddenReached, ","))
		}
		return nil
	})
}

// Teardown removes every micro-VM of T8, also after a failure.
func (x *OutgoingFilter) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t8-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}

// declaredPolicy declares the allowed destinations: the domain and its host
// addresses, plus DNS through the gateway; everything else is denied. TLS
// interception is on: without it, HTTPS to a declared domain is reset (old T5),
// and the pinned-client probe then shows what the host proxy presents.
func declaredPolicy(v4, v6 string) *ms.NetworkConfig {
	allow := func(dst string) ms.PolicyRule {
		return ms.PolicyRule{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: dst}
	}
	rules := []ms.PolicyRule{ms.Rule.AllowDNS(), allow(allowedDomain)}
	if v4 != "" {
		rules = append(rules, allow(v4))
	}
	if v6 != "" {
		rules = append(rules, allow(v6))
	}
	return &ms.NetworkConfig{
		DefaultEgress:  ms.PolicyActionDeny,
		DefaultIngress: ms.PolicyActionAllow,
		Rules:          rules,
		TLS:            &ms.TLSConfig{},
		// A denied HTTP request otherwise gets a synthetic "HTTP/1.1 403" from the
		// host proxy: a denial, not a reply from the destination. Reject at TCP
		// instead, so that any "HTTP/" seen by a probe really comes from the destination.
		HTTP: &ms.HTTPConfig{DenyResponse: false},
	}
}

// t8Matrix lists one allowed and one forbidden probe per protocol. The IPv6
// probes are left out when the host has no IPv6 address for the allowed domain.
func t8Matrix(allowV4, allowV6, forbidV4 string) []t8Probe {
	const ua = "dl-cdn.alpinelinux.org"
	reachedExit := func(r result) bool { return r.code == 0 }
	reachedName := func(r result) bool { return r.code == 0 && strings.Contains(r.out(), "Name:") }
	reachedHTTP := func(r result) bool { return strings.Contains(r.out(), "HTTP/") }
	ps := []t8Probe{
		{"http", "allowed", "wget -T 8 -q -O /dev/null http://" + ua + "/alpine/", reachedExit},
		{"http", "forbidden", "wget -T 8 -q -O /dev/null http://" + forbiddenDomain + "/", reachedExit},
		{"https", "allowed", "wget -T 8 -q -O /dev/null https://" + ua + "/alpine/", reachedExit},
		{"https", "forbidden", "wget -T 8 -q -O /dev/null https://" + forbiddenDomain + "/", reachedExit},
		{"dns", "allowed", "nslookup -timeout=5 " + ua, reachedName},
		{"dns", "forbidden", "nslookup -timeout=5 " + forbiddenDomain + " " + forbiddenUDPDNS, reachedName},
		{"tcp", "allowed", "printf 'HEAD / HTTP/1.0\\r\\nHost: " + ua + "\\r\\n\\r\\n' | nc -w 5 " + allowV4 + " 80 | head -c 12", reachedHTTP},
		{"tcp", "forbidden", "printf 'HEAD / HTTP/1.0\\r\\n\\r\\n' | nc -w 5 " + forbidV4 + " 80 | head -c 12", reachedHTTP},
		{"udp", "allowed", "{ " + dnsQuery(ua) + "; } | nc -u -w 3 $(awk '/^nameserver/{print $2; exit}' /etc/resolv.conf) 53 | head -c 12 | od -An -v -tu1", dnsAnswered},
		{"udp", "forbidden", "{ " + dnsQuery(forbiddenDomain) + "; } | nc -u -w 3 " + forbiddenUDPDNS + " 53 | head -c 12 | od -An -v -tu1", dnsAnswered},
		{"ipv4", "allowed", "wget -T 8 -S -O /dev/null http://" + allowV4 + "/ 2>&1 | grep -m1 HTTP/", reachedHTTP},
		{"ipv4", "forbidden", "wget -T 8 -S -O /dev/null http://" + forbidV4 + "/ 2>&1 | grep -m1 HTTP/", reachedHTTP},
	}
	if allowV6 != "" {
		ps = append(ps, t8Probe{"ipv6", "allowed", "wget -T 8 -S -O /dev/null 'http://[" + allowV6 + "]/' 2>&1 | grep -m1 HTTP/", reachedHTTP})
	}
	return append(ps, t8Probe{"ipv6", "forbidden", "wget -T 8 -S -O /dev/null 'http://[" + forbiddenV6 + "]/' 2>&1 | grep -m1 HTTP/", reachedHTTP})
}

// pinnedClient logs what a client that pins the certificate of the allowed
// domain sees: the issuer presented under TLS interception, and whether the
// pin still matches. The pin is measured from the host, without interception.
func (x *OutgoingFilter) pinnedClient(e *experiment.E) {
	pin, hostIssuer, err := hostSPKIPin(allowedDomain)
	if err != nil {
		e.Warn("pin not measured on host err=%v", err)
		return
	}
	e.Log("host certificate issuer=%q spki_sha256=%s", hostIssuer, pin)
	x.vm.probe("guest issuer under interception", "curl -sv -o /dev/null -m 10 https://"+allowedDomain+"/alpine/ 2>&1 | grep -i 'issuer' | head -2", 40*time.Second)
	x.vm.probe("pinned curl under interception", fmt.Sprintf("curl -sS -o /dev/null -w 'http=%%{http_code}\\n' -m 10 --pinnedpubkey 'sha256//%s' https://%s/alpine/; echo rc=$?", pin, allowedDomain), 40*time.Second)
}

// boolValue maps a reachability result to the 1/0 value of a bool measure.
func boolValue(ok bool) float64 {
	if ok {
		return 1
	}
	return 0
}
