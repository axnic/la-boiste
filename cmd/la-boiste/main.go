// Command la-boiste is the CLI of la boiste, and the host of its daemon.
//
//	la-boiste [-c file] check|start|stop|status|ssh|logs|remove
//
// Internal: connect (the SSH ProxyCommand) and daemon (the process of start).
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
	"la-boiste/internal/runtime/state"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run runs the command line and gives the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	var file string
	color := &choice{name: "color", meta: "WHEN", v: "auto", allowed: []string{"auto", "always", "never"}}
	newUI := func() *render.Terminal { return render.New(stdout, stderr, color.v) }
	cobra.EnableCommandSorting = false // the order of the help is the one of newRoot
	root := newRoot(&file, color, newUI)
	root.SetOut(stdout)
	root.SetErr(stderr)
	// --allow-<id> takes an ID that only the plan knows: the flags are taken out
	// before cobra sees them, for the commands that validate.
	if c, _, err := root.Find(args); err == nil && slices.Contains([]string{"start", "build", "rebuild"}, c.Name()) {
		args = takeAllows(args)
	}
	root.SetArgs(args)
	cmd, err := root.ExecuteC()
	if err == nil {
		return 0
	}
	return report(newUI(), flagError(cmd, err))
}

func newRoot(file *string, color *choice, newUI func() *render.Terminal) *cobra.Command {
	root := &cobra.Command{
		Use:   "la-boiste [OPTIONS] <COMMAND>",
		Short: "Run AI coding agents in a MicroVM sandbox",
		Long: `la-boiste: run AI coding agents in a MicroVM sandbox.

The commands on one environment take its <NAME>: la-boiste stop quickstart.
Without a name, they use --config, or the Boistefile of the folder.`,
		Args:                       cobra.ArbitraryArgs,
		SilenceErrors:              true,
		SilenceUsage:               true,
		TraverseChildren:           true,
		DisableFlagsInUseLine:      true,
		SuggestionsMinimumDistance: 2,
		CompletionOptions:          cobra.CompletionOptions{DisableDefaultCmd: true},
		// Ctrl-C and TERM cancel the calls to the daemon. The first one gives the
		// signals back, so that a second one stops what does not look at the context.
		PersistentPreRun: func(c *cobra.Command, _ []string) {
			ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
			context.AfterFunc(ctx, stop)
			c.SetContext(ctx)
		},
		RunE: func(c *cobra.Command, args []string) error {
			if len(args) == 0 {
				c.SetOut(c.ErrOrStderr())
				c.Help() //nolint:errcheck // the help goes to the terminal
				return silentError{2}
			}
			return unknownSub(c, args[0])
		},
	}
	pf := root.PersistentFlags()
	pf.StringVarP(file, "config", "c", "", "Configuration `FILE` (default: Boistefile, then Boistefile.cue)")
	pf.Var(color, "color", "When to use colours: auto, always or never")
	root.AddGroup(
		&cobra.Group{ID: "env", Title: "Environment:"},
		&cobra.Group{ID: "inspect", Title: "Inspect:"},
		&cobra.Group{ID: "use", Title: "Use:"},
		&cobra.Group{ID: "host", Title: "Host:"},
	)

	// onEnv is a command on one environment: the one named by its first argument,
	// or the one of --config, or the Boistefile of the folder.
	onEnv := func(use, group, short string, body func(ctx context.Context, env *environment.Environment, u *render.Terminal, rest []string) error) *cobra.Command {
		return &cobra.Command{
			Use: use, GroupID: group, Short: short, Args: maxArgs(1),
			RunE: func(c *cobra.Command, args []string) error {
				var name string
				if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
					name, args = args[0], args[1:]
				}
				env, err := envFor(*file, name, c.Name())
				if err != nil {
					return environmentError(err, name)
				}
				return environmentError(body(c.Context(), env, newUI(), args), env.Spec.Name)
			},
		}
	}

	var allowAll bool
	start := onEnv("start [NAME] [OPTIONS]", "env", "Start the environment (builds, validates, creates the sandbox)",
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return startCmd(ctx, env, u)
		})
	stop := onEnv("stop [NAME]", "env", "Stop the environment",
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return env.Stop(ctx, feedback{u})
		})
	rebuild := onEnv("rebuild [NAME] [OPTIONS]", "env", "Create a new sandbox from rebuilt images",
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return rebuildCmd(ctx, env, u)
		})
	build := onEnv("build [NAME] [OPTIONS]", "env", "Build the missing and stale images, without starting",
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return buildCmd(ctx, env, u, allowAll)
		})
	build.Flags().BoolVar(&allowAll, "all", false, "Build every image, not only the missing and stale ones")
	remove := onEnv("remove [NAME]", "env", "Remove the sandbox, its images and the state",
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return removeCmd(ctx, env, u)
		})
	remove.Aliases = []string{"rm"}
	for _, c := range []*cobra.Command{start, rebuild, build} {
		c.Long = c.Short + ".\n\nWithout a terminal, the changes to validate are listed with an ID each: give\nthem back with --allow-<id>."
		c.Example = "  la-boiste " + c.Name() + " quickstart --allow-0123456789abcdef"
	}

	format := &choice{name: "format", v: "human", allowed: []string{"human", "json"}}
	var quiet bool
	list := &cobra.Command{
		Use: "list [OPTIONS]", Aliases: []string{"ls"}, GroupID: "inspect", Short: "List the environments of the Host", Args: maxArgs(0),
		RunE: func(c *cobra.Command, _ []string) error { return listCmd(c.Context(), newUI(), format.v, quiet) },
	}
	list.Flags().Var(format, "format", "Output format: human or json")
	list.Flags().BoolVarP(&quiet, "q", "q", false, "Print the names only")

	statusFormat := &choice{name: "format", v: "human", allowed: []string{"human", "json"}}
	status := onEnv("status [NAME] [OPTIONS]", "inspect", "Show the daemon, the sandbox and what is stale",
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return statusCmd(ctx, env, u, statusFormat.v)
		})
	status.Flags().Var(statusFormat, "format", "Output format: human or json")

	planFormat := &choice{name: "format", v: "human", allowed: []string{"human", "mermaid", "svg"}}
	var dark, light, planAll bool
	plan := onEnv("plan [NAME] [OPTIONS]", "inspect", "Show what start would change",
		func(_ context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return planCmd(env, u, planFormat.v, dark, light, planAll)
		})
	plan.Long = "Show what start would change: the changes since the last start, or all of it\nwith --all. --format mermaid or svg draws them as a diagram."
	plan.Example = "  la-boiste plan --all\n  la-boiste plan --format svg --dark > plan.svg"
	plan.Flags().Var(planFormat, "format", "Output format: human, mermaid or svg")
	plan.Flags().BoolVar(&dark, "dark", false, "Draw the diagram for a dark background")
	plan.Flags().BoolVar(&light, "light", false, "Draw the diagram for a light background")
	plan.Flags().BoolVar(&planAll, "all", false, "Show all of the plan, not only the changes")

	check := &cobra.Command{
		Use: "check", GroupID: "inspect", Short: "Check the configuration and the Host", Args: maxArgs(0),
		RunE: func(c *cobra.Command, _ []string) error { return checkCmd(c.Context(), newUI(), *file) },
	}

	// logs and ssh give their arguments to tail and ssh: they parse no flag.
	passThrough := func(c *cobra.Command) *cobra.Command {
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
	logs := passThrough(onEnv("logs [NAME] [OPTIONS]", "inspect", "Show the log of the daemon",
		func(_ context.Context, env *environment.Environment, _ *render.Terminal, rest []string) error {
			return logsCmd(env, rest)
		}))
	logs.Long = "Show the log of the daemon. The options go to tail."
	logs.Example = "  la-boiste logs quickstart -f"
	ssh := passThrough(onEnv("ssh [NAME] [-- CMD]", "use", "Open a shell, or run one command, in the sandbox",
		func(_ context.Context, env *environment.Environment, _ *render.Terminal, rest []string) error {
			return sshCmd(env, rest)
		}))
	ssh.Example = "  la-boiste ssh\n  la-boiste ssh quickstart -- uname -a"

	var update bool
	lock := onEnv("lock [OPTIONS]", "use", `Resolve the "auto" host keys of Boistefile.lock`,
		func(ctx context.Context, env *environment.Environment, u *render.Terminal, _ []string) error {
			return lockCmd(ctx, env, u, update)
		})
	lock.Args = maxArgs(0)
	lock.Flags().BoolVar(&update, "update", false, "Resolve the keys already in Boistefile.lock again")

	volume := resourceCmd("volume", "List or remove the volumes (ls, rm, prune)", "la-boiste volume rm <NAME>... [OPTIONS]", volumeRes, newUI)
	volume.Aliases = []string{"vol"}
	image := resourceCmd("image", "List or remove the images built by la-boiste (ls, rm, prune)", "la-boiste image rm <IMAGE|NAME>...", imageRes, newUI)

	// Internal commands.
	connect := onEnv("connect", "", "The SSH ProxyCommand of an environment",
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

	root.AddCommand(start, stop, rebuild, build, remove, list, status, plan, check, logs, ssh, volume, image, lock, connect, daemon)
	for _, c := range root.Commands() {
		c.DisableFlagsInUseLine = true
	}
	return root
}

// resourceCmd is volume or image, with ls, rm and prune.
func resourceCmd[T any](kind, short, rmUse string, r resource[T], newUI func() *render.Terminal) *cobra.Command {
	parent := &cobra.Command{
		Use: kind + " <COMMAND>", GroupID: "host", Short: short, Args: cobra.ArbitraryArgs,
		SuggestionsMinimumDistance: 2, DisableFlagsInUseLine: true,
		RunE: func(c *cobra.Command, args []string) error {
			if len(args) == 0 {
				return usageErr(c.UseLine(), "a subcommand is required: ls, rm or prune", "", "")
			}
			return unknownSub(c, args[0])
		},
	}
	format := &choice{name: "format", v: "human", allowed: []string{"human", "json"}}
	var quiet, yes bool
	ls := &cobra.Command{
		Use: "ls [OPTIONS]", Aliases: []string{"list"}, Short: "List the " + kind + "s", Args: maxArgs(0),
		RunE: func(c *cobra.Command, _ []string) error { return r.ls(c.Context(), newUI(), format.v, quiet) },
	}
	ls.Flags().Var(format, "format", "Output format: human or json")
	ls.Flags().BoolVarP(&quiet, "q", "q", false, "Print the names only")
	rm := &cobra.Command{
		Use: strings.TrimPrefix(rmUse, "la-boiste "+kind+" "), Aliases: []string{"remove"}, Short: "Remove " + kind + "s", Args: cobra.ArbitraryArgs,
		RunE: func(c *cobra.Command, args []string) error { return r.rm(c.Context(), newUI(), "rm", args, yes) },
	}
	prune := &cobra.Command{
		Use: "prune [OPTIONS]", Short: "Remove the " + kind + "s that no environment uses", Args: cobra.ArbitraryArgs,
		RunE: func(c *cobra.Command, args []string) error { return r.rm(c.Context(), newUI(), "prune", args, yes) },
	}
	if r.confirm {
		for _, c := range []*cobra.Command{rm, prune} {
			c.Flags().BoolVarP(&yes, "y", "y", false, "Remove without asking")
		}
	}
	for _, c := range []*cobra.Command{ls, rm, prune} {
		c.DisableFlagsInUseLine = true
		parent.AddCommand(c)
	}
	return parent
}

// maxArgs refuses more than n positional arguments.
func maxArgs(n int) cobra.PositionalArgs {
	return func(c *cobra.Command, args []string) error {
		if len(args) > n {
			return usageErr(c.UseLine(), fmt.Sprintf("unexpected argument '%s' found", args[n]), args[n], "")
		}
		return nil
	}
}

// unknownSub refuses an unknown subcommand of c, with the similar ones.
func unknownSub(c *cobra.Command, name string) error {
	return usageErr(c.UseLine(), fmt.Sprintf("unrecognized subcommand '%s'", name), name, tipFor("subcommand", c.SuggestionsFor(name)))
}

// choice is the value of a flag from a fixed list: --format, --color.
type choice struct {
	name, meta, v string // meta: the word of the value in the help; "" for FORMAT
	allowed       []string
}

// badChoice is the error of a value that is not in the list.
type badChoice struct {
	c *choice
	v string
}

func (b badChoice) Error() string { return "invalid value " + b.v }

func (c *choice) String() string { return c.v }
func (c *choice) Type() string   { return cmp.Or(c.meta, "FORMAT") }
func (c *choice) Set(v string) error {
	if !slices.Contains(c.allowed, v) {
		return badChoice{c, v}
	}
	c.v = v
	return nil
}

// flagError gives the errors of the flags of cobra the look of the others: a
// usage error, exit code 2.
func flagError(c *cobra.Command, err error) error {
	usage := c.UseLine()
	var bc badChoice
	var missing *pflag.ValueRequiredError
	var unknown *pflag.NotExistError
	switch {
	case errors.As(err, &bc):
		if bc.c.name == "color" {
			e := usageErr(usage, "invalid value for '--color <WHEN>'", "", "")
			e.Extra = "[possible values: auto, always, never]"
			return e
		}
		e := usageErr(usage, fmt.Sprintf("invalid value '%s' for '--%s <%s>'", bc.v, bc.c.name, bc.c.Type()), bc.v, similarTip("value", bc.v, bc.c.allowed))
		e.Extra = "[possible values: " + strings.Join(bc.c.allowed, ", ") + "]"
		return e
	case errors.As(err, &missing):
		return usageErr(usage, "flag needs an argument: -"+missing.GetSpecifiedName(), "", "")
	case errors.As(err, &unknown):
		bad := "--" + unknown.GetSpecifiedName()
		var names []string // the flags of the command only, as before cobra
		c.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
			if f.Name != "help" {
				names = append(names, "--"+f.Name)
			}
		})
		return usageErr(usage, fmt.Sprintf("unexpected argument '%s' found", bad), bad, similarTip("argument", bad, names))
	}
	return err
}
