// Command la-boiste is the CLI of la boiste, and the host of its daemon.
//
//	la-boiste [-c FILE] <COMMAND> [NAME] [OPTIONS]
//
// The commands are start, stop, rebuild, build, remove, list, status, plan,
// check, logs, ssh, lock, volume and image. Two are internal: connect (the SSH
// ProxyCommand) and daemon (the process that start spawns).
//
// This package parses the command line, asks the user, and shows the results
// with internal/render. It has no logic of its own: internal/environment,
// internal/diagnostic and the package approval do the work.
package main

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"la-boiste/cmd/la-boiste/approval"

	"la-boiste/internal/render"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run runs the command line and gives the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	var file string

	color := &choice{name: "color", meta: "WHEN", v: "auto", allowed: []string{"auto", "always", "never"}}
	newUI := func() *render.Terminal { return render.New(stdout, stderr, color.v) }
	cobra.EnableCommandSorting = false // the order of the help is the one of newRoot
	b := builder{file: &file, newUI: newUI, allowed: approval.Allowed{}, in: bufio.NewReader(os.Stdin)}
	root := newRoot(b, color)
	root.SetOut(stdout)
	root.SetErr(stderr)
	// --allow-<id> takes an ID that only the plan knows: the flags are taken out
	// before cobra sees them, for the commands that validate.
	if c, _, err := root.Find(args); err == nil && slices.Contains([]string{"start", "build", "rebuild"}, c.Name()) {
		args = takeAllows(args, b.allowed)
	}

	root.SetArgs(args)

	cmd, err := root.ExecuteC()
	if err == nil {
		return 0
	}

	return report(newUI(), flagError(cmd, err))
}

// newRoot is the command line: the root command, its global flags and its
// groups of commands. b.file receives --config, color --color.
func newRoot(b builder, color *choice) *cobra.Command {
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
	pf.StringVarP(b.file, "config", "c", "", "Configuration `FILE` (default: Boistefile, then Boistefile.cue)")
	pf.Var(color, "color", "When to use colours: auto, always or never")
	root.AddGroup(
		&cobra.Group{ID: "env", Title: "Environment:"},
		&cobra.Group{ID: "inspect", Title: "Inspect:"},
		&cobra.Group{ID: "use", Title: "Use:"},
		&cobra.Group{ID: "host", Title: "Host:"},
	)

	root.AddCommand(slices.Concat(b.environmentCommands(), b.inspectCommands(), b.useCommands(), b.hostCommands(), b.internalCommands())...)

	for _, c := range root.Commands() {
		c.DisableFlagsInUseLine = true
	}

	return root
}

// resourceCmd is volume or image, with ls, rm and prune.
func resourceCmd[T any](kind, short, rmUse string, r resource[T], newUI func() *render.Terminal, in *bufio.Reader) *cobra.Command {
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
		RunE: func(c *cobra.Command, args []string) error { return r.rm(c.Context(), newUI(), in, "rm", args, yes) },
	}

	prune := &cobra.Command{
		Use: "prune [OPTIONS]", Short: "Remove the " + kind + "s that no environment uses", Args: cobra.ArbitraryArgs,
		RunE: func(c *cobra.Command, args []string) error { return r.rm(c.Context(), newUI(), in, "prune", args, yes) },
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

// choiceError is the error of a value that is not in the list.
type choiceError struct {
	c *choice
	v string
}

func (e choiceError) Error() string { return "invalid value " + e.v }

// String is the value: pflag.Value.
func (c *choice) String() string { return c.v }

// Type is the word of the value in the help: pflag.Value.
func (c *choice) Type() string { return cmp.Or(c.meta, "FORMAT") }

// Set takes a value of the list, and refuses the others: pflag.Value.
func (c *choice) Set(v string) error {
	if !slices.Contains(c.allowed, v) {
		return choiceError{c, v}
	}

	c.v = v

	return nil
}

// flagError gives the errors of the flags of cobra the look of the others: a
// usage error, exit code 2.
func flagError(c *cobra.Command, err error) error {
	usage := c.UseLine()
	if bc, ok := errors.AsType[choiceError](err); ok {
		if bc.c.name == "color" {
			e := usageErr(usage, "invalid value for '--color <WHEN>'", "", "")
			e.Extra = "[possible values: auto, always, never]"

			return e
		}

		e := usageErr(usage, fmt.Sprintf("invalid value '%s' for '--%s <%s>'", bc.v, bc.c.name, bc.c.Type()), bc.v, similarTip("value", bc.v, bc.c.allowed))
		e.Extra = "[possible values: " + strings.Join(bc.c.allowed, ", ") + "]"

		return e
	}

	if missing, ok := errors.AsType[*pflag.ValueRequiredError](err); ok {
		return usageErr(usage, "flag needs an argument: -"+missing.GetSpecifiedName(), "", "")
	}

	if unknown, ok := errors.AsType[*pflag.NotExistError](err); ok {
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
