package cli

import (
	"bufio"
	"bytes"
	"strings"
	"testing"

	"la-boiste/internal/approval"
	"la-boiste/internal/config"
	"la-boiste/internal/render"
)

// "s" and Enter skip the builds, only where the question offers it. The end of the
// input is a no.
func TestValidatedSkip(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		answer         string
		offered        bool
		skip, accepted bool
	}{
		{"S\n", true, true, true},
		{"skip\n", true, true, true},
		{"y\n", true, false, true},
		{"\n", true, true, true},
		{"", true, false, false},
		{"n\n", true, false, false},
		{"\n", false, false, false},
		{"s\n", false, false, false},
		{"yse\ny\n", false, false, true},
		{"yse\n", true, false, false},
	} {
		var skip bool

		to := &skip
		if !tt.offered {
			to = nil
		}

		var out strings.Builder

		if err := validated(bufio.NewReader(strings.NewReader(tt.answer)), &out, "", to); (err == nil) != tt.accepted || skip != tt.skip {
			t.Errorf("%q, offered %v: %v, skip %v", tt.answer, tt.offered, err, skip)
		}

		if help := strings.Contains(out.String(), "  Enter  apply the changes, keep the current images (s)\n"); help != tt.offered {
			t.Errorf("%q, offered %v: output %q", tt.answer, tt.offered, out.String())
		}
	}
}

// ask asks for each command in turn; the first "no" cancels the run.
func TestAskCommands(t *testing.T) {
	t.Parallel()

	cmds := []approval.Item{{Kind: approval.KindCommand, What: "echo a"}, {Kind: approval.KindCommand, What: "echo b"}}

	tests := []struct {
		name, answers string
		prompts       int
		cancelled     bool
	}{
		{"both approved", "y\ny\n", 2, false},
		{"second refused", "y\nn\n", 2, true},
		{"first refused", "n\n", 1, true},
		{"typo, then approved", "y\nyse\ny\n", 3, false},
		{"typo, then end of input", "yse\n", 2, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer

			a := newApp(strings.NewReader(tt.answers), &out, &out)

			err := a.ask(nil, render.New(&out, &out, "never"), true, nil, 0, cmds)
			if (err != nil) != tt.cancelled || strings.Count(out.String(), "[y/N]") != tt.prompts {
				t.Errorf("ask = %v, output:\n%s", err, out.String())
			}

			if !strings.Contains(out.String(), "2 command(s) run on the Host") || !strings.Contains(out.String(), "┌ 1/2\n│  $ echo a\n└─ Approve? [y/N] ") {
				t.Errorf("output:\n%s", out.String())
			}
		})
	}
}

// With no terminal, a removal is refused and tells to add -y.
func TestConfirmRemovalNoTerminal(t *testing.T) {
	t.Parallel()

	a := newApp(strings.NewReader("y\n"), &bytes.Buffer{}, &bytes.Buffer{})

	err := confirmRemoval(a, a.ui(), "a, b")
	if err == nil || !strings.Contains(err.Error(), "this would remove a, b") {
		t.Errorf("confirmRemoval = %v, want a refusal", err)
	}
}

// The commands that are approved already are counted before the questions.
func TestAskCommandsAlreadyApproved(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	a := newApp(strings.NewReader("y\n"), &out, &out)
	cmds := []approval.Item{{Kind: approval.KindCommand, What: "echo b"}}

	if err := a.ask(nil, render.New(&out, &out, "never"), true, nil, 2, cmds); err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(out.String(), "✔ 2 command(s) already approved for this sandbox\n") {
		t.Errorf("output:\n%s", out.String())
	}
}

// A Host MCP server that no known sandbox wraps gets the warning, and the
// notes that hold for every command come once.
func TestAskHostMCP(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	a := newApp(strings.NewReader("y\ny\n"), &out, &out)
	host := func(name string) *config.HostMCP { return &config.HostMCP{Servers: []string{name}, Unsandboxed: true} }
	items := []approval.Item{
		{Kind: approval.KindCommand, What: "tsh mcp connect a", Host: host("a")},
		{Kind: approval.KindCommand, What: "tsh mcp connect b", Host: host("b")},
	}

	if err := a.ask(nil, render.New(&out, &out, "never"), true, nil, 0, items); err != nil {
		t.Fatal(err)
	}

	expected := `Need some approval (2 command(s) run on the Host, sh -c)

┌ 1/2 · MCP a · unsandboxed
│  $ tsh mcp connect a
│
│  ⚠ Unsandboxed: your rights, sees Host files, not sandbox code
│  → With nono: nono run --silent --allow-cwd -- <command>
│    (add needed --allow / --profile, and test)
│  Not filtered: network · Env from: terminal of ` + "`la-boiste start`" + `, not the agent shell
└─ Approve? [y/N] 
┌ 2/2 · MCP b · unsandboxed
│  $ tsh mcp connect b
│
│  ⚠ Unsandboxed: your rights, sees Host files, not sandbox code
│  → With nono: nono run --silent --allow-cwd -- <command>
└─ Approve? [y/N] 
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}
