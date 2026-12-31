package sandbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/state"
)

// AgentUID is the uid of the user agent of the managed image.
const AgentUID = 1000

// Ensure takes back the running MicroVM of the environment, starts a stopped
// one, or creates it. routes go to a new MicroVM only: a MicroVM keeps the
// routes of its creation.
func Ensure(ctx context.Context, d state.Dir, spec *config.Spec, run config.Runner, routes []Route) (*Guest, error) {
	if vm, err := msb.Get(ctx, spec.Name); err == nil {
		if vm.IsRunning(ctx) {
			return &Guest{VM: vm}, nil
		}

		vm.Close() //nolint:errcheck // release only
		slog.Info("start the stopped sandbox")

		vm, err := msb.Start(ctx, spec.Name)
		if err != nil {
			return nil, err
		}

		return &Guest{VM: vm}, nil
	} else if !msb.IsNotFound(err) {
		return nil, err
	}

	cfg, err := vmConfig(d, spec, run, routes)
	if err != nil {
		return nil, err
	}

	slog.Info("create the sandbox", "image", cfg.Image)
	// A new sandbox has a new SSH host key: forget the old one.
	os.Remove(d.Path("known_hosts")) //nolint:errcheck // absent is fine

	vm, err := msb.Create(ctx, spec.Name, cfg)
	if err != nil {
		msb.Remove(ctx, spec.Name) //nolint:errcheck // a half-created sandbox is removed

		return nil, err
	}

	// The same host key as the sandbox before it: an ADE keeps its record of the host.
	if err := msb.InstallHostKey(spec.Name, d.Path(state.HostKey)); err != nil {
		slog.Warn("keep the SSH host key", "error", err) // the sandbox works, with a new key
	}

	d.WriteFile(state.SandboxHash, []byte(spec.SandboxHash())) //nolint:errcheck // best effort: no file, no stale mark

	return &Guest{VM: vm}, nil
}

// vmConfig maps the configuration to msb. Everything is denied but the
// declared outbound rules.
func vmConfig(d state.Dir, spec *config.Spec, run config.Runner, routes []Route) (msb.Config, error) {
	img, err := imageRef(d, spec)
	if err != nil {
		return msb.Config{}, err
	}

	mem, err := config.MiB(spec.Sandbox.Resources.Memory)
	if err != nil {
		return msb.Config{}, err
	}

	disk, err := RootDiskMiB(spec.Sandbox.Resources.Disk)
	if err != nil {
		return msb.Config{}, err
	}

	// A dir volume under /home/agent belongs to agent: every image has this
	// user, uid 1000. Provisioner gives the disk volumes to agent.
	mounts, err := Mounts(spec.Name, spec.Sandbox.Workload, &msb.Owner{UID: AgentUID, GID: AgentUID})
	if err != nil {
		return msb.Config{}, err
	}

	env, err := spec.Sandbox.ReadEnv(run)
	if err != nil {
		return msb.Config{}, err
	}

	sec, err := Secrets(spec.Sandbox.Secrets, run)
	if err != nil {
		return msb.Config{}, err
	}

	cfg := msb.Config{
		Image:       img,
		MemoryMiB:   mem,
		CPUs:        uint8(spec.Sandbox.Resources.CPUs), //nolint:gosec // the schema bounds the CPUs
		RootDiskMiB: disk,
		Network:     network(spec),
		Mounts:      mounts,
		Env:         env,
		Secrets:     sec,
		Detached:    true,
	}
	for _, r := range routes {
		cfg.Vsock = append(cfg.Vsock, msb.Route{HostSocket: r.HostSocket, Port: r.Port})
	}

	return cfg, nil
}

// RootDiskMiB is resources.disk in MiB; 0 without it (the msb default).
func RootDiskMiB(size string) (uint32, error) {
	if size == "" {
		return 0, nil
	}

	return config.MiB(size)
}

// imageRef is the msb reference of the image of the sandbox.
func imageRef(d state.Dir, spec *config.Spec) (string, error) {
	if ref := spec.Sandbox.Image.Ref; ref != "" {
		return ref, nil
	}
	// A built image: the CLI wrote its msb reference.
	ref, err := d.Read(state.ImageRef)
	if err != nil {
		return "", fmt.Errorf("no image: run la-boiste start (%w)", err)
	}

	return ref, nil
}

// network is the outbound policy: the declared rules only.
func network(spec *config.Spec) *msb.Network {
	net := &msb.Network{Allow: spec.Allow(), Deny: spec.Deny(), Profiles: spec.Profiles(),
		IsRelaxed: config.Relaxed(spec.Allow(), spec.Sandbox.Strict), HasPrivateDomains: spec.Sandbox.AllowPrivateDomains}
	if len(net.Allow) > 0 || len(net.Profiles) > 0 {
		// Without TLS interception msb 0.8.5 resets HTTPS to an allowed domain.
		net.TLS = &msb.TLS{}
	}

	return net
}

// Status is the status of the MicroVM named name ("running", "stopped"...),
// "absent" when there is none, or "unknown" when msb cannot tell.
func Status(ctx context.Context, name string) string {
	vm, err := msb.Get(ctx, name)
	if err != nil {
		return "absent"
	}
	defer vm.Close() //nolint:errcheck // release only

	st, err := vm.Status(ctx)
	if err != nil {
		return "unknown"
	}

	return st
}

// Uptime is how long the MicroVM named name has run since it booted. ok is
// false when it does not run, or msb does not tell.
func Uptime(ctx context.Context, name string) (d time.Duration, ok bool) {
	vm, err := msb.Get(ctx, name)
	if err != nil {
		return 0, false
	}
	defer vm.Close() //nolint:errcheck // release only

	if !vm.IsRunning(ctx) {
		return 0, false
	}

	d, err = vm.Uptime(ctx)

	return d, err == nil
}

// Stop runs the stop sequence of docs/architecture/lifecycle.md (stopScript) and
// stops the MicroVM named name; the sandbox stays. killed names the processes
// that the sequence killed after the TERM grace. The MicroVM is stopped even
// when a process remains: the error then names the processes. A missing or
// stopped MicroVM is not an error.
func Stop(ctx context.Context, name string) (killed string, err error) {
	vm, err := msb.Get(ctx, name)
	if err != nil {
		if msb.IsNotFound(err) {
			return "", nil
		}

		return "", err
	}
	defer vm.Close() //nolint:errcheck // release only

	if !vm.IsRunning(ctx) {
		return "", nil
	}

	killed, seqErr := stopSequence(ctx, vm)

	return killed, errors.Join(seqErr, vm.Stop(ctx))
}

// Remove stops and removes the sandbox. A missing sandbox is not an error.
func Remove(ctx context.Context, name string) error {
	if _, err := Stop(ctx, name); err != nil {
		return err
	}

	if err := msb.Remove(ctx, name); err != nil && !msb.IsNotFound(err) {
		return err
	}

	return nil
}
