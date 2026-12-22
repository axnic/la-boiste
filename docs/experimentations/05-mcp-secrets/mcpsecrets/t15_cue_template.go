package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"la-boiste/experimentations/mcpsecrets/internal/loader"
	experiment "la-boiste/experimentations/sdk"
)

// CUETemplate is T15: the loader refuses bad templates, and the plan holds no
// value.
type CUETemplate struct{ base }

var _ = experiment.Register(&CUETemplate{base{Info: experiment.Info{
	ID: "T15", Name: "cue-template", Domain: "cue",
	Description: "The template loads. An unknown key, a literal secret value, a secret with no allow and a bad onViolation are refused. The plan shows hosts, secret names and mounts, never a value. No VM.",
}}})

const testOverlay = `
mcp: test: network: rules: [{ports: ["30000-30002"]}]
mcp: test: network: tls: {upstreamCaCerts: ["/tmp/ca.pem"], interceptedPorts: [443, 30000, 30002]}
mcp: test: volumes: "/run/kube/token": bind: "/tmp/token"
mcp: test: volumes: "/run/kubedir": bind: "/tmp/kubedir"
`

func (x *CUETemplate) Run(e *experiment.E) {
	tpl, err := os.ReadFile(templateRel)
	if e.Step("read-template", func() error { return err }) != nil {
		return
	}
	load := func(extra string) (map[string]loader.MCP, error) {
		return loader.Parse(templateRel, tpl, []byte(testOverlay), []byte(extra))
	}
	e.Step("valid-template-loads", func() error {
		_, err := load("")
		return err
	})
	lit := newValue("literal")
	for _, c := range []struct{ step, extra string }{
		{"unknown-key-refused", `mcp: test: colour: "red"`},
		{"literal-secret-refused", fmt.Sprintf("mcp: test: secrets: MCP_API_TOKEN: from: %q", lit)},
		{"missing-allow-refused", `mcp: test: secrets: OTHER_TOKEN: from: env: "X"`},
		{"bad-violation-refused", `mcp: test: secrets: MCP_API_TOKEN: onViolation: "ignore"`},
		{"unknown-mount-key-refused", `mcp: test: volumes: "/run/kube/token": writable: true`},
	} {
		e.Step(c.step, func() error {
			_, err := load(c.extra)
			if err == nil {
				return errors.New("accepted")
			}
			e.Log("%s: %s", c.step, trunc(strings.ReplaceAll(mask(err.Error()), "\n", " | "), 240))
			return nil
		})
	}
	e.Step("plan-has-no-values", func() error {
		ms, err := load("")
		if err != nil {
			return err
		}
		real := newValue("secret")
		if _, err := ms["test"].SandboxOptions(func(string) string { return real }); err != nil {
			return err
		}
		plan := ms["test"].Plan("test")
		e.Log("plan:\n%s", mask(plan))
		for _, v := range allValues() {
			if strings.Contains(plan, v) {
				return errors.New("the plan holds a test value")
			}
		}
		if !strings.Contains(plan, "secret MCP_API_TOKEN") || !strings.Contains(plan, "mount /run/kube/token") {
			return errors.New("the plan misses the secret name or the mount")
		}
		return nil
	})
	e.Step("missing-host-var-refused", func() error {
		ms, err := load("")
		if err != nil {
			return err
		}
		if _, err := ms["test"].SandboxOptions(func(string) string { return "" }); err == nil {
			return errors.New("a missing host variable was accepted")
		} else {
			e.Log("missing host variable: %v", err)
		}
		return nil
	})
}
