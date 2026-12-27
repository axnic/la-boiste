package config

import (
	"slices"
	"strings"
	"testing"
)

const sbHead = `package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

_ignore: [boiste, agentic, lang, mise, scm]
name: "sb"
volumes: c: kind: "dir"
`

// Products open their hosts by themselves, a "false" closes one, two products
// that open the same host agree, and the rules of the user merge.
func TestProductRules(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, sbHead+`
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.c}).#use &
	(agentic.copilot & {#state: volumes.c}).#use &
	scm.github.#use &
	lang.node.#use &
{
	allowOutbound: {"claude.ai:443": false, "example.org:443": true}
}
`)

	got := s.Sandbox.AllowOutbound
	for _, want := range []string{"api.anthropic.com:443", "github.com:443", "registry.npmjs.org:443", "example.org:443"} {
		if !slices.Contains(got, want) {
			t.Errorf("rule %s missing: %v", want, got)
		}
	}

	if slices.Contains(got, "claude.ai:443") || slices.Contains(got, "github.com:22") {
		t.Errorf("a closed or an SSH rule is open: %v", got)
	}

	if len(s.Sandbox.KnownHosts) != 0 {
		t.Errorf("knownHosts %v without #ssh", s.Sandbox.KnownHosts)
	}

	// The build keeps the hosts of the tools, and a false closes one.
	s, _, _ = decodeSrc(t, sbHead+`
sandbox: mise.#Sandbox & lang.go.#use & {
	#mise: buildOutbound: "dl.google.com:443": false
	image: build: allowOutbound: "example.org:443": true
}
`)

	b := s.Sandbox.Image.Build.AllowOutbound
	if slices.Contains(b, "dl.google.com:443") || !slices.Contains(b, "example.org:443") || !slices.Contains(b, "cgr.dev:443") {
		t.Errorf("build rules %v", b)
	}
}

// The user closes a host of the library in image.build.allowOutbound itself: no
// conflict with the host that the library opens.
func TestCloseLibraryBuildHostInImage(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, sbHead+`
sandbox: mise.#Sandbox & {image: build: allowOutbound: "cgr.dev:443": false}
`)

	if b := s.Sandbox.Image.Build.AllowOutbound; slices.Contains(b, "cgr.dev:443") || !slices.Contains(b, "github.com:443") {
		t.Errorf("build rules %v", b)
	}
}

// The SSH of a forge is a parameter: it adds the rule on port 22 and the host key.
func TestForgeSSH(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, sbHead+`
sandbox: (scm.github & {#ssh: true}).#use & {image: from: "i"}
`)

	if !slices.Contains(s.Sandbox.AllowOutbound, "github.com:22") || s.Sandbox.KnownHosts["github.com"] != "auto" {
		t.Errorf("rules %v, knownHosts %v", s.Sandbox.AllowOutbound, s.Sandbox.KnownHosts)
	}
}

// A sendTo host must be open: a rule set to false does not open it, and a
// rule that a product opens does.
func TestSendToRuleFalse(t *testing.T) {
	t.Parallel()

	const sec = `secrets: T: {from: env: "T", sendTo: "api.github.com": true}`

	_, err := loadSrc(t, sbHead+`
sandbox: scm.github.#use & {image: from: "i", `+sec+`, allowOutbound: "api.github.com:443": false}
`)
	if err == nil || !strings.Contains(err.Error(), "sendTo") {
		t.Errorf("err = %v, want a sendTo error", err)
	}

	decodeSrc(t, sbHead+`
sandbox: scm.github.#use & {image: from: "i", `+sec+`}
`)
}

// With "@public", a deny closes a sendTo host on port 443 only: a deny on
// another port, or on UDP, leaves it open.
func TestSendToDenyPort(t *testing.T) {
	t.Parallel()

	const sec = `secrets: T: {from: env: "T", sendTo: "h.example.org": true}`

	for rule, ok := range map[string]bool{
		"h.example.org:443":     false,
		"h.example.org":         false,
		"h.example.org:22":      true,
		"h.example.org:443/udp": true,
	} {
		_, err := loadSrc(t, sbHead+`
sandbox: {image: from: "i", `+sec+`, allowOutbound: {"@public": true, "`+rule+`": false}}
`)
		if (err == nil) != ok {
			t.Errorf("deny %s: err = %v, want accepted = %v", rule, err, ok)
		}
	}
}

// A typo in a field of the sandbox is still refused by the root schema, and
// "#mise" can stay empty.
func TestSandboxTypoAndNoMise(t *testing.T) {
	t.Parallel()

	if _, err := loadSrc(t, sbHead+`sandbox: mise.#Sandbox & {resourcez: cpus: 2}`); err == nil {
		t.Error("a typo in sandbox must be refused")
	}

	decodeSrc(t, sbHead+`sandbox: mise.#Sandbox`)
}

