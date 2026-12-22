package config

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestForgeHelpers uses every forge helper in one sandbox: the outbound rules
// add up, and the knownHosts helpers unify.
func TestForgeHelpers(t *testing.T) {
	const src = `package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "forges"
sandbox: {
	image: from: mise: knownHosts: {
		boiste.github.knownHosts
		boiste.gitlab.knownHosts
		boiste.bitbucket.knownHosts
		boiste.codeberg.knownHosts
		boiste.sourcehut.knownHosts
	}
	allowOutbound: list.Concat([boiste.github.outbounds, boiste.gitlab.outbounds, boiste.bitbucket.outbounds,
		boiste.codeberg.outbounds, boiste.azuredevops.outbounds, boiste.sourcehut.outbounds])
}
`

	dir := t.TempDir()

	p := filepath.Join(dir, "Boistefile.cue")
	if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	v, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := Decode(v, dir)
	if err != nil {
		t.Fatal(err)
	}

	wantHosts := map[string]string{
		"github.com": "auto", "gitlab.com": "auto", "bitbucket.org": "auto",
		"codeberg.org": "auto", "git.sr.ht": "auto",
	}
	if got := s.Sandbox.Image.Mise.KnownHosts; !maps.Equal(got, wantHosts) {
		t.Errorf("knownHosts %v, want %v", got, wantHosts)
	}

	wantRules := []string{
		"github.com:443", "api.github.com:443", "github.com:22",
		"gitlab.com:443", "gitlab.com:22",
		"bitbucket.org:443", "api.bitbucket.org:443", "bitbucket.org:22",
		"codeberg.org:443", "codeberg.org:22",
		"dev.azure.com:443", "ssh.dev.azure.com:22",
		"git.sr.ht:443", "git.sr.ht:22",
	}
	if got := s.Sandbox.AllowOutbound; !slices.Equal(got, wantRules) {
		t.Errorf("allowOutbound %v, want %v", got, wantRules)
	}
}
