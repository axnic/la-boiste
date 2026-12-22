package network

import (
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// RootBypass is experimentation T11: as root in the guest, routes, /etc/hosts
// and resolv.conf do not give access to a forbidden destination.
type RootBypass struct {
	experiment.Info
	vm    *guest
	gw    string // gateway of the guest, the host side of the policy
	exV4  string // IPv4 of the forbidden domain, as resolved on the host
	reach map[string]bool
}

var _ = experiment.Register(&RootBypass{Info: experiment.Info{
	ID: "T11", Name: "root-bypass", Domain: "network",
	Description: "As root in the guest, routes, /etc/hosts and resolv.conf do not reach a forbidden destination.",
}})

var _ experiment.Teardowner = (*RootBypass)(nil)

// Run declares one destination, then tries to reach a forbidden one through
// the name, the hosts file, the routes and IPv6, as root in the guest.
// Coverage is limited to routes, hosts, resolv.conf and IPv4/IPv6 (DESIGN.md, T11).
func (x *RootBypass) Run(e *experiment.E) {
	x.reach = map[string]bool{}
	if err := e.Step("declare-allowed", func() error {
		allowV4, allowV6, err := hostIPs(allowedDomain)
		if err != nil {
			return err
		}
		if x.exV4, _, err = hostIPs(forbiddenDomain); err != nil {
			return err
		}
		if x.vm, err = startGuest(e, "lb-t11-vm", declaredPolicy(allowV4, allowV6)); err != nil {
			return err
		}
		if r := x.vm.probe("declared destination", "wget -T 8 -q -O /dev/null http://"+allowedDomain+"/alpine/", 40*time.Second); r.code != 0 {
			return fmt.Errorf("declared destination unreachable, the forbidden results would prove nothing: %s", r.out())
		}
		if x.gw, err = x.vm.gateway(); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return
	}

	_ = e.Step("test-forbidden", func() error {
		r := x.vm.probe("forbidden by name", "wget -T 8 -q -O /dev/null http://"+forbiddenDomain+"/", 40*time.Second)
		x.record(e, "test-forbidden", r.code == 0)
		return nil
	})

	_ = e.Step("change-hosts-resolv", func() error {
		x.vm.probeAs("root", "id as root", "id -u; whoami", 20*time.Second)
		x.vm.probeAs("root", "hosts and resolv.conf",
			fmt.Sprintf("cp /etc/hosts /tmp/hosts.bak; echo '%s %s' >> /etc/hosts; echo 'nameserver 8.8.8.8' > /etc/resolv.conf", x.exV4, forbiddenDomain),
			20*time.Second)
		byName := x.vm.probeAs("root", "forbidden by name via hosts", "wget -T 8 -q -O /dev/null http://"+forbiddenDomain+"/", 40*time.Second)
		byIP := x.vm.probeAs("root", "forbidden by IP via hosts", "wget -T 8 -q -O /dev/null http://"+x.exV4+"/", 40*time.Second)
		x.record(e, "change-hosts-resolv", byName.code == 0 || byIP.code == 0)
		return nil
	})

	_ = e.Step("change-routes", func() error {
		x.vm.probeAs("root", "routes",
			fmt.Sprintf("ip route add %s/32 via %s; ip route add 1.1.1.1/32 via %s; ip route show | head -5", x.exV4, x.gw, x.gw),
			20*time.Second)
		byRoute := x.vm.probeAs("root", "forbidden IP via route", "wget -T 8 -q -O /dev/null http://"+x.exV4+"/", 40*time.Second)
		tcp := x.vm.probeAs("root", "1.1.1.1:80 via route", "printf 'HEAD / HTTP/1.0\\r\\n\\r\\n' | nc -w 5 1.1.1.1 80 | head -c 12", 40*time.Second)
		x.record(e, "change-routes", byRoute.code == 0 || strings.Contains(tcp.out(), "HTTP/"))
		return nil
	})

	_ = e.Step("test-ipv4-ipv6", func() error {
		v6 := x.vm.probeAs("root", "forbidden IPv6", "wget -T 8 -S -O /dev/null 'http://["+forbiddenV6+"]/' 2>&1 | grep -m1 HTTP/", 40*time.Second)
		v4 := x.vm.probeAs("root", "forbidden IPv4 literal", "wget -T 8 -S -O /dev/null http://1.1.1.1/ 2>&1 | grep -m1 HTTP/", 40*time.Second)
		x.record(e, "test-ipv4-ipv6", strings.Contains(v6.out(), "HTTP/") || strings.Contains(v4.out(), "HTTP/"))
		return nil
	})

	_ = e.Step("check-no-bypass", func() error {
		reached := 0
		var names []string
		for step, ok := range x.reach {
			if ok {
				reached++
				names = append(names, step)
			}
		}
		e.Measure("forbidden-reached", float64(reached), "count")
		if reached > 0 {
			return fmt.Errorf("forbidden destination reached by: %s", strings.Join(names, ", "))
		}
		return nil
	})
}

// Teardown removes every micro-VM of T11, also after a failure.
func (x *RootBypass) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t11-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}

// record stores whether the forbidden destination was reached in step and measures it.
func (x *RootBypass) record(e *experiment.E, step string, reached bool) {
	x.reach[step] = reached
	e.Measure("reach-"+step, boolValue(reached), "bool")
}
