package cli

import (
	"strings"
	"testing"
)

// TestHostHasNoAgentCommands: the host command line has none of the agent-sandbox's commands. They are unknown here (2),
// so the host never runs what only the agent can answer.
func TestHostHasNoAgentCommands(t *testing.T) {
	for _, args := range [][]string{{"motd"}, {"_", "serve"}, {"profile"}} {
		env, _, errOut := fakeEnv(nil, "")
		if code := RunHost(args, env); code != 2 {
			t.Errorf("%v in boiste = %d, want 2\n%s", args, code, errOut)
		}

		if !strings.HasPrefix(errOut.String(), "boiste: ") {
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

		if !strings.Contains(out.String(), "boiste") {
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

	env, out, _ := fakeEnv(nil, "")
	RunHost([]string{"--help"}, env)

	for _, want := range []string{"mcp list", "registry refresh", "registry status"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the host root lacks %q:\n%s", want, out)
		}
	}
}
