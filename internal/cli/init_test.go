package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"la-boiste/internal/config/scaffold"
)

// init writes a file that check accepts, and never replaces one.
func TestInit(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	if err := os.WriteFile(os.Getenv("GIT_CONFIG_GLOBAL"), []byte("[user]\nname = Zoé\nemail = z@example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(t.TempDir(), "My Site")
	file := filepath.Join(dir, "Boistefile.cue")

	code, out, errOut := runIn(t, "init", dir)
	if code != 0 || !strings.Contains(out, "name   my-site") || !strings.Contains(out, "Zoé <z@example.com>") {
		t.Fatalf("exit code %d\n%s%s", code, out, errOut)
	}

	if code, out, errOut := runIn(t, "check", "-c", file); code != 0 || !strings.Contains(out, "my-site is ready") {
		t.Errorf("check: exit code %d\n%s%s", code, out, errOut)
	}

	before, _ := os.ReadFile(file)

	if code, _, errOut := runIn(t, "init", dir, "--agent", "codex"); code != 1 || !strings.Contains(errOut, "exists in this folder already") {
		t.Errorf("second init: exit code %d\n%s", code, errOut)
	}

	if after, _ := os.ReadFile(file); string(after) != string(before) {
		t.Error("init replaced the file")
	}

	for _, args := range [][]string{{"init", "--name", "A b"}, {"init", "--agent", "goose"}, {"init", "-c", "x.cue"}} {
		if code, _, errOut := runIn(t, args...); code != 2 {
			t.Errorf("%v: exit code %d\n%s", args, code, errOut)
		}
	}
}

// The shell completes the values of the flags, and folders for the argument.
func TestInitCompletion(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--agent", ""}, strings.Join(scaffold.Agents, "\n") + "\n:4\n"}, // 4: no files
		{[]string{"--forge", ""}, strings.Join(scaffold.Forges, "\n") + "\n:4\n"},
		{[]string{"--name", ""}, ":4\n"},
		{[]string{""}, ":16\n"}, // 16: folders only
	} {
		if code, out, errOut := runIn(t, append([]string{"__complete", "init"}, c.args...)...); code != 0 || out != c.want {
			t.Errorf("%v: exit code %d, got %q, want %q\n%s", c.args, code, out, c.want, errOut)
		}
	}
}
