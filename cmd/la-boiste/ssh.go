package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"la-boiste/internal/state"
)

// loginKey makes the login key of the environment, registers it in msb, and
// writes the SSH configuration. It never edits ~/.ssh.
func (e *environment) loginKey() error {
	key := e.dir.F(state.LoginKey)
	if !e.dir.Exists(state.LoginKey) {
		if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "la-boiste:"+e.spec.Name, "-f", key).CombinedOutput(); err != nil {
			return fmt.Errorf("ssh-keygen: %v: %s", err, out)
		}
	}
	if out, err := exec.Command("msb", "ssh", "authorize", "--file", key+".pub").CombinedOutput(); err != nil {
		return fmt.Errorf("msb ssh authorize: %v: %s", err, out)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	user := "root" // a plain image has no "agent" user
	if e.spec.Sandbox.Image.Ref == "" {
		user = "agent" // a built image has
	}
	conf := fmt.Sprintf("Host %s\n  User %s\n  ProxyCommand %q -c %q connect\n  UserKnownHostsFile %q\n  StrictHostKeyChecking accept-new\n  LogLevel ERROR\n  IdentityFile %q\n  IdentitiesOnly yes\n",
		e.spec.Name, user, exe, e.file, e.dir.F("known_hosts"), key)
	return e.dir.WriteFile(state.SSHConfig, []byte(conf))
}

// spawn runs the daemon in its own session, with no terminal. It keeps the
// environment of the CLI (SSH_AUTH_SOCK, the variables of "from: env" sources).
func (e *environment) spawn() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	log, err := os.OpenFile(e.dir.F(state.DaemonLog), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer log.Close()
	cmd := exec.Command(exe, "daemon", string(e.dir))
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func (e *environment) ssh(args []string) error {
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		return err
	}
	argv := append([]string{"ssh", "-F", e.dir.F(state.SSHConfig), e.spec.Name}, args...)
	return syscall.Exec(ssh, argv, os.Environ())
}

func (e *environment) logs(args []string) error {
	tail, err := exec.LookPath("tail")
	if err != nil {
		return err
	}
	return syscall.Exec(tail, append([]string{"tail"}, append(args, e.dir.F(state.DaemonLog))...), os.Environ())
}

// connect is the SSH ProxyCommand. It restarts a dead daemon only while the
// file is the one of the last start, then becomes the msb SSH stream.
func (e *environment) connect() error {
	if alive, _ := e.dir.Alive(); !alive {
		frozen, _ := os.ReadFile(e.dir.F(state.Frozen))
		if !bytes.Equal(frozen, e.json) {
			return fmt.Errorf("%s changed since the last start: run la-boiste start", e.file)
		}
		if err := e.spawn(); err != nil {
			return err
		}
	}
	if err := e.dir.WaitReady(readyWait); err != nil {
		return err
	}
	msb, err := exec.LookPath("msb")
	if err != nil {
		return err
	}
	return syscall.Exec(msb, []string{"msb", "ssh", "serve", "--stdio", e.spec.Name}, os.Environ())
}

// forgetLoginKey removes the public key of the environment from the file of msb.
func (e *environment) forgetLoginKey() {
	pub, err := os.ReadFile(e.dir.F(state.LoginKey) + ".pub")
	f := strings.Fields(string(pub))
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".microsandbox", "ssh", "authorized_keys")
	b, rerr := os.ReadFile(path)
	if err != nil || len(f) < 2 || rerr != nil {
		return
	}
	var keep []string
	for _, l := range strings.Split(string(b), "\n") {
		if !strings.Contains(l, f[1]) {
			keep = append(keep, l)
		}
	}
	os.WriteFile(path, []byte(strings.Join(keep, "\n")), 0o600) //nolint:errcheck // best effort
}
