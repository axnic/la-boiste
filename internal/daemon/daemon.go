// Package daemon keeps the MicroVM of one environment running, and stops it.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/internal/config"
	"la-boiste/internal/netrule"
	"la-boiste/internal/secrets"
	"la-boiste/internal/state"
)

// StopErrorFile, in the state directory, holds why the last stop sequence failed
// (a process remained). The daemon writes it before it exits; `stop` reads it.
const StopErrorFile = "stop-error"

// StopReportFile holds the names of the processes that the stop sequence
// killed after the TERM grace. `stop` prints it on stderr and removes it.
const StopReportFile = "stop-report"

// maxLifetime is the longest life of a MicroVM that the runtime accepts.
const maxLifetime = 183 * 24 * time.Hour

// Run is the daemon. It holds the lock, creates or takes back the MicroVM
// every second, and writes "ready" once it runs.
//
// SIGUSR1 runs the stop sequence and exits (la-boiste stop). SIGTERM and
// SIGINT exit and leave the MicroVM running: the next daemon takes it back.
//
// svcs are the services of the environment (registry proxy, SSH agent filter,
// MCP aggregator); bin is the lbguest program. Their host sockets open before
// the MicroVM is created, and they are provisioned each time it (re)starts.
func Run(d state.Dir, spec *config.Spec, svcs []Service, bin []byte) error {
	if err := d.Lock(); err != nil {
		return err
	}
	os.Remove(d.F(state.Ready))
	ctx := context.Background()
	var routes []Route
	for _, sv := range svcs {
		r, err := sv.Start(ctx)
		if err != nil {
			return fmt.Errorf("service %s: %w", sv.Name(), err)
		}
		routes = append(routes, r...)
		defer sv.Close()
	}
	restart := true // true until one provisioning succeeds
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT, syscall.SIGUSR1)
	log := slog.Default()
	log.Info("daemon starts", "env", spec.Name)
	if g := spec.Sandbox.Image.Mise; g != nil && g.Git != nil && g.Git.Sign != nil {
		// The daemon keeps the environment of the CLI that started it (ssh/connect: the caller's).
		_, set := os.LookupEnv("SSH_AUTH_SOCK")
		log.Info("signing key declared", "SSH_AUTH_SOCK set", set)
	}

	for {
		sb, err := ensure(ctx, d, spec, routes)
		if err == nil {
			g := &Guest{SB: sb, Binary: bin}
			if len(svcs) > 0 {
				err = g.InstallBinary(ctx)
			}
			for _, sv := range svcs {
				if err != nil {
					break
				}
				if err = sv.Provision(ctx, g, restart); err != nil {
					err = fmt.Errorf("provision %s: %w", sv.Name(), err)
				}
			}
			restart = restart && err != nil
		}
		if err != nil {
			log.Warn("sandbox not ready", "err", err)
			os.Remove(d.F(state.Ready))
		} else if !d.Exists(state.Ready) {
			os.WriteFile(d.F(state.Ready), []byte(fmt.Sprint(os.Getpid())), 0o600) //nolint:errcheck // the CLI polls it
			log.Info("ready")
		}
		// Watch the MicroVM while it runs.
		for err == nil && running(ctx, spec.Name) {
			select {
			case s := <-sig:
				return exit(ctx, d, spec, s, sb)
			case <-time.After(time.Second):
			}
		}
		if sb != nil {
			sb.Close() //nolint:errcheck // release only
		}
		if err == nil {
			log.Warn("sandbox stopped: start it again")
			os.Remove(d.F(state.Ready))
		}
		select {
		case s := <-sig:
			return exit(ctx, d, spec, s, nil)
		case <-time.After(time.Second):
		}
	}
}

func exit(ctx context.Context, d state.Dir, spec *config.Spec, s os.Signal, sb *ms.Sandbox) error {
	os.Remove(d.F(state.Ready))
	if sb != nil {
		sb.Close() //nolint:errcheck // release only
	}
	slog.Info("signal", "signal", s)
	if s == syscall.SIGUSR1 {
		// The CLI waits for the exit of the daemon: it reads the failure here.
		os.Remove(d.F(StopErrorFile))
		os.Remove(d.F(StopReportFile))
		err := Stop(ctx, spec.Name)
		if k := Killed(); k != "" {
			os.WriteFile(d.F(StopReportFile), []byte(k+"\n"), 0o600) //nolint:errcheck // best effort
		}
		if err != nil {
			slog.Error("stop failed", "err", err)
			os.WriteFile(d.F(StopErrorFile), []byte(err.Error()+"\n"), 0o600) //nolint:errcheck // best effort
		}
		return err
	}
	return nil
}

func running(ctx context.Context, name string) bool {
	sb, err := ms.GetSandbox(ctx, name)
	if err != nil {
		return false
	}
	defer sb.Close() //nolint:errcheck // release only
	st, err := sb.Status(ctx)
	return err == nil && strings.EqualFold(string(st), "running")
}

// ensure takes back the running MicroVM, starts a stopped one, or creates it.
func ensure(ctx context.Context, d state.Dir, spec *config.Spec, routes []Route) (*ms.Sandbox, error) {
	if sb, err := ms.GetSandbox(ctx, spec.Name); err == nil {
		if st, _ := sb.Status(ctx); strings.EqualFold(string(st), "running") {
			return sb, nil
		}
		sb.Close() //nolint:errcheck // release only
		slog.Info("start the stopped sandbox")
		return ms.StartSandboxDetached(ctx, spec.Name)
	} else if !strings.Contains(strings.ToLower(err.Error()), "not found") {
		return nil, err
	}
	opts, err := options(d, spec, routes)
	if err != nil {
		return nil, err
	}
	slog.Info("create the sandbox", "image", opts.image)
	// A new sandbox has a new SSH host key: forget the old one.
	os.Remove(d.F("known_hosts"))
	sb, err := ms.CreateSandbox(ctx, spec.Name, opts.list...)
	if err != nil {
		ms.RemoveSandbox(ctx, spec.Name) //nolint:errcheck // a half-created sandbox is removed
		return sb, err
	}
	d.WriteFile(state.SandboxHash, []byte(spec.SandboxHash())) //nolint:errcheck // best effort: no file, no stale mark
	return sb, nil
}

