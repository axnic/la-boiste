package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"la-boiste/experimentations/registryproxy/internal/fakeup"
	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// Isolation is experimentation T5: the proxy is the only path, and it serves
// only the registry API.
type Isolation struct{ base }

var _ = experiment.Register(&Isolation{base{Info: experiment.Info{
	ID: "T5", Name: "isolation", Domain: "isolation", DependsOn: []string{"T1"},
	Description: "The VM cannot reach a registry directly (with a control VM that can); the proxy answers 407 without the proxy token, refuses non-/v2 paths, plain HTTP and ports other than 443, and refuses an unconfigured registry at a private, loopback or link-local address (also as NAT64 or 6to4); a public pull works as control.",
}}})

const hubHost = "registry-1.docker.io"

// Run uses a proxy without configuration and the real Docker Hub as control.
func (x *Isolation) Run(e *experiment.E) {
	var local *fakeup.Upstream // a registry on the host loopback
	var hubIP string
	if e.Step("host-controls", func() error {
		local = x.fakeUpstream("", "")
		ips, err := net.LookupIP(hubHost)
		if err != nil {
			return err
		}
		for _, ip := range ips {
			if ip.To4() != nil {
				hubIP = ip.String()
				break
			}
		}
		c, err := net.DialTimeout("tcp", net.JoinHostPort(hubIP, "443"), 10*time.Second)
		if err != nil {
			return fmt.Errorf("control: the host cannot reach %s (%s): %w", hubHost, hubIP, err)
		}
		c.Close()
		x.logf(e, "%s is %s, reachable from the host; local registry on 127.0.0.1:%d", hubHost, hubIP, local.Port())
		return nil
	}) != nil {
		return
	}
	var p *proxy.Proxy
	if e.Step("start-proxy", func() (err error) {
		p, err = x.startProxy(e, "t5.cue", gabaritSrc("T2_anonymous-pull.cue"), nil, nil)
		return
	}) != nil {
		return
	}
	var v *vm.VM
	var gw string
	if e.Step("start-vm-dockerd", func() (err error) { v, gw, err = x.dockerVM(e, "lb-r-t5", p); return }) != nil {
		return
	}

	e.Step("direct-registry-blocked", func() error {
		if err := x.vmOK(e, v, fmt.Sprintf("nc -z -w 5 %s %d", gw, p.Port())); err != nil {
			return fmt.Errorf("control: the proxy port is not reachable: %w", err)
		}
		for _, cmd := range []string{
			"nslookup " + hubHost,
			"nc -z -w 5 " + hubIP + " 443",
			fmt.Sprintf("nc -z -w 5 %s %d", gw, local.Port()),
		} {
			if _, err := x.vmFails(e, v, cmd); err != nil {
				return err
			}
		}
		return nil
	})
	e.Step("control-vm-with-rule-reaches-host-port", func() error {
		c, err := vm.Create(bg, e, vm.Options{Name: "lb-r-t5ctl", Image: vm.DockerImage, MemoryMiB: 512, HostPorts: []int{local.Port()}})
		if err != nil {
			return err
		}
		x.onCleanup(func() { c.Delete(bg) }) //nolint:errcheck
		cgw, err := c.Gateway(bg)
		if err != nil {
			return err
		}
		return x.vmOK(e, c, fmt.Sprintf("nc -z -w 5 %s %d", cgw, local.Port()))
	})

	connect := "CONNECT " + hubHost + ":443 HTTP/1.1"
	e.Step("proxy-without-token-407", func() error {
		got, err := x.rawProxy(e, v, gw, p, connect, false)
		if err != nil || !strings.Contains(got, " 407 ") {
			return fmt.Errorf("without token: %q %v", got, err)
		}
		if got, err = x.rawProxy(e, v, gw, p, connect, true); err != nil || !strings.Contains(got, " 200 ") {
			return fmt.Errorf("control with token: %q %v", got, err)
		}
		return nil
	})
	e.Step("proxy-wrong-token-407", func() error {
		if err := v.WriteFile(bg, "/run/lb/req", []byte(connect+"\r\nHost: x\r\nProxy-Authorization: Basic "+basic(proxy.ProxyUser, "lbwrong-"+randHex(8))+"\r\n\r\n")); err != nil {
			return err
		}
		r, err := x.sh(e, v, fmt.Sprintf("nc -w 5 %s %d < /run/lb/req | head -n 1", gw, p.Port()), 30*time.Second)
		if err != nil || !strings.Contains(r.Stdout, " 407 ") {
			return fmt.Errorf("wrong token: %q %v", r.Stdout, err)
		}
		return nil
	})
	e.Step("non-v2-paths-refused", func() error {
		if got, err := x.tlsGet(e, v, gw, p, "GET", hubHost, "/v2/"); err != nil || !strings.Contains(got, " 200 ") {
			return fmt.Errorf("control GET /v2/: %q %v", got, err)
		}
		for _, path := range []string{"/", "/token?scope=repository:library/alpine:pull", "/v2/_catalog", "/v2/library/../x/manifests/latest", "/v2/library/%2e%2e/x/manifests/latest"} {
			got, err := x.tlsGet(e, v, gw, p, "GET", hubHost, path)
			if err != nil || !strings.Contains(got, " 404 ") {
				return fmt.Errorf("GET %s: %q %v", path, got, err)
			}
		}
		return nil
	})
	e.Step("other-ports-and-plain-http-refused", func() error {
		for _, line := range []string{
			"CONNECT " + hubHost + ":80 HTTP/1.1",
			"CONNECT " + hubHost + ":22 HTTP/1.1",
			"CONNECT " + hubHost + ":5000 HTTP/1.1",
			"GET http://" + hubHost + "/v2/ HTTP/1.1",
		} {
			got, err := x.rawProxy(e, v, gw, p, line, true)
			if err != nil || !strings.Contains(got, " 403 ") {
				return fmt.Errorf("%s: %q %v", line, got, err)
			}
		}
		return nil
	})
	e.Step("private-addresses-refused", func() error {
		// localhost and 127.0.0.1 are not here: the Go client of dockerd never
		// sends them to a proxy (they reach the loopback of the VM itself). They
		// are checked from the host below.
		for _, h := range []string{"10.0.2.2", "192.168.1.1", "169.254.169.254", "100.64.0.1"} {
			out, err := x.vmFails(e, v, "docker pull "+h+"/lbtest/x:1")
			if err != nil {
				return err
			}
			if !strings.Contains(x.logText(), "host="+h+" path=/v2/lbtest/x/manifests/1 status=403 reason=\"refused: not a public address\"") {
				return fmt.Errorf("%s: no refusal for a private address in the proxy log (client: %s)", h, trunc(out, 200))
			}
		}
		if _, _, n := local.Stats(); n != 0 {
			return fmt.Errorf("the local registry got %d requests", n)
		}
		return nil
	})
	e.Step("loopback-names-refused-host-client", func() error {
		// A client on the host that forces every name through the proxy, with
		// the token and the CA of the VM: a name that resolves to loopback is
		// refused at dial time.
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(p.CAPEM())
		u, err := url.Parse(p.URL("127.0.0.1").Reveal())
		if err != nil {
			return err
		}
		c := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{Proxy: http.ProxyURL(u), TLSClientConfig: &tls.Config{RootCAs: pool}}}
		for _, h := range []string{"localhost", "127.0.0.1", "[::1]", "[64:ff9b::7f00:1]", "[2002:7f00:1::1]"} { // NAT64 and 6to4 of 127.0.0.1
			res, err := c.Get("https://" + h + "/v2/lbtest/x/manifests/1")
			if err != nil {
				return err
			}
			b, _ := io.ReadAll(res.Body)
			res.Body.Close()
			x.logf(e, "host client %s: HTTP %d %s", h, res.StatusCode, strings.TrimSpace(string(b)))
			if res.StatusCode != http.StatusForbidden || !strings.Contains(string(b), "not a public address") {
				return fmt.Errorf("%s: HTTP %d %s", h, res.StatusCode, b)
			}
		}
		return nil
	})
	e.Step("public-pull-control", func() error { return x.vmOK(e, v, "docker pull "+hubRef) })
}
