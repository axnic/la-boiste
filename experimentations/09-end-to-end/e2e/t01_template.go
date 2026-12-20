package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"os"
	"strings"

	"golang.org/x/crypto/ssh"

	"la-boiste/experimentations/endtoend/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// Template is T1: the one template is valid, its plan holds no secret, and
// the schema refuses bad variants.
type Template struct{ base }

var _ = experiment.Register(&Template{base{Info: experiment.Info{
	ID: "T1", Name: "one-template", Domain: "template",
	Description: "template.cue plus the run overlay (public key of the test agent) is valid: image, resources, volumes, git, ssh agent, network, mcp. The plan lists the volumes, domains, keys and MCP secret sources, never a value. Refused variants: a volume on a reserved path, git.sign without a key, a literal MCP secret, too many CPUs, an MCP image that is not one FROM line.",
}}})

func (x *Template) Run(e *experiment.E) {
	tpl, err := readCUE("template.cue")
	if err != nil {
		e.Step("read-template", func() error { return err })
		return
	}
	// A throwaway public key: ParseSandbox checks that each key parses.
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		e.Step("make-key", func() error { return err })
		return
	}
	sk, err := ssh.NewPublicKey(pub)
	if err != nil {
		e.Step("make-key", func() error { return err })
		return
	}
	overlay := fmt.Sprintf("ssh: agent: allow: [%q]\n", authorized(sk))
	e.Step("template-valid", func() error {
		// A real value in the source variable: the plan must name the
		// variable and never show the value.
		secret := newValue("plan")
		old, had := os.LookupEnv("LB_E2E_MCP_TOKEN")
		os.Setenv("LB_E2E_MCP_TOKEN", secret)
		defer func() {
			if had {
				os.Setenv("LB_E2E_MCP_TOKEN", old)
			} else {
				os.Unsetenv("LB_E2E_MCP_TOKEN")
			}
		}()
		s, err := spec.ParseSandbox(tpl, overlay)
		if err != nil {
			return err
		}
		plan := s.Plan()
		e.Log("plan:\n%s", mask(plan))
		if strings.Contains(plan, secret) {
			return fmt.Errorf("the plan shows the value of LB_E2E_MCP_TOKEN")
		}
		for _, want := range []string{"volume /var/lib/docker", "network allow: example.com", "mcp tools", "secret MCP_TOKEN: from env LB_E2E_MCP_TOKEN", "git: name="} {
			if !strings.Contains(plan, want) {
				return fmt.Errorf("plan misses %q", want)
			}
		}
		if s.Resources.CPUs != 2 || s.MemoryMiB() != 3072 || len(s.Volumes) != 4 {
			return fmt.Errorf("decoded: cpus=%d memory=%d volumes=%d", s.Resources.CPUs, s.MemoryMiB(), len(s.Volumes))
		}
		return nil
	})
	e.Step("template-b-valid", func() error {
		b, err := readCUE("template_b.cue")
		if err != nil {
			return err
		}
		s, err := spec.ParseSandbox(tpl, overlay, b)
		if err != nil {
			return err
		}
		if s.Image.Managed.Spec.Packages["jq"] == "" {
			return fmt.Errorf("jq not in the packages of version b")
		}
		return nil
	})
	// Each refused variant is a minimal template plus one bad field: the
	// refusal comes from that field only (the minimal template is valid).
	minimal := `image: managed: shell: "bash"`
	e.Step("minimal-template-valid", func() error { _, err := spec.ParseSandbox(minimal); return err })
	for _, c := range []struct{ name, src, want string }{
		{"reserved-volume-refused", `volumes: "/etc/docker": named: "x"`, ""},
		{"sign-without-key-refused", `git: {name: "a", email: "a@b", sign: true}`, ""},
		{"literal-secret-refused", "mcp: x: {image: dockerfile: inline: \"FROM a\", port: 1, secrets: T: {from: \"lbsec-literal\", allow: [\"a\"]}}", ""},
		{"cpus-out-of-range-refused", `resources: cpus: 64`, ""},
		{"mcp-image-two-lines-refused", "mcp: x: {image: dockerfile: inline: \"FROM a\\nRUN b\", port: 1}", ""},
		{"git-value-newline-refused", `git: {name: "a\n[core]", email: "a@b"}`, "git.name"},
		{"bad-agent-key-refused", `ssh: agent: allow: ["ssh-ed25519 not-a-key"]`, "ssh.agent.allow"},
	} {
		e.Step(c.name, func() error {
			_, err := spec.ParseSandbox(minimal, c.src)
			if err == nil {
				return fmt.Errorf("accepted, want a refusal")
			}
			if !strings.Contains(err.Error(), c.want) {
				return fmt.Errorf("refused for another reason: %s", trunc(err.Error(), 300))
			}
			e.Log("refused as expected: %s", trunc(err.Error(), 300))
			return nil
		})
	}
}
