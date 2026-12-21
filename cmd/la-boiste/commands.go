package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// parseFlags parses the flags of a subcommand and rejects extra arguments.
func parseFlags(name string, args []string, maxArgs int, def func(*flag.FlagSet)) ([]string, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if def != nil {
		def(fs)
	}
	if err := fs.Parse(args); err != nil {
		bad, ok := strings.CutPrefix(err.Error(), "flag provided but not defined: ")
		if !ok {
			return nil, usageErr(usageOf(name), err.Error(), "", "")
		}
		var names []string
		fs.VisitAll(func(f *flag.Flag) { names = append(names, "--"+f.Name) })
		bad = "--" + strings.TrimLeft(bad, "-")
		return nil, usageErr(usageOf(name), fmt.Sprintf("unexpected argument '%s' found", bad), bad, similarTip("argument", bad, names))
	}
	if fs.NArg() > maxArgs {
		return nil, usageErr(usageOf(name), fmt.Sprintf("unexpected argument '%s' found", fs.Arg(maxArgs)), fs.Arg(maxArgs), "")
	}
	return fs.Args(), nil
}

// oneOf checks the value of --format.
func oneOf(name, flagName, v string, allowed ...string) error {
	for _, a := range allowed {
		if v == a {
			return nil
		}
	}
	e := usageErr(usageOf(name), fmt.Sprintf("invalid value '%s' for '--%s <%s>'", v, flagName, strings.ToUpper(flagName)), v, similarTip("value", v, allowed))
	e.Extra = "[possible values: " + strings.Join(allowed, ", ") + "]"
	return e
}

func isTerminal() bool { return term.IsTerminal(int(os.Stdin.Fd())) }
