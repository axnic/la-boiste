package scenario

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// WorkspaceRebuild is experimentation T27: a 4 GB micro-VM with a named volume
// is destroyed and created again. The temporary data is gone, the persistent
// data and SSH come back.
type WorkspaceRebuild struct {
	experiment.Info
	dir     string // host temporary directory: SSH key, public key, bind mount stand-in
	vol     string // host directory mounted as /data when named volumes are not available
	pubKey  string // public key authorized in the guest
	sshPort int    // host port published on guest port 22
	t0      time.Time
}

var _ = experiment.Register(&WorkspaceRebuild{Info: experiment.Info{
	ID: "T27", Name: "workspace-rebuild", Domain: "scenario",
	Description: "A 4 GB micro-VM with a named volume is destroyed and recreated: temporary data is gone, persistent data and SSH stay.",
}})

var (
	_ experiment.Setuper    = (*WorkspaceRebuild)(nil)
	_ experiment.Teardowner = (*WorkspaceRebuild)(nil)
)

const (
	t27VM      = "lb-t27-vm"
	t27Vol     = "lb-t27-vol"
	t27Prefix  = "lb-t27-"
	t27MemMiB  = 4096
	t27Data    = "/data"
	t27TempF   = "/tmp/t27-temp.txt"
	t27KeptF   = t27Data + "/t27-persistent.txt"
	t27TempTxt = "t27-temp"
	t27KeptTxt = "t27-persistent"
	t27NetHost = "cdn.alpinelinux.org" // host of /etc/apk/repositories in the image
	// apkHTTP installs packages over HTTP, as the old smolvm code did.
	t27Apk = "sed -i 's#https://#http://#' /etc/apk/repositories && apk add --no-cache openssh-server"
)

// volumesSupported reports whether named volumes can work on this host. They
// are Linux-only in smolvm (see the SDK gap in create).
func volumesSupported() bool { return runtime.GOOS == "linux" }

// freePort returns a TCP port that is free on the host right now.
func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("free port: %w", err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	return port, l.Close()
}

// Setup checks the smolvm server, makes the host files and the SSH key.
func (x *WorkspaceRebuild) Setup(e *experiment.E) error {
	if _, err := lab.Client(e); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "lb-t27-")
	if err != nil {
		return fmt.Errorf("temp dir: %w", err)
	}
	x.dir = dir
	x.vol = filepath.Join(dir, "vol")
	if err := os.Mkdir(x.vol, 0o755); err != nil {
		return fmt.Errorf("host volume dir: %w", err)
	}
	if x.sshPort, err = freePort(); err != nil {
		return err
	}
	key := filepath.Join(dir, "key")
	// SDK gap: the SSH key is made with the host ssh-keygen, the SDK has no key helper.
	if _, err := e.Exec("ssh-keygen", "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key); err != nil {
		return fmt.Errorf("ssh key: %w", err)
	}
	pub, err := os.ReadFile(key + ".pub")
	if err != nil {
		return fmt.Errorf("read public key: %w", err)
	}
	x.pubKey = strings.TrimSpace(string(pub))
	return nil
}

