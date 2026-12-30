package memory

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// MemoryLimit is experimentation T1.
type MemoryLimit struct{ experiment.Info }

var _ = experiment.Register(&MemoryLimit{experiment.Info{
	ID: "T1", Name: "memory-limit", Domain: "memory",
	Description: "A memory limit (2, 8, 16 GB) does not reserve host RAM at rest.",
}})

var (
	_ experiment.Setuper    = (*MemoryLimit)(nil)
	_ experiment.Teardowner = (*MemoryLimit)(nil)
)

// Setup checks that the smolvm server answers.
func (x *MemoryLimit) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T1.
func (x *MemoryLimit) Teardown(e *experiment.E) { cleanup(e, "lb-t1-") }

// Run measures a micro-VM at rest for each limit.
func (x *MemoryLimit) Run(e *experiment.E) {
	rest := map[string]float64{} // rss after 2 min, by limit
	for _, l := range []struct {
		key string
		mib uint32
	}{{"2g", 2048}, {"8g", 8192}, {"16g", 16384}} {
		x.limit(e, l.key, l.mib, rest)
	}
	e.Step("compare-at-rest", func() error {
		if len(rest) < 3 {
			return fmt.Errorf("only %d of 3 limits measured", len(rest))
		}
		lo, hi := rest["2g"], rest["2g"]
		for _, v := range rest {
			lo, hi = min(lo, v), max(hi, v)
		}
		e.Log("rss at 2min: 2g=%.0f 8g=%.0f 16g=%.0f MiB, spread=%.0f MiB", rest["2g"], rest["8g"], rest["16g"], hi-lo)
		if hi > 0.1*16*1024 { // above 10% of the limit: host RAM is reserved
			return fmt.Errorf("RSS at rest is %.0f MiB for a 16 GiB limit: memory is reserved", hi)
		}
		return nil
	})
}

// limit runs steps 1 to 4 for one limit.
func (x *MemoryLimit) limit(e *experiment.E, key string, memMiB uint32, rest map[string]float64) {
	var v *lab.VM
	defer func() {
		if v != nil {
			deleteVM(e, v)
		}
	}()
	err := e.Step("start-"+key, func() (err error) {
		v, err = startVM(e, lab.Options{Name: "lb-t1-" + key, MemoryMiB: memMiB})
		return err
	})
	if err != nil {
		return
	}
	begin := time.Now()
	for _, m := range []struct {
		moment string
		at     time.Duration
	}{{"start", 0}, {"30s", 30 * time.Second}, {"2min", 2 * time.Minute}} {
		err := e.Step("measure-"+key+"-"+m.moment, func() error {
			time.Sleep(time.Until(begin.Add(m.at)))
			rss, err := rssMiB(v)
			if err != nil {
				return err
			}
			h, err := hostSum(v)
			if err != nil {
				return err
			}
			ctx, cancel := timeout(30 * time.Second)
			defer cancel()
			mem, err := v.Memory(ctx)
			if err != nil {
				return err
			}
			tag := key + "-" + m.moment
			e.Measure("rss-"+tag, rss, "MiB")
			e.Measure("vsz-"+tag, h.VSZMiB, "MiB")
			e.Measure("guest-memtotal-"+tag, float64(mem.TotalMiB), "MiB")
			if m.moment == "2min" {
				rest[key] = rss
			}
			return nil
		})
		if err != nil {
			return
		}
	}
}
