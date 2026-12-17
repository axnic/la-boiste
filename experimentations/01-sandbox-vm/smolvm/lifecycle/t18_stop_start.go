package lifecycle

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/smolvm/lab"
)

// StopStart is experimentation T18: stop then start of the same micro-VM.
type StopStart struct {
	experiment.Info
	vm *lab.VM
}

var _ = experiment.Register(&StopStart{Info: experiment.Info{
	ID: "T18", Name: "stop-start", Domain: "lifecycle",
	Description: "A file outside the volume survives a stop then a start of the same micro-VM. Record what happens to a running process.",
}})

var _ experiment.Teardowner = (*StopStart)(nil)

const t18VM = "lb-t18-vm"

// run executes a guest command and returns its trimmed output; a non-zero exit is an error.
func (x *StopStart) run(cmd string) (string, error) {
	ctx, cancel := bg(2 * time.Minute)
	defer cancel()
	r, err := x.vm.Exec(ctx, cmd, 30*time.Second)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return r.Output(), fmt.Errorf("%q exited %d: %s", cmd, r.ExitCode, r.Output())
	}
	return strings.TrimSpace(r.Stdout), nil
}

// Run is the body of T18.
func (x *StopStart) Run(e *experiment.E) {
	e.Step("start-vm", func() error {
		ctx, cancel := bg(2 * time.Minute)
		defer cancel()
		vm, err := lab.Create(ctx, e, lab.Options{Name: t18VM})
		x.vm = vm
		return err
	})
	if x.vm == nil {
		return
	}
	e.Step("create-file-and-process", func() error {
		_, err := x.run("echo t18 > /root/t18.txt && sync && (nohup sleep 3600 >/dev/null 2>&1 & echo $! > /root/t18.pid)")
		return err
	})
	e.Step("stop-vm", func() error {
		ctx, cancel := bg(2 * time.Minute)
		defer cancel()
		t := time.Now()
		err := x.vm.Stop(ctx)
		e.Measure("stop-ms", float64(time.Since(t).Milliseconds()), "ms")
		return err
	})
	e.Step("start-vm-again", func() error {
		ctx, cancel := bg(2 * time.Minute)
		defer cancel()
		t := time.Now()
		if err := x.vm.Start(ctx); err != nil {
			return err
		}
		for { // wait for the guest agent
			if _, err := x.run("true"); err == nil {
				break
			}
			if ctx.Err() != nil {
				return errors.New("guest not available after start")
			}
			time.Sleep(50 * time.Millisecond)
		}
		e.Measure("start-ms", float64(time.Since(t).Milliseconds()), "ms")
		return nil
	})
	e.Step("check-file-and-process", func() error {
		out, err := x.run("cat /root/t18.txt")
		survived := err == nil && out == "t18"
		e.Measure("file-survived", b2f(survived), "bool")
		_, perr := x.run("kill -0 $(cat /root/t18.pid)")
		e.Measure("process-alive", b2f(perr == nil), "bool")
		e.Log("process after stop+start alive=%t (a full stop ends the guest, so processes are expected to be gone)", perr == nil)
		if !survived {
			return fmt.Errorf("file outside the volume lost: %q (err %v)", out, err)
		}
		return nil
	})
	e.Step("record-modes", func() error {
		// SDK gap: suspend/resume. The SDK only has stop and start; pause and resume exist in the CLI.
		modes := 1 // stop: SDK
		e.Log("mode stop: full stop, workload ended, disk kept (SDK Stop/Start)")
		for _, m := range []string{"pause", "resume"} {
			out, err := exec.Command("smolvm", "machine", m, "--help").Output()
			if err != nil {
				e.Log("mode %s: N/A (%v)", m, err)
				continue
			}
			modes++
			first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
			e.Log("mode %s: present, CLI only: %s", m, first)
		}
		e.Log("difference: stop loses RAM and processes; pause saves RAM and disk and resume continues the same execution")
		e.Measure("modes-present", float64(modes), "count")
		return nil
	})
}

// Teardown removes the micro-VM.
func (x *StopStart) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t18-"); err != nil {
		e.Warn("cleanup: %v", err)
	}
}
