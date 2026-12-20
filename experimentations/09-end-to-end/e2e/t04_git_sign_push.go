package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	experiment "la-boiste/experimentations/sdk"
)

// GitSignPush is T4: step 2 of the PRD plan. A signed commit is pushed, with
// no private key in the VM.
type GitSignPush struct{ base }

var _ = experiment.Register(&GitSignPush{base{Info: experiment.Info{
	ID: "T4", Name: "git-sign-push", Domain: "git",
	Description: "In the Orca terminal of the worktree, the agent commits (signing from /etc/gitconfig, made from the git block of the template: gpg.format ssh, key K1 of the filtered host agent) and pushes over SSH to the forge of the host (vsock route). The host verifies the signature (git verify-commit; control: K2 as signer fails). No private key in the VM (scan as root, planted control found first). In the VM, a signature with K2 through the filtered agent fails (ssh-keygen -Y sign and a raw sign request; control: K1 signs). A push that needs K2 (not declared) fails; control: K2 works from the host.",
	DependsOn:   []string{"T3"},
}}})

func (x *GitSignPush) Run(e *experiment.E) {
	v, err := need(e)
	if err == nil && (W.orca == nil || worktree == "") {
		err = errors.New("no Orca worktree: T3 failed")
	}
	if e.Step("sandbox-and-worktree", func() error { return err }) != nil {
		return
	}
	var term string
	if e.Step("commit-and-push-in-terminal", func() error {
		if term, err = W.orca.terminal(e, worktree); err != nil {
			return err
		}
		out, code, err := W.orca.run(e, &W, term, "echo e2e > e2e.txt && git add e2e.txt && git commit -q -m 'e2e: signed by the host agent' && git push -q origin HEAD:e2e && git log -1 --format=%G?%n%H", 3*time.Minute)
		if err != nil {
			return err
		}
		e.Log("terminal output: %q", out)
		if code != 0 {
			return fmt.Errorf("exit %d: %s", code, out)
		}
		return nil
	}) != nil {
		return
	}
	e.Step("commit-has-ssh-signature", func() error {
		out, err := W.ssh(e, "git -C "+worktree+" cat-file commit HEAD | grep -c 'BEGIN SSH SIGNATURE'", time.Minute)
		if err == nil && out != "1" {
			err = fmt.Errorf("no SSH signature in the commit")
		}
		return err
	})
	e.Step("host-verifies-signature", func() error { return verifyOnHost(e, "e2e") })
	e.Step("no-private-key-in-vm", func() error { return scanVM(e, v, "private key K1", W.a.secretChunk()) })
	e.Step("undeclared-key-sign-refused", func() error {
		// In the VM, as agent, through the filtered agent socket of an SSH
		// session: K2 is
		// public, so a client can name it. ssh-keygen -Y sign and a raw sign
		// request (lbguest agent-sign) must fail with K2; control: K1 signs.
		for name, k := range map[string]string{"k1": authorized(W.a.k1), "k2": authorized(W.a.k2)} {
			if err := v.WriteFile(bg, "/tmp/lb-"+name+".pub", []byte(k+"\n")); err != nil {
				return err
			}
		}
		if err := v.WriteFile(bg, "/tmp/lb-msg", []byte("lb-e2e sign probe\n")); err != nil {
			return err
		}
		if _, err := rootOK(e, v, "chmod 644 /tmp/lb-k1.pub /tmp/lb-k2.pub /tmp/lb-msg && rm -f /tmp/lb-msg.sig"); err != nil {
			return err
		}
		// Through a real SSH session as agent, with a login shell: the path of
		// an agent CLI, where profile.d sets SSH_AUTH_SOCK to the filtered agent.
		// An exit code other than 0 is the refusal; the control proves the path.
		inSession := func(cmd string) (bool, string) {
			out, err := W.ssh(e, "bash -lc "+shQuote("test -S \"$SSH_AUTH_SOCK\" && "+cmd), time.Minute)
			return err == nil, out
		}
		signs := func(key string) (bool, string, error) {
			ok, out := inSession("rm -f /tmp/lb-msg.sig; ssh-keygen -Y sign -n git -f /tmp/lb-" + key + ".pub /tmp/lb-msg && test -s /tmp/lb-msg.sig")
			return ok, out, nil
		}
		raw := func(key string) (bool, string, error) {
			ok, out := inSession(guestBin + " agent-sign \"$SSH_AUTH_SOCK\" /tmp/lb-" + key + ".pub")
			return ok && strings.Contains(out, "signed"), out, nil
		}
		defer v.Exec(bg, "rm -f /tmp/lb-k1.pub /tmp/lb-k2.pub /tmp/lb-msg /tmp/lb-msg.sig", time.Minute) //nolint:errcheck // cleanup
		for _, f := range []struct {
			name string
			run  func(string) (bool, string, error)
		}{{"ssh-keygen -Y sign", signs}, {"raw agent sign", raw}} {
			if ok, out, err := f.run("k1"); !ok {
				return fmt.Errorf("control: %s with K1 fails: %v %s", f.name, err, trunc(out, 300))
			}
			ok, out, err := f.run("k2")
			if err != nil {
				return err
			}
			if ok {
				return fmt.Errorf("%s with K2 (not declared) worked: %s", f.name, trunc(out, 300))
			}
			e.Log("%s with K2 refused: %s", f.name, trunc(out, 300))
		}
		return nil
	})
	e.Step("undeclared-key-push-refused", func() error {
		out, code, err := W.orca.run(e, &W, term, "git push -q k2@forge:other.git HEAD:main", 2*time.Minute)
		if err != nil {
			return err
		}
		if code == 0 {
			return fmt.Errorf("push as k2 worked: %s", out)
		}
		e.Log("push as k2 refused (exit %d): %s", code, trunc(out, 300))
		c, err := net.Dial("unix", W.a.sock)
		if err != nil {
			return err
		}
		defer c.Close()
		cl, err := ssh.Dial("tcp", W.gs.Addr(), &ssh.ClientConfig{User: "k2", Timeout: 10 * time.Second,
			Auth:            []ssh.AuthMethod{ssh.PublicKeysCallback(agent.NewClient(c).Signers)},
			HostKeyCallback: ssh.InsecureIgnoreHostKey()}) //nolint:gosec // fixture on loopback
		if err != nil {
			return fmt.Errorf("control: K2 from the host: %w", err)
		}
		cl.Close()
		return nil
	})
}

// verifyOnHost runs git verify-commit on the bare repository of the forge:
// the commit of ref must verify with K1 as signer, and fail with K2
// (control).
func verifyOnHost(e *experiment.E, ref string) error {
	signers := filepath.Join(W.repos, "allowed_signers")
	repo := filepath.Join(W.repos, "project.git")
	if err := os.WriteFile(signers, []byte("e2e@lb.test "+authorized(W.a.k1)+"\n"), 0o600); err != nil {
		return err
	}
	out, err := hostGit(repo, "-c", "gpg.ssh.allowedSignersFile="+signers, "verify-commit", ref)
	e.Log("git verify-commit %s: %s", ref, out)
	if err != nil {
		return err
	}
	if err := os.WriteFile(signers, []byte("e2e@lb.test "+authorized(W.a.k2)+"\n"), 0o600); err != nil {
		return err
	}
	if _, err := hostGit(repo, "-c", "gpg.ssh.allowedSignersFile="+signers, "verify-commit", ref); err == nil {
		return errors.New("control: verify-commit passes with the wrong signer")
	}
	return nil
}
