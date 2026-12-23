package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const langHead = `package lb

import "la-boiste.dev/boiste/lang"

name: "langs"
`

// A language function installs its tools in the managed image, and two
// functions merge: the tools join, the same tool with two versions is an error.
func TestLangUse(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/lang"
)

name: "langs"
sandbox: {
	(lang.node.pnpm.#use & {#version: "22"}).out
	(lang.python.uv.#use & {#version: "3.13"}).out
	(lang.go.#use & {}).out
	allowOutbound: lang.node.outbounds & lang.python.outbounds & lang.go.outbounds
	image: build: allowOutbound: boiste.mise.base & lang.node.buildOutbounds & lang.python.buildOutbounds & lang.go.buildOutbounds
}
`)

	tools := s.Sandbox.Image.Mise.Tools
	for k, want := range map[string]string{"node": "22", "pnpm": "latest", "python": "3.13", "uv": "latest", "go": "latest"} {
		if tools[k] != want {
			t.Errorf("tool %s = %q, want %q (tools: %v)", k, tools[k], want, tools)
		}
	}

	for _, r := range []string{"registry.npmjs.org:443", "pypi.org:443", "proxy.golang.org:443"} {
		if !slices.Contains(s.Sandbox.AllowOutbound, r) {
			t.Errorf("rule %s missing: %v", r, s.Sandbox.AllowOutbound)
		}
	}

	if b := s.Sandbox.Image.Build; b == nil || !slices.Contains(b.AllowOutbound, "dl.google.com:443") {
		t.Errorf("build rules %v: dl.google.com:443 missing", b)
	}
}

// The same tool with two versions is a conflict that CUE reports.
func TestLangVersionConflict(t *testing.T) {
	t.Parallel()

	_, err := loadSrc(t, langHead+`
sandbox: {
	(lang.node.#use & {#version: "22"}).out
	(lang.node.pnpm.#use & {#version: "20"}).out
}
`)
	if err == nil {
		t.Fatal("node 22 and node 20 in one image must be refused")
	}
}

// "#install: false" leaves the image alone, for an image that is not "mise" or
// that has dotfiles.
func TestLangNoInstall(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, langHead+`
sandbox: {
	(lang.node.#use & {#install: false}).out
	image: from: "node:22"
}
`)

	if s.Sandbox.Image.Ref != "node:22" || s.Sandbox.Image.Mise != nil {
		t.Errorf("image = %+v, want the reference only", s.Sandbox.Image)
	}
}

// A registry of your own: its URL goes to the variable of the tool, its host
// is opened, and nothing else is set.
func TestLangRegistry(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, langHead+`
sandbox: {
	image: from: "i"
	(lang.node.#use & {#install: false, #registry: {url: "https://artifactory.example.com/api/npm/npm/", host: "artifactory.example.com"}}).out
	(lang.python.uv.#use & {#install: false, #registry: {url: "https://artifactory.example.com/api/pypi/pypi/simple", host: "artifactory.example.com"}}).out
}
`)

	if got := s.Sandbox.Env["NPM_CONFIG_REGISTRY"].Literal; got != "https://artifactory.example.com/api/npm/npm/" {
		t.Errorf("NPM_CONFIG_REGISTRY = %q", got)
	}

	if got := s.Sandbox.Env["UV_DEFAULT_INDEX"].Literal; got != "https://artifactory.example.com/api/pypi/pypi/simple" {
		t.Errorf("UV_DEFAULT_INDEX = %q", got)
	}

	if !slices.Equal(s.Sandbox.AllowOutbound, Set{"artifactory.example.com:443"}) {
		t.Errorf("rules %v, want only artifactory.example.com:443", s.Sandbox.AllowOutbound)
	}
}

// loadSrc loads a Boistefile text and returns the error of Load (the value is not used).
func loadSrc(t *testing.T, src string) (any, error) {
	t.Helper()

	p := filepath.Join(t.TempDir(), "Boistefile.cue")
	if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Load(p)

	return nil, err
}

// The host sets of the products are the ones that a closed-network test on a
// MicroVM needed (msb 0.8.5): a regression here means a build or a run fails.
func TestLangHostSets(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, `package lb

import "la-boiste.dev/boiste/lang"

name: "langs"
sandbox: {
	(lang.go.#use & {}).out
	allowOutbound: lang.node.yarn.outbounds & lang.java.gradle.outbounds
	image: build: allowOutbound: lang.go.buildOutbounds & lang.rust.buildOutbounds & lang.python.poetry.buildOutbounds & lang.java.maven.buildOutbounds
}
`)

	for _, r := range []string{"registry.yarnpkg.com:443", "plugins-artifacts.gradle.org:443"} {
		if !slices.Contains(s.Sandbox.AllowOutbound, r) {
			t.Errorf("rule %s missing: %v", r, s.Sandbox.AllowOutbound)
		}
	}

	build := s.Sandbox.Image.Build.AllowOutbound
	for _, r := range []string{"dl.google.com:443", "sh.rustup.rs:443", "install.python-poetry.org:443", "archive.apache.org:443", "mise-java.jdx.dev:443"} {
		if !slices.Contains(build, r) {
			t.Errorf("build rule %s missing: %v", r, build)
		}
	}

	for _, r := range []string{"api.adoptium.net:443", "nodejs.org:443"} {
		if slices.Contains(build, r) {
			t.Errorf("build rule %s is useless for these products: %v", r, build)
		}
	}
}
