package main

import (
	"fmt"
	"path/filepath"

	experiment "la-boiste/experimentations/sdk"
)

// UpdateInPlace is T11: a token written in place on the host reaches the VM
// with no restart.
type UpdateInPlace struct{ base }

var _ = experiment.Register(&UpdateInPlace{base{Info: experiment.Info{
	ID: "T11", Name: "update-in-place", Domain: "mount",
	Description: "The host writes a new token into the same file (same inode). The VM sees it within 10 s with no restart, through the single-file mount and the directory mount. The delay is measured.",
}}})

func (x *UpdateInPlace) Run(e *experiment.E) {
	var r *rig
	if e.Step("start-mcp-vm", func() (err error) {
		if r, err = x.newRig(e, "t11"); err != nil {
			return err
		}
		return r.start("t11")
	}) != nil {
		return
	}
	up0, up0Err := r.uptime()
	e.Step("read-old-token", func() error {
		for _, p := range []string{tokenFile, tokenDir + "/token"} {
			if t, err := r.readfile(p, "read"); err != nil || t.S("content") != r.Token {
				return fmt.Errorf("%s: not V1 before the change (control)", p)
			}
		}
		return nil
	})
	v2 := newValue("token")
	e.Step("host-writes-in-place", func() error {
		if err := writeInPlace(r.TokenPath(), v2); err != nil {
			return err
		}
		return writeInPlace(filepath.Join(r.KubeDir(), "token"), v2)
	})
	for _, c := range []struct{ step, path string }{{"poll-file-mount", tokenFile}, {"poll-dir-mount", tokenDir + "/token"}} {
		e.Step(c.step, func() error {
			d, seen := r.poll(c.path, v2)
			e.Log("%s: answers before the new token: %q", c.path, seen)
			if d < 0 {
				return fmt.Errorf("%s: no new token after 10 s", c.path)
			}
			e.Measure(c.step+"-delay", float64(d.Milliseconds()), "ms")
			return nil
		})
	}
	e.Step("no-restart", func() error {
		if up0Err != nil {
			return fmt.Errorf("uptime before the change: %w", up0Err)
		}
		up, err := r.uptime()
		if err != nil {
			return fmt.Errorf("uptime after the change: %w", err)
		}
		if up < up0 {
			return fmt.Errorf("uptime %.1f < %.1f: the VM restarted", up, up0)
		}
		return nil
	})
}
