package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The login message shows what the last check found: the first terminal starts
// the check, the next one shows it. The commands of the image are fakes; the
// control characters of a version never reach the terminal.
func TestMotd(t *testing.T) {
	t.Parallel()

	df, _, err := miseResult(t, `{"harness": {"claude": true}, "tools": {"pnpm": "latest"}}`)
	if err != nil {
		t.Fatal(err)
	}

	_, script, _ := strings.Cut(df, "/etc/la-boiste/motd\n")
	script, _, _ = strings.Cut(script, "\nLB_MOTD\n")

	dir := t.TempDir()

	fake := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	for name, body := range map[string]string{
		"id": "echo agent", "hostname": "echo demo", "timeout": `shift; exec "$@"`,
		"mise": `[ "$1" = ls ] && { echo 'pnpm  12.30.1  ~/c.toml  latest'; echo 'pnpm  1  ~/c.toml  latest'; exit; }
printf 'pnpm  latest  12.30.1  12.31.0\033[31m  ~/c.toml\nnode  24  [MISSING]  24.2.0  ~/c.toml\n'`,
		"npm": "echo /l/claude-code:@anthropic-ai/claude-code@2.1.4:@anthropic-ai/claude-code@2.1.0:@anthropic-ai/claude-code@2.1.4:global; exit 1",
	} {
		fake(name, body)
	}

	pkg := filepath.Join(dir, "@anthropic-ai/claude-code")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(pkg, "package.json"), []byte("{\n  \"name\": \"x\",\n  \"version\": \"2.1.0\",\n  \"type\": \"module\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	script = strings.NewReplacer("/var/cache/la-boiste", dir, "/usr/local/lib/node_modules", dir, "[ -t 1 ]", "true",
		"PATH=/usr/bin:/bin ", "", "/usr/bin/npm", "npm").Replace(script)

	run := func(env ...string) string {
		cmd := exec.Command("sh", "-c", script)

		cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
		cmd.Env = append(cmd.Env, env...)

		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}

		return string(out)
	}

	// The end of the check in the background.
	checked := func() {
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if _, err := os.Stat(filepath.Join(dir, "updates")); err == nil {
				break
			}
		}
	}

	if out := run(); out != "" {
		t.Errorf("first terminal: %q, want nothing", out)
	}

	checked()

	// An agent CLI has an update: only a rebuild updates it, and the tools too.
	want := " ╭─ la boiste · demo ────────────────────────────────────╮\n" +
		" │  pnpm          12.30.1 → 12.31.0[31m                  │\n" +
		" │  claude-code   2.1.0   → 2.1.4                        │\n" +
		" │                                                       │\n" +
		" │  la-boiste rebuild demo --no-cache   on the Host      │\n" +
		" ╰───────────────────────────────────────────────────────╯\n"
	if out := run("NO_COLOR=1"); out != want {
		t.Errorf("second terminal:\n%s\nwant\n%s", out, want)
	}

	if out := run(); !strings.Contains(out, "\033[32m12.31.0") {
		t.Errorf("no colour: %q", out)
	}

	// Only tools: they can also change in the sandbox.
	if err := os.WriteFile(filepath.Join(dir, "updates"), []byte("pnpm 1 2 mise\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if out := run("NO_COLOR=1"); !strings.Contains(out, "mise upgrade                        in this sandbox  │\n") || !strings.Contains(out, "rebuild demo") {
		t.Errorf("only tools:\n%s", out)
	}

	// mise upgrade, then a new terminal: the tool is not in the message any more.
	fake("mise", "echo 'pnpm  2  ~/c.toml  latest'")

	if out := run(); out != "" {
		t.Errorf("after mise upgrade: %q, want nothing", out)
	}
}
