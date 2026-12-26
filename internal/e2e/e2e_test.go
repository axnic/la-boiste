//go:build e2e

// Package e2e runs the la-boiste binary against a real MicroVM, as a user
// would. It needs msb on the PATH and takes a few minutes: run it with
// `mise run test:e2e`.
//
// It uses the environments "e2e-smoke" and "e2e-mcp" (one MCP server) and
// removes them, with their volumes, at the end. A start or a rebuild changes the environment, so the CLI refuses it
// until the user gives the IDs of the changes (--allow-<id>); the test checks
// that refusal, then plays the user who validated.
package e2e

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

const envName = "e2e-smoke"

// allowFlag matches the flags the CLI prints for the items to validate.
var allowFlag = regexp.MustCompile(`--allow-[0-9a-f]{8,}`)

// cli runs the binary in the directory of the test environment.
type cli struct {
	t   *testing.T
	bin string
	dir string
}

// run runs one command with no terminal and returns its output and exit code.
func (c cli) run(args ...string) (out string, code int) {
	c.t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.bin, args...)
	cmd.Dir = c.dir
	cmd.Stdin = nil

	var buf bytes.Buffer

	cmd.Stdout, cmd.Stderr = &buf, &buf

	err := cmd.Run()

	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return buf.String(), exit.ExitCode()
	}

	if err != nil {
		c.t.Fatalf("la-boiste %v: %v", args, err)
	}

	return buf.String(), 0
}

// mustRun fails the test when the command does not exit with 0.
func (c cli) mustRun(args ...string) string {
	c.t.Helper()

	out, code := c.run(args...)
	if code != 0 {
		c.t.Fatalf("la-boiste %v: exit %d\n%s", args, code, out)
	}

	return out
}

// approve runs a command that has changes to validate, as a user who
// validated them: the first run must be refused and list the IDs, the second
// run gets them.
func (c cli) approve(args ...string) {
	c.t.Helper()

	out, code := c.run(args...)
	if code == 0 {
		c.t.Fatalf("la-boiste %v ran with no --allow-<id>:\n%s", args, out)
	}

	flags := allowFlag.FindAllString(out, -1)
	if len(flags) == 0 {
		c.t.Fatalf("la-boiste %v: refused with no ID to give back:\n%s", args, out)
	}

	c.mustRun(append(args, flags...)...)
}

