package cli

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/sh"
)

// logs, ssh and connect replace the CLI with another program:
// tail, ssh, or the SSH stream of msb.

func newLogsCmd(a *app) *cobra.Command {
	return passThrough(&cobra.Command{
		Use:     "logs [NAME] [OPTIONS]",
		GroupID: "inspect",
		Short:   "Show the log of the daemon",
		Long:    "Show the log of the daemon. The options go to tail.",
		Example: "  la-boiste logs quickstart -f",
		RunE: func(_ *cobra.Command, args []string) error {
			env, rest, err := a.environment(args, fromFrozen)
			if err != nil {
				return err
			}

			return runLogs(env, rest)
		},
	})
}

func newSSHCmd(a *app) *cobra.Command {
	return passThrough(&cobra.Command{
		Use:     "ssh [NAME] [SSH OPTIONS] [-- CMD]",
		GroupID: "use",
		Short:   "Open a shell, or run one command, in the sandbox",
		Long: "Open a shell, or run one command, in the sandbox. The options before -- go to ssh.\n" +
			"Each argument after -- reaches the command as one word. Run a command line with:\n" +
			"la-boiste ssh -- sh -c '<command line>'.",
		Example: "  la-boiste ssh\n" +
			"  la-boiste ssh -L 5173:localhost:5173   # port 5173 of the sandbox on localhost of the Host\n" +
			"  la-boiste ssh -- ls /home/agent/work\n" +
			"  la-boiste ssh quickstart -- uname -a\n" +
			"  la-boiste ssh quickstart -- zsh -lic 'git log -1'",
		RunE: func(_ *cobra.Command, args []string) error {
			env, rest, err := a.environment(args, fromFrozen)
			if err != nil {
				return err
			}

			return runSSH(env, rest)
		},
	})
}

// newConnectCmd is hidden: it is the SSH ProxyCommand of an environment. It
// takes no name and ignores its arguments.
func newConnectCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:    "connect",
		Short:  "The SSH ProxyCommand of a sandbox",
		Hidden: true,
		Args:   cobra.ArbitraryArgs,
		RunE: func(*cobra.Command, []string) error {
			env, _, err := a.environment(nil, fromFile)
			if err != nil {
				return err
			}

			return runConnect(a, env)
		},
	}
}

// passThrough makes cmd give its arguments to another program (tail, ssh): it
// parses no flag, but -h and --help before "--" still show its help.
func passThrough(cmd *cobra.Command) *cobra.Command {
	cmd.Args, cmd.DisableFlagParsing = cobra.ArbitraryArgs, true
	body := cmd.RunE
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		own := args
		if i := slices.Index(args, "--"); i >= 0 {
			own = args[:i]
		}

		if slices.Contains(own, "-h") || slices.Contains(own, "--help") {
			return cmd.Help()
		}

		return body(cmd, args)
	}

	return cmd
}

func runSSH(env *environment.Environment, args []string) error {
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		return err
	}

	return syscall.Exec(ssh, sshArgv(env.Dir.Path(state.SSHConfig), env.Spec.Name, args), os.Environ())
}

// sshArgv is the command line of ssh for the host name of the SSH
// configuration file config. The arguments before "--" go to ssh as they are.
// ssh joins the words of a remote command with spaces, and the sandbox runs
// the result with sh -c: so each argument after "--" is quoted for sh, and
// reaches the remote command as one word. Nothing after "--" opens a shell.
func sshArgv(config, name string, args []string) []string {
	argv := []string{"ssh", "-F", config, name}

	i := slices.Index(args, "--")
	if i < 0 || i == len(args)-1 {
		return append(argv, args...)
	}

	words := make([]string, 0, len(args)-i-1)
	for _, a := range args[i+1:] {
		words = append(words, sh.Quote(a))
	}

	return append(append(argv, args[:i+1]...), strings.Join(words, " "))
}

func runLogs(env *environment.Environment, args []string) error {
	tail, err := exec.LookPath("tail")
	if err != nil {
		return err
	}

	return syscall.Exec(tail, append([]string{"tail"}, append(args, env.Dir.Path(state.DaemonLog))...), os.Environ())
}

// runConnect makes sure that the daemon runs, then becomes the msb SSH stream.
func runConnect(a *app, env *environment.Environment) error {
	isOlder, err := env.Revive()
	if err != nil {
		return err
	}

	if isOlder { // on stderr: ssh shows it, and reads its stream on stdout
		a.ui().Warn(env.File + " changed: the sandbox starts as it was. la-boiste start applies the changes")
	}

	argv := msb.SSHServeArgv(env.Spec.Name)

	bin, err := exec.LookPath(argv[0])
	if err != nil {
		return err
	}

	return syscall.Exec(bin, argv, os.Environ())
}
