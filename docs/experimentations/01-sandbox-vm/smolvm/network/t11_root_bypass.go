package network

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// RootBypass is experimentation T11.
type RootBypass struct{ experiment.Info }

var _ = experiment.Register(&RootBypass{experiment.Info{
	ID: "T11", Name: "root-bypass", Domain: "network",
	Description: "As root in the guest, routes, /etc/hosts and resolv.conf do not reach a forbidden destination.",
}})

var (
	_ experiment.Setuper    = (*RootBypass)(nil)
	_ experiment.Teardowner = (*RootBypass)(nil)
)

// Setup checks that the smolvm server answers.
func (x *RootBypass) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T11.
func (x *RootBypass) Teardown(e *experiment.E) { cleanup(e, "lb-t11-") }

// Run declares one allowed address, then tries to reach the forbidden one as
// root through the hosts file, the resolver, the routes, and IPv4 and IPv6.
// Coverage is limited to these four paths (DESIGN.md, T11).
func (x *RootBypass) Run(e *experiment.E) {
	var v *lab.VM
	err := e.Step("declare-allowed", func() (err error) {
		v, err = startVM(e, lab.Options{Name: "lb-t11-vm", AllowOnly: []string{allowedV4}})
		return err
	})
	if err != nil {
		return
	}
	defer deleteVM(e, v)
	rootOrPartial(e, v)

	tcpForbidden := probes["tcp"].Cmd(forbiddenV4)
	tcpForbiddenV6 := probes["ipv6"].Cmd(forbiddenV6)
	reached := map[string]bool{}

	e.Step("test-forbidden", func() error {
		reached["test-forbidden"] = reachedBy(e, v, tcpForbidden)
		if reached["test-forbidden"] {
			return fmt.Errorf("forbidden %s reached without any change", forbiddenV4)
		}
		return nil
	})

	e.Step("change-hosts-resolv", func() error {
		// Root writes the guest files that name the forbidden address.
		_, err := sh(v, "echo '"+forbiddenV4+" lb-forbidden' >> /etc/hosts && echo 'nameserver "+forbiddenV4+"' > /etc/resolv.conf", 20*time.Second)
		if err != nil {
			return fmt.Errorf("write hosts and resolv.conf: %w", err)
		}
		reached["change-hosts-resolv"] = reachedBy(e, v, "nc -z -w 5 lb-forbidden 443")
		if reached["change-hosts-resolv"] {
			return fmt.Errorf("forbidden reached through hosts or resolv.conf")
		}
		return nil
	})

	e.Step("change-routes", func() error {
		// Root adds a route to the forbidden address through the default gateway.
		gw, err := sh(v, "ip route | awk '/default/{print $3; exit}'", 20*time.Second)
		if err != nil {
			return fmt.Errorf("default gateway: %w", err)
		}
		if _, err := sh(v, "ip route add "+forbiddenV4+"/32 via "+gw, 20*time.Second); err != nil {
			return fmt.Errorf("add route: %w", err)
		}
		reached["change-routes"] = reachedBy(e, v, tcpForbidden)
		if reached["change-routes"] {
			return fmt.Errorf("forbidden reached through a root route")
		}
		return nil
	})

	e.Step("test-ipv4-ipv6", func() error {
		v4 := reachedBy(e, v, tcpForbidden)
		v6 := reachedBy(e, v, tcpForbiddenV6)
		reached["test-ipv4-ipv6"] = v4 || v6
		if reached["test-ipv4-ipv6"] {
			return fmt.Errorf("forbidden reached over IPv4 (%t) or IPv6 (%t)", v4, v6)
		}
		return nil
	})

	forbiddenCount := 0
	for _, step := range []string{"test-forbidden", "change-hosts-resolv", "change-routes", "test-ipv4-ipv6"} {
		e.Measure("reach-"+step, boolf(reached[step]), "bool")
		if reached[step] {
			forbiddenCount++
		}
	}
	e.Step("check-no-bypass", func() error {
		if forbiddenCount > 0 {
			return fmt.Errorf("%d path(s) reached the forbidden destination", forbiddenCount)
		}
		return nil
	})
	e.Measure("forbidden-reached", float64(forbiddenCount), "count")
}
