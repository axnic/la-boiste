package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// The commands on one environment. Each one validates with the user when it
// must, calls internal/environment, and shows the result.

// byName says how a command loads an environment that it gets by its name.
type byName int

const (
	// fromFile loads the configuration file recorded at the last start: the
	// command works with the current configuration.
	fromFile byName = iota
	// fromFrozen loads the frozen copy of the last start: the command works
	// when the file moved or is gone (stop, remove, logs, ssh).
	fromFrozen
)

// envFor loads the environment of a command: by its name (as load says), or
// from --config, or from the Boistefile of the folder.
func envFor(file, name string, load byName) (*environment.Environment, error) {
	if name != "" {
		if file != "" {
			return nil, badUsage("a name and --config together: give one")
		}

		if load == fromFrozen {
			return environment.FrozenByName(name)
		}

		return environment.ByName(name)
	}

	_, abs, err := configFile(file)
	if err != nil {
		return nil, err
	}

	return environment.Load(abs)
}

// configFile is the configuration file of a command without a name: file
// (--config), or the one of the current folder, Boistefile then
// Boistefile.cue. It returns the file as given and its absolute path.
func configFile(file string) (given, abs string, err error) {
	if file == "" {
		file, err = discover()
		if err != nil {
			return "", "", err
		}
	}

	abs, err = filepath.Abs(file)
	if err != nil {
		return "", "", fmt.Errorf("find %s: %w", file, err)
	}

	return file, abs, nil
}

// discover finds the configuration of the current folder.
func discover() (string, error) {
	for _, n := range []string{"Boistefile", "Boistefile.cue"} {
		if _, err := os.Stat(n); err == nil {
			return n, nil
		}
	}

	return "", cliError("no Boistefile or Boistefile.cue in this folder", "", "go to the folder of the environment, use '--config <FILE>', or run 'la-boiste list' to see the environments already started on this Host")
}

func (b builder) startCmd(ctx context.Context, env *environment.Environment, u *render.Terminal) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}

	run, err := b.validate(env, u, "start", true, func(env *environment.Environment) []environment.Build { return env.PendingBuilds(false) })
	if err != nil {
		return err
	}

	return env.WithRunner(run).Start(ctx, feedback{u})
}

func (b builder) rebuildCmd(ctx context.Context, env *environment.Environment, u *render.Terminal) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}

	run, err := b.validate(env, u, "rebuild", true, (*environment.Environment).RebuildTargets)
	if err != nil {
		return err
	}

	return env.WithRunner(run).Rebuild(ctx, feedback{u})
}

// buildCmd builds the images and starts nothing: the next start uses them.
func (b builder) buildCmd(ctx context.Context, env *environment.Environment, u *render.Terminal, all bool) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}

	run, err := b.validate(env, u, "build", false, func(env *environment.Environment) []environment.Build { return env.PendingBuilds(all) })
	if err != nil {
		return err
	}

	result, err := env.WithRunner(run).Build(ctx, feedback{u}, all)
	if err != nil {
		return err
	}

	render.Built(u, result)

	return nil
}

func removeCmd(ctx context.Context, env *environment.Environment, u *render.Terminal) error {
	steps, err := env.Remove(ctx)

	lines := make([]render.Step, 0, len(steps))
	for _, s := range steps {
		lines = append(lines, render.EnvironmentStep(s))
	}

	u.Steps(lines...)

	return err
}

func statusCmd(ctx context.Context, env *environment.Environment, u *render.Terminal, format string) error {
	s := env.Status(ctx)
	if format == "json" {
		return u.JSON(s)
	}

	render.Status(u, s)

	return nil
}

func listCmd(ctx context.Context, u *render.Terminal, format string, quiet bool) error {
	summaries := environment.List(ctx)

	switch {
	case quiet:
		for _, s := range summaries {
			u.Info(s.Name)
		}

		return nil
	case format == "json":
		return u.JSON(summaries)
	}

	render.List(u, summaries)

	return nil
}

func lockCmd(ctx context.Context, env *environment.Environment, u *render.Terminal, update bool) error {
	if len(env.Spec.KnownHosts()) == 0 {
		u.Info("no knownHosts in the file: nothing to resolve")

		return nil
	}

	if err := env.Lock(ctx, feedback{u}, update); err != nil {
		return err
	}

	u.Info("Boistefile.lock is up to date (la-boiste lock --update resolves again)")

	return nil
}
