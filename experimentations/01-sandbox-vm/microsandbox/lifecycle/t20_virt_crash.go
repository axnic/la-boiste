package lifecycle

import (
	"fmt"
	"strings"
	"syscall"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// VirtCrash is experimentation T20: pass b, after the virtualization process is killed, cleanup is possible and the micro-VM is rebuilt with its volume.
type VirtCrash struct {
	experiment.Info
	vm2 *lab.VM
}

var _ = experiment.Register(&VirtCrash{Info: experiment.Info{
	ID:          "T20",
	Name:        "virt-crash",
	Domain:      "lifecycle",
	Description: "Pass b: after the virtualization process is killed, cleanup is possible and the micro-VM is rebuilt with its volume.",
}})

var (
	_ experiment.Setuper    = (*VirtCrash)(nil)
	_ experiment.Teardowner = (*VirtCrash)(nil)
)

const (
	t20Vol  = "lb-t20-vol"
	t20VM   = "lb-t20-vm1"
	t20File = guestDir + "/survivor.txt"
)

// Setup creates the volume and starts the micro-VM with it (P1).
func (x *VirtCrash) Setup(e *experiment.E) error {
	ctx, cancel := ctxT()
	defer cancel()
	if err := lab.Ready(ctx, e); err != nil {
		return err
	}
	if err := lab.CreateVolume(ctx, e, t20Vol); err != nil {
		return err
	}
	vm, err := startVM(e, t20VM, t20Vol)
	if err != nil {
		return err
	}
	_, err = shOK(vm, "echo alive > "+t20File+" && sync")
	return err
}

// Run is the body of T20.
func (x *VirtCrash) Run(e *experiment.E) {
	var killAt time.Time
	runSteps(e, namedStep{"kill-virt-process", func() error {
		// SDK gap: the PID of the VM process is not exposed; found with ps
		// on the unique name of this micro-VM.
		procs, err := vmProcs(t20VM)
		if err != nil {
			return err
		}
		if len(procs) == 0 {
			return fmt.Errorf("no host process found for %s", t20VM)
		}
		big := procs[0] // the VM process holds the guest memory: largest RSS
		for _, p := range procs {
			e.Log("process pid=%d rss_kib=%d cmd=%.120s", p.PID, p.RSSKiB, p.Command)
			if p.RSSKiB > big.RSSKiB {
				big = p
			}
		}
		e.Log("killing pid=%d (SIGKILL)", big.PID)
		killAt = time.Now()
		if err := syscall.Kill(big.PID, syscall.SIGKILL); err != nil {
			return fmt.Errorf("kill %d: %w", big.PID, err)
		}
		return nil
	}})
	if killAt.IsZero() {
		return
	}

	// Observe the state the manager reports; no change is a PARTIAL result.
	st, err := waitStateChange(t20VM, 60*time.Second)
	switch {
	case err != nil:
		e.Step("observe-state", func() error { return err })
		return
	case st == ms.SandboxStatusRunning:
		e.Partial("observe-state", "manager still reports running 60 s after the kill: the crash is not detected")
	default:
		e.Step("observe-state", func() error {
			e.Measure("detect-ms", ms64(time.Since(killAt)), "ms")
			e.Log("state reported after kill: %s", st)
			return nil
		})
	}

	runSteps(e,
		namedStep{"check-cleanup", func() error {
			d, gone, err := waitNoProcs(t20VM, 30*time.Second)
			if err != nil {
				return err
			}
			e.Measure("cleanup-ms", ms64(time.Since(killAt)), "ms")
			e.Measure("resources-cleaned", b2f(gone), "bool")
			e.Log("host processes gone=%v after %.0f ms of polling", gone, ms64(d))
			if !gone {
				return fmt.Errorf("host process of %s still alive", t20VM)
			}
			return nil
		}},
		namedStep{"recreate-with-volume", func() error {
			if err := forceRemove(e, t20VM); err != nil {
				return err
			}
			vm, err := startVM(e, "lb-t20-vm2", t20Vol)
			e.Measure("recreated", b2f(err == nil), "bool")
			if err != nil {
				return err
			}
			x.vm2 = vm
			out, err := shOK(vm, "cat "+t20File)
			kept := err == nil && strings.TrimSpace(out) == "alive"
			e.Measure("volume-kept", b2f(kept), "bool")
			if !kept {
				return fmt.Errorf("volume file lost after the kill: out=%q err=%v", out, err)
			}
			return nil
		}},
	)
}

// Teardown destroys, by hand if needed, every micro-VM and the volume of T20.
func (x *VirtCrash) Teardown(e *experiment.E) { cleanup(e, "lb-t20-") }
