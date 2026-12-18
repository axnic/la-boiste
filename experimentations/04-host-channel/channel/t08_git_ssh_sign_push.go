package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// GitSSHSignPush is T8: a commit signed with an SSH key of the host agent,
// verified on the host, and pushed over SSH through the filtered agent.
type GitSSHSignPush struct{ base }

var _ = experiment.Register(&GitSSHSignPush{base{Info: experiment.Info{
	ID: "T8", Name: "git-ssh-sign-push", Domain: "git",
	Description: "In the VM: clone, commit signed with gpg.format=ssh and K1 (through the filtered agent), push over SSH to a fixture git server of the host (reached through a vsock route). The host verifies the signature with git verify-commit. No private key in the VM. A push as a user that needs K2 fails (control: K2 works from the host).",
}}})

func (x *GitSSHSignPush) Run(e *experiment.E) {
	var a *testAgent
	var gs *gitServer
	var v *vm.VM
	var repos string
	if e.Step("start-fixtures", func() (err error) {
		if a, err = x.newTestAgent(); err != nil {
			return err
		}
		if repos, err = os.MkdirTemp("", "lb-hc-git-"); err != nil {
			return err
		}
		x.onCleanup(func() { os.RemoveAll(repos) })
		for _, r := range []string{"repo.git", "other.git"} {
			if out, err := exec.Command("git", "init", "-q", "--bare", "-b", "main", filepath.Join(repos, r)).CombinedOutput(); err != nil {
				return fmt.Errorf("git init: %v: %s", err, out)
			}
		}
		if gs, err = startGitServer(repos, a.k1, a.k2, func(f string, x ...any) { e.Log(f, x...) }); err != nil {
			return err
		}
		x.onCleanup(gs.Close)
		return nil
	}) != nil {
		return
	}
	if e.Step("start-vm", func() (err error) {
		h, err := x.newHost(e, "t8", Config{
			Agent: &AgentConf{Port: portAgent, Source: a.sock, Allow: []string{authorized(a.k1)}},
			TCP:   []TCPConf{{Name: "git", Port: portGit, Target: gs.Addr()}},
		})
		if err != nil {
			return err
		}
		v, err = h.up(e)
		return err
	}) != nil {
		return
	}
	env := agentEnv + fmt.Sprintf("export GIT_SSH_COMMAND=\"ssh -o ProxyCommand='%s stdio %d' -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR\"; ", guestBin, portGit)
	if e.Step("clone-and-commit", func() error {
		_, err := x.vmOK(e, v, env+"rm -rf /tmp/w && git clone -q git@fixture:repo.git /tmp/w && cd /tmp/w && "+
			"git config user.name lb && git config user.email lb@test && git config gpg.format ssh && "+
			"git config user.signingkey "+shQuote("key::"+authorized(a.k1))+" && git config commit.gpgsign true && "+
			"echo lb > f && git add f && git commit -q -m 'signed by the host agent'")
		return err
	}) != nil {
		return
	}
	e.Step("commit-is-signed", func() error {
		out, err := x.vmOK(e, v, "cd /tmp/w && git cat-file commit HEAD | grep -c 'BEGIN SSH SIGNATURE'")
		if err == nil && strings.TrimSpace(out) != "1" {
			err = fmt.Errorf("no SSH signature in the commit")
		}
		return err
	})
	if e.Step("push-over-ssh", func() error {
		_, err := x.vmOK(e, v, env+"cd /tmp/w && git push -q origin HEAD:main")
		return err
	}) != nil {
		return
	}
	e.Step("verify-on-host", func() error {
		signers := filepath.Join(repos, "allowed_signers")
		if err := os.WriteFile(signers, []byte("lb@test "+authorized(a.k1)+"\n"), 0o600); err != nil {
			return err
		}
		out, err := exec.Command("git", "-C", filepath.Join(repos, "repo.git"), "-c", "gpg.ssh.allowedSignersFile="+signers, "verify-commit", "main").CombinedOutput()
		e.Log("git verify-commit main: %s", strings.TrimSpace(string(out)))
		if err != nil {
			return fmt.Errorf("verify-commit: %v: %s", err, out)
		}
		// Control: with K2 as the only allowed signer, the check fails.
		if err := os.WriteFile(signers, []byte("lb@test "+authorized(a.k2)+"\n"), 0o600); err != nil {
			return err
		}
		if err := exec.Command("git", "-C", filepath.Join(repos, "repo.git"), "-c", "gpg.ssh.allowedSignersFile="+signers, "verify-commit", "main").Run(); err == nil {
			return fmt.Errorf("control: verify-commit passes with the wrong signer")
		}
		return nil
	})
	e.Step("no-key-in-vm", func() error { return x.scanVM(e, v, "private key K1", a.secretChunk()) })
	e.Step("undeclared-key-push-refused", func() error {
		if _, err := x.vmFails(e, v, env+"cd /tmp/w && git push -q k2@fixture:other.git HEAD:main"); err != nil {
			return err
		}
		// Control: from the host, K2 of the source agent opens a session as k2.
		c, err := net.Dial("unix", a.sock)
		if err != nil {
			return err
		}
		defer c.Close()
		cl, err := ssh.Dial("tcp", gs.Addr(), &ssh.ClientConfig{User: "k2", Timeout: 10 * time.Second,
			Auth:            []ssh.AuthMethod{ssh.PublicKeysCallback(agent.NewClient(c).Signers)},
			HostKeyCallback: ssh.InsecureIgnoreHostKey()}) //nolint:gosec // fixture on loopback
		if err != nil {
			return fmt.Errorf("control: K2 from the host: %w", err)
		}
		cl.Close()
		return nil
	})
}
