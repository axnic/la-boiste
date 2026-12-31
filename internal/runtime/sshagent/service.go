package sshagent

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
)

// port is the vsock port of the filter.
const port = 6000

// GuestSock is the socket of the filter in the MicroVM.
const GuestSock = "/run/lb/ssh-agent.sock"

// signingKey is the declared key of the SSH agent (public, authorized_keys
// format), or "" when the environment declares none.
func signingKey(spec *config.Spec, run config.Runner) (string, error) {
	a := spec.Sandbox.SSHAgent
	if a == nil {
		return "", nil
	}

	k, err := a.Key.Read(run)
	if err != nil {
		return "", fmt.Errorf("sshAgent.key: %w", err)
	}

	return strings.TrimSpace(k), nil
}

// Service serves the filter. It exists only when the sandbox declares an SSH agent key.
type Service struct {
	d    state.Dir
	key  string
	user config.User // owns the socket in the sandbox
	ln   net.Listener

	noAgent bool // SSH_AUTH_SOCK was not set at Start
}

// NewService returns nil when no SSH agent key is declared or readable (a warning says
// why): then the MicroVM has no agent and no signed commit.
func NewService(d state.Dir, spec *config.Spec, run config.Runner) *Service {
	key, err := signingKey(spec, run)
	if err != nil {
		slog.Warn("ssh agent filter not started", "err", err)

		return nil
	}

	if key == "" {
		return nil
	}

	return &Service{d: d, key: key, user: spec.Sandbox.Account()}
}

// Key is the declared key of the agent.
func (s *Service) Key() string { return s.key }

// Name identifies the service in logs.
func (s *Service) Name() string { return "ssh-agent" }

func (s *Service) sock() string { return s.d.Path("ssh-agent.sock") }

// Start serves the filter on a socket. The Host agent is $SSH_AUTH_SOCK of the
// daemon: the filter dials it for each request, so only the environment of the
// daemon matters.
func (s *Service) Start(ctx context.Context) ([]sandbox.Route, error) {
	src := os.Getenv("SSH_AUTH_SOCK")
	s.noAgent = src == ""

	if s.noAgent {
		slog.Warn("SSH_AUTH_SOCK is not set in the daemon: signing will fail")
	}

	f, err := NewFilter(src, []string{s.key})
	if err != nil {
		return nil, err
	}

	ln, err := sandbox.ListenUnix(ctx, s.sock())
	if err != nil {
		return nil, err
	}

	s.ln = ln

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}

			go f.Serve(c) //nolint:errcheck // one client
		}
	}()

	return []sandbox.Route{{HostSocket: s.sock(), Port: port}}, nil
}

// Provision starts the guest relay and gives the socket to the agent user (when
// the image has one). /run/lb is 0711: agent reaches the
// socket, and cannot list the directory.
func (s *Service) Provision(ctx context.Context, g *sandbox.Guest, restart bool) error {
	if err := g.RelayUnix(ctx, GuestSock, port, restart); err != nil {
		return err
	}

	return g.Sh(ctx, "chmod 711 /run/lb; i=0; while [ ! -S "+GuestSock+" ] && [ $i -lt 50 ]; do sleep 0.1; i=$((i+1)); done; "+
		"[ -S "+GuestSock+" ] && { ! id "+s.user.Name+" >/dev/null 2>&1 || chown "+s.user.Owner()+" "+GuestSock+"; } && "+
		"echo 'export SSH_AUTH_SOCK="+GuestSock+"' > /etc/profile.d/lb-agent.sh")
}

// Report gives the socket of the filter in the sandbox, or tells that the
// daemon has no Host agent.
func (s *Service) Report() state.Health {
	if s.noAgent {
		return state.Health{Detail: "SSH_AUTH_SOCK is not set in the daemon: signing fails"}
	}

	return state.Health{Detail: GuestSock}
}

// Close stops the filter and removes its socket.
func (s *Service) Close() {
	if s.ln != nil {
		_ = s.ln.Close() // ends the accept loop; nothing to report on exit
	}

	_ = os.Remove(s.sock()) // the socket may never have been made
}
