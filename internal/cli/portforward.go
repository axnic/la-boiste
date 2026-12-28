package cli

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/runtime/state"
)

// port-forward opens ports of the sandbox on the Host: it becomes ssh. Its
// subcommands read what is open (ps of the Host) and what can be (netstat of
// the sandbox).

func newPortForwardCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "port-forward [NAME] [HOST_PORT:]PORT...",
		GroupID: "use",
		Short:   "Open a port of the sandbox on localhost of the Host",
		Long:    "Open a port of the sandbox on localhost of the Host, until you stop the command (Ctrl-C).",
		Example: "  la-boiste port-forward 5173                   # localhost:5173 of the Host\n" +
			"  la-boiste port-forward quickstart 8080:80 5432",
		Args: cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			var name []string
			if _, _, ok := parseForward(args[0]); !ok && len(args) > 1 { // one argument is a port
				name, args = args[:1], args[1:]
			}

			return a.forward(name, args)
		},
		ValidArgsFunction: a.completeForward,
	}
	cmd.AddCommand(a.orForward(newPortListCmd(a)), a.orForward(newPortFindCmd(a)))

	return cmd
}

// forward opens the ports of args. name is the NAME of the sandbox, or empty
// for the one of the folder.
func (a *app) forward(name, args []string) error {
	// The ports first: a bad one is a usage error, with or without a sandbox.
	options, lines, err := forwards(args)
	if err != nil {
		return err
	}

	env, _, err := a.environment(name, fromFrozen)
	if err != nil {
		return err
	}

	for _, l := range lines {
		a.ui().Warn(l) // on stderr, as all that is not output of a command
	}

	return runSSH(env, options)
}

// orForward lets a sandbox have the name of a subcommand. A subcommand takes a
// NAME at most, and ports always follow the NAME: with a port as its first
// argument, the name of the subcommand is the name of the sandbox.
func (a *app) orForward(cmd *cobra.Command) *cobra.Command {
	body := cmd.RunE
	cmd.Args = cobra.ArbitraryArgs
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			if _, _, ok := parseForward(args[0]); ok {
				return a.forward([]string{cmd.CalledAs()}, args)
			}
		}

		if err := maxArgs(1)(cmd, args); err != nil {
			return err
		}

		return body(cmd, args)
	}

	return cmd
}

func newPortListCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "list [NAME]",
		Aliases:           []string{"ls"},
		Short:             "List the ports that are open now",
		ValidArgsFunction: completeEnvironments,
		RunE: func(cmd *cobra.Command, args []string) error {
			names := environment.Names()

			if len(args) == 1 {
				env, _, err := a.environment(args, fromFrozen)
				if err != nil {
					return err
				}

				names = []string{env.Spec.Name}
			}

			// The processes of the Host are the record: nothing to keep up to date,
			// and a port of "ssh -L" shows too.
			ps, err := exec.CommandContext(cmd.Context(), "ps", "-axo", "pid=,args=").Output()
			if err != nil {
				return fmt.Errorf("list the processes of the Host: %w", err)
			}

			configs := map[string]string{}

			for _, name := range names {
				dir, err := state.Open(name)
				if err != nil {
					return err
				}

				configs[name] = dir.Path(state.SSHConfig)
			}

			rows := openForwards(string(ps), configs)
			if len(rows) == 0 {
				a.ui().Warn("No port is open")

				return nil
			}

			a.table("SANDBOX\tHOST\tPORT\tPID", rows)

			return nil
		},
	}
}

func newPortFindCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "find [NAME]",
		Short:             "List the processes that listen on localhost in the sandbox",
		ValidArgsFunction: completeEnvironments,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFrozen)
			if err != nil {
				return err
			}

			found, err := listeners(cmd.Context(), env)
			if err != nil {
				return err
			}

			if len(found) == 0 {
				a.ui().Warn("No process listens on localhost in the sandbox")

				return nil
			}

			rows := make([]string, len(found))
			for i, l := range found {
				rows[i] = fmt.Sprintf("%d\t%s", l.port, l.process)
			}

			a.table("PORT\tPROCESS", rows)

			return nil
		},
	}
}

// table prints the header and the rows, in columns that tabs separate.
func (a *app) table(header string, rows []string) {
	var b strings.Builder

	w := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, header+"\n"+strings.Join(rows, "\n")) // a strings.Builder does not fail
	_ = w.Flush()

	a.ui().Info(strings.TrimSuffix(b.String(), "\n"))
}

// A listener is a port of the sandbox that "localhost" reaches.
type listener struct {
	port    uint64
	process string // "node (pid 1072)", or "-" for a process of another user
}