type opts struct {
	image string
	list  []ms.SandboxOption
}

// options maps the configuration to msb. Everything is denied but the declared
// outbound rules.
func options(d state.Dir, spec *config.Spec, routes []Route) (opts, error) {
	img := spec.Sandbox.Image.Ref
	if img == "" { // a built image: the CLI wrote its msb reference
		b, err := os.ReadFile(d.F(state.ImageRef))
		if err != nil {
			return opts{}, fmt.Errorf("no image: run la-boiste start (%w)", err)
		}
		img = strings.TrimSpace(string(b))
	}
	mem, err := config.MiB(spec.Sandbox.Resources.Memory)
	if err != nil {
		return opts{}, err
	}
	net := &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny, HTTP: &ms.HTTPConfig{}}
	allow := spec.Allow()
	if len(allow) > 0 {
		// Without TLS interception msb 0.8.5 resets HTTPS to an allowed domain.
		net.TLS = &ms.TLSConfig{}
	}
	net.Rules = netrule.Rules(allow)
	mounts := map[string]ms.MountConfig{}
	for path, m := range spec.Sandbox.Mounts {
		if m.Kind == "file" { // mcp worker: ro bind of one Host file
			fm, err := secrets.Mounts(spec.Name, map[string]config.Volume{path: m})
			if err != nil {
				return opts{}, err
			}
			mounts[path] = fm[path]
			continue
		}
		kind, size := ms.VolumeKindDir, uint32(0)
		if m.Kind == "disk" {
			kind = ms.VolumeKindDisk
			if size, err = config.MiB(m.Size); err != nil {
				return opts{}, err
			}
		}
		mo := ms.MountOptions{Readonly: m.Mode == "ro"}
		if kind == ms.VolumeKindDir && strings.HasPrefix(path, "/home/agent/") {
			// A dir volume under /home/agent belongs to agent (every image has it, uid 1000) (disk volumes: provision).
			mo.Owner = &ms.MountOwner{UID: AgentUID, GID: AgentUID}
		}
		mounts[path] = ms.Mount.NamedWith(spec.Name+"_"+m.Name, mo,
			ms.NamedVolumeOptions{Mode: ms.NamedVolumeEnsureExists, Kind: kind, SizeMiB: size})
	}
	env := map[string]string{}
	for k, val := range spec.Sandbox.Env {
		v, err := val.Read()
		if err != nil {
			return opts{}, fmt.Errorf("env %s: %w", k, err)
		}
		env[k] = v
	}
	o := []ms.SandboxOption{ms.WithImage(img), ms.WithRegistryAnonymous(), ms.WithMemory(mem),
		ms.WithCPUs(uint8(spec.Sandbox.Resources.CPUs)), ms.WithNetwork(net), ms.WithMaxDuration(maxLifetime),
		ms.WithDetached()}
	if len(mounts) > 0 {
		o = append(o, ms.WithMounts(mounts))
	}
	if len(env) > 0 {
		o = append(o, ms.WithEnv(env))
	}
	if sec, err := secrets.Entries(spec.Sandbox.Secrets); err != nil { // mcp worker: msb secrets
		return opts{}, err
	} else if len(sec) > 0 {
		o = append(o, ms.WithSecrets(sec...))
	}
	var vr []ms.VsockRoute
	for _, r := range routes {
		vr = append(vr, ms.VsockRoute{HostSocket: r.HostSocket, Port: r.Port, SocketType: ms.VsockSocketTypeStream})
	}
	if len(vr) > 0 {
		o = append(o, ms.WithVsock(vr...))
	}
	return opts{img, o}, nil
}

// Stop runs the stop sequence of docs/daemon/reference.md and keeps the
// sandbox (stop.go). The MicroVM is stopped even when a process remains: the
// error then names the processes.
func Stop(ctx context.Context, name string) error {
	sb, err := ms.GetSandbox(ctx, name)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			return nil
		}
		return err
	}
	defer sb.Close() //nolint:errcheck // release only
	if st, _ := sb.Status(ctx); !strings.EqualFold(string(st), "running") {
		return nil
	}
	seqErr := stopSequence(ctx, sb)
	if err := sb.Stop(ctx); err != nil {
		return errors.Join(seqErr, err)
	}
	_, err = sb.WaitUntilStopped(ctx)
	return errors.Join(seqErr, err)
}

// Remove stops and removes the sandbox. A missing sandbox is not an error.
func Remove(ctx context.Context, name string) error {
	if err := Stop(ctx, name); err != nil {
		return err
	}
	if err := ms.RemoveSandbox(ctx, name); err != nil && !strings.Contains(strings.ToLower(err.Error()), "not found") {
		return err
	}
	return nil
}

// Status is the status of the sandbox, or "absent".
func Status(ctx context.Context, name string) string {
	sb, err := ms.GetSandbox(ctx, name)
	if err != nil {
		return "absent"
	}
	defer sb.Close() //nolint:errcheck // release only
	st, err := sb.Status(ctx)
	if err != nil {
		return "unknown"
	}
	return strings.ToLower(string(st))
}
