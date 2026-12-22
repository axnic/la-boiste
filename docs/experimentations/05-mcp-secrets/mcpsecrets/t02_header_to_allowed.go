package main

import (
	"errors"
	"fmt"

	"la-boiste/experimentations/mcpsecrets/internal/upstream"
	experiment "la-boiste/experimentations/sdk"
)

// HeaderToAllowed is T2: the allowed host gets the real value in a header.
type HeaderToAllowed struct{ base }

var _ = experiment.Register(&HeaderToAllowed{base{Info: experiment.Info{
	ID: "T2", Name: "header-to-allowed", Domain: "secret",
	Description: "mcptest sends the placeholder in the Authorization header to the allowed host. The upstream records the real value, not the placeholder.",
}}})

func (x *HeaderToAllowed) Run(e *experiment.E) {
	var r *rig
	if e.Step("start-all", func() (err error) {
		if r, err = x.newRig(e, "t2"); err != nil {
			return err
		}
		return r.start("t2")
	}) != nil {
		return
	}
	e.Step("call-allowed-header", func() error {
		t, err := r.call(r.Allowed("/record"), "header", false)
		if err != nil {
			return err
		}
		e.Log("status=%d error=%s", t.Status(), t.S("error"))
		if t.Status() != 200 {
			return fmt.Errorf("status %d %s", t.Status(), t.S("error"))
		}
		return nil
	})
	e.Step("upstream-got-real-value", func() error {
		reqs := r.U.To(upstream.Allowed, "/record")
		if len(reqs) == 0 {
			return errors.New("no request recorded")
		}
		got := mask(reqs[0].Header.Get("Authorization"))
		e.Log("Authorization recorded by the upstream: %s", got)
		if !reqs[0].Has(r.Secret) {
			return errors.New("the upstream did not get the real value")
		}
		if reqs[0].Has(r.mcp.Secrets[secretVar].Placeholder) {
			return errors.New("the upstream got the placeholder")
		}
		return nil
	})
	e.Step("control-placeholder-in-vm", func() error {
		p, err := r.placeholder()
		if err != nil {
			return err
		}
		if p == r.Secret || p == "" {
			return fmt.Errorf("env in the VM is not a placeholder")
		}
		return nil
	})
}
