// Package vm starts the micro-VMs of the tests with microsandbox. It is a
// copy of the VM helper of 05-mcp-secrets, with a free network
// config and extra SDK options (secrets, mounts).
package vm

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// Prefix of every VM name: the cleanup removes only these.
const Prefix = "lb-ag-"

// MaxLifetime is the maximum duration of every VM: a VM that a crashed run
// leaves stops by itself.
const MaxLifetime = 30 * time.Minute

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

// Logger is what Create needs to log.
type Logger interface {
	Log(format string, args ...any)
	Warn(format string, args ...any)
}

// Options describes one VM.
type Options struct {
	Name  string // must start with Prefix
	Image string
	// Publish maps guest ports to 127.0.0.1 ports of the host.
	Publish map[int]int
	// Network is the network config. Nil: all egress denied.
	Network *ms.NetworkConfig
	// Extra SDK options: secrets, mounts, env.
	Extra []ms.SandboxOption
	// MemoryMiB defaults to 512.
	MemoryMiB uint
}

func (o Options) memory() uint32 {
	if o.MemoryMiB == 0 {
		return 512
	}
	return uint32(o.MemoryMiB)
}

func (o Options) sandboxOptions() []ms.SandboxOption {
	cfg := o.Network
	if cfg == nil {
		cfg = &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny}
	}
	opts := []ms.SandboxOption{ms.WithImage(o.Image), ms.WithRegistryAnonymous(), ms.WithMemory(o.memory()),
		ms.WithNetwork(cfg), ms.WithMaxDuration(MaxLifetime)}
	var pb []ms.PortBinding
	for g, h := range o.Publish {
		pb = append(pb, ms.PortBinding{Bind: "127.0.0.1", HostPort: uint16(h), GuestPort: uint16(g)})
	}
	if len(pb) > 0 {
		opts = append(opts, ms.WithPortBindings(pb...))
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
			e.Log("created vm name=%s image=%s duration_ms=%d", o.Name, o.Image, time.Since(start).Milliseconds())
			return &VM{Name: o.Name, sb: sb}, nil
		}
		e.Warn("create vm name=%s attempt=%d err=%v", o.Name, attempt, err)
		ms.RemoveSandbox(ctx, o.Name) //nolint:errcheck // a half-created VM is removed before the retry
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
	return nil, fmt.Errorf("create %s: %w", o.Name, err)
}

// Sandbox returns the SDK handle of the VM.
func (v *VM) Sandbox() *ms.Sandbox { return v.sb }

// Status is the status of the VM, as text (running, stopped, crashed...).
func (v *VM) Status(ctx context.Context) (string, error) {
	s, err := v.sb.Status(ctx)
	return strings.ToLower(string(s)), err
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
