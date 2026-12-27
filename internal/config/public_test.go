package config

import (
	"slices"
	"strings"
	"testing"
)

// With "@public" in the rules of the sandbox, every public host is open: the
// hosts of the harnesses, the forges and the languages add nothing. A rule of
// the user still counts (a deny wins), and so does a rule on port 22, which
// changes the strict mode.
func TestPublicSkipsLibraryHosts(t *testing.T) {
	t.Parallel()

	const use = `
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(scm.github & {#ssh: true}).#use &
	lang.go.#use &
`

	src := func(rules string) string {
		return `package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
	"la-boiste.dev/boiste/mise"
)

name: "pub"
volumes: claude: kind: "dir"
` + use + `	{allowOutbound: {` + rules + `}}
`
	}

	hosts := func(rules string) []string {
		s, _, _ := decodeSrc(t, src(rules))

		return slices.Clone(s.Sandbox.AllowOutbound)
	}

	without := hosts(`"example.org:443": true`)
	if !slices.Contains(without, "github.com:443") || !slices.Contains(without, "github.com:22") {
		t.Fatalf("without @public, the library hosts are open: %v", without)
	}

	with := hosts(`"@public": true`)
	for _, h := range with {
		if strings.HasSuffix(h, ":443") {
			t.Errorf("with @public, %s is a rule of the library: %v", h, with)
		}
	}

	if !slices.Contains(with, "github.com:22") {
		t.Errorf("a rule on port 22 stays: %v", with)
	}

	// The profile off: the hosts are back. A rule of the user stays with the profile.
	if off := hosts(`"@public": false`); !slices.Contains(off, "github.com:443") {
		t.Errorf("@public false: %v", off)
	}

	if kept := hosts(`"@public": true, "evil.example.org:443": false, "example.org:443": true`); !slices.Contains(kept, "example.org:443") {
		t.Errorf("a rule of the user stays: %v", kept)
	}
}

// IsPublic (Go) and boiste.#IsPublic (CUE) are true only when "@public" is on.
func TestIsPublic(t *testing.T) {
	t.Parallel()

	if !IsPublic([]string{"private", "public"}) || IsPublic([]string{"private"}) || IsPublic(nil) {
		t.Error("IsPublic is wrong")
	}

	for rules, want := range map[string]string{
		`{"@public": true}`:  "true",
		`{"@public": false}`: "false",
		`{"@public": null}`:  "false",
		`{"@private": true}`: "false",
	} {
		s, _, _ := decodeSrc(t, `package lb

import "la-boiste.dev/boiste"

name: "pub"
sandbox: {image: from: "i", env: IS: "\((boiste.#IsPublic & {#rules: `+rules+`}).out)"}
`)

		if got := s.Sandbox.Env["IS"].Literal; got != want {
			t.Errorf("#IsPublic %s = %q, want %s", rules, got, want)
		}
	}
}
