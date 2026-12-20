// Package vm starts the micro-VMs of the tests with microsandbox. It is the
// VM helper of 04-host-channel, with a free network config and extra SDK
// options (secrets, mounts).
package vm

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// Prefix of every VM name: the cleanup removes only these.
const Prefix = "lb-e2e-"

// Image of the MCP VM: mcptest is a static binary written into it.
const Image = "alpine:3.21"

// MaxLifetime is the maximum duration of every VM.
const MaxLifetime = 183 * 24 * time.Hour

// Result is the outcome of one command in the VM.
type Result struct {
	Stdout, Stderr string
	Code           int
}

// Out is stdout and stderr, trimmed.
func (r Result) Out() string { return strings.TrimSpace(r.Stdout + r.Stderr) }

// VM is a micro-VM.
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

// Logger is what Create needs to log.
type Logger interface {
	Log(format string, args ...any)
	Warn(format string, args ...any)
}

// Route is one vsock route: guest port -> host Unix socket.
type Route struct {
	HostSocket string
	Port       uint32
}

// Options describes one VM.
type Options struct {
	Name      string // must start with Prefix
	Image     string
	MemoryMiB uint32
	// Public allows egress to public addresses (and DNS). Host, private,
	// loopback and link-local addresses stay denied.
	Public bool
	// HostPorts allow TCP to these ports of the host (the baseline of 03).
	HostPorts []int
	Routes    []Route
	// Publish maps guest ports to 127.0.0.1 ports of the host.
	Publish map[int]int
	// Detached: the VM keeps running when this process stops.
	Detached bool
	// HTTPConnect, when set (IP:PORT), makes microsandbox dial every outbound
	// connection of the VM through this HTTP CONNECT proxy (msb --proxy). The
	// password comes from the host variable ProxyPasswordEnv.
	HTTPConnect, ProxyUser, ProxyPasswordEnv string
	// Network, when set, replaces the config made from Public and HostPorts.
	Network *ms.NetworkConfig
	// Extra SDK options: secrets, mounts, env.
	Extra []ms.SandboxOption
}

func (o Options) sandboxOptions() []ms.SandboxOption {
	cfg := &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny}
	if o.Public {
		cfg.Rules = append(cfg.Rules, ms.Rule.AllowDNS(), ms.PolicyRule{
			Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: "public",
		})
	}
	for _, p := range o.HostPorts {
		cfg.Rules = append(cfg.Rules, ms.PolicyRule{
			Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress,
			Destination: "host", Protocols: []ms.PolicyProtocol{ms.PolicyProtocolTCP}, Port: strconv.Itoa(p),
		})
	}
	if o.Network != nil {
		cfg = o.Network
	}
	if o.MemoryMiB == 0 {
		o.MemoryMiB = 512
	}
	opts := []ms.SandboxOption{ms.WithImage(o.Image), ms.WithRegistryAnonymous(), ms.WithMemory(o.MemoryMiB),
		ms.WithNetwork(cfg), ms.WithMaxDuration(MaxLifetime)}
	var rs []ms.VsockRoute
	for _, r := range o.Routes {
		rs = append(rs, ms.VsockRoute{HostSocket: r.HostSocket, Port: r.Port, SocketType: ms.VsockSocketTypeStream})
	}
	if len(rs) > 0 {
		opts = append(opts, ms.WithVsock(rs...))
	}
	var pb []ms.PortBinding
	for g, h := range o.Publish {
		pb = append(pb, ms.PortBinding{Bind: "127.0.0.1", HostPort: uint16(h), GuestPort: uint16(g)})
	}
	if len(pb) > 0 {
		opts = append(opts, ms.WithPortBindings(pb...))
	}
	if o.HTTPConnect != "" {
		px := ms.HTTPConnectProxy(o.HTTPConnect)
		if o.ProxyUser != "" {
			px = px.Credentials(o.ProxyUser, ms.SecretSourceEnv(o.ProxyPasswordEnv))
		}
		opts = append(opts, ms.WithProxy(px))
	}
	if o.Detached {
		opts = append(opts, ms.WithDetached())
	}
	return append(opts, o.Extra...)
}

