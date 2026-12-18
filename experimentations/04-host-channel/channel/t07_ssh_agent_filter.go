package main

import (
	"fmt"
	"net"
	"strings"

	"golang.org/x/crypto/ssh/agent"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// SSHAgentFilter is T7: the VM sees and uses only the declared key.
type SSHAgentFilter struct{ base }

var _ = experiment.Register(&SSHAgentFilter{base{Info: experiment.Info{
	ID: "T7", Name: "ssh-agent-filter", Domain: "agent",
	Description: "A dedicated agent holds K1 and K2; the template declares K1. In the VM (SSH_AUTH_SOCK on the guest relay): ssh-add lists K1 only; a signature with K1 works and verifies; a signature with K2 is refused (control: the source agent signs with K2); add, remove, lock and unlock are refused.",
}}})

const agentEnv = "export SSH_AUTH_SOCK=/run/lb/ssh-agent.sock; "

func (x *SSHAgentFilter) Run(e *experiment.E) {
	var a *testAgent
	var v *vm.VM
	if e.Step("start-agents", func() (err error) { a, err = x.newTestAgent(); return }) != nil {
		return
	}
	if e.Step("start-daemon-and-vm", func() (err error) {
		h, err := x.newHost(e, "t7", Config{Agent: &AgentConf{Port: portAgent, Source: a.sock, Allow: []string{authorized(a.k1)}}})
		if err != nil {
			return err
		}
		if v, err = h.up(e); err != nil {
			return err
		}
		if err := v.WriteFile(bg, "/tmp/k1.pub", []byte(authorized(a.k1)+"\n")); err != nil {
			return err
		}
		return v.WriteFile(bg, "/tmp/k2.pub", []byte(authorized(a.k2)+"\n"))
	}) != nil {
		return
	}
	e.Step("list-declared-only", func() error {
		out, err := x.vmOK(e, v, agentEnv+"ssh-add -L")
		if err != nil {
			return err
		}
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) != 1 || !strings.HasPrefix(lines[0], authorized(a.k1)) {
			return fmt.Errorf("ssh-add -L = %q, want K1 only", out)
		}
		return nil
	})
	e.Step("sign-declared-works", func() error {
		_, err := x.vmOK(e, v, agentEnv+"echo lb-data > /tmp/d && rm -f /tmp/d.sig && ssh-keygen -Y sign -f /tmp/k1.pub -n file /tmp/d && "+
			"ssh-keygen -Y check-novalidate -n file -f /tmp/k1.pub -s /tmp/d.sig < /tmp/d")
		return err
	})
	e.Step("sign-undeclared-refused", func() error {
		// ssh-keygen does not even send the request (K2 is not listed): a raw
		// sign request tests the filter itself. Control in the VM: the same
		// raw request with K1 works.
		if _, err := x.vmOK(e, v, guestBin+" agent-sign /run/lb/ssh-agent.sock /tmp/k1.pub"); err != nil {
			return fmt.Errorf("control K1: %w", err)
		}
		if _, err := x.vmFails(e, v, guestBin+" agent-sign /run/lb/ssh-agent.sock /tmp/k2.pub"); err != nil {
			return err
		}
		// Control: the source agent itself signs with K2.
		c, err := net.Dial("unix", a.sock)
		if err != nil {
			return err
		}
		defer c.Close()
		sig, err := agent.NewClient(c).Sign(a.k2, []byte("lb-data"))
		if err == nil {
			err = a.k2.Verify([]byte("lb-data"), sig)
		}
		if err != nil {
			return fmt.Errorf("control: the source agent does not sign with K2: %w", err)
		}
		return nil
	})
	e.Step("add-refused", func() error {
		_, err := x.vmFails(e, v, agentEnv+"rm -f /tmp/new /tmp/new.pub; ssh-keygen -q -t ed25519 -N '' -f /tmp/new && ssh-add /tmp/new")
		return err
	})
	e.Step("remove-refused", func() error {
		if _, err := x.vmFails(e, v, agentEnv+"ssh-add -d /tmp/k1.pub"); err != nil {
			return err
		}
		out, err := x.vmOK(e, v, agentEnv+"ssh-add -L")
		if err == nil && !strings.Contains(out, authorized(a.k1)) {
			err = fmt.Errorf("K1 is gone after ssh-add -d: %q", out)
		}
		return err
	})
	e.Step("lock-unlock-refused", func() error {
		if _, err := x.vmFails(e, v, agentEnv+"printf 'pw\\npw\\n' | ssh-add -x"); err != nil {
			return err
		}
		_, err := x.vmFails(e, v, agentEnv+"echo pw | ssh-add -X")
		return err
	})
}
