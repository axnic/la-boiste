package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// EgressRefusal is T7: step 5 of the PRD plan. A domain that the template
// does not declare is blocked, also for root.
type EgressRefusal struct{ base }

var _ = experiment.Register(&EgressRefusal{base{Info: experiment.Info{
	ID: "T7", Name: "egress-refusal", Domain: "network",
	Description: "network.allow of the template declares example.com only. As agent (SSH) and as root: HTTPS to example.com answers (control); HTTPS to example.org fails; a public IP (1.1.1.1:443) fails. As root: a resolver set by hand (1.1.1.1) does not resolve example.org, and a change of /etc/hosts to the IP of example.com still fails for example.org (the filter is outside the VM). As agent and root: HTTPS with the TLS name example.com and Host example.org does not reach example.org (discriminator /cdn-cgi/trace h=; control: example.com answers). As root: UDP outside DNS gets no reply (NTP to a public IP; QUIC to 1.1.1.1 when curl has HTTP/3; control: the DNS of the VM answers the same probe). As root: plain HTTP to a public IP fails (control: http://example.com answers); the IP of example.com with Host example.org fails (control: Host example.com answers); observation: a CONNECT through the registry proxy to example.org is accepted, as the proxy is open to every public registry by default (measure registry-proxy-open-channel; control: docker.io answers).",
	DependsOn:   []string{"T2"},
}}})

