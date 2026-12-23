package config

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Commands lists every command of the configuration once, sorted: the env and
// the secrets of each MicroVM, the build secrets, the SSH agent key, the values of the files and the
// registry passwords. It is the list that the user approves.
func TestCommands(t *testing.T) {
	t.Parallel()

	var s Spec

	err := json.Unmarshal([]byte(`{
		"sandbox": {
			"image": {
				"from": {"dockerfile": {"inline": "FROM scratch"}},
				"build": {"secrets": {"NPM": {"from": {"command": "npm-token"}}}}
			},
			"sshAgent": {"key": {"from": {"command": "sign-key"}}},
			"files": {"/etc/gitconfig": {"content": "{{key}}", "values": {"key": {"from": {"command": "file-key"}}, "lit": "x"}}},
			"env": {"A": {"from": {"command": "env-a"}}, "B": {"from": {"env": "B"}}, "C": "literal"},
			"secrets": {"S": {"from": {"command": "secret-s"}}}
		},
		"toolset": {
			"registries": {"ghcr.io": {"password": {"from": {"command": "env-a"}}}},
			"mcp": {"servers": {"git": {"image": {"from": "alpine"}, "env": {"T": {"from": {"command": "mcp-t"}}}}}}
		}
	}`), &s)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"env-a", "file-key", "mcp-t", "npm-token", "secret-s", "sign-key"}
	if got := s.Commands(); !slices.Equal(got, want) {
		t.Errorf("Commands = %q, want %q", got, want)
	}

	if got := (&Spec{}).Commands(); len(got) != 0 {
		t.Errorf("Commands of an empty configuration = %q", got)
	}
}

// Sources yields each source with its place: the machines in order (env,
// secrets, build secrets, ssh agent, files), then the registries.
func TestSources(t *testing.T) {
	t.Parallel()

	var s Spec

	err := json.Unmarshal([]byte(`{
		"sandbox": {
			"image": {
				"from": {"dockerfile": {"inline": "FROM scratch"}},
				"build": {"secrets": {"NPM": {"from": {"command": "npm-token"}}}}
			},
			"sshAgent": {"key": {"from": {"file": "~/.ssh/k"}}},
			"files": {"/etc/gitconfig": {"content": "{{key}}", "values": {"key": {"from": {"command": "file-key"}}, "lit": "x"}}},
			"env": {"B": {"from": {"env": "B"}}, "A": {"from": {"command": "env-a"}}, "C": "literal"},
			"secrets": {"S": {"from": {"command": "secret-s"}}}
		},
		"toolset": {
			"registries": {"ghcr.io": {"password": {"from": {"env": "PW"}}}},
			"mcp": {"servers": {"git": {"image": {"from": "alpine"}, "secrets": {"T": {"from": {"file": "t"}}}}}}
		}
	}`), &s)
	if err != nil {
		t.Fatal(err)
	}

	want := []struct {
		place string
		from  Source
	}{
		{`sandbox env "A"`, Source{Command: "env-a"}},
		{`sandbox env "B"`, Source{Env: "B"}},
		{`sandbox secrets "S"`, Source{Command: "secret-s"}},
		{`sandbox build secrets "NPM"`, Source{Command: "npm-token"}},
		{`sandbox ssh agent`, Source{File: "~/.ssh/k"}},
		{`sandbox files "/etc/gitconfig#key"`, Source{Command: "file-key"}},
		{`mcp git secrets "T"`, Source{File: "t"}},
		{`registries "ghcr.io" password`, Source{Env: "PW"}},
	}

	var got []HostSource
	for h := range s.Sources() {
		got = append(got, h)
	}

	if len(got) != len(want) {
		t.Fatalf("Sources = %v, want %d sources", got, len(want))
	}

	for i, w := range want {
		if got[i].String() != w.place || got[i].From != w.from {
			t.Errorf("source %d = %s %+v, want %s %+v", i, got[i], got[i].From, w.place, w.from)
		}
	}

	for range s.Sources() {
		break // a stop must not panic
	}
}

func TestMachineNames(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, label, image string
	}{
		{"", "sandbox", "sandbox"},
		{"git", "mcp git", "mcp-git"},
	} {
		m := Machine{Name: tt.name}
		if m.Label() != tt.label || m.ImageName() != tt.image {
			t.Errorf("Machine %q: Label = %q, ImageName = %q, want %q, %q", tt.name, m.Label(), m.ImageName(), tt.label, tt.image)
		}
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
