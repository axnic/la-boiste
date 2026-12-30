package memory

import (
	"fmt"
	"strconv"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// CPULimit is experimentation T7.
type CPULimit struct{ experiment.Info }

var _ = experiment.Register(&CPULimit{experiment.Info{
	ID: "T7", Name: "cpu-limit", Domain: "memory",
	Description: "The micro-VM uses the configured number of vCPU (1, 2, 4).",
}})

var (
	_ experiment.Setuper    = (*CPULimit)(nil)
	_ experiment.Teardowner = (*CPULimit)(nil)
)

// cpuLoad is the same for every level: 8 busy loops (more than any level has
// vCPU) for 20 s.
const (
	cpuLoadSecs = 20
	cpuLoad     = `for i in 1 2 3 4 5 6 7 8; do timeout 20 sh -c 'while :; do :; done' & done; wait`
)

// Setup checks that the smolvm server answers.
func (x *CPULimit) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T7.
func (x *CPULimit) Teardown(e *experiment.E) { cleanup(e, "lb-t7-") }

// Run loads a new micro-VM for each vCPU count.
func (x *CPULimit) Run(e *experiment.E) {
	hostCPU := map[int]float64{}
	for _, n := range []int{1, 2, 4} {
		var v *lab.VM
		if e.Step(fmt.Sprintf("start-%dvcpu", n), func() (err error) {
			v, err = startVM(e, lab.Options{Name: fmt.Sprintf("lb-t7-%d", n), CPUs: uint8(n)})
			return err
		}) != nil {
			return
		}
		err := e.Step(fmt.Sprintf("load-%dvcpu", n), func() error {
			out, err := sh(v, "nproc", 20*time.Second)
			if err != nil {
				return err
			}
			nproc, err := strconv.Atoi(out)
			if err != nil {
				return fmt.Errorf("nproc output %q: %w", out, err)
			}
			e.Measure(fmt.Sprintf("guest-nproc-%d", n), float64(nproc), "count")
			before, err := hostSum(v)
			if err != nil {
				return err
			}
			start := time.Now()
			if _, err := sh(v, cpuLoad, (cpuLoadSecs+30)*time.Second); err != nil {
				return err
			}
			wall := time.Since(start).Seconds()
			after, err := hostSum(v)
			if err != nil {
				return err
			}
			cpuTime := after.CPUSec - before.CPUSec
			hostCPU[n] = cpuTime / wall * 100
			e.Measure(fmt.Sprintf("host-cpu-%d", n), hostCPU[n], "%")
			e.Measure(fmt.Sprintf("host-cpu-time-%d", n), cpuTime, "s")
			return nil
		})
		deleteVM(e, v)
		if err != nil {
			return
		}
	}
	e.Step("compare-cpu", func() error {
		for _, n := range []int{1, 2, 4} {
			e.Log("%d vCPU: host cpu %.0f%% (limit %d%%)", n, hostCPU[n], n*100)
			if hostCPU[n] > float64(n)*100*1.25 {
				e.Partial(fmt.Sprintf("cpu-above-limit-%d", n), fmt.Sprintf("the VM used %.0f%% of host CPU with %d vCPU", hostCPU[n], n))
			}
		}
		return nil
	})
}
