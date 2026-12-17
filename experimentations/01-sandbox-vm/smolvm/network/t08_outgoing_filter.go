package network

import (
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// OutgoingFilter is experimentation T8.
type OutgoingFilter struct{ experiment.Info }

var _ = experiment.Register(&OutgoingFilter{experiment.Info{
	ID: "T8", Name: "outgoing-filter", Domain: "network",
	Description: "Only declared destinations are reachable, and the host enforces the filter, not only the DNS.",
}})

var (
	_ experiment.Setuper    = (*OutgoingFilter)(nil)
	_ experiment.Teardowner = (*OutgoingFilter)(nil)
)

// Setup checks that the smolvm server answers.
func (x *OutgoingFilter) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	return lab.Ready(ctx, e)
}

// Teardown removes every micro-VM of T8.
func (x *OutgoingFilter) Teardown(e *experiment.E) { cleanup(e, "lb-t8-") }

// Run declares an allow-list and probes each protocol on both sides of it.
func (x *OutgoingFilter) Run(e *experiment.E) {
	var v *lab.VM
	err := e.Step("declare-allowed", func() (err error) {
		// The allow-list takes addresses and CIDRs only, through the SDK
		// (AllowedCidrs): there is no domain name, so the DNS is filtered by address.
		v, err = startVM(e, lab.Options{
			Name:      "lb-t8-vm",
			AllowOnly: []string{allowedV4, allowedV6},
		})
		return err
	})
	if err != nil {
		return
	}
	defer deleteVM(e, v)
	e.Partial("declare-allowed-by-name", "smolvm egress allow-list takes IPs and CIDRs only: a domain name cannot be declared, only its address")

	t := newReachTable(e, v)
	e.Step("check-allowed", func() error {
		return t.expect(true, true, "http", "https", "dns")
	})
	e.Step("test-forbidden", func() error {
		return t.expect(false, false, "http", "https")
	})
	// Measured: the guest resolver port (UDP/53) is answered by smolvm's DNS
	// proxy for any destination, even an unroutable one (192.0.2.1), so the CIDR
	// allow-list does not filter it. TCP and the other ports are filtered.
	if t.reach("dns", false) || t.reach("udp", false) {
		e.Partial("dns-forbidden-resolver", "UDP/53 to a non-allowed resolver is answered by the smolvm DNS proxy: the CIDR allow-list does not filter DNS")
	}
	e.Step("test-direct-ip", func() error {
		return t.expect(false, false, "tcp", "ipv4")
	})
	e.Step("test-protocols", func() error {
		return t.expect(false, false, "ipv6")
	})

	allowedCount, forbiddenCount := t.measureAll()
	e.Measure("allowed-reached", float64(allowedCount), "count")
	e.Measure("forbidden-reached", float64(forbiddenCount), "count")
}
