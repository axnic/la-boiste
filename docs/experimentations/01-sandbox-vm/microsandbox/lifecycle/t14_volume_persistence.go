package lifecycle

import (
	"fmt"
	"strings"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// VolumePersistence is experimentation T14: a named volume survives the destroy of its micro-VM.
type VolumePersistence struct {
	experiment.Info
	vm1, vm2 *lab.VM
}

var _ = experiment.Register(&VolumePersistence{Info: experiment.Info{
	ID:          "T14",
	Name:        "volume-persistence",
	Domain:      "lifecycle",
	Description: "A named volume's data survives the destroy of its micro-VM.",
}})

var (
	_ experiment.Setuper    = (*VolumePersistence)(nil)
	_ experiment.Teardowner = (*VolumePersistence)(nil)
)

const (
	t14Vol  = "lb-t14-vol"
	t14File = guestDir + "/persist.txt"
)

// Setup checks that the runtime can create micro-VMs.
func (x *VolumePersistence) Setup(e *experiment.E) error {
	ctx, cancel := ctxT()
	defer cancel()
	return lab.Ready(ctx, e)
}

// Run is the body of T14.
func (x *VolumePersistence) Run(e *experiment.E) {
	runSteps(e,
		namedStep{"create-volume", func() error {
			ctx, cancel := ctxT()
			defer cancel()
			return lab.CreateVolume(ctx, e, t14Vol)
		}},
		namedStep{"start-vm1-with-volume", func() (err error) {
			x.vm1, err = startVM(e, "lb-t14-vm1", t14Vol)
			return err
		}},
		namedStep{"write-volume-file", func() error {
			if _, err := shOK(x.vm1, "echo persisted > "+t14File+" && dd if=/dev/zero of="+guestDir+"/blob bs=1k count=256 2>/dev/null && sync"); err != nil {
				return err
			}
			// SDK: Volume.Info reports the used bytes.
			n, err := volumeBytes(t14Vol)
			if err != nil {
				e.Warn("volume-bytes-before unavailable: %v", err)
				return nil
			}
			e.Measure("volume-bytes-before", float64(n), "bytes")
			return nil
		}},
		namedStep{"destroy-vm1", func() error {
			d, err := destroyVM(x.vm1)
			x.vm1 = nil
			e.Log("destroyed vm1 duration_ms=%.0f", ms64(d))
			if err != nil {
				return err
			}
			ok, err := volumeExists(t14Vol)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("volume %s was removed with the micro-VM", t14Vol)
			}
			return nil
		}},
		namedStep{"recreate-vm2-with-volume", func() (err error) {
			x.vm2, err = startVM(e, "lb-t14-vm2", t14Vol)
			return err
		}},
		namedStep{"check-volume-file", func() error {
			r, err := sh(x.vm2, "cat "+t14File)
			if err != nil {
				return err
			}
			present := r.ExitCode == 0 && strings.TrimSpace(r.Stdout) == "persisted"
			e.Measure("volume-file-present", b2f(present), "bool")
			if n, err := volumeBytes(t14Vol); err == nil {
				e.Measure("volume-bytes-after", float64(n), "bytes")
			} else {
				e.Warn("volume-bytes-after unavailable: %v", err)
			}
			if !present {
				return fmt.Errorf("volume file missing after recreate: exit=%d out=%q", r.ExitCode, r.Output())
			}
			return nil
		}},
	)
}

// Teardown removes the micro-VMs and the volume of T14.
func (x *VolumePersistence) Teardown(e *experiment.E) { cleanup(e, "lb-t14-") }
