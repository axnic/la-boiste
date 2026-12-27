package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The prompt of the sandbox: the file that the image holds sets PS1 in an
// interactive bash, has no colour with NO_COLOR, and leaves a script alone.
func TestPrompt(t *testing.T) {
	t.Parallel()

	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}

	df, _, err := miseResult(t, `{"shell": "bash"}`)
	if err != nil {
		t.Fatal(err)
	}

	_, script, _ := strings.Cut(df, "/etc/la-boiste/prompt.bash\n")
	script, _, _ = strings.Cut(script, "\nLB_PROMPT\n")

	file := filepath.Join(t.TempDir(), "prompt.bash")
	if err := os.WriteFile(file, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}

	run := func(flags string, env ...string) string {
		cmd := exec.Command(bash, "--norc", "--noprofile", flags, `PS1=original; . "$1"; printf %s "$PS1"`, "x", file)

		cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "TERM=dumb"}, env...)

		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}

		return string(out)
	}

	if got := run("-ic"); !strings.Contains(got, `\u@\h`) || !strings.Contains(got, `\e[32m`) {
		t.Errorf("interactive: %q", got)
	}

	if got := run("-ic", "NO_COLOR=1"); got != `\u@\h \w \$ ` {
		t.Errorf("NO_COLOR: %q", got)
	}

	if got := run("-c"); got != "original" {
		t.Errorf("a script: PS1 is %q, want it unchanged", got)
	}
}
