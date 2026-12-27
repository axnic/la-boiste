package config

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const presetHead = `package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/preset"
)

name: "presets"
`

// A preset brings the tools and the build hosts of the presets that it requires,
// and two users of one preset merge.
func TestPresetRequires(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, presetHead+`
sandbox: mise.#Sandbox &
	preset.devops.argocd.#use &
	(preset.devops.kubernetes & {#tools: kubectl: "1.35.0"}).#use &
	(preset.devops.argocd & {#free: true}).#use
`)

	df := s.Sandbox.Image.Dockerfile.Inline
	for _, want := range []string{`"argocd" = "latest"`, `"kubectl" = "1.35.0"`, `"kustomize" = "latest"`, `"helm" = "latest"`} {
		if !strings.Contains(df, want) {
			t.Errorf("no %s in the Dockerfile:\n%s", want, df)
		}
	}

	if b := s.Sandbox.Image.Build; b == nil || !slices.Contains(b.AllowOutbound, "get.helm.sh:443") {
		t.Errorf("build rules %v: get.helm.sh:443 missing", b)
	}
}

// "#free" selects the open-source tool, in the required presets too.
func TestPresetFree(t *testing.T) {
	t.Parallel()

	const src = presetHead + `
_base: preset.#Preset & {
	#free: _
	_t: [if #free {"opentofu"}, "terraform"][0]
	#tools: (_t): "latest"
}
_top: preset.#Preset & {#requires: [_base]}
`

	for use, want := range map[string]string{
		"_top.#use":                   "terraform",
		"(_top & {#free: true}).#use": "opentofu",
	} {
		s, _, _ := decodeSrc(t, src+"sandbox: mise.#Sandbox & "+use+"\n")

		for _, tool := range []string{"terraform", "opentofu"} {
			if got := strings.Contains(s.Sandbox.Image.Dockerfile.Inline, `"`+tool+`" =`); got != (tool == want) {
				t.Errorf("%s: %s in the Dockerfile = %v", use, tool, got)
			}
		}
	}
}

// The "#free" flag of the devops presets selects one tool of the two, and its
// hosts.
func TestDevopsPresetFree(t *testing.T) {
	t.Parallel()

	for _, free := range []bool{false, true} {
		s, _, _ := decodeSrc(t, presetHead+fmt.Sprintf(`
sandbox: mise.#Sandbox &
	(preset.devops.terraform & {#free: %[1]t}).#use &
	(preset.devops.vault & {#free: %[1]t}).#use
`, free))

		df := s.Sandbox.Image.Dockerfile.Inline
		for tool, want := range map[string]bool{"terraform": !free, "vault": !free, "opentofu": free, "openbao": free, "terragrunt": true} {
			if got := strings.Contains(df, `"`+tool+`" =`); got != want {
				t.Errorf("free %t: %s in the Dockerfile = %t", free, tool, got)
			}
		}

		if got := slices.Contains(s.Sandbox.Image.Build.AllowOutbound, "releases.hashicorp.com:443"); got == free {
			t.Errorf("free %t: releases.hashicorp.com in the build rules = %t", free, got)
		}
	}
}

// flux brings kubernetes, and gcp brings Python, which "lang.python" shares.
func TestDevopsPresetRequires(t *testing.T) {
	t.Parallel()

	src := strings.Replace(presetHead, `mise/preset"`, "mise/preset\"\n\t\"la-boiste.dev/boiste/mise/lang\"", 1)
	s, _, _ := decodeSrc(t, src+`
sandbox: mise.#Sandbox & lang.python.#use & preset.devops.flux.#use & preset.devops.gcp.#use
`)

	df := s.Sandbox.Image.Dockerfile.Inline
	for _, want := range []string{`"flux2"`, `"kubectl"`, `"k9s"`, `"gcloud"`, `"python" = "3.13"`, `"uv"`} {
		if !strings.Contains(df, want) {
			t.Errorf("no %s in the Dockerfile:\n%s", want, df)
		}
	}

	for _, h := range []string{"dl.k8s.io:443", "dl.google.com:443", "pypi.org:443"} {
		if !slices.Contains(s.Sandbox.Image.Build.AllowOutbound, h) {
			t.Errorf("build rules: %s missing", h)
		}
	}
}

// Each dev preset decodes, and a preset with a language brings its tools and its
// hosts.
func TestDevPresets(t *testing.T) {
	t.Parallel()

	// A tool of the preset or of its language.
	for name, tool := range map[string]string{
		"web": "pnpm", "python-data": "uv", "backend-go": "go", "rust-systems": "rust", "java-spring": "maven",
		"mobile": "java", "dotnet": "dotnet", "database": "usql", "api": "grpcurl",
	} {
		s, _, _ := decodeSrc(t, presetHead+`sandbox: mise.#Sandbox & preset.dev."`+name+`".#use`+"\n")

		if df := s.Sandbox.Image.Dockerfile.Inline; !strings.Contains(df, `"`+tool+`" =`) {
			t.Errorf("%s: no %s in the Dockerfile:\n%s", name, tool, df)
		}
	}
}
