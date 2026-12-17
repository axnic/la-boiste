package memory

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// MemoryLoad is experimentation T5: 10 independent memtouch processes, each holding 300 MiB of heap.
type MemoryLoad struct{ experiment.Info }

var _ = experiment.Register(&MemoryLoad{experiment.Info{
	ID: "T5", Name: "memory-load", Domain: "memory",
	Description: "10 processes holding 300 MiB of heap each, in an 8 vCPU / 16 GB micro-VM: no crash, memory returns.",
}})

var (
	_ experiment.Setuper    = (*MemoryLoad)(nil)
	_ experiment.Teardowner = (*MemoryLoad)(nil)
)

const (
	loadProcs    = 10
	loadMiB      = 300
	loadInterval = 500 * time.Millisecond // host RSS sampling interval (DESIGN.md, T5)
)

// Setup checks that the smolvm server answers.
func (x *MemoryLoad) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T5.
func (x *MemoryLoad) Teardown(e *experiment.E) { cleanup(e, "lb-t5-") }

// Run makes several passes, then records min, median, p95 and max.
func (x *MemoryLoad) Run(e *experiment.E) {
	s := samples{}
	for p := 1; p <= passes; p++ {
		x.pass(e, p, s)
	}
	s.record(e, func(n string) string {
		if n == "crashes" {
			return "count"
		}
		return "MiB"
	})
	// The peak depends on the sampling interval: always record it next to the peak.
	e.Measure("sampling-interval", float64(loadInterval.Milliseconds()), "ms")
}

// pass runs the steps once, in a new micro-VM.
func (x *MemoryLoad) pass(e *experiment.E, p int, s samples) {
	sfx := suffix(p)
	var v *lab.VM
	defer func() {
		if v != nil {
			deleteVM(e, v)
		}
	}()
	if e.Step("start-8vcpu-16g"+sfx, func() (err error) {
		if v, err = startVM(e, lab.Options{Name: fmt.Sprintf("lb-t5-p%d", p), MemoryMiB: 16384, CPUs: 8}); err != nil {
			return err
		}
		if err = installMemtouch(e, v); err != nil {
			return err
		}
		ctx, cancel := timeout(30 * time.Second)
		defer cancel()
		mem, err := v.Memory(ctx)
		s.add("guest-memtotal", float64(mem.TotalMiB))
		return err
	}) != nil {
		return
	}
	// The processes are started but wait for the gate: they allocate on touch-10x300m.
	gate := guestOutDir + "/go"
	if e.Step("start-10-processes"+sfx, func() error {
		for i := 1; i <= loadProcs; i++ {
			if err := startToucher(v, fmt.Sprintf("p%d", i), loadMiB, 0, gate); err != nil {
				return err
			}
		}
		return nil
	}) != nil {
		return
	}
	stop := samplePeak(v, loadInterval)
	touchErr := e.Step("touch-10x300m"+sfx, func() error {
		if _, err := sh(v, "touch "+gate, 30*time.Second); err != nil {
			return err
		}
		return waitLines(v, "ready", loadProcs, 5*time.Minute)
	})
	peak := stop()
	if touchErr != nil {
		return
	}
	if e.Step("check-no-crash"+sfx, func() error {
		// The VM answers and the 10 memtouch processes are alive.
		out, err := sh(v, "pgrep memtouch | wc -l; true", 30*time.Second)
		if err != nil {
			return err
		}
		alive, err := strconv.Atoi(strings.TrimSpace(out))
		if err != nil {
			return fmt.Errorf("pgrep output %q: %w", out, err)
		}
		failed := max(loadProcs-alive, 0)
		s.add("crashes", float64(failed))
		if failed != 0 {
			return fmt.Errorf("%d of %d memtouch processes are gone", failed, loadProcs)
		}
		return nil
	}) != nil {
		return
	}
	e.Step("free-and-measure"+sfx, func() error {
		if err := releaseAll(v, loadProcs); err != nil {
			return err
		}
		time.Sleep(30 * time.Second)
		after, err := rssMiB(v)
		if err != nil {
			return err
		}
		e.Log("peak=%.0f MiB (sampling every %s) after-free=%.0f MiB", peak, loadInterval, after)
		s.add("rss-peak", peak)
		s.add("rss-after-free", after)
		s.add("memory-returned", peak-after)
		return nil
	})
}
