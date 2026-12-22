package lab

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/internal/hostmem"
)

// Prefix starts the name of every micro-VM and volume created by the lab.
const Prefix = "lb-"

// DefaultImage is the guest image used when Options.Image is empty.
const DefaultImage = "alpine"

// ErrUnsupported marks a feature the tool cannot provide.
var ErrUnsupported = errors.New("unsupported by this tool")

// Mount attaches storage to the guest.
type Mount struct {
	Source   string // host directory, or volume name when Named
	Target   string // absolute path in the guest
	Named    bool   // Source is a volume created with CreateVolume
	ReadOnly bool
}

// Port publishes a guest TCP port on the host.
type Port struct{ Host, Guest uint16 }

// Vsock routes a host Unix socket into the guest over virtio-vsock: the guest
// reaches it by connecting to vsock CID 2 on Port.
type Vsock struct {
	HostSocket string // absolute path of the Unix socket on the host
	Port       uint32 // guest-side vsock port, not 0
}

// Options describes a micro-VM. Name is required and must start with Prefix.
type Options struct {
	Name      string
	Image     string // default DefaultImage
	MemoryMiB uint32 // 0: tool default
	// MaxMemoryMiB is the ceiling Resize can grow to; 0: tool default. It must
	// not be below MemoryMiB.
	MaxMemoryMiB uint32
	CPUs         uint8 // 0: tool default
	Mounts       []Mount
	Ports        []Port
	Vsock        []Vsock
	NoNetwork    bool              // no outbound traffic at all
	AllowOnly    []string          // outbound limited to these destinations (domain, IP or CIDR)
	Env          map[string]string // guest environment for Exec
}

// Validate reports the first invalid field of o.
func (o Options) Validate() error {
	switch {
	case !strings.HasPrefix(o.Name, Prefix):
		return fmt.Errorf("name %q must start with %q", o.Name, Prefix)
	case o.MaxMemoryMiB != 0 && o.MemoryMiB != 0 && o.MaxMemoryMiB < o.MemoryMiB:
		return fmt.Errorf("MaxMemoryMiB %d is below MemoryMiB %d", o.MaxMemoryMiB, o.MemoryMiB)
	case o.NoNetwork && len(o.AllowOnly) > 0:
		return errors.New("NoNetwork and AllowOnly are mutually exclusive")
	}
	for _, v := range o.Vsock {
		if !strings.HasPrefix(v.HostSocket, "/") || v.Port == 0 {
			return fmt.Errorf("vsock %+v: need an absolute host socket and a port", v)
		}
	}
	for _, m := range o.Mounts {
		if m.Source == "" || !strings.HasPrefix(m.Target, "/") {
			return fmt.Errorf("mount %+v: need a source and an absolute target", m)
		}
		if m.Named && !strings.HasPrefix(m.Source, Prefix) {
			return fmt.Errorf("named volume %q must start with %q", m.Source, Prefix)
		}
	}
	return nil
}

// Result is the outcome of a command run in the guest. A non-zero ExitCode is
// not an error.
type Result struct {
	Stdout, Stderr string
	ExitCode       int
}

// Output returns stdout followed by stderr, trimmed.
func (r Result) Output() string { return strings.TrimSpace(r.Stdout + r.Stderr) }

// Mem is the guest memory as seen from inside, in MiB.
type Mem struct{ TotalMiB, AvailableMiB int64 }

// Info describes a micro-VM returned by List.
type Info struct{ Name, State string }

// VM is a micro-VM created by Create.
type VM struct {
	e    *experiment.E
	opts Options
	sb   *ms.Sandbox
}

// Ready checks that the tool can create micro-VMs (installs the SDK runtime if needed).
func Ready(ctx context.Context, e *experiment.E) error {
	rt, err := ms.EnsureRuntime(ctx, ms.RuntimeConfig{}, ms.InstallOptions{})
	if err != nil {
		return fmt.Errorf("ensure runtime: %w", err)
	}
	e.Debug("microsandbox runtime %+v", rt)
	return nil
}

