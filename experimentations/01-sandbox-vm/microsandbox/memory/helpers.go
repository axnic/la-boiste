package memory

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// passes is the number of passes of the experimentations that report statistics.
const passes = 3

// sfx returns the step-name suffix of pass p (none for the first pass).
func sfx(p int) string {
	if p == 1 {
		return ""
	}
	return fmt.Sprintf("-p%d", p)
}

// createVM starts a micro-VM, with a deadline.
func createVM(e *experiment.E, name string, memMiB uint32, cpus uint8) (*lab.VM, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return lab.Create(ctx, e, lab.Options{Name: name, MemoryMiB: memMiB, CPUs: cpus})
}

// deleteVM removes a micro-VM and logs (but does not return) an error: Teardown cleans up.
func deleteVM(e *experiment.E, vm *lab.VM) {
	if vm == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := vm.Delete(ctx); err != nil {
		e.Warn("delete vm err=%v", err)
	}
}

// guestSh runs cmd in the guest and fails on a non-zero exit code.
func guestSh(vm *lab.VM, cmd string, timeout time.Duration) (string, error) {
	r, err := vm.Exec(context.Background(), cmd, timeout)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return r.Output(), fmt.Errorf("guest command %q: exit %d: %s", cmd, r.ExitCode, r.Output())
	}
	return r.Output(), nil
}

// guestMem reads the guest memory, with a deadline.
func guestMem(vm *lab.VM) (lab.Mem, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return vm.Memory(ctx)
}

// pause logs and sleeps.
func pause(e *experiment.E, d time.Duration, why string) {
	e.Debug("pause duration=%s why=%s", d, why)
	time.Sleep(d)
}

// hostStat is a snapshot of the host process of one micro-VM.
type hostStat struct {
	RSSMiB, VSZMiB float64
	CPUTimeS       float64
}

// hostSnapshot reads RSS, VSZ and CPU time of the process of micro-VM name with ps.
func hostSnapshot(e *experiment.E, name string) (hostStat, error) {
	out, err := e.Exec("ps-"+name, "ps", "-ww", "-axo", "pid=,rss=,vsz=,time=,command=")
	if err != nil {
		return hostStat{}, fmt.Errorf("ps: %w", err)
	}
	var s hostStat
	found := false
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 5 || f[4] == "ps" {
			continue
		}
		cmd := strings.Join(f[4:], " ")
		if !strings.Contains(cmd, "--name "+name+" ") && !strings.HasSuffix(cmd, "--name "+name) {
			continue
		}
		rss, err1 := strconv.ParseFloat(f[1], 64)
		vsz, err2 := strconv.ParseFloat(f[2], 64)
		cpu, err3 := parseCPUTime(f[3])
		if err1 != nil || err2 != nil || err3 != nil {
			return hostStat{}, fmt.Errorf("ps: cannot parse line %q", line)
		}
		s.RSSMiB += rss / 1024
		s.VSZMiB += vsz / 1024
		s.CPUTimeS += cpu
		found = true
	}
	if !found {
		return hostStat{}, fmt.Errorf("no host process for micro-VM %s", name)
	}
	return s, nil
}

// parseCPUTime parses the ps time format [[H:]M:]S[.cc] into seconds.
func parseCPUTime(s string) (float64, error) {
	total := 0.0
	for _, part := range strings.Split(s, ":") {
		v, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return 0, fmt.Errorf("cpu time %q: %w", s, err)
		}
		total = total*60 + v
	}
	return total, nil
}

// rssMiB returns the host RSS of the micro-VM in MiB.
func rssMiB(vm *lab.VM) (float64, error) {
	v, err := vm.HostRSSMiB()
	return float64(v), err
}

// samplePeak samples the host RSS every interval and returns a stop function
// that gives the highest value seen.
func samplePeak(vm *lab.VM, interval time.Duration) (stop func() float64) {
	done, finished := make(chan struct{}), make(chan struct{})
	var mu sync.Mutex
	peak := 0.0
	go func() {
		defer close(finished)
		for {
			if v, err := rssMiB(vm); err == nil {
				mu.Lock()
				peak = max(peak, v)
				mu.Unlock()
			}
			select {
			case <-done:
				return
			case <-time.After(interval):
			}
		}
	}()
	return func() float64 {
		close(done)
		<-finished
		mu.Lock()
		defer mu.Unlock()
		return peak
	}
}

// series collects one value per pass for each measure, then reports min,
// median, p95 and max.
type series struct {
	e     *experiment.E
	vals  map[string][]float64
	units map[string]string
	order []string
}

// newSeries returns an empty series.
func newSeries(e *experiment.E) *series {
	return &series{e: e, vals: map[string][]float64{}, units: map[string]string{}}
}

// add records the value of measure name in pass p.
func (s *series) add(name string, p int, v float64, unit string) {
	if _, ok := s.vals[name]; !ok {
		s.order = append(s.order, name)
	}
	s.vals[name] = append(s.vals[name], v)
	s.units[name] = unit
	s.e.Measure(fmt.Sprintf("%s-p%d", name, p), v, unit)
}

// last returns the latest value added to measure name (0 if none).
func (s *series) last(name string) float64 {
	v := s.vals[name]
	if len(v) == 0 {
		return 0
	}
	return v[len(v)-1]
}

// report records <name>-min, -median, -p95 and -max of every measure.
func (s *series) report() {
	for _, name := range s.order {
		v := append([]float64(nil), s.vals[name]...)
		sort.Float64s(v)
		n := len(v)
		med := v[n/2]
		if n%2 == 0 {
			med = (v[n/2-1] + v[n/2]) / 2
		}
		p95 := v[min(n-1, int(0.95*float64(n)+0.999999)-1)] // nearest rank
		u := s.units[name]
		s.e.Measure(name+"-min", v[0], u)
		s.e.Measure(name+"-median", med, u)
		s.e.Measure(name+"-p95", p95, u)
		s.e.Measure(name+"-max", v[n-1], u)
	}
}