// Run is the body of T27.
func (x *WorkspaceRebuild) Run(e *experiment.E) {
	ok := true
	// run executes one step; a step after a failed one is skipped. Steps that use
	// the volume go through volStep.
	run := func(name string, vol bool, fn func() error) {
		if !ok {
			e.Skip(name, "a previous step failed")
			return
		}
		if vol {
			ok = volStep(e, name, fn) == nil
			return
		}
		ok = e.Step(name, fn) == nil
	}

	run("start-4g-with-volume", true, func() error { return x.create(e) })

	run("write-temp-and-volume-files", true, func() error {
		_, err := guest(e, "echo "+t27TempTxt+" > "+t27TempF+" && echo "+t27KeptTxt+" > "+t27KeptF+" && sync", 60*time.Second)
		return err
	})

	run("check-ssh-before", false, func() error {
		err := x.checkSSH(e)
		e.Measure("ssh-before", b2f(err == nil), "bool")
		return err
	})

	run("destroy-vm", false, func() error {
		x.t0 = time.Now()
		e.Log("destroying vm name=%s, volume %s kept", t27VM, x.volumeName())
		return x.destroy(e)
	})

	run("recreate-with-volume", true, func() error {
		if err := x.create(e); err != nil {
			return err
		}
		e.Measure("rebuild-ms", float64(time.Since(x.t0).Milliseconds()), "ms")
		return nil
	})

	run("check-temp-gone", false, func() error {
		_, err := guest(e, "cat "+t27TempF, 60*time.Second)
		gone := err != nil
		e.Measure("temp-gone", b2f(gone), "bool")
		if !gone {
			return fmt.Errorf("temporary file %s still there after rebuild", t27TempF)
		}
		return nil
	})

	run("check-persistent-kept", true, func() error {
		out, err := guest(e, "cat "+t27KeptF, 60*time.Second)
		kept := err == nil && out == t27KeptTxt
		e.Measure("persistent-kept", b2f(kept), "bool")
		if !kept {
			return fmt.Errorf("persistent file %s missing or wrong after rebuild: %q (err %v)", t27KeptF, out, err)
		}
		return nil
	})

	run("check-ssh-again", false, func() error {
		err := x.checkSSH(e)
		e.Measure("ssh-after", b2f(err == nil), "bool")
		return err
	})
}

// Teardown removes the micro-VM, the named volume and the host files.
func (x *WorkspaceRebuild) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, t27Prefix); err != nil {
		e.Warn("cleanup: %v", err)
	}
	// SDK gap: CLI-created machines are not listed by the lab tool: the CLI list finds them.
	if out, err := e.Exec("ls", "smolvm", "machine", "ls", "--quiet"); err == nil {
		for _, n := range strings.Fields(out) {
			if !strings.HasPrefix(n, t27Prefix) {
				continue
			}
			_, _ = e.Exec("stop "+n, "smolvm", "machine", "stop", "--name", n, "--force")
			if _, err := e.Exec("delete "+n, "smolvm", "machine", "delete", "--name", n, "--force"); err != nil {
				e.Warn("cleanup: delete %s: %v", n, err)
			}
		}
	}
	if volumesSupported() {
		// SDK gap: volumes. The CLI has no volume command; the volume engine deletes it.
		if _, err := exec.LookPath("mighty"); err != nil {
			e.Warn("cleanup: volume %s not removed: no CLI path (mighty not on PATH): %v", t27Vol, lab.ErrUnsupported)
		} else if _, err := e.Exec("rm volume "+t27Vol, "mighty", "delete", "--vol", t27Vol); err != nil {
			e.Warn("cleanup: volume %s: %v", t27Vol, err)
		}
	}
	if x.dir != "" {
		if err := os.RemoveAll(x.dir); err != nil {
			e.Warn("cleanup: host dir: %v", err)
		}
	}
}

// volumeName returns the -v source of the data directory: the named volume on
// Linux, the host directory elsewhere.
func (x *WorkspaceRebuild) volumeName() string {
	if volumesSupported() {
		return t27Vol
	}
	return x.vol
}

// create makes and starts the micro-VM: 4 GB of RAM, the data volume, SSH
// published on the host port and egress to the Alpine mirror for apk.
func (x *WorkspaceRebuild) create(e *experiment.E) error {
	// SDK gap: the SDK cannot mount a named volume, and the CLI is needed for the port too:
	// the whole micro-VM goes through the CLI.
	args := []string{"machine", "create", "--name", t27VM, "--image", lab.DefaultImage,
		"--cpus", "1", "--mem", strconv.Itoa(t27MemMiB),
		"-v", x.volumeName() + ":" + t27Data,
		"-p", fmt.Sprintf("%d:22", x.sshPort),
		"--allow-host", t27NetHost,
	}
	if _, err := e.Exec("create "+t27VM, "smolvm", args...); err != nil {
		return fmt.Errorf("create %s: %w", t27VM, err)
	}
	// SDK gap: start of a CLI-created machine.
	if _, err := e.Exec("start "+t27VM, "smolvm", "machine", "start", "--name", t27VM); err != nil {
		return fmt.Errorf("start %s: %w", t27VM, err)
	}
	return nil
}

