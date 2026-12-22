package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// signingKeyPub is the guest path of the public part of the signing key.
const signingKeyPub = "/root/.ssh/signing_key.pub"

// SignedCommit is experimentation T24: a guest key signs a commit, the host
// verifies it, and the push reaches a bare repository mounted in the guest.
type SignedCommit struct {
	experiment.Info
	dir      string  // host temporary directory
	share    string  // host directory mounted at /mnt/share: bare repository and bundle
	allowed  string  // host allowed-signers file, made from the guest public key
	vm       *lab.VM // micro-VM, nil when the creation failed
	pub      string  // guest public key line
	sha      string  // commit made in the guest
	toolsErr error   // git or openssh-keygen missing in the guest: apk needs network
}

var _ = experiment.Register(&SignedCommit{Info: experiment.Info{
	ID: "T24", Name: "signed-commit", Domain: "integration",
	Description: "A guest key signs a commit, the host verifies it, and the push reaches a mounted bare repository.",
}})

var (
	_ experiment.Setuper    = (*SignedCommit)(nil)
	_ experiment.Teardowner = (*SignedCommit)(nil)
)

// Setup creates the bare repository on the host, starts the micro-VM with the
// host directory mounted (SDK mount), and creates the signing key in the
// guest. A missing tool is not a setup error: the steps are then skipped.
func (x *SignedCommit) Setup(e *experiment.E) error {
	dir, err := os.MkdirTemp("", "lb-t24-")
	if err != nil {
		return fmt.Errorf("temp dir: %w", err)
	}
	x.dir = dir
	x.share = filepath.Join(dir, "share")
	if err := os.Mkdir(x.share, 0o755); err != nil {
		return err
	}
	bare := filepath.Join(x.share, "bare.git")
	if _, err := e.Exec("git", "git", "init", "--bare", "-q", bare); err != nil {
		return fmt.Errorf("bare repository: %w", err)
	}
	v, err := createVM(e, lab.Options{
		Name:   "lb-t24-signed",
		Mounts: []lab.Mount{{Source: x.share, Target: "/mnt/share"}},
	})
	if err != nil {
		return err
	}
	x.vm = v
	if err := apkAdd(v, "git openssh-keygen"); err != nil {
		x.toolsErr = err
		e.Warn("tools not installed in the guest: %v", err)
		return nil
	}
	pub, err := makeGuestKey(v, "signing_key")
	if err != nil {
		x.toolsErr = err
		return nil
	}
	x.pub = pub
	return nil
}

// Run is the body of T24.
func (x *SignedCommit) Run(e *experiment.E) {
	steps := []namedStep{
		{"configure-git-signing", func() error { return x.configure(e) }},
		{"make-signed-commit", func() error { return x.commit(e) }},
		{"verify-on-host", func() error { return measured(e, "signature-ok-host", x.verifyOnHost(e)) }},
		{"push-to-bare", func() error { return measured(e, "push-ok", x.push()) }},
		{"check-bare-signature", func() error { return measured(e, "signature-ok-bare", x.checkBare(e)) }},
	}
	if x.toolsErr != nil {
		skipChain(e, "git or openssh-keygen not installed in the guest: "+x.toolsErr.Error(), steps)
		return
	}
	runChain(e, steps)
}

// configure makes the guest sign every commit with its SSH key (git's ssh
// signature format, not GPG).
func (x *SignedCommit) configure(e *experiment.E) error {
	cmd := "git config --global --add safe.directory '*' && git config --global user.name lab && git config --global user.email lab@lab.invalid && " +
		"git config --global init.defaultBranch main && git config --global gpg.format ssh && " +
		"git config --global user.signingkey " + signingKeyPub + " && git config --global commit.gpgsign true"
	if _, err := guestRun(x.vm, cmdTimeout, cmd); err != nil {
		return fmt.Errorf("git config: %w", err)
	}
	e.Log("signature format=ssh key=%s commit.gpgsign=true", signingKeyPub)
	return nil
}

// commit makes a signed commit in a new repository of the guest.
func (x *SignedCommit) commit(e *experiment.E) error {
	out, err := guestRun(x.vm, cmdTimeout, `mkdir -p /work/repo && cd /work/repo && git init -q && echo signed > README && `+
		`git add README && git commit -q -S -m 'lb-t24 signed commit' && git rev-parse HEAD && `+
		`git cat-file commit HEAD | grep -c '^gpgsig'`)
	if err != nil {
		return fmt.Errorf("signed commit: %w", err)
	}
	f := strings.Fields(out)
	if len(f) != 2 || f[1] != "1" {
		return fmt.Errorf("commit without gpgsig header: %q", out)
	}
	x.sha = f[0]
	e.Log("guest commit sha=%s signed=true", x.sha)
	return nil
}

// verifyOnHost exports the guest public key as an allowed-signers file, sends
// the commit to the host as a bundle through the mount, and verifies it there.
func (x *SignedCommit) verifyOnHost(e *experiment.E) error {
	x.allowed = filepath.Join(x.dir, "allowed_signers")
	if err := os.WriteFile(x.allowed, []byte(signer+" "+x.pub+"\n"), 0o600); err != nil {
		return err
	}
	if _, err := guestRun(x.vm, cmdTimeout, "cd /work/repo && git bundle create /mnt/share/t24-commit.bundle main"); err != nil {
		return fmt.Errorf("bundle: %w", err)
	}
	verify := filepath.Join(x.dir, "verify")
	if _, err := e.Exec("git", "git", "init", "-q", verify); err != nil {
		return err
	}
	bundle := filepath.Join(x.share, "t24-commit.bundle")
	if _, err := e.Exec("git", "git", "-C", verify, "fetch", "-q", bundle, "main:refs/heads/check"); err != nil {
		return fmt.Errorf("fetch bundle: %w", err)
	}
	_, err := e.Exec("git", "git", "-C", verify, "-c", "gpg.format=ssh",
		"-c", "gpg.ssh.allowedSignersFile="+x.allowed, "verify-commit", x.sha)
	return err
}

// push pushes the signed commit to the bare repository, through the mount.
func (x *SignedCommit) push() error {
	_, err := guestRun(x.vm, cmdTimeout, "cd /work/repo && git push -q /mnt/share/bare.git main")
	return err
}

// checkBare checks on the host that the bare repository holds the guest commit
// and that its signature verifies.
func (x *SignedCommit) checkBare(e *experiment.E) error {
	bare := filepath.Join(x.share, "bare.git")
	head, err := e.Exec("git", "git", "-C", bare, "rev-parse", "main")
	if err != nil {
		return fmt.Errorf("rev-parse main in bare repository: %w", err)
	}
	if got := strings.TrimSpace(head); got != x.sha {
		return fmt.Errorf("bare main %s is not the guest commit %s", got, x.sha)
	}
	_, err = e.Exec("git", "git", "-C", bare, "-c", "gpg.format=ssh",
		"-c", "gpg.ssh.allowedSignersFile="+x.allowed, "verify-commit", "main")
	return err
}

// Teardown deletes the micro-VMs of T24 and the host temporary directory.
func (x *SignedCommit) Teardown(e *experiment.E) {
	deleteVM(e, x.vm)
	cleanupPrefix(e, "lb-t24-")
	removeDir(e, x.dir)
}

// signer is the principal of the test commits in the allowed-signers file.
const signer = "lab@lab.invalid"
