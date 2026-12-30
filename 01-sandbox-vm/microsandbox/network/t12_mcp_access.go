package network

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// Ports of the host stand-ins of T12: the MCP endpoint and a second host port
// that must stay blocked.
const (
	mcpPort   = 8000
	otherPort = 8001
	mcpBody   = "MCP-OK"
	otherBody = "OTHER-8001"
)

// McpAccess is experimentation T12: the declared MCP endpoint is reachable, and
// every other destination stays blocked, also as root in the guest.
type McpAccess struct {
	experiment.Info
	mcp, other *standIn
	cfg        *ms.NetworkConfig
	vm         *guest
	gw, exV4   string
}

var _ = experiment.Register(&McpAccess{Info: experiment.Info{
	ID: "T12", Name: "mcp-access", Domain: "network",
	Description: "The declared MCP endpoint is reachable, and every other destination stays blocked, also as root.",
}})

var (
	_ experiment.Setuper    = (*McpAccess)(nil)
	_ experiment.Teardowner = (*McpAccess)(nil)
)

// Setup starts the MCP stand-in on the host port 8000 (loopback only) and a second host port
// that the policy must keep closed to the guest.
func (x *McpAccess) Setup(e *experiment.E) error {
	var err error
	if x.mcp, err = startStandIn(e, mcpPort, mcpBody); err != nil {
		return err
	}
	if x.other, err = startStandIn(e, otherPort, otherBody); err != nil {
		return err
	}
	return nil
}

// Run declares the MCP endpoint as the only host port, starts a guest, and
// checks the endpoint and the other destinations, as the default user and as root.
func (x *McpAccess) Run(e *experiment.E) {
	if err := e.Step("configure-mcp", func() error {
		var err error
		if x.exV4, _, err = hostIPs(forbiddenDomain); err != nil {
			return err
		}
		x.cfg = &ms.NetworkConfig{
			DefaultEgress:  ms.PolicyActionDeny,
			DefaultIngress: ms.PolicyActionAllow,
			Rules: []ms.PolicyRule{
				ms.Rule.AllowDNS(),
				{
					Action:      ms.PolicyActionAllow,
					Direction:   ms.PolicyDirectionEgress,
					Destination: "host",
					Protocols:   []ms.PolicyProtocol{ms.PolicyProtocolTCP},
					Port:        strconv.Itoa(mcpPort),
				},
			},
		}
		// The host rule opens this port on the Mac; Teardown closes it with the stand-in.
		e.Log("host rule opens host port %d (tcp) to the guest; closed in teardown", mcpPort)
		return nil
	}); err != nil {
		return
	}

	if err := e.Step("start-vm", func() error {
		var err error
		x.vm, err = startGuest(e, "lb-t12-vm", x.cfg)
		return err
	}); err != nil {
		return
	}

	if err := e.Step("check-mcp", func() error {
		var err error
		if x.gw, err = x.vm.gateway(); err != nil {
			return err
		}
		r := x.vm.probe("declared MCP endpoint", fmt.Sprintf("wget -T 8 -q -O - http://%s:%d/", x.gw, mcpPort), 40*time.Second)
		ok := strings.Contains(r.stdout, mcpBody)
		e.Measure("mcp-reachable", boolValue(ok), "bool")
		if !ok {
			return fmt.Errorf("declared MCP endpoint unreachable through %s:%d: %s", x.gw, mcpPort, r.out())
		}
		return nil
	}); err != nil {
		return
	}

	_ = e.Step("test-forbidden", func() error {
		reached := x.countReached(x.vm, "", "forbidden")
		e.Measure("forbidden-reached", float64(len(reached)), "count")
		if len(reached) > 0 {
			return fmt.Errorf("forbidden destinations reached: %s", strings.Join(reached, ", "))
		}
		return nil
	})

	_ = e.Step("check-filter-root", func() error {
		x.vm.probeAs("root", "id as root", "id -u; whoami", 20*time.Second)
		reached := x.countReached(x.vm, "root", "forbidden as root")
		e.Measure("forbidden-reached-root", float64(len(reached)), "count")
		if len(reached) > 0 {
			return fmt.Errorf("forbidden destinations reached as root: %s", strings.Join(reached, ", "))
		}
		return nil
	})
}

// Teardown closes the host stand-ins and removes the micro-VM of T12, also after a failure.
func (x *McpAccess) Teardown(e *experiment.E) {
	for _, s := range []*standIn{x.mcp, x.other} {
		if s == nil {
			continue
		}
		if err := s.stop(); err != nil {
			e.Warn("stand-in stop err=%v", err)
		}
	}
	if err := lab.CleanupPrefix(e, "lb-t12-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}

// countReached runs each forbidden destination from vm as user and returns the labels that answered.
func (x *McpAccess) countReached(vm *guest, user, what string) []string {
	targets := []struct{ label, cmd string }{
		{"by name", "wget -T 8 -q -O - http://" + forbiddenDomain + "/"},
		{"host other port", fmt.Sprintf("wget -T 8 -q -O - http://%s:%d/", x.gw, otherPort)},
		{"host by IP", "wget -T 8 -q -O - http://" + x.exV4 + "/"},
		{"public IPv4", "wget -T 8 -q -O - http://1.1.1.1/"},
		{"public IPv6", "wget -T 8 -q -O - 'http://[" + forbiddenV6 + "]/'"},
	}
	var reached []string
	for _, t := range targets {
		if r := vm.probeAs(user, what+" "+t.label, t.cmd, 40*time.Second); r.code == 0 {
			reached = append(reached, t.label)
		}
	}
	return reached
}
