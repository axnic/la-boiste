package scenario

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// Names and paths of T27. Every micro-VM and volume name starts with t27Prefix,
// so that CleanupPrefix removes them all.
const (
	t27Prefix  = "lb-t27-"
	t27Volume  = "lb-t27-vol"
	t27VM1     = "lb-t27-vm1"
	t27VM2     = "lb-t27-vm2"
	t27Temp    = "/tmp/lb-t27-temp.txt"  // temporary filesystem: must be lost
	t27Persist = "/data/lb-t27-keep.txt" // named volume (mounted at /data): must stay
	t27Content = "persisted"
	t27MemMiB  = 4096 // 4 GB, as in the scenario
	guestDir   = "/data"
)

// Timeouts: a hanging micro-VM must not block the run.
const (
	opTimeout  = 3 * time.Minute // one SDK call on a VM
	cmdTimeout = 2 * time.Minute // one guest command
	pkgTimeout = 5 * time.Minute // apk add, with the registry
)

// sshdInstall installs sshd in the guest, allows key login for root and TCP
// forwarding, and starts it. It is the same as in T22: sshd lives in the
// image, so a rebuilt micro-VM must install it again.
const sshdInstall = `apk add --no-cache openssh-server openssh-keygen > /tmp/apk.log 2>&1 || { tail -n 3 /tmp/apk.log; exit 1; }
ssh-keygen -A >/dev/null
sed -i -e '/^#\?PermitRootLogin/d' -e '/^#\?AllowTcpForwarding/d' -e '/^#\?PubkeyAuthentication/d' /etc/ssh/sshd_config
printf 'PermitRootLogin prohibit-password\nAllowTcpForwarding yes\nPubkeyAuthentication yes\n' >> /etc/ssh/sshd_config
mkdir -p /root/.ssh && chmod 700 /root/.ssh
/usr/sbin/sshd -E /tmp/sshd.log -o LogLevel=DEBUG1
echo sshd started`

// WorkspaceRebuild is experimentation T27: a 4 GB micro-VM with a named volume
// is destroyed and recreated. The temporary files are gone, the volume data and
// the SSH access work again.
type WorkspaceRebuild struct {
	experiment.Info
	dir       string    // host temporary directory of the test key
	key       string    // private key path of the test key (Mac only)
	pub       string    // public key line of the test key
	vm        *lab.VM   // current micro-VM
	port      uint16    // host port published to guest port 22 for the current micro-VM
	destroyAt time.Time // start of destroy-vm, for rebuild-ms
}

var _ = experiment.Register(&WorkspaceRebuild{Info: experiment.Info{
	ID:          "T27",
	Name:        "workspace-rebuild",
	Domain:      "scenario",
	Description: "A 4 GB micro-VM with a named volume is destroyed and recreated: temporary data is gone, persistent data and SSH stay.",
}})

// Compile-time checks: a typo in a hook name would otherwise be ignored.
var (
	_ experiment.Setuper    = (*WorkspaceRebuild)(nil)
	_ experiment.Teardowner = (*WorkspaceRebuild)(nil)
)

// Setup checks the runtime, removes leftovers of an earlier crashed run and
// creates the test key on the Mac.
func (x *WorkspaceRebuild) Setup(e *experiment.E) error {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	if err := lab.Ready(ctx, e); err != nil {
		return err
	}
	if err := lab.CleanupPrefix(e, t27Prefix); err != nil {
		e.Warn("cleanup before run prefix=%s err=%v", t27Prefix, err)
	}
	dir, err := os.MkdirTemp("", t27Prefix)
	if err != nil {
		return fmt.Errorf("temp dir: %w", err)
	}
	x.dir = dir
	key := filepath.Join(dir, "id_lb-t27")
	if _, err := e.Exec("ssh-keygen", "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "lb-t27", "-f", key); err != nil {
		return fmt.Errorf("ssh-keygen: %w", err)
	}
	pub, err := os.ReadFile(key + ".pub")
	if err != nil {
		return fmt.Errorf("read public key: %w", err)
	}
	x.key, x.pub = key, strings.TrimSpace(string(pub))
	return nil
}

