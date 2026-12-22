package lifecycle

import (
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/internal/hostmem"
)

// ResourceCleanup is experimentation T21: destroy leaves nothing but the volumes.
type ResourceCleanup struct {
	experiment.Info

	names, dirs []string
	ports       []int

	// Results, the worst value over all cycles for leftovers.
	leftProc, leftSock, leftPort, leftTmp, volsRemaining int
	ifacesBefore, ifacesAfter, fdsBefore, fdsAfter       int
	cycles                                               int
}

var _ = experiment.Register(&ResourceCleanup{Info: experiment.Info{
	ID: "T21", Name: "resource-cleanup", Domain: "lifecycle",
	Description: "Destroy removes VM processes, sockets, ports and temporary files, keeps the volumes, and repeated cycles leave no leak.",
}})

var (
	_ experiment.Setuper    = (*ResourceCleanup)(nil)
	_ experiment.Teardowner = (*ResourceCleanup)(nil)
)

const (
	t21VMs    = 3
	t21Cycles = 3
)

func t21Vol(i int) string { return fmt.Sprintf("lb-t21-vol%d", i) }

// Setup takes the host baseline: network interfaces and open file descriptors.
func (x *ResourceCleanup) Setup(e *experiment.E) error {
	x.ifacesBefore = ifaceCount()
	n, err := serverFDs(e)
	if err != nil {
		e.Warn("fd baseline: %v", err)
	}
	x.fdsBefore = n
	return nil
}

func ifaceCount() int {
	l, _ := net.Interfaces()
	return len(l)
}

// serverFDs counts the open file descriptors of the smolvm server, which holds
// the resources of every micro-VM on the host.
func serverFDs(e *experiment.E) (int, error) {
	ps, err := hostmem.Find("smolvm-bin serve")
	if err != nil || len(ps) == 0 {
		return 0, fmt.Errorf("smolvm server process not found (err %v)", err)
	}
	out, err := e.Exec("lsof", "lsof", "-p", strconv.Itoa(ps[0].PID))
	if err != nil {
		return 0, fmt.Errorf("lsof: %w", err)
	}
	return len(strings.Split(strings.TrimSpace(out), "\n")) - 1, nil // minus the header
}

// create starts the micro-VMs, each with a volume and a published port (P1).
func (x *ResourceCleanup) create(e *experiment.E, cycle int) error {
	x.names, x.dirs, x.ports = nil, nil, nil
	for i := range t21VMs {
		name := fmt.Sprintf("lb-t21-c%d-vm%d", cycle, i)
		port, err := freePort()
		if err != nil {
			return err
		}
		var mounts []mount
		if volumesSupported() {
			mounts = []mount{{Vol: t21Vol(i), Path: dataDir}}
		}
		// SDK gap: volumes and ports on a CLI-created machine.
		x.names = append(x.names, name)
		if err := createMachine(e, name, mounts, []int{port}); err != nil {
			return err
		}
		x.ports = append(x.ports, port)
		if volumesSupported() {
			if _, err := guest(e, name, fmt.Sprintf("echo v%d > %s/marker && sync", i, dataDir)); err != nil {
				return err
			}
		}
		// SDK gap: data directory (sockets, disks) is only given by the CLI.
		if out, err := e.Exec("data-dir", "smolvm", "machine", "data-dir", "--name", name); err == nil {
			x.dirs = append(x.dirs, strings.TrimSpace(out))
		}
	}
	return nil
}

// destroy deletes every micro-VM (P2).
func (x *ResourceCleanup) destroy(e *experiment.E) error {
	for _, n := range x.names {
		if err := deleteMachine(e, n); err != nil {
			return err
		}
	}
	return nil
}

// leftovers counts processes, sockets, ports and temporary files left (P3).
func (x *ResourceCleanup) leftovers(e *experiment.E) error {
	var proc, sock, port, tmp int
	for _, n := range x.names {
		if _, err := waitNoProcess(n, 5*time.Second); err != nil {
			return err
		}
		ps, _ := vmProcesses(n) // the smolvm server is excluded by vmProcesses
		proc += len(ps)
	}
	for _, d := range x.dirs {
		_ = filepath.WalkDir(d, func(p string, de fs.DirEntry, err error) error {
			if err != nil || p == d {
				return nil
			}
			if de.Type()&fs.ModeSocket != 0 {
				sock++
			} else if !de.IsDir() {
				tmp++
			}
			return nil
		})
	}
	if ents, err := os.ReadDir(os.TempDir()); err == nil {
		for _, de := range ents {
			if strings.Contains(de.Name(), "lb-t21-") {
				tmp++
			}
		}
	}
	for _, p := range x.ports {
		if c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", p), 200*time.Millisecond); err == nil {
			c.Close()
			port++
		}
	}
	e.Log("leftovers processes=%d sockets=%d ports=%d tmp=%d", proc, sock, port, tmp)
	x.leftProc, x.leftSock = max(x.leftProc, proc), max(x.leftSock, sock)
	x.leftPort, x.leftTmp = max(x.leftPort, port), max(x.leftTmp, tmp)
	if proc+sock+port+tmp > 0 {
		return fmt.Errorf("leftovers: processes=%d sockets=%d ports=%d tmp=%d", proc, sock, port, tmp)
	}
	return nil
}

