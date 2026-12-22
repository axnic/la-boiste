package cli

import (
	"os"
	"os/exec"
	"slices"
	"syscall"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/state"
)

// logs, ssh and connect replace the CLI with another program: tail, ssh, or
// the SSH stream of msb.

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
		Use:     "ssh [NAME] [-- CMD]",
		GroupID: "use",
		Short:   "Open a shell, or run one command, in the sandbox",
		Example: "  la-boiste ssh\n  la-boiste ssh quickstart -- uname -a",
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
		Short:  "The SSH ProxyCommand of an environment",
		Hidden: true,
		Args:   cobra.ArbitraryArgs,
		RunE: func(*cobra.Command, []string) error {
			env, _, err := a.environment(nil, fromFile)
			if err != nil {
				return err
			}

			return runConnect(env)
		},
	}
}

// passThrough makes cmd give its arguments to another program (tail, ssh): it
// parses no flag, but -h and --help still show its help.
func passThrough(cmd *cobra.Command) *cobra.Command {
	cmd.Args, cmd.DisableFlagParsing = cobra.ArbitraryArgs, true
	body := cmd.RunE
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if slices.Contains(args, "-h") || slices.Contains(args, "--help") {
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

	argv := append([]string{"ssh", "-F", env.Dir.Path(state.SSHConfig), env.Spec.Name}, args...)

	return syscall.Exec(ssh, argv, os.Environ())
}

func runLogs(env *environment.Environment, args []string) error {
	tail, err := exec.LookPath("tail")
	if err != nil {
		return err
	}

	return syscall.Exec(tail, append([]string{"tail"}, append(args, env.Dir.Path(state.DaemonLog))...), os.Environ())
}

// runConnect makes sure that the daemon runs, then becomes the msb SSH stream.
func runConnect(env *environment.Environment) error {
	if err := env.Revive(); err != nil {
		return err
	}

	argv := msb.SSHServeArgv(env.Spec.Name)

	bin, err := exec.LookPath(argv[0])
	if err != nil {
		return err
	}

	return syscall.Exec(bin, argv, os.Environ())
}
