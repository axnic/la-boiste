package main

import (
	"fmt"
	"strings"

	"la-boiste/experimentations/managedimage/internal/gen"
	"la-boiste/experimentations/managedimage/internal/spec"
	"la-boiste/experimentations/managedimage/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// Harness is T11: the agent CLIs of the catalog, installed outside mise.
type Harness struct{ base }

var _ = experiment.Register(&Harness{base{Info: experiment.Info{
	ID: "T11", Name: "harness", Domain: "image",
	Description: "Every harness of the catalog (claude, codex, gemini, opencode, copilot, goose, qwen, auggie; not cursor: the IDE installs its own CLI), installed with npm or the release binary, not with mise. Each answers --version as agent; mise does not list them.",
}}})

func (x *Harness) Run(e *experiment.E) {
	var dir string
	var m *spec.Managed
	if e.Step("generate", func() error {
		src, err := readCUE("t11_harness.cue")
		if err != nil {
			return err
		}
		m, dir, _, err = x.generate("t11", src)
		return err
	}) != nil {
		return
	}
	var v *vm.VM
	if e.Step("build-load-start", func() error {
		res, err := x.build(e, dir, "lb-mi-t11:latest", m, nil)
		if err != nil {
			return err
		}
		e.Measure("build-seconds", res.Duration.Seconds(), "s")
		e.Measure("image-bytes", float64(imageSize(res.Tar)), "bytes")
		v, err = x.loadStart(e, res.Tar, "lb-mi-t11:latest", nil)
		return err
	}) != nil {
		return
	}
	for _, n := range gen.HarnessNames() {
		bin := gen.Harnesses[n].Bin
		e.Step("check-"+n, func() error {
			r, err := agent(v, bin+" --version")
			if err != nil {
				return err
			}
			out, _, _ := strings.Cut(strings.TrimSpace(r.Stdout), "\n")
			e.Log("%s: %s --version exit %d: %s", n, bin, r.Code, trunc(out, 120))
			if r.Code != 0 || out == "" {
				d, _ := agent(v, "echo PATH=$PATH; ls -la ~/.local/bin ~/.local/share 2>&1")
				e.Log("%s: diagnostic: %s", n, trunc(strings.ReplaceAll(d.Stdout, "\n", " | "), 600))
				return fmt.Errorf("%s --version: exit %d %q", bin, r.Code, trunc(r.Stdout, 300))
			}
			return nil
		})
	}
	e.Step("not-managed-by-mise", func() error {
		r, err := agent(v, "mise ls")
		if err != nil {
			return err
		}
		e.Log("mise ls: exit %d: %s", r.Code, trunc(strings.ReplaceAll(strings.TrimSpace(r.Stdout), "\n", " | "), 300))
		listed := func(n string) bool {
			for _, l := range strings.Split(r.Stdout, "\n") {
				if strings.HasPrefix(strings.TrimSpace(l), n+" ") {
					return true
				}
			}
			return false
		}
		// Control: the witness tool of the spec is listed.
		if r.Code != 0 || !listed("jq") {
			return fmt.Errorf("mise ls: exit %d, witness jq not listed: the check cannot fail", r.Code)
		}
		for _, n := range gen.HarnessNames() {
			if listed(n) {
				return fmt.Errorf("mise lists %s", n)
			}
		}
		p, err := agent(v, "command -v claude codex goose")
		if err != nil {
			return err
		}
		e.Log("paths: %s", trunc(strings.ReplaceAll(strings.TrimSpace(p.Stdout), "\n", " | "), 300))
		// Default places: npm global prefix of Wolfi, ~/.local/bin for goose.
		for _, want := range []string{"/usr/local/bin/claude", "/usr/local/bin/codex", "/home/agent/.local/bin/goose"} {
			if !strings.Contains(p.Stdout, want) {
				return fmt.Errorf("%s not found where its installer puts it", want)
			}
		}
		return nil
	})
}
