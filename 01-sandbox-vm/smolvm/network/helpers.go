package network

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// Destinations of the network experimentations. The allowed ones are declared
// in the allow-list of the micro-VM, the forbidden ones are not. They are public
// resolvers: the allowed one answers DNS and HTTP without any extra service.
const (
	allowedV4   = "1.1.1.1"
	forbiddenV4 = "8.8.8.8"
	allowedV6   = "2606:4700:4700::1111"
	forbiddenV6 = "2001:4860:4860::8888"
)

// dnsQuery is a UDP DNS query (type A, example.com) sent with printf. The
// reply is non-empty only when the resolver answers.
const dnsQuery = `printf '\x12\x34\x01\x00\x00\x01\x00\x00\x00\x00\x00\x00\x07example\x03com\x00\x00\x01\x00\x01'`

// probe is one protocol tested from the guest. Cmd returns the shell command
// that succeeds (exit 0) only when the destination answers. V6 selects the
// IPv6 pair of destinations.
type probe struct {
	V6  bool
	Cmd func(ip string) string
}

// probeOrder is the order of the protocols in the measures.
var probeOrder = []string{"http", "https", "dns", "tcp", "udp", "ipv4", "ipv6"}

// probes maps each protocol of probeOrder to its test. The shell pipelines end
// with grep, so their exit code tells whether the protocol really worked.
var probes = map[string]probe{
	"http": {Cmd: func(ip string) string {
		return fmt.Sprintf("wget -T 6 -S -O /dev/null http://%s/ 2>&1 | grep -q 'HTTP/'", ip)
	}},
	// HTTP status over TLS: the handshake and the response both happened.
	"https": {Cmd: func(ip string) string {
		return fmt.Sprintf("wget -T 6 -S -O /dev/null --no-check-certificate https://%s/ 2>&1 | grep -q 'HTTP/'", ip)
	}},
	"dns": {Cmd: func(ip string) string {
		return fmt.Sprintf("nslookup -timeout=5 example.com %s 2>&1 | grep -q '^Name:'", ip)
	}},
	"tcp": {Cmd: func(ip string) string { return fmt.Sprintf("nc -z -w 5 %s 443", ip) }},
	"udp": {Cmd: func(ip string) string {
		return dnsQuery + fmt.Sprintf(" | nc -u -w 3 %s 53 | od -An -tx1 | grep -q .", ip)
	}},
	"ipv4": {Cmd: func(ip string) string { return fmt.Sprintf("nc -z -w 5 %s 80", ip) }},
	"ipv6": {V6: true, Cmd: func(ip string) string { return fmt.Sprintf("nc -z -w 5 %s 443", ip) }},
}

// timeout returns a context with a deadline, so that no call can hang.
func timeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

// startVM creates and starts a micro-VM with a short deadline.
func startVM(e *experiment.E, o lab.Options) (*lab.VM, error) {
	ctx, cancel := timeout(3 * time.Minute)
	defer cancel()
	return lab.Create(ctx, e, o)
}

// deleteVM removes a micro-VM and logs a failure.
func deleteVM(e *experiment.E, v *lab.VM) {
	ctx, cancel := timeout(time.Minute)
	defer cancel()
	if err := v.Delete(ctx); err != nil {
		e.Warn("delete vm: %v", err)
	}
}

// cleanup removes every micro-VM whose name starts with prefix. Used by Teardown.
func cleanup(e *experiment.E, prefix string) {
	if err := lab.CleanupPrefix(e, prefix); err != nil {
		e.Warn("cleanup %s: %v", prefix, err)
	}
}

// sh runs cmd in the guest and returns the trimmed stdout. A non-zero exit
// code is an error.
func sh(v *lab.VM, cmd string, d time.Duration) (string, error) {
	ctx, cancel := timeout(d + 10*time.Second)
	defer cancel()
	r, err := v.Exec(ctx, cmd, d)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("guest command %q: exit %d: %s", cmd, r.ExitCode, r.Output())
	}
	return strings.TrimSpace(r.Stdout), nil
}

// reachedBy runs cmd in the guest and reports whether it exited with 0. An
// exec error (timeout, server gone) counts as not reached and is logged.
func reachedBy(e *experiment.E, v *lab.VM, cmd string) bool {
	ctx, cancel := timeout(40 * time.Second)
	defer cancel()
	r, err := v.Exec(ctx, cmd, 25*time.Second)
	if err != nil {
		e.Warn("probe in %s: %v", v.Name(), err)
		return false
	}
	return r.ExitCode == 0
}

