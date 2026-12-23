package config

import (
	"encoding/json"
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
sandbox: {
	(agentic.claude.#use & {#state: volumes.claude}).out
	(agentic.codex.#use & {#state: volumes.codex}).out
	(agentic.gemini.#use & {#state: volumes.gemini}).out
	(agentic.copilot.#use & {#state: volumes.copilot}).out
	(agentic.qwen.#use & {#state: volumes.qwen}).out
	(agentic.opencode.#use & {#state: volumes.oc, #config: volumes.occ}).out
	(agentic.goose.#use & {#state: volumes.goose, #config: volumes.goosec}).out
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

	wantHarness := []string{"claude", "codex", "copilot", "gemini", "goose", "opencode", "qwen"}
	if got := s.Sandbox.Image.Mise.Harness; !slices.Equal(got, wantHarness) {
		t.Errorf("harness %v, want %v", got, wantHarness)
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

// TestHarnessHelperNoInstall: with "#install: false", "out" has no image
// part, so the sandbox can use its own image.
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

	if img := s.Sandbox.Image; img.Ref != "img:1" || img.Mise != nil {
		t.Errorf("image %+v, want the reference img:1", img)
	}

	if m, ok := s.Sandbox.Mounts["/home/agent/.claude"]; !ok || m.Name != "claude" {
		t.Errorf("mounts %v", s.Sandbox.Mounts)
	}
}

// TestHarnessCatalog checks that each harness of the schema (#Harness) has a
// product agentic.<harness> with a #use function. auggie is exempt: the image
// installs it, but it has no CUE helper (the helper only added one mount).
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

	op, harnesses := ctx.CompileString(schema).LookupPath(cue.ParsePath("#Harness")).Expr()
	if op != cue.OrOp || len(harnesses) == 0 {
		t.Fatalf("#Harness is not a disjunction: %v", op)
	}

	for _, h := range harnesses {
		name, err := h.String()
		if err != nil {
			t.Fatal(err)
		}

		if name == "auggie" {
			continue
		}

		if !pkg.LookupPath(cue.ParsePath(name + ".#use")).Exists() {
			t.Errorf("harness %q: no boiste.%s.#use", name, name)
		}
	}
}

// TestHarnessSet decodes the set of harnesses into a sorted list, and the
// frozen copy writes the set and reads back to the same list. A list is
// refused. A name out of the catalog is a schema error on its key.
func TestHarnessSet(t *testing.T) {
	const head = "package lb\nname: \"x\"\nsandbox: image: from: mise: "

	for name, tc := range map[string]struct {
		src  string
		want Harnesses
	}{
		"absent":  {src: "{}", want: nil},
		"empty":   {src: "harness: {}", want: nil},
		"one":     {src: "harness: {claude: true}", want: Harnesses{"claude"}},
		"several": {src: "harness: {qwen: true, claude: true, codex: true}", want: Harnesses{"claude", "codex", "qwen"}},
	} {
		t.Run(name, func(t *testing.T) {
			s, js, _ := decodeSrc(t, head+tc.src+"\n")
			if got := s.Sandbox.Image.Mise.Harness; !slices.Equal(got, tc.want) {
				t.Errorf("harness %v, want %v", got, tc.want)
			}

			back, _, err := ReadFrozen(write(t, js))
			if err != nil || !slices.Equal(back.Sandbox.Image.Mise.Harness, tc.want) {
				t.Errorf("frozen copy: %v, %v", err, back)
			}

			if len(tc.want) > 0 && !strings.Contains(string(js), `"harness":{"`) {
				t.Errorf("frozen copy: harness is not a set: %s", js)
			}
		})
	}

	var h Harnesses
	if err := json.Unmarshal([]byte(`["claude"]`), &h); err == nil {
		t.Errorf("list accepted: %v", h)
	}

	p := filepath.Join(t.TempDir(), "Boistefile.cue")
	if err := os.WriteFile(p, []byte(head+"harness: {claude: true, nope: true}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Load(p)
	if err == nil {
		t.Fatal("unknown harness accepted")
	}

	ds, _ := Diagnose(err, p)
	if !slices.ContainsFunc(ds, func(d Diagnostic) bool {
		return strings.Join(d.Path, ".") == "sandbox.image.from.mise.harness.nope" && d.Msg == "field not allowed"
	}) {
		t.Errorf("unknown harness: no diagnostic on its key: %+v", ds)
	}
}
