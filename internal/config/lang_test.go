package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const langHead = `package lb

import "la-boiste.dev/boiste/mise/lang"

name: "langs"
`

// A language function installs its tools in the managed image, and two
// functions merge: the tools join, the same tool with two versions is an error.
func TestLangUse(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste/mise/lang"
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
	"la-boiste.dev/boiste/mise/lang"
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

const (
	regArt  = `art: {url: "https://artifactory.example.com/api/npm/npm/", host: "artifactory.example.com", default: true}`
	regPriv = `corp: {url: "https://npm.corp.example.com/", host: "npm.corp.example.com", scope: "@corp"}`
	regTok  = `, token: env: "ART_TOKEN"`
)

// A product with #registries, on an image that is not managed.
func regSrc(product, regs string) string {
	return langHead + `
sandbox: {
	image: from: "i"
	(lang.` + product + ` & {#install: false, #registries: {` + regs + `}}).#use
}
`
}

func fileOf(t *testing.T, src, path string) (*Spec, string) {
	t.Helper()

	s, _, _ := decodeSrc(t, src)

	return s, s.Sandbox.Files[path].Content
}

// npm and pnpm: the default and the scoped registries go into the .npmrc, the
// token is a ${VAR} of the secret, and only the hosts of the entries are open.
func TestLangRegistriesNpm(t *testing.T) {
	t.Parallel()

	for _, p := range []string{"node", "node.pnpm", "node.aube"} {
		s, got := fileOf(t, regSrc(p, regArt+"\n"+regPriv[:len(regPriv)-1]+regTok+"}"), "/home/agent/.npmrc")

		want := "registry=https://artifactory.example.com/api/npm/npm/\n@corp:registry=https://npm.corp.example.com/\n//npm.corp.example.com/:_authToken=${REGISTRY_CORP_TOKEN}\n"
		if got != want {
			t.Errorf("%s: .npmrc = %q, want %q", p, got, want)
		}

		sec := s.Sandbox.Secrets["REGISTRY_CORP_TOKEN"]
		if sec.From.Env != "ART_TOKEN" || !slices.Equal(sec.SendTo, Set{"npm.corp.example.com"}) || len(s.Sandbox.Secrets) != 1 {
			t.Errorf("%s: secrets = %+v", p, s.Sandbox.Secrets)
		}

		// A default of your own closes the public registry.
		if !slices.Equal(s.Sandbox.AllowOutbound, Set{"artifactory.example.com:443", "npm.corp.example.com:443"}) {
			t.Errorf("%s: rules %v", p, s.Sandbox.AllowOutbound)
		}
	}

	// Scoped entries only: the public registry stays the default and open.
	s, got := fileOf(t, regSrc("node", regPriv), "/home/agent/.npmrc")
	if got != "@corp:registry=https://npm.corp.example.com/\n" || !slices.Contains(s.Sandbox.AllowOutbound, "registry.npmjs.org:443") {
		t.Errorf(".npmrc = %q, rules %v", got, s.Sandbox.AllowOutbound)
	}
}

func TestLangRegistriesYarnBun(t *testing.T) {
	t.Parallel()

	_, got := fileOf(t, regSrc("node.yarn", regArt[:len(regArt)-1]+regTok+"}\n"+regPriv[:len(regPriv)-1]+regTok+"}"), "/home/agent/.yarnrc.yml")
	want := "npmRegistryServer: \"https://artifactory.example.com/api/npm/npm/\"\nnpmAlwaysAuth: true\nnpmAuthToken: \"${REGISTRY_ART_TOKEN}\"\nnpmScopes:\n  corp:\n    npmRegistryServer: \"https://npm.corp.example.com/\"\n    npmAlwaysAuth: true\n    npmAuthToken: \"${REGISTRY_CORP_TOKEN}\"\n"

	if got != want {
		t.Errorf(".yarnrc.yml = %q, want %q", got, want)
	}

	s, got := fileOf(t, regSrc("node.bun", regArt[:len(regArt)-1]+regTok+"}\n"+regPriv), "/home/agent/.bunfig.toml")
	want = "[install]\nregistry = { url = \"https://artifactory.example.com/api/npm/npm/\", token = \"$REGISTRY_ART_TOKEN\" }\n[install.scopes]\n\"@corp\" = { url = \"https://npm.corp.example.com/\" }\n"

	if got != want {
		t.Errorf("bunfig.toml = %q, want %q", got, want)
	}

	if len(s.Sandbox.Secrets) != 1 || s.Sandbox.Secrets["REGISTRY_ART_TOKEN"].From.Env != "ART_TOKEN" {
		t.Errorf("secrets = %+v", s.Sandbox.Secrets)
	}
}

const (
	regA = `a: {url: "https://a.example.com/simple", host: "a.example.com", default: true}`
	regB = `b: {url: "https://b.example.com/simple", host: "b.example.com"}`
	regC = `c: {url: "https://c.example.com/simple", host: "c.example.com"}`
)

func TestLangRegistriesIndexes(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ product, def, extra string }{{"python", "PIP_INDEX_URL", "PIP_EXTRA_INDEX_URL"}, {"python.uv", "UV_DEFAULT_INDEX", "UV_INDEX"}} {
		s, _, _ := decodeSrc(t, regSrc(c.product, regA+"\n"+regB+"\n"+regC))

		if got := s.Sandbox.Env[c.def].Literal; got != "https://a.example.com/simple" {
			t.Errorf("%s = %q", c.def, got)
		}

		if got := s.Sandbox.Env[c.extra].Literal; got != "https://b.example.com/simple https://c.example.com/simple" {
			t.Errorf("%s = %q", c.extra, got)
		}

		// No default: the public index stays, the extras are added.
		s, _, _ = decodeSrc(t, regSrc(c.product, regB))
		if _, ok := s.Sandbox.Env[c.def]; ok || s.Sandbox.Env[c.extra].Literal != "https://b.example.com/simple" || !slices.Contains(s.Sandbox.AllowOutbound, "pypi.org:443") {
			t.Errorf("%s without default: env %v, rules %v", c.product, s.Sandbox.Env, s.Sandbox.AllowOutbound)
		}
	}
}

