package lifecycle

import (
	"errors"
	"fmt"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// StopStart is experimentation T18: a file outside the volume survives a stop then a start of the same micro-VM.
type StopStart struct {
	experiment.Info
	vm *lab.VM
}

var _ = experiment.Register(&StopStart{Info: experiment.Info{
	ID:          "T18",
	Name:        "stop-start",
	Domain:      "lifecycle",
	Description: "A file outside the volume survives a stop then a start of the same micro-VM. Record what happens to a running process.",
}})

var (
	_ experiment.Setuper    = (*StopStart)(nil)
	_ experiment.Teardowner = (*StopStart)(nil)
)

const (
	t18Name = "lb-t18-vm"
	t18File = "/root/outside.txt"
)

// Setup checks that the runtime can create micro-VMs.
func (x *StopStart) Setup(e *experiment.E) error {
	ctx, cancel := ctxT()
	defer cancel()
	return lab.Ready(ctx, e)
}

// Run is the body of T18.
func (x *StopStart) Run(e *experiment.E) {
	modes := 0
	runSteps(e,
		namedStep{"start-vm", func() (err error) {
			ctx, cancel := ctxT()
			defer cancel()
			x.vm, err = lab.Create(ctx, e, lab.Options{Name: t18Name})
			return err
		}},
		namedStep{"create-file-and-process", func() error {
			_, err := shOK(x.vm, "echo outside > "+t18File+" && sync && (nohup sleep 3600 >/dev/null 2>&1 &) ; sleep 1; ps | grep -c '[s]leep 3600'")
			return err
		}},
		namedStep{"stop-vm", func() error {
			ctx, cancel := ctxT()
			defer cancel()
			start := time.Now()
			if err := x.vm.Stop(ctx); err != nil {
				return err
			}
			e.Measure("stop-ms", ms64(time.Since(start)), "ms")
			modes++ // full stop works
			return nil
		}},
		namedStep{"start-vm-again", func() error {
			ctx, cancel := ctxT()
			defer cancel()
			start := time.Now()
			if err := x.vm.Start(ctx); err != nil {
				return err
			}
			e.Measure("start-ms", ms64(time.Since(start)), "ms")
			return nil
		}},
		namedStep{"check-file-and-process", func() error {
			has, err := guestHas(x.vm, t18File)
			if err != nil {
				return err
			}
			e.Measure("file-survived", b2f(has), "bool")
			r, err := sh(x.vm, "ps | grep -c '[s]leep 3600'")
			if err != nil {
				return err
			}
			alive := strings.TrimSpace(r.Stdout) != "0" && r.ExitCode == 0
			e.Measure("process-alive", b2f(alive), "bool")
			e.Log("process after stop/start: alive=%v", alive)
			if !has {
				return fmt.Errorf("%s did not survive stop/start", t18File)
			}
			return nil
		}},
		namedStep{"record-modes", func() error {
			// Suspend and resume: Sandbox.Pause and Sandbox.Resume in the SDK.
			ctx, cancel := ctxT()
			defer cancel()
			sb, err := ms.GetSandbox(ctx, t18Name)
			if err != nil {
				return fmt.Errorf("get %s: %w", t18Name, err)
			}
			defer sb.Close()
			var errs []error
			if err := sb.Pause(ctx); err != nil {
				e.Warn("suspend (Pause) failed: %v", err)
				errs = append(errs, err)
			} else {
				modes++
				if err := sb.Resume(ctx); err != nil {
					e.Warn("resume failed: %v", err)
					errs = append(errs, err)
				} else {
					modes++
				}
			}
			e.Log("modes: stop=graceful shutdown of the guest (disk kept), see process-alive; suspend=Pause, freezes resident execution without a snapshot; resume=Resume after Pause")
			e.Measure("modes-present", float64(modes), "count")
			if modes < 3 {
				return fmt.Errorf("only %d of 3 modes work: %w", modes, errors.Join(errs...))
			}
			return nil
		}},
	)
}

// Teardown removes the micro-VM of T18.
func (x *StopStart) Teardown(e *experiment.E) { cleanup(e, "lb-t18-") }
