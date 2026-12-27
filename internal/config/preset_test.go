package config

import (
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
