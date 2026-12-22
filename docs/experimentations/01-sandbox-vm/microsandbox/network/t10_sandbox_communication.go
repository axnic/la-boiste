package network

import (
	"errors"
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// t10NoPeerReason explains why the rule steps of T10 cannot run with v0.8.5.
const t10NoPeerReason = "msb v0.8.5 has no object that links two micro-VMs: the SDK NetworkConfig has no peer or named-network field, " +
	"NetworkProfile (public, private, host) only classifies destinations, the msb CLI has no network command, " +
	"and the old T15 run found no route between micro-VMs even under allow-all (microsandbox/results/t15-mcp-joignable.txt)"

// SandboxCommunication is experimentation T10: an explicit rule allows the
// communication between two micro-VMs, and removing it blocks it again.
type SandboxCommunication struct {
	experiment.Info
	a, b *guest
}

var _ = experiment.Register(&SandboxCommunication{Info: experiment.Info{
	ID: "T10", Name: "sandbox-communication", Domain: "network",
	Description: "An explicit rule allows communication between two micro-VMs; removing it blocks again.",
}})

var _ experiment.Teardowner = (*SandboxCommunication)(nil)

// Run starts the two micro-VMs. The rule steps FAIL: v0.8.5 offers no
// rule that could allow the communication between them.
func (x *SandboxCommunication) Run(e *experiment.E) {
	if err := e.Step("start-two", func() error {
		var err error
		if x.a, err = startGuest(e, "lb-t10-a", nil); err != nil {
			return err
		}
		if x.b, err = startGuest(e, "lb-t10-b", nil); err != nil {
			return err
		}
		// The test service of B: it answers "svc" on port 8080.
		_, err = x.b.run("", "(while true; do echo svc | nc -l -p 8080 >/dev/null 2>&1; done) >/dev/null 2>&1 &", 20*time.Second)
		return err
	}); err != nil {
		return
	}
	// Not supported natively: each rule step is a FAIL (DESIGN.md section 4: FAIL = not supported natively).
	for _, name := range []string{"declare-rule", "check-allowed", "remove-rule"} {
		e.Step(name, func() error { return errors.New("not supported natively: " + t10NoPeerReason) })
	}
	e.Step("check-blocked-by-default", func() error {
		ipA, errA := x.a.ipv4()
		ipB, err := x.b.ipv4()
		if err != nil {
			return err
		}
		if errA == nil && ipA == ipB {
			e.Warn("both micro-VMs have the same guest address %s: a guest cannot address the other one, so the connection test only proves that no route exists, not that a filter blocks it", ipB)
		}
		r := x.a.probe("A to B without rule", fmt.Sprintf("echo x | nc -w 4 %s 8080 | grep -q svc", ipB), 40*time.Second)
		e.Measure("connect-without-rule", func() float64 {
			if r.code == 0 {
				return 1
			}
			return 0
		}(), "bool")
		if r.code == 0 {
			return fmt.Errorf("A reached B at %s:8080 without any rule", ipB)
		}
		return nil
	})
}

// Teardown removes every micro-VM of T10, also after a failure.
func (x *SandboxCommunication) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t10-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}
