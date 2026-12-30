package memory

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// MemoryConsumption is experimentation T3. The guest touches heap (memtouch --heap, three levels)
// and then stack (memtouch --stack, one extra step) of real processes: resident process memory,
// not the page cache of a tmpfs.
type MemoryConsumption struct{ experiment.Info }

var _ = experiment.Register(&MemoryConsumption{experiment.Info{
	ID: "T3", Name: "memory-consumption", Domain: "memory",
	Description: "Host RSS follows the heap (512 MiB, 2 GiB, 6 GiB) then the stack (512 MiB) a guest process really touches.",
}})

var (
	_ experiment.Setuper    = (*MemoryConsumption)(nil)
	_ experiment.Teardowner = (*MemoryConsumption)(nil)
)

// Setup checks that the smolvm server answers.
func (x *MemoryConsumption) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T3.
func (x *MemoryConsumption) Teardown(e *experiment.E) { cleanup(e, "lb-t3-") }

// Run makes several passes, then records min, median, p95 and max.
func (x *MemoryConsumption) Run(e *experiment.E) {
	s := samples{}
	for p := 1; p <= passes; p++ {
		x.pass(e, p, s)
	}
	s.record(e, mib)
}

// pass runs the steps once, in a new micro-VM.
func (x *MemoryConsumption) pass(e *experiment.E, p int, s samples) {
	sfx := suffix(p)
	var v *lab.VM
	defer func() {
		if v != nil {
			deleteVM(e, v)
		}
	}()
	if e.Step("start-8g"+sfx, func() (err error) {
		if v, err = startVM(e, lab.Options{Name: fmt.Sprintf("lb-t3-p%d", p), MemoryMiB: 8192}); err != nil {
			return err
		}
		if err = installMemtouch(e, v); err != nil {
			return err
		}
		time.Sleep(10 * time.Second) // stabilization
		rss, err := rssMiB(v)
		s.add("rss-rest", rss)
		return err
	}) != nil {
		return
	}
	measure := func(key string) error {
		return e.Step("measure-"+key+sfx, func() error {
			time.Sleep(5 * time.Second)
			rss, err := rssMiB(v)
			if err != nil {
				return err
			}
			ctx, cancel := timeout(30 * time.Second)
			defer cancel()
			mem, err := v.Memory(ctx)
			if err != nil {
				return err
			}
			s.add("rss-"+key, rss)
			s.add("guest-memfree-"+key, float64(mem.AvailableMiB)) // MemAvailable
			return nil
		})
	}
	for i, l := range levels {
		e.Log("level %s: heap +%d MiB, %d MiB of heap in total", l.Key, l.AddMiB, l.TotalMiB)
		if e.Step("touch-"+l.Key+sfx, func() error { return touch(v, l.Key, l.AddMiB, 0, i+1) }) != nil {
			return
		}
		if measure(l.Key) != nil {
			return
		}
	}
	// Stack apart from the heap: the difference with rss-6g is the stack.
	if e.Step("touch-stack-512m"+sfx, func() error { return touch(v, "stack", 0, 512, len(levels)+1) }) != nil {
		return
	}
	if measure("stack-512m") != nil {
		return
	}
	s.add("rss-stack-512m-delta", s.last("rss-stack-512m")-s.last("rss-6g"))
}
