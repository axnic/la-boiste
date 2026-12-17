package lifecycle

import (
	"fmt"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// GuestCrash is experimentation T19: pass a, an abrupt guest stop is detected and the micro-VM is recovered or destroyed.
type GuestCrash struct {
	experiment.Info
	vm  *lab.VM
	vm2 *lab.VM
}

var _ = experiment.Register(&GuestCrash{Info: experiment.Info{
	ID:          "T19",
	Name:        "guest-crash",
	Domain:      "lifecycle",
	Description: "Pass a: an abrupt guest stop is detected, and the micro-VM is recovered or destroyed.",
}})

var (
	_ experiment.Setuper    = (*GuestCrash)(nil)
	_ experiment.Teardowner = (*GuestCrash)(nil)
)

const (
	t19Vol  = "lb-t19-vol"
	t19VM   = "lb-t19-vm1"
	t19File = guestDir + "/survivor.txt"
)

// Setup creates the volume and starts the micro-VM with it (P1).
func (x *GuestCrash) Setup(e *experiment.E) error {
	ctx, cancel := ctxT()
	defer cancel()
	if err := lab.Ready(ctx, e); err != nil {
		return err
	}
	if err := lab.CreateVolume(ctx, e, t19Vol); err != nil {
		return err
	}
	vm, err := startVM(e, t19VM, t19Vol)
	if err != nil {
		return err
	}
	x.vm = vm
	_, err = shOK(vm, "echo alive > "+t19File+" && sync")
	return err
}

// Run is the body of T19.
func (x *GuestCrash) Run(e *experiment.E) {
	var crashAt time.Time
	fellBack := false
	runSteps(e,
		namedStep{"crash-guest", func() error {
			// Method: kernel panic from inside the guest (sysrq). If the micro-VM
			// does not go down, fall back to the SDK hard stop (Sandbox.Kill) and
			// record the step as Partial: it is then not a real guest crash.
			crashAt = time.Now()
			_, err := shOK(x.vm, "echo 1 > /proc/sys/kernel/sysrq; echo c > /proc/sysrq-trigger")
			e.Log("crash method: sysrq-trigger exec_err=%v", err)
			for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
				if st, err := vmStatus(t19VM); err == nil && st != ms.SandboxStatusRunning {
					return nil
				}
			}
			ctx, cancel := ctxT()
			defer cancel()
			sb, err := ms.GetSandbox(ctx, t19VM)
			if err != nil {
				return fmt.Errorf("get %s: %w", t19VM, err)
			}
			defer sb.Close()
			e.Log("crash method: SDK hard stop (Sandbox.Kill), sysrq had no effect")
			crashAt = time.Now()
			if err := sb.Kill(ctx); err != nil {
				return err
			}
			fellBack = true
			return nil
		}},
		namedStep{"observe-state", func() error {
			deadline := time.Now().Add(60 * time.Second)
			for {
				st, err := vmStatus(t19VM)
				if err != nil {
					return err
				}
				if st != ms.SandboxStatusRunning {
					e.Measure("detect-ms", ms64(time.Since(crashAt)), "ms")
					e.Log("state reported after crash: %s", st)
					return nil
				}
				if time.Now().After(deadline) {
					return fmt.Errorf("manager still reports %q 60 s after the crash", st)
				}
				time.Sleep(200 * time.Millisecond)
			}
		}},
		namedStep{"check-cleanup", func() error {
			_, gone, err := waitNoProcs(t19VM, 30*time.Second)
			if err != nil {
				return err
			}
			e.Measure("resources-cleaned", b2f(gone), "bool")
			if !gone {
				return fmt.Errorf("host process of %s still alive after the crash", t19VM)
			}
			return nil
		}},
		namedStep{"recreate-with-volume", func() error {
			if err := forceRemove(e, t19VM); err != nil {
				return err
			}
			vm, err := startVM(e, "lb-t19-vm2", t19Vol)
			e.Measure("recreated", b2f(err == nil), "bool")
			if err != nil {
				return err
			}
			x.vm2 = vm
			out, err := shOK(vm, "cat "+t19File)
			kept := err == nil && strings.TrimSpace(out) == "alive"
			e.Measure("volume-kept", b2f(kept), "bool")
			if !kept {
				return fmt.Errorf("volume file lost after the crash: out=%q err=%v", out, err)
			}
			return nil
		}},
	)
	if fellBack {
		e.Partial("crash-method", "sysrq had no effect on the micro-VM: the crash is the SDK hard stop (Sandbox.Kill), not a guest kernel crash")
	}
}

// Teardown destroys, by hand if needed, every micro-VM and the volume of T19.
func (x *GuestCrash) Teardown(e *experiment.E) { cleanup(e, "lb-t19-") }
