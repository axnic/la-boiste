package sandbox

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/msb"
)

// stopScript is the stop sequence inside the MicroVM: TERM to dockerd and to
// every process of the agent user (the server of the ADE, the agent CLIs),
// wait up to 30 s for them and for containerd, KILL to the agent processes that
// remain (their names are printed after "killed after"), sync. dockerd and
// containerd are never killed: they must stop cleanly, as a kill can leave
// their state on disk corrupt. Exit 1 when dockerd, containerd or a killed
// process remains. An agent process that starts after the KILL (an SSH client
// that reconnects) does not count: the stop of the MicroVM ends it.
func stopScript(uid uint32) string {
	return fmt.Sprintf(`comm() { n=$(cat "$1/comm" 2>/dev/null); if [ "$n" = MainThread ]; then a=$(tr '\0' '\n' 2>/dev/null <"$1/cmdline" | head -n 1); [ -n "$a" ] && n=${a##*/}; fi; echo "$n"; }
mine() { [ "$(stat -c %%u "$1" 2>/dev/null)" = %d ]; }
eng() { case "$(comm $1)" in dockerd|containerd) return 0;; esac; return 1; }
zombie() { [ "$(sed -n 's/.*) \(.\).*/\1/p' "$1/stat" 2>/dev/null)" = Z ]; }
live() { for p in /proc/[0-9]*; do zombie $p && continue; if eng $p || mine $p; then echo "$(comm $p)"; fi; done; }
for p in /proc/[0-9]*; do case "$(comm $p)" in dockerd) kill -TERM "${p#/proc/}" 2>/dev/null;; esac; mine $p && kill -TERM "${p#/proc/}" 2>/dev/null; done
i=0; while [ -n "$(live)" ] && [ $i -lt 30 ]; do sleep 1; i=$((i+1)); done
killed= pids=
for p in /proc/[0-9]*; do zombie $p && continue; mine $p || continue; n=$(comm $p); kill -KILL "${p#/proc/}" 2>/dev/null && { killed="$killed $n"; pids="$pids ${p#/proc/}"; }; done
if [ -n "$killed" ]; then echo "killed after ${i}s:$killed"; sleep 1; fi
sync
left=$(for p in /proc/[0-9]*; do zombie $p && continue; if ! eng $p; then case "$pids " in (*" ${p#/proc/} "*) ;; (*) continue;; esac; fi; echo "$(comm $p)"; done | tr '\n' ' ')
if [ -n "$left" ]; then echo "a process remains after ${i}s: $left"; exit 1; fi
echo "engines and agent processes stopped after ${i}s"`, uid)
}

// killedNames extracts the names from the "killed after Ns: a b" line.
func killedNames(stdout string) string { return names(stdout, "killed after ") }

// names gives the process names of the line of stdout that starts with prefix,
// each name once.
func names(stdout, prefix string) string {
	for l := range strings.SplitSeq(stdout, "\n") {
		if strings.HasPrefix(l, prefix) {
			_, list, _ := strings.Cut(l, ":")
			n := strings.Fields(list)
			slices.Sort(n)

			return strings.Join(slices.Compact(n), " ")
		}
	}

	return ""
}

// stopFailure is the error of a script that failed. It names what still runs
// and says what to do, or else it gives the output of the script.
func stopFailure(output string) error {
	if left := names(output, "a process remains after "); left != "" {
		return fmt.Errorf("stop sequence: still running after the stop: %s. The MicroVM is stopped anyway. "+
			"Close the ADE and the IDE that connect to the sandbox, then run the command again", left)
	}

	return fmt.Errorf("stop sequence: %s", Trunc(output, 300))
}

// stopSequence runs the script and returns the names of the processes it
// killed. A killed process is a warning; a surviving process is an error that
// names it.
func stopSequence(ctx context.Context, vm *msb.Sandbox, user config.User) (killed string, err error) {
	o, err := vm.Exec(ctx, "sh", []string{"-c", stopScript(user.UID)}, 2*time.Minute)
	if err != nil {
		return "", fmt.Errorf("stop sequence: %w", err)
	}

	killed = killedNames(o.Stdout)
	if killed != "" {
		slog.Warn("stop: killed after TERM timeout: " + killed)
	}

	if o.Code != 0 {
		return killed, stopFailure(o.Stdout + o.Stderr)
	}

	out := strings.Split(strings.TrimSpace(o.Stdout), "\n")
	slog.Info("stop: " + out[len(out)-1])

	return killed, nil
}
