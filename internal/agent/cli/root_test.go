package cli

import (
	"strings"
	"testing"
)

// TestAgentHasNoHostCommands: the agent command line has none of the host's commands. They are unknown here (2), so the
// image, which carries la-boiste-agent only, has no host command to run.
func TestAgentHasNoHostCommands(t *testing.T) {
	for _, args := range [][]string{{"up"}, {"mcp", "list"}, {"ssh"}, {"wake"}, {"supervisor", "run"}, {"install"}, {"profile"}} {
		env, _, errOut := fakeEnv(nil, "")
		if code := RunAgent(args, env); code != 2 {
			t.Errorf("%v in la-boiste-agent = %d, want 2\n%s", args, code, errOut)
		}

		if !strings.HasPrefix(errOut.String(), "la-boiste-agent: ") {
			t.Errorf("%v: the agent binary does not name itself in its error: %q", args, errOut.String())
		}
	}
}

// TestRouterOracle: the root parses --help and no arguments, and refuses what it does not know.
func TestRouterOracle(t *testing.T) {
	for _, args := range [][]string{nil, {}, {"--help"}} {
		env, out, _ := fakeEnv(nil, "")
		if code := RunAgent(args, env); code != 0 {
			t.Errorf("RunAgent(%q) = %d, want 0", args, code)
		}

		if !strings.Contains(out.String(), "la-boiste-agent") {
			t.Errorf("RunAgent(%q) help does not name the binary:\n%s", args, out)
		}
	}

	for _, args := range [][]string{{"nope"}, {"--bogus"}} {
		env, _, errOut := fakeEnv(nil, "")
		if code := RunAgent(args, env); code != 2 {
			t.Errorf("RunAgent(%q) = %d, want 2", args, code)
		}

		if errOut.Len() == 0 {
			t.Errorf("RunAgent(%q) printed no error", args)
		}
	}
}