// destroy stops (best effort) and deletes the micro-VM. The volume is kept.
func (x *WorkspaceRebuild) destroy(e *experiment.E) error {
	// SDK gap: stop and delete of a CLI-created machine.
	if _, err := e.Exec("stop "+t27VM, "smolvm", "machine", "stop", "--name", t27VM, "--force"); err != nil {
		e.Debug("stop before delete name=%s err=%v", t27VM, err)
	}
	if _, err := e.Exec("delete "+t27VM, "smolvm", "machine", "delete", "--name", t27VM, "--force"); err != nil {
		return fmt.Errorf("delete %s: %w", t27VM, err)
	}
	return nil
}

// checkSSH installs sshd in the guest, authorizes the test key and logs in
// with it from the Mac through the published port. It retries while sshd starts.
func (x *WorkspaceRebuild) checkSSH(e *experiment.E) error {
	setup := t27Apk + "; ssh-keygen -A >/dev/null && chown root:root /var/empty /root; chmod 755 /var/empty; chmod 700 /root" +
		" && mkdir -p /root/.ssh && chmod 700 /root/.ssh && echo '" + x.pubKey + "' > /root/.ssh/authorized_keys && chmod 600 /root/.ssh/authorized_keys" +
		" && echo 'PermitRootLogin prohibit-password' >> /etc/ssh/sshd_config && /usr/sbin/sshd"
	if _, err := guest(e, setup, 180*time.Second); err != nil {
		return fmt.Errorf("sshd setup: %w", err)
	}
	args := []string{"-p", strconv.Itoa(x.sshPort), "-i", filepath.Join(x.dir, "key"), "-F", "/dev/null",
		"-o", "BatchMode=yes", "-o", "IdentitiesOnly=yes", "-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null", "-o", "ConnectTimeout=10", "-o", "LogLevel=ERROR",
		"root@127.0.0.1", "echo ok"}
	var err error
	for i := 1; i <= 5; i++ {
		var out string
		out, err = e.Exec("ssh "+t27VM, "ssh", args...)
		if err == nil && strings.TrimSpace(out) == "ok" {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	if err == nil {
		err = errors.New("unexpected answer from the guest")
	}
	return fmt.Errorf("ssh login on port %d: %w", x.sshPort, err)
}

// guest runs a shell command in the micro-VM. A non-zero exit is an error.
func guest(e *experiment.E, cmd string, timeout time.Duration) (string, error) {
	out, err := e.Exec("exec "+t27VM, "smolvm", "machine", "exec", "--name", t27VM,
		"--timeout", fmt.Sprintf("%ds", int(timeout.Seconds())), "--", "sh", "-c", cmd)
	return strings.TrimSpace(out), err
}

// volStep runs fn as a step. Where named volumes do not exist (not Linux), fn
// still runs with a host directory in their place, and the step is recorded as
// Partial with the reason.
func volStep(e *experiment.E, name string, fn func() error) error {
	if volumesSupported() {
		return e.Step(name, fn)
	}
	err := fn()
	if err != nil {
		e.Warn("%s: %v", name, err)
	}
	e.Partial(name, "named volumes are Linux-only in smolvm; host is "+runtime.GOOS+", a host directory is mounted at "+t27Data+" instead")
	return err
}

// b2f turns a boolean into the 1 or 0 of a measure.
func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