// Create builds and starts a micro-VM.
func Create(ctx context.Context, e *experiment.E, o Options) (*VM, error) {
	if err := o.Validate(); err != nil {
		return nil, fmt.Errorf("create: %w", err)
	}
	if o.Image == "" {
		o.Image = DefaultImage
	}
	// WithRegistryAnonymous avoids the "Not authorized" failure on Docker Hub.
	sopts := []ms.SandboxOption{ms.WithImage(o.Image), ms.WithRegistryAnonymous()}
	if o.MemoryMiB > 0 {
		sopts = append(sopts, ms.WithMemory(o.MemoryMiB))
	}
	if o.CPUs > 0 {
		sopts = append(sopts, ms.WithCPUs(o.CPUs))
	}
	if o.MaxMemoryMiB > 0 {
		sopts = append(sopts, ms.WithMaxMemory(o.MaxMemoryMiB))
	}
	for _, v := range o.Vsock {
		sopts = append(sopts, ms.WithVsock(ms.VsockRoute{HostSocket: v.HostSocket, Port: v.Port}))
	}
	if len(o.Mounts) > 0 {
		mounts := map[string]ms.MountConfig{}
		for _, m := range o.Mounts {
			mo := ms.MountOptions{Readonly: m.ReadOnly}
			if m.Named {
				mounts[m.Target] = ms.Mount.Named(m.Source, mo)
			} else {
				mounts[m.Target] = ms.Mount.Bind(m.Source, mo)
			}
		}
		sopts = append(sopts, ms.WithMounts(mounts))
	}
	if len(o.Ports) > 0 {
		ports := map[uint16]uint16{}
		for _, p := range o.Ports {
			ports[p.Host] = p.Guest
		}
		sopts = append(sopts, ms.WithPorts(ports))
	}
	if len(o.Env) > 0 {
		sopts = append(sopts, ms.WithEnv(o.Env))
	}
	if o.NoNetwork {
		sopts = append(sopts, ms.WithNetwork(&ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny}))
	} else if len(o.AllowOnly) > 0 {
		cfg := &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny}
		for _, d := range o.AllowOnly {
			cfg.Rules = append(cfg.Rules, ms.PolicyRule{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: d})
		}
		sopts = append(sopts, ms.WithNetwork(cfg))
	}

	var sb *ms.Sandbox
	var err error
	for attempt := 1; attempt <= 3; attempt++ { // the SDK sometimes fails once on the registry
		start := time.Now()
		if sb, err = ms.CreateSandbox(ctx, o.Name, sopts...); err == nil {
			e.Log("created vm name=%s duration_ms=%d", o.Name, time.Since(start).Milliseconds())
			return &VM{e: e, opts: o, sb: sb}, nil
		}
		e.Warn("create vm name=%s attempt=%d err=%v", o.Name, attempt, err)
		if ctx.Err() != nil {
			break
		}
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
	return nil, fmt.Errorf("create %s: %w", o.Name, err)
}

// Name returns the name of the micro-VM.
func (v *VM) Name() string { return v.opts.Name }

// Stop stops the micro-VM, keeping its disk.
func (v *VM) Stop(ctx context.Context) error {
	if err := v.sb.Stop(ctx); err != nil {
		return fmt.Errorf("stop %s: %w", v.opts.Name, err)
	}
	return nil
}

// Start starts a stopped micro-VM again.
func (v *VM) Start(ctx context.Context) error {
	sb, err := ms.StartSandbox(ctx, v.opts.Name)
	if err != nil {
		return fmt.Errorf("start %s: %w", v.opts.Name, err)
	}
	v.sb = sb
	return nil
}

// Delete stops (best effort) and removes the micro-VM.
func (v *VM) Delete(ctx context.Context) error {
	if err := v.sb.Stop(ctx); err != nil {
		v.e.Debug("stop before delete name=%s err=%v", v.opts.Name, err)
	}
	if err := ms.RemoveSandbox(ctx, v.opts.Name); err != nil {
		return fmt.Errorf("delete %s: %w", v.opts.Name, err)
	}
	return nil
}

