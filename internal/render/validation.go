package render

import (
	"io"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/plan"
)

// Pending is one thing that the user must validate, as NeedsValidation lists
// it.
type Pending struct {
	ID   string          // the user gives it back with --allow-<id>
	Kind string          // "command", "change" or "build"
	What string          // the text that the user reads
	Host *config.HostMCP // a command of Host MCP servers: what the user must know
}

// Validation is what a command needs the user to validate, when there is no
// terminal to ask.
type Validation struct {
	Plan     plan.Plan   // the plan whose changes are shown
	Options  PlanOptions // how the plan is shown
	Items    []Pending
	Command  string // start, build or rebuild: the command to run again
	Deferred bool   // the builds are not listed yet: they come once the commands are validated
}

// NeedsValidation writes the message of a command that needs the validation
// of the user and has no terminal: the changes, one line per item with its ID,
// and the command line that validates them all. agent: the reader is an AI
// agent. It gets no line that validates them all: it must ask for each item.
func NeedsValidation(w io.Writer, p Pen, v Validation, agent bool) {
	var changes strings.Builder
	PlanText(&changes, v.Plan, p, v.Options)

	title := "Validation needed (no terminal): the user must validate these changes."
	if agent {
		title = "ASK THE USER, do not continue on your own (no terminal): these changes need the validation of the user."
	}

	writef(w, "%s\n\n%s\n", p.Warning(title), strings.TrimLeft(changes.String(), "\n"))

	if !agent {
		writeln(w, p.Dim("Give each id to "+v.Command+" with --allow-<id>:"))
	}

	flags := make([]string, 0, len(v.Items))
	env, advice := true, true

	for _, it := range v.Items {
		flag := "--allow-" + it.ID
		flags = append(flags, flag)

		if agent { // it gets no command line: the box shows the flag
			it.ID = flag
		}

		if it.Kind != "command" {
			WriteGrouped(w, p, Grouped{Title: it.Kind + " · " + it.What, Footer: p.Accent(it.ID)})
			writeln(w)

			continue
		}

		box := CommandBox{Lead: "command", Command: it.What, Host: it.Host, ID: it.ID, Env: env && it.Host != nil, Advice: advice && it.Host != nil && it.Host.Unsandboxed}
		env, advice = env && it.Host == nil, advice && !box.Advice
		WriteGrouped(w, p, CommandGrouped(p, box))
		writeln(w)
	}

	if !agent {
		writef(w, "%s %s\n", p.Bold("la-boiste "+v.Command), strings.Join(flags, " "))
	}

	if v.Deferred {
		writeln(w, "Images to build are listed in the next run, once these commands are validated (a build can depend on a command).")
	}

	if agent {
		AgentSteps(w, p, "Ask the user to run la-boiste "+v.Command+" in a terminal: it asks each question there.",
			"If the user wants you to run it, ask one question for each box above, complete with its warnings. Pass --allow-<id> only for the boxes that got a yes. A general \"ok\" validates nothing.")
	}
}

// AgentSteps tells an AI agent how to show the plan to the user, then what to
// ask. An agent reads the output of each command, but its guide only once.
func AgentSteps(w io.Writer, p Pen, ask ...string) {
	writeln(w, "\n"+p.Warning("AI agent: the user does not see this output. Do these steps now, in one message:"))

	for i, step := range append([]string{
		"Show the changes above in a \"diff\" code block, complete. A summary does not replace them.",
		"Show the diagram: the output of la-boiste plan --format mermaid in a \"mermaid\" code block if your chat draws it. If not, write la-boiste plan --format html to plan.html and open it for the user.",
	}, ask...) {
		writef(w, "  %d. %s\n", i+1, step)
	}
}
