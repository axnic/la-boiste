package lifecycle

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// VolumeRebuild is experimentation T15: files outside the volume are lost on
// rebuild, the volume is intact.
type VolumeRebuild struct {
	experiment.Info
	t0 time.Time // start of the destroy, for rebuild-ms
}

var _ = experiment.Register(&VolumeRebuild{Info: experiment.Info{
	ID: "T15", Name: "volume-rebuild", Domain: "lifecycle",
	Description: "After destroy and recreate, files outside the volume are lost and the volume is intact.",
}})

var (
	_ experiment.Setuper    = (*VolumeRebuild)(nil)
	_ experiment.Teardowner = (*VolumeRebuild)(nil)
)

const (
	t15Vol = "lb-t15-vol"
	t15VM1 = "lb-t15-vm1"
	t15VM2 = "lb-t15-vm2"
)

// Setup creates the volume, starts the micro-VM and writes the volume file (P1, P2, P4).
func (x *VolumeRebuild) Setup(e *experiment.E) error {
	if !volumesSupported() {
		return nil // Run records the Skip
	}
	// SDK gap: volumes (made at first use, no create command).
	if err := createMachine(e, t15VM1, []mount{{Vol: t15Vol, Path: dataDir}}, nil); err != nil {
		return err
	}
	if _, err := guest(e, t15VM1, "echo t15 > "+dataDir+"/t15.txt && sync"); err != nil {
		return fmt.Errorf("write volume file: %w", err)
	}
	return nil
}

// Run is the body of T15.
func (x *VolumeRebuild) Run(e *experiment.E) {
	if skipNoVolumes(e, "write-guest-file", "destroy-vm1", "recreate-vm2-with-volume", "check-guest-file-absent", "check-volume-file-present") {
		return
	}
	e.Step("write-guest-file", func() error {
		_, err := guest(e, t15VM1, "echo t15 > /root/t15-guest.txt && sync")
		return err
	})
	e.Step("destroy-vm1", func() error {
		x.t0 = time.Now()
		return deleteMachine(e, t15VM1)
	})
	e.Step("recreate-vm2-with-volume", func() error {
		if err := createMachine(e, t15VM2, []mount{{Vol: t15Vol, Path: dataDir}}, nil); err != nil {
			return err
		}
		if _, err := guest(e, t15VM2, "true"); err != nil {
			return err
		}
		e.Measure("rebuild-ms", float64(time.Since(x.t0).Milliseconds()), "ms")
		return nil
	})
	e.Step("check-guest-file-absent", func() error {
		_, err := guest(e, t15VM2, "test -e /root/t15-guest.txt")
		present := err == nil
		e.Measure("guest-file-present-after", b2f(present), "bool")
		if present {
			return fmt.Errorf("guest file survived the rebuild")
		}
		return nil
	})
	e.Step("check-volume-file-present", func() error {
		out, err := guest(e, t15VM2, "cat "+dataDir+"/t15.txt")
		present := err == nil && out == "t15"
		e.Measure("volume-file-present-after", b2f(present), "bool")
		if !present {
			return fmt.Errorf("volume file missing or wrong: %q (err %v)", out, err)
		}
		return nil
	})
}

// Teardown removes the micro-VMs and the volume.
func (x *VolumeRebuild) Teardown(e *experiment.E) { cleanupPrefix(e, "lb-t15-", t15Vol) }
