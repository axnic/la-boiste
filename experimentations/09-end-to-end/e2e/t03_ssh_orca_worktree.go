package main

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// worktree is the path of the Orca worktree of the series (T3 makes it).
var worktree string

const projectDir = "/home/agent/work/project"

// SSHOrcaWorktree is T3: step 1 of the PRD plan. The ADE connects over SSH
// and an agent works in a worktree.
type SSHOrcaWorktree struct{ base }

var _ = experiment.Register(&SSHOrcaWorktree{base{Info: experiment.Info{
	ID: "T3", Name: "ssh-orca-worktree", Domain: "ssh",
	Description: "Real ssh client with ssh_config of the state dir (ProxyCommand lbhost connect), user agent. The agent clones the project from the forge (filtered SSH agent). Orca: the Linux server of the installed Orca app is copied over scp and started as agent; the real orca CLI drives it through an SSH port forward with a one-off pairing code: repo add, worktree create, a shell terminal in the worktree runs commands (each output line checked: path, branch, user, SSH_AUTH_SOCK). No Orca environment is saved on the host.",
	DependsOn:   []string{"T2"},
}}})

func (x *SSHOrcaWorktree) Run(e *experiment.E) {
	if e.Step("sandbox", func() error { _, err := need(e); return err }) != nil {
		return
	}
	e.Step("ssh-as-agent", func() error {
		start := time.Now()
		out, err := W.ssh(e, "id -un", 2*time.Minute)
		e.Measure("ssh-first-command-ms", float64(time.Since(start).Milliseconds()), "ms")
		if err == nil && out != "agent" {
			err = fmt.Errorf("user %q, want agent", out)
		}
		return err
	})
	e.Step("agent-lists-declared-key-only", func() error {
		out, err := W.ssh(e, "bash -lc 'ssh-add -L'", time.Minute)
		if err != nil {
			return err
		}
		if !strings.Contains(out, strings.Fields(authorized(W.a.k1))[1]) || strings.Contains(out, strings.Fields(authorized(W.a.k2))[1]) {
			return fmt.Errorf("ssh-add -L: want K1 only")
		}
		return nil
	})
	if e.Step("clone-project", func() error {
		_, err := W.ssh(e, "bash -lc 'rm -rf "+projectDir+" && git clone -q forge:project.git "+projectDir+" && git -C "+projectDir+" log --oneline -1'", 2*time.Minute)
		return err
	}) != nil {
		return
	}
	if out, err := exec.Command(orcaCLI(), "--version").CombinedOutput(); err == nil {
		e.Log("version orca CLI: %s", mask(trunc(string(out), 200)))
	} else {
		e.Warn("version orca CLI: %v", err)
	}
	envsBefore, _ := orcaEnvironments()
	if e.Step("deploy-orca-server", func() error {
		d, err := W.deployOrca(e)
		if err == nil {
			e.Measure("orca-deploy-ms", float64(d.Milliseconds()), "ms")
		}
		return err
	}) != nil {
		return
	}
	e.Step("orca-server-memory", func() error {
		// The processes of the deployed Node runtime only: the shell that
		// measures has no such executable, so it cannot count itself.
		out, err := W.ssh(e, "for p in /proc/[0-9]*; do case \"$(readlink $p/exe 2>/dev/null)\" in "+orcaRemote+"/*) awk '/VmRSS/ {print $2}' $p/status;; esac; done | awk '{s+=$1; n++} END {print s+0, n+0}'", time.Minute)
		if err != nil {
			return err
		}
		var kib, n int
		fmt.Sscan(out, &kib, &n) //nolint:errcheck // checked below
		e.Log("orca server processes: %d", n)
		e.Measure("orca-server-rss-kib", float64(kib), "KiB")
		if used, err := W.ssh(e, "awk '/MemTotal/ {t=$2} /MemAvailable/ {a=$2} END {print t-a}' /proc/meminfo", time.Minute); err == nil {
			var u int
			fmt.Sscan(used, &u) //nolint:errcheck // measure only
			e.Measure("vm-used-kib-with-orca", float64(u), "KiB")
		}
		if kib == 0 {
			return fmt.Errorf("no orcad process found")
		}
		return nil
	})
	if e.Step("orca-repo-add", func() error {
		_, err := W.orca.cli(e, "repo", "add", "--path", projectDir)
		return err
	}) != nil {
		return
	}
	if e.Step("orca-worktree-create", func() error {
		r, err := W.orca.cli(e, "worktree", "create", "--repo", "path:"+projectDir, "--name", "e2e", "--no-parent", "--setup", "skip")
		if err != nil {
			return err
		}
		worktree, _ = get(r, "worktree", "path").(string)
		e.Log("worktree path: %s", worktree)
		if !strings.HasPrefix(worktree, "/home/agent/orca/") {
			return fmt.Errorf("worktree %q is not in the declared volume /home/agent/orca", worktree)
		}
		return nil
	}) != nil {
		return
	}
	e.Step("agent-works-in-terminal", func() error {
		term, err := W.orca.terminal(e, worktree)
		if err != nil {
			return err
		}
		out, code, err := W.orca.run(e, &W, term, "pwd; git branch --show-current; id -un; echo \"sock=$SSH_AUTH_SOCK\"", 2*time.Minute)
		if err != nil {
			return err
		}
		e.Log("terminal output: %q", out)
		// Line by line: the worktree path holds "agent" and "e2e" too.
		want := []string{worktree, "e2e", "agent", "sock=/run/lb/ssh-agent.sock"}
		if got := strings.Split(strings.TrimSpace(out), "\n"); code != 0 || !slices.Equal(got, want) {
			return fmt.Errorf("exit %d, lines %q, want %q", code, got, want)
		}
		return nil
	})
	e.Step("no-orca-environment-saved", func() error {
		after, err := orcaEnvironments()
		if err != nil {
			return err
		}
		if after != envsBefore {
			return fmt.Errorf("saved Orca environments changed: %d before, %d after", envsBefore, after)
		}
		e.Log("saved Orca environments on the host: %d before, %d after", envsBefore, after)
		return nil
	})
}

// orcaEnvironments counts the saved environments of the Orca app (read only).
func orcaEnvironments() (int, error) {
	out, err := exec.Command(orcaCLI(), "environment", "list", "--json").Output()
	if err != nil {
		return 0, err
	}
	return strings.Count(string(out), `"id":`), nil
}