// The default set of every product has rules on port 443 only: a rule on
// another port turns the strict mode off for the whole machine.
func TestProductsOpenPort443Only(t *testing.T) {
	t.Parallel()

	for _, p := range []string{
		"agentic.claude", "agentic.codex", "agentic.copilot", "agentic.gemini", "agentic.qwen", "agentic.opencode", "agentic.goose",
		"scm.github", "scm.gitlab", "scm.bitbucket", "scm.codeberg", "scm.azuredevops", "scm.sourcehut",
		"lang.node", "lang.node.pnpm", "lang.node.yarn", "lang.node.bun", "lang.node.deno", "lang.node.aube", "lang.python", "lang.python.uv", "lang.python.poetry",
		"lang.go", "lang.rust", "lang.java.maven", "lang.java.gradle",
	} {
		s, _, _ := decodeSrc(t, sbHead+`
sandbox: (`+p+` & {#state: volumes.c, #config: volumes.c}).#use & {image: from: "i"}
`)

		if len(s.Sandbox.AllowOutbound) == 0 && p != "agentic.goose" {
			t.Errorf("%s opens no host", p)
		}

		for _, r := range s.Sandbox.AllowOutbound {
			if !strings.HasSuffix(r, ":443") {
				t.Errorf("%s opens %s", p, r)
			}
		}
	}
}

// "#mise" of a sandbox is closed (it is a definition): the library must not
// add a field (a default) to a struct that the user wrote.
func TestMiseFieldsWithDefaults(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, sbHead+`
sandbox: mise.#Sandbox & {#mise: {
	dotfiles: repository: "https://example.com/dots"
	git: {name: "A", email: "a@b.c"}
}}
`)

	if df := s.Sandbox.Image.Dockerfile.Inline; !strings.Contains(df, "dots.git#main") {
		t.Errorf("no default ref in the Dockerfile:\n%s", df)
	}
}

// "#mise.git" writes /etc/gitconfig and does not close "files": a file of the
// user and the .npmrc of "#registries" join it. A lang product keeps "env" open
// to the other forms of a value ({from: ...}).
func TestGitWithFilesAndRegistriesAndEnvFrom(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, sbHead+`
sandbox: mise.#Sandbox &
	(lang.node & {#registries: art: {url: "https://art.example.com/npm/", host: "art.example.com", default: true}}).#use & {
	#mise: git: {name: "T", email: "t@example.org"}
	files: "/home/agent/.mine": content: "x\n"
	env: X: from: env: "HOME"
}
`)

	for _, p := range []string{"/etc/gitconfig", "/home/agent/.npmrc", "/home/agent/.mine"} {
		if _, ok := s.Sandbox.Files[p]; !ok {
			t.Errorf("no file %s in %v", p, s.Sandbox.Files)
		}
	}

	if v := s.Sandbox.Env["X"]; v.From == nil || v.From.Env != "HOME" || s.Sandbox.Env["NODE_EXTRA_CA_CERTS"].Literal == "" {
		t.Errorf("env %+v", s.Sandbox.Env)
	}
}

// A harness installs from the registry of the user: the build reaches its host
// and not registry.npmjs.org, and npm gets --registry. A token, a scope or two
// defaults are refused.
func TestHarnessRegistry(t *testing.T) {
	t.Parallel()

	reg := func(extra string) string {
		return `{art: {url: "https://art.example.com:8443/npm/", host: "art.example.com", default: true` + extra + `}}`
	}

	s, _, _ := decodeSrc(t, sbHead+`
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.c, #registries: `+reg("")+`}).#use
`)

	b := s.Sandbox.Image.Build.AllowOutbound
	if slices.Contains(b, "registry.npmjs.org:443") || !slices.Contains(b, "art.example.com:8443") {
		t.Errorf("build rules %v", b)
	}

	if df := s.Sandbox.Image.Dockerfile.Inline; !strings.Contains(df, "--registry='https://art.example.com:8443/npm/'") {
		t.Errorf("no --registry in:\n%s", df)
	}

	// No registry: the public one, as before. auggie has a product now.
	s, _, _ = decodeSrc(t, sbHead+`sandbox: mise.#Sandbox & (agentic.auggie & {#state: volumes.c}).#use`)
	if !slices.Contains(s.Sandbox.Image.Build.AllowOutbound, "registry.npmjs.org:443") {
		t.Errorf("build rules %v", s.Sandbox.Image.Build.AllowOutbound)
	}

	for name, regs := range map[string]string{
		"token":  reg(`, token: env: "T"`),
		"scope":  `{art: {url: "https://a.example.com/", host: "a.example.com", default: true}, b: {url: "https://b.example.com/", host: "b.example.com", scope: "@x"}}`,
		"two":    `{a: {url: "https://a.example.com/", host: "a.example.com", default: true}, b: {url: "https://b.example.com/", host: "b.example.com", default: true}}`,
		"no def": `{a: {url: "https://a.example.com/", host: "a.example.com", scope: "@x"}}`,
	} {
		if _, err := loadSrc(t, sbHead+`sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.c, #registries: `+regs+`}).#use`); err == nil {
			t.Errorf("%s: must be refused", name)
		}
	}

	if _, err := loadSrc(t, sbHead+`sandbox: mise.#Sandbox & (agentic.goose & {#state: volumes.c, #config: volumes.c, #registries: `+reg("")+`}).#use`); err == nil {
		t.Error("goose has no npm registry: must be refused")
	}
}
