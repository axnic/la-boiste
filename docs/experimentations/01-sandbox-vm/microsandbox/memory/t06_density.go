package memory

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// Density is experimentation T6: 2, 4 then 8 micro-VMs of 2 GB run at once.
type Density struct {
	experiment.Info
	vms   []*lab.VM
	total map[int]float64 // total RSS by level
}

var _ = experiment.Register(&Density{Info: experiment.Info{
	ID: "T6", Name: "density", Domain: "memory",
	Description: "2, 4 then 8 micro-VMs of 2 GB run at once, without abnormal memory growth.",
}})

var _ experiment.Teardowner = (*Density)(nil)

// t6CPUWindow is the time over which the host CPU use is averaged.
const t6CPUWindow = 10 * time.Second

// grow starts micro-VMs until n run. The set is cumulative: the VMs of the
// previous level keep running.
func (x *Density) grow(e *experiment.E, n int) error {
	e.Log("cumulative set: %d running, adding %d to reach %d", len(x.vms), n-len(x.vms), n)
	for i := len(x.vms); i < n; i++ {
		start := time.Now()
		vm, err := createVM(e, fmt.Sprintf("lb-t6-%d", i), 2048, 0)
		if err != nil {
			return err
		}
		x.vms = append(x.vms, vm)
		e.Measure(fmt.Sprintf("start-ms-%d-%d", n, i), float64(time.Since(start).Milliseconds()), "ms")
	}
	return nil
}

// level measures the resources of the n running micro-VMs.
func (x *Density) level(e *experiment.E, n int) error {
	pause(e, 10*time.Second, "settle")
	before := make([]hostStat, n)
	for i := range x.vms {
		var err error
		if before[i], err = hostSnapshot(e, x.vms[i].Name()); err != nil {
			return err
		}
	}
	pause(e, t6CPUWindow, "cpu window")
	total, cpu, running := 0.0, 0.0, 0
	for i, vm := range x.vms {
		h, err := hostSnapshot(e, vm.Name())
		if err != nil {
			return err
		}
		total += h.RSSMiB
		cpu += (h.CPUTimeS - before[i].CPUTimeS) / t6CPUWindow.Seconds() * 100
		e.Measure(fmt.Sprintf("rss-per-vm-%d-%d", n, i), h.RSSMiB, "MiB")
		if _, err := guestSh(vm, "true", 30*time.Second); err == nil {
			running++
		}
	}
	x.total[n] = total
	e.Measure(fmt.Sprintf("total-rss-%d", n), total, "MiB")
	e.Measure(fmt.Sprintf("cpu-%d", n), cpu, "%")
	e.Measure(fmt.Sprintf("running-%d", n), float64(running), "count")
	if running != n {
		return fmt.Errorf("%d of %d micro-VMs respond", running, n)
	}
	return nil
}

// Run starts 2, 4 then 8 micro-VMs and measures each level.
func (x *Density) Run(e *experiment.E) {
	x.total = map[int]float64{}
	for _, n := range []int{2, 4, 8} {
		if e.Step(fmt.Sprintf("start-%d", n), func() error { return x.grow(e, n) }) != nil {
			return
		}
		if e.Step(fmt.Sprintf("measure-%d", n), func() error { return x.level(e, n) }) != nil {
			return
		}
	}
	e.Step("compare", func() error {
		for _, n := range []int{2, 4, 8} {
			e.Log("level=%d total_rss=%.0f MiB rss_per_vm=%.0f MiB", n, x.total[n], x.total[n]/float64(n))
		}
		perVM2, perVM8 := x.total[2]/2, x.total[8]/8
		growth := (perVM8/perVM2 - 1) * 100
		e.Measure("rss-per-vm-growth-8-vs-2", growth, "%")
		if growth > 50 {
			return fmt.Errorf("RSS per micro-VM grows by %.0f%% between 2 and 8 micro-VMs", growth)
		}
		return nil
	})
}

// Teardown removes every micro-VM of T6.
func (x *Density) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t6-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}
