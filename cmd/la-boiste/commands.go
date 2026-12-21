package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"golang.org/x/term"

	"la-boiste/internal/ui"
)

// usageError is a wrong command line: exit code 2.
type usageError struct{ msg string }

func (u usageError) Error() string { return u.msg }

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
			return nil, &ui.Error{Msg: err.Error(), Usage: usageOf(name), Code: 2}
		}
		var names []string
		fs.VisitAll(func(f *flag.Flag) { names = append(names, "--"+f.Name) })
		bad = "--" + strings.TrimLeft(bad, "-")
		return nil, &ui.Error{Msg: fmt.Sprintf("unexpected argument '%s' found", bad), Word: bad, Tip: similarTip("argument", bad, names), Usage: usageOf(name), Code: 2}
	}
	if fs.NArg() > maxArgs {
		return nil, &ui.Error{Msg: fmt.Sprintf("unexpected argument '%s' found", fs.Arg(maxArgs)), Word: fs.Arg(maxArgs), Usage: usageOf(name), Code: 2}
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
	return &ui.Error{Msg: fmt.Sprintf("invalid value '%s' for '--%s <%s>'", v, flagName, strings.ToUpper(flagName)), Word: v,
		Extra: "[possible values: " + strings.Join(allowed, ", ") + "]", Tip: similarTip("value", v, allowed), Usage: usageOf(name), Code: 2}
}

func isTerminal() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// opensHTTPS reports whether a rule lets the host be reached on port 443/tcp.
func opensHTTPS(rules []string, host string) bool {
	for _, r := range rules {
		if strings.HasSuffix(r, "/udp") {
			continue
		}
		t, port, hasPort := strings.Cut(r, ":")
		if hasPort && port != "443" {
			continue
		}
		if t == host || strings.HasPrefix(t, "*.") && strings.HasSuffix(host, t[1:]) {
			return true
		}
	}
	return false
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
