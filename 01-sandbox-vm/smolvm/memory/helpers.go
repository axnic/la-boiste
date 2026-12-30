package memory

import (
	"context"
	"fmt"
	"math"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"la-boiste/experimentations/internal/hostmem"
	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// passes is the number of full passes of the experimentations that report
// min, median, p95 and max (DESIGN.md, T3 / T4). Each pass uses a new micro-VM.
const passes = 3

// level is one heap level of T3 and T4. The diagram reads the levels as
// totals: AddMiB is the heap held by the memtouch process of the level, so
// that the heap touched in all reaches TotalMiB.
type level struct {
	Key              string
	AddMiB, TotalMiB int
}

var levels = []level{{"512m", 512, 512}, {"2g", 1536, 2048}, {"6g", 4096, 6144}}

// suffix names the steps of pass n: no suffix for the first one.
func suffix(n int) string {
	if n == 1 {
		return ""
	}
	return fmt.Sprintf("-p%d", n)
}

// timeout returns a context with a deadline, so that no call can hang.
func timeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

// startVM creates and starts a micro-VM with short deadlines.
func startVM(e *experiment.E, o lab.Options) (*lab.VM, error) {
	ctx, cancel := timeout(3 * time.Minute)
	defer cancel()
	v, err := lab.Create(ctx, e, o)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// deleteVM removes a micro-VM and logs a failure.
func deleteVM(e *experiment.E, v *lab.VM) {
	ctx, cancel := timeout(time.Minute)
	defer cancel()
	if err := v.Delete(ctx); err != nil {
		e.Warn("delete vm: %v", err)
	}
}

// cleanup removes every micro-VM of the experimentation. Used by Teardown.
func cleanup(e *experiment.E, prefix string) {
	if err := lab.CleanupPrefix(e, prefix); err != nil {
		e.Warn("cleanup %s: %v", prefix, err)
	}
}

// sh runs cmd in the guest and returns the trimmed stdout. A non-zero exit
// code is an error.
func sh(v *lab.VM, cmd string, d time.Duration) (string, error) {
	ctx, cancel := timeout(d + 10*time.Second)
	defer cancel()
	r, err := v.Exec(ctx, cmd, d)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("guest command %q: exit %d: %s", cmd, r.ExitCode, r.Output())
	}
	return strings.TrimSpace(r.Stdout), nil
}

// rssMiB returns the host RSS of the micro-VM. No process found is an error,
// never a 0 that looks like a measure.
func rssMiB(v *lab.VM) (float64, error) {
	n, err := v.HostRSSMiB()
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, fmt.Errorf("no host process found for %s", v.Name())
	}
	return float64(n), nil
}

// samplePeak reads the host RSS every interval until stop is called. stop
// returns the highest value seen (0 if nothing could be read).
func samplePeak(v *lab.VM, interval time.Duration) (stop func() float64) {
	done, out := make(chan struct{}), make(chan float64, 1)
	go func() {
		var peak float64
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			if r, err := rssMiB(v); err == nil {
				peak = math.Max(peak, r)
			}
			select {
			case <-done:
				out <- peak
				return
			case <-t.C:
			}
		}
	}()
	return func() float64 { close(done); return <-out }
}

// hostProc is a host process as seen by ps.
type hostProc struct {
	VSZMiB  float64
	CPUPct  float64 // ps %cpu
	CPUSec  float64 // cumulative CPU time
	Command string
}

// hostSum adds VSZ, %cpu and CPU time of the host processes of the micro-VMs.
// The smolvm command line does not hold the VM name, so the PID comes from the
// server. The VM process has no child process.
func hostSum(vms ...*lab.VM) (hostProc, error) {
	var s hostProc
	for _, v := range vms {
		pid, err := v.HostPID()
		if err != nil {
			return hostProc{}, err
		}
		out, err := exec.Command("ps", "-o", "%cpu=,time=,vsz=", "-p", strconv.Itoa(pid)).Output()
		if err != nil {
			return hostProc{}, fmt.Errorf("ps -p %d: %w", pid, err)
		}
		f := strings.Fields(string(out))
		if len(f) < 3 {
			return hostProc{}, fmt.Errorf("ps -p %d: unexpected output %q", pid, out)
		}
		pct, _ := strconv.ParseFloat(f[0], 64)
		vsz, _ := strconv.ParseFloat(f[2], 64)
		s.VSZMiB += vsz / 1024
		s.CPUPct += pct
		s.CPUSec += parseCPUTime(f[1])
	}
	return s, nil
}

// parseCPUTime reads the ps time format ([h:]m:ss.cc) as seconds.
func parseCPUTime(s string) float64 {
	var sec float64
	for _, p := range strings.Split(s, ":") {
		v, _ := strconv.ParseFloat(p, 64)
		sec = sec*60 + v
	}
	return sec
}

// samples collects the values of each measure over the passes.
type samples map[string][]float64

func (s samples) add(name string, v float64) { s[name] = append(s[name], v) }

// last returns the latest value added to name (0 if none).
func (s samples) last(name string) float64 {
	if v := s[name]; len(v) > 0 {
		return v[len(v)-1]
	}
	return 0
}

// record logs min, median, p95 and max of every measure (DESIGN.md, T3 / T4).
func (s samples) record(e *experiment.E, unit func(name string) string) {
	names := make([]string, 0, len(s))
	for n := range s {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		mn, md, p95, mx := summarize(s[n])
		u := unit(n)
		e.Measure(n+"-min", mn, u)
		e.Measure(n+"-median", md, u)
		e.Measure(n+"-p95", p95, u)
		e.Measure(n+"-max", mx, u)
	}
}

// summarize returns min, median, p95 (nearest rank) and max of v.
func summarize(v []float64) (mn, md, p95, mx float64) {
	c := append([]float64(nil), v...)
	sort.Float64s(c)
	n := len(c)
	md = c[n/2]
	if n%2 == 0 {
		md = (c[n/2-1] + c[n/2]) / 2
	}
	return c[0], md, c[int(math.Ceil(0.95*float64(n)))-1], c[n-1]
}

// median is the middle value of v.
func median(v []float64) float64 { _, md, _, _ := summarize(v); return md }

// mib is the unit of every measure unless unitOf says otherwise.
func mib(string) string { return "MiB" }

// hostmemServer returns the RSS in MiB of the smolvm server process.
func hostmemServer() (float64, error) {
	n, err := hostmem.TotalRSSMiB("smolvm-bin serve")
	if err != nil || n == 0 {
		return 0, fmt.Errorf("smolvm serve rss: %d MiB: %v", n, err)
	}
	return float64(n), nil
}
