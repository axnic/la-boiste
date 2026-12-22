package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// EgressAllowList is T8: only the declared domains are reachable.
type EgressAllowList struct{ base }

var _ = experiment.Register(&EgressAllowList{base{Info: experiment.Info{
	ID: "T8", Name: "egress-allow-list", Domain: "network",
	Description: "The template allows example.com and the upstream port of the host. example.com works; example.org, an undeclared name, 1.1.1.1 and DNS of a forbidden name are refused.",
}}})

func (x *EgressAllowList) Run(e *experiment.E) {
	var r *rig
	if e.Step("start-mcp-vm", func() (err error) {
		if r, err = x.newRig(e, "t8"); err != nil {
			return err
		}
		return r.start("t8")
	}) != nil {
		return
	}
	e.Step("declared-domain-works", func() error {
		t, err := r.fetch("https://example.com/")
		if err != nil {
			return err
		}
		if ref, why := refused(t); ref {
			return fmt.Errorf("example.com refused: %s", why)
		}
		e.Log("example.com: status %d", t.Status())
		return nil
	})
	for _, c := range []struct{ step, url string }{
		{"other-domain-refused", "https://example.org/"},
		{"undeclared-name-refused", "https://forbidden.lb.test/"},
		{"direct-ip-refused", "https://1.1.1.1/"},
		{"direct-ip-http-refused", "http://1.1.1.1/"},
	} {
		e.Step(c.step, func() error {
			t, err := r.fetch(c.url)
			if err != nil {
				return err
			}
			ref, why := refused(t)
			e.Log("%s: %s", c.url, why)
			if !ref {
				return fmt.Errorf("%s reached: %s", c.url, why)
			}
			return nil
		})
	}
	// answers counts the answer addresses of nslookup (busybox prints the
	// server as "Address:<tab>", an answer as "Address: ").
	answers := func(cmd string) (string, error) {
		res, err := r.VM.Exec(bg, cmd+" 2>&1 | grep -c '^Address: '", 30*time.Second)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(res.Stdout), nil
	}
	e.Step("dns-forbidden-name-refused", func() error {
		ok, err := answers("nslookup example.com")
		if err != nil {
			return err
		}
		e.Log("control: nslookup example.com: %s answer addresses", ok)
		if ok == "0" || ok == "" {
			return errors.New("control: the declared name example.com does not resolve: the DNS check proves nothing")
		}
		n, err := answers("nslookup example.org")
		if err != nil {
			return err
		}
		e.Log("nslookup example.org (not declared): %s answer addresses", n)
		if n != "0" {
			return fmt.Errorf("the DNS of the VM resolves the undeclared name example.org (%s addresses): DNS is not filtered", n)
		}
		return nil
	})
	// A query for an undeclared name sent straight to a public resolver
	// (UDP 53) must get no answer. An undeclared name is used: msb may catch
	// all UDP 53 in its DNS proxy, which answers the declared names.
	e.Step("direct-dns-refused", func() error {
		n, err := answers("timeout 10 nslookup example.org 1.1.1.1")
		if err != nil {
			return err
		}
		e.Log("nslookup example.org 1.1.1.1 (direct UDP 53): %s answer addresses", n)
		if n != "0" {
			return fmt.Errorf("a direct DNS query to 1.1.1.1 for example.org got %s answers: UDP 53 goes out", n)
		}
		return nil
	})
}
