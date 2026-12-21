package config

import (
	"os"
	"path/filepath"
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