func TestLangRegistriesGo(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, regSrc("go", regA+"\n"+regB))
	if got := s.Sandbox.Env["GOPROXY"].Literal; got != "https://a.example.com/simple,https://b.example.com/simple" {
		t.Errorf("GOPROXY = %q", got)
	}

	s, _, _ = decodeSrc(t, regSrc("go", regB))
	if got := s.Sandbox.Env["GOPROXY"].Literal; got != "https://b.example.com/simple,https://proxy.golang.org,direct" {
		t.Errorf("GOPROXY without default = %q", got)
	}
}

func TestLangRegistriesCargo(t *testing.T) {
	t.Parallel()

	s, got := fileOf(t, regSrc("rust", regA[:len(regA)-1]+regTok+"}\n"+`"my-reg": {url: "sparse+https://r.example.com/index/", host: "r.example.com"}`), "/home/agent/.cargo/config.toml")
	want := "[registries.a]\nindex = \"https://a.example.com/simple\"\n\n[registries.my-reg]\nindex = \"sparse+https://r.example.com/index/\"\n\n[registry]\ndefault = \"a\"\n\n[source.crates-io]\nreplace-with = \"a\"\n"

	if got != want {
		t.Errorf("config.toml = %q, want %q", got, want)
	}

	if s.Sandbox.Secrets["CARGO_REGISTRIES_A_TOKEN"].From.Env != "ART_TOKEN" {
		t.Errorf("secrets = %+v", s.Sandbox.Secrets)
	}
}

