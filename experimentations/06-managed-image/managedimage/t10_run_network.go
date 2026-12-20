package main

import (
	"fmt"
	"strings"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/experimentations/managedimage/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// RunNetwork is T10: the sandbox has its own network, not the build one.
type RunNetwork struct{ base }

var _ = experiment.Register(&RunNetwork{base{Info: experiment.Info{
	ID: "T10", Name: "run-network", Domain: "network",
	Description: "The sandbox from the T4 image runs with the sandbox network (example.com only): example.com works, apk.cgr.dev (build only) fails with no DNS answer (curl exit 6). curl comes from the packages of the spec.",
}}})

func (x *RunNetwork) Run(e *experiment.E) {
	var v *vm.VM
	if e.Step("start-sandbox", func() error {
		src, err := readCUE("t04_managed_inline.cue")
		if err != nil {
			return err
		}
		m, dir, _, err := x.generate("t10", src)
		if err != nil {
			return err
		}
		res, err := x.build(e, dir, "lb-mi-t10:latest", m, nil)
		if err != nil {
			return err
		}
		n := &ms.NetworkConfig{
			DefaultEgress: ms.PolicyActionDeny,
			Rules:         []ms.PolicyRule{{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: "example.com"}},
			TLS:           &ms.TLSConfig{},
		}
		v, err = x.loadStart(e, res.Tar, "lb-mi-t10:latest", n)
		return err
	}) != nil {
		return
	}
	fetch := func(url string) (bool, string, error) {
		r, err := v.Exec(bg, "curl -sS -m 8 -o /dev/null "+url+" 2>&1; echo exit=$?", 6e10)
		return strings.Contains(r.Stdout, "exit=0"), strings.TrimSpace(r.Out()), err
	}
	e.Step("control-sandbox-domain", func() error {
		ok, out, err := fetch("https://example.com/")
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("example.com refused: %s", out)
		}
		return nil
	})
	// One request: refused, and refused at the DNS (curl exit 6, no answer).
	e.Step("build-domain-refused", func() error {
		ok, out, err := fetch("https://apk.cgr.dev/")
		if err != nil {
			return err
		}
		e.Log("apk.cgr.dev: %s", trunc(out, 160))
		if ok {
			return fmt.Errorf("the sandbox reaches a build-only domain")
		}
		if !strings.Contains(out, "exit=6") {
			return fmt.Errorf("apk.cgr.dev is resolved in the sandbox (want curl exit 6): %s", trunc(out, 160))
		}
		return nil
	})
}
