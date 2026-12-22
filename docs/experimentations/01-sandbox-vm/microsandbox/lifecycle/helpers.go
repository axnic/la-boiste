package lifecycle

import (
	"context"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/internal/hostmem"
	"la-boiste/experimentations/microsandbox/lab"
)

// opTimeout bounds every call that may block on a VM.
const opTimeout = 3 * time.Minute

// guestDir is where the named volume is mounted in the guest.
const guestDir = "/data"

// ctxT returns a context with the standard deadline.
func ctxT() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), opTimeout)
}

// namedStep is one step of a sequence run by runSteps.
type namedStep struct {
	name string
	fn   func() error
}

// runSteps runs the steps in order and stops at the first failure.
func runSteps(e *experiment.E, steps ...namedStep) {
	for _, s := range steps {
		if e.Step(s.name, s.fn) != nil {
			return
		}
	}
}

// b2f converts a bool to a 0 or 1 measure.
func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// ms64 converts a duration to fractional milliseconds.
func ms64(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// volMount mounts the named volume at guestDir.
func volMount(vol string, readOnly bool) []lab.Mount {
	return []lab.Mount{{Source: vol, Target: guestDir, Named: true, ReadOnly: readOnly}}
}

// startVM creates and starts a micro-VM with the named volume mounted.
func startVM(e *experiment.E, name, vol string) (*lab.VM, error) {
	ctx, cancel := ctxT()
	defer cancel()
	return lab.Create(ctx, e, lab.Options{Name: name, Mounts: volMount(vol, false)})
}

// sh runs a shell command in the guest and returns its result.
func sh(vm *lab.VM, cmd string) (lab.Result, error) {
	ctx, cancel := ctxT()
	defer cancel()
	return vm.Exec(ctx, cmd, 60*time.Second)
}

// shOK runs a shell command in the guest and fails on a non-zero exit code.
func shOK(vm *lab.VM, cmd string) (string, error) {
	r, err := sh(vm, cmd)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("%q: exit %d: %s", cmd, r.ExitCode, r.Output())
	}
	return r.Output(), nil
}

// guestHas reports whether path exists in the guest.
func guestHas(vm *lab.VM, path string) (bool, error) {
	r, err := sh(vm, "test -e "+path)
	if err != nil {
		return false, err
	}
	return r.ExitCode == 0, nil
}

// destroyVM stops and removes a micro-VM, returning the time it took.
func destroyVM(vm *lab.VM) (time.Duration, error) {
	ctx, cancel := ctxT()
	defer cancel()
	start := time.Now()
	err := vm.Delete(ctx)
	return time.Since(start), err
}

// volumeBytes returns the bytes the SDK reports as used by a volume.
func volumeBytes(name string) (uint64, error) {
	ctx, cancel := ctxT()
	defer cancel()
	v, err := ms.GetVolume(ctx, name)
	if err != nil {
		return 0, fmt.Errorf("get volume %s: %w", name, err)
	}
	info, err := v.Info(ctx)
	if err != nil {
		return 0, fmt.Errorf("volume info %s: %w", name, err)
	}
	if info.UsedBytes == nil {
		return 0, fmt.Errorf("volume %s: used bytes not reported", name)
	}
	return *info.UsedBytes, nil
}

