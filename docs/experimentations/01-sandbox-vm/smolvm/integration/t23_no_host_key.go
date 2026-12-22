package integration

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// NoHostKey is experimentation T23: the guest holds only keys created in the
// guest, and no private key of the host.
type NoHostKey struct {
	experiment.Info
	vm         *lab.VM
	hostFPs    map[string]string // host private key file name -> SHA256 fingerprint
	unreadable []string          // host private keys that need a passphrase: not compared
}

var _ = experiment.Register(&NoHostKey{Info: experiment.Info{
	ID: "T23", Name: "no-host-key", Domain: "integration",
	Description: "The guest contains only keys created in the guest, and no private key of the host.",
}})

var (
	_ experiment.Setuper    = (*NoHostKey)(nil)
	_ experiment.Teardowner = (*NoHostKey)(nil)
)

// Setup starts the micro-VM and reads the fingerprints of the private keys in
// ~/.ssh. The host is only read; no key content goes to the guest.
func (x *NoHostKey) Setup(e *experiment.E) error {
	v, err := createVM(e, lab.Options{Name: "lb-t23-nohost"})
	if err != nil {
		return err
	}
	x.vm = v
	x.hostFPs, x.unreadable, err = hostPrivateKeys(e)
	return err
}

// Run is the body of T23.
func (x *NoHostKey) Run(e *experiment.E) {
	if e.Step("create-signing-key", x.createKey) != nil {
		e.Skip("check-no-host-key", "not run: create-signing-key failed")
		return
	}
	x.check(e)
}

// createKey creates the signing key in the guest. ssh-keygen comes from apk,
// which needs network.
func (x *NoHostKey) createKey() error {
	if err := apkAdd(x.vm, "openssh-keygen"); err != nil {
		return err
	}
	_, err := makeGuestKey(x.vm, "signing_key")
	return err
}

// check compares the host fingerprints with every private key file of the
// guest. Keys that need a passphrase cannot be compared: that makes the step
// Partial, not a PASS.
func (x *NoHostKey) check(e *experiment.E) {
	matches, guestKeys, err := x.compare(e)
	e.Measure("host-keys-in-guest", float64(matches), "count")
	e.Measure("guest-keys", float64(guestKeys), "count")
	verdict := func() error {
		switch {
		case err != nil:
			return err
		case matches > 0:
			return fmt.Errorf("%d private key(s) of the host found in the guest", matches)
		case guestKeys < 1:
			return errors.New("no private key in the guest: the signing key was not found")
		}
		return nil
	}
	if verdict() == nil && len(x.unreadable) > 0 {
		e.Partial("check-no-host-key", fmt.Sprintf("%d host private key(s) need a passphrase, not compared: %s",
			len(x.unreadable), strings.Join(x.unreadable, ", ")))
		return
	}
	e.Step("check-no-host-key", verdict)
}

// compare returns how many host keys match a guest key file, and how many
// guest key files give a public key.
func (x *NoHostKey) compare(e *experiment.E) (matches, guestKeys int, err error) {
	files, err := guestKeyFiles(x.vm)
	if err != nil {
		return 0, 0, err
	}
	for _, f := range files {
		pub, err := guestRun(x.vm, cmdTimeout, "ssh-keygen -y -P '' -f "+shQuote(f))
		if err != nil {
			e.Warn("guest file is not a readable key file=%s err=%v", f, err)
			continue
		}
		fp, err := fingerprint(pub)
		if err != nil {
			e.Warn("guest key file=%s err=%v", f, err)
			continue
		}
		guestKeys++
		for name, host := range x.hostFPs {
			if fp == host {
				matches++
				e.Warn("host key in guest file=%s host_key=%s fingerprint=%s", f, name, fp)
			}
		}
	}
	return matches, guestKeys, nil
}

// Teardown deletes the micro-VMs of T23.
func (x *NoHostKey) Teardown(e *experiment.E) {
	deleteVM(e, x.vm)
	cleanupPrefix(e, "lb-t23-")
}

// hostPrivateKeys returns the SHA256 fingerprints of the private keys in
// ~/.ssh, by name. It reads the directory and asks ssh-keygen for the public
// part; the keys stay on the host. Keys that need a passphrase are returned
// by name, not as an error.
func hostPrivateKeys(e *experiment.E) (map[string]string, []string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, nil, err
	}
	dir := filepath.Join(home, ".ssh")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", dir, err)
	}
	fps := map[string]string{}
	var unreadable []string
	for _, de := range entries {
		if !de.Type().IsRegular() || strings.HasSuffix(de.Name(), ".pub") {
			continue
		}
		path := filepath.Join(dir, de.Name())
		data, err := os.ReadFile(path)
		if err != nil || !bytes.Contains(data, []byte("PRIVATE KEY")) {
			continue
		}
		pub, err := e.Exec("ssh-keygen", "ssh-keygen", "-y", "-P", "", "-f", path)
		if err != nil {
			unreadable = append(unreadable, de.Name())
			continue
		}
		fp, err := fingerprint(pub)
		if err != nil {
			return nil, nil, fmt.Errorf("host key %s: %w", de.Name(), err)
		}
		fps[de.Name()] = fp
		e.Log("host private key read name=%s fingerprint=%s", de.Name(), fp)
	}
	return fps, unreadable, nil
}

// guestKeyFiles lists the files of the guest that contain a private key.
func guestKeyFiles(v *lab.VM) ([]string, error) {
	out, err := guestRun(v, cmdTimeout, "grep -rlI 'PRIVATE KEY' /root /home /etc /tmp /var 2>/dev/null; true")
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

// fingerprint returns the SHA256 fingerprint of an OpenSSH public key line, in
// the form ssh-keygen -l prints.
func fingerprint(pubLine string) (string, error) {
	f := strings.Fields(pubLine)
	if len(f) < 2 {
		return "", fmt.Errorf("not a public key line: %q", pubLine)
	}
	blob, err := base64.StdEncoding.DecodeString(f[1])
	if err != nil {
		return "", fmt.Errorf("public key blob: %w", err)
	}
	sum := sha256.Sum256(blob)
	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:]), nil
}
