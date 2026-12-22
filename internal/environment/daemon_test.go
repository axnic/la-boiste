package environment

import (
	"slices"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
)

// The daemon runs only the services that the configuration needs; the
// provisioning of the sandbox always runs.
func TestServices(t *testing.T) {
	withRegistry := &config.Spec{Name: "demo", Toolset: config.Toolset{Registries: map[string]config.Registry{"ghcr.io": {Username: "me"}}}}
	withMCP := &config.Spec{Name: "demo"}
	withMCP.Toolset.MCP.Servers = map[string]config.MCPServer{"git": {}}

	tests := []struct {
		name     string
		spec     *config.Spec
		expected []string
	}{
		{"plain sandbox", &config.Spec{Name: "demo"}, []string{"provision"}},
		{"registry", withRegistry, []string{"registry", "provision"}},
		{"mcp servers", withMCP, []string{"provision", "mcp"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, s := range services(state.Dir(t.TempDir()), tt.spec, nil) {
				got = append(got, s.Name())
			}

			if !slices.Equal(got, tt.expected) {
				t.Errorf("services = %q, want %q", got, tt.expected)
			}
		})
	}
}

// The daemon reads the frozen copy only: without it, it does not run.
func TestRunDaemonNeverStarted(t *testing.T) {
	if err := RunDaemon(state.Dir(t.TempDir()), nil); err == nil {
		t.Error("RunDaemon with no frozen copy: want an error")
	}
}
