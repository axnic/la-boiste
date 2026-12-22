package main

import (
	"bufio"
	"context"
	"log/slog"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
	"la-boiste/internal/runtime/state"
)

// The tree of commands, one method per group of the help. newRoot adds them in
// this order, which is the order of the help and of the suggestions.

// builder makes the commands. They share --config, the terminal and the
// answers of the user.
type builder struct {
	file  *string                 // the value of --config
	newUI func() *render.Terminal // the terminal, made after the flags are parsed (--color)
	// allowed holds the IDs validated by --allow-<id> or by a "y" in the
	// terminal. run fills it from the command line before cobra parses the
	// flags.
	allowed approval.Allowed
	// in reads the answers of the user. It is shared: a second reader would
	// lose what the first one buffered.
	in *bufio.Reader
}

// envAction is the body of a command on one environment. rest holds the
// arguments after the name.
type envAction func(ctx context.Context, env *environment.Environment, u *render.Terminal, rest []string) error

// onEnv is a command on one environment: the one named by its first argument
// (loaded as load says), or the one of --config, or the Boistefile of the
// folder.
func (b builder) onEnv(use, group, short string, load byName, action envAction) *cobra.Command {
	return &cobra.Command{
		Use: use, GroupID: group, Short: short, Args: maxArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			var name string
			if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
				name, args = args[0], args[1:]
			}

			env, err := envFor(*b.file, name, load)
			if err != nil {
				return environmentError(err, name)
			}

			return environmentError(action(c.Context(), env, b.newUI(), args), env.Spec.Name)
		},
	}
}

// environmentCommands change one environment: start, stop, rebuild, build, remove.
func (b builder) environmentCommands() []*cobra.Command {
	start := b.onEnv("start [NAME] [OPTIONS]", "env", "Start the environment (builds, validates, creates the sandbox)", fromFile,
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return b.startCmd(ctx, env, u)
		})
	stop := b.onEnv("stop [NAME]", "env", "Stop the environment", fromFrozen,
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return env.Stop(ctx, feedback{u})
		})
	rebuild := b.onEnv("rebuild [NAME] [OPTIONS]", "env", "Create a new sandbox from rebuilt images", fromFile,
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return b.rebuildCmd(ctx, env, u)
		})

	var all bool

	build := b.onEnv("build [NAME] [OPTIONS]", "env", "Build the missing and stale images, without starting", fromFile,
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return b.buildCmd(ctx, env, u, all)
		})
	build.Flags().BoolVar(&all, "all", false, "Build every image, not only the missing and stale ones")

	remove := b.onEnv("remove [NAME]", "env", "Remove the sandbox, its images and the state", fromFrozen,
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return removeCmd(ctx, env, u)
		})
	remove.Aliases = []string{"rm"}

	for _, c := range []*cobra.Command{start, rebuild, build} {
		c.Long = c.Short + ".\n\nWithout a terminal, the changes to validate are listed with an ID each: give\nthem back with --allow-<id>."
		c.Example = "  la-boiste " + c.Name() + " quickstart --allow-0123456789abcdef"
	}

	return []*cobra.Command{start, stop, rebuild, build, remove}
}

// inspectCommands read without a change: list, status, plan, check, logs.
func (b builder) inspectCommands() []*cobra.Command {
	listFormat := &choice{name: "format", v: "human", allowed: []string{"human", "json"}}

	var quiet bool

	list := &cobra.Command{
		Use: "list [OPTIONS]", Aliases: []string{"ls"}, GroupID: "inspect", Short: "List the environments of the Host", Args: maxArgs(0),
		RunE: func(c *cobra.Command, _ []string) error { return listCmd(c.Context(), b.newUI(), listFormat.v, quiet) },
	}
	list.Flags().Var(listFormat, "format", "Output format: human or json")
	list.Flags().BoolVarP(&quiet, "q", "q", false, "Print the names only")

	statusFormat := &choice{name: "format", v: "human", allowed: []string{"human", "json"}}
	status := b.onEnv("status [NAME] [OPTIONS]", "inspect", "Show the daemon, the sandbox and what is stale", fromFile,
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return statusCmd(ctx, env, u, statusFormat.v)
		})
	status.Flags().Var(statusFormat, "format", "Output format: human or json")

	check := &cobra.Command{
		Use: "check", GroupID: "inspect", Short: "Check the configuration and the Host", Args: maxArgs(0),
		RunE: func(c *cobra.Command, _ []string) error { return checkCmd(c.Context(), b.newUI(), *b.file) },
	}
	logs := passThrough(b.onEnv("logs [NAME] [OPTIONS]", "inspect", "Show the log of the daemon", fromFrozen,
		func(_ context.Context, env *environment.Environment, _ *render.Terminal, rest []string) error {
			return logsCmd(env, rest)
		}))
	logs.Long = "Show the log of the daemon. The options go to tail."
	logs.Example = "  la-boiste logs quickstart -f"

	return []*cobra.Command{list, status, b.planCommand(), check, logs}
}

