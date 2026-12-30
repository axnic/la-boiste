package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"sort"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/internal/hostmem"
	"la-boiste/experimentations/microsandbox/lab"
)

// StartTime is experimentation T17: start time of a micro-VM with the image cached.
//
// Definitions, identical in every tool so that the numbers compare:
//   - cold: no lb- micro-VM exists (all are deleted first), then an idle wait of 5 s, then create+start.
//   - warm: create+start right after the previous run was deleted, without idle wait.
//   - create-ms: from the create call until it returns, the micro-VM being started.
//   - guest-ready-ms: from the create call until the command "true" run in the guest exits 0.
//   - ssh-ready-ms: from the create call until the guest port 22 answers with an SSH identification string ("SSH-"); the wait lasts at most 5 s after guest-ready-ms. Partial when the image has no sshd.
//   - hypervisor-ms: from the create call until a host process carries the micro-VM name (the virtualization process runs), observed by polling the host process list. Partial when no such process is seen.
//
// Each metric is a series of 10 cold and 30 warm runs, reported as min, median, p95 (nearest rank) and max, in ms.
type StartTime struct {
	experiment.Info
	// samples["<metric>-<state>"] holds one value in ms per run.
	samples    map[string][]float64
	sshMissing int
	hypMissing int
}

var _ = experiment.Register(&StartTime{Info: experiment.Info{
	ID:          "T17",
	Name:        "start-time",
	Domain:      "lifecycle",
	Description: "Starting a micro-VM with the image cached gives a working guest and SSH in a few hundred ms (10 cold, 30 warm runs).",
}})

var (
	_ experiment.Setuper    = (*StartTime)(nil)
	_ experiment.Teardowner = (*StartTime)(nil)
)

const (
	coldIdle = 5 * time.Second
	coldRuns = 10
	warmRuns = 30
	// t17Image already contains sshd (plain alpine has none), so no package is
	// installed in the measured path: the image is pulled once in Setup.
	// It has no init that starts sshd: the start path runs sshdStart after guest-ready.
	t17Image = "panubo/sshd"
	// sshdStart generates one ed25519 host key (a few ms, as a first boot would) and starts sshd as a daemon on port 22.
	// The trailing true keeps sshd from being the last command of sh -c, which would exec it and block the call.
	sshdStart = "mkdir -p /run/sshd && ssh-keygen -q -t ed25519 -N '' -f /etc/ssh/ssh_host_ed25519_key && /usr/sbin/sshd -o HostKey=/etc/ssh/ssh_host_ed25519_key -o PermitRootLogin=prohibit-password -E /tmp/sshd.log </dev/null >/dev/null 2>&1; true"
	// sshWait bounds the SSH check after guest-ready; a longer wait would make every run without sshd slow.
	sshWait = 5 * time.Second
)

// Setup checks the runtime and the image cache, primes the cache and logs the definition.
func (x *StartTime) Setup(e *experiment.E) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := lab.Ready(ctx, e); err != nil {
		return err
	}
	x.samples = map[string][]float64{}
	e.Log("definition: cold = no lb- micro-VM exists, then 5 s idle, then create+start; warm = create+start right after the previous run was deleted")
	// Prime the cache with one run (pulls the image if needed); the run is not a sample.
	if _, err := x.once(e, "prime", 1); err != nil {
		return fmt.Errorf("prime image cache: %w", err)
	}
	return imageCached(e)
}

// imageCached checks that the default image is in the local cache.
func imageCached(e *experiment.E) error {
	// SDK gap: image cache listing (no ImageHandle list function in the Go SDK).
	out, err := e.Exec("image-ls", "msb", "image", "ls")
	if err != nil {
		return fmt.Errorf("msb image ls: %w", err)
	}
	if !strings.Contains(out, t17Image) {
		return fmt.Errorf("image %q not in the cache after priming: %q", t17Image, out)
	}
	return nil
}

// deleteAllLB deletes every lb- micro-VM and fails if one is still listed.
// Volumes are not touched.
func deleteAllLB(e *experiment.E) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	vms, err := lab.List(ctx, e)
	if err != nil {
		return err
	}
	for _, vm := range vms {
		if err := forceRemove(e, vm.Name); err != nil {
			return err
		}
	}
	left, err := lab.List(ctx, e)
	if err != nil {
		return err
	}
	if len(left) != 0 {
		return fmt.Errorf("%d lb- micro-VM still listed before a cold run: %v", len(left), left)
	}
	return nil
}

// once creates and starts one micro-VM, records the four times, then deletes it.
// The name carries the state and the run number, zero padded, so that no name
// is a prefix of another one.
func (x *StartTime) once(e *experiment.E, state string, n int) (map[string]float64, error) {
	name := fmt.Sprintf("lb-t17-%s-%02d", state, n)
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	t0 := time.Now()
	watchCtx, stopWatch := context.WithCancel(ctx)
	hyp := watchHypervisor(watchCtx, name, t0)
	vm, err := lab.Create(ctx, e, lab.Options{Name: name, Image: t17Image, Ports: []lab.Port{{Host: uint16(port), Guest: 22}}})
	createD := time.Since(t0)
	stopWatch()
	h := <-hyp
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", name, err)
	}
	defer func() {
		if derr := vm.Delete(ctx); derr != nil {
			e.Warn("delete name=%s err=%v", name, derr)
		}
	}()
	if err := guestReady(ctx, vm); err != nil {
		return nil, fmt.Errorf("guest %s: %w", name, err)
	}
	res := map[string]float64{
		"create-ms":      ms64(createD),
		"guest-ready-ms": ms64(time.Since(t0)),
	}
	if h >= 0 {
		res["hypervisor-ms"] = ms64(h)
	}
	if r, err := vm.Exec(ctx, sshdStart, 10*time.Second); err != nil || r.ExitCode != 0 {
		return nil, fmt.Errorf("start sshd %s: err=%v out=%s", name, err, r.Output())
	}
	if d, ok := waitSSH(port, t0); ok {
		res["ssh-ready-ms"] = ms64(d)
	} else {
		x.sshMissing++
		e.Warn("no SSH banner name=%s within %s (sshd missing in the image?)", name, sshWait)
	}
	if h < 0 {
		x.hypMissing++
	}
	e.Log("run name=%s %v", name, res)
	return res, nil
}

