package render

import (
	"io"
	"maps"
	"slices"
	"strings"

	"la-boiste/internal/config"
)

// Tree draws what the sandbox of a new environment can reach and keep, as
// text: a chat in a terminal does not draw a Mermaid diagram.
func Tree(w io.Writer, s *config.Spec) {
	type branch struct {
		title  string
		leaves []string
	}

	hosts := s.Allow()
	slices.Sort(hosts)

	keeps := branch{title: "keeps after a rebuild"}
	for _, path := range slices.Sorted(maps.Keys(s.Sandbox.Mounts)) {
		keeps.leaves = append(keeps.leaves, path+"  (volume "+s.Sandbox.Mounts[path].Name+")")
	}

	secrets := branch{title: "secrets, never readable in the sandbox"}
	for _, name := range slices.Sorted(maps.Keys(s.Sandbox.Secrets)) {
		secrets.leaves = append(secrets.leaves, name+"  -> "+strings.Join(s.Sandbox.Secrets[name].SendTo, ", ")+" only")
	}

	reach := branch{"can reach, all the other hosts are denied", slices.Compact(hosts)}
	if slices.Contains(s.Profiles(), "public") {
		reach = branch{"CAN REACH EVERY SERVER OF THE INTERNET, and send data to it", nil}
	}

	branches := []branch{reach, keeps}
	if len(secrets.leaves) > 0 {
		branches = append(branches, secrets)
	}

	if servers := serverLeaves(s); len(servers) > 0 {
		branches = append(branches, branch{"MCP servers", servers})
	}

	writef(w, "sandbox %s  (%d CPUs, %s of memory)\n", s.Name, s.Sandbox.Resources.CPUs, s.Sandbox.Resources.Memory)

	for i, b := range branches {
		mark, indent := "├─ ", "│  "
		if i == len(branches)-1 {
			mark, indent = "└─ ", "   "
		}

		writeln(w, mark+b.title)

		for j, leaf := range b.leaves {
			end := "├─ "
			if j == len(b.leaves)-1 {
				end = "└─ "
			}

			writeln(w, indent+end+leaf)
		}
	}
}

// serverLeaves are the MCP servers, with what each one reaches.
func serverLeaves(s *config.Spec) []string {
	var leaves []string

	for _, name := range slices.Sorted(maps.Keys(s.Toolset.MCP.Servers)) {
		server := s.Toolset.MCP.Servers[name]

		if server.Image.Ref == "" && server.Image.Dockerfile == nil {
			limit := "with a sandbox tool"
			if config.SandboxSuggestion(server.Command) != "" {
				limit = "WITH NO LIMIT: your files, your sessions, your network"
			}

			leaves = append(leaves, name+"  on this computer, "+limit)

			continue
		}

		reach := "no network"
		if hosts := s.AllowMCP(name); len(hosts) > 0 {
			reach = "-> " + strings.Join(hosts, ", ")
		}

		leaves = append(leaves, name+"  in its own MicroVM "+reach)
	}

	return leaves
}
