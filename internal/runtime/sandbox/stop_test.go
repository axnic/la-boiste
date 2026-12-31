package sandbox

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The script must parse, and keep the rule of the stop sequence: no KILL of
// the engines.
func TestStopScript(t *testing.T) {
	if out, err := exec.Command("sh", "-n", "-c", stopScript(1000)).CombinedOutput(); err != nil {
		t.Fatalf("sh -n: %v: %s", err, out)
	}
	// the only KILL line selects the agent user's processes (mine) only
	for _, l := range strings.Split(stopScript(1000), "\n") {
		if strings.Contains(l, "-KILL") && !strings.Contains(l, "mine $p || continue") {
			t.Errorf("KILL without the agent-user filter: %s", l)
		}
	}
}

// The error names what still runs, without the list of the killed processes.
func TestStopFailure(t *testing.T) {
	got := stopFailure("killed after 30s: node\na process remains after 30s: dockerd\n").Error()
	if !strings.Contains(got, "stop: dockerd. ") || strings.Contains(got, "node") {
		t.Errorf("got %q", got)
	}

	if got := stopFailure("sh: not found").Error(); got != "stop sequence: sh: not found" {
		t.Errorf("got %q", got)
	}
}

// Node names its main thread "MainThread": the report gives the program.
func TestStopScriptNames(t *testing.T) {
	proc := t.TempDir()
	script := fmt.Sprintf(`mkdir "$P/100"; echo MainThread >"$P/100/comm"; printf '/usr/bin/node\0x.js\0' >"$P/100/cmdline"; echo "100 (x) S" >"$P/100/stat"
stat() { echo %d; }
kill() { [ "$1" = -KILL ] && rm -rf "$P/$2"; return 0; }
sleep() { :; }
sync() { :; }
`, 1000) + strings.ReplaceAll(stopScript(1000), "/proc", proc)
	cmd := exec.Command("sh", "-c", script)

	cmd.Env = append(os.Environ(), "P="+proc)

	out, err := cmd.CombinedOutput()
	if got := killedNames(string(out)); err != nil || got != "node" {
		t.Errorf("got %q, %v: %s", got, err, out)
	}
}

// The script runs on a fake /proc. Each KILL of an agent process starts a new
// one, as an SSH client that reconnects does.
func TestStopScriptLeftProcesses(t *testing.T) {
	for _, tc := range []struct {
		name, comm string
		dies       bool
		code       int
	}{
		{name: "new process after the KILL", comm: "node", dies: true, code: 0},
		{name: "killed process survives", comm: "node", dies: false, code: 1},
		{name: "engine survives", comm: "dockerd", dies: true, code: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			proc := t.TempDir()
			add := `add() { mkdir -p "$P/$1"; echo "$2" >"$P/$1/comm"; echo "$1 ($2) S" >"$P/$1/stat"; }
`

			kill := `kill() { [ "$1" = -KILL ] || return 0; [ -z "$DIES" ] || rm -rf "$P/$2"; add 200 sh; }
`
			if tc.comm == "dockerd" {
				// an engine is not of the agent user
				kill = `stat() { echo 0; }
kill() { :; }
`
			} else {
				kill = fmt.Sprintf("stat() { echo %d; }\n", 1000) + kill
			}

			script := add + kill + "sleep() { :; }\nsync() { :; }\nadd 100 " + tc.comm + "\n" +
				strings.ReplaceAll(stopScript(1000), "/proc", proc)
			cmd := exec.Command("sh", "-c", script)

			cmd.Env = append(os.Environ(), "P="+proc)
			if tc.dies {
				cmd.Env = append(cmd.Env, "DIES=1")
			}

			out, _ := cmd.CombinedOutput()
			if got := cmd.ProcessState.ExitCode(); got != tc.code {
				t.Errorf("exit %d, want %d: %s", got, tc.code, out)
			}
		})
	}
}

func TestKilledNames(t *testing.T) {
	if got := killedNames("x\nkilled after 30s: node claude node\nok"); got != "claude node" {
		t.Errorf("got %q", got)
	}

	if got := killedNames("engines and agent processes stopped after 2s"); got != "" {
		t.Errorf("got %q", got)
	}
}