// What cannot be said is an error with the reason, not a silent default.
func TestLangRegistriesRefusals(t *testing.T) {
	t.Parallel()

	tokReg := `a: {url: "https://a.example.com/simple", host: "a.example.com", default: true` + regTok + `}`

	for _, c := range []struct{ product, regs, want string }{
		{"python", tokReg, "registries.a.token"},
		{"python.uv", tokReg, "registries.a.token"},
		{"go", tokReg, "registries.a.token"},
		{"python", `a: {url: "https://a.example.com/s", host: "a.example.com", scope: "@x"}`, "scope"},
		{"go", `a: {url: "https://a.example.com/s", host: "a.example.com", scope: "@x"}`, "scope"},
		{"rust", `a: {url: "https://a.example.com/s", host: "a.example.com", scope: "@x"}`, "scope"},
		{"node", `a: {url: "https://a.example.com/s", host: "a.example.com"}`, "default: true or a scope"},
		{"node", `a: {url: "https://a.example.com/s", host: "a.example.com", default: true, scope: "@x"}`, "default: true or a scope"},
		{"node", regA + "\n" + `b: {url: "https://b.example.com/s", host: "b.example.com", default: true}`, "one default"},
		{"node", `a: {url: "https://a.example.com/s", host: "b.example.com", default: true}`, "domain of the url"},
		{"node", `a: {url: "https://u:p@a.example.com/s", host: "a.example.com", default: true}`, ""},
		{"python.poetry", regA, "not supported yet"},
		{"java.maven", regA, "not supported yet"},
		{"java.gradle", regA, "not supported yet"},
		{"node.bun", regA + "\n" + `a_b: {url: "https://b.example.com/s", host: "b.example.com", scope: "@b", token: env: "T"}` + "\n" + `"a-b": {url: "https://c.example.com/s", host: "c.example.com", scope: "@c", token: env: "T"}`, "conflicting"},
	} {
		_, err := loadSrc(t, regSrc(c.product, c.regs))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s %q: err = %v, want %q", c.product, c.regs, err, c.want)
		}
	}

	// The old parameter is not an alias.
	_, err := loadSrc(t, langHead+`
sandbox: {
	image: from: "i"
	(lang.node & {#install: false, #registry: {url: "https://a.example.com/", host: "a.example.com"}}).#use
}
`)
	if err == nil || !strings.Contains(err.Error(), "#registries") {
		t.Errorf("#registry: err = %v", err)
	}
}

