package lifecycle

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// VolumeRebuild is experimentation T15: after destroy and recreate, files outside the volume are lost and the volume is intact.
type VolumeRebuild struct {
	experiment.Info
	vm1, vm2 *lab.VM
}

var _ = experiment.Register(&VolumeRebuild{Info: experiment.Info{
	ID:          "T15",
	Name:        "volume-rebuild",
	Domain:      "lifecycle",
	Description: "After destroy and recreate, files outside the volume are lost and the volume is intact.",
}})

var (
	_ experiment.Setuper    = (*VolumeRebuild)(nil)
	_ experiment.Teardowner = (*VolumeRebuild)(nil)
)

const (
	t15Vol       = "lb-t15-vol"
	t15VolFile   = guestDir + "/kept.txt"
	t15GuestFile = "/root/lost.txt"
)

// Setup creates the volume, starts the first micro-VM and writes the volume file (P1, P2, P4).
func (x *VolumeRebuild) Setup(e *experiment.E) error {
	ctx, cancel := ctxT()
	defer cancel()
	if err := lab.Ready(ctx, e); err != nil {
		return err
	}
	if err := lab.CreateVolume(ctx, e, t15Vol); err != nil {
		return err
	}
	vm, err := startVM(e, "lb-t15-vm1", t15Vol)
	if err != nil {
		return err
	}
	x.vm1 = vm
	_, err = shOK(vm, "echo kept > "+t15VolFile+" && sync")
	return err
}

// Run is the body of T15.
func (x *VolumeRebuild) Run(e *experiment.E) {
	var destroyStart time.Time
	runSteps(e,
		namedStep{"write-guest-file", func() error {
			_, err := shOK(x.vm1, "echo lost > "+t15GuestFile+" && sync")
			return err
		}},
		namedStep{"destroy-vm1", func() error {
			destroyStart = time.Now()
			_, err := destroyVM(x.vm1)
			x.vm1 = nil
			return err
		}},
		namedStep{"recreate-vm2-with-volume", func() (err error) {
			x.vm2, err = startVM(e, "lb-t15-vm2", t15Vol)
			if err != nil {
				return err
			}
			if _, err = shOK(x.vm2, "true"); err != nil { // guest ready
				return err
			}
			e.Measure("rebuild-ms", ms64(time.Since(destroyStart)), "ms")
			return nil
		}},
		namedStep{"check-guest-file-absent", func() error {
			has, err := guestHas(x.vm2, t15GuestFile)
			if err != nil {
				return err
			}
			e.Measure("guest-file-present-after", b2f(has), "bool")
			if has {
				return fmt.Errorf("%s survived the rebuild", t15GuestFile)
			}
			return nil
		}},
		namedStep{"check-volume-file-present", func() error {
			has, err := guestHas(x.vm2, t15VolFile)
			if err != nil {
				return err
			}
			e.Measure("volume-file-present-after", b2f(has), "bool")
			if !has {
				return fmt.Errorf("%s missing after the rebuild", t15VolFile)
			}
			return nil
		}},
	)
}

// Teardown removes the micro-VMs and the volume of T15.
func (x *VolumeRebuild) Teardown(e *experiment.E) { cleanup(e, "lb-t15-") }
