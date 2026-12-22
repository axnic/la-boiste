package integration

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// Timeouts of the integration experimentations: a hanging VM must not block the run.
const (
	cmdTimeout = 2 * time.Minute // one guest command
	pkgTimeout = 5 * time.Minute // apk add or docker pull, with the registry
	vmTimeout  = 5 * time.Minute // create and start a micro-VM
)

// guestKeyPath is the signing key created in the guest by T23 and T24.
const guestKeyPath = "/root/.ssh/signing_ed25519"

// keyScanCmd lists the guest files that contain a private key marker. It is the
// scan of T12: /proc, /sys and /dev are not searched. It exits with grep's code.
const keyScanCmd = `find / -xdev \( -path /proc -o -path /sys -o -path /dev \) -prune -o -type f -size -1024k -exec grep -l 'PRIVATE KEY' {} + 2>/dev/null`

// chain runs the steps of one experimentation in order. After a FAIL, the
// remaining steps are recorded as SKIP, with the name of the failed step.
type chain struct {
	e      *experiment.E
	failed string
}

// Step runs fn as a named step and records PASS or FAIL.
func (c *chain) Step(name string, fn func() error) {
	if c.failed != "" {
		c.e.Skip(name, "previous step failed: "+c.failed)
		return
	}
	if c.e.Step(name, fn) != nil {
		c.failed = name
	}
}

// Partial records a step that the tool only partly satisfies, by design.
func (c *chain) Partial(name, reason string) {
	if c.failed != "" {
		c.e.Skip(name, "previous step failed: "+c.failed)
		return
	}
	c.e.Partial(name, reason)
}

// b2f converts a bool to a 0 or 1 measure.
func b2f(ok bool) float64 {
	if ok {
		return 1
	}
	return 0
}

// startVM creates and starts a micro-VM, with a deadline.
func startVM(e *experiment.E, o lab.Options) (*lab.VM, error) {
	ctx, cancel := context.WithTimeout(context.Background(), vmTimeout)
	defer cancel()
	return lab.Create(ctx, e, o)
}

// teardownVMs removes the micro-VMs and volumes whose name starts with prefix
// (lb-t<ID>-). It only logs errors: Teardown cannot fail.
func teardownVMs(e *experiment.E, prefix string) {
	if err := lab.CleanupPrefix(e, prefix); err != nil {
		e.Warn("cleanup prefix=%s err=%v", prefix, err)
	}
}

// hostTemp creates a host temporary directory and returns its real path. The
// SDK refuses mount sources under /var, which is a link to /private/var on macOS.
func hostTemp(prefix string) (string, error) {
	dir, err := os.MkdirTemp("", prefix)
	if err != nil {
		return "", fmt.Errorf("temp dir: %w", err)
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("resolve %s: %w", dir, err)
	}
	return real, nil
}

// removeHostDir deletes a directory made by hostTemp. It only logs errors.
func removeHostDir(e *experiment.E, dir string) {
	if dir == "" {
		return
	}
	if err := os.RemoveAll(dir); err != nil {
		e.Warn("remove dir=%s err=%v", dir, err)
	}
}

// freePort returns a TCP port of the Mac that is free at the time of the call.
func freePort() (uint16, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("free port: %w", err)
	}
	defer func() { _ = l.Close() }()
	return uint16(l.Addr().(*net.TCPAddr).Port), nil
}

// guestOK runs cmd in the guest with "sh -c". A non-zero exit code is an error
// that carries the output. It returns the stdout on success.
func guestOK(vm *lab.VM, cmd string, timeout time.Duration) (string, error) {
	r, err := vm.Exec(context.Background(), cmd, timeout)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("guest exit %d: %s", r.ExitCode, r.Output())
	}
	return r.Stdout, nil
}

// apkAdd installs packages in the guest. It needs the network (see the T8 limits).
func apkAdd(vm *lab.VM, pkgs ...string) error {
	cmd := "apk add --no-cache " + strings.Join(pkgs, " ") + " > /tmp/apk.log 2>&1; rc=$?; tail -n 3 /tmp/apk.log; exit $rc"
	_, err := guestOK(vm, cmd, pkgTimeout)
	if err != nil {
		return fmt.Errorf("apk add %s: %w", strings.Join(pkgs, " "), err)
	}
	return nil
}

// guestSigningKey creates an ed25519 key without passphrase at path in the
// guest, and returns its public key line. The private key stays in the guest.
func guestSigningKey(vm *lab.VM, path string) (string, error) {
	cmd := fmt.Sprintf("mkdir -p /root/.ssh && chmod 700 /root/.ssh && rm -f %[1]s %[1]s.pub && ssh-keygen -q -t ed25519 -N '' -C lb-guest -f %[1]s && cat %[1]s.pub", path)
	out, err := guestOK(vm, cmd, cmdTimeout)
	if err != nil {
		return "", fmt.Errorf("create key %s: %w", path, err)
	}
	return strings.TrimSpace(out), nil
}

