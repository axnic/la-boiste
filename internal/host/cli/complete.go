package cli

import (
	"encoding/json"
	"os"
	"slices"

	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"

	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/registry"
	"github.com/axnic/boiste/internal/store"
)

// The completers read local files only: never Docker, never the network. Each one is evaluated when the shell asks, so
// a plain command pays nothing for them.

// completionPaths resolves the host's paths as the commands do.
func completionPaths() (store.Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return store.Paths{}, err
	}

	exe, err := os.Executable()
	if err != nil {
		return store.Paths{}, err
	}

	return store.ResolvePaths(store.OSEnv(), home, exe)
}

// mcpNames are the names of the entries of mcp.json, sorted.
func mcpNames() []string {
	paths, err := completionPaths()
	if err != nil {
		return nil
	}

	raw, err := os.ReadFile(paths.MCP)
	if err != nil {
		return nil
	}

	var doc struct {
		MCPServers map[string]json.RawMessage `json:"mcpServers"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return nil
	}

	names := make([]string, 0, len(doc.MCPServers))
	for name := range doc.MCPServers {
		names = append(names, name)
	}

	slices.Sort(names)

	return names
}

// registryHosts are the hosts of the declared registries, sorted and without repeats.
func registryHosts() []string {
	paths, err := completionPaths()
	if err != nil {
		return nil
	}

	cfg, err := registry.Load(i18n.Default(), paths.RegConfig)
	if err != nil {
		return nil
	}

	var hosts []string
	for _, r := range cfg.Registries {
		if !slices.Contains(hosts, r.Host) {
			hosts = append(hosts, r.Host)
		}
	}

	slices.Sort(hosts)

	return hosts
}

// attachCompletions gives the commands that take a name their completer: the MCP entries for `mcp remove`, the declared
// hosts for `registry remove`, `refresh` and `token`.
func attachCompletions(root *cobra.Command) {
	action := func(values func() []string) carapace.Action {
		return carapace.ActionCallback(func(carapace.Context) carapace.Action {
			return carapace.ActionValues(values()...)
		})
	}

	for _, path := range [][]string{{"mcp", "remove"}} {
		if c, _, err := root.Find(path); err == nil {
			carapace.Gen(c).PositionalCompletion(action(mcpNames))
		}
	}

	for _, path := range [][]string{{"registry", "remove"}, {"registry", "refresh"}, {"registry", "token"}} {
		if c, _, err := root.Find(path); err == nil {
			carapace.Gen(c).PositionalCompletion(action(registryHosts))
		}
	}
}