func TestCLI(t *testing.T) {
	if _, err := exec.LookPath("msb"); err != nil {
		t.Skip("msb is not installed")
	}

	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(t.TempDir(), "la-boiste")

	build := exec.Command("go", "build", "-o", bin, "./cmd/la-boiste")
	build.Dir = root

	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	src, err := os.ReadFile(filepath.Join(root, "examples/smoke/Boistefile.cue"))
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	cue := strings.Replace(string(src), `name: "mvp"`, `name: "`+envName+`"`, 1)

	if err := os.WriteFile(filepath.Join(dir, "Boistefile.cue"), []byte(cue), 0o600); err != nil {
		t.Fatal(err)
	}

	c := cli{t: t, bin: bin, dir: dir}

	t.Cleanup(func() {
		c.run("stop")
		c.run("remove")
		exec.Command("msb", "volume", "rm", envName+"_work").Run() //nolint:errcheck // best effort
	})

	steps := []struct {
		name string
		do   func(t *testing.T)
	}{
		{"check", func(*testing.T) { c.mustRun("check") }},
		{"plan", func(t *testing.T) { want(t, c.mustRun("plan"), "example.com") }},
		{"start is refused without IDs", func(t *testing.T) {
			out, code := c.run("start")
			if code == 0 || !allowFlag.MatchString(out) {
				t.Fatalf("exit %d, want a refusal that lists the IDs:\n%s", code, out)
			}
		}},
		{"start is refused with a wrong ID", func(t *testing.T) {
			if out, code := c.run("start", "--allow-0000000000000000"); code == 0 {
				t.Fatalf("ran with an ID that matches nothing:\n%s", out)
			}
		}},
		{"start", func(*testing.T) { c.approve("start") }},
		{"status", func(t *testing.T) {
			js := c.mustRun("status", "--format", "json")
			want(t, js, `"running": true`)
			want(t, js, `"sandboxSetup": "done"`)
			wantLine(t, c.mustRun("status"), `running, up .*, up to date`, `✓ Sandbox\s+running\s+ready`)
		}},
		{"list", func(t *testing.T) { want(t, c.mustRun("list"), envName) }},
		{"ssh", func(*testing.T) { c.mustRun("ssh", "--", "sh", "-c", "touch /rootmark; echo kept > /work/m") }},
		{"ssh keeps each argument as one word", func(t *testing.T) {
			want(t, c.mustRun("ssh", "--", "printf", "%s|", "a b", "it's", "$HOME"), "a b|it's|$HOME|")
		}},
		{"ssh exit code", func(t *testing.T) {
			if _, code := c.run("ssh", "--", "sh", "-c", "exit 7"); code != 7 {
				t.Fatalf("exit %d, want 7", code)
			}
		}},
		{"volume list", func(t *testing.T) { want(t, c.mustRun("volume", "list"), "work") }},
		{"rebuild has nothing to validate", func(*testing.T) { c.mustRun("rebuild") }},
		{"rebuild keeps the volume, renews the root", func(t *testing.T) {
			want(t, c.mustRun("ssh", "--", "sh", "-c", "test ! -e /rootmark && cat /work/m"), "kept")
		}},
		{"start refuses a volume of another kind", func(t *testing.T) {
			disk := strings.Replace(cue, `volumes: work: {kind: "dir"}`, `volumes: work: {kind: "disk", size: "512M"}`, 1)
			if err := os.WriteFile(filepath.Join(dir, "Boistefile.cue"), []byte(disk), 0o600); err != nil {
				t.Fatal(err)
			}

			for _, cmd := range []string{"start", "rebuild"} {
				out, code := c.run(cmd)
				if code != 1 || !strings.Contains(out, "'e2e-smoke_work' is dir on the Host, the file declares disk 512 MiB") {
					t.Fatalf("%s: exit %d, want a refusal that names the volume:\n%s", cmd, code, out)
				}

				want(t, out, "la-boiste volume rm e2e-smoke_work")
			}

			want(t, c.mustRun("status", "--format", "json"), `"running": true`) // nothing was changed
		}},
		{"status shows the volume", func(t *testing.T) { want(t, c.mustRun("status"), "e2e-smoke_work") }},
		{"plan shows the kind", func(t *testing.T) { want(t, c.mustRun("plan"), "disk") }},
		{"removing the volume applies the change", func(t *testing.T) {
			c.mustRun("stop")
			c.mustRun("volume", "rm", envName+"_work", "-y")
			c.approve("start")
			ls := c.mustRun("volume", "ls")
			want(t, ls, "disk")

			if strings.Contains(ls, "512.0 MiB") { // the SIZE is the space used, not the capacity
				t.Fatalf("volume ls shows the capacity of the disk:\n%s", ls)
			}

			c.mustRun("ssh", "--", "sh", "-c", "test ! -e /work/m && touch /work/new")
		}},
		{"stop", func(*testing.T) { c.mustRun("stop") }},
		{"status of a stopped environment", func(t *testing.T) {
			wantLine(t, c.mustRun("status"), `stopped`, `– Sandbox\s+stopped`)
		}},
		{"remove", func(*testing.T) { c.mustRun("remove") }},
	}

	for _, s := range steps {
		// A step needs the one before it: stop at the first failure.
		if !t.Run(s.name, s.do) {
			t.FailNow()
		}
	}
}

// wantLine fails the test when a pattern matches no line of out.
func wantLine(t *testing.T, out string, patterns ...string) {
	t.Helper()

	for _, p := range patterns {
		if !regexp.MustCompile(`(?m)` + p).MatchString(out) {
			t.Fatalf("output has no line that matches %q:\n%s", p, out)
		}
	}
}

// want fails the test when out does not contain sub.
func want(t *testing.T, out, sub string) {
	t.Helper()

	if !strings.Contains(out, sub) {
		t.Fatalf("output has no %q:\n%s", sub, out)
	}
}
