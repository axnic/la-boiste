package network

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// Well-known destinations used by the network experimentations. They are
// resolved on the host when a run starts (see hostIPs), so that the guest
// and the policy talk about the same addresses.
const (
	allowedDomain   = "dl-cdn.alpinelinux.org" // declared as allowed
	forbiddenDomain = "example.com"            // never declared
	forbiddenV6     = "2606:4700:4700::1111"   // IPv6 literal never declared
	forbiddenUDPDNS = "8.8.8.8"                // external resolver never declared
)

// guest is a micro-VM of a network experimentation. It is created with the
// SDK directly because lab.Options cannot express port-level rules, the DNS
// rule of the gateway, or a command run as root.
type guest struct {
	e    *experiment.E
	name string
	sb   *ms.Sandbox
}

// result is the outcome of a command run in the guest. A non-zero code is not an error.
type result struct {
	stdout, stderr string
	code           int
}

// out returns stdout followed by stderr, trimmed.
func (r result) out() string { return strings.TrimSpace(r.stdout + r.stderr) }

// startGuest creates and starts the micro-VM name with the network config cfg.
// A nil cfg keeps the SDK default network config (logged by the caller).
func startGuest(e *experiment.E, name string, cfg *ms.NetworkConfig) (*guest, error) {
	if !strings.HasPrefix(name, lab.Prefix) {
		return nil, fmt.Errorf("name %q must start with %q", name, lab.Prefix)
	}
	opts := []ms.SandboxOption{ms.WithImage(lab.DefaultImage), ms.WithRegistryAnonymous()}
	if cfg != nil {
		opts = append(opts, ms.WithNetwork(cfg))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var last error
	for attempt := 1; attempt <= 3; attempt++ { // the SDK sometimes fails once on the registry
		start := time.Now()
		sb, err := ms.CreateSandbox(ctx, name, opts...)
		if err == nil {
			e.Log("created vm name=%s duration_ms=%d custom_network=%t", name, time.Since(start).Milliseconds(), cfg != nil)
			return &guest{e: e, name: name, sb: sb}, nil
		}
		last = err
		e.Warn("create vm name=%s attempt=%d err=%v", name, attempt, err)
		if ctx.Err() != nil {
			break
		}
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
	return nil, fmt.Errorf("create %s: %w", name, last)
}

// networkConfig returns the network config the SDK applies to the micro-VM.
func (g *guest) networkConfig() (map[string]any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	ci, err := g.sb.Config(ctx)
	if err != nil {
		return nil, fmt.Errorf("config %s: %w", g.name, err)
	}
	return ci.Spec.Network, nil
}

// run runs cmd with "sh -c" in the guest, as user ("" keeps the default user),
// and gives up after timeout. A non-zero exit code is not an error.
func (g *guest) run(user, cmd string, timeout time.Duration) (result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	opts := []ms.ExecOption{ms.WithExecTimeout(timeout)}
	if user != "" {
		opts = append(opts, ms.WithExecUser(user))
	}
	o, err := g.sb.Exec(ctx, "sh", []string{"-c", cmd}, opts...)
	if err != nil {
		return result{}, fmt.Errorf("exec in %s: %w", g.name, err)
	}
	return result{stdout: o.Stdout(), stderr: o.Stderr(), code: o.ExitCode()}, nil
}

// probe runs cmd as the default user, logs the outcome and returns it.
// An error from the SDK is logged and reported as a failed result.
func (g *guest) probe(label, cmd string, timeout time.Duration) result {
	return g.probeAs("", label, cmd, timeout)
}

// probeAs is probe with an explicit user ("" keeps the default user).
func (g *guest) probeAs(user, label, cmd string, timeout time.Duration) result {
	r, err := g.run(user, cmd, timeout)
	if err != nil {
		g.e.Log("probe vm=%s user=%q label=%q err=%v", g.name, user, label, err)
		return result{code: -1, stderr: err.Error()}
	}
	g.e.Log("probe vm=%s user=%q label=%q exit=%d out=%q", g.name, user, label, r.code, truncate(r.out(), 160))
	return r
}

// ipv4 returns the global IPv4 address of the guest.
func (g *guest) ipv4() (string, error) {
	r, err := g.run("", `ip -4 -o addr show scope global | awk '{print $4}' | cut -d/ -f1 | head -1`, 20*time.Second)
	if err != nil {
		return "", err
	}
	ip := strings.TrimSpace(r.stdout)
	if net.ParseIP(ip) == nil {
		return "", fmt.Errorf("no global IPv4 address in %s: %q", g.name, r.out())
	}
	return ip, nil
}

// gateway returns the default gateway of the guest, which is the host side of the policy.
func (g *guest) gateway() (string, error) {
	r, err := g.run("", `ip route | awk '/default/{print $3; exit}'`, 20*time.Second)
	if err != nil {
		return "", err
	}
	gw := strings.TrimSpace(r.stdout)
	if net.ParseIP(gw) == nil {
		return "", fmt.Errorf("no default gateway in %s: %q", g.name, r.out())
	}
	return gw, nil
}

// delete stops (best effort) and removes the micro-VM. Teardown also sweeps by prefix.
func (g *guest) delete() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := g.sb.StopWithTimeout(ctx, 10*time.Second); err != nil {
		g.e.Debug("stop before delete name=%s err=%v", g.name, err)
	}
	if err := ms.RemoveSandbox(ctx, g.name); err != nil {
		return fmt.Errorf("delete %s: %w", g.name, err)
	}
	return nil
}

// hostIPs resolves domain on the host and returns its first IPv4 and first
// IPv6 address. An empty string means the host has no such address.
func hostIPs(domain string) (v4, v6 string, err error) {
	addrs, err := net.LookupIP(domain)
	if err != nil {
		return "", "", fmt.Errorf("resolve %s on the host: %w", domain, err)
	}
	for _, ip := range addrs {
		switch {
		case ip.To4() != nil && v4 == "":
			v4 = ip.To4().String()
		case ip.To4() == nil && v6 == "":
			v6 = ip.String()
		}
	}
	return v4, v6, nil
}

// hostSPKIPin dials host:443 from the host, without interception, and returns
// the base64 SHA-256 of the public key of the certificate presented, and its issuer.
func hostSPKIPin(host string) (pin, issuer string, err error) {
	d := &net.Dialer{Timeout: 10 * time.Second}
	conn, err := tls.DialWithDialer(d, "tcp", net.JoinHostPort(host, "443"), &tls.Config{ServerName: host})
	if err != nil {
		return "", "", fmt.Errorf("tls dial %s: %w", host, err)
	}
	defer conn.Close()
	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return "", "", fmt.Errorf("no certificate from %s", host)
	}
	sum := sha256.Sum256(certs[0].RawSubjectPublicKeyInfo)
	return base64.StdEncoding.EncodeToString(sum[:]), certs[0].Issuer.String(), nil
}

