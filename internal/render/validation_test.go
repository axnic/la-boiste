package render

import (
	"bytes"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/plan"
)

// The message shows the changes, one ID per thing and the command to run; for
// an agent it says to ask the user.
func TestNeedsValidation(t *testing.T) {
	sandbox := plan.Owner{Type: plan.ResourceSandbox}
	v := Validation{
		Plan: plan.Plan{Name: "x", Entries: []plan.Entry{{
			Owner: sandbox, Section: plan.SectionNetwork, Attr: "allow_outbound", Shape: plan.ShapeList, Key: "a.com:443", Mark: plan.Added,
		}}},
		Items: []Pending{
			{Kind: "command", What: "fnox get X", ID: "aaaaaaaaaaaaaaaa"},
			{Kind: "command", What: "tsh mcp connect k", ID: "cccccccccccccccc", Host: &config.HostMCP{Servers: []string{"k"}, Unsandboxed: true}},
			{Kind: "build", What: "sandbox (not built yet)", ID: "bbbbbbbbbbbbbbbb"},
		},
		Command:  "start",
		Deferred: true,
	}

	for _, agent := range []bool{false, true} {
		var out bytes.Buffer
		NeedsValidation(&out, Pen(false), v, agent)

		flag := ""
		if agent {
			flag = "--allow-"
		}

		s := out.String()
		for _, want := range []string{
			`+ "a.com:443"`,
			"┌ command\n│   $ fnox get X\n└─ " + flag + "aaaaaaaaaaaaaaaa\n",
			"┌ command · MCP k · unsandboxed\n│   $ tsh mcp connect k\n│\n│   ⚠ Unsandboxed: your rights, sees Host files, not sandbox code\n│   → With nono: nono run --silent --allow-cwd -- <command>\n│     (add needed --allow / --profile, and test)\n│   Not filtered: network · Env from: terminal of `la-boiste start`, not the agent shell\n└─ " + flag + "cccccccccccccccc\n",
			"┌ build · sandbox (not built yet)\n└─ " + flag + "bbbbbbbbbbbbbbbb\n",
			"next run, once these commands are validated",
		} {
			if !strings.Contains(s, want) {
				t.Errorf("agent=%v: missing %q in:\n%s", agent, want, s)
			}
		}

		if got := strings.Contains(s, "└─ --allow-aaaaaaaaaaaaaaaa\n"); got != agent {
			t.Errorf("agent=%v: the box shows the flag: %v", agent, got)
		}

		// An agent gets no line that validates everything, and the way to show the changes.
		all := strings.Contains(s, "la-boiste start --allow-aaaaaaaaaaaaaaaa --allow-cccccccccccccccc --allow-bbbbbbbbbbbbbbbb\n")
		if steps := strings.Contains(s, "plan --format mermaid"); all == agent || steps != agent {
			t.Errorf("agent=%v: line with all the IDs %v, steps %v:\n%s", agent, all, steps, s)
		}

		if agent != strings.HasPrefix(s, "ASK THE USER") || strings.HasPrefix(s, "\n\n") {
			t.Errorf("agent=%v: title:\n%s", agent, s)
		}
	}
}
