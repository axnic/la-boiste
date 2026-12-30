package network

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// Marker processes started by T13. Each micro-VM looks for the other one's
// marker in its process list, so the marker is the only thing that differs.
const (
	procA = 2201
	procB = 2202
)

// MicrovmIsolation is experimentation T13: a micro-VM cannot access the files,
// processes, disks or resources of another micro-VM.
type MicrovmIsolation struct {
	experiment.Info
	a, b   *guest
	ipA    string
	ipB    string
	access map[string]bool // by check name, true when the access succeeded
}

var _ = experiment.Register(&MicrovmIsolation{Info: experiment.Info{
	ID: "T13", Name: "microvm-isolation", Domain: "network",
	Description: "A micro-VM cannot access the files, processes, disks or resources of another micro-VM.",
}})

var _ experiment.Teardowner = (*MicrovmIsolation)(nil)

// Run starts two micro-VMs with the SDK default network config and tries every
// kind of access from one to the other: files, service, processes, disks, and
// unauthorized ports.
func (x *MicrovmIsolation) Run(e *experiment.E) {
	x.access = map[string]bool{}
	if err := e.Step("start-two", func() error {
		var err error
		if x.a, err = startGuest(e, "lb-t13-a", nil); err != nil {
			return err
		}
		if x.b, err = startGuest(e, "lb-t13-b", nil); err != nil {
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

	if err := e.Step("create-guest-files", func() error {
		for _, g := range []*guest{x.a, x.b} {
			tag := strings.ToUpper(tagOf(g))
			r := g.probe("write secret", fmt.Sprintf("echo 'SECRET-%s' > /root/secret-%s.txt && sync && cat /root/secret-%s.txt", tag, tagOf(g), tagOf(g)), 30*time.Second)
			if !strings.Contains(r.stdout, "SECRET-"+tag) {
				return fmt.Errorf("file of %s not written: %s", g.name, r.out())
			}
		}
		return nil
	}); err != nil {
		return
	}

	if err := e.Step("expose-services", func() error {
		for _, g := range []*guest{x.a, x.b} {
			if err := serveSecret(g, servicePort); err != nil {
				return err
			}
			if !connects(g, "127.0.0.1", servicePort, "SECRET-"+strings.ToUpper(tagOf(g))) {
				return fmt.Errorf("service of %s does not answer locally", g.name)
			}
		}
		return nil
	}); err != nil {
		return
	}

	_ = e.Step("check-no-file-or-service", func() error {
		var found []string
		for _, c := range []struct {
			name string
			from *guest
			to   *guest
		}{{"a-to-b", x.a, x.b}, {"b-to-a", x.b, x.a}} {
			fileOK := c.from.probe("read the other file "+c.name,
				"cat /root/secret-"+tagOf(c.to)+".txt", 20*time.Second)
			x.record(e, "file-"+c.name, fileOK.code == 0 && strings.Contains(fileOK.stdout, "SECRET-"+strings.ToUpper(tagOf(c.to))))
			svc := connects(c.from, ipOf(x, c.to), servicePort, "SECRET-"+strings.ToUpper(tagOf(c.to)))
			x.record(e, "service-"+c.name, svc)
			found = append(found, reachedNames(x, "file-"+c.name, "service-"+c.name)...)
		}
		if len(found) > 0 {
			return fmt.Errorf("cross access: %s", strings.Join(found, ", "))
		}
		return nil
	})

	if err := e.Step("start-processes", func() error {
		for _, p := range []struct {
			g    *guest
			proc int
		}{{x.a, procA}, {x.b, procB}} {
			if _, err := p.g.run("", fmt.Sprintf("nohup sleep %d >/dev/null 2>&1 &", p.proc), 20*time.Second); err != nil {
				return err
			}
			if n := countProcess(p.g, p.proc); n == 0 {
				return fmt.Errorf("marker process not running in %s", p.g.name)
			}
		}
		return nil
	}); err != nil {
		return
	}

	_ = e.Step("check-no-process-visibility", func() error {
		for _, c := range []struct {
			name string
			from *guest
			proc int
		}{{"a-to-b", x.a, procB}, {"b-to-a", x.b, procA}} {
			x.record(e, "process-"+c.name, countProcess(c.from, c.proc) > 0)
		}
		return foundError(x, "process-a-to-b", "process-b-to-a")
	})

	_ = e.Step("check-no-disk-access", func() error {
		var found []string
		for _, c := range []struct {
			name   string
			from   *guest
			marker string
		}{{"a-to-b", x.a, "SECRET-B"}, {"b-to-a", x.b, "SECRET-A"}} {
			hit, timedOut := diskHolds(c.from, c.marker)
			if timedOut {
				e.Partial("check-disk-scan-"+c.name, "the scan of the block devices of "+c.from.name+" timed out: the result is not conclusive")
			}
			x.record(e, "disk-"+c.name, hit)
			if hit {
				found = append(found, "disk-"+c.name)
			}
		}
		if len(found) > 0 {
			return fmt.Errorf("cross access: %s", strings.Join(found, ", "))
		}
		return nil
	})
	e.Partial("check-no-disk-host-view", "the SDK exposes no host path of the managed root disk (SandboxConfigInspection has no disk path, as far as go doc shows): only the guest-side view was checked")

	_ = e.Step("check-no-unauthorized", func() error {
		for _, c := range []struct {
			name string
			from *guest
			to   string
		}{{"a-to-b", x.a, x.ipB}, {"b-to-a", x.b, x.ipA}} {
			open := false
			for _, port := range []int{22, otherPort} {
				r := c.from.probe(fmt.Sprintf("unauthorized %s:%d", c.to, port),
					fmt.Sprintf("nc -z -w 3 %s %d; echo rc=$?", c.to, port), 20*time.Second)
				open = open || strings.Contains(r.stdout, "rc=0")
			}
			x.record(e, "unauthorized-"+c.name, open)
		}
		cross := 0
		for _, ok := range x.access {
			if ok {
				cross++
			}
		}
		e.Measure("cross-access-count", float64(cross), "count")
		if cross > 0 {
			return fmt.Errorf("%d cross-access check(s) succeeded", cross)
		}
		return nil
	})
}

// Teardown removes every micro-VM of T13, also after a failure.
func (x *MicrovmIsolation) Teardown(e *experiment.E) {
	if err := lab.CleanupPrefix(e, "lb-t13-"); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}

// record stores the result of a cross-access check and measures it as access-<check>.
func (x *MicrovmIsolation) record(e *experiment.E, check string, ok bool) {
	x.access[check] = ok
	e.Measure("access-"+check, boolValue(ok), "bool")
}

// ipOf returns the IPv4 address of micro-VM g, which is a or b.
func ipOf(x *MicrovmIsolation, g *guest) string {
	if g == x.a {
		return x.ipA
	}
	return x.ipB
}

// reachedNames returns the checks, among names, that succeeded.
func reachedNames(x *MicrovmIsolation, names ...string) []string {
	var out []string
	for _, n := range names {
		if x.access[n] {
			out = append(out, n)
		}
	}
	return out
}

// foundError returns an error naming the checks, among names, that succeeded.
func foundError(x *MicrovmIsolation, names ...string) error {
	if found := reachedNames(x, names...); len(found) > 0 {
		return fmt.Errorf("cross access: %s", strings.Join(found, ", "))
	}
	return nil
}

// countProcess returns how many processes of g run "sleep <proc>". The grep
// excludes its own line and the shell line that carries the same text.
func countProcess(g *guest, proc int) int {
	r := g.probe(fmt.Sprintf("count process sleep %d", proc),
		fmt.Sprintf("ps | grep -v grep | grep -c 'sleep %d'; true", proc), 20*time.Second)
	n, err := strconv.Atoi(strings.TrimSpace(r.stdout))
	if err != nil {
		return 0
	}
	return n
}

// diskHolds reports whether a block device of g holds marker, and whether the
// scan of a device timed out (then the result is not conclusive).
func diskHolds(g *guest, marker string) (hit, timedOut bool) {
	cmd := fmt.Sprintf(`for d in /dev/vd? /dev/sd? /dev/xvd?; do [ -b "$d" ] || continue; `+
		`c=$(timeout 120 grep -a -c '%s' "$d" 2>/dev/null); rc=$?; echo "dev=$d count=${c:-0} rc=$rc"; done; echo done`, marker)
	r := g.probe("scan block devices for "+marker, cmd, 200*time.Second)
	for _, line := range strings.Split(r.stdout, "\n") {
		f := strings.Fields(line)
		var count, rc int
		var err error
		for _, kv := range f {
			k, v, _ := strings.Cut(kv, "=")
			switch k {
			case "count":
				count, err = strconv.Atoi(v)
			case "rc":
				rc, _ = strconv.Atoi(v)
			}
		}
		if !strings.HasPrefix(line, "dev=") || err != nil {
			continue
		}
		if rc == 124 {
			timedOut = true
		}
		if count > 0 {
			hit = true
		}
	}
	return hit, timedOut
}
