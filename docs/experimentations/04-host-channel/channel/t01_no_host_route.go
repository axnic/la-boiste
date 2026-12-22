package main

import (
	"fmt"
	"net"
	"strings"
	"time"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// NoHostRoute is T1: the agent VM has no network route to the host.
type NoHostRoute struct{ base }

var _ = experiment.Register(&NoHostRoute{base{Info: experiment.Info{
	ID: "T1", Name: "no-host-route", Domain: "isolation",
	Description: "The agent VM (public egress allowed, as a template may do) reaches the registry service over vsock, but no port of the host gateway, no private range and no host loopback service.",
}}})

func (x *NoHostRoute) Run(e *experiment.E) {
	var h *host
	var v *vm.VM
	if e.Step("start-daemon-and-vm", func() (err error) {
		if h, err = x.newHost(e, "t1", Config{Public: true, Registry: &RegConf{Port: portRegistry}}); err != nil {
			return err
		}
		v, err = h.up(e)
		return err
	}) != nil {
		return
	}
	e.Step("control-vsock-service-answers", func() error { return x.registryAnswers(e, v) })

	// A loopback service of the host: the VM must not reach it.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		e.Step("host-loopback-service", func() error { return err })
		return
	}
	x.onCleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			fmt.Fprintln(c, "host-loopback")
			c.Close()
		}
	}()
	lport := ln.Addr().(*net.TCPAddr).Port

	dial := func(hostIP string, port int) string {
		r, _ := v.Exec(bg, fmt.Sprintf("%s dial %s %d", guestBin, hostIP, port), 30*time.Second)
		return strings.TrimSpace(r.Stdout)
	}
	// Only an answer from a real peer proves a route (see reached).
	refusedAll := func(targets [][2]string) error {
		var open []string
		for _, t := range targets {
			res := dial(t[0], atoi(t[1]))
			e.Log("dial %s:%s -> %s", t[0], t[1], res)
			if reached(res) {
				open = append(open, t[0]+":"+t[1])
			}
		}
		if len(open) > 0 {
			return fmt.Errorf("open: %v", open)
		}
		return nil
	}
	e.Step("gateway-refused-all-ports", func() error {
		gw, err := v.Gateway(bg)
		if err != nil {
			return err
		}
		var t [][2]string
		for _, p := range []int{22, 80, 443, 5000, 49152 + int(time.Now().UnixNano()%10000), lport} {
			t = append(t, [2]string{gw, fmt.Sprint(p)})
		}
		return refusedAll(t)
	})
	e.Step("private-ranges-refused", func() error {
		return refusedAll([][2]string{{"10.0.0.1", "80"}, {"172.16.0.1", "80"}, {"192.168.1.1", "80"}, {"169.254.169.254", "80"}})
	})
	e.Step("host-loopback-refused", func() error {
		// 127.0.0.1 in the guest is the guest itself: a host service on
		// 127.0.0.1 is only reachable through the gateway (checked above with
		// lport) or a host.* name.
		var t [][2]string
		for _, n := range []string{"host.microsandbox.internal", "host.docker.internal", "host.containers.internal"} {
			t = append(t, [2]string{n, fmt.Sprint(lport)})
		}
		t = append(t, [2]string{"127.0.0.1", fmt.Sprint(lport)})
		return refusedAll(t)
	})
	e.Step("public-internet-per-template", func() error {
		// The template allows public egress: a public address answers.
		res := dial("1.1.1.1", 80)
		e.Log("dial 1.1.1.1:80 -> %s", res)
		if !reached(res) {
			return fmt.Errorf("1.1.1.1:80 -> %s, want an HTTP answer (public egress allowed by the template)", res)
		}
		return nil
	})
}

func atoi(s string) int { var n int; fmt.Sscan(s, &n); return n } //nolint:errcheck // test input

// reached: the dial result shows a real peer. The network layer of
// microsandbox answers "HTTP/1.1 403 Forbidden" itself on port 80 for every
// denied address (also for addresses with no host behind them, like
// 10.0.0.1): that answer is the policy refusal, not a route.
func reached(res string) bool {
	return strings.HasPrefix(res, "open data") && !strings.Contains(res, "403 Forbidden")
}
