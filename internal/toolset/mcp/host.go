package mcp

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"syscall"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/sandbox"
)

// hostServer is a server that runs on the Host, with the rights of the user. It
// runs only when the user approved its command.
type hostServer struct {
	name string
	cfg  config.MCPServer
	run  config.Runner
	ok   Approved
	log  *slog.Logger
}

// Approved reports whether the user approved a command of the configuration.
type Approved func(command string) (bool, error)

// start runs the command with /bin/sh in its own process group, with the
// environment of the daemon and the "env" of the server.
func (h *hostServer) start(_ context.Context, stdio bool) (*process, error) {
	ok, err := h.ok(h.cfg.Command)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, fmt.Errorf("command not approved: %s", h.cfg.Command)
	}

	env, err := h.cfg.ReadEnv(h.run)
	if err != nil {
		return nil, err
	}

	cmd := exec.Command("/bin/sh", "-c", h.cfg.Command) //nolint:noctx // it ends with kill, on its process group
	cmd.Dir = h.cfg.Dir
	cmd.Env = os.Environ()

	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second // a child that keeps a pipe open does not block Wait
	cmd.Stderr = logWriter{h.log.With("server", h.name)}

	done := make(chan struct{})
	p := &process{done: done}

	var out *io.PipeWriter

	if stdio {
		if p.stdin, err = cmd.StdinPipe(); err != nil {
			return nil, err
		}

		p.stdout, out = io.Pipe()
		cmd.Stdout = out
	} else {
		cmd.Stdout = cmd.Stderr
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %q: %w", h.cfg.Command, err)
	}

	pgid := cmd.Process.Pid
	p.kill = func() {
		_ = syscall.Kill(-pgid, syscall.SIGTERM) // gone is fine

		select {
		case <-done:
		case <-time.After(grace):
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
		}
	}

	go func() {
		err := cmd.Wait()
		_ = syscall.Kill(-pgid, syscall.SIGKILL) // the children that the command left

		if out != nil {
			_ = out.Close() // the reader gets EOF
		}

		h.log.Info("process ended", "server", h.name, "err", err)
		close(done)
	}()

	return p, nil
}

// logWriter writes the output of a server in the log of the daemon.
type logWriter struct{ log *slog.Logger }

func (w logWriter) Write(b []byte) (int, error) {
	w.log.Info("process: output", "service", "mcp", "line", sandbox.Trunc(string(b), 160))

	return len(b), nil
}
