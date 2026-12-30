package memory

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/internal/hostmem"
	"la-boiste/experimentations/microsandbox/lab"
)

// HotGrow is experimentation T2: a running micro-VM grows from 3 GB to 8 GB without a restart.
type HotGrow struct {
	experiment.Info
	vm  *lab.VM
	pid string // long-running guest process
}

var _ = experiment.Register(&HotGrow{Info: experiment.Info{
	ID: "T2", Name: "hot-grow", Domain: "memory",
	Description: "A running micro-VM grows from 3 GB to 8 GB without a restart.",
}})

var _ experiment.Teardowner = (*HotGrow)(nil)

const t2Name = "lb-t2-grow"

// sh runs cmd in the guest of the micro-VM of T2; a non-zero exit code is an error.
func (x *HotGrow) sh(cmd string) (string, error) {
	r, err := x.vm.Exec(context.Background(), cmd, time.Minute)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("exec %q: exit %d: %s", cmd, r.ExitCode, r.Output())
	}
	return strings.TrimSpace(r.Stdout), nil
}

// guestState returns MemTotal (MiB) and the uptime (s) seen by the guest.
func (x *HotGrow) guestState() (memMiB, uptime float64, err error) {
	out, err := x.sh(`awk '/MemTotal/ {printf "%d ", $2/1024}' /proc/meminfo; cut -d. -f1 /proc/uptime`)
	if err != nil {
		return 0, 0, err
	}
	f := strings.Fields(out)
	if len(f) != 2 {
		return 0, 0, fmt.Errorf("unexpected guest state %q", out)
	}
	m, err1 := strconv.ParseFloat(f[0], 64)
	u, err2 := strconv.ParseFloat(f[1], 64)
	if err1 != nil || err2 != nil {
		return 0, 0, fmt.Errorf("cannot parse guest state %q", out)
	}
	return m, u, nil
}

// Run grows the micro-VM and checks the guest before and after.
func (x *HotGrow) Run(e *experiment.E) {
	var memBefore, upBefore float64
	if e.Step("start-3g", func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		vm, err := lab.Create(ctx, e, lab.Options{Name: t2Name, MemoryMiB: 3072, MaxMemoryMiB: 8192})
		if err != nil {
			return err
		}
		x.vm = vm
		x.pid, err = x.sh("sleep 3600 >/dev/null 2>&1 & echo $!")
		return err
	}) != nil {
		return
	}
	if e.Step("check-guest-before", func() error {
		pause(e, 3*time.Second, "settle")
		var err error
		if memBefore, upBefore, err = x.guestState(); err != nil {
			return err
		}
		rss, err := hostmem.TotalRSSMiB("--name " + t2Name + " ")
		if err != nil {
			return err
		}
		e.Measure("guest-memtotal-before", memBefore, "MiB")
		e.Measure("uptime-before", upBefore, "s")
		e.Measure("rss-before", float64(rss), "MiB")
		e.Measure("limit-before", 3072, "MiB")
		return nil
	}) != nil {
		return
	}
	if e.Step("grow-8g", func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if err := x.vm.Resize(ctx, 8192); err != nil {
			return err
		}
		e.Measure("limit-after", 8192, "MiB")
		return nil
	}) != nil {
		return
	}
	if e.Step("check-guest-after", func() error {
		pause(e, 2*time.Second, "settle")
		mem, up, err := x.guestState()
		if err != nil {
			return err
		}
		rss, err := hostmem.TotalRSSMiB("--name " + t2Name + " ")
		if err != nil {
			return err
		}
		e.Measure("guest-memtotal-after", mem, "MiB")
		e.Measure("uptime-after", up, "s")
		e.Measure("rss-after", float64(rss), "MiB")
		if up < upBefore {
			return fmt.Errorf("guest restarted: uptime %.0f s before, %.0f s after", upBefore, up)
		}
		if mem < 7000 {
			return fmt.Errorf("guest sees %.0f MiB after grow, want about 8192 (before: %.0f)", mem, memBefore)
		}
		return nil
	}) != nil {
		return
	}
	e.Step("check-process-alive", func() error {
		_, err := x.sh("kill -0 " + x.pid)
		return err
	})
}

// Teardown removes the micro-VM of T2.
func (x *HotGrow) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t2-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}