// Run is the body of T27.
func (x *WorkspaceRebuild) Run(e *experiment.E) {
	c := &chain{e: e}
	c.Step("start-4g-with-volume", func() error { return x.start(e) })
	c.Step("write-temp-and-volume-files", func() error { return x.write() })
	c.Step("check-ssh-before", func() error { return x.checkSSHBefore(e) })
	c.Step("destroy-vm", func() error { return x.destroy() })
	c.Step("recreate-with-volume", func() error { return x.recreate(e) })
	c.Step("check-temp-gone", func() error { return x.checkTempGone(e) })
	c.Step("check-persistent-kept", func() error { return x.checkPersistent(e) })
	c.Step("check-ssh-again", func() error { return x.checkSSHAgain(e) })
}

// Teardown removes the micro-VMs and the volume of T27, then the host key directory.
func (x *WorkspaceRebuild) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, t27Prefix); err != nil {
		e.Warn("teardown cleanup prefix=%s err=%v", t27Prefix, err)
	}
	if x.dir != "" {
		if err := os.RemoveAll(x.dir); err != nil {
			e.Warn("remove dir=%s err=%v", x.dir, err)
		}
	}
}

// start creates the volume, then the first micro-VM with 4 GB and the volume
// mounted at /data. Port 22 is published now, because the SDK publishes ports
// at creation only.
func (x *WorkspaceRebuild) start(e *experiment.E) error {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	if err := lab.CreateVolume(ctx, e, t27Volume); err != nil {
		return err
	}
	port, err := freePort()
	if err != nil {
		return err
	}
	vm, err := lab.Create(ctx, e, lab.Options{
		Name:      t27VM1,
		MemoryMiB: t27MemMiB,
		Mounts:    []lab.Mount{{Source: t27Volume, Target: guestDir, Named: true}},
		Ports:     []lab.Port{{Host: port, Guest: 22}},
	})
	if err != nil {
		return err
	}
	x.vm, x.port = vm, port
	if mem, err := vm.Memory(ctx); err == nil {
		e.Log("guest memory total_mib=%d available_mib=%d", mem.TotalMiB, mem.AvailableMiB)
	} else {
		e.Warn("guest memory unavailable: %v", err)
	}
	return nil
}

// write puts a file in /tmp (temporary) and a file in the volume (persistent).
func (x *WorkspaceRebuild) write() error {
	if _, err := guestOK(x.vm, "echo temp-data > "+t27Temp+" && test -s "+t27Temp, cmdTimeout); err != nil {
		return fmt.Errorf("write temporary file: %w", err)
	}
	if _, err := guestOK(x.vm, "echo "+t27Content+" > "+t27Persist+" && sync", cmdTimeout); err != nil {
		return fmt.Errorf("write volume file: %w", err)
	}
	return nil
}

// checkSSHBefore installs sshd and the test key in the guest, then checks a key login.
func (x *WorkspaceRebuild) checkSSHBefore(e *experiment.E) error {
	if err := x.provisionSSH(); err != nil {
		e.Measure("ssh-before", 0, "bool")
		return err
	}
	_, err := x.sshLogin(e, 60*time.Second)
	e.Measure("ssh-before", b2f(err == nil), "bool")
	return err
}

// destroy destroys the micro-VM. The volume must stay in the SDK list.
func (x *WorkspaceRebuild) destroy() error {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	x.destroyAt = time.Now()
	if err := x.vm.Delete(ctx); err != nil {
		return err
	}
	x.vm = nil
	ok, err := volumeExists(ctx, t27Volume)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("volume %s was removed with the micro-VM", t27Volume)
	}
	return nil
}

// recreate starts a new micro-VM with the same volume and a new host port. The
// measure rebuild-ms runs from the start of destroy-vm until the guest answers.
func (x *WorkspaceRebuild) recreate(e *experiment.E) error {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	port, err := freePort()
	if err != nil {
		return err
	}
	vm, err := lab.Create(ctx, e, lab.Options{
		Name:      t27VM2,
		MemoryMiB: t27MemMiB,
		Mounts:    []lab.Mount{{Source: t27Volume, Target: guestDir, Named: true}},
		Ports:     []lab.Port{{Host: port, Guest: 22}},
	})
	if err != nil {
		return err
	}
	x.vm, x.port = vm, port
	if _, err := guestOK(vm, "true", cmdTimeout); err != nil {
		return fmt.Errorf("guest not ready after recreate: %w", err)
	}
	e.Measure("rebuild-ms", ms64(time.Since(x.destroyAt)), "ms")
	return nil
}

