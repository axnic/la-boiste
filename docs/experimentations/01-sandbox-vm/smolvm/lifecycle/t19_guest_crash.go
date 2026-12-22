package lifecycle

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// GuestCrash is experimentation T19 (pass a): abrupt stop of the guest.
type GuestCrash struct {
	experiment.Info
	t0 time.Time
}

var _ = experiment.Register(&GuestCrash{Info: experiment.Info{
	ID: "T19", Name: "guest-crash", Domain: "lifecycle",
	Description: "Pass a: an abrupt guest stop is detected, and the micro-VM is recovered or destroyed.",
}})

var (
	_ experiment.Setuper    = (*GuestCrash)(nil)
	_ experiment.Teardowner = (*GuestCrash)(nil)
)

const (
	t19Vol = "lb-t19-vol"
	t19VM  = "lb-t19-vm"
)

// crashMounts returns the volume mount, or none when volumes are unavailable.
func crashMounts(vol string) []mount {
	if !volumesSupported() {
		return nil
	}
	return []mount{{Vol: vol, Path: dataDir}}
}

// setupCrashVM starts a micro-VM with a volume and writes the marker file (P1).
func setupCrashVM(e *experiment.E, name, vol string) error {
	if !volumesSupported() {
		e.Warn("named volumes are Linux-only: the micro-VM starts without a volume, volume checks will be Partial")
	}
	// SDK gap: volumes.
	if err := createMachine(e, name, crashMounts(vol), nil); err != nil {
		return err
	}
	if !volumesSupported() {
		return nil
	}
	if _, err := guest(e, name, fmt.Sprintf("echo %s > %s/marker && sync", name, dataDir)); err != nil {
		return fmt.Errorf("write marker: %w", err)
	}
	return nil
}

// Setup creates the volume and the micro-VM.
func (x *GuestCrash) Setup(e *experiment.E) error { return setupCrashVM(e, t19VM, t19Vol) }

// Run is the body of T19.
func (x *GuestCrash) Run(e *experiment.E) {
	e.Step("crash-guest", func() error {
		x.t0 = time.Now()
		// Kernel-level crash from inside the guest (sysrq). The exec dies with the guest, so its error is expected.
		_, err := guest(e, t19VM, "echo 1 > /proc/sys/kernel/sysrq; echo c > /proc/sysrq-trigger")
		e.Log("crash method=sysrq-trigger exec_err=%v", err)
		if s := machineState(e, t19VM); s == "running" {
			time.Sleep(3 * time.Second)
			if s = machineState(e, t19VM); s == "running" {
				// SDK gap: hard stop (the SDK Stop is graceful); CLI --force skips the guest sync.
				e.Log("crash method=hard-stop (sysrq had no effect)")
				return stopMachine(e, t19VM, true)
			}
		}
		return nil
	})
	e.Step("observe-state", func() error {
		// The state comes from `machine status --json` (the CLI does have a state report).
		s, err := waitNotRunning(e, t19VM, 30*time.Second)
		e.Measure("detect-ms", float64(time.Since(x.t0).Milliseconds()), "ms")
		e.Log("state reported after crash=%s", s)
		return err
	})
	e.Step("check-cleanup", func() error {
		n, err := waitNoProcess(t19VM, 10*time.Second)
		e.Measure("resources-cleaned", b2f(err == nil && n == 0), "bool")
		if err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("%d host processes left for %s", n, t19VM)
		}
		return nil
	})
	e.Step("recreate-with-volume", func() error {
		rec, kept, err := recreateWithVolume(e, t19VM, volIf(t19Vol))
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

// volIf returns vol when volumes are available, else "".
func volIf(vol string) string {
	if volumesSupported() {
		return vol
	}
	return ""
}

// Teardown removes the micro-VM and the volume.
func (x *GuestCrash) Teardown(e *experiment.E) { cleanupPrefix(e, "lb-t19-", t19Vol) }
