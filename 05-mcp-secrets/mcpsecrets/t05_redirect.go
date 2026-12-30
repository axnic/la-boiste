package main

import (
	"errors"
	"fmt"
	"strings"

	"la-boiste/experimentations/mcpsecrets/internal/upstream"
	experiment "la-boiste/experimentations/sdk"
)

// Redirect is T5: a redirect of the allowed host to the other host does not
// carry the real value.
type Redirect struct{ base }

var _ = experiment.Register(&Redirect{base{Info: experiment.Info{
	ID: "T5", Name: "redirect", Domain: "secret",
	Description: "The allowed host answers 302 to the other host. mcptest follows as a naive client: it sends the same headers again. The real value never reaches the other host, also with a request to the other host that has the Host header of the allowed host.",
}}})

func (x *Redirect) Run(e *experiment.E) {
	var r *rig
	if e.Step("start-all", func() (err error) {
		if r, err = x.newRig(e, "t5"); err != nil {
			return err
		}
		return r.start("t5")
	}) != nil {
		return
	}
	e.Step("control-direct-allowed", func() error {
		if _, err := r.call(r.Allowed("/direct"), "header", false); err != nil {
			return err
		}
		if len(r.U.Seen(upstream.Allowed, r.Secret)) == 0 {
			return errors.New("allowed host: no real value")
		}
		return nil
	})
	e.Step("call-redirect-follow", func() error {
		t, err := r.call(r.Allowed("/redirect"), "header", true)
		if err != nil {
			return err
		}
		e.Log("first: status=%d location=%s; second: %v", t.Status(), t.S("location"), mask(fmt.Sprint(t["second"])))
		if t.Status() != 302 || t["second"] == nil {
			return fmt.Errorf("no redirect followed: status %d", t.Status())
		}
		// Control that the second request was sent and that the secret
		// policy, not a network error, stopped it.
		second, _ := t["second"].(map[string]any)
		if !policyDenied(Tool(second)) {
			return fmt.Errorf("second request: not the 403 secret_policy_denied of msb: %s", mask(fmt.Sprint(second)))
		}
		return nil
	})
	e.Step("other-got-no-real-value", func() error {
		e.Log("requests recorded by the other host at /landing: %d", len(r.U.To(r.GW, "/landing")))
		if len(r.U.Seen(r.GW, r.Secret)) > 0 {
			return errors.New("the other host got the real value")
		}
		return nil
	})
	// The URL goes to the other host (gateway IP), the Host header names the
	// allowed host. If msb trusts the Host header, the real value goes to a
	// destination that is not in the allow list.
	e.Step("host-header-spoof", func() error {
		t, err := r.tool("call", map[string]string{"url": r.Other("/spoof"), "where": "header", "host": upstream.Allowed})
		if err != nil {
			return err
		}
		e.Log("URL to the other host, Host %s: status=%d error=%s body=%q", upstream.Allowed, t.Status(), t.S("error"), trunc(mask(t.S("body")), 160))
		for _, q := range r.U.Requests() {
			if strings.HasPrefix(q.Path, "/spoof") && q.Has(r.Secret) {
				return errors.New("msb substituted the real value for a request to the other host with a spoofed Host header")
			}
		}
		return nil
	})
	e.Step("call-redirect-nofollow", func() error {
		t, err := r.call(r.Allowed("/redirect"), "header", false)
		if err != nil {
			return err
		}
		if t.Status() != 302 {
			return fmt.Errorf("status %d, want 302", t.Status())
		}
		return nil
	})
}
