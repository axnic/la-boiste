package integration

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// cmdTimeout bounds one short command in the guest.
const cmdTimeout = 30 * time.Second

// installTimeout bounds an apk installation in the guest.
const installTimeout = 3 * time.Minute

// startTimeout bounds the creation and the deletion of a micro-VM.
const startTimeout = 3 * time.Minute

// namedStep is one numbered step of an experimentation.
type namedStep struct {
	name string
	fn   func() error
}

// runChain runs the steps in order. After the first FAIL, the remaining steps
// are recorded as SKIP. It reports whether every step passed.
func runChain(e *experiment.E, steps []namedStep) bool {
	for i, s := range steps {
		if e.Step(s.name, s.fn) != nil {
			skipChain(e, "not run: "+s.name+" failed", steps[i+1:])
			return false
		}
	}
	return true
}

// skipChain records each step as SKIP with the same reason.
func skipChain(e *experiment.E, reason string, steps []namedStep) {
	for _, s := range steps {
		e.Skip(s.name, reason)
	}
}

// measureBool records a boolean measure as 1 or 0.
func measureBool(e *experiment.E, name string, ok bool) {
	v := 0.0
	if ok {
		v = 1
	}
	e.Measure(name, v, "bool")
}

// measured records err as the boolean measure name, then returns err.
func measured(e *experiment.E, name string, err error) error {
	measureBool(e, name, err == nil)
	return err
}

// createVM creates and starts a micro-VM with the lab defaults and o.
func createVM(e *experiment.E, o lab.Options) (*lab.VM, error) {
	ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
	defer cancel()
	return lab.Create(ctx, e, o)
}

// deleteVM removes a micro-VM. A failure is logged, so that Teardown goes on.
func deleteVM(e *experiment.E, v *lab.VM) {
	if v == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
	defer cancel()
	if err := v.Delete(ctx); err != nil {
		e.Warn("delete micro-VM: %v", err)
	}
}

// cleanupPrefix removes the micro-VMs whose name starts with prefix, for a
// micro-VM that Teardown could not reach through its handle.
func cleanupPrefix(e *experiment.E, prefix string) {
	if err := lab.CleanupPrefix(e, prefix); err != nil {
		e.Warn("cleanup %s: %v", prefix, err)
	}
}

// removeDir removes a host temporary directory. A failure is logged.
func removeDir(e *experiment.E, dir string) {
	if dir == "" {
		return
	}
	if err := os.RemoveAll(dir); err != nil {
		e.Warn("remove %s: %v", dir, err)
	}
}

// guestRun runs a shell command in the guest and returns its trimmed stdout.
// A non-zero exit code is an error that carries the output.
func guestRun(v *lab.VM, timeout time.Duration, cmd string) (string, error) {
	r, err := v.Exec(context.Background(), cmd, timeout)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("exit %d: %s", r.ExitCode, r.Output())
	}
	return strings.TrimSpace(r.Stdout), nil
}

// apkAdd installs packages in the guest. apk needs network, so a failure is
// returned as it is.
func apkAdd(v *lab.VM, pkgs string) error {
	if _, err := guestRun(v, installTimeout, "apk add --no-cache "+pkgs); err != nil {
		return fmt.Errorf("apk add %s: %w", pkgs, err)
	}
	return nil
}

// makeGuestKey creates a passphrase-less ed25519 key /root/.ssh/<name> in the
// guest and returns its public key line.
func makeGuestKey(v *lab.VM, name string) (string, error) {
	cmd := fmt.Sprintf("mkdir -p /root/.ssh && chmod 700 /root/.ssh && ssh-keygen -q -t ed25519 -N '' -C %s -f /root/.ssh/%s && cat /root/.ssh/%s.pub", name, name, name)
	pub, err := guestRun(v, cmdTimeout, cmd)
	if err != nil {
		return "", fmt.Errorf("guest key %s: %w", name, err)
	}
	return pub, nil
}

// makeKey creates a passphrase-less ed25519 key named name in dir on the host
// and returns the path of the private key.
func makeKey(e *experiment.E, dir, name string) (string, error) {
	path := filepath.Join(dir, name)
	if _, err := e.Exec("ssh-keygen", "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", name, "-f", path); err != nil {
		return "", fmt.Errorf("ssh-keygen %s: %w", name, err)
	}
	return path, nil
}

// freePort returns a TCP port that is free on 127.0.0.1 right now.
func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("free port: %w", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// waitTCP waits until a TCP connection to addr succeeds, for at most d.
func waitTCP(addr string, d time.Duration) error {
	deadline := time.Now().Add(d)
	for {
		c, err := net.DialTimeout("tcp", addr, time.Second)
		if err == nil {
			return c.Close()
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s: %w", addr, err)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// shQuote quotes s for a POSIX shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
