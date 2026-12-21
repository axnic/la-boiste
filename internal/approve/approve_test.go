package approve

import (
	"os"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/state"
)

func dir(t *testing.T) state.Dir {
	d := state.Dir(t.TempDir())
	return d
}

func TestID(t *testing.T) {
	a := ID("command", "echo a")
	if len(a) != 16 || a != ID("command", "echo a") {
		t.Errorf("id %q: 16 hex digits, and the same each time", a)
	}
	for _, other := range []string{ID("command", "echo a "), ID("build", "echo a"), ID("command", "echo", "a")} {
		if other == a {
			t.Error("another thing has the same id")
		}
	}
}

func TestPendingExactString(t *testing.T) {
	d := dir(t)
	if err := Add(d, []string{"echo a"}); err != nil {
		t.Fatal(err)
	}
	p, _ := Pending(d, []string{"echo a", "echo a ", "echo b"})
	if len(p) != 2 || p[0] != "echo a " {
		t.Errorf("pending = %q: the match must be on the exact string", p)
	}
}

func TestRunner(t *testing.T) {
	d := dir(t)
	count := d.F("count")
	cmd := "echo x >> " + count + "; echo secret-out"
	Install(d)
	t.Cleanup(func() { config.CommandRunner = nil })
	src := config.Source{Command: cmd}
	if _, err := src.Read(); err == nil || !strings.Contains(err.Error(), "not approved") {
		t.Fatalf("unapproved command ran or wrong error: %v", err)
	}
	if err := Add(d, []string{cmd}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if v, err := src.Read(); err != nil || v != "secret-out" {
			t.Fatalf("read = %q, %v", v, err)
		}
	}
	if b, _ := os.ReadFile(count); strings.Count(string(b), "x") != 1 {
		t.Errorf("the command ran %d times, want 1", strings.Count(string(b), "x"))
	}
	// A failing command: the error carries the command, never its output.
	fail := "echo secret-out; exit 3"
	Add(d, []string{fail}) //nolint:errcheck
	if _, err := (config.Source{Command: fail}).Read(); err == nil || strings.Contains(err.Error(), "secret-out\n") {
		t.Errorf("err = %v", err)
	}
}

func TestNoRunnerRefuses(t *testing.T) {
	config.CommandRunner = nil
	if _, err := (config.Source{Command: "echo hi"}).Read(); err == nil {
		t.Error("a command ran with no runner")
	}
}
