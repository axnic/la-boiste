package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

const (
	t24Principal = "lb-test@example.invalid" // committer identity, and principal of the allowed signers
	t24Remote    = "/remote/r.git"           // bare repository, inside the mount
)

// gitSignConfig configures git in the guest to sign with its SSH key. The
// signature format is ssh (gpg.format), not openpgp.
const gitSignConfig = `git config --global --add safe.directory '*'
git config --global user.name lb-test
git config --global user.email lb-test@example.invalid
git config --global gpg.format ssh
git config --global user.signingkey ` + guestKeyPath + `.pub
git config --global commit.gpgsign true
git --version`

// SignedCommit is experimentation T24: a key of the guest signs a commit, the
// Mac verifies it, and the push reaches a bare repository mounted in the guest.
type SignedCommit struct {
	experiment.Info
	vm     *lab.VM
	shared string // Mac directory mounted at /remote: holds the bare repository
	work   string // Mac directory, not mounted: verification repository and allowed signers
}

var _ = experiment.Register(&SignedCommit{Info: experiment.Info{
	ID: "T24", Name: "signed-commit", Domain: "integration",
	Description: "A guest key signs a commit, the host verifies it, and the push reaches a mounted bare repository.",
}})

// Compile-time checks: a typo in Setup or Teardown would otherwise be ignored.
var (
	_ experiment.Setuper    = (*SignedCommit)(nil)
	_ experiment.Teardowner = (*SignedCommit)(nil)
)

// allowed returns the allowed signers file of the Mac.
func (x *SignedCommit) allowed() string {
	return filepath.Join(x.work, "allowed_signers")
}

// Setup creates the bare repository, starts the guest with it mounted, checks
// that apk reaches the registry (T8), installs git and creates the signing key.
func (x *SignedCommit) Setup(e *experiment.E) error {
	shared, err := hostTemp("lb-t24-")
	if err != nil {
		return err
	}
	x.shared = shared
	work, err := hostTemp("lb-t24-work-")
	if err != nil {
		return err
	}
	x.work = work
	if _, err := e.Exec("git", "git", "init", "-q", "--bare", filepath.Join(shared, "r.git")); err != nil {
		return fmt.Errorf("bare repository: %w", err)
	}
	vm, err := startVM(e, lab.Options{Name: "lb-t24-guest", Mounts: []lab.Mount{{Source: shared, Target: "/remote"}}})
	if err != nil {
		return fmt.Errorf("start guest: %w", err)
	}
	x.vm = vm
	// apk needs the network, which the T8 filter may block: check it before installing.
	if _, err := guestOK(vm, "apk update > /tmp/apk-update.log 2>&1 || { tail -n 3 /tmp/apk-update.log; exit 1; }", pkgTimeout); err != nil {
		return fmt.Errorf("apk unreachable from the guest (see T8): %w", err)
	}
	if err := apkAdd(vm, "git", "openssh-keygen"); err != nil {
		return fmt.Errorf("install git: %w", err)
	}
	if _, err := guestSigningKey(vm, guestKeyPath); err != nil {
		return err
	}
	return nil
}

// Run is the body of T24.
func (x *SignedCommit) Run(e *experiment.E) {
	c := &chain{e: e}
	var sha string // full hash of the commit made in the guest

	c.Step("configure-git-signing", func() error {
		out, err := guestOK(x.vm, gitSignConfig, cmdTimeout)
		if err != nil {
			return err
		}
		e.Log("signature format=ssh signingkey=%s %s", guestKeyPath+".pub", strings.ReplaceAll(strings.TrimSpace(out), "\n", " | "))
		return nil
	})

	c.Step("make-signed-commit", func() error {
		script := `set -e
mkdir -p /w && cd /w
git init -q -b main
echo "lb-t24 $(date +%s)" > f
git add f
git commit -q -m "lb-t24 signed commit"
git rev-parse HEAD
git cat-file commit HEAD | grep -q '^gpgsig ' && echo signed=yes`
		out, err := guestOK(x.vm, script, cmdTimeout)
		if err != nil {
			return err
		}
		sha = strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
		e.Log("commit=%s signed=%v", sha, strings.Contains(out, "signed=yes"))
		return nil
	})

	c.Step("verify-on-host", func() error {
		// Export: the guest public key goes to the allowed signers file. The private key is not read.
		pub, err := guestOK(x.vm, "cat "+guestKeyPath+".pub", cmdTimeout)
		if err != nil {
			return err
		}
		if err := os.WriteFile(x.allowed(), []byte(t24Principal+" "+strings.TrimSpace(pub)+"\n"), 0o600); err != nil {
			return fmt.Errorf("write allowed signers: %w", err)
		}
		// The commit object is copied from the guest into a Mac repository, which
		// then verifies it: the hash must be the one the guest computed.
		raw, err := guestOK(x.vm, "cd /w && git cat-file commit HEAD", cmdTimeout)
		if err != nil {
			return err
		}
		commitFile := filepath.Join(x.work, "commit.txt")
		if err := os.WriteFile(commitFile, []byte(raw), 0o600); err != nil {
			return fmt.Errorf("write commit: %w", err)
		}
		repo := filepath.Join(x.work, "verify")
		if _, err := e.Exec("git", "git", "init", "-q", repo); err != nil {
			return fmt.Errorf("verification repository: %w", err)
		}
		hashed, err := e.Exec("git", "git", "-C", repo, "hash-object", "-t", "commit", "-w", commitFile)
		if err != nil {
			return fmt.Errorf("hash commit: %w", err)
		}
		if got := strings.TrimSpace(hashed); got != sha {
			return fmt.Errorf("commit object differs: guest %s, host %s", sha, got)
		}
		_, err = e.Exec("git", "git", "-C", repo, "-c", "gpg.format=ssh", "-c", "gpg.ssh.allowedSignersFile="+x.allowed(), "verify-commit", sha)
		e.Measure("signature-ok-host", b2f(err == nil), "bool")
		if err != nil {
			return fmt.Errorf("verify-commit on host: %w", err)
		}
		return nil
	})

	c.Step("push-to-bare", func() error {
		out, err := guestOK(x.vm, "cd /w && git remote add origin "+t24Remote+" && git push origin main 2>&1", cmdTimeout)
		e.Measure("push-ok", b2f(err == nil), "bool")
		e.Log("push output=%q", strings.TrimSpace(out))
		return err
	})

	c.Step("check-bare-signature", func() error {
		bare := filepath.Join(x.shared, "r.git")
		head, err := e.Exec("git", "git", "-C", bare, "rev-parse", "main")
		if err != nil {
			return fmt.Errorf("rev-parse main: %w", err)
		}
		if got := strings.TrimSpace(head); got != sha {
			return fmt.Errorf("bare main is %s, guest commit is %s", got, sha)
		}
		_, err = e.Exec("git", "git", "-C", bare, "-c", "gpg.format=ssh", "-c", "gpg.ssh.allowedSignersFile="+x.allowed(), "verify-commit", "main")
		e.Measure("signature-ok-bare", b2f(err == nil), "bool")
		if err != nil {
			return fmt.Errorf("verify-commit in bare repository: %w", err)
		}
		return nil
	})
}

// Teardown removes the micro-VM and both Mac directories, after any outcome.
func (x *SignedCommit) Teardown(e *experiment.E) {
	teardownVMs(e, "lb-t24-")
	removeHostDir(e, x.shared)
	removeHostDir(e, x.work)
}
