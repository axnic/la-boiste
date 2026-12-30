package memory

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// MemoryRelease is experimentation T4: heap freed in the guest returns to the host. The heap is held
// by memtouch processes; the "release" step makes them free it (runtime/debug.FreeOSMemory).
type MemoryRelease struct {
	experiment.Info
	vm      *lab.VM
	restRSS float64
}

var _ = experiment.Register(&MemoryRelease{Info: experiment.Info{
	ID: "T4", Name: "memory-release", Domain: "memory",
	Description: "Heap freed in the guest returns to the host, measured at 5, 15 and 60 s.",
}})

var (
	_ experiment.Setuper    = (*MemoryRelease)(nil)
	_ experiment.Teardowner = (*MemoryRelease)(nil)
)

// prepare starts an 8 GB micro-VM for pass p and touches 512 MiB, 2 GiB and 6 GiB of heap in turn.
func (x *MemoryRelease) prepare(e *experiment.E, p int) error {
	deleteVM(e, x.vm)
	x.vm = nil
	vm, err := createVM(e, fmt.Sprintf("lb-t4-p%d", p), 8192, 0)
	if err != nil {
		return err
	}
	x.vm = vm
	if err := installMemtouch(e, vm); err != nil {
		return err
	}
	pause(e, 15*time.Second, "stabilization")
	if x.restRSS, err = rssMiB(vm); err != nil {
		return err
	}
	have := int64(0)
	for i, l := range levels { // totals, as in T3
		if err := touch(vm, l.label, int(l.mib-have), 0, i+1); err != nil {
			return fmt.Errorf("touch %s: %w", l.label, err)
		}
		have = l.mib
	}
	return nil
}

// Setup prepares the first pass. A failure fails T4.
func (x *MemoryRelease) Setup(e *experiment.E) error { return x.prepare(e, 1) }

// Run does several passes, then reports min, median, p95 and max.
func (x *MemoryRelease) Run(e *experiment.E) {
	s := newSeries(e)
	defer s.report()
	for p := 1; p <= passes; p++ {
		if p > 1 {
			if err := e.Step(fmt.Sprintf("prepare%s", sfx(p)), func() error { return x.prepare(e, p) }); err != nil {
				return
			}
		}
		if err := x.pass(e, s, p); err != nil {
			e.Warn("pass %d stopped err=%v", p, err)
			return
		}
	}
}

// pass measures the peak, frees the memory and measures the release.
func (x *MemoryRelease) pass(e *experiment.E, s *series, p int) error {
	var peak float64
	s.add("rss-rest", p, x.restRSS, "MiB")
	if err := e.Step("measure-peak"+sfx(p), func() error {
		pause(e, 3*time.Second, "settle")
		var err error
		peak, err = rssMiB(x.vm)
		s.add("rss-peak", p, peak, "MiB")
		return err
	}); err != nil {
		return err
	}
	var freed time.Time
	if err := e.Step("free-memory"+sfx(p), func() error {
		freed = time.Now()
		return releaseAll(x.vm, len(levels))
	}); err != nil {
		return err
	}
	var last float64
	for _, at := range []time.Duration{5 * time.Second, 15 * time.Second, 60 * time.Second} {
		label := fmt.Sprintf("%ds", int(at.Seconds()))
		if err := e.Step("measure-"+label+sfx(p), func() error {
			pause(e, time.Until(freed.Add(at)), "wait until "+label+" after free")
			var err error
			last, err = rssMiB(x.vm)
			s.add("rss-"+label, p, last, "MiB")
			return err
		}); err != nil {
			return err
		}
	}
	s.add("released-60s", p, peak-last, "MiB")
	return nil
}

// Teardown removes every micro-VM of T4.
func (x *MemoryRelease) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t4-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}
