package spec

import (
	"strings"
	"testing"
)

func TestParseSandboxRefusals(t *testing.T) {
	min := `image: managed: shell: "bash"`
	if _, err := ParseSandbox(min); err != nil {
		t.Fatalf("control: minimal template: %v", err)
	}
	for src, want := range map[string]string{
		`git: {name: "a\n[core]", email: "a@b"}`:     "git.name",
		`git: {name: "a", email: "a\"b"}`:            "git.name",
		`ssh: agent: allow: ["ssh-ed25519"]`:         "ssh.agent.allow", // Plan would index a missing field
		`ssh: agent: allow: ["ssh-ed25519 not-key"]`: "ssh.agent.allow",
	} {
		_, err := ParseSandbox(min, src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err %v, want %q", src, err, want)
		}
	}
}
