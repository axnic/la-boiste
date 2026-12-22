package lifecycle

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/internal/hostmem"
	"la-boiste/experimentations/smolvm/lab"
)

// dataDir is the guest path where named volumes are mounted.
const dataDir = "/data"

// execTimeout bounds each command run in a guest.
const execTimeout = 60 * time.Second

// mount is a named volume attached to a micro-VM created through the CLI.
type mount struct {
	Vol  string
	Path string
	RO   bool
}

func (m mount) arg() string {
	s := m.Vol + ":" + m.Path
	if m.RO {
		s += ":ro"
	}
	return s
}

// volumesSupported reports whether named volumes can work on this host.
// They are Linux-only in smolvm (see the comment in lab.Create).
func volumesSupported() bool { return runtime.GOOS == "linux" }

// skipNoVolumes records a Skip for each step when volumes are unavailable and
// returns true if the caller must stop.
func skipNoVolumes(e *experiment.E, steps ...string) bool {
	if volumesSupported() {
		return false
	}
	for _, s := range steps {
		e.Skip(s, "named volumes are Linux-only in smolvm; host is "+runtime.GOOS)
	}
	return true
}

// freePort returns a TCP port that is free on the host right now.
func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("free port: %w", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// createMachine creates and starts a micro-VM with named volumes and ports.
func createMachine(e *experiment.E, name string, mounts []mount, ports []int) error {
	// SDK gap: volumes (the SDK cannot mount a named volume), so the whole micro-VM goes through the CLI.
	args := []string{"machine", "create", "--name", name, "--image", lab.DefaultImage}
	for _, m := range mounts {
		args = append(args, "-v", m.arg())
	}
	for _, p := range ports {
		// SDK gap: ports on a CLI-created machine.
		args = append(args, "-p", fmt.Sprintf("%d:22", p))
	}
	if _, err := e.Exec("create "+name, "smolvm", args...); err != nil {
		return fmt.Errorf("create %s: %w", name, err)
	}
	return startMachine(e, name)
}

// startMachine starts a machine created through the CLI.
func startMachine(e *experiment.E, name string) error {
	if _, err := e.Exec("start "+name, "smolvm", "machine", "start", "--name", name); err != nil {
		return fmt.Errorf("start %s: %w", name, err)
	}
	rememberPID(e, name)
	return nil
}

// stopMachine stops a machine; force kills it without syncing the guest.
func stopMachine(e *experiment.E, name string, force bool) error {
	args := []string{"machine", "stop", "--name", name}
	if force {
		args = append(args, "--force")
	}
	if _, err := e.Exec("stop "+name, "smolvm", args...); err != nil {
		return fmt.Errorf("stop %s: %w", name, err)
	}
	return nil
}

// deleteMachine stops (best effort) and deletes a machine.
func deleteMachine(e *experiment.E, name string) error {
	if err := stopMachine(e, name, false); err != nil {
		e.Debug("stop before delete name=%s err=%v", name, err)
	}
	if _, err := e.Exec("delete "+name, "smolvm", "machine", "delete", "--name", name, "--force"); err != nil {
		return fmt.Errorf("delete %s: %w", name, err)
	}
	return nil
}

// guest runs a shell command in a CLI-created machine. A non-zero exit is an error.
func guest(e *experiment.E, name, cmd string) (string, error) {
	out, err := e.Exec("exec "+name, "smolvm", "machine", "exec", "--name", name, "--timeout", execTimeout.String(), "--", "sh", "-c", cmd)
	return strings.TrimSpace(out), err
}

// removeVolume deletes a named volume.
func removeVolume(e *experiment.E, vol string) error {
	// SDK gap: volumes. The CLI has no volume command; the volume engine deletes it.
	if _, err := exec.LookPath("mighty"); err != nil {
		return fmt.Errorf("remove volume %s: no CLI path (mighty not on PATH): %w", vol, lab.ErrUnsupported)
	}
	if _, err := e.Exec("rm volume "+vol, "mighty", "delete", "--vol", vol); err != nil {
		return fmt.Errorf("remove volume %s: %w", vol, err)
	}
	return nil
}

// machineJSON returns the JSON object of `machine status`, or nil if the machine is unknown.
func machineJSON(e *experiment.E, name string) map[string]any {
	out, err := e.Exec("status "+name, "smolvm", "machine", "status", "--name", name, "--json")
	if err != nil {
		return nil
	}
	var m map[string]any
	if json.Unmarshal([]byte(out), &m) != nil {
		return nil
	}
	return m
}

// machineState returns the state reported by the manager: "absent" if it no
// longer knows the machine, "unknown" if the report has no state field.
func machineState(e *experiment.E, name string) string {
	m := machineJSON(e, name)
	if m == nil {
		return "absent"
	}
	for _, k := range []string{"state", "status"} {
		if s, ok := m[k].(string); ok {
			return strings.ToLower(s)
		}
	}
	return "unknown"
}

// waitNotRunning polls the state until it is not "running" and returns it.
func waitNotRunning(e *experiment.E, name string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	for {
		s := machineState(e, name)
		if s != "running" {
			return s, nil
		}
		if time.Now().After(deadline) {
			return s, fmt.Errorf("%s still %q after %s", name, s, timeout)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// vmPIDs remembers the host PID of each micro-VM: the command line does not
// carry the name and the server forgets the PID once the machine is stopped or deleted.
var (
	vmPIDsMu sync.Mutex
	vmPIDs   = map[string]int{}
)

// serverPID asks the server for the host PID of a micro-VM (0 if none).
func serverPID(ctx context.Context, e *experiment.E, name string) int {
	c, err := lab.Client(e)
	if err != nil {
		return 0
	}
	ms, err := c.ListMachines(ctx)
	if err != nil {
		return 0
	}
	for _, m := range ms {
		if m.Name == name && m.PID != nil && *m.PID > 0 {
			return *m.PID
		}
	}
	return 0
}

// rememberPID records the current PID of a running micro-VM.
func rememberPID(e *experiment.E, name string) {
	ctx, cancel := bg(10 * time.Second)
	defer cancel()
	if pid := serverPID(ctx, e, name); pid > 0 {
		vmPIDsMu.Lock()
		vmPIDs[name] = pid
		vmPIDsMu.Unlock()
	}
}

// vmProcesses lists the host processes of the micro-VM name, found by the PID
// remembered at start (or given by the server). Zombies are not processes.
func vmProcesses(name string) ([]hostmem.Process, error) {
	vmPIDsMu.Lock()
	pid := vmPIDs[name]
	vmPIDsMu.Unlock()
	if pid <= 0 {
		return nil, nil
	}
	out, err := exec.Command("ps", "-ww", "-p", strconv.Itoa(pid), "-o", "stat=,rss=,command=").Output()
	if err != nil { // ps exits 1 when the PID does not exist
		return nil, nil
	}
	f := strings.Fields(string(out))
	if len(f) < 3 || strings.HasPrefix(f[0], "Z") {
		return nil, nil
	}
	rss, _ := strconv.ParseInt(f[1], 10, 64)
	return []hostmem.Process{{PID: pid, RSSKiB: rss, Command: strings.Join(f[2:], " ")}}, nil
}

// waitNoProcess polls until the micro-VM has no host process left.
func waitNoProcess(name string, timeout time.Duration) (int, error) {
	deadline := time.Now().Add(timeout)
	for {
		ps, err := vmProcesses(name)
		if err != nil {
			return -1, err
		}
		if len(ps) == 0 || time.Now().After(deadline) {
			return len(ps), nil
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// killVM sends SIGKILL to the virtualization process of this micro-VM only.
func killVM(e *experiment.E, name string) error {
	rememberPID(e, name)
	ps, err := vmProcesses(name)
	if err != nil {
		return err
	}
	if len(ps) != 1 {
		return fmt.Errorf("find vm process of %s: %d candidates", name, len(ps))
	}
	pid := ps[0].PID
	if strings.Contains(ps[0].Command, " serve") {
		return fmt.Errorf("pid %d is the smolvm server, refusing to kill it", pid)
	}
	e.Log("kill vm process name=%s pid=%d", name, pid)
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
		return fmt.Errorf("kill pid %d: %w", pid, err)
	}
	return nil
}

// recreateWithVolume replaces a dead micro-VM by a new one on the same volume
// and reports whether the marker file written at setup is still there.
func recreateWithVolume(e *experiment.E, name, vol string) (recreated, kept bool, err error) {
	if err := deleteMachine(e, name); err != nil {
		e.Warn("%v", err)
	}
	var mounts []mount
	if vol != "" {
		mounts = []mount{{Vol: vol, Path: dataDir}}
	}
	if err := createMachine(e, name, mounts, nil); err != nil {
		return false, false, err
	}
	if vol == "" {
		return true, false, nil
	}
	out, err := guest(e, name, "cat "+dataDir+"/marker")
	return true, err == nil && out == name, nil
}

// cleanupPrefix removes every micro-VM and volume the experimentation made.
func cleanupPrefix(e *experiment.E, prefix string, vols ...string) {
	if err := lab.CleanupPrefix(e, prefix); err != nil {
		e.Warn("cleanup: %v", err)
	}
	// CLI-created machines: the CLI list is the reliable one.
	if out, err := e.Exec("ls", "smolvm", "machine", "ls", "--quiet"); err == nil {
		for _, n := range strings.Fields(out) {
			if strings.HasPrefix(n, prefix) {
				if err := deleteMachine(e, n); err != nil {
					e.Warn("cleanup: %v", err)
				}
			}
		}
	}
	for _, v := range vols {
		if err := removeVolume(e, v); err != nil && !errors.Is(err, lab.ErrUnsupported) {
			e.Warn("cleanup: %v", err)
		}
	}
}

// bg returns a context with the standard timeout.
func bg(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}
