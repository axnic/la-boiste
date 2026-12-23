package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestExamples(t *testing.T) {
	files, _ := filepath.Glob("../../examples/*/Boistefile.cue")
	if len(files) == 0 {
		t.Fatal("no example found")
	}

	for _, f := range files {
		v, err := Load(f)
		if err != nil {
			t.Errorf("%s: %v", f, err)

			continue
		}

		if _, _, err := Decode(v, filepath.Dir(f)); err != nil {
			t.Errorf("%s: decode: %v", f, err)
		}
	}
}

// Each case is valid but for one line, so a failure names the rule that is gone.
func TestInvalid(t *testing.T) {
	const base = "package lb\nname: \"x\"\n" +
		"volumes: {d: {kind: \"disk\", size: \"1G\"}, w: kind: \"dir\"}\n" +
		"sandbox: {image: from: \"img:1\", allowOutbound: {\"a.example.com\": true}}\n"

	cases := map[string]string{
		"name":               `volumes: "Bad_": kind: "dir"`,
		"zero size":          `volumes: z: {kind: "disk", size: "0M"}`,
		"rule with scheme":   `allowOutbound: {"http://a.example.com"}`,
		"rule port":          `allowOutbound: {"a.example.com:70000": true}`,
		"relative mount":     `sandbox: mounts: "rel/path": volumes.w`,
		"reserved mount":     `sandbox: mounts: "/etc/docker/x": volumes.w`,
		"disk mounted twice": `sandbox: mounts: {"/a": volumes.d, "/b": volumes.d}`,
		"undeclared volume":  `sandbox: mounts: "/a": {name: "nope", kind: "dir"}`,
		"bad signing key":    `sandbox: image: from: mise: git: {name: "a", email: "a@b.c", sign: "nope"}`,
		"dotfiles and tools": `sandbox: image: from: mise: {tools: node: "22", dotfiles: repository: "https://x.example/d"}`,
		"sendTo not allowed": `sandbox: secrets: T: {from: env: "T", sendTo: {"b.example.com": true}}`,
		"env and secret":     `sandbox: {env: T: "v", secrets: T: {from: env: "T", sendTo: {"a.example.com": true}}}`,
		"command as list":    `sandbox: env: T: from: command: ["gh"]`,
		"build of an image":  `sandbox: image: build: {}`,
		"mcp sendTo":         `toolset: mcp: servers: s: {transport: "stdio", image: from: "i", secrets: T: {from: env: "T", sendTo: {"b.example.com": true}}}`,
		"path on stdio":      `toolset: mcp: servers: s: {transport: "stdio", image: from: "i", path: "/mcp"}`,
		"no transport":       `toolset: mcp: servers: s: {image: from: "i"}`,
		"http without port":  `toolset: mcp: servers: s: {transport: "streamable-http", image: from: "i"}`,
		"port on stdio":      `toolset: mcp: servers: s: {transport: "stdio", image: from: "i", port: 8000}`,
		"bad transport":      `toolset: mcp: servers: s: {transport: "sse", image: from: "i"}`,
		"bad sessions":       `toolset: mcp: servers: s: {transport: "stdio", image: from: "i", sessions: "each"}`,
		"unknown field":      `sandbox: typo: 1`,
	}
	dir := t.TempDir()

	write := func(s string) string {
		p := filepath.Join(dir, "Boistefile.cue")
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}

		return p
	}
	if _, err := Load(write(base)); err != nil {
		t.Fatalf("base must be valid: %v", err)
	}

	for name, line := range cases {
		if _, err := Load(write(base + line + "\n")); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// A file outside of any cue.mod can import the embedded helpers.
func TestLoadWithoutModule(t *testing.T) {
	src, err := os.ReadFile("../../examples/quickstart/Boistefile.cue")
	if err != nil {
		t.Fatal(err)
	}

	p := filepath.Join(t.TempDir(), "Boistefile.cue")
	if err := os.WriteFile(p, src, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(p); err != nil {
		t.Fatal(err)
	}
}

// A stray cue.mod above the folder (another module) must not break the import.
func TestLoadStrayModuleAbove(t *testing.T) {
	src, err := os.ReadFile("../../examples/quickstart/Boistefile.cue")
	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "cue.mod"), 0o700); err != nil {
		t.Fatal(err)
	}

	mod := "module: \"stray.example@v0\"\nlanguage: version: \"v0.18.0\"\n"
	if err := os.WriteFile(filepath.Join(root, "cue.mod", "module.cue"), []byte(mod), 0o600); err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}

	p := filepath.Join(dir, "Boistefile.cue")
	if err := os.WriteFile(p, src, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(p); err != nil {
		t.Fatal(err)
	}
}