// Exec runs cmd with "sh -c" in the guest and gives up after timeout.
func (v *VM) Exec(ctx context.Context, cmd string, timeout time.Duration) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	o, err := v.sb.Exec(ctx, "sh", []string{"-c", cmd}, ms.WithExecTimeout(timeout))
	if err != nil {
		return Result{}, fmt.Errorf("exec in %s: %w", v.opts.Name, err)
	}
	return Result{Stdout: o.Stdout(), Stderr: o.Stderr(), ExitCode: o.ExitCode()}, nil
}

// CopyIn copies the host file hostPath to guestPath in the guest and sets its
// permissions to mode. The parent directory of guestPath is created.
func (v *VM) CopyIn(ctx context.Context, hostPath, guestPath string, mode os.FileMode) error {
	if err := validateCopyIn(hostPath, guestPath, mode); err != nil {
		return fmt.Errorf("copy in %s: %w", v.opts.Name, err)
	}
	data, err := os.ReadFile(hostPath)
	if err != nil {
		return fmt.Errorf("copy in %s: %w", v.opts.Name, err)
	}
	if _, err := v.exec0(ctx, "mkdir -p "+shQuote(path.Dir(guestPath))); err != nil {
		return err
	}
	if err := v.sb.FS().Write(ctx, guestPath, data); err != nil {
		return fmt.Errorf("copy in %s to %s: %w", v.opts.Name, guestPath, err)
	}
	_, err = v.exec0(ctx, fmt.Sprintf("chmod %o %s", mode.Perm(), shQuote(guestPath)))
	return err
}

// exec0 runs cmd in the guest and fails on a non-zero exit code.
func (v *VM) exec0(ctx context.Context, cmd string) (string, error) {
	r, err := v.Exec(ctx, cmd, 30*time.Second)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("guest command %q in %s: exit %d: %s", cmd, v.opts.Name, r.ExitCode, r.Output())
	}
	return r.Stdout, nil
}

// validateCopyIn reports the first invalid argument of CopyIn.
func validateCopyIn(hostPath, guestPath string, mode os.FileMode) error {
	switch {
	case hostPath == "":
		return errors.New("host path is empty")
	case !strings.HasPrefix(guestPath, "/") || strings.HasSuffix(guestPath, "/"):
		return fmt.Errorf("guest path %q must be an absolute file path", guestPath)
	case mode != mode.Perm():
		return fmt.Errorf("mode %v: only permission bits are allowed", mode)
	}
	return nil
}

// shQuote quotes s for sh.
func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Memory reads MemTotal and MemAvailable from /proc/meminfo in the guest.
func (v *VM) Memory(ctx context.Context) (Mem, error) {
	r, err := v.Exec(ctx, "cat /proc/meminfo", 20*time.Second)
	if err != nil {
		return Mem{}, err
	}
	return parseMeminfo(r.Stdout)
}

// Resize changes the guest memory of the running micro-VM (hot grow).
func (v *VM) Resize(ctx context.Context, memoryMiB uint32) error {
	if _, err := v.sb.Modify(ctx, ms.ModifyOptions{MemoryMiB: memoryMiB}); err != nil {
		return fmt.Errorf("resize %s: %w", v.opts.Name, err)
	}
	if _, err := v.sb.WaitUntilResizedWithTimeout(ctx, 60*time.Second); err != nil {
		return fmt.Errorf("wait resize %s: %w", v.opts.Name, err)
	}
	return nil
}

// HostRSSMiB returns the host resident memory of the micro-VM process.
func (v *VM) HostRSSMiB() (int64, error) {
	return hostmem.TotalRSSMiB("--name " + v.opts.Name + " ")
}

// CreateVolume creates a named volume (name must start with Prefix).
func CreateVolume(ctx context.Context, e *experiment.E, name string) error {
	if !strings.HasPrefix(name, Prefix) {
		return fmt.Errorf("volume %q must start with %q", name, Prefix)
	}
	if _, err := ms.CreateVolume(ctx, name); err != nil {
		return fmt.Errorf("create volume %s: %w", name, err)
	}
	e.Log("created volume name=%s", name)
	return nil
}

