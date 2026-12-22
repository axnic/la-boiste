package config

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Commands lists every command of the configuration once, sorted: the env and
// the secrets of each MicroVM, the build secrets, the signing key and the
// registry passwords. It is the list that the user approves.
func TestCommands(t *testing.T) {
	t.Parallel()

	var s Spec

	err := json.Unmarshal([]byte(`{
		"sandbox": {
			"image": {
				"from": {"mise": {"git": {"name": "A", "email": "a@example.com", "sign": {"from": {"command": "sign-key"}}}}},
				"build": {"secrets": {"NPM": {"from": {"command": "npm-token"}}}}
			},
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

	want := []string{"env-a", "mcp-t", "npm-token", "secret-s", "sign-key"}
	if got := s.Commands(); !slices.Equal(got, want) {
		t.Errorf("Commands = %q, want %q", got, want)
	}

	if got := (&Spec{}).Commands(); len(got) != 0 {
		t.Errorf("Commands of an empty configuration = %q", got)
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
