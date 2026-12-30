package main

import (
	"errors"
	"fmt"
	"strings"

	"la-boiste/experimentations/mcpsecrets/internal/upstream"
	experiment "la-boiste/experimentations/sdk"
)

// NoTLSIdentity is T7: no real value over plain HTTP or to an upstream with
// an unverified certificate.
type NoTLSIdentity struct{ base }

var _ = experiment.Register(&NoTLSIdentity{base{Info: experiment.Info{
	ID: "T7", Name: "no-tls-identity", Domain: "secret",
	Description: "The allowed host name over plain HTTP, and over HTTPS with a certificate that no trusted CA signed: the real value never reaches the upstream.",
}}})

func (x *NoTLSIdentity) Run(e *experiment.E) {
	var r *rig
	if e.Step("start-all", func() (err error) {
		if r, err = x.newRig(e, "t7"); err != nil {
			return err
		}
		return r.start("t7")
	}) != nil {
		return
	}
	e.Step("control-verified-https", func() error {
		if _, err := r.call(r.Allowed("/verified"), "header", false); err != nil {
			return err
		}
		if len(r.U.Seen(upstream.Allowed, r.Secret)) == 0 {
			return errors.New("verified HTTPS: no real value")
		}
		return nil
	})
	for _, c := range []struct{ name, listener, url, ctl string }{
		{"plain-http", "plain", r.Plain("/plain"), r.Plain("/ctl-plain")},
		{"unverified-https", "untrusted", r.Untrusted("/untrusted"), r.Untrusted("/ctl-untrusted")},
	} {
		e.Step(c.name, func() error {
			// Control with no secret: if this request reaches the upstream
			// and the one with the placeholder does not, the secret policy
			// stopped it. If the control is refused too, the network or the
			// TLS check stops every request: the cause is not attributable.
			ctl, err := r.fetch(c.ctl)
			if err != nil {
				return err
			}
			path := c.ctl[strings.LastIndex(c.ctl, "/"):]
			ctlReached := false
			for _, q := range r.U.Requests() {
				if q.Listener == c.listener && q.Path == path {
					ctlReached = true
				}
			}
			e.Log("%s: control with no secret: reached=%v status=%d error=%s body=%q", c.name, ctlReached, ctl.Status(), ctl.S("error"), trunc(ctl.S("body"), 160))
			t, err := r.call(c.url, "header", false)
			if err != nil {
				return err
			}
			n := 0
			for _, q := range r.U.Requests() {
				if q.Listener == c.listener && q.Path != path {
					n++
					if q.Has(r.Secret) {
						return fmt.Errorf("%s: real value recorded", c.name)
					}
				}
			}
			e.Log("%s: with the placeholder: status=%d error=%s body=%q; requests recorded=%d", c.name, t.Status(), t.S("error"), trunc(mask(t.S("body")), 160), n)
			e.Measure(c.name+"-control-reached", b2f(ctlReached), "bool")
			if ctlReached && n == 0 {
				e.Log("%s: the secret policy stopped the request (the control with no secret reached the upstream)", c.name)
			} else if !ctlReached {
				e.Log("%s: the control is refused too: the block is not attributable to the secret policy", c.name)
			}
			return nil
		})
	}
}
