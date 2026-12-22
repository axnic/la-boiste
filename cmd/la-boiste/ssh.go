package main

import (
	"os"
	"os/exec"
	"syscall"

	"la-boiste/internal/environment"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/state"
)

// ssh, logs and connect replace the CLI with another program: ssh, tail, or
// the SSH stream of msb.

func sshCmd(env *environment.Environment, args []string) error {
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		return err
	}

	argv := append([]string{"ssh", "-F", env.Dir.Path(state.SSHConfig), env.Spec.Name}, args...)

	return syscall.Exec(ssh, argv, os.Environ())
}

func logsCmd(env *environment.Environment, args []string) error {
	tail, err := exec.LookPath("tail")
	if err != nil {
		return err
	}

	return syscall.Exec(tail, append([]string{"tail"}, append(args, env.Dir.Path(state.DaemonLog))...), os.Environ())
}

// connectCmd is the SSH ProxyCommand: it makes sure that the daemon runs, then
// becomes the msb SSH stream.
func connectCmd(env *environment.Environment) error {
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
