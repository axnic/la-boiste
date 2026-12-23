package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	"la-boiste.dev/boiste/lang"
	"la-boiste.dev/boiste/mise"
)

name: "langs"
sandbox: mise.#Sandbox &
	(lang.node.pnpm & {#version: "22"}).#use &
	(lang.python.uv & {#version: "3.13"}).#use &
	lang.go.#use
`)

	// The tools are in the mise configuration of the Dockerfile.
	for _, want := range []string{`"node" = "22"`, `"pnpm" = "latest"`, `"python" = "3.13"`, `"uv" = "latest"`, `"go" = "latest"`} {
		if !strings.Contains(s.Sandbox.Image.Dockerfile.Inline, want) {
			t.Errorf("no %s in the Dockerfile:\n%s", want, s.Sandbox.Image.Dockerfile.Inline)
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

	_, err := loadSrc(t, `package lb

import (
	"la-boiste.dev/boiste/lang"
	"la-boiste.dev/boiste/mise"
)

name: "langs"
sandbox: mise.#Sandbox & (lang.node & {#version: "22"}).#use & (lang.node.pnpm & {#version: "20"}).#use
`)
	if err == nil {
		t.Fatal("node 22 and node 20 in one image must be refused")
	}
}

// "#install: false" leaves "#mise" empty, for an image that is not "mise" or
// that has dotfiles.
func TestLangNoInstall(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, langHead+`
sandbox: {
	(lang.node & {#install: false}).#use
	image: from: "node:22"
}
`)

	if s.Sandbox.Image.Ref != "node:22" || s.Sandbox.Image.Dockerfile != nil {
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
	(lang.node & {#install: false, #registry: {url: "https://artifactory.example.com/api/npm/npm/", host: "artifactory.example.com"}}).#use
	(lang.python.uv & {#install: false, #registry: {url: "https://artifactory.example.com/api/pypi/pypi/simple", host: "artifactory.example.com"}}).#use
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

// A token of the registry becomes a secret that only the registry host gets.
// A product that cannot read a token from a variable refuses it.
func TestLangRegistryToken(t *testing.T) {
	t.Parallel()

	reg := func(string) string {
		return `{url: "https://artifactory.example.com/x/", host: "artifactory.example.com", token: env: "ART_TOKEN"}`
	}

	s, _, _ := decodeSrc(t, langHead+`
sandbox: {
	image: from: "i"
	(lang.node.bun & {#install: false, #registry: `+reg("")+`}).#use
}
`)

	sec := s.Sandbox.Secrets["BUN_CONFIG_TOKEN"]
	if sec.From.Env != "ART_TOKEN" || !slices.Equal(sec.SendTo, Set{"artifactory.example.com"}) {
		t.Errorf("secret = %+v", sec)
	}

	if len(s.Sandbox.Secrets) != 1 {
		t.Errorf("secrets = %v, want one", s.Sandbox.Secrets)
	}

	s, _, _ = decodeSrc(t, langHead+`
sandbox: {
	image: from: "i"
	(lang.node.yarn & {#install: false, #registry: `+reg("")+`}).#use
}
`)
	if s.Sandbox.Secrets["YARN_NPM_AUTH_TOKEN"].From.Env != "ART_TOKEN" || s.Sandbox.Env["YARN_NPM_ALWAYS_AUTH"].Literal != "true" {
		t.Errorf("yarn: secrets %v, env %v", s.Sandbox.Secrets, s.Sandbox.Env)
	}

	for _, p := range []string{"node", "node.pnpm", "python", "python.uv", "go"} {
		_, err := loadSrc(t, langHead+`
sandbox: {
	image: from: "i"
	(lang.`+p+` & {#install: false, #registry: `+reg("")+`}).#use
}
`)
		if err == nil || !strings.Contains(err.Error(), "registry.token") {
			t.Errorf("%s: err = %v, want registry.token", p, err)
		}
	}

	// No token: no secret.
	s, _, _ = decodeSrc(t, langHead+`
sandbox: {
	image: from: "i"
	(lang.node.bun & {#install: false, #registry: {url: "https://a.example.com/", host: "a.example.com"}}).#use
}
`)
	if len(s.Sandbox.Secrets) != 0 {
		t.Errorf("secrets = %v, want none", s.Sandbox.Secrets)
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

import (
	"la-boiste.dev/boiste/lang"
	"la-boiste.dev/boiste/mise"
)

name: "langs"
sandbox: mise.#Sandbox &
	lang.go.#use &
	lang.rust.#use &
	lang.python.poetry.#use &
	lang.java.maven.#use &
	lang.node.yarn.#use &
	lang.java.gradle.#use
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

	for _, r := range []string{"api.adoptium.net:443", "registry.npmjs.org:443"} {
		if slices.Contains(build, r) {
			t.Errorf("build rule %s is useless for these products: %v", r, build)
		}
	}
}

// The products that need it set the variable that makes the tool trust the CA
// of the msb filter (a "su - agent" session loses the variables of msb). The
// others set none: pip, Go and cargo use the system store.
func TestLangCAEnv(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, `package lb

import "la-boiste.dev/boiste/lang"

name: "langs"
sandbox: {
	image: from: "i"
	(lang.node & {}).#use
	(lang.python.uv & {}).#use
	(lang.go & {}).#use
	(lang.rust & {}).#use
	(lang.python & {}).#use
}
`)

	env := s.Sandbox.Env
	if got := env["NODE_EXTRA_CA_CERTS"].Literal; got != "/.msb/tls/ca.pem" {
		t.Errorf("NODE_EXTRA_CA_CERTS = %q", got)
	}

	if got := env["SSL_CERT_FILE"].Literal; got != "/etc/ssl/certs/ca-certificates.crt" {
		t.Errorf("SSL_CERT_FILE = %q", got)
	}

	if len(env) != 2 {
		t.Errorf("env %v: want only the two CA variables", env)
	}
}
