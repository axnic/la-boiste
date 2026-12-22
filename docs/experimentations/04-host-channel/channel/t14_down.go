package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// Down is T14: `lbhost down` stops all, nothing restarts, nothing is written
// outside the state dir.
type Down struct{ base }

var _ = experiment.Register(&Down{base{Info: experiment.Info{
	ID: "T14", Name: "down", Domain: "lifecycle",
	Description: "down stops the keeper, then the daemon, then the VM; nothing restarts; a manual `msb stop` (no down) is undone by the daemon; no file changed in ~/.ssh, LaunchAgents, LaunchDaemons, /etc or systemd user dirs; the state dir keeps no socket, ready or lock file.",
}}})

// watched are the places a service manager or an SSH setup would write to.
func watched() []string {
	home, _ := os.UserHomeDir()
	return []string{filepath.Join(home, ".ssh"), filepath.Join(home, "Library", "LaunchAgents"), "/Library/LaunchAgents",
		"/Library/LaunchDaemons", "/private/etc", "/etc", filepath.Join(home, ".config", "systemd")}
}

func sshConfigHash() string {
	home, _ := os.UserHomeDir()
	b, err := os.ReadFile(filepath.Join(home, ".ssh", "config"))
	if err != nil {
		return "absent"
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:8])
}

func (x *Down) Run(e *experiment.E) {
	marker, err := os.CreateTemp("", "lb-hc-t14-marker-")
	if err != nil {
		e.Step("snapshot-before", func() error { return err })
		return
	}
	marker.Close()
	x.onCleanup(func() { os.Remove(marker.Name()) })
	hashBefore := sshConfigHash()
	time.Sleep(1100 * time.Millisecond) // -newer has a 1 s granularity on some file systems

	h, v, err := x.upRegistry(e, "t14")
	if e.Step("start-all", func() error { return err }) != nil {
		return
	}
	e.Step("use-services", func() error { return x.registryAnswers(e, v) })
	if e.Step("down", func() error {
		out, err := h.run("down")
		e.Log("down: %s", out)
		return err
	}) != nil {
		return
	}
	e.Step("stop-order", func() error {
		log := h.log()
		k, d := strings.LastIndex(log, "keeper: signal"), strings.LastIndex(log, "daemon: signal")
		if k < 0 || d < 0 || k > d {
			return fmt.Errorf("keeper signal at %d, daemon signal at %d: want keeper first", k, d)
		}
		st, err := statusOf(h)
		if err != nil {
			return err
		}
		if st != "stopped" {
			return fmt.Errorf("vm is %q after down", st)
		}
		return nil
	})
	e.Step("nothing-restarts", func() error {
		time.Sleep(backoffMax + 2*time.Second)
		for _, l := range []string{"keeper.lock", "daemon.lock"} {
			if ok, pid := h.held(l); ok {
				return fmt.Errorf("%s held by %d", l, pid)
			}
		}
		if out, _ := exec.Command("pgrep", "-f", h.dir).Output(); len(strings.TrimSpace(string(out))) > 0 {
			return fmt.Errorf("processes of the state dir: %s", out)
		}
		if st, _ := statusOf(h); st != "stopped" {
			return fmt.Errorf("vm is %q", st)
		}
		return nil
	})
	e.Step("state-dir-cleaned", func() error {
		var left []string
		for _, n := range []string{"registry.sock", "ready", "keeper.lock", "daemon.lock"} {
			if _, err := os.Stat(h.f(n)); err == nil {
				left = append(left, n)
			}
		}
		if len(left) > 0 {
			return fmt.Errorf("left in the state dir: %v", left)
		}
		return nil
	})
	e.Step("manual-stop-undone", func() error {
		if _, err := h.up(e); err != nil {
			return err
		}
		stopped := time.Now()
		if out, err := exec.Command("msb", "stop", h.cfg.VM).CombinedOutput(); err != nil {
			return fmt.Errorf("msb stop: %v: %s", err, out)
		}
		if err := h.waitReady(stopped, 2*time.Minute); err != nil {
			return err
		}
		st, _ := statusOf(h)
		e.Log("after msb stop: vm %s, ready again after %d ms", st, time.Since(stopped).Milliseconds())
		if st != "running" {
			return fmt.Errorf("vm is %q", st)
		}
		_, err := h.run("down")
		return err
	})
	e.Step("no-file-outside-state-dir", func() error {
		var changed []string
		for _, d := range watched() {
			if _, err := os.Stat(d); err != nil {
				continue
			}
			out, _ := exec.Command("find", d, "-newer", marker.Name()).Output() // permission errors ignored
			for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				if l != "" {
					changed = append(changed, l)
				}
			}
		}
		e.Log("~/.ssh/config hash before=%s after=%s", hashBefore, sshConfigHash())
		if len(changed) > 0 || hashBefore != sshConfigHash() {
			return fmt.Errorf("changed outside the state dir: %v", changed)
		}
		e.Log("no change in %v", watched())
		return nil
	})
}

func statusOf(h *host) (string, error) {
	v, err := h.vm()
	if err != nil {
		return "", err
	}
	defer v.Close()
	return v.Status(bg)
}
