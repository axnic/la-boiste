package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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
		"sandbox: {image: from: \"img:1\", allowOutbound: [\"a.example.com\"]}\n"

	cases := map[string]string{
		"name":               `volumes: "Bad_": kind: "dir"`,
		"zero size":          `volumes: z: {kind: "disk", size: "0M"}`,
		"rule with scheme":   `allowOutbound: ["http://a.example.com"]`,
		"rule port":          `allowOutbound: ["a.example.com:70000"]`,
		"relative mount":     `sandbox: mounts: "rel/path": volumes.w`,
		"reserved mount":     `sandbox: mounts: "/etc/docker/x": volumes.w`,
		"disk mounted twice": `sandbox: mounts: {"/a": volumes.d, "/b": volumes.d}`,
		"undeclared volume":  `sandbox: mounts: "/a": {name: "nope", kind: "dir"}`,
		"bad signing key":    `sandbox: image: from: mise: git: {name: "a", email: "a@b.c", sign: "nope"}`,
		"dotfiles and tools": `sandbox: image: from: mise: {tools: node: "22", dotfiles: repository: "https://x.example/d"}`,
		"sendTo not allowed": `sandbox: secrets: T: {from: env: "T", sendTo: ["b.example.com"]}`,
		"env and secret":     `sandbox: {env: T: "v", secrets: T: {from: env: "T", sendTo: ["a.example.com"]}}`,
		"command as list":    `sandbox: env: T: from: command: ["gh"]`,
		"build of an image":  `sandbox: image: build: {}`,
		"mcp sendTo":         `toolset: mcp: servers: s: {transport: "stdio", image: from: "i", secrets: T: {from: env: "T", sendTo: ["b.example.com"]}}`,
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
	if err == nil || err.Error() != "sandbox.typo: field not allowed (and 4 more errors)" {
		t.Errorf("got %v", err)
	}
}

func TestHostPath(t *testing.T) {
	t.Setenv("HOME", "/h")

	for in, want := range map[string]string{"~/a/b": "/h/a/b", "/abs": "/abs", "./rel": "./rel"} {
		if got, err := HostPath(in); err != nil || got != want {
			t.Errorf("%s: %q %v", in, got, err)
		}
	}

	t.Setenv("HOME", "")

	if _, err := HostPath("~/a"); err == nil {
		t.Error("no home folder: error expected")
	}
}

func TestNoRunnerRefuses(t *testing.T) {
	if _, err := (Source{Command: "echo hi"}).Read(nil); err == nil {
		t.Error("a command ran with no runner")
	}
}

func TestReadEnv(t *testing.T) {
	t.Setenv("LB_T_ENV", "e")

	w := Workload{Env: map[string]Value{"A": {Literal: "l"}, "B": {From: &Source{Env: "LB_T_ENV"}}}}
	if m, err := w.ReadEnv(nil); err != nil || m["A"] != "l" || m["B"] != "e" {
		t.Errorf("%v %v", m, err)
	}

	w.Env["C"] = Value{From: &Source{Command: "echo x"}}
	if _, err := w.ReadEnv(nil); err == nil || !strings.Contains(err.Error(), "env C") {
		t.Errorf("err = %v", err)
	}
}

func TestMachines(t *testing.T) {
	s := &Spec{}
	s.Sandbox.Image.Ref = "sb"
	s.AllowOutbound = []string{"root"}
	s.Toolset.MCP.Servers = map[string]MCPServer{"b": {Image: Image{Ref: "b"}}, "a": {Image: Image{Ref: "a"}, Workload: Workload{AllowOutbound: []string{"own"}}}}

	var got []string
	for m := range s.Machines() {
		got = append(got, m.Name+"="+m.Image.Ref+":"+strings.Join(m.Allow, ","))
	}

	if strings.Join(got, " ") != "=sb:root a=a:root,own b=b:root" {
		t.Errorf("got %q", got)
	}
}

func TestMCPServerSignature(t *testing.T) {
	a := MCPServer{Port: 80, Command: "x", Workload: Workload{AllowOutbound: []string{"a.example.com"}}}

	same := MCPServer{Port: 80, Command: "x", Workload: Workload{AllowOutbound: []string{"a.example.com"}}}
	if a.Signature() != same.Signature() {
		t.Error("equal servers, different signatures")
	}

	for name, mod := range map[string]func(*MCPServer){
		"port":    func(m *MCPServer) { m.Port = 81 },
		"command": func(m *MCPServer) { m.Command = "y" },
		"allow":   func(m *MCPServer) { m.AllowOutbound = []string{"b.example.com"} },
		"image":   func(m *MCPServer) { m.Image.Ref = "img" },
	} {
		b := same
		mod(&b)

		if a.Signature() == b.Signature() {
			t.Errorf("%s changed, signature did not", name)
		}
	}
}
