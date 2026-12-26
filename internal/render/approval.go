package render

import (
	"strings"

	"la-boiste/internal/config"
)

// CommandBox is the approval of one command of the configuration: a Grouped
// box with the command, and what the user must know about a Host MCP server.
type CommandBox struct {
	Lead    string          // what comes first in the title: "2/5" in a terminal, "command" with no terminal
	Command string          // the exact string that runs, with /bin/sh -c
	Host    *config.HostMCP // the Host MCP servers that run it; nil for another command
	ID      string          // with no terminal: the ID that the user gives back; "" in a terminal
	Env     bool            // the notes that hold for every Host command: the network and the environment
	Advice  bool            // how to add a sandbox: it is the same for every command, so it comes once
}

// CommandGrouped builds the box of a command. In a terminal (no ID), the
// footer is the question and the caller reads the answer.
func CommandGrouped(p Pen, c CommandBox) Grouped {
	g := Grouped{Title: c.Lead}

	for i, line := range strings.Split(c.Command, "\n") {
		if i == 0 {
			g.Body = append(g.Body, p.Dim("$")+" "+line)
		} else {
			g.Body = append(g.Body, p.Dim("    "+line))
		}
	}

	if c.Host != nil {
		g.Title += " · MCP " + strings.Join(c.Host.Servers, ", ")

		g.Body = append(g.Body, hostNotes(p, c)...)
	}

	if c.Host != nil && c.Host.Unsandboxed {
		g.Tone, g.Detail = ToneWarning, "unsandboxed"
	}

	if c.ID != "" {
		g.Footer = p.Accent(c.ID)

		return g
	}

	g.Footer, g.Ask = p.Bold("Approve? [y/N]")+" ", true

	return g
}

// hostNotes are the lines about a Host MCP server: it runs with the rights of
// the user and no sandbox, and how to add one.
func hostNotes(p Pen, c CommandBox) []string {
	var out []string

	if c.Host.Unsandboxed {
		out = append(out, "",
			p.Warning("⚠ Unsandboxed:")+" your rights, sees Host files, not sandbox code",
			p.Command("→ With nono:")+" "+config.SandboxHint(c.Command))

		if c.Advice {
			out = append(out, p.Dim("  (add needed --allow / --profile, and test)"))
		}
	}

	if c.Env {
		out = append(out, p.Dim("Not filtered: network · Env from: terminal of `la-boiste start`, not the agent shell"))
	}

	return out
}
