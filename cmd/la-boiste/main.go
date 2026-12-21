// Command la-boiste is the CLI of la boiste, and the host of its daemon.
//
//	la-boiste [-c file] check|start|stop|status|ssh|logs|remove
//
// Internal: connect (the SSH ProxyCommand) and daemon (the process of start).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"la-boiste/internal/state"
	"la-boiste/internal/ui"
)

func main() {
	file := new(string)
	flag.StringVar(file, "config", "", "configuration file (default: Boistefile, then Boistefile.cue)")
	flag.StringVar(file, "c", "", "same as --config")
	mode := flag.String("color", "auto", "auto, always or never")
	flag.CommandLine.SetOutput(io.Discard)
	flag.Usage = func() {}
	if err := flag.CommandLine.Parse(os.Args[1:]); err != nil {
		u := ui.New(os.Stdout, os.Stderr, *mode)
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(u.Out, helpText(u.Pen))
			return
		}
		fail(u, usageErr(usageOf(""), strings.TrimPrefix(err.Error(), "flag provided but not defined: -")+" is not an option", "", ""))
	}
	if *mode != "auto" && *mode != "always" && *mode != "never" {
		e := usageErr(usageOf(""), "invalid value for '--color <WHEN>'", "", "")
		e.Extra = "[possible values: auto, always, never]"
		fail(ui.New(os.Stdout, os.Stderr, "auto"), e)
	}
	u := ui.New(os.Stdout, os.Stderr, *mode)
	if flag.NArg() == 0 {
		fmt.Fprint(u.Err, helpText(u.ErrPen))
		os.Exit(2)
	}
	cmd, args := flag.Arg(0), flag.Args()[1:]
	switch cmd {
	case "daemon": // internal: la-boiste daemon <state dir>
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
		fail(u, runDaemon(state.Dir(args[0])))
		return
	case "help":
		fmt.Fprint(u.Out, helpText(u.Pen))
		return
	case "connect":
	default:
		c := canonical(cmd)
		if c == "" {
			fail(u, usageErr(usageOf(""), fmt.Sprintf("unrecognized subcommand '%s'", cmd), cmd, similarTip("subcommand", cmd, commandNames())))
		}
		cmd = c
	}
	for _, a := range args {
		if a == "--help" || a == "-h" {
			fmt.Fprintf(u.Out, "%s\n\n%s %s\n", describe(cmd), u.Pen.S("1;33", "Usage:"), u.Pen.UsageLine(usageOf(cmd)))
			return
		}
	}
	// Ctrl-C and TERM cancel the calls to the daemon. The first one gives the
	// signals back, so that a second one stops what does not look at the context.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop)
	defer stop()
	switch cmd {
	case "list":
		fail(u, list(ctx, u, args))
		return
	case "check":
		fail(u, checkCmd(u, *file, args))
		return
	case "volume":
		fail(u, volumeCmd(ctx, u, args))
		return
	case "image":
		fail(u, imageCmd(ctx, u, args))
		return
	}
	name, args := takeName(cmd, args)
	var env *environment
	if name != "" {
		if *file != "" {
			fail(u, badUsage("a name and --config together: give one"))
		}
		var err error
		env, err = byName(name, cmd)
		fail(u, err)
	} else {
		if *file == "" {
			f, err := discover()
			fail(u, err)
			*file = f
		}
		abs, err := filepath.Abs(*file)
		fail(u, err)
		env, err = load(abs)
		fail(u, err)
	}
	env.ui, env.rep = u, u
	switch cmd {
	case "plan":
		fail(u, env.plan(args))
	case "start":
		fail(u, env.start(ctx, args))
	case "stop":
		_, err := parseFlags("stop", args, 0, nil)
		fail(u, err)
		fail(u, env.stopCmd(ctx))
	case "status":
		fail(u, env.status(ctx, args))
	case "ssh":
		fail(u, env.ssh(args))
	case "build":
		fail(u, env.build(ctx, args))
	case "rebuild":
		fail(u, env.rebuild(ctx, args))
	case "logs":
		fail(u, env.logs(args))
	case "remove":
		_, err := parseFlags("remove", args, 0, nil)
		fail(u, err)
		fail(u, env.remove(ctx))
	case "lock":
		fail(u, env.lock(ctx, args))
	case "connect":
		fail(u, env.connect())
	}
}

// takeName takes the name of an environment from the arguments of a command that
// works on one: the first argument, when it is not a flag.
func takeName(cmd string, args []string) (string, []string) {
	switch cmd {
	case "start", "stop", "remove", "status", "build", "rebuild", "plan", "logs", "ssh":
		if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
			return args[0], args[1:]
		}
	}
	return "", args
}
