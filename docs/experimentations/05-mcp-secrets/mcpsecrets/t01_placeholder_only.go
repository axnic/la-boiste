package main

import (
	"errors"
	"fmt"

	experiment "la-boiste/experimentations/sdk"
)

// PlaceholderOnly is T1: the VM holds the placeholder, never the real value.
type PlaceholderOnly struct{ base }

var _ = experiment.Register(&PlaceholderOnly{base{Info: experiment.Info{
	ID: "T1", Name: "placeholder-only", Domain: "secret",
	Description: "The env var of the secret in the VM holds a placeholder. A scan of /proc/*/environ and of the VM files does not find the real value; the scan first finds planted controls.",
}}})

func (x *PlaceholderOnly) Run(e *experiment.E) {
	var r *rig
	if e.Step("start-mcp-vm", func() (err error) {
		if r, err = x.newRig(e, "t1"); err != nil {
			return err
		}
		return r.start("t1")
	}) != nil {
		return
	}
	e.Step("env-is-placeholder", func() error {
		p, err := r.placeholder()
		if err != nil {
			return err
		}
		e.Log("placeholder in the VM: %q (real value: %d chars)", p, len(r.Secret))
		if p == "" {
			return errors.New("the env var is empty")
		}
		if p == r.Secret {
			return errors.New("the VM holds the real value")
		}
		if want := r.mcp.Secrets[secretVar].Placeholder; p != want {
			return fmt.Errorf("the env var is %q, want the placeholder %q of the template", p, want)
		}
		return nil
	})
	e.Step("scan-no-real-value", func() error {
		found, err := scanVM(e, r.VM, r.Secret)
		if err != nil {
			return err
		}
		if found[r.Secret] {
			return fmt.Errorf("real value found in the VM")
		}
		e.Log("real value: not found in the VM")
		return nil
	})
}
