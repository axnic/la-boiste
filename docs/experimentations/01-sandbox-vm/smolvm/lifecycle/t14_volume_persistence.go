package lifecycle

import (
	"fmt"
	"strconv"
	"strings"

	experiment "la-boiste/experimentations/sdk"
)

// VolumePersistence is experimentation T14: a named volume outlives its micro-VM.
type VolumePersistence struct{ experiment.Info }

var _ = experiment.Register(&VolumePersistence{experiment.Info{
	ID: "T14", Name: "volume-persistence", Domain: "lifecycle",
	Description: "A named volume's data survives the destroy of its micro-VM.",
}})

var _ experiment.Teardowner = (*VolumePersistence)(nil)

const (
	t14Vol = "lb-t14-vol"
	t14VM1 = "lb-t14-vm1"
	t14VM2 = "lb-t14-vm2"
)

// volBytes returns the size in bytes of the volume content seen from the guest.
func volBytes(e *experiment.E, name string) (float64, error) {
	out, err := guest(e, name, "du -sk "+dataDir)
	if err != nil {
		return 0, err
	}
	f := strings.Fields(out)
	if len(f) == 0 {
		return 0, fmt.Errorf("du output %q", out)
	}
	kb, err := strconv.ParseFloat(f[0], 64)
	if err != nil {
		return 0, fmt.Errorf("du output %q: %w", out, err)
	}
	return kb * 1024, nil
}

// Run is the body of T14.
func (x *VolumePersistence) Run(e *experiment.E) {
	steps := []string{"create-volume", "start-vm1-with-volume", "write-volume-file", "destroy-vm1", "recreate-vm2-with-volume", "check-volume-file"}
	if skipNoVolumes(e, steps...) {
		return
	}
	mounts := []mount{{Vol: t14Vol, Path: dataDir}}
	// SDK gap: volumes. There is no create command: the volume is made at its first use.
	e.Partial("create-volume", "no explicit volume create command; the volume is made at first use in start-vm1-with-volume")
	e.Step("start-vm1-with-volume", func() error { return createMachine(e, t14VM1, mounts, nil) })
	e.Step("write-volume-file", func() error {
		if _, err := guest(e, t14VM1, "echo t14 > "+dataDir+"/t14.txt && sync"); err != nil {
			return err
		}
		b, err := volBytes(e, t14VM1)
		e.Measure("volume-bytes-before", b, "bytes")
		return err
	})
	e.Step("destroy-vm1", func() error { return deleteMachine(e, t14VM1) })
	e.Step("recreate-vm2-with-volume", func() error { return createMachine(e, t14VM2, mounts, nil) })
	e.Step("check-volume-file", func() error {
		out, err := guest(e, t14VM2, "cat "+dataDir+"/t14.txt")
		present := err == nil && out == "t14"
		e.Measure("volume-file-present", b2f(present), "bool")
		if b, berr := volBytes(e, t14VM2); berr == nil {
			e.Measure("volume-bytes-after", b, "bytes")
		}
		if !present {
			return fmt.Errorf("volume file missing or wrong after recreate: %q (err %v)", out, err)
		}
		return nil
	})
}

// Teardown removes the micro-VMs and the volume.
func (x *VolumePersistence) Teardown(e *experiment.E) { cleanupPrefix(e, "lb-t14-", t14Vol) }

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
