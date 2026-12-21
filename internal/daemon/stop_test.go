package daemon

import (
	"os/exec"
	"strings"
	"testing"
)

// The script must parse, and keep the rule of the stop sequence: no KILL of
// the engines.
func TestStopScript(t *testing.T) {
	if out, err := exec.Command("sh", "-n", "-c", stopScript).CombinedOutput(); err != nil {
		t.Fatalf("sh -n: %v: %s", err, out)
	}
	// the only KILL line selects the agent user's processes (mine) only
	for _, l := range strings.Split(stopScript, "\n") {
		if strings.Contains(l, "-KILL") && !strings.Contains(l, "mine $p || continue") {
			t.Errorf("KILL without the agent-user filter: %s", l)
		}
	}
}

func TestKilledNames(t *testing.T) {
	if got := killedNames("x\nkilled after 30s: node claude\nok"); got != "node claude" {
		t.Errorf("got %q", got)
	}
	if got := killedNames("engines and agent processes stopped after 2s"); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestShq(t *testing.T) {
	if Shq("a'b") != `'a'\''b'` {
		t.Fatal(Shq("a'b"))
	}
}