// A copy of examples/cue.mod with no boiste folder next to it must not break
// the import: the embedded helpers are used.
func TestLoadCopiedExampleModule(t *testing.T) {
	src, err := os.ReadFile("../../examples/quickstart/Boistefile.cue")
	if err != nil {
		t.Fatal(err)
	}

	mod, err := os.ReadFile("../../examples/cue.mod/module.cue")
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "cue.mod"), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "cue.mod", "module.cue"), mod, 0o600); err != nil {
		t.Fatal(err)
	}

	p := filepath.Join(dir, "Boistefile.cue")
	if err := os.WriteFile(p, src, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(p); err != nil {
		t.Fatal(err)
	}
}

// A Boistefile has no .cue extension.
func TestLoadBoistefile(t *testing.T) {
	src, err := os.ReadFile("../../examples/quickstart/Boistefile.cue")
	if err != nil {
		t.Fatal(err)
	}

	p := filepath.Join(t.TempDir(), "Boistefile")
	if err := os.WriteFile(p, src, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(p); err != nil {
		t.Fatal(err)
	}
}

func decodeSrc(t *testing.T, src string) (*Spec, []byte, string) {
	t.Helper()
	dir := t.TempDir()

	p := filepath.Join(dir, "Boistefile.cue")
	if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	v, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}

	s, js, err := Decode(v, dir)
	if err != nil {
		t.Fatal(err)
	}

	return s, js, dir
}

// Each form of the unions (Image, Value) decodes, and the frozen copy reads
// back to the same Spec.
func TestDecodeUnions(t *testing.T) {
	s, js, dir := decodeSrc(t, `package lb
name: "x"
sandbox: {
	image: {from: mise: git: {name: "a", email: "a@b.c", sign: from: env: "K"}, build: {}}
	env: {LIT: "v", SRC: from: file: "~/f"}
}
toolset: {
	registries: "ghcr.io": {username: "u", password: from: command: "pw"}
	mcp: servers: {
		ref: {transport: "stdio", image: from: "img:1"}
		file: {transport: "stdio", image: from: dockerfile: path: "d/Dockerfile"}
		inline: {transport: "streamable-http", port: 80, image: from: dockerfile: inline: "FROM x"}
	}
}
`)
	if m := s.Sandbox.Image.Mise; m == nil || m.Shell != "zsh" || m.Git.Sign.From.Env != "K" || s.Sandbox.Image.Build.Resources.Memory != "4G" {
		t.Errorf("mise: %+v", s.Sandbox.Image)
	}

	if e := s.Sandbox.Env; e["LIT"].Literal != "v" || e["LIT"].From != nil || e["SRC"].From.File != "~/f" {
		t.Errorf("env: %+v", e)
	}

	if r := s.Toolset.Registries["ghcr.io"]; r.Username != "u" || r.Password.From.Command != "pw" {
		t.Errorf("registry: %+v", r)
	}

	sv := s.Toolset.MCP.Servers
	if sv["ref"].Image.Ref != "img:1" || sv["ref"].Image.Build != nil || sv["ref"].Sessions != "perClient" {
		t.Errorf("ref: %+v", sv["ref"])
	}

	if d := sv["file"].Image.Dockerfile; d == nil || d.Path != filepath.Join(dir, "d/Dockerfile") || d.Context != filepath.Join(dir, "d") {
		t.Errorf("dockerfile path: %+v", d)
	}

	if d := sv["inline"].Image.Dockerfile; d == nil || d.Inline != "FROM x" || d.Context != "" || sv["inline"].Path != "/mcp" {
		t.Errorf("dockerfile inline: %+v", sv["inline"])
	}

	back, js2, err := ReadFrozen(write(t, js))
	if err != nil || !reflect.DeepEqual(back, s) {
		t.Errorf("frozen copy: %v\n%+v\n%+v", err, back, s)
	}

	if b, _ := json.Marshal(back); !bytes.Equal(b, js2) {
		t.Errorf("frozen copy is not stable:\n%s\n%s", b, js2)
	}
}

