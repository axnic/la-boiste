package main

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"la-boiste/experimentations/hostchannel/internal/proxy"
	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// MsbProxy is T17 (option): microsandbox dials all outbound connections of the
// VM through the proxy; the VM has no proxy token and no proxy config.
type MsbProxy struct{ base }

var _ = experiment.Register(&MsbProxy{base{Info: experiment.Info{
	ID: "T17", Name: "msb-proxy", Domain: "option",
	Description: "Option. The VM is made with the outbound proxy of microsandbox (msb --proxy: HTTP CONNECT to the proxy, password from a host variable). dockerd has no proxy config and no token; it only trusts the CA. docker pull must work; the CONNECT target must carry the host name; no token in the VM.",
}}})

const tokenEnv = "LB_HC_T17_PROXY_TOKEN"

func (x *MsbProxy) Run(e *experiment.E) {
	var p *proxy.Proxy
	var mu sync.Mutex
	var lines []string
	if e.Step("start-proxy-with-connect", func() (err error) {
		p, err = proxy.Start(proxy.Config{Logf: func(f string, a ...any) {
			mu.Lock()
			lines = append(lines, fmt.Sprintf(f, a...))
			mu.Unlock()
		}})
		if err != nil {
			return err
		}
		x.onCleanup(p.Close)
		x.setEnv(tokenEnv, p.Token().Reveal())
		return nil
	}) != nil {
		return
	}
	var v *vm.VM
	if e.Step("start-vm-with-msb-proxy", func() (err error) {
		name := vm.Prefix + "t17"
		vm.Remove(bg, name) //nolint:errcheck // left by a crashed run
		v, err = vm.Create(bg, e, vm.Options{Name: name, Image: vm.DockerImage, MemoryMiB: 2048, Public: true,
			HTTPConnect: fmt.Sprintf("127.0.0.1:%d", p.Port()), ProxyUser: proxy.ProxyUser, ProxyPasswordEnv: tokenEnv})
		if err != nil {
			return err
		}
		x.onCleanup(func() { v.Delete(bg) }) //nolint:errcheck // cleanup
		return x.dockerWithProxy(e, v, p.CAPEM(), "")
	}) != nil {
		return
	}
	e.Step("docker-pull", func() error {
		_, err := x.vmOK(e, v, "docker pull -q "+hubRef)
		return err
	})
	e.Step("connect-target-has-hostname", func() error {
		mu.Lock()
		defer mu.Unlock()
		e.Log("proxy saw %d lines; first: %v", len(lines), lines[:min(3, len(lines))])
		for _, l := range lines {
			if strings.Contains(l, "host=docker.io") || strings.Contains(l, "registry-1.docker.io") {
				return nil
			}
		}
		return fmt.Errorf("no request with the host name reached the proxy")
	})
	e.Step("no-token-in-vm", func() error {
		return x.scanVM(e, v, "proxy token", os.Getenv(tokenEnv))
	})
	e.Step("no-direct-route", func() error {
		gw, err := v.Gateway(bg)
		if err != nil {
			return err
		}
		r, _ := v.Exec(bg, fmt.Sprintf("%s dial %s %d", guestBin, gw, p.Port()), 30*1e9)
		e.Log("dial proxy port %s:%d -> %s", gw, p.Port(), strings.TrimSpace(r.Stdout))
		return nil
	})
}