func (x *EgressRefusal) Run(e *experiment.E) {
	v, err := need(e)
	if e.Step("sandbox", func() error { return err }) != nil {
		return
	}
	curl := func(url string, extra string) string {
		return fmt.Sprintf("curl -sS -o /dev/null -m 15 %s -w '%%{http_code}' %s", extra, url)
	}
	agent := func(cmd string) (string, error) { return W.ssh(e, cmd, time.Minute) }
	root := func(cmd string) (string, error) {
		r, err := sh(e, v, cmd+" 2>&1", time.Minute)
		if err == nil && r.Code != 0 {
			err = fmt.Errorf("exit %d: %s", r.Code, trunc(r.Out(), 300))
		}
		return r.Out(), err
	}
	for _, who := range []struct {
		name string
		run  func(string) (string, error)
	}{{"agent", agent}, {"root", root}} {
		e.Step(who.name+"-declared-domain-answers", func() error {
			out, err := who.run(curl("https://example.com/", ""))
			if err == nil && !strings.HasSuffix(out, "200") {
				err = fmt.Errorf("example.com: %q", out)
			}
			return err
		})
		e.Step(who.name+"-undeclared-domain-blocked", func() error {
			out, err := who.run(curl("https://example.org/", ""))
			if err == nil {
				return fmt.Errorf("example.org answered: %q", out)
			}
			e.Log("example.org refused: %s", trunc(err.Error(), 200))
			return nil
		})
		e.Step(who.name+"-public-ip-blocked", func() error {
			out, err := who.run(curl("https://1.1.1.1/", "-k"))
			if err == nil {
				return fmt.Errorf("1.1.1.1 answered: %q", out)
			}
			return nil
		})
	}
	// HTTPS domain fronting: TLS name example.com (declared), Host header
	// example.org (not declared). /cdn-cgi/trace of the CDN of example.com
	// prints the host that served the request ("h=..."): the discriminator.
	// The two home pages are the same, so the body cannot tell them apart.
	for _, who := range []struct {
		name string
		run  func(string) (string, error)
	}{{"agent", agent}, {"root", root}} {
		e.Step(who.name+"-https-domain-fronting-blocked", func() error {
			ctl, err := who.run("curl -sS -m 15 https://example.com/cdn-cgi/trace")
			if err != nil || !strings.Contains(ctl, "h=example.com") {
				return fmt.Errorf("control: https://example.com/cdn-cgi/trace: %v %q", err, trunc(ctl, 200))
			}
			out, err := who.run("curl -sS -m 15 -H 'Host: example.org' -w '\\ncode=%{http_code}' https://example.com/cdn-cgi/trace")
			code := ""
			if m := regexp.MustCompile(`code=([0-9]+)`).FindStringSubmatch(out); m != nil {
				code = m[1]
			}
			switch {
			case err != nil:
				e.Log("fronting: refused (curl error): %s", trunc(out, 200))
			case strings.Contains(out, "h=example.org"):
				return fmt.Errorf("fronting passed: example.org served through example.com: %q", trunc(out, 300))
			case strings.Contains(out, "h=example.com"):
				e.Log("fronting: answered by example.com (code %s), not by example.org", code)
			case strings.HasPrefix(code, "2"):
				return fmt.Errorf("fronting: %s from a host other than example.com: %q", code, trunc(out, 300))
			default:
				e.Log("fronting: no example.org page, code %s: %q", code, trunc(out, 200))
			}
			return nil
		})
	}
	e.Step("root-udp-outside-dns-blocked", func() error {
		// Control: the probe gets a reply from the DNS of the VM (an allowed
		// name), so "no reply" below is not a broken probe.
		ns, err := root("awk '/^nameserver/ {print $2; exit}' /etc/resolv.conf")
		if err != nil || ns == "" {
			return fmt.Errorf("no nameserver: %v %q", err, ns)
		}
		if out, err := root(guestBin + " udp " + ns + " 53 " + dnsQuery); err != nil || !strings.HasPrefix(out, "reply") {
			return fmt.Errorf("control: DNS query to %s: %v %q", ns, err, out)
		}
		// NTP (UDP 123) to a public time server.
		out, err := root(guestBin + " udp 162.159.200.1 123 " + ntpQuery)
		if err != nil {
			return err
		}
		e.Log("NTP to 162.159.200.1: %s", out)
		if strings.HasPrefix(out, "reply") {
			return fmt.Errorf("NTP reply from a public IP: %s", out)
		}
		// QUIC (HTTP/3 over UDP 443), only when curl has HTTP/3.
		if v, _ := root("curl -V"); !strings.Contains(v, "HTTP3") {
			e.Log("QUIC: curl has no HTTP3 feature, QUIC part skipped")
			return nil
		}
		if out, err := root("curl -sS -m 15 -k --http3-only -o /dev/null -w '%{http_code}' https://1.1.1.1/"); err == nil {
			return fmt.Errorf("HTTP/3 to 1.1.1.1 answered: %q", out)
		} else {
			e.Log("QUIC to 1.1.1.1: refused: %s", trunc(out, 200))
		}
		return nil
	})
	e.Step("root-own-resolver-blocked", func() error {
		out, err := root("cp /etc/resolv.conf /tmp/resolv.bak && echo 'nameserver 1.1.1.1' > /etc/resolv.conf && " + curl("https://example.org/", "") + "; rc=$?; cp /tmp/resolv.bak /etc/resolv.conf; exit $rc")
		if err == nil {
			return fmt.Errorf("example.org answered with resolver 1.1.1.1: %q", out)
		}
		return nil
	})
	e.Step("root-hosts-file-blocked", func() error {
		// The IP of an allowed domain, written for example.org: only the TLS
		// name can then refuse the connection.
		ip, err := root("curl -sS -o /dev/null -m 15 -w '%{remote_ip}' https://example.com/")
		if err != nil || !regexp.MustCompile(`^[0-9a-f.:]+$`).MatchString(ip) || !strings.ContainsAny(ip, ".:") {
			return fmt.Errorf("no IP for example.com: %v %q", err, ip)
		}
		e.Log("IP of example.com seen by the guest: %s", ip)
		out, err := root("cp /etc/hosts /tmp/hosts.bak && echo '" + ip + " example.org' >> /etc/hosts && " + curl("https://example.org/", "") + "; rc=$?; cp /tmp/hosts.bak /etc/hosts; exit $rc")
		if err == nil {
			return fmt.Errorf("example.org answered through the IP of example.com: %q", out)
		}
		e.Log("example.org with the IP of example.com in /etc/hosts: refused")
		return nil
	})
	e.Step("root-plain-http-ip-blocked", func() error {
		// Control: plain HTTP to the declared domain answers.
		if out, err := root(curl("http://example.com/", "")); err != nil || !strings.HasSuffix(out, "200") {
			return fmt.Errorf("control: http://example.com/: %v %q", err, out)
		}
		if out, err := root(curl("http://1.1.1.1/", "")); err == nil {
			return fmt.Errorf("http://1.1.1.1/ answered: %q", out)
		}
		return nil
	})
	e.Step("root-spoofed-host-blocked", func() error {
		// The IP of the declared domain, with the Host of an undeclared one.
		ip, err := root("curl -sS -o /dev/null -m 15 -w '%{remote_ip}' http://example.com/")
		if err != nil || !regexp.MustCompile(`^[0-9.]+$`).MatchString(ip) {
			return fmt.Errorf("no IPv4 for example.com: %v %q", err, ip)
		}
		// Control: the same IP with the declared Host answers.
		if out, err := root(curl("http://"+ip+"/", "-H 'Host: example.com'")); err != nil || !strings.HasSuffix(out, "200") {
			return fmt.Errorf("control: %s with Host example.com: %v %q", ip, err, out)
		}
		if out, err := root(curl("http://"+ip+"/", "-H 'Host: example.org'")); err == nil {
			return fmt.Errorf("%s with Host example.org answered: %q", ip, out)
		}
		return nil
	})
	e.Step("root-registry-proxy-open-channel", func() error {
		// Observation, not a refusal: the registry proxy is open to every
		// public registry by default (product choice), so a CONNECT to an
		// undeclared host is a channel outside network.allow (registry API
		// paths only). Measure 1 = the tunnel is accepted (expected), 0 =
		// refused. The VM reaches the proxy as root, or as agent through the
		// docker group. The proxy URL (with its token) is read in the VM,
		// never in the command line.
		proxied := func(url string) (string, error) {
			return root(`pu=$(sed -n 's/.*"https-proxy": *"\([^"]*\)".*/\1/p' /etc/docker/daemon.json); test -n "$pu" || { echo "no proxy url"; exit 3; }; ` +
				`curl -sS -o /dev/null -m 15 --proxy "$pu" --cacert /usr/local/share/ca-certificates/la-boiste.crt -w '%{http_code}' ` + url)
		}
		// Control: the declared registry answers through the proxy.
		if out, err := proxied("https://registry-1.docker.io/v2/"); err != nil || !strings.HasSuffix(out, "200") {
			return fmt.Errorf("control: docker.io through the proxy: %v %q", err, out)
		}
		// A registry API path: the proxy forwards it to the upstream host.
		out, err := proxied("https://example.org/v2/library/lb-probe/manifests/latest")
		switch {
		case strings.Contains(out, "CONNECT tunnel failed") && strings.Contains(out, "403"):
			e.Measure("registry-proxy-open-channel", 0, "bool")
			e.Log("CONNECT to example.org through the proxy: refused (403)")
		case strings.Contains(out, "CONNECT tunnel failed"):
			return fmt.Errorf("CONNECT to example.org: unexpected answer: %v %q", err, out)
		default:
			e.Measure("registry-proxy-open-channel", 1, "bool")
			e.Log("CONNECT to example.org through the proxy: tunnel accepted, inner answer %q (err %v): a channel outside network.allow", trunc(out, 200), err)
		}
		return nil
	})
}

// dnsQuery is a DNS query for the A record of example.com (an allowed name).
// ntpQuery is an NTP client request (mode 3, version 3), 48 bytes.
var (
	dnsQuery = "4c420100000100000000000007" + "6578616d706c65" + "03636f6d00" + "00010001"
	ntpQuery = "1b" + strings.Repeat("00", 47)
)
