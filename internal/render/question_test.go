package render

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

// The choice in capitals is the one of Enter; the end of the input is no choice.
func TestQuestion(t *testing.T) {
	t.Parallel()

	skip := "skip build"
	three := []string{Yes, No, skip}

	for _, tt := range []struct {
		q       Question
		shown   string
		answers map[string]string
	}{
		{Confirmation("go?"), "go? [y/N]", map[string]string{
			"y\n": Yes, "YES\n": Yes, "  y  \n": Yes, "y": Yes, "n\n": No, "\n": No, "": "", "sure\n": "", "s\n": "",
		}},
		{NewQuestion("go?", three, skip), "go? [y/n/(S)kip build]", map[string]string{
			"y\n": Yes, "n\n": No, "S\n": skip, "skip\n": skip, "skip build\n": skip, "\n": skip, "": "", "sk\n": "",
		}},
		{NewQuestion("go?", three, Yes), "go? [Y/n/(s)kip build]", map[string]string{"\n": Yes}},
	} {
		if got := tt.q.String(); got != tt.shown {
			t.Errorf("String = %q, want %q", got, tt.shown)
		}

		for in, want := range tt.answers {
			if got := tt.q.Ask(bufio.NewReader(strings.NewReader(in)), io.Discard); got != want {
				t.Errorf("%s: answer %q = %q, want %q", tt.shown, in, got, want)
			}
		}
	}
}

// A question that cannot work is an error of the code.
func TestNewQuestionPanics(t *testing.T) {
	t.Parallel()

	for name, choices := range map[string][]string{"default not a choice": {Yes}, "same letter": {No, "never"}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()

			NewQuestion("go?", choices, No)
		}()
	}
}
