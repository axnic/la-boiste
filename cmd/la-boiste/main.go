// Command la-boiste is the CLI of la boiste, and the host of its daemon.
//
//	la-boiste [-c file] check|start|stop|status|ssh|logs|remove
//
// Internal: connect (the SSH ProxyCommand) and daemon (the process of start).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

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
		fail(u, &ui.Error{Msg: strings.TrimPrefix(err.Error(), "flag provided but not defined: -") + " is not an option", Usage: usageOf(""), Code: 2})
	}
	if *mode != "auto" && *mode != "always" && *mode != "never" {
		fail(ui.New(os.Stdout, os.Stderr, "auto"), &ui.Error{Msg: "invalid value for '--color <WHEN>'", Extra: "[possible values: auto, always, never]", Usage: usageOf(""), Code: 2})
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
			fail(u, &ui.Error{Msg: fmt.Sprintf("unrecognized subcommand '%s'", cmd), Word: cmd, Tip: similarTip("subcommand", cmd, commandNames()), Usage: usageOf(""), Code: 2})
		}
		cmd = c
	}
	for _, a := range args {
		if a == "--help" || a == "-h" {
			fmt.Fprintf(u.Out, "%s\n\n%s %s\n", describe(cmd), u.Pen.S("1;33", "Usage:"), u.Pen.UsageLine(usageOf(cmd)))
			return
		}
	}
	switch cmd {
	case "list":
		fail(u, list(u, args))
		return
	case "check":
		fail(u, checkCmd(u, *file, args))
		return
	case "volume":
		fail(u, volumeCmd(u, args))
		return
	case "image":
		fail(u, imageCmd(u, args))
		return
	}
	name, args := takeName(cmd, args)
	var env *environment
	if name != "" {
		if *file != "" {
			fail(u, usageError{"a name and --config together: give one"})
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
		fail(u, env.start(args))
	case "stop":
		_, err := parseFlags("stop", args, 0, nil)
		fail(u, err)
		fail(u, env.stopCmd())
	case "status":
		fail(u, env.status(args))
	case "ssh":
		fail(u, env.ssh(args))
	case "build":
		fail(u, env.build(args))
	case "rebuild":
		fail(u, env.rebuild(args))
	case "logs":
		fail(u, env.logs(args))
	case "remove":
		_, err := parseFlags("remove", args, 0, nil)
		fail(u, err)
		fail(u, env.remove())
	case "lock":
		fail(u, env.lock(args))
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

// fail prints the error and exits: 3 when the user must validate, 2 for a usage
// error, 1 for the others.
func fail(u *ui.UI, err error) {
	if err == nil {
		return
	}
	var nu *needsUser
	if errors.As(err, &nu) {
		fmt.Fprint(u.Err, nu.render(isAgent()))
		os.Exit(3)
	}
	if errors.As(err, new(silentError)) {
		os.Exit(1)
	}
	fmt.Fprint(u.Err, ui.RenderError(u.ErrPen, err))
	var ce *ui.Error
	if errors.As(err, &ce) {
		os.Exit(ce.Code)
	}
	var ue usageError
	if errors.As(err, &ue) {
		os.Exit(2)
	}
	os.Exit(1)
}

// isAgent reports an AI agent: LB_AGENT=1, or the variable of a known agent.
func isAgent() bool {
	for _, v := range []string{"LB_AGENT", "CLAUDECODE", "AI_AGENT", "GEMINI_CLI", "CURSOR_AGENT", "CODEX_SANDBOX"} {
		if os.Getenv(v) != "" {
			return true
		}
	}
	return false
}