// RemoveVolume deletes a named volume.
func RemoveVolume(ctx context.Context, e *experiment.E, name string) error {
	if err := ms.RemoveVolume(ctx, name); err != nil {
		return fmt.Errorf("remove volume %s: %w", name, err)
	}
	e.Log("removed volume name=%s", name)
	return nil
}

// List returns the micro-VMs whose name starts with Prefix.
func List(ctx context.Context, e *experiment.E) ([]Info, error) {
	var out []Info
	var opts []ms.SandboxListOption
	for {
		page, err := ms.ListSandboxesWith(ctx, opts...)
		if err != nil {
			return nil, fmt.Errorf("list micro-VMs: %w", err)
		}
		for _, sb := range page.Sandboxes {
			if !strings.HasPrefix(sb.Name(), Prefix) {
				continue
			}
			st, err := sb.Status(ctx)
			if err != nil {
				e.Debug("status name=%s err=%v", sb.Name(), err)
			}
			out = append(out, Info{Name: sb.Name(), State: string(st)})
		}
		if page.NextCursor == nil {
			return out, nil
		}
		opts = []ms.SandboxListOption{ms.WithListCursor(*page.NextCursor)}
	}
}

// CleanupPrefix removes every micro-VM and volume whose name starts with
// prefix (which must itself start with Prefix). It keeps going after an error
// and returns all of them.
func CleanupPrefix(e *experiment.E, prefix string) error {
	if !strings.HasPrefix(prefix, Prefix) {
		return fmt.Errorf("cleanup prefix %q must start with %q", prefix, Prefix)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var errs []error
	page, err := ms.ListSandboxes(ctx)
	if err != nil {
		return fmt.Errorf("cleanup list: %w", err)
	}
	for _, sb := range page.Sandboxes {
		if !strings.HasPrefix(sb.Name(), prefix) {
			continue
		}
		if err := sb.StopWithTimeout(ctx, 10*time.Second); err != nil {
			e.Debug("cleanup stop name=%s err=%v", sb.Name(), err)
		}
		if err := ms.RemoveSandbox(ctx, sb.Name()); err != nil {
			errs = append(errs, fmt.Errorf("cleanup %s: %w", sb.Name(), err))
			continue
		}
		e.Log("cleanup removed vm name=%s", sb.Name())
	}
	vols, err := ms.ListVolumes(ctx)
	if err != nil {
		return errors.Join(append(errs, fmt.Errorf("cleanup list volumes: %w", err))...)
	}
	for _, v := range vols {
		if !strings.HasPrefix(v.Name(), prefix) {
			continue
		}
		if err := ms.RemoveVolume(ctx, v.Name()); err != nil {
			errs = append(errs, fmt.Errorf("cleanup volume %s: %w", v.Name(), err))
			continue
		}
		e.Log("cleanup removed volume name=%s", v.Name())
	}
	return errors.Join(errs...)
}

// parseMeminfo extracts MemTotal and MemAvailable (kB in the file) as MiB.
func parseMeminfo(s string) (Mem, error) {
	var m Mem
	var found int
	for _, line := range strings.Split(s, "\n") {
		var kb int64
		switch {
		case strings.HasPrefix(line, "MemTotal:"):
			fmt.Sscanf(strings.TrimPrefix(line, "MemTotal:"), "%d", &kb)
			m.TotalMiB, found = kb/1024, found+1
		case strings.HasPrefix(line, "MemAvailable:"):
			fmt.Sscanf(strings.TrimPrefix(line, "MemAvailable:"), "%d", &kb)
			m.AvailableMiB, found = kb/1024, found+1
		}
	}
	if found != 2 {
		return Mem{}, fmt.Errorf("meminfo: MemTotal or MemAvailable missing in %q", s)
	}
	return m, nil
}
