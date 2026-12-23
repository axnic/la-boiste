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
	allowOutbound: 
		boiste.github.outbounds &
		boiste.gitlab.outbounds &
		boiste.bitbucket.outbounds &
		boiste.codeberg.outbounds &
		boiste.azuredevops.outbounds &
		boiste.sourcehut.outbounds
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
	if got := s.Sandbox.AllowOutbound; !slices.Equal(got, slices.Sorted(slices.Values(wantRules))) {
		t.Errorf("allowOutbound %v, want %v", got, wantRules)
	}
}

// TestOnPorts opens each port on each host: the hosts in order, then the
// ports in order. An empty list of ports or a port out of range is an error.
func TestOnPorts(t *testing.T) {
	const head = `package lb

import "la-boiste.dev/boiste"

name: "onports"
sandbox: image: from: mise: harness: {claude: true}
`

	s, _, _ := decodeSrc(t, head+`sandbox: allowOutbound: (boiste.#OnPorts & {#ports: [22, 443], #hosts: ["git.example.com", "pypi.org"]}).out
`)

	want := []string{"git.example.com:22", "git.example.com:443", "pypi.org:22", "pypi.org:443"}
	if got := s.Sandbox.AllowOutbound; !slices.Equal(got, want) {
		t.Errorf("allowOutbound %v, want %v", got, want)
	}

	for name, ports := range map[string]string{"empty": "[]", "zero": "[0]", "too big": "[443, 65536]"} {
		p := filepath.Join(t.TempDir(), "Boistefile.cue")

		src := head + `sandbox: allowOutbound: (boiste.#OnPorts & {#ports: ` + ports + `, #hosts: ["a.example.com"]}).out
`
		if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}

		if v, err := Load(p); err == nil {
			if _, _, err := Decode(v, filepath.Dir(p)); err == nil {
				t.Errorf("%s: #ports %s is accepted", name, ports)
			}
		}
	}
}

// TestMiseHelpers joins the build lists of a "mise" image. The Alpine mirrors
// are not in a list: the builder adds them.
func TestMiseHelpers(t *testing.T) {
	s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste"
)

name: "mise"
sandbox: image: {
	from: mise: harness: {claude: true}
	build: allowOutbound: boiste.mise.base & boiste.mise.tools & boiste.mise.npm
}
`)

	want := []string{
		"cgr.dev:443", "apk.cgr.dev:443",
		"9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com:443",
		"github.com:443", "release-assets.githubusercontent.com:443",
		"mise-versions.jdx.dev:443", "nodejs.org:443", "tuf-repo-cdn.sigstore.dev:443",
		"registry.npmjs.org:443",
	}
	if got := s.Sandbox.Image.Build.AllowOutbound; !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		t.Errorf("build allowOutbound %v, want %v", got, want)
	}
}