// listeners asks the sandbox. A stopped sandbox starts, as with ssh.
func listeners(ctx context.Context, env *environment.Environment) ([]listener, error) {
	argv := sshArgv(env.Dir.Path(state.SSHConfig), env.Spec.Name, []string{"--", "netstat", "-lntp"})

	var stderr strings.Builder

	c := exec.CommandContext(ctx, argv[0], argv[1:]...)
	c.Stderr = &stderr

	out, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("read the ports of the sandbox: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	return parseNetstat(string(out)), nil
}

// parseNetstat reads the output of "netstat -lntp", one listener for each
// port, by port. An address of one network interface is not on localhost.
func parseNetstat(out string) []listener {
	var all []listener

	for line := range strings.Lines(out) {
		f := strings.Fields(line)
		if len(f) < 7 || !strings.HasPrefix(f[0], "tcp") || f[5] != "LISTEN" {
			continue
		}

		i := strings.LastIndex(f[3], ":")
		host, p := f[3][:max(i, 0)], f[3][i+1:]

		port, err := strconv.ParseUint(p, 10, 16)
		if err != nil || !onLocalhost(host) {
			continue
		}

		process := "-"
		// The sandbox chooses the name: it goes to the terminal and to the shell.
		if pid, name, ok := strings.Cut(unsafeInName.ReplaceAllString(strings.Join(f[6:], " "), "?"), "/"); ok {
			process = fmt.Sprintf("%s (pid %s)", name, pid)
		}

		all = append(all, listener{port, process})
	}

	// A known process first: a port can have an IPv4 and an IPv6 line.
	slices.SortStableFunc(all, func(a, b listener) int {
		return cmp.Or(cmp.Compare(a.port, b.port), cmp.Compare(b.process, a.process))
	})

	return slices.CompactFunc(all, func(a, b listener) bool { return a.port == b.port })
}

// unsafeInName is what a process name must not give to a terminal or a shell.
var unsafeInName = regexp.MustCompile(`[^A-Za-z0-9 ._+:@/-]`)

// forwardFlag is a "-L" of ssh, alone or after other flags ("-NL").
var forwardFlag = regexp.MustCompile(`\s-[A-Za-z]*L\s*(\S+)`)

// openForwards gives one row for each port that an ssh of ps opens with the
// SSH configuration of a sandbox. configs is that file, by sandbox.
func openForwards(ps string, configs map[string]string) []string {
	var rows []string

	for _, name := range slices.Sorted(maps.Keys(configs)) {
		for line := range strings.Lines(ps) {
			pid, args, _ := strings.Cut(strings.TrimSpace(line), " ")
			args, _, _ = strings.Cut(args, " -- ") // the rest is a command of the sandbox

			if !strings.Contains(args, "-F "+configs[name]+" ") {
				continue
			}

			for _, m := range forwardFlag.FindAllStringSubmatch(args, -1) {
				// [bind:]port:host:hostport
				if f := strings.Split(m[1], ":"); len(f) == 3 || len(f) == 4 {
					rows = append(rows, fmt.Sprintf("%s\tlocalhost:%s\t%s\t%s", name, f[len(f)-3], f[len(f)-1], pid))
				}
			}
		}
	}

	return rows
}

// completeForward completes the arguments of port-forward: the NAME, then the
// ports that listen in the sandbox, each with its process. A completion starts
// no sandbox.
func (a *app) completeForward(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	var choices, name []string

	if len(args) == 0 {
		for _, n := range environment.Names() {
			choices = append(choices, n+"\tsandbox")
		}
	} else if _, _, ok := parseForward(args[0]); !ok {
		name, args = args[:1], args[1:]
	}

	choices = append(choices, a.portChoices(cmd.Context(), name, args, toComplete)...)
	choices = slices.DeleteFunc(choices, func(c string) bool { return !strings.HasPrefix(c, toComplete) })

	return choices, cobra.ShellCompDirectiveNoFileComp
}

// forwards gives the options of ssh for the ports of port-forward, and one line
// for the user for each port.
func forwards(args []string) (options, lines []string, err error) {
	if len(args) == 0 {
		return nil, nil, badUsage("no port: give [HOST_PORT:]PORT")
	}

	// -N: no shell. A port of the Host that is in use stops the command.
	options = []string{"-N", "-o", "ExitOnForwardFailure=yes"}

	for _, arg := range args {
		host, port, ok := parseForward(arg)
		if !ok {
			return nil, nil, badUsage(fmt.Sprintf("%q is not a port: give [HOST_PORT:]PORT, from 1 to 65535", arg))
		}

		options = append(options, "-L", fmt.Sprintf("localhost:%d:localhost:%d", host, port))
		lines = append(lines, fmt.Sprintf("localhost:%d is port %d of the sandbox", host, port))
	}

	return options, lines, nil
}

// parseForward reads "PORT" or "HOST_PORT:PORT".
func parseForward(arg string) (host, port uint64, ok bool) {
	h, p, hasHost := strings.Cut(arg, ":")
	if !hasHost {
		p = h
	}

	host, hostErr := strconv.ParseUint(h, 10, 16)
	port, portErr := strconv.ParseUint(p, 10, 16)

	return host, port, hostErr == nil && portErr == nil && host > 0 && port > 0
}

// portChoices are the ports of the running sandbox that are not in given, each
// with its process. An error gives no port: a completion cannot show it.
func (a *app) portChoices(ctx context.Context, name, given []string, toComplete string) []string {
	env, _, err := a.environment(name, fromFrozen)
	if err != nil {
		return nil
	}

	if alive, _ := env.Dir.Alive(); !alive || !env.Dir.Exists(state.Ready) {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	found, _ := listeners(ctx, env)

	return portCandidates(found, given, toComplete)
}

// portCandidates are the completions "HOST_PORT:PORT" of the ports found that
// are not in given. Never digits only: a shell plugin such as fifc takes such a
// list for process IDs, and shows the processes of the Host.
func portCandidates(found []listener, given []string, toComplete string) []string {
	open := map[uint64]bool{}

	for _, g := range given {
		if _, port, ok := parseForward(g); ok {
			open[port] = true
		}
	}

	prefix, _, hasHost := strings.Cut(toComplete, ":") // "8080:<Tab>" keeps the port of the Host

	var choices []string

	for _, l := range found {
		if open[l.port] {
			continue
		}

		host := strconv.FormatUint(l.port, 10)
		if hasHost {
			host = prefix
		}

		choices = append(choices, fmt.Sprintf("%s:%d\t%s", host, l.port, l.process))
	}

	return choices
}

// onLocalhost reports that "localhost" reaches a server that listens on host.
func onLocalhost(host string) bool {
	return strings.HasPrefix(host, "127.") || host == "0.0.0.0" || host == "::" || host == "::1"
}
