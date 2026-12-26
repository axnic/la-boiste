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

// nonoRun starts a program in nono, with the folder of the configuration.
const nonoRun = "nono run --silent --allow-cwd -- "

// sandboxed tells how nono can wrap the command of a Host MCP server: shell
// is true when it needs a shell inside the sandbox, and ok is false when the
// command starts a known sandbox tool already.
func sandboxed(command string) (shell, ok bool) {
	words := strings.Fields(command)

	assigned := false
	for len(words) > 0 && strings.Contains(words[0], "=") { // VAR=value before the program
		words, assigned = words[1:], true
	}

	if len(words) > 0 && slices.Contains(sandboxTools, filepath.Base(words[0])) {
		return false, false
	}

	// nono runs one program: a shell line needs a shell inside the sandbox.
	return assigned || strings.ContainsAny(command, ";&|<>()$`\n"), true
}

// SandboxSuggestion is "" when the command of a Host MCP server starts with a
// known sandbox tool. Else it is the same command inside nono, as a start: the
// server can need more folders.
func SandboxSuggestion(command string) string {
	shell, ok := sandboxed(command)
	if !ok {
		return ""
	}

	if shell {
		command = "sh -c " + sh.Quote(command)
	}

	return nonoRun + command
}

// SandboxHint is SandboxSuggestion for a view that shows the command next to
// it: the word <command> stands for the command.
func SandboxHint(command string) string {
	shell, ok := sandboxed(command)

	switch {
	case !ok:
		return ""
	case shell:
		return nonoRun + "sh -c '<command>'"
	}

	return nonoRun + "<command>"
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

// HostMCP is what the user must know before approving the command of Host MCP
// servers.
type HostMCP struct {
	Servers     []string // the servers that run this command, by name
	Unsandboxed bool     // the command does not start a known sandbox: see SandboxHint
}

// HostMCP gives the Host MCP servers that run command, or nil for another
// command.
func (s *Spec) HostMCP(command string) *HostMCP {
	var names []string

	for _, n := range s.HostServers() {
		if s.Toolset.MCP.Servers[n].Command == command {
			names = append(names, n)
		}
	}

	if names == nil {
		return nil
	}

	return &HostMCP{Servers: names, Unsandboxed: SandboxSuggestion(command) != ""}
}