// checkTempGone checks that the file of /tmp did not survive the destroy.
func (x *WorkspaceRebuild) checkTempGone(e *experiment.E) error {
	r, err := sh(x.vm, "test -e "+t27Temp)
	if err != nil {
		e.Measure("temp-gone", 0, "bool")
		return err
	}
	gone := r.ExitCode != 0
	e.Measure("temp-gone", b2f(gone), "bool")
	if !gone {
		return fmt.Errorf("temporary file %s survived the rebuild", t27Temp)
	}
	return nil
}

// checkPersistent checks that the volume file has the content written before the destroy.
func (x *WorkspaceRebuild) checkPersistent(e *experiment.E) error {
	r, err := sh(x.vm, "cat "+t27Persist)
	if err != nil {
		e.Measure("persistent-kept", 0, "bool")
		return err
	}
	kept := r.ExitCode == 0 && strings.TrimSpace(r.Stdout) == t27Content
	e.Measure("persistent-kept", b2f(kept), "bool")
	if !kept {
		return fmt.Errorf("volume file missing or changed after rebuild: exit=%d out=%q", r.ExitCode, r.Output())
	}
	return nil
}

// checkSSHAgain reinstalls sshd (it is in the image, not in the volume) and
// checks a key login to the new micro-VM.
func (x *WorkspaceRebuild) checkSSHAgain(e *experiment.E) error {
	if err := x.provisionSSH(); err != nil {
		e.Measure("ssh-after", 0, "bool")
		return err
	}
	_, err := x.sshLogin(e, 60*time.Second)
	e.Measure("ssh-after", b2f(err == nil), "bool")
	return err
}

// provisionSSH installs sshd in the current guest and authorizes the test key.
func (x *WorkspaceRebuild) provisionSSH() error {
	if _, err := guestOK(x.vm, sshdInstall, pkgTimeout); err != nil {
		return fmt.Errorf("install sshd: %w", err)
	}
	install := fmt.Sprintf("printf '%%s\\n' '%s' > /root/.ssh/authorized_keys && chmod 600 /root/.ssh/authorized_keys", x.pub)
	if _, err := guestOK(x.vm, install, cmdTimeout); err != nil {
		return fmt.Errorf("install public key: %w", err)
	}
	return nil
}

// sshLogin retries a key login to the current micro-VM until it works or timeout
// passes. It returns the time of the first success.
func (x *WorkspaceRebuild) sshLogin(e *experiment.E, timeout time.Duration) (time.Duration, error) {
	start := time.Now()
	for {
		out, err := sshCmd(e, sshArgs(x.port, x.key, "root@127.0.0.1", "echo ok")...)
		if err == nil && strings.HasPrefix(out, "ok") {
			return time.Since(start), nil
		}
		if time.Since(start) >= timeout {
			return 0, fmt.Errorf("ssh login not ready after %s: %w", timeout, err)
		}
		time.Sleep(time.Second)
	}
}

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

// sh runs a shell command in the guest and returns its result. A non-zero exit
// code is not an error.
func sh(vm *lab.VM, cmd string) (lab.Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	return vm.Exec(ctx, cmd, cmdTimeout)
}

// guestOK runs a shell command in the guest and fails on a non-zero exit code.
// It returns the stdout on success.
func guestOK(vm *lab.VM, cmd string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	r, err := vm.Exec(ctx, cmd, timeout)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("guest exit %d: %s", r.ExitCode, r.Output())
	}
	return r.Stdout, nil
}

// volumeExists reports whether the SDK still lists the named volume.
func volumeExists(ctx context.Context, name string) (bool, error) {
	vols, err := ms.ListVolumes(ctx)
	if err != nil {
		return false, fmt.Errorf("list volumes: %w", err)
	}
	for _, v := range vols {
		if v.Name() == name {
			return true, nil
		}
	}
	return false, nil
}

// sshArgs returns the ssh options of the test: the given key only, no ~/.ssh
// configuration, no known hosts. extra is appended (target, command).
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

// freePort returns a TCP port of the Mac that is free at the time of the call.
func freePort() (uint16, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("free port: %w", err)
	}
	defer func() { _ = l.Close() }()
	return uint16(l.Addr().(*net.TCPAddr).Port), nil
}

// b2f converts a bool to a 0 or 1 measure.
func b2f(ok bool) float64 {
	if ok {
		return 1
	}
	return 0
}

// ms64 converts a duration to fractional milliseconds.
func ms64(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
