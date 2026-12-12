// Package exec runs external commands as argv (never through a shell) and resolves the absolute paths of the
// binaries the agent-sandbox depends on.
package exec

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Cmd is one external command. Timeout is mandatory: the process is killed when it expires.
type Cmd struct {
	Name    string
	Args    []string
	Stdin   io.Reader
	Timeout time.Duration
	// Detach is for a command that starts a process which outlives it (ssh -f): the output is not piped, so the
	// outliving process holds no pipe and Run returns when the command exits. Result carries no output then.
	Detach bool
	// Env is added to the environment of the process, as KEY=VALUE entries.
	Env []string
}

// Result is what the command printed and how it exited. Code is -1 when no exit status exists (killed, not started).
type Result struct {
	Stdout string
	Stderr string
	Code   int
}

// Run executes c. A non-zero exit is a Result with a nil error. The error is for failures to run at all, including
// the timeout (errors.Is(err, context.DeadlineExceeded)).
func Run(c Cmd) (Result, error) {
	if c.Timeout <= 0 {
		return Result{Code: -1}, errors.New("exec: timeout required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.Timeout)
	defer cancel()

	var stdout, stderr bytes.Buffer

	cmd := exec.CommandContext(ctx, c.Name, c.Args...)
	cmd.Stdin = c.Stdin
	if len(c.Env) > 0 {
		cmd.Env = append(os.Environ(), c.Env...)
	}
	if !c.Detach {
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
	}
	// The child leads its own process group and a timeout kills the whole group: a grandchild that holds the pipes
	// would otherwise block Wait. WaitDelay is the backstop for a process that left the group.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 2 * time.Second

	res := Result{Code: -1}
	err := cmd.Run()
	res.Stdout, res.Stderr = stdout.String(), stderr.String()

	var exitErr *exec.ExitError
	switch {
	case err == nil:
		res.Code = 0
		return res, nil
	case ctx.Err() != nil:
		return res, fmt.Errorf("exec: %s: timeout of %s exceeded: %w", c.Name, c.Timeout, ctx.Err())
	case errors.As(err, &exitErr):
		res.Code = exitErr.ExitCode()
		return res, nil
	default:
		return res, fmt.Errorf("exec: %s: %w", c.Name, err)
	}
}

// Resolve returns the absolute path of the first executable named name found in dirs, in order. A leading "~/" is
// the home directory. PATH is never consulted: a ProxyCommand may run with a minimal PATH.
func Resolve(name string, dirs []string) (string, error) {
	for _, dir := range dirs {
		if rest, ok := strings.CutPrefix(dir, "~/"); ok {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}

			dir = filepath.Join(home, rest)
		}

		if !filepath.IsAbs(dir) {
			return "", fmt.Errorf("exec: directory not absolute %q", dir)
		}

		p := filepath.Join(dir, name)
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode().Perm()&0o111 != 0 {
			return p, nil
		}
	}

	return "", fmt.Errorf("exec: %s not found in %v", name, dirs)
}
