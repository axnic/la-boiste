package config

import (
	"path/filepath"
	"slices"
	"strings"

	"la-boiste/internal/sh"
)

// sandboxTools are the commands that run another one in a sandbox. la boiste
// does not judge how strict the sandbox is.
var sandboxTools = []string{"nono", "sandbox-exec", "docker", "podman"}

// SandboxSuggestion is "" when the command of a Host MCP server starts with a
// known sandbox tool. Else it is the same command inside nono, as a start: the
// server can need more folders.
func SandboxSuggestion(command string) string {
	words := strings.Fields(command)

	assigned := false
	for len(words) > 0 && strings.Contains(words[0], "=") { // VAR=value before the program
		words, assigned = words[1:], true
	}

	if len(words) > 0 && slices.Contains(sandboxTools, filepath.Base(words[0])) {
		return ""
	}

	// nono runs one program: a shell line needs a shell inside the sandbox.
	if assigned || strings.ContainsAny(command, ";&|<>()$`\n") {
		command = "sh -c " + sh.Quote(command)
	}

	return "nono run --silent --allow-cwd -- " + command
}

const noSandbox = "no known sandbox."

// SandboxWarning is the warning of plan and check for the Host server name; ""
// when its command starts a known sandbox.
func SandboxWarning(name, command string) string {
	hint := SandboxSuggestion(command)
	if hint == "" {
		return ""
	}

	return "mcp " + name + " runs on the Host with " + noSandbox + " With nono: " + hint
}

// HostMCPNotes is what the user must know before approving command, when it is
// the command of Host MCP servers; nil for another command.
func (s *Spec) HostMCPNotes(command string) []string {
	var names []string

	for _, n := range s.HostServers() {
		if s.Toolset.MCP.Servers[n].Command == command {
			names = append(names, n)
		}
	}

	if names == nil {
		return nil
	}

	notes := []string{
		"MCP server " + strings.Join(names, ", ") + ": runs on this Host with your rights.",
		"It sees the files of the Host, not the code of the sandbox.",
		"la boiste does not filter its network.",
		"Its environment is the one of the terminal of `la-boiste start`, not the one of the shell of the agent.",
	}

	if hint := SandboxSuggestion(command); hint != "" {
		notes = append(notes, "WARNING: "+noSandbox+" With nono: "+hint,
			"(add the --allow or --profile that the server needs, and test it)")
	}

	return notes
}
