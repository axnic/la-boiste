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

// The line shows the selection with no colour too, at a width that does not
// change, and the redraw goes back over the whole line.
func TestSelectorLine(t *testing.T) {
	t.Parallel()

	q := NewQuestion("go?", []string{Yes, No, "skip build"}, No)

	for sel, want := range []string{
		"go? [yes]  no   skip build ",
		"go?  yes  [no]  skip build ",
		"go?  yes   no  [skip build]",
	} {
		if got := q.line(false, sel); got != want {
			t.Errorf("line %d = %q, want %q", sel, got, want)
		}
	}

	if got, want := q.line(true, 1), "go?  yes  \x1b[7m[no]\x1b[0m  skip build "; got != want {
		t.Errorf("line = %q, want %q", got, want)
	}

	for n, want := range map[int]string{27: "\x1b[27D\x1b[J", 80: "\r\x1b[J", 200: "\x1b[2A\r\x1b[J"} {
		if got := erase(n, 80); got != want {
			t.Errorf("erase(%d) = %q, want %q", n, got, want)
		}
	}
}
