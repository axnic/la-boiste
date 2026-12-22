package mcp

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"os"
	"slices"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
)

const (
	// VsockPort links the host socket of the aggregator to the MicroVM.
	VsockPort = 7010
	// URL is the address of the aggregator in the sandbox. It never changes.
	URL = "http://127.0.0.1:4483/mcp"
	// ClientConfig is the MCP client configuration that the agent can read.
	ClientConfig = "/etc/la-boiste/mcp.json"
	socketFile   = "mcp.sock"
)

// Service is the MCP aggregator, as a daemon service.
type Service struct {
	dir  state.Dir
	spec *config.Spec
	run  config.Runner
	log  *slog.Logger

	agg *Aggregator
	vms []*vmServer
	ln  net.Listener
}

// NewService returns the service of the environment. It has work to do only when the
// toolset has MCP servers.
func NewService(d state.Dir, spec *config.Spec, run config.Runner) *Service {
	return &Service{dir: d, spec: spec, run: run, log: slog.Default()}
}

// Needed reports whether the environment has MCP servers.
func Needed(spec *config.Spec) bool { return len(spec.Toolset.MCP.Servers) > 0 }

// Name identifies the service in logs.
func (s *Service) Name() string { return "mcp" }

// Start opens the socket and starts the aggregator. The MicroVMs of the servers
// start in the background: a server that does not start gives a warning in the
// log and `start` succeeds (the aggregator tries again with a growing delay).
func (s *Service) Start(ctx context.Context) ([]sandbox.Route, error) {
	root := append(append([]string{}, s.spec.AllowOutbound...), s.spec.Toolset.MCP.AllowOutbound...)

	var servers []*Server

	for _, n := range slices.Sorted(maps.Keys(s.spec.Toolset.MCP.Servers)) {
		srv, err := s.newServer(ctx, n, root)
		if err != nil {
			return nil, err
		}

		servers = append(servers, srv)
	}

	ln, err := sandbox.ListenUnix(ctx, s.dir.Path(socketFile))
	if err != nil {
		return nil, err
	}

	s.ln = ln

	agg, err := NewAggregator(Options{Log: s.log}, servers...)
	if err != nil {
		_ = ln.Close() // the start failed: the aggregator error is the one to report

		return nil, err
	}

	s.agg = agg
	s.agg.Serve(ln)

	return []sandbox.Route{{HostSocket: s.dir.Path(socketFile), Port: VsockPort}}, nil
}

// newServer prepares the MicroVM of the server n and returns its aggregator
// entry.
func (s *Service) newServer(ctx context.Context, n string, root []string) (*Server, error) {
	cfg := s.spec.Toolset.MCP.Servers[n]
	// A MicroVM left by a dead daemon may still run: start from a clean one.
	remove(ctx, VMName(s.spec.Name, n))

	v := &vmServer{dir: s.dir, env: s.spec.Name, name: n, cfg: cfg, root: root, run: s.run, log: s.log}
	if cfg.Port != 0 {
		p, err := msb.FreePort()
		if err != nil {
			return nil, err
		}

		v.hostPort = p
	}

	s.vms = append(s.vms, v)

	mode := Mode(cfg.Sessions)
	if mode == "" {
		mode = PerClient
	}

	return &Server{Name: n, Mode: mode, Runner: v, Endpoint: v.endpoint()}, nil
}

// Provision makes the aggregator reachable in the sandbox: the relay of the URL
// and the client configuration for the agent.
func (s *Service) Provision(ctx context.Context, g *sandbox.Guest, restart bool) error {
	conf := fmt.Sprintf("{\n  \"mcpServers\": {\n    \"la-boiste\": {\"type\": \"http\", \"url\": %q}\n  }\n}\n", URL)

	if err := g.Sh(ctx, "mkdir -p /etc/la-boiste"); err != nil {
		return err
	}

	if err := g.WriteFile(ctx, ClientConfig, []byte(conf)); err != nil {
		return err
	}

	return g.RelayTCP(ctx, "127.0.0.1:4483", VsockPort, restart)
}

// Report gives the URL of the aggregator in the sandbox, its clients, and the
// state of each server.
func (s *Service) Report() state.Health {
	if s.agg == nil {
		return state.Health{Detail: URL}
	}

	clients, servers := s.agg.Health()

	return state.Health{Detail: fmt.Sprintf("%s, %d client(s)", URL, clients), Servers: servers}
}

// Close stops the aggregator and removes the MicroVMs of the servers. The
// state of a server lives in its volumes.
func (s *Service) Close() {
	if s.agg != nil {
		s.agg.Close()
	}

	if s.ln != nil {
		_ = s.ln.Close()                      // the aggregator closed it already
		_ = os.Remove(s.dir.Path(socketFile)) // a missing socket is fine
	}

	for _, v := range s.vms {
		v.close(context.Background())
	}
}

// RemoveServers removes the MicroVMs of the servers of an environment, for
// `la-boiste remove`. A volume stays.
func RemoveServers(ctx context.Context, spec *config.Spec) {
	for n := range spec.Toolset.MCP.Servers {
		remove(ctx, VMName(spec.Name, n))
	}
}
