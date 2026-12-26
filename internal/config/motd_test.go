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
	for name, body := range map[string]string{
		"id": "echo agent", "hostname": "echo demo", "timeout": `shift; exec "$@"`,
		"mise": `printf 'pnpm  latest  12.30.1  12.31.0\033[31m  ~/c.toml\nnode  24  [MISSING]  24.2.0  ~/c.toml\n'`,
		"npm":  "echo /l/claude-code:@anthropic-ai/claude-code@2.1.4:@anthropic-ai/claude-code@2.1.0:@anthropic-ai/claude-code@2.1.4:global; exit 1",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	script = strings.NewReplacer("/var/cache/la-boiste", dir, "[ -t 1 ]", "true",
		"PATH=/usr/bin:/bin ", "", "/usr/bin/npm", "npm").Replace(script)

	run := func() string {
		cmd := exec.Command("sh", "-c", script)

		cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))

		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}

		return string(out)
	}

	if out := run(); out != "" {
		t.Errorf("first terminal: %q, want nothing", out)
	}

	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(dir, "updates")); err == nil {
			break
		}
	}

	want := " la boiste · demo\n" +
		" 2 updates: pnpm 12.30.1 → 12.31.0[31m, @anthropic-ai/claude-code 2.1.0 → 2.1.4\n" +
		" To update, on the Host: la-boiste rebuild demo --no-cache\n"
	if out := run(); out != want {
		t.Errorf("second terminal:\n%q\nwant\n%q", out, want)
	}
}
