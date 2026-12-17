package lab

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path"
	"strconv"
	"strings"
	"time"

	smolvm "github.com/smol-machines/smolvm-sdk/smolvm-go"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/internal/hostmem"
)

// Prefix starts the name of every micro-VM and volume created by the lab.
const Prefix = "lb-"

// ServerCommand starts the smolvm server the SDK talks to.
const ServerCommand = "smolvm serve start --listen 127.0.0.1:8080"

// DefaultImage is the guest image used when Options.Image is empty. The
// SMOL_IMAGE environment variable overrides it (for example a local rootfs
// path, to avoid Docker Hub rate limits).
var DefaultImage = envOr("SMOL_IMAGE", "alpine")

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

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
	AllowOnly    []string          // outbound limited to these destinations (IP or CIDR only for smol)
	Env          map[string]string // guest environment, applied on every Exec
}

// Validate reports the first invalid field of o.
func (o Options) Validate() error {
	switch {
	case !strings.HasPrefix(o.Name, Prefix):
		return fmt.Errorf("name %q must start with %q", o.Name, Prefix)
	case o.MaxMemoryMiB != 0:
		// SDK gap: smolvm --mem is the only memory setting (it is the ceiling), there is no separate maximum.
		return fmt.Errorf("MaxMemoryMiB: %w (smolvm has a single --mem value)", ErrUnsupported)
	case len(o.Vsock) > 0:
		// SDK gap: no vsock route in the SDK; the CLI only offers --ssh-agent.
		return fmt.Errorf("Vsock: %w (use the CLI --ssh-agent)", ErrUnsupported)
	case o.NoNetwork && len(o.AllowOnly) > 0:
		return errors.New("NoNetwork and AllowOnly are mutually exclusive")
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
	m    *smolvm.Machine
}

// Client returns an SDK client for the local smolvm server. If the server does
// not answer, the error text is exactly the command to run in another terminal.
func Client(e *experiment.E) (*smolvm.Client, error) {
	c := smolvm.NewClient("")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	h, err := c.Health(ctx)
	if err != nil {
		e.Debug("smolvm server not reachable url=%s err=%v", c.BaseURL(), err)
		return nil, errors.New(ServerCommand)
	}
	e.Debug("smolvm server version=%s", h.Version)
	return c, nil
}

// Ready checks that the smolvm server answers.
func Ready(_ context.Context, e *experiment.E) error {
	_, err := Client(e)
	return err
}

// Create builds and starts a micro-VM.
func Create(ctx context.Context, e *experiment.E, o Options) (*VM, error) {
	if err := o.Validate(); err != nil {
		return nil, fmt.Errorf("create: %w", err)
	}
	if o.Image == "" {
		o.Image = DefaultImage
	}
	if _, err := Client(e); err != nil {
		return nil, err
	}
	cfg := smolvm.Config{Name: o.Name, Image: o.Image, MemoryMB: int(o.MemoryMiB), CPUs: int(o.CPUs), Network: !o.NoNetwork}
	for _, m := range o.Mounts {
		if m.Named {
			// SDK gap: MountSpec only has host directories. Named volumes exist in the CLI
			// (-v NAME:/path) but are Linux-only and need the mighty volume engine.
			return nil, fmt.Errorf("create %s: named volume %q: %w", o.Name, m.Source, ErrUnsupported)
		}
		cfg.Mounts = append(cfg.Mounts, smolvm.MountSpec{Source: m.Source, Target: m.Target, Readonly: m.ReadOnly})
	}
	for _, p := range o.Ports {
		cfg.Ports = append(cfg.Ports, smolvm.PortSpec{Host: int(p.Host), Guest: int(p.Guest)})
	}
	for _, d := range o.AllowOnly {
		// SDK gap: egress allow-list takes CIDRs only, no domain names.
		cidr, err := toCIDR(d)
		if err != nil {
			return nil, fmt.Errorf("create %s: destination %q: %w", o.Name, d, ErrUnsupported)
		}
		cfg.AllowedCidrs = append(cfg.AllowedCidrs, cidr)
	}
	start := time.Now()
	m, err := smolvm.CreateMachine(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", o.Name, err)
	}
	e.Log("created vm name=%s duration_ms=%d", o.Name, time.Since(start).Milliseconds())
	return &VM{e: e, opts: o, m: m}, nil
}

// toCIDR turns an IP or a CIDR into a CIDR.
func toCIDR(s string) (string, error) {
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.String(), nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return "", err
	}
	return netip.PrefixFrom(a, a.BitLen()).String(), nil
}

// Name returns the name of the micro-VM.
func (v *VM) Name() string { return v.opts.Name }

// Stop stops the micro-VM, keeping its disk.
func (v *VM) Stop(ctx context.Context) error {
	if err := v.m.Stop(ctx); err != nil {
		return fmt.Errorf("stop %s: %w", v.opts.Name, err)
	}
	return nil
}

// Start starts a stopped micro-VM again.
func (v *VM) Start(ctx context.Context) error {
	// Not Machine.Start: after Stop it would try to create the machine again.
	if _, err := v.m.Client.StartMachine(ctx, v.opts.Name); err != nil {
		return fmt.Errorf("start %s: %w", v.opts.Name, err)
	}
	return nil
}

