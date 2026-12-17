package memory

import (
	"fmt"
	"strconv"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// CPULimit is experimentation T7: the micro-VM uses the configured number of vCPU.
type CPULimit struct {
	experiment.Info
	vms map[int]*lab.VM
	cpu map[int]float64 // host CPU % by vCPU count
}

var _ = experiment.Register(&CPULimit{Info: experiment.Info{
	ID: "T7", Name: "cpu-limit", Domain: "memory",
	Description: "The micro-VM uses the configured number of vCPU (1, 2, 4).",
}})

var _ experiment.Teardowner = (*CPULimit)(nil)

// t7Load is the same constant load for every level: 4 busy loops for 30 s,
// so that 1 and 2 vCPU are saturated and 4 vCPU are fully used.
const (
	t7Duration = 30
	t7Load     = `for i in 1 2 3 4; do timeout 30 sh -c 'while :; do :; done' & done; wait`
)

// Run starts one micro-VM per vCPU count and loads it.
func (x *CPULimit) Run(e *experiment.E) {
	x.vms, x.cpu = map[int]*lab.VM{}, map[int]float64{}
	for _, n := range []int{1, 2, 4} {
		name := fmt.Sprintf("lb-t7-%d", n)
		if e.Step(fmt.Sprintf("start-%dvcpu", n), func() error {
			vm, err := createVM(e, name, 1024, uint8(n))
			x.vms[n] = vm
			return err
		}) != nil {
			return
		}
		if e.Step(fmt.Sprintf("load-%dvcpu", n), func() error {
			pause(e, 5*time.Second, "settle")
			out, err := guestSh(x.vms[n], "nproc", 30*time.Second)
			if err != nil {
				return err
			}
			nproc, err := strconv.Atoi(out)
			if err != nil {
				return fmt.Errorf("nproc %q: %w", out, err)
			}
			e.Measure(fmt.Sprintf("guest-nproc-%d", n), float64(nproc), "count")
			before, err := hostSnapshot(e, name)
			if err != nil {
				return err
			}
			start := time.Now()
			if _, err := guestSh(x.vms[n], t7Load, (t7Duration+60)*time.Second); err != nil {
				return err
			}
			wall := time.Since(start).Seconds()
			after, err := hostSnapshot(e, name)
			if err != nil {
				return err
			}
			cpuTime := after.CPUTimeS - before.CPUTimeS
			x.cpu[n] = cpuTime / wall * 100
			e.Measure(fmt.Sprintf("host-cpu-time-%d", n), cpuTime, "s")
			e.Measure(fmt.Sprintf("host-cpu-%d", n), x.cpu[n], "%")
			deleteVM(e, x.vms[n]) // one micro-VM at a time, so levels do not disturb each other
			if nproc != n {
				return fmt.Errorf("guest sees %d CPUs, configured %d", nproc, n)
			}
			return nil
		}) != nil {
			return
		}
	}
	e.Step("compare-cpu", func() error {
		e.Log("host cpu%% 1=%.0f 2=%.0f 4=%.0f (100 = one full core)", x.cpu[1], x.cpu[2], x.cpu[4])
		for _, n := range []int{1, 2, 4} {
			if x.cpu[n] > float64(n)*100*1.2 {
				return fmt.Errorf("host CPU %.0f%% exceeds %d vCPU", x.cpu[n], n)
			}
		}
		if x.cpu[4] < 2*x.cpu[1] {
			return fmt.Errorf("host CPU does not scale with vCPU: 1=%.0f%% 4=%.0f%%", x.cpu[1], x.cpu[4])
		}
		return nil
	})
}

// Teardown removes every micro-VM of T7.
func (x *CPULimit) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t7-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}
