package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// KeeperKillRevive is T11: with keeper and daemon dead, the next SSH
// connection (ProxyCommand lbhost connect) starts them again.
type KeeperKillRevive struct{ base }

var _ = experiment.Register(&KeeperKillRevive{base{Info: experiment.Info{
	ID: "T11", Name: "keeper-kill-revive", Domain: "lifecycle",
	Description: "kill -9 of the keeper and the daemon: nothing restarts by itself. Then `ssh -F <state>/ssh_config <vm> true` (ProxyCommand lbhost connect) starts the keeper and the daemon again and the SSH session works (throwaway key, authorized in microsandbox for the test only). The ssh has no registry password: the daemon skips that registry and starts.",
}}})

func (x *KeeperKillRevive) Run(e *experiment.E) {
	// One private registry: its password is in the environment of `up` only.
	// The ssh that revives the keeper does not have it (as after a reboot).
	h, err := x.newHost(e, "t11", Config{Registry: &RegConf{Port: portRegistry, Registries: []RegEntry{{
		Host: privateHost, URL: "https://127.0.0.1:1", Username: privateUser, PasswordEnv: privatePWEnv}}}})
	if err == nil {
		h.env = append(h.env, privatePWEnv+"=lbpw-t11")
		_, err = h.up(e)
	}
	if e.Step("start-all", func() error { return err }) != nil {
		return
	}
	key := h.f("id_t11")
	if e.Step("throwaway-key", func() error {
		if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "lb-hc-t11", "-f", key).CombinedOutput(); err != nil {
			return fmt.Errorf("%v: %s", err, out)
		}
		pub, err := os.ReadFile(key + ".pub")
		if err != nil {
			return err
		}
		if out, err := exec.Command("msb", "ssh", "authorize", "--file", key+".pub").CombinedOutput(); err != nil {
			return fmt.Errorf("msb ssh authorize: %v: %s", err, out)
		}
		x.onCleanup(func() { removeAuthorized(e, strings.TrimSpace(string(pub))) })
		return nil
	}) != nil {
		return
	}
	if e.Step("kill-keeper-and-daemon", func() error {
		_, kp := h.held("keeper.lock")
		_, dp := h.held("daemon.lock")
		e.Log("keeper pid=%d daemon pid=%d", kp, dp)
		if err := kill9(kp); err != nil {
			return err
		}
		return kill9(dp)
	}) != nil {
		return
	}
	e.Step("nothing-restarts", func() error {
		time.Sleep(backoffMax + 2*time.Second)
		for _, l := range []string{"keeper.lock", "daemon.lock"} {
			if ok, pid := h.held(l); ok {
				return fmt.Errorf("%s held by %d", l, pid)
			}
		}
		e.Log("vm process after the kill: %d (a detached VM keeps running)", vmPID(h.cfg.VM))
		return nil
	})
	e.Step("connect-revives", func() error {
		conf, err := os.ReadFile(h.f("ssh_config"))
		if err != nil {
			return err
		}
		e.Log("ssh_config:\n%s", conf)
		start := time.Now()
		if os.Getenv(privatePWEnv) != "" {
			return fmt.Errorf("%s is set in the test process", privatePWEnv)
		}
		cmd := exec.Command("ssh", "-F", h.f("ssh_config"), "-i", key, "-o", "IdentitiesOnly=yes", "-o", "IdentityAgent=none",
			"-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=no", "-o", "ConnectTimeout=200", h.cfg.VM, "echo lb-ssh-ok")
		out, err := cmd.CombinedOutput()
		e.Log("ssh exit=%v after %d ms out=%q", err, time.Since(start).Milliseconds(), trunc(string(out), 400))
		e.Measure("ssh-revive", float64(time.Since(start).Milliseconds()), "ms")
		if err != nil || !strings.Contains(string(out), "lb-ssh-ok") {
			return fmt.Errorf("ssh: %v: %s", err, trunc(string(out), 300))
		}
		return nil
	})
	e.Step("keeper-and-daemon-back", func() error {
		for _, l := range []string{"keeper.lock", "daemon.lock"} {
			if ok, _ := h.held(l); !ok {
				return fmt.Errorf("%s not held", l)
			}
		}
		return nil
	})
	e.Step("services-back", func() error {
		_, err := x.servicesBackWithin(e, h, time.Now(), 30*time.Second)
		return err
	})
	e.Step("registry-skipped-without-password", func() error {
		w := "registry " + privateHost + ": " + privatePWEnv + " is not set: registry skipped"
		if !strings.Contains(h.log(), w) {
			return fmt.Errorf("no %q in keeper.log", w)
		}
		e.Log("revived daemon without the password: %q", w)
		return nil
	})
}

// removeAuthorized removes one key line from the microsandbox SSH
// authorization file (no msb command removes a key).
func removeAuthorized(e *experiment.E, pub string) {
	home, _ := os.UserHomeDir()
	p := filepath.Join(home, ".microsandbox", "ssh", "authorized_keys")
	b, err := os.ReadFile(p)
	if err != nil {
		e.Warn("cleanup: %v", err)
		return
	}
	var keep []string
	f := strings.Fields(pub)
	for _, l := range strings.Split(string(b), "\n") {
		if len(f) >= 2 && strings.Contains(l, f[1]) {
			continue
		}
		keep = append(keep, l)
	}
	if err := os.WriteFile(p, []byte(strings.Join(keep, "\n")), 0o600); err != nil {
		e.Warn("cleanup: %v", err)
	}
}
