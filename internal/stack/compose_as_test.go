package stack

import (
	"reflect"
	"testing"
)

// The relay lists the agent's sockets as the agent user: exec -u, not root.
func TestExecAsArgvRunsAsUser(t *testing.T) {
	c := Compose{Bin: "docker", File: "/x/compose.yaml"}

	want := []string{"compose", "-f", "/x/compose.yaml", "exec", "-T", "-u", "agent", AgentSandbox, "sh", "-c", "ls"}
	if got := c.ExecAsArgv("agent", "sh", "-c", "ls"); !reflect.DeepEqual(got, want) {
		t.Fatalf("ExecAsArgv = %v, want %v", got, want)
	}
}