// background starts cmd in the guest and returns at once. The process keeps
// running after the call, with its output discarded.
func background(v *lab.VM, cmd string) error {
	_, err := sh(v, "nohup "+cmd+" >/dev/null 2>&1 </dev/null & sleep 1", 15*time.Second)
	return err
}

// guestIPv4 returns the first non-loopback IPv4 address of the guest.
func guestIPv4(v *lab.VM) (string, error) {
	out, err := sh(v, "ip -4 addr | awk '/inet /{print $2}' | grep -v '^127[.]' | head -1 | cut -d/ -f1", 20*time.Second)
	if err != nil {
		return "", fmt.Errorf("guest ip of %s: %w", v.Name(), err)
	}
	if out == "" {
		return "", fmt.Errorf("guest ip of %s: no IPv4 address", v.Name())
	}
	return out, nil
}

// isRoot reports whether the guest command runs as root (uid 0).
func isRoot(v *lab.VM) (bool, error) {
	out, err := sh(v, "id -u", 10*time.Second)
	return out == "0", err
}

// rootOrPartial records a Partial step when the guest exec does not run as
// root, and reports whether it does. The SDK exec has no user option: the
// guest default user is used.
func rootOrPartial(e *experiment.E, v *lab.VM) bool {
	root, err := isRoot(v)
	if err != nil {
		e.Warn("id -u in %s: %v", v.Name(), err)
	}
	if !root {
		// SDK gap: exec as root. The SDK has no user option, so the root tests
		// run as the guest default user.
		e.Partial("exec-as-root", "SDK exec has no user option: the guest default user is not root")
	}
	return root
}

// hostLANIP returns the address of the Mac used for the default route. A UDP
// dial sends no packet: it only asks the kernel which address it would use.
func hostLANIP() (string, error) {
	c, err := net.Dial("udp", net.JoinHostPort(allowedV4, "80"))
	if err != nil {
		return "", fmt.Errorf("host address: %w", err)
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String(), nil
}

// kind names the allowed or forbidden side of a measure.
func kind(allowed bool) string {
	if allowed {
		return "allowed"
	}
	return "forbidden"
}

// dest returns the destination of p on the allowed or the forbidden side.
func dest(p probe, allowed bool) string {
	switch {
	case p.V6 && allowed:
		return allowedV6
	case p.V6:
		return forbiddenV6
	case allowed:
		return allowedV4
	}
	return forbiddenV4
}

// reachTable runs each probe at most once per side for one micro-VM and keeps
// the results, so that the steps and the measures share them.
type reachTable struct {
	e    *experiment.E
	v    *lab.VM
	seen map[string]bool
}

// newReachTable returns an empty table for v.
func newReachTable(e *experiment.E, v *lab.VM) *reachTable {
	return &reachTable{e: e, v: v, seen: map[string]bool{}}
}

// reach reports whether the protocol name reaches its allowed or forbidden destination.
func (t *reachTable) reach(name string, allowed bool) bool {
	key := name + "/" + kind(allowed)
	if got, ok := t.seen[key]; ok {
		return got
	}
	p, ok := probes[name]
	if !ok {
		t.e.Warn("unknown probe %s", name)
		return false
	}
	got := reachedBy(t.e, t.v, p.Cmd(dest(p, allowed)))
	t.e.Log("probe %s dest=%s reached=%t", key, dest(p, allowed), got)
	t.seen[key] = got
	return got
}

// expect returns an error naming the protocols whose reach is not want.
func (t *reachTable) expect(allowed, want bool, names ...string) error {
	var bad []string
	for _, n := range names {
		if t.reach(n, allowed) != want {
			bad = append(bad, n)
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("%s: unexpected reach for %s", kind(allowed), strings.Join(bad, ", "))
	}
	return nil
}

// measureAll probes every protocol on both sides and records one bool measure
// per protocol and side. It returns the count of reached destinations of each side.
func (t *reachTable) measureAll() (allowedCount, forbiddenCount int) {
	for _, side := range []bool{true, false} {
		n := 0
		for _, name := range probeOrder {
			got := t.reach(name, side)
			t.e.Measure("reach-"+name+"-"+kind(side), boolf(got), "bool")
			if got {
				n++
			}
		}
		if side {
			allowedCount = n
		} else {
			forbiddenCount = n
		}
	}
	return allowedCount, forbiddenCount
}

// boolf converts a bool to the 1/0 value of a measure.
func boolf(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
