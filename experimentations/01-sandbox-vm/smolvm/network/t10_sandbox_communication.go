package network

import (
	"errors"
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// SandboxCommunication is experimentation T10.
type SandboxCommunication struct{ experiment.Info }

var _ = experiment.Register(&SandboxCommunication{experiment.Info{
	ID: "T10", Name: "sandbox-communication", Domain: "network",
	Description: "An explicit rule allows communication between two micro-VMs; removing it blocks again.",
}})

var (
	_ experiment.Setuper    = (*SandboxCommunication)(nil)
	_ experiment.Teardowner = (*SandboxCommunication)(nil)
)

// Setup checks that the smolvm server answers.
func (x *SandboxCommunication) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T10.
func (x *SandboxCommunication) Teardown(e *experiment.E) { cleanup(e, "lb-t10-") }

// Run starts two micro-VMs and looks for an inter-VM rule. smolvm has none
// that the SDK can declare or remove on a running micro-VM: the only inter-VM
// join is the CLI flag --network at creation (virtio-net), which the lab does
// not create. So the rule steps FAIL (not supported natively), and the post-removal state
// (no rule) is measured as the default block.
func (x *SandboxCommunication) Run(e *experiment.E) {
	var a, b *lab.VM
	defer func() {
		for _, v := range []*lab.VM{a, b} {
			if v != nil {
				deleteVM(e, v)
			}
		}
	}()
	err := e.Step("start-two", func() (err error) {
		if a, err = startVM(e, lab.Options{Name: "lb-t10-a"}); err != nil {
			return err
		}
		if b, err = startVM(e, lab.Options{Name: "lb-t10-b"}); err != nil {
			return err
		}
		// The test service of B: it answers "svc" on port 8080.
		return background(b, "sh -c 'while true; do echo svc | nc -l -p 8080 >/dev/null 2>&1; done'")
	})
	if err != nil {
		return
	}

	// SDK gap: sandbox rules. The rule API is not in the SDK, and the CLI joins a
	// named inter-VM network only at creation (--network), with no way to add or
	// remove the join on a running micro-VM. Recorded as a result, not a bug.
	// Not supported natively: FAIL (DESIGN.md section 4: FAIL = not supported natively).
	notSupported := errors.New("not supported natively: no live inter-VM rule, smolvm joins a named network only at creation (--network), not in the SDK")
	for _, name := range []string{"declare-rule", "check-allowed", "remove-rule"} {
		e.Step(name, func() error { return notSupported })
	}

	ipB, err := guestIPv4(b)
	if err != nil {
		e.Step("check-blocked-by-default", func() error { return err })
		return
	}
	if ipA, err := guestIPv4(a); err == nil && ipA == ipB {
		e.Partial("same-guest-address", "both micro-VMs have the same guest address "+ipB+" (TSI): a guest cannot address the other one, so the connection test only proves that no route exists, not that a filter blocks it")
	}
	connected := reachedBy(e, a, fmt.Sprintf("echo x | nc -w 4 %s 8080 | grep -q svc", ipB))
	e.Step("check-blocked-by-default", func() error {
		if connected {
			return fmt.Errorf("A reached B at %s:8080 without any rule", ipB)
		}
		return nil
	})
	e.Measure("connect-after-removal", boolf(connected), "bool")
	e.Measure("block-restored", boolf(!connected), "bool")
}