// volumesKept mounts every volume in one new micro-VM and counts the markers (P4).
func (x *ResourceCleanup) volumesKept(e *experiment.E, cycle int) error {
	const name = "lb-t21-check"
	var mounts []mount
	for i := range t21VMs {
		mounts = append(mounts, mount{Vol: t21Vol(i), Path: fmt.Sprintf("/v%d", i)})
	}
	// SDK gap: volumes. The CLI cannot list volumes, so their presence is checked by remounting them.
	if err := createMachine(e, name, mounts, nil); err != nil {
		return err
	}
	defer func() { _ = deleteMachine(e, name) }()
	n := 0
	for i := range t21VMs {
		if out, err := guest(e, name, fmt.Sprintf("cat /v%d/marker", i)); err == nil && out == fmt.Sprintf("v%d", i) {
			n++
		}
	}
	x.volsRemaining = n
	if n != t21VMs {
		return fmt.Errorf("%d of %d volumes kept", n, t21VMs)
	}
	return nil
}

// hostInterfaces compares the network interfaces with the baseline (P5).
func (x *ResourceCleanup) hostInterfaces(e *experiment.E) error {
	x.ifacesAfter = ifaceCount()
	e.Log("host interfaces before=%d after=%d", x.ifacesBefore, x.ifacesAfter)
	if x.ifacesAfter > x.ifacesBefore {
		return fmt.Errorf("interfaces grew from %d to %d", x.ifacesBefore, x.ifacesAfter)
	}
	return nil
}

// hostFDs compares the open file descriptors with the baseline (P6).
func (x *ResourceCleanup) hostFDs(e *experiment.E) error {
	n, err := serverFDs(e)
	if err != nil {
		return err
	}
	x.fdsAfter = n
	e.Log("server fds before=%d after=%d", x.fdsBefore, x.fdsAfter)
	if x.fdsAfter > x.fdsBefore+5 { // ponytail: fixed slack of 5 fds for the server's own churn; tune after a real run
		return fmt.Errorf("fds grew from %d to %d", x.fdsBefore, x.fdsAfter)
	}
	return nil
}

// Run is the body of T21.
func (x *ResourceCleanup) Run(e *experiment.E) {
	defer func() {
		for k, v := range map[string]int{
			"leftover-processes": x.leftProc, "leftover-sockets": x.leftSock, "leftover-ports": x.leftPort, "leftover-tmp": x.leftTmp,
			"volumes-remaining": x.volsRemaining, "ifaces-before": x.ifacesBefore, "ifaces-after": x.ifacesAfter,
			"fds-before": x.fdsBefore, "fds-after": x.fdsAfter, "cycles": x.cycles,
		} {
			e.Measure(k, float64(v), "count")
		}
	}()
	e.Step("create-start-several", func() error { return x.create(e, 1) })
	e.Step("destroy-all", func() error { return x.destroy(e) })
	e.Step("check-leftovers", func() error { return x.leftovers(e) })
	if volumesSupported() {
		e.Step("check-volumes-kept", func() error { return x.volumesKept(e, 1) })
	} else {
		e.Partial("check-volumes-kept", "named volumes are Linux-only in smolvm; host is "+runtime.GOOS)
	}
	e.Step("check-host-interfaces", func() error { return x.hostInterfaces(e) })
	e.Step("check-host-fds", func() error { return x.hostFDs(e) })
	x.cycles = 1
	e.Step("repeat-cycles", func() error {
		for c := 2; c <= t21Cycles; c++ {
			e.Log("cycle %d of %d", c, t21Cycles)
			steps := []func() error{
				func() error { return x.create(e, c) },
				func() error { return x.destroy(e) },
				func() error { return x.leftovers(e) },
				func() error { return x.hostInterfaces(e) },
				func() error { return x.hostFDs(e) },
			}
			if volumesSupported() {
				steps = append(steps, func() error { return x.volumesKept(e, c) })
			}
			for _, s := range steps {
				if err := s(); err != nil {
					return fmt.Errorf("cycle %d: %w", c, err)
				}
			}
			x.cycles = c
		}
		return nil
	})
}

// Teardown removes the micro-VMs and the volumes.
func (x *ResourceCleanup) Teardown(e *experiment.E) {
	cleanupPrefix(e, "lb-t21-", t21Vol(0), t21Vol(1), t21Vol(2))
}