func write(t *testing.T, b []byte) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), "frozen.json")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}

	return p
}

// The message of an invalid file is the one of CUE.
func TestLoadErrorMessage(t *testing.T) {
	p := write(t, nil)
	p = filepath.Join(filepath.Dir(p), "Boistefile.cue")

	src := "package lb\nname: \"x\"\nsandbox: {image: from: \"img:1\", typo: 1}\n"
	if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Load(p)
	if err == nil || err.Error() != "sandbox.typo: field not allowed" {
		t.Errorf("got %v", err)
	}
}

// A relative path of a "file" source starts at the folder of the Boistefile,
// like a mount: not at the current folder of the process.
func TestDecodeRelativeFileSources(t *testing.T) {
	s, _, dir := decodeSrc(t, `package lb
name: "x"
sandbox: {
	image: {from: mise: git: {name: "a", email: "a@b.c", sign: from: file: "./k.pub"}}
	env: {E: from: file: "./e", H: from: file: "~/h", A: from: file: "/a"}
	allowOutbound: {"a.example.com": true}
	secrets: S: {from: file: "./s/t", sendTo: {"a.example.com": true}}
}
toolset: {
	registries: "ghcr.io": {username: "u", password: from: file: "./pw"}
	mcp: servers: m: {transport: "stdio", image: from: "i", env: M: from: file: "./m"}
}
`)
	for name, tt := range map[string]struct{ got, want string }{
		"env":      {s.Sandbox.Env["E"].From.File, filepath.Join(dir, "e")},
		"home":     {s.Sandbox.Env["H"].From.File, "~/h"},
		"absolute": {s.Sandbox.Env["A"].From.File, "/a"},
		"secret":   {s.Sandbox.Secrets["S"].From.File, filepath.Join(dir, "s", "t")},
		"registry": {s.Toolset.Registries["ghcr.io"].Password.From.File, filepath.Join(dir, "pw")},
		"mcp env":  {s.Toolset.MCP.Servers["m"].Env["M"].From.File, filepath.Join(dir, "m")},
		"sign":     {s.Sandbox.Image.Mise.Git.Sign.From.File, filepath.Join(dir, "k.pub")},
	} {
		if tt.got != tt.want {
			t.Errorf("%s: file = %q; want %q", name, tt.got, tt.want)
		}
	}
}

// A Boistefile read from another folder reads its "file" source next to it.
func TestFileSourceFromAnotherFolder(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "token"), []byte("v\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	p := filepath.Join(dir, "Boistefile.cue")

	src := "package lb\nname: \"x\"\nsandbox: {image: from: \"i\", env: T: from: file: \"./token\"}\n"
	if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Chdir(t.TempDir())

	v, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := Decode(v, filepath.Dir(p))
	if err != nil {
		t.Fatal(err)
	}

	if got, err := s.Sandbox.Env["T"].From.Read(nil); got != "v" || err != nil {
		t.Errorf("Read = %q, %v; want \"v\"", got, err)
	}
}