// planCommand shows the plan, as text or as a diagram.
func (b builder) planCommand() *cobra.Command {
	format := &choice{name: "format", v: "human", allowed: []string{"human", "mermaid", "svg"}}

	var dark, light, all bool

	plan := b.onEnv("plan [NAME] [OPTIONS]", "inspect", "Show what start would change", fromFile,
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return planCmd(ctx, env, u, format.v, dark, light, all)
		})
	plan.Long = "Show what start would change: the changes since the last start, or all of it\nwith --all. --format mermaid or svg draws them as a diagram."
	plan.Example = "  la-boiste plan --all\n  la-boiste plan --format svg --dark > plan.svg"
	plan.Flags().Var(format, "format", "Output format: human, mermaid or svg")
	plan.Flags().BoolVar(&dark, "dark", false, "Draw the diagram for a dark background")
	plan.Flags().BoolVar(&light, "light", false, "Draw the diagram for a light background")
	plan.Flags().BoolVar(&all, "all", false, "Show all of the plan, not only the changes")

	return plan
}

// useCommands work in a running environment: ssh, lock.
func (b builder) useCommands() []*cobra.Command {
	ssh := passThrough(b.onEnv("ssh [NAME] [-- CMD]", "use", "Open a shell, or run one command, in the sandbox", fromFrozen,
		func(_ context.Context, env *environment.Environment, _ *render.Terminal, rest []string) error {
			return sshCmd(env, rest)
		}))
	ssh.Example = "  la-boiste ssh\n  la-boiste ssh quickstart -- uname -a"

	var update bool

	lock := b.onEnv("lock [OPTIONS]", "use", `Resolve the "auto" host keys of Boistefile.lock`, fromFile,
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return lockCmd(ctx, env, u, update)
		})
	lock.Args = maxArgs(0)
	lock.Flags().BoolVar(&update, "update", false, "Resolve the keys already in Boistefile.lock again")

	return []*cobra.Command{ssh, lock}
}

// hostCommands work on what the environments leave on the Host: volume, image.
func (b builder) hostCommands() []*cobra.Command {
	volume := b.hostCmd(hostKind{
		name: "volume", short: "List or remove the volumes (ls, rm, prune)", rmUse: "la-boiste volume rm <NAME>... [OPTIONS]",
		ls: volumeLs, remove: b.removeVolumes, asks: true,
	})
	volume.Aliases = []string{"vol"}
	image := b.hostCmd(hostKind{
		name: "image", short: "List or remove the images built by la-boiste (ls, rm, prune)", rmUse: "la-boiste image rm <IMAGE|NAME>...",
		ls: imageLs, remove: removeImages,
	})

	return []*cobra.Command{volume, image}
}

// internalCommands are hidden: connect is the SSH ProxyCommand, daemon the
// process that start spawns.
func (b builder) internalCommands() []*cobra.Command {
	connect := b.onEnv("connect", "", "The SSH ProxyCommand of an environment", fromFile,
		func(_ context.Context, env *environment.Environment, _ *render.Terminal, _ []string) error {
			return connectCmd(env)
		})
	connect.Hidden, connect.Args = true, cobra.ArbitraryArgs
	connectBody := connect.RunE // its arguments are ignored: it takes no name
	connect.RunE = func(c *cobra.Command, _ []string) error { return connectBody(c, nil) }
	daemon := &cobra.Command{
		Use: "daemon <STATE_DIR>", Hidden: true, DisableFlagParsing: true, Short: "The process of start",
		PersistentPreRun: func(*cobra.Command, []string) {}, // the daemon handles its signals
		RunE: func(_ *cobra.Command, args []string) error {
			slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

			dir := state.Dir(args[0])

			return environment.RunDaemon(dir, approval.Runner(dir))
		},
	}

	return []*cobra.Command{connect, daemon}
}

// passThrough makes c give its arguments to another program (tail, ssh): it
// parses no flag, but -h and --help still show its help.
func passThrough(c *cobra.Command) *cobra.Command {
	c.Args, c.DisableFlagParsing = cobra.ArbitraryArgs, true
	body := c.RunE
	c.RunE = func(c *cobra.Command, args []string) error {
		if slices.Contains(args, "-h") || slices.Contains(args, "--help") {
			return c.Help()
		}

		return body(c, args)
	}

	return c
}
