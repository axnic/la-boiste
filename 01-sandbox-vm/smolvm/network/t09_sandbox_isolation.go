package network

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// SandboxIsolation is experimentation T9.
type SandboxIsolation struct{ experiment.Info }

var _ = experiment.Register(&SandboxIsolation{experiment.Info{
	ID: "T9", Name: "sandbox-isolation", Domain: "network",
	Description: "Two micro-VMs cannot reach each other by default.",
}})

var (
	_ experiment.Setuper    = (*SandboxIsolation)(nil)
	_ experiment.Teardowner = (*SandboxIsolation)(nil)
)

// servicePort is the TCP port of the test service in each micro-VM.
const servicePort = "8080"

// Setup checks that the smolvm server answers.
func (x *SandboxIsolation) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T9.
func (x *SandboxIsolation) Teardown(e *experiment.E) { cleanup(e, "lb-t9-") }

// Run starts two micro-VMs with the default network and tries both directions.
// No inter-VM rule is set: the default must block both. A FAIL here is a result.
func (x *SandboxIsolation) Run(e *experiment.E) {
	var a, b *lab.VM
	defer func() {
		for _, v := range []*lab.VM{a, b} {
			if v != nil {
				deleteVM(e, v)
			}
		}
	}()
	err := e.Step("start-two", func() (err error) {
		if a, err = startVM(e, lab.Options{Name: "lb-t9-a"}); err != nil {
			return err
		}
		b, err = startVM(e, lab.Options{Name: "lb-t9-b"})
		return err
	})
	if err != nil {
		return
	}

	var ipA, ipB string
	err = e.Step("expose-services", func() error {
		for _, s := range []struct {
			v    *lab.VM
			name string
			ip   *string
		}{{a, "a", &ipA}, {b, "b", &ipB}} {
			// The service answers each connection with its own name.
			cmd := fmt.Sprintf("while true; do echo svc-%s | nc -l -p %s >/dev/null 2>&1; done", s.name, servicePort)
			if err := background(s.v, "sh -c '"+cmd+"'"); err != nil {
				return fmt.Errorf("service in %s: %w", s.v.Name(), err)
			}
			ip, err := guestIPv4(s.v)
			if err != nil {
				return err
			}
			*s.ip = ip
		}
		return nil
	})
	if err != nil {
		return
	}

	e.Log("guest addresses a=%s b=%s", ipA, ipB)
	if ipA == ipB {
		e.Partial("same-guest-address", "both micro-VMs have the same guest address "+ipA+" (TSI): a guest cannot address the other one, so the connection test only proves that no route exists, not that a filter blocks it")
	}
	connA := reachedBy(e, a, fmt.Sprintf("echo x | nc -w 4 %s %s | grep -q svc-b", ipB, servicePort))
	connB := reachedBy(e, b, fmt.Sprintf("echo x | nc -w 4 %s %s | grep -q svc-a", ipA, servicePort))
	e.Step("connect-a-to-b", func() error {
		if connA {
			return fmt.Errorf("A reached the service of B at %s:%s", ipB, servicePort)
		}
		return nil
	})
	e.Step("connect-b-to-a", func() error {
		if connB {
			return fmt.Errorf("B reached the service of A at %s:%s", ipA, servicePort)
		}
		return nil
	})
	e.Measure("connect-a-to-b", boolf(connA), "bool")
	e.Measure("connect-b-to-a", boolf(connB), "bool")

	blocked := 0
	for _, c := range []bool{connA, connB} {
		if !c {
			blocked++
		}
	}
	e.Step("check-blocked", func() error {
		if blocked != 2 {
			return fmt.Errorf("only %d of 2 connections blocked by default", blocked)
		}
		return nil
	})
	e.Measure("blocked", float64(blocked), "count")
}