// volumeExists reports whether the SDK still lists the named volume.
func volumeExists(name string) (bool, error) {
	ctx, cancel := ctxT()
	defer cancel()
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

// vmStatus returns the state the manager reports for a micro-VM.
func vmStatus(name string) (ms.SandboxStatus, error) {
	ctx, cancel := ctxT()
	defer cancel()
	sb, err := ms.GetSandbox(ctx, name)
	if err != nil {
		return "", fmt.Errorf("get %s: %w", name, err)
	}
	defer sb.Close()
	return sb.Status(ctx)
}

// vmProcs returns the host processes of one micro-VM (matched on its name).
func vmProcs(name string) ([]hostmem.Process, error) {
	procs, err := hostmem.Find("--name " + name + " ")
	if err != nil {
		return nil, err
	}
	var own []hostmem.Process
	for _, p := range procs {
		if p.PID != os.Getpid() {
			own = append(own, p)
		}
	}
	return own, nil
}

// waitNoProcs polls until the micro-VM has no host process, up to timeout.
func waitNoProcs(name string, timeout time.Duration) (time.Duration, bool, error) {
	start := time.Now()
	for {
		procs, err := vmProcs(name)
		if err != nil {
			return 0, false, err
		}
		if len(procs) == 0 {
			return time.Since(start), true, nil
		}
		if time.Since(start) > timeout {
			return time.Since(start), false, nil
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// forceRemove removes a micro-VM whatever its state (best effort on the stop).
func forceRemove(e *experiment.E, name string) error {
	ctx, cancel := ctxT()
	defer cancel()
	if sb, err := ms.GetSandbox(ctx, name); err == nil {
		if err := sb.Destroy(ctx, ms.WithDestroyForce()); err == nil {
			sb.Close()
			return nil
		} else {
			e.Debug("force destroy name=%s err=%v", name, err)
		}
		sb.Close()
	}
	if err := ms.RemoveSandbox(ctx, name); err != nil {
		return fmt.Errorf("remove %s: %w", name, err)
	}
	return nil
}

// cleanup removes every micro-VM and volume with the prefix. Teardown uses it.
func cleanup(e *experiment.E, prefix string) {
	if err := lab.CleanupPrefix(e, prefix); err != nil {
		e.Warn("teardown cleanup prefix=%s err=%v", prefix, err)
	}
}

// ifaceCount counts the network interfaces of the host.
func ifaceCount(e *experiment.E) (int, error) {
	if runtime.GOOS == "darwin" {
		out, err := e.Exec("ifconfig-list", "ifconfig", "-l")
		return len(strings.Fields(out)), err
	}
	entries, err := os.ReadDir("/sys/class/net")
	return len(entries), err
}

// fdCount counts the open file descriptors of the current user (one lsof line each).
func fdCount(e *experiment.E) (int, error) {
	u, err := user.Current()
	if err != nil {
		return 0, fmt.Errorf("current user: %w", err)
	}
	out, err := e.Exec("lsof-fds", "lsof", "-n", "-w", "-u", u.Username)
	if err != nil && out == "" {
		return 0, err
	}
	return strings.Count(out, "\n"), nil
}

// findPaths lists paths under roots whose name contains needle, skipping the
// volumes directory of microsandbox (volumes are meant to stay).
func findPaths(e *experiment.E, needle string, roots ...string) ([]string, error) {
	var found []string
	for _, root := range roots {
		out, err := e.Exec("find-leftovers", "find", root, "-maxdepth", "4",
			"(", "-path", "*/volumes", "-prune", ")", "-o", "-name", "*"+needle+"*", "-print")
		if err != nil && out == "" {
			continue // unreadable entries make find exit 1; keep what it printed
		}
		for _, l := range strings.Split(out, "\n") {
			if l = strings.TrimSpace(l); l != "" {
				found = append(found, l)
			}
		}
	}
	sort.Strings(found)
	return found, nil
}

// msbHome returns the microsandbox state directory of the user.
func msbHome() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".microsandbox")
}

// waitStateChange polls the state of a micro-VM until it is not running, and
// returns it. It returns running when the state did not change before timeout.
func waitStateChange(name string, timeout time.Duration) (ms.SandboxStatus, error) {
	deadline := time.Now().Add(timeout)
	for {
		st, err := vmStatus(name)
		if err != nil {
			return "", err
		}
		if st != ms.SandboxStatusRunning || time.Now().After(deadline) {
			return st, nil
		}
		time.Sleep(200 * time.Millisecond)
	}
}
