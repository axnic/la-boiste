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

// envFor loads the environment of a command: by its name, or from --config, or
// from the Boistefile of the folder. stop, remove, logs and ssh read the frozen
// copy of the last start: they work when the file moved or is gone.
func envFor(file, name, cmd string) (*environment.Environment, error) {
	if name != "" {
		if file != "" {
			return nil, badUsage("a name and --config together: give one")
		}
		switch cmd {
		case "stop", "remove", "logs", "ssh":
			return environment.FrozenByName(name)
		}
		return environment.ByName(name)
	}
	if file == "" {
		f, err := discover()
		if err != nil {
			return nil, err
		}
		file = f
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	return environment.Load(abs)
}

// discover finds the configuration of the current folder: Boistefile, then
// Boistefile.cue. --config chooses any other file.
func discover() (string, error) {
	for _, n := range []string{"Boistefile", "Boistefile.cue"} {
		if _, err := os.Stat(n); err == nil {
			return n, nil
		}
	}
	return "", cliError("no Boistefile or Boistefile.cue in this folder", "", "go to the folder of the environment, use '--config <FILE>', or run 'la-boiste list' to see the environments already started on this Host")
}

func startCmd(ctx context.Context, env *environment.Environment, u *render.Terminal) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}
	v := validation{env: env, u: u, cmd: "start", withChanges: true}
	if err := v.validate(func() []environment.Build { return env.PendingBuilds(false) }); err != nil {
		return err
	}
	return env.Start(ctx, feedback{u})
}

func rebuildCmd(ctx context.Context, env *environment.Environment, u *render.Terminal) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}
	v := validation{env: env, u: u, cmd: "rebuild", withChanges: true}
	if err := v.validate(env.RebuildTargets); err != nil {
		return err
	}
	return env.Rebuild(ctx, feedback{u})
}

// buildCmd builds the images and starts nothing: the next start uses them.
func buildCmd(ctx context.Context, env *environment.Environment, u *render.Terminal, all bool) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}
	v := validation{env: env, u: u, cmd: "build"}
	if err := v.validate(func() []environment.Build { return env.PendingBuilds(all) }); err != nil {
		return err
	}
	result, err := env.Build(ctx, feedback{u}, all)
	if err != nil {
		return err
	}
	pronoun := "them"
	if result.Built+result.Skipped == 1 {
		pronoun = "it"
	}
	fmt.Fprintf(u.Out, "\n%s built, %d up to date. la-boiste start uses %s.\n", u.Pen.S("1;32", fmt.Sprintf("%d image(s)", result.Built)), result.Skipped, pronoun)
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
			fmt.Fprintln(u.Out, s.Name)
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
