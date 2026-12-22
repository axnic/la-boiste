package lifecycle

import (
	"fmt"
	"os"
	"strings"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// ResourceCleanup is experimentation T21: destroy removes VM processes, sockets, ports and temporary files, keeps the volumes, and repeated cycles leave no leak.
type ResourceCleanup struct {
	experiment.Info
	cycle cycleState
	total leftovers
}

var _ = experiment.Register(&ResourceCleanup{Info: experiment.Info{
	ID:          "T21",
	Name:        "resource-cleanup",
	Domain:      "lifecycle",
	Description: "Destroy removes VM processes, sockets, ports and temporary files, keeps the volumes, and repeated cycles leave no leak.",
}})

var (
	_ experiment.Setuper    = (*ResourceCleanup)(nil)
	_ experiment.Teardowner = (*ResourceCleanup)(nil)
)

const (
	t21VMs      = 3
	t21Cycles   = 3
	t21BasePort = 38210
	t21FDSlack  = 50 // lsof counts move by a few lines between two calls
)

// cycleState is what one create and destroy cycle remembers.
type cycleState struct {
	n                    int
	vms                  []*lab.VM
	ifacesBefore, fdsBef int
	ifacesAfter, fdsAft  int
}

// leftovers sums what the checks found, over all cycles.
type leftovers struct{ procs, sockets, ports, tmp int }

// Setup checks that the runtime can create micro-VMs.
func (x *ResourceCleanup) Setup(e *experiment.E) error {
	ctx, cancel := ctxT()
	defer cancel()
	return lab.Ready(ctx, e)
}

// stepper records a step: e.Step for the first cycle, a plain call for the repeats.
type stepper func(name string, fn func() error) error

// Run is the body of T21.
func (x *ResourceCleanup) Run(e *experiment.E) {
	defer func() {
		e.Measure("leftover-processes", float64(x.total.procs), "count")
		e.Measure("leftover-sockets", float64(x.total.sockets), "count")
		e.Measure("leftover-ports", float64(x.total.ports), "count")
		e.Measure("leftover-tmp", float64(x.total.tmp), "count")
		e.Measure("cycles", float64(x.cycle.n), "count")
		e.Measure("ifaces-after", float64(x.cycle.ifacesAfter), "count")
		e.Measure("fds-after", float64(x.cycle.fdsAft), "count")
	}()
	if err := x.runCycle(e, 1, e.Step); err != nil {
		return
	}
	e.Step("repeat-cycles", func() error {
		plain := func(name string, fn func() error) error {
			err := fn()
			e.Log("cycle step=%s err=%v", name, err)
			return err
		}
		for n := 2; n <= t21Cycles; n++ {
			if err := x.runCycle(e, n, plain); err != nil {
				return fmt.Errorf("cycle %d: %w", n, err)
			}
		}
		return nil
	})
}

// runCycle runs steps 1 to 6 once. It stops at the first failing step.
func (x *ResourceCleanup) runCycle(e *experiment.E, n int, step stepper) error {
	c := &x.cycle
	c.n = n
	if n == 1 {
		defer func() { e.Measure("ifaces-before", float64(c.ifacesBefore), "count") }()
		defer func() { e.Measure("fds-before", float64(c.fdsBef), "count") }()
	}
	vol := func(i int) string { return fmt.Sprintf("lb-t21-c%d-v%d", n, i) }
	vmName := func(i int) string { return fmt.Sprintf("lb-t21-c%d-vm%d", n, i) }
	for _, s := range []namedStep{
		{"create-start-several", func() error {
			var err error
			if c.ifacesBefore, err = ifaceCount(e); err != nil {
				return fmt.Errorf("count interfaces: %w", err)
			}
			if c.fdsBef, err = fdCount(e); err != nil {
				return fmt.Errorf("count fds: %w", err)
			}
			c.vms = nil
			ctx, cancel := ctxT()
			defer cancel()
			for i := 1; i <= t21VMs; i++ {
				if err := lab.CreateVolume(ctx, e, vol(i)); err != nil {
					return err
				}
				vm, err := lab.Create(ctx, e, lab.Options{
					Name:   vmName(i),
					Mounts: volMount(vol(i), false),
					Ports:  []lab.Port{{Host: uint16(t21BasePort + i), Guest: 8080}},
				})
				if err != nil {
					return err
				}
				c.vms = append(c.vms, vm)
			}
			return nil
		}},
		{"destroy-all", func() error {
			var first error
			for _, vm := range c.vms {
				if _, err := destroyVM(vm); err != nil && first == nil {
					first = err
				}
			}
			c.vms = nil
			return first
		}},
		{"check-leftovers", func() error { return x.checkLeftovers(e, n) }},
		{"check-volumes-kept", func() error {
			ctx, cancel := ctxT()
			defer cancel()
			vols, err := ms.ListVolumes(ctx)
			if err != nil {
				return fmt.Errorf("list volumes: %w", err)
			}
			count := 0
			for _, v := range vols {
				if strings.HasPrefix(v.Name(), "lb-t21-") {
					count++
				}
			}
			e.Measure("volumes-remaining", float64(count), "count")
			if want := t21VMs * n; count != want {
				return fmt.Errorf("%d volumes remain, want %d", count, want)
			}
			return nil
		}},
		{"check-host-interfaces", func() error {
			var err error
			if c.ifacesAfter, err = ifaceCount(e); err != nil {
				return fmt.Errorf("count interfaces: %w", err)
			}
			e.Log("interfaces before=%d after=%d", c.ifacesBefore, c.ifacesAfter)
			if c.ifacesAfter > c.ifacesBefore {
				return fmt.Errorf("interfaces grew from %d to %d", c.ifacesBefore, c.ifacesAfter)
			}
			return nil
		}},
		{"check-host-fds", func() error {
			var err error
			if c.fdsAft, err = fdCount(e); err != nil {
				return fmt.Errorf("count fds: %w", err)
			}
			e.Log("fds before=%d after=%d", c.fdsBef, c.fdsAft)
			if c.fdsAft > c.fdsBef+t21FDSlack {
				return fmt.Errorf("fds grew from %d to %d (slack %d)", c.fdsBef, c.fdsAft, t21FDSlack)
			}
			return nil
		}},
	} {
		if err := step(s.name, s.fn); err != nil {
			return err
		}
	}
	return nil
}

// checkLeftovers counts the processes, sockets, ports and temporary files
// that belong to the micro-VMs of cycle n and are still on the host.
func (x *ResourceCleanup) checkLeftovers(e *experiment.E, n int) error {
	var l leftovers
	for i := 1; i <= t21VMs; i++ {
		procs, err := vmProcs(fmt.Sprintf("lb-t21-c%d-vm%d", n, i))
		if err != nil {
			return err
		}
		l.procs += len(procs)
		// Ports: read-only lsof on the published host port.
		out, _ := e.Exec("lsof-port", "lsof", "-nP", fmt.Sprintf("-iTCP:%d", t21BasePort+i), "-sTCP:LISTEN")
		l.ports += countLines(out)
	}
	// Sockets: unix sockets whose path carries a micro-VM name.
	out, _ := e.Exec("lsof-unix", "lsof", "-nP", "-w", "-U")
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, fmt.Sprintf("lb-t21-c%d-", n)) {
			l.sockets++
		}
	}
	// Temporary files: files or directories named after the micro-VMs, in
	// the temp dir and the microsandbox home (volumes excluded).
	paths, err := findPaths(e, fmt.Sprintf("lb-t21-c%d-vm", n), os.TempDir(), msbHome())
	if err != nil {
		return err
	}
	l.tmp = len(paths)
	for _, p := range paths {
		e.Warn("leftover path %s", p)
	}
	e.Log("cycle %d leftovers processes=%d sockets=%d ports=%d tmp=%d", n, l.procs, l.sockets, l.ports, l.tmp)
	x.total.procs += l.procs
	x.total.sockets += l.sockets
	x.total.ports += l.ports
	x.total.tmp += l.tmp
	if l.procs+l.sockets+l.ports+l.tmp > 0 {
		return fmt.Errorf("leftovers after destroy: %+v", l)
	}
	return nil
}

// countLines counts the non-empty lines of s.
func countLines(s string) int {
	n := 0
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			n++
		}
	}
	return n
}

// Teardown removes every micro-VM and volume of T21.
func (x *ResourceCleanup) Teardown(e *experiment.E) { cleanup(e, "lb-t21-") }