// Names, URLs, hosts and scopes go into files and variable names: a hostile
// value is refused.
func TestLangRegistriesHostile(t *testing.T) {
	t.Parallel()

	ok := `url: "https://a.example.com/s", host: "a.example.com", default: true`

	for name, regs := range map[string]string{
		"name upper":     `A: {` + ok + `}`,
		"name quote":     `"a\"b": {` + ok + `}`,
		"name newline":   `"a\nb": {` + ok + `}`,
		"name leading -": `"-a": {` + ok + `}`,
		"url newline":    `a: {url: "https://a.example.com/s\nregistry=https://evil.example.com/", host: "a.example.com", default: true}`,
		"url quote":      `a: {url: "https://a.example.com/s\"", host: "a.example.com", default: true}`,
		"url template":   `a: {url: "https://a.example.com/{{x}}", host: "a.example.com", default: true}`,
		"url shell":      `a: {url: "https://a.example.com/$(x)", host: "a.example.com", default: true}`,
		"url http":       `a: {url: "http://a.example.com/s", host: "a.example.com", default: true}`,
		"host space":     `a: {url: "https://a.example.com/s", host: "a.example.com evil.com", default: true}`,
		"host upper":     `a: {url: "https://A.example.com/s", host: "A.example.com", default: true}`,
		"scope newline":  `a: {url: "https://a.example.com/s", host: "a.example.com", scope: "@x\ny"}`,
		"scope no @":     `a: {url: "https://a.example.com/s", host: "a.example.com", scope: "x"}`,
	} {
		if _, err := loadSrc(t, regSrc("node", regs)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// A rule set to false closes the host of an entry. A token needs its host
// open: the sendTo rule refuses a closed one.
func TestLangRegistriesClose(t *testing.T) {
	t.Parallel()

	src := func(extra string) string {
		return langHead + `
sandbox: {
	image: from: "i"
	(lang.node & {#install: false, #registries: {` + regArt + `, ` + regPriv + extra + `}}).#use
	allowOutbound: "npm.corp.example.com:443": false
}
`
	}

	s, _, _ := decodeSrc(t, src(""))
	if slices.Contains(s.Sandbox.AllowOutbound, "npm.corp.example.com:443") || !slices.Contains(s.Sandbox.AllowOutbound, "artifactory.example.com:443") {
		t.Errorf("rules %v", s.Sandbox.AllowOutbound)
	}

	if _, err := loadSrc(t, src(`, tokened: {url: "https://t.example.com/", host: "npm.corp.example.com", scope: "@t", token: env: "T"}`)); err == nil {
		t.Error("a token to a closed host must be refused")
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
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "langs"
sandbox: mise.#Sandbox &
	lang.go.#use &
	lang.rust.#use &
	lang.python.poetry.#use &
	lang.java.maven.#use &
	lang.node.yarn.#use &
	lang.java.gradle.#use &
	lang.dotnet.#use &
	lang.clojure.#use &
	lang.groovy.#use &
	lang.clojure.lein.#use
`)

	for _, r := range []string{"registry.yarnpkg.com:443", "plugins-artifacts.gradle.org:443", "release-assets.githubusercontent.com:443"} {
		if !slices.Contains(s.Sandbox.AllowOutbound, r) {
			t.Errorf("rule %s missing: %v", r, s.Sandbox.AllowOutbound)
		}
	}

	build := s.Sandbox.Image.Build.AllowOutbound
	for _, r := range []string{"dl.google.com:443", "sh.rustup.rs:443", "install.python-poetry.org:443", "archive.apache.org:443", "mise-java.jdx.dev:443", "dot.net:443", "download.clojure.org:443"} {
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

import "la-boiste.dev/boiste/mise/lang"

name: "langs"
sandbox: {
	image: from: "i"
	(lang.node & {}).#use
	(lang.python.uv & {}).#use
	(lang.node.deno & {}).#use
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

	if got := env["DENO_CERT"].Literal; got != "/.msb/tls/ca.pem" {
		t.Errorf("DENO_CERT = %q", got)
	}

	if len(env) != 3 {
		t.Errorf("env %v: want only the three CA variables", env)
	}
}

// Products together: the files and the secrets of several tools merge, and the
// same entry name with two hosts never shares a token variable.
func TestLangRegistriesTogether(t *testing.T) {
	t.Parallel()

	one := func(h string) string {
		return `{c: {url: "https://` + h + `/", host: "` + h + `", default: true, token: env: "T"}}`
	}

	s, _, _ := decodeSrc(t, langHead+`
sandbox: {
	image: from: "i"
	(lang.node & {#install: false, #registries: `+one("a.example.com")+`}).#use
	(lang.node.bun & {#install: false, #registries: `+one("a.example.com")+`}).#use
	(lang.rust & {#install: false, #registries: `+one("b.example.com")+`}).#use
}
`)
	if len(s.Sandbox.Files) != 3 || s.Sandbox.Secrets["REGISTRY_C_TOKEN"].SendTo[0] != "a.example.com" || s.Sandbox.Secrets["CARGO_REGISTRIES_C_TOKEN"].SendTo[0] != "b.example.com" {
		t.Errorf("files %v, secrets %+v", s.Sandbox.Files, s.Sandbox.Secrets)
	}

	// A name is one host in the sandbox: the same token never goes to two hosts.
	// Each pair of tools that share the variable REGISTRY_<NAME>_TOKEN is refused.
	for _, pair := range [][2]string{{"node", "node.yarn"}, {"node", "node.bun"}, {"node.yarn", "node.bun"}} {
		_, err := loadSrc(t, langHead+`
sandbox: {
	image: from: "i"
	(lang.`+pair[0]+` & {#install: false, #registries: `+one("a.example.com")+`}).#use
	(lang.`+pair[1]+` & {#install: false, #registries: `+one("b.example.com")+`}).#use
}
`)
		if err == nil || !strings.Contains(err.Error(), "REGISTRY_C_TOKEN") {
			t.Errorf("%v: one token variable for two hosts must be refused, got %v", pair, err)
		}
	}
}

// Every language installs its tools (PHP: apk packages), and opens the hosts of
// its package registry.
func TestLangMore(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		product, install, host string
	}{
		{"dotnet", `"dotnet" = "10"`, "api.nuget.org:443"},
		{"php", "php-8.4-mbstring", "repo.packagist.org:443"},
		{"ruby", `"ruby" = "3.4"`, "rubygems.org:443"},
		{"kotlin", `"kotlin" = "latest"`, ""},
		{"scala", `"sbt" = "latest"`, "repo1.maven.org:443"},
		{"clojure", `"clojure" = "latest"`, "repo.clojars.org:443"},
		{"clojure.lein", `"java" = "21"`, "codeberg.org:443"},
		{"groovy", `"groovy" = "latest"`, "repo1.maven.org:443"},
		{"perl", `"perl" = "latest"`, "www.cpan.org:443"},
	} {
		s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "langs"
sandbox: mise.#Sandbox & lang.`+c.product+`.#use
`)

		if !strings.Contains(s.Sandbox.Image.Dockerfile.Inline, c.install) {
			t.Errorf("%s: no %s in the Dockerfile:\n%s", c.product, c.install, s.Sandbox.Image.Dockerfile.Inline)
		}

		if c.host != "" && !slices.Contains(s.Sandbox.AllowOutbound, c.host) {
			t.Errorf("%s: rule %s missing: %v", c.product, c.host, s.Sandbox.AllowOutbound)
		}

		if c.product == "php" {
			golden(t, "testdata/lang-golden/php.Dockerfile", s.Sandbox.Image.Dockerfile.Inline)
		}
	}
}

// "#extensions" of PHP: true adds the apk package, false and null remove it. The
// default set is in the golden file of TestLangMore.
func TestLangPHPExtensions(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "php"
sandbox: mise.#Sandbox & (lang.php & {#version: "8.3", #extensions: {intl: true, iconv: false, ctype: null}}).#use
`)

	got := s.Sandbox.Image.Dockerfile.Inline
	for _, pkg := range []string{"php-8.3-intl ", "php-8.3-phar ", "composer "} {
		if !strings.Contains(got, pkg) {
			t.Errorf("no %sin the Dockerfile:\n%s", pkg, got)
		}
	}

	for _, pkg := range []string{"php-8.3-iconv", "php-8.3-ctype"} {
		if strings.Contains(got, pkg) {
			t.Errorf("%s must be removed:\n%s", pkg, got)
		}
	}
}

// golden compares got with a golden file ("-update" rewrites it).
func golden(t *testing.T, path, got string) {
	t.Helper()

	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}

		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(want) != got {
		t.Errorf("%s differs from the golden file (run with -update to accept):\n%s", path, got)
	}
}

// The languages with apk packages or mise tools: the packages and the tools are
// in the Dockerfile, and the hosts are open.
func TestLangMoreLanguages(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "langs"
sandbox: mise.#Sandbox &
	lang.dart.#use &
	lang.elixir.#use &
	lang.erlang.#use &
	lang.haskell.#use &
	lang.julia.#use &
	lang.ocaml.#use &
	lang.r.#use &
	lang.lua.#use &
	lang.crystal.#use
`)

	for _, want := range []string{`"dart" = "latest"`, `"elixir" = "latest"`, `"ghc" = "latest"`, `"julia" = "latest"`, `"crystal" = "latest"`, "erlang-29-dev", "erl29-rebar3", "opam", "R-dev", "luajit-dev"} {
		if !strings.Contains(s.Sandbox.Image.Dockerfile.Inline, want) {
			t.Errorf("no %s in the Dockerfile:\n%s", want, s.Sandbox.Image.Dockerfile.Inline)
		}
	}

	for _, r := range []string{"pub.dev:443", "repo.hex.pm:443", "hackage.haskell.org:443", "*.pkg.julialang.org:443", "opam.ocaml.org:443", "cloud.r-project.org:443", "luarocks.org:443", "github.com:443"} {
		if !slices.Contains(s.Sandbox.AllowOutbound, r) {
			t.Errorf("rule %s missing: %v", r, s.Sandbox.AllowOutbound)
		}
	}
}
