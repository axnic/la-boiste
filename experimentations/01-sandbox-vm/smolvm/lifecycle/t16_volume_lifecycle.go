package lifecycle

import (
	"errors"
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/smolvm/lab"
)

// VolumeLifecycle is experimentation T16: attach, detach, reuse, read-only and
// remove of named volumes.
type VolumeLifecycle struct{ experiment.Info }

var _ = experiment.Register(&VolumeLifecycle{experiment.Info{
	ID: "T16", Name: "volume-lifecycle", Domain: "lifecycle",
	Description: "Named volumes are created, attached, detached, reused, mounted read-only and removed, independently of micro-VMs.",
}})

var _ experiment.Teardowner = (*VolumeLifecycle)(nil)

const t16Count = 3

func t16Vol(i int) string { return fmt.Sprintf("lb-t16-vol%d", i) }
func t16VM(i int) string  { return fmt.Sprintf("lb-t16-vm%d", i) }

// Run is the body of T16.
func (x *VolumeLifecycle) Run(e *experiment.E) {
	if skipNoVolumes(e, "create-volumes", "attach-detach", "reuse-in-other-vm", "check-read-only", "remove-volume") {
		return
	}
	// SDK gap: volumes. No create command: a volume exists once a micro-VM has used it.
	e.Partial("create-volumes", "no explicit volume create command; volumes are made at first attach")
	e.Step("attach-detach", func() error {
		// Attach = create+start a micro-VM with -v; detach = stop it (the volume is released when stop returns).
		// `machine mount add` only handles host directories, not named volumes.
		var attach, detach time.Duration
		for i := range t16Count {
			t := time.Now()
			if err := createMachine(e, t16VM(i), []mount{{Vol: t16Vol(i), Path: dataDir}}, nil); err != nil {
				return err
			}
			d := time.Since(t)
			attach += d
			e.Log("attach volume=%s ms=%d", t16Vol(i), d.Milliseconds())
			if _, err := guest(e, t16VM(i), fmt.Sprintf("echo v%d > %s/marker && sync", i, dataDir)); err != nil {
				return err
			}
			t = time.Now()
			if err := stopMachine(e, t16VM(i), false); err != nil {
				return err
			}
			d = time.Since(t)
			detach += d
			e.Log("detach volume=%s ms=%d", t16Vol(i), d.Milliseconds())
		}
		e.Measure("volumes-created", t16Count, "count")
		e.Measure("attach-ms", float64(attach.Milliseconds())/t16Count, "ms")
		e.Measure("detach-ms", float64(detach.Milliseconds())/t16Count, "ms")
		return nil
	})
	e.Step("reuse-in-other-vm", func() error {
		const name = "lb-t16-reuse"
		err := createMachine(e, name, []mount{{Vol: t16Vol(0), Path: dataDir}}, nil)
		var out string
		if err == nil {
			out, err = guest(e, name, "cat "+dataDir+"/marker")
		}
		ok := err == nil && out == "v0"
		e.Measure("reuse-ok", b2f(ok), "bool")
		if derr := deleteMachine(e, name); derr != nil {
			e.Warn("%v", derr)
		}
		if !ok {
			return fmt.Errorf("reuse volume %s: got %q: %w", t16Vol(0), out, err)
		}
		return nil
	})
	e.Step("check-read-only", func() error {
		const name = "lb-t16-ro"
		if err := createMachine(e, name, []mount{{Vol: t16Vol(1), Path: dataDir, RO: true}}, nil); err != nil {
			return err
		}
		if _, err := guest(e, name, "cat "+dataDir+"/marker"); err != nil {
			return fmt.Errorf("read on read-only mount: %w", err)
		}
		_, werr := guest(e, name, "echo x > "+dataDir+"/blocked")
		e.Measure("readonly-write-blocked", b2f(werr != nil), "bool")
		if werr == nil {
			return errors.New("write succeeded on a read-only volume")
		}
		return nil
	})
	e.Step("remove-volume", func() error {
		for i := range t16Count {
			_ = deleteMachine(e, t16VM(i)) // release the volumes first
		}
		_ = deleteMachine(e, "lb-t16-ro")
		if err := removeVolume(e, t16Vol(2)); err != nil {
			e.Measure("volume-removed", 0, "bool")
			if errors.Is(err, lab.ErrUnsupported) {
				e.Partial("remove-volume-result", err.Error())
				return nil
			}
			return err
		}
		// A removed volume comes back empty when it is mounted again.
		const name = "lb-t16-chk"
		if err := createMachine(e, name, []mount{{Vol: t16Vol(2), Path: dataDir}}, nil); err != nil {
			return err
		}
		_, err := guest(e, name, "test -e "+dataDir+"/marker")
		e.Measure("volume-removed", b2f(err != nil), "bool")
		if err == nil {
			return errors.New("volume data still there after remove")
		}
		return nil
	})
}

// Teardown removes the micro-VMs and the volumes.
func (x *VolumeLifecycle) Teardown(e *experiment.E) {
	cleanupPrefix(e, "lb-t16-", t16Vol(0), t16Vol(1), t16Vol(2))
}
