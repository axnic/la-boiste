package cli

import (
	"strings"
	"testing"

	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/ui"
)

// In the agent-sandbox the banner asks the agent's server. Until its mTLS is wired the server cannot be dialled: the banner
// shows the agent as unreachable, with its header once.
func TestMotdInSandboxShowsUnreachableAgent(t *testing.T) {
	env, out, _ := fakeEnv(map[string]string{"BOISTE_INSIDE": "1"}, "boiste")
	if err := (Motd{}).Run(&clirun.App{P: testP(), Env: env, UI: ui.Plain(out, false)}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	text := out.String()
	for _, want := range []string{"Bienvenue dans", "Utilisateur", "@boiste", "agent", "injoignable"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}

	if strings.Count(text, "Bienvenue dans") != 1 {
		t.Errorf("the banner prints its header once:\n%s", text)
	}
}

// The agent-sandbox has no repository above its binary: the banner must still print, through the real RunAgent path, and exit 0
// (it never fails the login).
func TestMotdRunsWithoutRepoInSandbox(t *testing.T) {
	env, out, errOut := fakeEnv(map[string]string{"BOISTE_INSIDE": "1"}, "boiste")
	if code := RunAgent([]string{"motd"}, env); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut.String())
	}

	if !strings.Contains(out.String(), "Utilisateur") {
		t.Errorf("no banner:\n%s", out.String())
	}
}

// Serve refuses to start without the CA of the link, and says why; it never listens without TLS.
func TestServeRefusesWithoutCA(t *testing.T) {
	env, _, errOut := fakeEnv(map[string]string{"BOISTE_INSIDE": "1"}, "boiste")
	if code := RunAgent([]string{"_", "serve"}, env); code != 1 {
		t.Fatalf("serve = %d, want 1\n%s", code, errOut.String())
	}

	if !strings.Contains(errOut.String(), "CA gRPC") {
		t.Fatalf("the refusal does not say why: %q", errOut.String())
	}
}
