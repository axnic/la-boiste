package config

import (
	"strings"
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

func TestHostMCPNotes(t *testing.T) {
	s := &Spec{}
	s.Toolset.MCP.Servers = map[string]MCPServer{"m": {Command: "npx srv"}, "vm": {Image: Image{Ref: "i"}, Command: "x"}}

	if n := s.HostMCPNotes("x"); n != nil {
		t.Errorf("a command of a MicroVM has no note: %q", n)
	}

	got := strings.Join(s.HostMCPNotes("npx srv"), "\n")
	if !strings.Contains(got, "MCP server m:") || !strings.Contains(got, "WARNING: no known sandbox") {
		t.Errorf("notes = %q", got)
	}
}
