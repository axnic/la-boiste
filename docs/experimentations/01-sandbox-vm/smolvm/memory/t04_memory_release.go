package memory

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// MemoryRelease is experimentation T4. It does not reuse the VM of T3. The heap is held by memtouch
// processes; the "release" step makes them free it (runtime/debug.FreeOSMemory).
type MemoryRelease struct {
	experiment.Info
	vm   *lab.VM
	rest float64
	s    samples
}

var _ = experiment.Register(&MemoryRelease{Info: experiment.Info{
	ID: "T4", Name: "memory-release", Domain: "memory",
	Description: "Heap freed in the guest returns to the host, measured at 5, 15 and 60 s.",
}})

var (
	_ experiment.Setuper    = (*MemoryRelease)(nil)
	_ experiment.Teardowner = (*MemoryRelease)(nil)
)

// prepare starts a micro-VM of 8 GB and touches every level, without measures.
func (x *MemoryRelease) prepare(e *experiment.E, p int) error {
	if x.vm != nil {
		deleteVM(e, x.vm)
		x.vm = nil
	}
	v, err := startVM(e, lab.Options{Name: fmt.Sprintf("lb-t4-p%d", p), MemoryMiB: 8192})
	if err != nil {
		return err
	}
	x.vm = v
	if err := installMemtouch(e, v); err != nil {
		return err
	}
	time.Sleep(10 * time.Second) // stabilization
	if x.rest, err = rssMiB(v); err != nil {
		return err
	}
	for i, l := range levels {
		if err := touch(v, l.Key, l.AddMiB, 0, i+1); err != nil {
			return fmt.Errorf("level %s: %w", l.Key, err)
		}
	}
	return nil
}

// Setup prepares the first pass. A failure fails the experimentation.
func (x *MemoryRelease) Setup(e *experiment.E) error {
	x.s = samples{}
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	if err := lab.Ready(ctx, e); err != nil {
		return err
	}
	return x.prepare(e, 1)
}

// Teardown removes every micro-VM of T4.
func (x *MemoryRelease) Teardown(e *experiment.E) { cleanup(e, "lb-t4-") }

// Run makes several passes, then records min, median, p95 and max.
func (x *MemoryRelease) Run(e *experiment.E) {
	for p := 1; p <= passes; p++ {
		if p > 1 && e.Step("setup"+suffix(p), func() error { return x.prepare(e, p) }) != nil {
			break
		}
		x.pass(e, suffix(p))
	}
	x.s.record(e, mib)
	if rest := median(x.s["rss-rest"]); len(x.s["rss-peak"]) > 0 {
		gap, back := median(x.s["rss-peak"])-rest, median(x.s["released-60s"])
		if back < 0.9*gap {
			e.Partial("release-ratio", fmt.Sprintf("the host got back %.0f MiB of the %.0f MiB above rest after 60 s", back, gap))
		}
	}
}

// pass runs the steps once on the prepared micro-VM.
func (x *MemoryRelease) pass(e *experiment.E, sfx string) {
	v := x.vm
	if v == nil {
		return
	}
	var peak float64
	if e.Step("measure-peak"+sfx, func() (err error) {
		peak, err = rssMiB(v)
		x.s.add("rss-rest", x.rest)
		x.s.add("rss-peak", peak)
		return err
	}) != nil {
		return
	}
	if e.Step("free-memory"+sfx, func() error { return releaseAll(v, len(levels)) }) != nil {
		return
	}
	freed := time.Now()
	var last float64
	for _, m := range []struct {
		key string
		at  time.Duration
	}{{"5s", 5 * time.Second}, {"15s", 15 * time.Second}, {"60s", 60 * time.Second}} {
		if e.Step("measure-"+m.key+sfx, func() (err error) {
			time.Sleep(time.Until(freed.Add(m.at)))
			if last, err = rssMiB(v); err == nil {
				x.s.add("rss-"+m.key, last)
			}
			return err
		}) != nil {
			return
		}
	}
	x.s.add("released-60s", peak-last)
}