// Delete stops (best effort) and removes the micro-VM.
func (v *VM) Delete(ctx context.Context) error {
	if err := v.m.Stop(ctx); err != nil {
		v.e.Debug("stop before delete name=%s err=%v", v.opts.Name, err)
	}
	if _, err := v.m.Client.DeleteMachine(ctx, v.opts.Name, true); err != nil {
		return fmt.Errorf("delete %s: %w", v.opts.Name, err)
	}
	return nil
}

// Exec runs cmd with "sh -c" in the guest and gives up after timeout.
func (v *VM) Exec(ctx context.Context, cmd string, timeout time.Duration) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	secs := int((timeout + time.Second - 1) / time.Second)
	// SDK gap: no environment at creation, so it is sent with every exec.
	r, err := v.m.Exec(ctx, []string{"sh", "-c", cmd}, smolvm.ExecOptions{Env: v.opts.Env, Timeout: secs})
	if err != nil {
		return Result{}, fmt.Errorf("exec in %s: %w", v.opts.Name, err)
	}
	return Result{Stdout: r.Stdout, Stderr: r.Stderr, ExitCode: r.ExitCode}, nil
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
	if _, err := v.m.UploadFile(ctx, guestPath, data); err != nil {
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

// Resize changes the guest memory of the running micro-VM (hot grow only).
func (v *VM) Resize(ctx context.Context, memoryMiB uint32) error {
	// SDK gap: ResizeMachine only handles disks; memory goes through the CLI.
	out, err := exec.CommandContext(ctx, "smolvm", "machine", "resize", "--name", v.opts.Name, "--mem", strconv.FormatUint(uint64(memoryMiB), 10)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("resize %s: %w: %s", v.opts.Name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// HostRSSMiB returns the host resident memory of the micro-VM process.
func (v *VM) HostRSSMiB() (int64, error) {
	pid, err := v.HostPID()
	if err != nil {
		return 0, err
	}
	return hostmem.RSSMiBOfPID(pid)
}

// HostPID returns the PID of the host process that runs the micro-VM. The
// smolvm command line does not carry the machine name, so the PID comes from
// the server (MachineInfo.PID).
func (v *VM) HostPID() (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, err := Client(v.e)
	if err != nil {
		return 0, err
	}
	ms, err := c.ListMachines(ctx)
	if err != nil {
		return 0, fmt.Errorf("list micro-VMs: %w", err)
	}
	for _, m := range ms {
		if m.Name == v.opts.Name {
			if m.PID == nil || *m.PID <= 0 {
				return 0, fmt.Errorf("micro-VM %s has no host process (state %s)", m.Name, m.State)
			}
			return *m.PID, nil
		}
	}
	return 0, fmt.Errorf("micro-VM %s not found", v.opts.Name)
}

// CreateVolume is not supported: see the SDK gap in Create.
func CreateVolume(_ context.Context, _ *experiment.E, name string) error {
	// SDK gap: no volume API (REST: POST /api/v1/volumes/named is not wrapped; Linux-only feature).
	return fmt.Errorf("create volume %s: %w", name, ErrUnsupported)
}

// RemoveVolume is not supported: see CreateVolume.
func RemoveVolume(_ context.Context, _ *experiment.E, name string) error {
	return fmt.Errorf("remove volume %s: %w", name, ErrUnsupported)
}

// List returns the micro-VMs whose name starts with Prefix.
func List(ctx context.Context, e *experiment.E) ([]Info, error) {
	c, err := Client(e)
	if err != nil {
		return nil, err
	}
	ms, err := c.ListMachines(ctx)
	if err != nil {
		return nil, fmt.Errorf("list micro-VMs: %w", err)
	}
	var out []Info
	for _, m := range ms {
		if strings.HasPrefix(m.Name, Prefix) {
			out = append(out, Info{Name: m.Name, State: string(m.State)})
		}
	}
	return out, nil
}

// CleanupPrefix removes every micro-VM whose name starts with prefix (which
// must itself start with Prefix). Volumes are not managed by this tool's lab.
// It keeps going after an error and returns all of them.
func CleanupPrefix(e *experiment.E, prefix string) error {
	if !strings.HasPrefix(prefix, Prefix) {
		return fmt.Errorf("cleanup prefix %q must start with %q", prefix, Prefix)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	c, err := Client(e)
	if err != nil {
		return err
	}
	ms, err := c.ListMachines(ctx)
	if err != nil {
		return fmt.Errorf("cleanup list: %w", err)
	}
	var errs []error
	for _, m := range ms {
		if !strings.HasPrefix(m.Name, prefix) {
			continue
		}
		if _, err := c.StopMachine(ctx, m.Name); err != nil {
			e.Debug("cleanup stop name=%s err=%v", m.Name, err)
		}
		if _, err := c.DeleteMachine(ctx, m.Name, true); err != nil {
			errs = append(errs, fmt.Errorf("cleanup %s: %w", m.Name, err))
			continue
		}
		e.Log("cleanup removed vm name=%s", m.Name)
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
