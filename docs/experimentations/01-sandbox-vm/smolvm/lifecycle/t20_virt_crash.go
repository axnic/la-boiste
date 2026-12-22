package lifecycle

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// VirtCrash is experimentation T20 (pass b): kill of the virtualization process.
type VirtCrash struct {
	experiment.Info
	t0 time.Time
}

var _ = experiment.Register(&VirtCrash{Info: experiment.Info{
	ID: "T20", Name: "virt-crash", Domain: "lifecycle",
	Description: "Pass b: after the virtualization process is killed, cleanup is possible and the micro-VM is rebuilt with its volume.",
}})

var (
	_ experiment.Setuper    = (*VirtCrash)(nil)
	_ experiment.Teardowner = (*VirtCrash)(nil)
)

const (
	t20Vol = "lb-t20-vol"
	t20VM  = "lb-t20-vm"
)

// Setup creates the volume and the micro-VM (its own, separate from T19).
func (x *VirtCrash) Setup(e *experiment.E) error { return setupCrashVM(e, t20VM, t20Vol) }

// Run is the body of T20.
func (x *VirtCrash) Run(e *experiment.E) {
	e.Step("kill-virt-process", func() error {
		x.t0 = time.Now()
		// Only the process of this micro-VM: never the `smolvm serve` server (see killVM).
		return killVM(e, t20VM)
	})
	e.Step("observe-state", func() error {
		s, err := waitNotRunning(e, t20VM, 30*time.Second)
		e.Measure("detect-ms", float64(time.Since(x.t0).Milliseconds()), "ms")
		e.Log("state reported after kill=%s", s)
		if s == "unknown" {
			e.Partial("state-report", "the manager answers but its status has no state field")
		}
		return err
	})
	e.Step("check-cleanup", func() error {
		n, err := waitNoProcess(t20VM, 10*time.Second)
		if err != nil {
			return err
		}
		if err := stopMachine(e, t20VM, true); err != nil { // cleanup: tell the manager the VM is dead
			e.Log("manual cleanup stop: %v", err)
		}
		e.Measure("cleanup-ms", float64(time.Since(x.t0).Milliseconds()), "ms")
		e.Measure("resources-cleaned", b2f(n == 0), "bool")
		if n > 0 {
			return fmt.Errorf("%d host processes left for %s", n, t20VM)
		}
		return nil
	})
	e.Step("recreate-with-volume", func() error {
		rec, kept, err := recreateWithVolume(e, t20VM, volIf(t20Vol))
		e.Measure("recreated", b2f(rec), "bool")
		if volumesSupported() {
			e.Measure("volume-kept", b2f(kept), "bool")
		} else {
			e.Partial("volume-kept", "named volumes are Linux-only: recreated without a volume")
		}
		if err == nil && volumesSupported() && !kept {
			err = fmt.Errorf("marker file missing in the volume after recreate")
		}
		return err
	})
}

// Teardown removes the micro-VM and the volume.
func (x *VirtCrash) Teardown(e *experiment.E) { cleanupPrefix(e, "lb-t20-", t20Vol) }