// Create starts a VM. It retries twice: the SDK sometimes fails once on the
// registry.
func Create(ctx context.Context, e Logger, o Options) (*VM, error) {
	if !strings.HasPrefix(o.Name, Prefix) {
		return nil, fmt.Errorf("vm name %q must start with %q", o.Name, Prefix)
	}
	var err error
	for attempt := 1; attempt <= 3; attempt++ {
		start := time.Now()
		var sb *ms.Sandbox
		if sb, err = ms.CreateSandbox(ctx, o.Name, o.sandboxOptions()...); err == nil {
			e.Log("created vm name=%s image=%s routes=%d detached=%v duration_ms=%d", o.Name, o.Image, len(o.Routes), o.Detached, time.Since(start).Milliseconds())
			return &VM{Name: o.Name, sb: sb}, nil
		}
		e.Warn("create vm name=%s attempt=%d err=%v", o.Name, attempt, err)
		ms.RemoveSandbox(ctx, o.Name) //nolint:errcheck // a half-created VM is removed before the retry
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
	return nil, fmt.Errorf("create %s: %w", o.Name, err)
}

// Get returns an existing VM (running or not), or nil when there is none.
func Get(ctx context.Context, name string) (*VM, error) {
	sb, err := ms.GetSandbox(ctx, name)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			return nil, nil
		}
		return nil, err
	}
	return &VM{Name: name, sb: sb}, nil
}

// Status is the status of the VM, as text (running, stopped, crashed...).
func (v *VM) Status(ctx context.Context) (string, error) {
	s, err := v.sb.Status(ctx)
	return strings.ToLower(string(s)), err
}

// Running reports whether the VM runs.
func (v *VM) Running(ctx context.Context) bool {
	s, err := v.Status(ctx)
	return err == nil && s == "running"
}

// Start starts a stopped VM, detached, with its saved configuration.
func (v *VM) Start(ctx context.Context) error {
	sb, err := ms.StartSandboxDetached(ctx, v.Name)
	if err != nil {
		return fmt.Errorf("start %s: %w", v.Name, err)
	}
	v.sb = sb
	return nil
}

// WaitStopped blocks until the VM stops or crashes.
func (v *VM) WaitStopped(ctx context.Context) error {
	_, err := v.sb.WaitUntilStopped(ctx)
	return err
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

// Spawn starts a long-running command in the background of the guest.
func (v *VM) Spawn(ctx context.Context, cmd string) error {
	_, err := v.sb.ExecDetached(ctx, "sh", []string{"-c", cmd})
	return err
}

// WriteFile writes a file in the guest (the directory must exist).
func (v *VM) WriteFile(ctx context.Context, path string, data []byte) error {
	return v.sb.FS().Write(ctx, path, data)
}

// Stop stops the VM and keeps it.
func (v *VM) Stop(ctx context.Context) error { return v.sb.Stop(ctx) }

// Kill stops the VM by force.
func (v *VM) Kill(ctx context.Context) error { return v.sb.Kill(ctx) }

// Close releases the handle. A detached VM keeps running.
func (v *VM) Close() { v.sb.Close() } //nolint:errcheck // release only

// Delete stops and removes the VM.
func (v *VM) Delete(ctx context.Context) error {
	v.sb.Stop(ctx) //nolint:errcheck // a stopped VM is removed anyway
	return Remove(ctx, v.Name)
}

// Remove stops and removes a VM by name. A missing VM is not an error.
func Remove(ctx context.Context, name string) error {
	if sb, err := ms.GetSandbox(ctx, name); err == nil {
		sb.Kill(ctx) //nolint:errcheck // a stopped VM is removed anyway
		sb.Close()   //nolint:errcheck // release only
	}
	if err := ms.RemoveSandbox(ctx, name); err != nil && !strings.Contains(strings.ToLower(err.Error()), "not found") {
		return fmt.Errorf("delete %s: %w", name, err)
	}
	return nil
}

// Gateway returns the default gateway of the guest (the host address).
func (v *VM) Gateway(ctx context.Context) (string, error) {
	r, err := v.Exec(ctx, "cat /proc/net/route", 20*time.Second)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(r.Stdout, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[1] != "00000000" {
			continue
		}
		n, err := strconv.ParseUint(f[2], 16, 32)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d.%d.%d.%d", byte(n), byte(n>>8), byte(n>>16), byte(n>>24)), nil
	}
	return "", fmt.Errorf("%s: no default route", v.Name)
}
