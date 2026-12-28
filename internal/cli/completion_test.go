package cli

import (
	"strings"
	"testing"
)

// The shell completes the values of the flags, and folders for init.
func TestFlagCompletion(t *testing.T) {
	products := func(pkg string) []string {
		names, err := productChoices(pkg)
		if err != nil {
			t.Fatal(err)
		}

		return names
	}

	values := func(v ...string) string { return strings.Join(v, "\n") + "\n:4\n" } // 4: no files

	for _, c := range []struct {
		args string // the last word is empty: the one to complete
		want string
	}{
		{"init --agent ", values(products("agentic")...)},
		{"init --lang ", values(products("lang")...)},
		{"init --git-provider ", values(products("scm")...)},
		{"init --name ", ":4\n"},
		{"init ", ":16\n"}, // 16: folders only
		{"list --format ", values("human", "json")},
		{"status --format ", values("human", "json")},
		{"plan --format ", values("human", "mermaid", "html")},
		{"volume ls --format ", values("human", "json")},
		{"image ls --format ", values("human", "json")},
		{"--color ", values("auto", "always", "never")},
		{"list --color ", values("auto", "always", "never")},
	} {
		t.Run(c.args, func(t *testing.T) {
			if code, out, errOut := runIn(t, append([]string{"__complete"}, strings.Split(c.args, " ")...)...); code != 0 || out != c.want {
				t.Errorf("exit code %d, got %q, want %q\n%s", code, out, c.want, errOut)
			}
		})
	}
}
