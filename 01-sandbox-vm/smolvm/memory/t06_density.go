package memory

import (
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// Density is experimentation T6.
type Density struct{ experiment.Info }

var _ = experiment.Register(&Density{experiment.Info{
	ID: "T6", Name: "density", Domain: "memory",
	Description: "2, 4 then 8 micro-VMs of 2 GB run at once, without abnormal memory growth.",
}})

var (
	_ experiment.Setuper    = (*Density)(nil)
	_ experiment.Teardowner = (*Density)(nil)
)

// Setup checks that the smolvm server answers.
func (x *Density) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T6.
func (x *Density) Teardown(e *experiment.E) { cleanup(e, "lb-t6-") }

// Run starts 2, 4 then 8 micro-VMs. The sets are cumulative: each level adds
// micro-VMs to the running ones.
func (x *Density) Run(e *experiment.E) {
	var vms []*lab.VM
	defer func() {
		for _, v := range vms {
			deleteVM(e, v)
		}
	}()
	perVM := map[int]float64{} // mean RSS of one micro-VM, by level
	for _, n := range []int{2, 4, 8} {
		if e.Step(fmt.Sprintf("start-%d", n), func() error {
			e.Log("level %d: adding %d micro-VMs to the %d running", n, n-len(vms), len(vms))
			for len(vms) < n {
				idx := len(vms) + 1
				t := time.Now()
				v, err := startVM(e, lab.Options{Name: fmt.Sprintf("lb-t6-%d", idx), MemoryMiB: 2048})
				if err != nil {
					return err
				}
				vms = append(vms, v)
				e.Measure(fmt.Sprintf("start-ms-%d-%d", n, idx), float64(time.Since(t).Milliseconds()), "ms")
			}
			return nil
		}) != nil {
			return
		}
		if e.Step(fmt.Sprintf("measure-%d", n), func() error {
			time.Sleep(15 * time.Second)
			var total float64
			for i, v := range vms {
				rss, err := rssMiB(v)
				if err != nil {
					return err
				}
				e.Measure(fmt.Sprintf("rss-per-vm-%d-%d", n, i+1), rss, "MiB")
				total += rss
			}
			e.Measure(fmt.Sprintf("total-rss-%d", n), total, "MiB")
			perVM[n] = total / float64(n)
			h, err := hostSum(vms...)
			if err != nil {
				return err
			}
			e.Measure(fmt.Sprintf("cpu-%d", n), h.CPUPct, "%")
			// The server may hold memory itself: record it apart from the VM RSS.
			if srv, err := hostmemServer(); err == nil {
				e.Measure(fmt.Sprintf("server-rss-%d", n), srv, "MiB")
			} else {
				e.Warn("server rss: %v", err)
			}
			ctx, cancel := timeout(30 * time.Second)
			defer cancel()
			infos, err := lab.List(ctx, e)
			if err != nil {
				return err
			}
			running := 0
			for _, i := range infos {
				if strings.HasPrefix(i.Name, "lb-t6-") && strings.EqualFold(i.State, "running") {
					running++
				}
			}
			e.Measure(fmt.Sprintf("running-%d", n), float64(running), "count")
			if running != n {
				e.Warn("level %d: %d micro-VMs running (states may use another word than running)", n, running)
			}
			return nil
		}) != nil {
			return
		}
	}
	e.Step("compare", func() error {
		for _, n := range []int{2, 4, 8} {
			e.Log("level %d: mean rss per micro-VM %.0f MiB", n, perVM[n])
		}
		if perVM[8] > 1.5*perVM[2] {
			e.Partial("abnormal-growth", fmt.Sprintf("RSS per micro-VM grew from %.0f to %.0f MiB between 2 and 8", perVM[2], perVM[8]))
		}
		return nil
	})
}
