package config

import (
	"reflect"
	"testing"
)

func TestSandboxSuggestion(t *testing.T) {
	for command, want := range map[string]string{
		"npx -y srv":                   "nono run --silent --allow-cwd -- npx -y srv",
		"cd a && uvx srv":              "nono run --silent --allow-cwd -- sh -c 'cd a && uvx srv'",
		"nono run -- npx srv":          "",
		"/usr/bin/sandbox-exec -f p x": "",
		"docker run -i img":            "",
		"A=1 npx srv":                  "nono run --silent --allow-cwd -- sh -c 'A=1 npx srv'",
		"A=1 nono run -- npx srv":      "",
	} {
		if got := SandboxSuggestion(command); got != want {
			t.Errorf("%q: %q, want %q", command, got, want)
		}
	}
}

func TestSandboxHint(t *testing.T) {
	for command, want := range map[string]string{
		"npx -y srv":      "nono run --silent --allow-cwd -- <command>",
		"cd a && uvx srv": "nono run --silent --allow-cwd -- sh -c '<command>'",
		"sh -c foo":       "nono run --silent --allow-cwd -- <command>",
		"nono run -- x":   "",
	} {
		if got := SandboxHint(command); got != want {
			t.Errorf("%q: %q, want %q", command, got, want)
		}
	}
}

func TestHostMCP(t *testing.T) {
	s := &Spec{}
	s.Toolset.MCP.Servers = map[string]MCPServer{
		"m": {Command: "npx srv"}, "n": {Command: "npx srv"}, "safe": {Command: "nono run -- x"}, "vm": {Image: Image{Ref: "i"}, Command: "y"},
	}

	if h := s.HostMCP("y"); h != nil {
		t.Errorf("a command of a MicroVM has no note: %+v", h)
	}

	if h := s.HostMCP("npx srv"); !reflect.DeepEqual(h, &HostMCP{Servers: []string{"m", "n"}, Unsandboxed: true}) {
		t.Errorf("got %+v", h)
	}

	if h := s.HostMCP("nono run -- x"); h == nil || h.Unsandboxed {
		t.Errorf("a command in nono is sandboxed: %+v", h)
	}
}
