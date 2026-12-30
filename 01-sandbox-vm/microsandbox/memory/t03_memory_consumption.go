package memory

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// MemoryConsumption is experimentation T3: host RSS follows the memory the guest touches.
// The guest touches heap (memtouch --heap, three levels) and then stack (memtouch --stack, one
// extra step) of real processes: resident process memory, not the page cache of a tmpfs.
type MemoryConsumption struct{ experiment.Info }

var _ = experiment.Register(&MemoryConsumption{experiment.Info{
	ID: "T3", Name: "memory-consumption", Domain: "memory",
	Description: "Host RSS follows the heap (512 MiB, 2 GiB, 6 GiB) then the stack (512 MiB) a guest process really touches.",
}})

var _ experiment.Teardowner = (*MemoryConsumption)(nil)

// levels are the heap totals in MiB. Each touch step raises the heap touched
// to the level (the diagram reads them as levels, not increments): the process of a
// level holds the difference with the previous level.
var levels = []struct {
	label string
	mib   int64
}{{"512m", 512}, {"2g", 2048}, {"6g", 6144}}

// Run does several passes, then reports min, median, p95 and max.
func (x *MemoryConsumption) Run(e *experiment.E) {
	e.Log("heap levels are totals: 512 MiB, then 2 GiB, then 6 GiB of heap touched in all (not increments), then 512 MiB of stack")
	s := newSeries(e)
	defer s.report()
	for p := 1; p <= passes; p++ {
		if err := x.pass(e, s, p); err != nil {
			e.Warn("pass %d stopped err=%v", p, err)
			return
		}
	}
}

// pass runs T3 once in a new micro-VM.
func (x *MemoryConsumption) pass(e *experiment.E, s *series, p int) error {
	name := fmt.Sprintf("lb-t3-p%d", p)
	var vm *lab.VM
	if err := e.Step("start-8g"+sfx(p), func() error {
		var err error
		if vm, err = createVM(e, name, 8192, 0); err != nil {
			return err
		}
		if err := installMemtouch(e, vm); err != nil {
			return err
		}
		pause(e, 15*time.Second, "stabilization")
		rss, err := rssMiB(vm)
		s.add("rss-rest", p, rss, "MiB")
		return err
	}); err != nil {
		return err
	}
	defer deleteVM(e, vm)
	have := int64(0)
	for i, l := range levels {
		if err := e.Step("touch-"+l.label+sfx(p), func() error {
			err := touch(vm, l.label, int(l.mib-have), 0, i+1)
			have = l.mib
			return err
		}); err != nil {
			return err
		}
		if err := x.measure(e, vm, s, p, l.label); err != nil {
			return err
		}
	}
	// Stack apart from the heap: the difference with rss-6g is the stack.
	if err := e.Step("touch-stack-512m"+sfx(p), func() error { return touch(vm, "stack", 0, 512, len(levels)+1) }); err != nil {
		return err
	}
	if err := x.measure(e, vm, s, p, "stack-512m"); err != nil {
		return err
	}
	s.add("rss-stack-512m-delta", p, s.last("rss-stack-512m")-s.last("rss-6g"), "MiB")
	return nil
}

// measure records the host RSS and the guest free memory under the label.
func (x *MemoryConsumption) measure(e *experiment.E, vm *lab.VM, s *series, p int, label string) error {
	return e.Step("measure-"+label+sfx(p), func() error {
		pause(e, 3*time.Second, "settle")
		rss, err := rssMiB(vm)
		if err != nil {
			return err
		}
		mem, err := guestMem(vm)
		if err != nil {
			return err
		}
		s.add("rss-"+label, p, rss, "MiB")
		// MemAvailable is used as "free" memory: it includes reclaimable cache.
		s.add("guest-memfree-"+label, p, float64(mem.AvailableMiB), "MiB")
		return nil
	})
}

// Teardown removes every micro-VM of T3.
func (x *MemoryConsumption) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t3-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}
