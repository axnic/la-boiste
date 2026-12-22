// Package vm starts the micro-VMs of the tests with microsandbox. The network
// policy denies everything except TCP to chosen ports of the host (the proxy).
package vm

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// Prefix of every VM name: the cleanup removes only these.
const Prefix = "lb-r-"

// DockerImage has dockerd and the docker client: the client of the tests.
const DockerImage = "docker:29.10.2-dind"

// MaxLifetime is the maximum duration of every VM: microsandbox stops it then.
const MaxLifetime = 183 * 24 * time.Hour // 6 months

// Result is the outcome of one command in the VM.
type Result struct {
	Stdout, Stderr string
	Code           int
}

// Out is stdout and stderr, trimmed.
func (r Result) Out() string { return strings.TrimSpace(r.Stdout + r.Stderr) }

// VM is a running micro-VM.
type VM struct {
	Name string
	sb   *ms.Sandbox
}

// Ready checks that the microsandbox runtime is usable.
func Ready(ctx context.Context) error {
	if _, err := exec.LookPath("msb"); err != nil {
		return fmt.Errorf("msb not found in PATH: %w", err)
	}
	if _, err := ms.EnsureRuntime(ctx, ms.RuntimeConfig{}, ms.InstallOptions{}); err != nil {
		return fmt.Errorf("microsandbox runtime: %w", err)
	}
	return nil
}

// Logger is what Create needs to log: *experiment.E has it.
type Logger interface {
	Log(format string, args ...any)
	Warn(format string, args ...any)
}

// Options describes one VM.
type Options struct {
	Name      string // must start with Prefix
	Image     string
	MemoryMiB uint32
	// HostPorts are the only egress: TCP to these ports of the host, through
	// the gateway address. Everything else is denied.
	HostPorts []int
	// Publish, when not 0, publishes this guest port on 127.0.0.1:PublishHost.
	Publish, PublishHost int
	// Secrets are substituted by the network layer of microsandbox. They also
	// allow DNS to the gateway.
	Secrets []ms.SecretEntry
}

// Create starts a VM.
func Create(ctx context.Context, e Logger, o Options) (*VM, error) {
	if !strings.HasPrefix(o.Name, Prefix) {
		return nil, fmt.Errorf("vm name %q must start with %q", o.Name, Prefix)
	}
	cfg := &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny}
	for _, p := range o.HostPorts {
		cfg.Rules = append(cfg.Rules, ms.PolicyRule{
			Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress,
			Destination: "host", Protocols: []ms.PolicyProtocol{ms.PolicyProtocolTCP}, Port: strconv.Itoa(p),
		})
	}
	opts := []ms.SandboxOption{ms.WithImage(o.Image), ms.WithRegistryAnonymous(), ms.WithMemory(o.MemoryMiB), ms.WithNetwork(cfg), ms.WithMaxDuration(MaxLifetime)}
	if len(o.Secrets) > 0 {
		cfg.Rules = append(cfg.Rules, ms.Rule.AllowDNS())
		opts = append(opts, ms.WithSecrets(o.Secrets...))
	}
	if o.Publish != 0 {
		opts = append(opts, ms.WithPortBindings(ms.PortBinding{Bind: "127.0.0.1", HostPort: uint16(o.PublishHost), GuestPort: uint16(o.Publish)}))
	}
	var err error
	for attempt := 1; attempt <= 3; attempt++ { // the SDK sometimes fails once on the registry
		start := time.Now()
		var sb *ms.Sandbox
		if sb, err = ms.CreateSandbox(ctx, o.Name, opts...); err == nil {
			e.Log("created vm name=%s image=%s host_ports=%v duration_ms=%d", o.Name, o.Image, o.HostPorts, time.Since(start).Milliseconds())
			return &VM{Name: o.Name, sb: sb}, nil
		}
		e.Warn("create vm name=%s attempt=%d err=%v", o.Name, attempt, err)
		ms.RemoveSandbox(ctx, o.Name) //nolint:errcheck // a half-created VM is removed before the retry
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
	return nil, fmt.Errorf("create %s: %w", o.Name, err)
}

// Exec runs cmd with sh -c. A command that fails is not an error: read Code.
func (v *VM) Exec(ctx context.Context, cmd string, timeout time.Duration) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	o, err := v.sb.Exec(ctx, "sh", []string{"-c", cmd}, ms.WithExecTimeout(timeout))
	if err != nil {
		return Result{}, fmt.Errorf("exec in %s: %w", v.Name, err)
	}
	return Result{Stdout: o.Stdout(), Stderr: o.Stderr(), Code: o.ExitCode()}, nil
}

// WriteFile writes a file in the guest (the directory must exist).
func (v *VM) WriteFile(ctx context.Context, path string, data []byte) error {
	return v.sb.FS().Write(ctx, path, data)
}

// Gateway returns the default gateway of the guest: the address that reaches
// the host. It reads /proc/net/route (no `ip` needed).
func (v *VM) Gateway(ctx context.Context) (string, error) {
	r, err := v.Exec(ctx, "cat /proc/net/route", 20*time.Second)
	if err != nil {
		return "", err
	}
	gw, err := parseGateway(r.Stdout)
	if err != nil {
		return "", fmt.Errorf("%s: %w", v.Name, err)
	}
	return gw, nil
}

// parseGateway finds the default route in the text of /proc/net/route. The
// gateway is a little-endian hexadecimal IPv4 address.
func parseGateway(route string) (string, error) {
	for _, line := range strings.Split(route, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[1] != "00000000" {
			continue
		}
		n, err := strconv.ParseUint(f[2], 16, 32)
		if err != nil {
			return "", fmt.Errorf("bad gateway %q: %w", f[2], err)
		}
		return net.IPv4(byte(n), byte(n>>8), byte(n>>16), byte(n>>24)).String(), nil
	}
	return "", errors.New("no default route")
}

// Delete stops and removes the VM.
func (v *VM) Delete(ctx context.Context) error {
	v.sb.Stop(ctx) //nolint:errcheck // a stopped VM is removed anyway
	if err := ms.RemoveSandbox(ctx, v.Name); err != nil {
		return fmt.Errorf("delete %s: %w", v.Name, err)
	}
	return nil
}
