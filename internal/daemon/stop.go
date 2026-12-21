package daemon

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// AgentUID is the uid of the user agent of the managed image.
const AgentUID = 1000

// stopScript is the stop sequence inside the MicroVM: TERM to dockerd and to
// every process of the agent user (the server of the ADE, the agent CLIs),
// wait up to 30 s for them and for containerd, KILL to the agent processes that
// remain (their names are printed after "killed after"), sync. dockerd and
// containerd are never killed: they must stop cleanly (experiment 08). Exit 1
// when dockerd, containerd or a live agent process remains.
var stopScript = fmt.Sprintf(`comm() { cat "$1/comm" 2>/dev/null; }
mine() { [ "$(stat -c %%u "$1" 2>/dev/null)" = %d ]; }
eng() { case "$(comm $1)" in dockerd|containerd) return 0;; esac; return 1; }
zombie() { [ "$(sed -n 's/.*) \(.\).*/\1/p' "$1/stat" 2>/dev/null)" = Z ]; }
live() { for p in /proc/[0-9]*; do zombie $p && continue; if eng $p || mine $p; then echo "$(comm $p)"; fi; done; }
for p in /proc/[0-9]*; do case "$(comm $p)" in dockerd) kill -TERM "${p#/proc/}" 2>/dev/null;; esac; mine $p && kill -TERM "${p#/proc/}" 2>/dev/null; done
i=0; while [ -n "$(live)" ] && [ $i -lt 30 ]; do sleep 1; i=$((i+1)); done
killed=
for p in /proc/[0-9]*; do zombie $p && continue; mine $p || continue; n=$(comm $p); kill -KILL "${p#/proc/}" 2>/dev/null && killed="$killed $n"; done
if [ -n "$killed" ]; then echo "killed after ${i}s:$killed"; sleep 1; fi
sync
left=$(live | tr '\n' ' ')
if [ -n "$left" ]; then echo "a process remains after ${i}s: $left"; exit 1; fi
echo "engines and agent processes stopped after ${i}s"`, AgentUID)

var killed string // names killed by the last stopSequence of this process

// Killed returns the names of the processes the last stop sequence killed.
func Killed() string { return killed }

// killedNames extracts the names from the "killed after Ns: a b" line.
func killedNames(stdout string) string {
	for _, l := range strings.Split(stdout, "\n") {
		if strings.HasPrefix(l, "killed after ") {
			_, names, _ := strings.Cut(l, ":")
			return strings.TrimSpace(names)
		}
	}
	return ""
}

// stopSequence runs the script. A killed process is a warning; a surviving
// process is an error that names it.
func stopSequence(ctx context.Context, sb *ms.Sandbox) error {
	o, err := sb.Exec(ctx, "sh", []string{"-c", stopScript}, ms.WithExecTimeout(2*time.Minute))
	if err != nil {
		return fmt.Errorf("stop sequence: %w", err)
	}
	killed = killedNames(o.Stdout())
	if killed != "" {
		slog.Warn("stop: killed after TERM timeout: " + killed)
	}
	if o.ExitCode() != 0 {
		return fmt.Errorf("stop sequence: %s", trunc(strings.TrimSpace(o.Stdout()+o.Stderr())))
	}
	out := strings.Split(strings.TrimSpace(o.Stdout()), "\n")
	slog.Info("stop: " + out[len(out)-1])
	return nil
}
