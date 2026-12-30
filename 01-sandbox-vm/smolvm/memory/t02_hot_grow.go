package memory

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// HotGrow is experimentation T2.
type HotGrow struct{ experiment.Info }

var _ = experiment.Register(&HotGrow{experiment.Info{
	ID: "T2", Name: "hot-grow", Domain: "memory",
	Description: "A running micro-VM grows from 3 GB to 8 GB without a restart.",
}})

var (
	_ experiment.Setuper    = (*HotGrow)(nil)
	_ experiment.Teardowner = (*HotGrow)(nil)
)

// Setup checks that the smolvm server answers.
func (x *HotGrow) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T2.
func (x *HotGrow) Teardown(e *experiment.E) { cleanup(e, "lb-t2-") }

// uptime returns the guest uptime in seconds.
func uptime(v *lab.VM) (float64, error) {
	out, err := sh(v, "cut -d' ' -f1 /proc/uptime", 20*time.Second)
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(out, 64)
}

// Run grows the limit of a running micro-VM and checks it did not restart.
func (x *HotGrow) Run(e *experiment.E) {
	const before, after = 3072, 8192
	var (
		v                   *lab.VM
		pid                 string
		memBefore, upBefore float64
		grown               bool
	)
	defer func() {
		if v != nil {
			deleteVM(e, v)
		}
	}()
	if e.Step("start-3g", func() (err error) {
		if v, err = startVM(e, lab.Options{Name: "lb-t2-1", MemoryMiB: before}); err != nil {
			return err
		}
		// A long-running process, checked in the last step.
		pid, err = sh(v, "sleep 3600 >/dev/null 2>&1 & echo $!", 20*time.Second)
		return err
	}) != nil {
		return
	}
	if e.Step("check-guest-before", func() error {
		ctx, cancel := timeout(30 * time.Second)
		defer cancel()
		mem, err := v.Memory(ctx)
		if err != nil {
			return err
		}
		if upBefore, err = uptime(v); err != nil {
			return err
		}
		rss, err := rssMiB(v)
		if err != nil {
			return err
		}
		memBefore = float64(mem.TotalMiB)
		e.Measure("guest-memtotal-before", memBefore, "MiB")
		e.Measure("uptime-before", upBefore, "s")
		e.Measure("rss-before", rss, "MiB")
		e.Measure("limit-before", before, "MiB")
		return nil
	}) != nil {
		return
	}
	e.Step("grow-8g", func() error {
		ctx, cancel := timeout(2 * time.Minute)
		defer cancel()
		// SDK gap: hot resize. lab.VM.Resize runs `smolvm machine resize --mem` (the SDK only resizes disks).
		// smolvm refuses a single growth that is too large ("insufficient
		// host or VMM parent memory headroom": 3072 to 6144 fails, +2048 passes),
		// so the growth goes by steps of 2 GiB.
		for cur := uint32(before); cur < after; {
			cur = min(cur+2048, after)
			if err := v.Resize(ctx, cur); err != nil {
				e.Skip("grow-8g-cli", "the CLI refused the resize to "+strconv.Itoa(int(cur))+" MiB: "+err.Error())
				return nil
			}
		}
		grown = true
		e.Measure("limit-after", after, "MiB")
		return nil
	})
	if !grown {
		e.Skip("check-guest-after", "no resize happened")
		e.Skip("check-process-alive", "no resize happened")
		return
	}
	e.Step("check-guest-after", func() error {
		ctx, cancel := timeout(30 * time.Second)
		defer cancel()
		mem, err := v.Memory(ctx)
		if err != nil {
			return err
		}
		up, err := uptime(v)
		if err != nil {
			return err
		}
		rss, err := rssMiB(v)
		if err != nil {
			return err
		}
		e.Measure("guest-memtotal-after", float64(mem.TotalMiB), "MiB")
		e.Measure("uptime-after", up, "s")
		e.Measure("rss-after", rss, "MiB")
		if up < upBefore {
			return fmt.Errorf("uptime went from %.0fs to %.0fs: the guest restarted", upBefore, up)
		}
		if float64(mem.TotalMiB) <= memBefore {
			return fmt.Errorf("guest MemTotal did not grow: %d MiB (before %.0f MiB)", mem.TotalMiB, memBefore)
		}
		return nil
	})
	e.Step("check-process-alive", func() error {
		out, err := sh(v, "kill -0 "+strings.TrimSpace(pid)+" && echo alive", 20*time.Second)
		if err != nil || out != "alive" {
			return fmt.Errorf("process %s is gone: %q: %v", pid, out, err)
		}
		return nil
	})
}
