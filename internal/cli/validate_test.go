package cli

import (
	"bufio"
	"bytes"
	"strings"
	"testing"

	"la-boiste/internal/approval"
	"la-boiste/internal/render"
)

// Only "y" or "yes", in any case, is a yes; no answer is a no.
func TestConfirmed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, answer string
		want         bool
	}{
		{"y", "y\n", true},
		{"yes in capitals", "YES\n", true},
		{"spaces around", "  y  \n", true},
		{"no", "n\n", false},
		{"other word", "sure\n", false},
		{"empty line", "\n", false},
		{"no answer", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer
			if got := confirmed(bufio.NewReader(strings.NewReader(tt.answer)), &out, "go? "); got != tt.want || out.String() != "go? " {
				t.Errorf("confirmed(%q) = %v, prompt %q; want %v", tt.answer, got, out.String(), tt.want)
			}
		})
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer

			a := newApp(strings.NewReader(tt.answers), &out, &out)

			err := a.ask(nil, render.New(&out, &out, "never"), true, cmds)
			if (err != nil) != tt.cancelled || strings.Count(out.String(), "[y/N]") != tt.prompts {
				t.Errorf("ask = %v, output:\n%s", err, out.String())
			}

			if !strings.Contains(out.String(), "2 command(s) run on the Host") || !strings.Contains(out.String(), "[1/2] echo a") {
				t.Errorf("output:\n%s", out.String())
			}
		})
	}
}

// With no terminal, a removal is refused and tells to add -y.
func TestConfirmRemovalNoTerminal(t *testing.T) {
	t.Parallel()

	a := newApp(strings.NewReader("y\n"), &bytes.Buffer{}, &bytes.Buffer{})

	err := confirmRemoval(a, a.ui(), []string{"a", "b"}, func(s string) string { return s })
	if err == nil || !strings.Contains(err.Error(), "this would remove a, b") {
		t.Errorf("confirmRemoval = %v, want a refusal", err)
	}
}
