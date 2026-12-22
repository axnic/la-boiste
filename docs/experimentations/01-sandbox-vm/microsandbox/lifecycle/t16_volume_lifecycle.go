package lifecycle

import (
	"errors"
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// VolumeLifecycle is experimentation T16: named volumes are created, attached, detached, reused, mounted read-only and removed, independently of micro-VMs.
type VolumeLifecycle struct {
	experiment.Info
}

var _ = experiment.Register(&VolumeLifecycle{experiment.Info{
	ID:          "T16",
	Name:        "volume-lifecycle",
	Domain:      "lifecycle",
	Description: "Named volumes are created, attached, detached, reused, mounted read-only and removed, independently of micro-VMs.",
}})

var (
	_ experiment.Setuper    = (*VolumeLifecycle)(nil)
	_ experiment.Teardowner = (*VolumeLifecycle)(nil)
)

var t16Vols = []string{"lb-t16-v1", "lb-t16-v2", "lb-t16-v3"}

// Setup checks that the runtime can create micro-VMs.
func (x *VolumeLifecycle) Setup(e *experiment.E) error {
	ctx, cancel := ctxT()
	defer cancel()
	return lab.Ready(ctx, e)
}

// Run is the body of T16.
func (x *VolumeLifecycle) Run(e *experiment.E) {
	runSteps(e,
		namedStep{"create-volumes", func() error {
			ctx, cancel := ctxT()
			defer cancel()
			for _, v := range t16Vols {
				if err := lab.CreateVolume(ctx, e, v); err != nil {
					return err
				}
			}
			e.Measure("volumes-created", float64(len(t16Vols)), "count")
			return nil
		}},
		namedStep{"attach-detach", func() error {
			// The SDK has no live attach or detach: a volume is attached when
			// the micro-VM boots with the mount, and detached when the
			// micro-VM is destroyed. Both are timed that way.
			var attach, detach time.Duration
			for i, v := range t16Vols {
				start := time.Now()
				vm, err := startVM(e, fmt.Sprintf("lb-t16-att%d", i+1), v)
				if err != nil {
					return err
				}
				a := time.Since(start)
				if i == 0 {
					if _, err := shOK(vm, "echo reused > "+guestDir+"/marker && sync"); err != nil {
						return err
					}
				}
				d, err := destroyVM(vm)
				if err != nil {
					return err
				}
				e.Log("volume=%s attach_ms=%.0f detach_ms=%.0f", v, ms64(a), ms64(d))
				attach, detach = attach+a, detach+d
			}
			n := time.Duration(len(t16Vols))
			e.Measure("attach-ms", ms64(attach/n), "ms")
			e.Measure("detach-ms", ms64(detach/n), "ms")
			return nil
		}},
		namedStep{"reuse-in-other-vm", func() error {
			vm, err := startVM(e, "lb-t16-reuse", t16Vols[0])
			if err != nil {
				return err
			}
			defer func() { _, _ = destroyVM(vm) }()
			out, err := shOK(vm, "cat "+guestDir+"/marker")
			ok := err == nil && strings.TrimSpace(out) == "reused"
			e.Measure("reuse-ok", b2f(ok), "bool")
			if !ok {
				return fmt.Errorf("marker not found in the second micro-VM: out=%q err=%v", out, err)
			}
			return nil
		}},
		namedStep{"check-read-only", func() error {
			ctx, cancel := ctxT()
			defer cancel()
			vm, err := lab.Create(ctx, e, lab.Options{Name: "lb-t16-ro", Mounts: volMount(t16Vols[1], true)})
			if err != nil {
				return err
			}
			defer func() { _, _ = destroyVM(vm) }()
			r, err := sh(vm, "touch "+guestDir+"/should-fail")
			if err != nil {
				return err
			}
			blocked := r.ExitCode != 0
			e.Measure("readonly-write-blocked", b2f(blocked), "bool")
			if !blocked {
				return errors.New("write succeeded on a read-only mount")
			}
			e.Log("write refused: %s", r.Output())
			return nil
		}},
		namedStep{"remove-volume", func() error {
			ctx, cancel := ctxT()
			defer cancel()
			if err := lab.RemoveVolume(ctx, e, t16Vols[2]); err != nil {
				e.Measure("volume-removed", 0, "bool")
				return err
			}
			still, err := volumeExists(t16Vols[2])
			if err != nil {
				return err
			}
			e.Measure("volume-removed", b2f(!still), "bool")
			if still {
				return errors.New("volume still listed after remove")
			}
			return nil
		}},
	)
}

// Teardown removes the micro-VMs and volumes of T16.
func (x *VolumeLifecycle) Teardown(e *experiment.E) { cleanup(e, "lb-t16-") }