// standIn is a host HTTP server that answers the same body to every request.
type standIn struct {
	e    *experiment.E
	port int
	srv  *http.Server
}

// startStandIn listens on 127.0.0.1:port only. The guests still reach it
// through the gateway: microsandbox rewrites the connections that a guest sends
// to its gateway IP into connections to the host loopback. The local network
// cannot connect. Stop it in Teardown.
func startStandIn(e *experiment.E, port int, body string) (*standIn, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, fmt.Errorf("listen on port %d: %w", port, err)
	}
	srv := &http.Server{
		Handler:           http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, body) }),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			e.Warn("stand-in port=%d serve err=%v", port, err)
		}
	}()
	e.Log("stand-in listening on host port=%d body=%q", port, body)
	return &standIn{e: e, port: port, srv: srv}, nil
}

// stop closes the server and frees the port.
func (s *standIn) stop() error {
	if err := s.srv.Close(); err != nil {
		return fmt.Errorf("close stand-in port %d: %w", s.port, err)
	}
	s.e.Log("stand-in closed host port=%d", s.port)
	return nil
}

// truncate shortens s to n bytes for a log line.
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// dnsQuery returns a shell printf that writes a DNS query (type A, recursion
// desired) for name, to be piped into nc -u. Labels are length-prefixed as in RFC 1035.
func dnsQuery(name string) string {
	var b strings.Builder
	for _, label := range strings.Split(name, ".") {
		fmt.Fprintf(&b, `\x%02x%s`, len(label), label)
	}
	return `printf '\x12\x34\x01\x00\x00\x01\x00\x00\x00\x00\x00\x00` + b.String() + `\x00\x00\x01\x00\x01'`
}

// dnsAnswered reports whether a UDP reply (the first 12 bytes of it, as od -tu1
// prints them) is a DNS response with at least one answer record.
func dnsAnswered(r result) bool {
	f := strings.Fields(r.stdout)
	if len(f) < 8 {
		return false
	}
	hi, errHi := strconv.Atoi(f[6])
	lo, errLo := strconv.Atoi(f[7])
	return errHi == nil && errLo == nil && hi*256+lo > 0
}
