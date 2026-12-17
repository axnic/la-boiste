package memory

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// MemoryLimit is experimentation T1: a memory limit does not reserve host RAM at rest.
type MemoryLimit struct {
	experiment.Info
	vms map[string]*lab.VM // by limit label
}

var _ = experiment.Register(&MemoryLimit{Info: experiment.Info{
	ID: "T1", Name: "memory-limit", Domain: "memory",
	Description: "A memory limit (2, 8, 16 GB) does not reserve host RAM at rest.",
}})

var _ experiment.Teardowner = (*MemoryLimit)(nil)

// t1Limits are the limits tested, in order.
var t1Limits = []struct {
	label string
	mib   uint32
}{{"2g", 2048}, {"8g", 8192}, {"16g", 16384}}

// Run starts one micro-VM per limit and measures it at start, 30 s and 2 min.
func (x *MemoryLimit) Run(e *experiment.E) {
	x.vms = map[string]*lab.VM{}
	rest := map[string]float64{} // RSS at 2 min, by limit
	for _, l := range t1Limits {
		name := "lb-t1-" + l.label
		if err := e.Step("start-"+l.label, func() error {
			vm, err := createVM(e, name, l.mib, 0)
			x.vms[l.label] = vm
			return err
		}); err != nil {
			return
		}
		moments := []struct {
			label string
			wait  time.Duration // pause before measuring, since the previous moment
		}{{"start", 0}, {"30s", 30 * time.Second}, {"2min", 90 * time.Second}}
		for _, m := range moments {
			if err := e.Step(fmt.Sprintf("measure-%s-%s", l.label, m.label), func() error {
				pause(e, m.wait, "moment "+m.label)
				h, err := hostSnapshot(e, name)
				if err != nil {
					return err
				}
				mem, err := guestMem(x.vms[l.label])
				if err != nil {
					return err
				}
				id := l.label + "-" + m.label
				e.Measure("rss-"+id, h.RSSMiB, "MiB")
				e.Measure("vsz-"+id, h.VSZMiB, "MiB")
				e.Measure("guest-memtotal-"+id, float64(mem.TotalMiB), "MiB")
				if m.label == "2min" {
					rest[l.label] = h.RSSMiB
				}
				return nil
			}); err != nil {
				return
			}
		}
		deleteVM(e, x.vms[l.label]) // one micro-VM at a time, so limits do not disturb each other
	}
	e.Step("compare-at-rest", func() error {
		lo, hi := rest["2g"], rest["16g"]
		e.Log("rss at rest 2g=%.0f 8g=%.0f 16g=%.0f MiB; 16g/2g=%.2f (limit ratio is 8)", lo, rest["8g"], hi, hi/lo)
		if hi > 0.1*16*1024 { // above 10% of the limit: host RAM is reserved
			return fmt.Errorf("RSS at rest is %.0f MiB for a 16 GiB limit (2g=%.0f MiB): memory is reserved", hi, lo)
		}
		return nil
	})
}

// Teardown removes every micro-VM of T1.
func (x *MemoryLimit) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t1-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}
