// Package daemon keeps the MicroVM of one environment running, and stops it.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
)

// StopErrorFile, in the state directory, holds why the last stop sequence failed
// (a process remained). The daemon writes it before it exits; `stop` reads it.
const StopErrorFile = "stop-error"

// StopReportFile holds the names of the processes that the stop sequence
// killed after the TERM grace. `stop` prints it on stderr and removes it.
const StopReportFile = "stop-report"

// Run is the daemon. It holds the lock, creates or takes back the MicroVM
// every second, and writes "ready" once it runs.
//
// SIGUSR1 runs the stop sequence and exits (la-boiste stop). SIGTERM and
// SIGINT exit and leave the MicroVM running: the next daemon takes it back.
//
// svcs are the services of the environment (registry proxy, SSH agent filter,
// MCP aggregator); bin is the lbguest program. Their host sockets open before
// the MicroVM is created, and they are provisioned each time it (re)starts.
func Run(d state.Dir, spec *config.Spec, run config.Runner, svcs []Service, bin []byte) error {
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
		sb, err := ensure(ctx, d, spec, run, routes)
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

func exit(ctx context.Context, d state.Dir, spec *config.Spec, s os.Signal, sb *msb.Sandbox) error {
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
	sb, err := msb.Get(ctx, name)
	if err != nil {
		return false
	}
	defer sb.Close() //nolint:errcheck // release only
	return sb.IsRunning(ctx)
}

// ensure takes back the running MicroVM, starts a stopped one, or creates it.
func ensure(ctx context.Context, d state.Dir, spec *config.Spec, run config.Runner, routes []Route) (*msb.Sandbox, error) {
	if sb, err := msb.Get(ctx, spec.Name); err == nil {
		if sb.IsRunning(ctx) {
			return sb, nil
		}
		sb.Close() //nolint:errcheck // release only
		slog.Info("start the stopped sandbox")
		return msb.Start(ctx, spec.Name)
	} else if !msb.IsNotFound(err) {
		return nil, err
	}
	cfg, err := vmConfig(d, spec, run, routes)
	if err != nil {
		return nil, err
	}
	slog.Info("create the sandbox", "image", cfg.Image)
	// A new sandbox has a new SSH host key: forget the old one.
	os.Remove(d.F("known_hosts"))
	sb, err := msb.Create(ctx, spec.Name, cfg)
	if err != nil {
		msb.Remove(ctx, spec.Name) //nolint:errcheck // a half-created sandbox is removed
		return nil, err
	}
	d.WriteFile(state.SandboxHash, []byte(spec.SandboxHash())) //nolint:errcheck // best effort: no file, no stale mark
	return sb, nil
}

// vmConfig maps the configuration to msb. Everything is denied but the
// declared outbound rules.
func vmConfig(d state.Dir, spec *config.Spec, run config.Runner, routes []Route) (msb.Config, error) {
	img := spec.Sandbox.Image.Ref
	if img == "" { // a built image: the CLI wrote its msb reference
		ref, err := state.ReadTrim(d.F(state.ImageRef))
		if err != nil {
			return msb.Config{}, fmt.Errorf("no image: run la-boiste start (%w)", err)
		}
		img = ref
	}
	mem, err := config.MiB(spec.Sandbox.Resources.Memory)
	if err != nil {
		return msb.Config{}, err
	}
	net := &msb.Network{Allow: spec.Allow()}
	if len(net.Allow) > 0 {
		// Without TLS interception msb 0.8.5 resets HTTPS to an allowed domain.
		net.TLS = &msb.TLS{}
	}
	// A dir volume under /home/agent belongs to agent (every image has it, uid 1000) (disk volumes: provision).
	mounts, err := sandbox.Mounts(spec.Name, spec.Sandbox.Workload, &msb.Owner{UID: AgentUID, GID: AgentUID})
	if err != nil {
		return msb.Config{}, err
	}
	env, err := spec.Sandbox.ReadEnv(run)
	if err != nil {
		return msb.Config{}, err
	}
	sec, err := sandbox.Secrets(spec.Sandbox.Secrets, run)
	if err != nil {
		return msb.Config{}, err
	}
	cfg := msb.Config{
		Image:     img,
		MemoryMiB: mem,
		CPUs:      uint8(spec.Sandbox.Resources.CPUs), //nolint:gosec // the schema bounds the CPUs
		Network:   net,
		Mounts:    mounts,
		Env:       env,
		Secrets:   sec,
		Detached:  true,
	}
	for _, r := range routes {
		cfg.Vsock = append(cfg.Vsock, msb.Route{HostSocket: r.HostSocket, Port: r.Port})
	}
	return cfg, nil
}

// Stop runs the stop sequence of docs/daemon/reference.md and keeps the
// sandbox (stop.go). The MicroVM is stopped even when a process remains: the
// error then names the processes.
func Stop(ctx context.Context, name string) error {
	sb, err := msb.Get(ctx, name)
	if err != nil {
		if msb.IsNotFound(err) {
			return nil
		}
		return err
	}
	defer sb.Close() //nolint:errcheck // release only
	if !sb.IsRunning(ctx) {
		return nil
	}
	seqErr := stopSequence(ctx, sb)
	return errors.Join(seqErr, sb.Stop(ctx))
}

// Remove stops and removes the sandbox. A missing sandbox is not an error.
func Remove(ctx context.Context, name string) error {
	if err := Stop(ctx, name); err != nil {
		return err
	}
	if err := msb.Remove(ctx, name); err != nil && !msb.IsNotFound(err) {
		return err
	}
	return nil
}

// Status is the status of the sandbox, or "absent".
func Status(ctx context.Context, name string) string {
	sb, err := msb.Get(ctx, name)
	if err != nil {
		return "absent"
	}
	defer sb.Close() //nolint:errcheck // release only
	st, err := sb.Status(ctx)
	if err != nil {
		return "unknown"
	}
	return st
}
