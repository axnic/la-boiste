package memory

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// MemoryLoad is experimentation T5: 10 independent memtouch processes, each holding 300 MiB of heap,
// in an 8 vCPU / 16 GB micro-VM.
type MemoryLoad struct{ experiment.Info }

var _ = experiment.Register(&MemoryLoad{experiment.Info{
	ID: "T5", Name: "memory-load", Domain: "memory",
	Description: "10 processes holding 300 MiB of heap each, in an 8 vCPU / 16 GB micro-VM: no crash, memory returns.",
}})

var _ experiment.Teardowner = (*MemoryLoad)(nil)

const (
	t5Procs    = 10
	t5Sampling = 500 * time.Millisecond
)

// t5Gate is the file the 10 processes wait for before they allocate, so that the
// host starts sampling first.
const t5Gate = guestOutDir + "/go"

// Run does several passes, then reports min, median, p95 and max.
func (x *MemoryLoad) Run(e *experiment.E) {
	s := newSeries(e)
	defer s.report()
	for p := 1; p <= passes; p++ {
		if err := x.pass(e, s, p); err != nil {
			e.Warn("pass %d stopped err=%v", p, err)
			return
		}
	}
}

// pass runs T5 once in a new micro-VM.
func (x *MemoryLoad) pass(e *experiment.E, s *series, p int) error {
	var vm *lab.VM
	if err := e.Step("start-8vcpu-16g"+sfx(p), func() error {
		var err error
		if vm, err = createVM(e, fmt.Sprintf("lb-t5-p%d", p), 16384, 8); err != nil {
			return err
		}
		mem, err := guestMem(vm)
		s.add("guest-memtotal", p, float64(mem.TotalMiB), "MiB")
		s.add("sampling-interval", p, float64(t5Sampling.Milliseconds()), "ms")
		if err != nil {
			return err
		}
		if err := installMemtouch(e, vm); err != nil {
			return err
		}
		pause(e, 15*time.Second, "stabilization")
		return nil
	}); err != nil {
		return err
	}
	defer deleteVM(e, vm)
	// The processes are started but wait for the gate: they allocate on touch-10x300m.
	if err := e.Step("start-10-processes"+sfx(p), func() error {
		for i := 1; i <= t5Procs; i++ {
			if err := startToucher(vm, fmt.Sprintf("p%d", i), 300, 0, t5Gate); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	stop := func() float64 { return 0 }
	if err := e.Step("touch-10x300m"+sfx(p), func() error {
		stop = samplePeak(vm, t5Sampling)
		if _, err := guestSh(vm, "touch "+t5Gate, 30*time.Second); err != nil {
			return err
		}
		return waitLines(vm, "ready", t5Procs, 5*time.Minute)
	}); err != nil {
		stop()
		return err
	}
	var peak float64
	if err := e.Step("check-no-crash"+sfx(p), func() error {
		crashes, err := x.crashed(vm)
		peak = stop()
		s.add("rss-peak", p, peak, "MiB")
		s.add("crashes", p, float64(crashes), "count")
		if err != nil {
			return err
		}
		if _, err := guestSh(vm, "true", 30*time.Second); err != nil {
			return fmt.Errorf("micro-VM not responding: %w", err)
		}
		if crashes > 0 {
			return fmt.Errorf("%d of %d processes crashed", crashes, t5Procs)
		}
		return nil
	}); err != nil {
		return err
	}
	return e.Step("free-and-measure"+sfx(p), func() error {
		if err := releaseAll(vm, t5Procs); err != nil {
			return err
		}
		pause(e, 30*time.Second, "let the host reclaim")
		after, err := rssMiB(vm)
		s.add("rss-after-free", p, after, "MiB")
		s.add("memory-returned", p, peak-after, "MiB")
		return err
	})
}

// crashed returns how many of the t5Procs memtouch processes are no longer alive.
func (x *MemoryLoad) crashed(vm *lab.VM) (int, error) {
	out, err := guestSh(vm, "pgrep memtouch | wc -l; true", 30*time.Second)
	if err != nil {
		return t5Procs, err
	}
	alive, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return t5Procs, fmt.Errorf("pgrep output %q: %w", out, err)
	}
	if alive > t5Procs {
		alive = t5Procs
	}
	return t5Procs - alive, nil
}

// Teardown removes every micro-VM of T5.
func (x *MemoryLoad) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t5-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}