// newTestKey creates a passphrase-less ed25519 key in dir, and returns its
// private key path and its public key line.
func newTestKey(e *experiment.E, dir, comment string) (string, string, error) {
	key := filepath.Join(dir, "id_"+comment)
	if _, err := e.Exec("ssh-keygen", "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", comment, "-f", key); err != nil {
		return "", "", fmt.Errorf("ssh-keygen: %w", err)
	}
	pub, err := os.ReadFile(key + ".pub")
	if err != nil {
		return "", "", fmt.Errorf("read public key: %w", err)
	}
	return key, strings.TrimSpace(string(pub)), nil
}

// fingerprintOf returns the SHA256 fingerprint found in one line of
// ssh-keygen -l output, or "" when there is none.
func fingerprintOf(line string) string {
	for _, f := range strings.Fields(line) {
		if strings.HasPrefix(f, "SHA256:") {
			return f
		}
	}
	return ""
}

// fingerprintFile returns the fingerprint of a key file on the Mac, or "".
// -P "" prevents a passphrase prompt; an encrypted key then gives "".
func fingerprintFile(e *experiment.E, path string) string {
	out, err := e.Exec("ssh-keygen", "ssh-keygen", "-l", "-f", path, "-P", "")
	if err != nil {
		return ""
	}
	return fingerprintOf(out)
}

// hostPrivateKeys maps the fingerprint of each private key of ~/.ssh to its
// path. The files are only read here: they are never copied anywhere.
func hostPrivateKeys(e *experiment.E) (map[string]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("home dir: %w", err)
	}
	dir := filepath.Join(home, ".ssh")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	keys := map[string]string{}
	for _, ent := range entries {
		name := ent.Name()
		if ent.IsDir() || strings.HasSuffix(name, ".pub") {
			continue
		}
		p := filepath.Join(dir, name)
		data, err := os.ReadFile(p)
		if err != nil || !strings.Contains(string(data), "PRIVATE KEY") {
			continue
		}
		fp := fingerprintFile(e, p)
		if fp == "" {
			fp = fingerprintFile(e, p+".pub") // encrypted key: use its public half
		}
		if fp == "" {
			e.Warn("host private key fingerprint unknown path=%s", p)
			continue
		}
		keys[fp] = p
	}
	return keys, nil
}

// keyFile is a guest file that holds a private key marker. Fingerprint is the
// fingerprint of its key when ssh-keygen can read it, "" otherwise.
type keyFile struct{ Path, Fingerprint string }

// guestKeyFiles lists the guest files that hold a private key marker, with the
// fingerprint of each key that ssh-keygen can read.
func guestKeyFiles(vm *lab.VM) ([]keyFile, error) {
	script := keyScanCmd + ` | while read -r f; do echo "$f|$(ssh-keygen -l -f "$f" -P '' 2>/dev/null)"; done; true`
	r, err := vm.Exec(context.Background(), script, cmdTimeout)
	if err != nil {
		return nil, fmt.Errorf("scan guest keys: %w", err)
	}
	var files []keyFile
	for _, line := range strings.Split(r.Stdout, "\n") {
		path, fp, ok := strings.Cut(line, "|")
		if !ok || path == "" {
			continue
		}
		files = append(files, keyFile{Path: path, Fingerprint: fingerprintOf(fp)})
	}
	return files, nil
}

// sshArgs returns the ssh options of the tests: the given key only, no
// ~/.ssh configuration, no known hosts. extra is appended (target, command).
func sshArgs(port uint16, key string, extra ...string) []string {
	args := []string{"-F", "/dev/null", "-i", key, "-p", strconv.Itoa(int(port)),
		"-o", "IdentitiesOnly=yes", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null", "-o", "ConnectTimeout=5", "-o", "LogLevel=ERROR"}
	return append(args, extra...)
}

// sshCmd runs ssh on the Mac with SSH_AUTH_SOCK removed from its environment,
// so that the user's agent is never used.
func sshCmd(e *experiment.E, args ...string) (string, error) {
	return e.Exec("ssh", "env", append([]string{"-u", "SSH_AUTH_SOCK", "ssh"}, args...)...)
}

// errNoGuestKey is returned when the key scan finds nothing where a key is expected.
var errNoGuestKey = errors.New("no private key file found in the guest: the scan or the signing key is broken")
