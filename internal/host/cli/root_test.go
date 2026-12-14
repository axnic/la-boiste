package cli

import (
	"bytes"
	"github.com/axnic/la-boiste/internal/i18n"
	"github.com/axnic/la-boiste/internal/i18n/i18ntest"
	"github.com/axnic/la-boiste/internal/store"
	"strings"
	"testing"
)

// TestHostHasNoAgentCommands: the host command line has none of the agent-sandbox's commands. They are unknown here (2),
// so the host never runs what only the agent can answer.
func TestHostHasNoAgentCommands(t *testing.T) {
	for _, args := range [][]string{{"motd"}, {"_", "serve"}, {"profile"}} {
		env, _, errOut := fakeEnv(nil, "")
		if code := RunHost(args, env); code != 2 {
			t.Errorf("%v in la-boiste = %d, want 2\n%s", args, code, errOut)
		}

		if !strings.HasPrefix(errOut.String(), "la-boiste: ") {
			t.Errorf("%v: the host binary does not name itself in its error: %q", args, errOut.String())
		}
	}
}

// TestBuildFailureExitsOne: a command that cannot build its app (no home directory, no executable) ends with 1.
func TestBuildFailureExitsOne(t *testing.T) {
	env, _, errOut := fakeEnv(nil, "mac.local")
	if code := RunHost([]string{"status"}, env); code != 1 {
		t.Fatalf("status without repo = %d, want 1\n%s", code, errOut)
	}
}

// TestRouterOracle: the root parses --help and no arguments, refuses what it does not know, and keeps the global flag.
func TestRouterOracle(t *testing.T) {
	for _, args := range [][]string{nil, {}, {"--help"}} {
		env, out, _ := fakeEnv(nil, "")
		if code := RunHost(args, env); code != 0 {
			t.Errorf("RunHost(%q) = %d, want 0", args, code)
		}

		if !strings.Contains(out.String(), "la-boiste") {
			t.Errorf("RunHost(%q) help does not name the binary:\n%s", args, out)
		}
	}

	for _, args := range [][]string{{"nope"}, {"--bogus"}} {
		env, _, errOut := fakeEnv(nil, "")
		if code := RunHost(args, env); code != 2 {
			t.Errorf("RunHost(%q) = %d, want 2", args, code)
		}

		if errOut.Len() == 0 {
			t.Errorf("RunHost(%q) printed no error", args)
		}
	}

	// The help of each group names its sub-commands.
	for _, c := range []struct{ group, want string }{{"mcp", "list"}, {"registry", "refresh"}, {"registry", "status"}} {
		env, out, _ := fakeEnv(nil, "")
		RunHost([]string{c.group, "--help"}, env)

		if !strings.Contains(out.String(), c.want) {
			t.Errorf("the help of %q lacks %q:\n%s", c.group, c.want, out)
		}
	}
}

// TestLanguageFromEnv: BOISTE_LANG=fr gives the French messages, LANG=fr_FR too; unset, C, or an English locale the
// English ones. The environment is the real rule: no default language is added here.
func TestLanguageFromEnv(t *testing.T) {
	t.Cleanup(func() { i18n.Init(i18ntest.Env) })

	const english, french = "Drives the la-boiste agent-sandbox", "Pilote l'agent-sandbox de la-boiste"

	cases := []struct {
		vars map[string]string
		want string
	}{
		{nil, english},
		{map[string]string{"LANG": "C"}, english},
		{map[string]string{"BOISTE_LANG": "en"}, english},
		{map[string]string{"LANG": "en_US.UTF-8"}, english},
		{map[string]string{"BOISTE_LANG": "fr"}, french},
		{map[string]string{"LANG": "fr_FR.UTF-8"}, french},
	}

	for _, c := range cases {
		var out bytes.Buffer

		env := store.Env{Getenv: func(k string) string { return c.vars[k] }, Stdout: &out, Stderr: &bytes.Buffer{}}
		if code := RunHost([]string{"--help"}, env); code != 0 {
			t.Fatalf("--help with %v = %d", c.vars, code)
		}

		if !strings.Contains(out.String(), c.want) {
			t.Errorf("--help with %v does not contain %q:\n%s", c.vars, c.want, out.String())
		}
	}
}
