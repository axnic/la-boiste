package config

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

// TestHarnessHelpers embeds the output of every harness product in one
// sandbox: each #use is a function with its own "#state", so they do not
// conflict, and their harnesses unify into one set.
func TestHarnessHelpers(t *testing.T) {
	const src = `package lb

import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "agents"
volumes: {
	claude: kind: "dir"
	codex: kind: "dir"
	gemini: kind: "dir"
	copilot: kind: "dir"
	qwen: kind: "dir"
	oc: kind: "dir"
	occ: kind: "dir"
	goose: kind: "dir"
	goosec: kind: "dir"
}
_claude: agentic.claude.#use & {#state: volumes.claude}
_codex: agentic.codex.#use & {#state: volumes.codex}
_gemini: agentic.gemini.#use & {#state: volumes.gemini}
_copilot: agentic.copilot.#use & {#state: volumes.copilot}
_qwen: agentic.qwen.#use & {#state: volumes.qwen}
_opencode: agentic.opencode.#use & {#state: volumes.oc, #config: volumes.occ}
_goose: agentic.goose.#use & {#state: volumes.goose, #config: volumes.goosec}
sandbox: {
	_claude.out
	_codex.out
	_gemini.out
	_copilot.out
	_qwen.out
	_opencode.out
	_goose.out
	(mise.#Image & _claude.#mise & _codex.#mise & _gemini.#mise & _copilot.#mise & _qwen.#mise & _opencode.#mise & _goose.#mise).out
	allowOutbound: 
		agentic.codex.outbounds &
		agentic.gemini.outbounds &
		agentic.copilot.outbounds &
		agentic.qwen.outbounds &
		agentic.opencode.outbounds &
		agentic.claude.outbounds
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

	// Each harness
	for _, pkg := range []string{"@anthropic-ai/claude-code", "@openai/codex", "@github/copilot", "@google/gemini-cli", "@qwen-code/qwen-code", "opencode-ai", "goose-$(uname -m)"} {
		if d := s.Sandbox.Image.Dockerfile; d == nil || !strings.Contains(d.Inline, pkg) {
			t.Errorf("no %s in the Dockerfile", pkg)
		}
	}

	wantEnv := map[string]string{
		"CLAUDE_CONFIG_DIR": "/home/agent/.claude",
		"CODEX_HOME":        "/home/agent/.codex",
		"COPILOT_HOME":      "/home/agent/.copilot",
	}

	env := map[string]string{}
	for k, val := range s.Sandbox.Env {
		env[k] = val.Literal
	}

	if !maps.Equal(env, wantEnv) {
		t.Errorf("env %v, want %v", env, wantEnv)
	}

	wantMounts := map[string]string{
		"/home/agent/.claude":               "claude",
		"/home/agent/.codex":                "codex",
		"/home/agent/.gemini":               "gemini",
		"/home/agent/.copilot":              "copilot",
		"/home/agent/.qwen":                 "qwen",
		"/home/agent/.local/share/opencode": "oc",
		"/home/agent/.config/opencode":      "occ",
		"/home/agent/.local/share/goose":    "goose",
		"/home/agent/.config/goose":         "goosec",
	}

	mounts := map[string]string{}
	for k, m := range s.Sandbox.Mounts {
		mounts[k] = m.Name
	}

	if !maps.Equal(mounts, wantMounts) {
		t.Errorf("mounts %v, want %v", mounts, wantMounts)
	}

	wantRules := []string{
		"api.openai.com:443", "auth.openai.com:443", "chatgpt.com:443",
		"generativelanguage.googleapis.com:443", "cloudcode-pa.googleapis.com:443", "oauth2.googleapis.com:443",
		"*.githubcopilot.com:443", "github.com:443", "api.github.com:443",
		"chat.qwen.ai:443", "dashscope.aliyuncs.com:443",
		"opencode.ai:443",
		"api.anthropic.com:443", "claude.ai:443", "platform.claude.com:443",
	}
	if got := s.Sandbox.AllowOutbound; !slices.Equal(got, slices.Sorted(slices.Values(wantRules))) {
		t.Errorf("allowOutbound %v, want %v", got, wantRules)
	}
}

// TestHarnessHelperNoInstall: with "#install: false", "#mise" is empty, and "out"
// never touches the image: the sandbox can use its own image.
func TestHarnessHelperNoInstall(t *testing.T) {
	s, _, _ := decodeSrc(t, `package lb

import "la-boiste.dev/boiste/agentic"

name: "own-image"
volumes: claude: kind: "dir"
sandbox: {
	(agentic.claude.#use & {#state: volumes.claude, #install: false}).out
	image: from: "img:1"
}
`)

	if img := s.Sandbox.Image; img.Ref != "img:1" || img.Dockerfile != nil {
		t.Errorf("image %+v, want the reference img:1", img)
	}

	if m, ok := s.Sandbox.Mounts["/home/agent/.claude"]; !ok || m.Name != "claude" {
		t.Errorf("mounts %v", s.Sandbox.Mounts)
	}
}

// TestHarnessCatalog checks that each harness of the library catalog
// (mise.#catalog) has a product agentic.<harness> with a #use function. auggie
// is exempt: the image installs it, but it has no CUE helper (the helper only
// added one mount).
func TestHarnessCatalog(t *testing.T) {
	ctx := cuecontext.New()

	pkg := ctx.CompileString("")
	files, _ := boiste.ReadDir("boiste/agentic")

	for _, f := range files {
		b, _ := boiste.ReadFile("boiste/agentic/" + f.Name())
		pkg = pkg.Unify(ctx.CompileBytes(b, cue.Filename(f.Name())))
	}

	if err := pkg.Err(); err != nil {
		t.Fatal(err)
	}

	it, err := miseLibrary(t).LookupPath(cue.MakePath(cue.Def("catalog"))).Fields()
	if err != nil {
		t.Fatal(err)
	}

	n := 0

	for it.Next() {
		name := it.Selector().Unquoted()
		n++

		if name == "auggie" {
			continue
		}

		if !pkg.LookupPath(cue.ParsePath(name + ".#use")).Exists() {
			t.Errorf("harness %q: no agentic.%s.#use", name, name)
		}
	}

	if n < 8 {
		t.Errorf("%d harnesses in the catalog, want at least 8", n)
	}
}
