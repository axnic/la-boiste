package config

import (
	"slices"
	"strings"
	"testing"
)

// TestAgentProducts unifies each harness of Orca alone: its install is in the
// Dockerfile, its volumes are mounted and its hosts are open (run and build).
// A wrong field name or a command that the image refuses fails here.
func TestAgentProducts(t *testing.T) {
	t.Parallel()

	// name: a part of the install, then true when it has a "#config" volume.
	for name, want := range map[string]struct {
		install string
		config  bool
	}{
		"aider": {"aider-chat", false}, "amp": {"@ampcode/cli", true}, "ante": {"ante.run", false},
		"antigravity": {"antigravity.google", false}, "autohand": {"autohand-cli", false}, "cline": {"cline", false},
		"codebuddy": {"@tencent-ai/codebuddy-code", false}, "commandcode": {"command-code", false},
		"continue": {"@continuedev/cli", false}, "crush": {"@charmland/crush", true}, "cursor": {"cursor.com/install", true},
		"devin": {"static.devin.ai", true}, "droid": {"droid", false},
		"freebuff": {"freebuff", false}, "grok": {"@xai-official/grok", false}, "hermes": {"hermes-agent", false},
		"jcode": {"jcode.sh/install", false}, "kilo": {"@kilocode/cli", true}, "kimi": {"@moonshot-ai/kimi-code", false},
		"kiro": {"cli.kiro.dev", true}, "mimocode": {"mimo.xiaomi.com", true}, "minimax": {"@minimax-ai/code", false},
		"mistralvibe": {"mistral-vibe", false}, "muse": {"dev.meta.ai", false}, "omp": {"oh-my-pi", false},
		"openclaude": {"@gitlawb/openclaude", false}, "openclaw": {"openclaw", false}, "opencode2": {"@opencode-ai/cli", true},
		"pi": {"@earendil-works/pi-coding-agent", false}, "primeagent": {"primeintellect.ai", false},
		"qoder": {"@qoder-ai/qodercli", false}, "qodercn": {"@qodercn-ai/qoderclicn", false},
		"reasonix": {"reasonix", false}, "trae": {"trae.cn", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			params, volumes := "#state: volumes.s", "s: kind: \"dir\""
			if want.config {
				params, volumes = params+", #config: volumes.c", volumes+"\n\tc: kind: \"dir\""
			}

			s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/hosts"
	"la-boiste.dev/boiste/mise"
)

name: "agent"
volumes: {
	`+volumes+`
}
sandbox: mise.#Sandbox & (agentic["`+name+`"] & {`+params+`}).#use
sandbox: env: HOSTS: "\(len(hosts.agentic["`+name+`"]))"
`)

			if d := s.Sandbox.Image.Dockerfile; d == nil || !strings.Contains(d.Inline, want.install) {
				t.Errorf("no %s in the Dockerfile", want.install)
			}

			if got := len(s.Sandbox.Mounts); got != map[bool]int{false: 1, true: 2}[want.config] {
				t.Errorf("mounts %v", s.Sandbox.Mounts)
			}

			for _, h := range s.Sandbox.AllowOutbound {
				if !strings.HasSuffix(h, ":443") {
					t.Errorf("allowOutbound %s: not on port 443", h)
				}
			}

			if s.Sandbox.Image.Build == nil || !slices.Contains(s.Sandbox.Image.Build.AllowOutbound, "apk.cgr.dev:443") {
				t.Error("no build hosts")
			}
		})
	}
}

// The hosts of the install of a harness are open in the build.
func TestAgentBuildHosts(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "agent"
volumes: s: kind: "dir"
sandbox: mise.#Sandbox & (agentic.aider & {#state: volumes.s}).#use
`)

	if got := s.Sandbox.Image.Build.AllowOutbound; !slices.Contains(got, "pypi.org:443") {
		t.Errorf("build allowOutbound %v: no pypi.org", got)
	}
}
