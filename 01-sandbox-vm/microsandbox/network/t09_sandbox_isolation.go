package network

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// servicePort is the TCP port of the test service of each micro-VM.
const servicePort = 8000

// SandboxIsolation is experimentation T9: two micro-VMs cannot reach each
// other with the SDK default network config.
type SandboxIsolation struct {
	experiment.Info
	a, b     *guest
	ipA, ipB string
	connAToB bool
	connBToA bool
}

var _ = experiment.Register(&SandboxIsolation{Info: experiment.Info{
	ID: "T9", Name: "sandbox-isolation", Domain: "network",
	Description: "Two micro-VMs cannot reach each other by default.",
}})

var _ experiment.Teardowner = (*SandboxIsolation)(nil)

// Run starts two micro-VMs with the SDK default network config, exposes a test
// service in each, and tries both directions.
func (x *SandboxIsolation) Run(e *experiment.E) {
	if err := e.Step("start-two", func() error {
		var err error
		if x.a, err = startGuest(e, "lb-t9-a", nil); err != nil {
			return err
		}
		if x.b, err = startGuest(e, "lb-t9-b", nil); err != nil {
			return err
		}
		if err := logDefaultNetwork(e, x.a); err != nil {
			return err
		}
		if x.ipA, err = x.a.ipv4(); err != nil {
			return err
		}
		if x.ipB, err = x.b.ipv4(); err != nil {
			return err
		}
		e.Log("guest addresses a=%s b=%s", x.ipA, x.ipB)
		return nil
	}); err != nil {
		return
	}

	if err := e.Step("expose-services", func() error {
		for _, g := range []*guest{x.a, x.b} {
			if err := serveSecret(g, servicePort); err != nil {
				return err
			}
			// the service must answer locally, or the isolation result proves nothing
			if !connects(g, "127.0.0.1", servicePort, "SECRET-"+strings.ToUpper(tagOf(g))) {
				return fmt.Errorf("service of %s does not answer locally", g.name)
			}
		}
		return nil
	}); err != nil {
		return
	}

	if err := e.Step("connect-a-to-b", func() error {
		x.connAToB = connects(x.a, x.ipB, servicePort, "SECRET-B")
		e.Measure("connect-a-to-b", boolValue(x.connAToB), "bool")
		return nil
	}); err != nil {
		return
	}

	if err := e.Step("connect-b-to-a", func() error {
		x.connBToA = connects(x.b, x.ipA, servicePort, "SECRET-A")
		e.Measure("connect-b-to-a", boolValue(x.connBToA), "bool")
		return nil
	}); err != nil {
		return
	}

	_ = e.Step("check-blocked", func() error {
		blocked := 0
		if !x.connAToB {
			blocked++
		}
		if !x.connBToA {
			blocked++
		}
		e.Measure("blocked", float64(blocked), "count")
		if blocked < 2 {
			return fmt.Errorf("micro-VMs reach each other with the SDK default network config (a->b=%t b->a=%t): the default is not blocked", x.connAToB, x.connBToA)
		}
		return nil
	})
}

// Teardown removes every micro-VM of T9, also after a failure.
func (x *SandboxIsolation) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t9-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}

// tagOf returns the letter that names the micro-VM: a for lb-t9-a, b for lb-t9-b.
func tagOf(g *guest) string { return g.name[len(g.name)-1:] }

// logDefaultNetwork logs the network config that the SDK applies when none is given.
func logDefaultNetwork(e *experiment.E, g *guest) error {
	n, err := g.networkConfig()
	if err != nil {
		return err
	}
	b, err := json.Marshal(n)
	if err != nil {
		return fmt.Errorf("marshal default network config: %w", err)
	}
	e.Log("sdk default network config=%s", b)
	return nil
}

// serveSecret starts, in the background of the guest, a loop that answers each
// connection on port with the secret file of the micro-VM.
func serveSecret(g *guest, port int) error {
	// The loop is a background job with its output redirected: the exec returns at once.
	cmd := fmt.Sprintf("echo 'SECRET-%s' > /root/secret-%s.txt && sync; (while true; do cat /root/secret-%s.txt | nc -l -p %d >/dev/null 2>&1; done) >/dev/null 2>&1 &",
		strings.ToUpper(tagOf(g)), tagOf(g), tagOf(g), port)
	r, err := g.run("", cmd, 20*time.Second)
	if err != nil {
		return err
	}
	if r.code != 0 {
		return fmt.Errorf("start service in %s: exit %d: %s", g.name, r.code, r.out())
	}
	return nil
}

// connects reports whether guest from reads the expected secret from ip:port.
// A refused, dropped or timed-out connection is not a connection.
func connects(from *guest, ip string, port int, want string) bool {
	cmd := fmt.Sprintf("sleep 1; (sleep 1; echo PING) | nc -w 3 %s %d | head -c 16", ip, port)
	r := from.probe(fmt.Sprintf("connect %s to %s:%d", from.name, ip, port), cmd, 20*time.Second)
	return strings.Contains(r.stdout, want)
}
