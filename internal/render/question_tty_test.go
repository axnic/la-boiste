package render

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

// The bytes of a terminal become keys, and the keys move the selection from the
// default to the answer.
func TestSelectorKeys(t *testing.T) {
	t.Parallel()

	skip := NewQuestion("go?", []string{Yes, No, "skip build"}, "skip build")

	for typed, want := range map[string]string{
		"\r": "skip build", "\n": "skip build", "y": Yes, "Y": Yes, "n": No, "s": "skip build",
		"\x1b[D\r": No, "\x1bOD\x1bOD\r": Yes, "\x1b[C\r": Yes, "h\r": No, "l\r": Yes, "\t\r": Yes, "\x1b[Z\r": No,
		"x\x1b[A\x1b[3~\x1bx\r": "skip build", // keys that do nothing
		"\x03":                  No, "\x04": No, "\x1b": No,
	} {
		in := bufio.NewReader(strings.NewReader(typed))
		_, _ = in.Peek(1) // a terminal gives a sequence in one read

		sel, chosen := 2, false
		for !chosen {
			key, err := readKey(in)
			if err != nil {
				t.Fatalf("%q: %v", typed, err)
			}

			sel, chosen = skip.press(sel, key)
		}

		if skip.choices[sel] != want {
			t.Errorf("%q = %q, want %q", typed, skip.choices[sel], want)
		}

		if rest, _ := io.ReadAll(in); len(rest) != 0 {
			t.Errorf("%q: not read: %q", typed, rest)
		}
	}
}

// The exact bytes of each state, as a terminal gets them.
func TestSelectorLine(t *testing.T) {
	t.Parallel()

	const hint = "  \x1b[2m←/→ Enter\x1b[0m"

	skip := NewQuestion("go?", []string{Yes, No, "skip build"}, "skip build")
	remove := Confirmation("Remove a?")

	for _, tt := range []struct {
		q                     Question
		sel                   int
		colour, plain, answer string
	}{
		{
			skip, 0,
			"\x1b[1mgo?\x1b[0m  \x1b[1;30;46m yes \x1b[0m \x1b[2m no \x1b[0m \x1b[2m skip build \x1b[0m" + hint,
			"go?  [yes]  no  skip build  ←/→ Enter",
			"\x1b[1mgo?\x1b[0m  \x1b[32m✔ yes\x1b[0m",
		},
		{
			skip, 1,
			"\x1b[1mgo?\x1b[0m  \x1b[2m yes \x1b[0m \x1b[1;30;41m no \x1b[0m \x1b[2m skip build \x1b[0m" + hint,
			"go?  yes  [no]  skip build  ←/→ Enter",
			"\x1b[1mgo?\x1b[0m  \x1b[31m✖ no\x1b[0m",
		},
		{
			skip, 2,
			"\x1b[1mgo?\x1b[0m  \x1b[2m yes \x1b[0m \x1b[2m no \x1b[0m \x1b[1;30;43m skip build \x1b[0m" + hint,
			"go?  yes  no  [skip build]  ←/→ Enter",
			"\x1b[1mgo?\x1b[0m  \x1b[33m➜ skip build\x1b[0m",
		},
		{
			remove, 0,
			"\x1b[1mRemove a?\x1b[0m  \x1b[1;30;41m yes \x1b[0m \x1b[2m no \x1b[0m" + hint,
			"Remove a?  [yes]  no  ←/→ Enter",
			"\x1b[1mRemove a?\x1b[0m  \x1b[32m✔ yes\x1b[0m",
		},
		{
			remove, 1,
			"\x1b[1mRemove a?\x1b[0m  \x1b[2m yes \x1b[0m \x1b[1;30;41m no \x1b[0m" + hint,
			"Remove a?  yes  [no]  ←/→ Enter",
			"\x1b[1mRemove a?\x1b[0m  \x1b[31m✖ no\x1b[0m",
		},
	} {
		if got := tt.q.line(true, tt.sel); got != tt.colour {
			t.Errorf("line %d = %q, want %q", tt.sel, got, tt.colour)
		}

		if got := tt.q.line(false, tt.sel); got != tt.plain {
			t.Errorf("plain line %d = %q, want %q", tt.sel, got, tt.plain)
		}

		if got := tt.q.answered(true, tt.sel); got != tt.answer {
			t.Errorf("answered %d = %q, want %q", tt.sel, got, tt.answer)
		}
	}

	for n, want := range map[int]string{27: "\x1b[27D\x1b[J", 80: "\r\x1b[J", 200: "\x1b[2A\r\x1b[J"} {
		if got := erase(n, 80); got != want {
			t.Errorf("erase(%d) = %q, want %q", n, got, want)
		}
	}
}