// freePort returns a TCP port that is free on the host right now.
func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("free port: %w", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// watchHypervisor polls the host process list until a process carries the
// micro-VM name. It sends the time since t0, or -1 if ctx ends first, exactly once.
// ponytail: ps polling, resolution is one ps call (tens of ms); a finer probe would need a kernel event source.
func watchHypervisor(ctx context.Context, name string, t0 time.Time) <-chan time.Duration {
	out := make(chan time.Duration, 1)
	go func() {
		for {
			if ps, err := hostmem.Find(name); err == nil && len(ps) > 0 {
				out <- time.Since(t0)
				return
			}
			select {
			case <-ctx.Done():
				out <- -1
				return
			case <-time.After(5 * time.Millisecond):
			}
		}
	}()
	return out
}

// guestReady runs "true" in the guest until it exits 0.
func guestReady(ctx context.Context, vm *lab.VM) error {
	for {
		r, err := vm.Exec(ctx, "true", 10*time.Second)
		if err == nil && r.ExitCode == 0 {
			return nil
		}
		if ctx.Err() != nil {
			return fmt.Errorf("never ready: %w", ctx.Err())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// waitSSH polls the published port for up to sshWait and reports the time
// since t0 when the server answers with an SSH identification string.
func waitSSH(port int, t0 time.Time) (time.Duration, bool) {
	// SDK gap: SSH readiness. The SDK has no readiness call, so the published port is polled.
	deadline := time.Now().Add(sshWait)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	for time.Now().Before(deadline) {
		if sshAnswers(addr) {
			return time.Since(t0), true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return 0, false
}

// sshAnswers reports whether addr sends the "SSH-" identification string.
func sshAnswers(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err != nil {
		return false
	}
	defer c.Close()
	_ = c.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	buf := make([]byte, 4)
	n, _ := io.ReadFull(c, buf)
	return string(buf[:n]) == "SSH-"
}

// batch performs n measured starts in the given state.
func (x *StartTime) batch(e *experiment.E, state string, n int) error {
	for i := 1; i <= n; i++ {
		if state == "cold" {
			if err := deleteAllLB(e); err != nil {
				return err
			}
			time.Sleep(coldIdle)
		}
		res, err := x.once(e, state, i)
		if err != nil {
			return fmt.Errorf("%s run %d: %w", state, i, err)
		}
		for k, v := range res {
			x.samples[k+"-"+state] = append(x.samples[k+"-"+state], v)
		}
	}
	e.Measure("runs-"+state, float64(n), "count")
	return nil
}

// Run is the body of T17.
func (x *StartTime) Run(e *experiment.E) {
	runSteps(e,
		namedStep{"start-measured", func() error {
			_, err := x.once(e, "probe", 1)
			return err
		}},
		namedStep{"run-cold-10", func() error { return x.batch(e, "cold", coldRuns) }},
		namedStep{"run-warm-30", func() error { return x.batch(e, "warm", warmRuns) }},
		namedStep{"aggregate", func() error {
			for _, state := range []string{"cold", "warm"} {
				for _, m := range []string{"create-ms", "guest-ready-ms", "ssh-ready-ms", "hypervisor-ms"} {
					v := x.samples[m+"-"+state]
					if len(v) == 0 {
						e.Warn("no sample metric=%s state=%s", m, state)
						continue
					}
					mn, med, p95, mx := stats(v)
					e.Measure(m+"-"+state+"-min", mn, "ms")
					e.Measure(m+"-"+state+"-median", med, "ms")
					e.Measure(m+"-"+state+"-p95", p95, "ms")
					e.Measure(m+"-"+state+"-max", mx, "ms")
				}
			}
			if len(x.samples["create-ms-cold"]) != coldRuns || len(x.samples["create-ms-warm"]) != warmRuns {
				return errors.New("run count differs from 10 cold and 30 warm")
			}
			return nil
		}},
	)
	if x.sshMissing > 0 {
		e.Partial("ssh-ready-ms", fmt.Sprintf("no SSH banner in %d run(s): the image has no sshd or it starts after %s", x.sshMissing, sshWait))
	}
	if x.hypMissing > 0 {
		e.Partial("hypervisor-ms", fmt.Sprintf("no host process carried the micro-VM name in %d run(s)", x.hypMissing))
	}
}

// Teardown removes any micro-VM left by T17.
func (x *StartTime) Teardown(e *experiment.E) { cleanup(e, "lb-t17-") }

// stats returns min, median, p95 (nearest rank) and max of v.
func stats(v []float64) (mn, med, p95, mx float64) {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	n := len(s)
	rank := func(p float64) float64 { return s[int(math.Ceil(p*float64(n)))-1] }
	return s[0], rank(0.5), rank(0.95), s[n-1]
}
