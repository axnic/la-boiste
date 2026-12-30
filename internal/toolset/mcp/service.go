// Package mcp is the daemon service of the MCP servers of an environment. It
// does not speak MCP: it carries the bytes between the sandbox and each server,
// which runs on the Host or in its own MicroVM. So a server behaves as it does
// when the agent runs it itself.
//
// The guest (cmd/lbguest) opens one connection for each process of a stdio
// server, and for each TCP connection to an HTTP server. A connection starts
// with the name of the server and a newline, then holds the bytes.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/grammar"
	"la-boiste/internal/runtime/guestproto"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
)

const (
	// ClientConfig is the MCP client configuration that the agent can read.
	ClientConfig = "/etc/la-boiste/mcp.json"
	socketFile   = "mcp.sock"
	guestBinary  = "/usr/local/bin/lbguest"
)

// grace is the time that a process has to end: after its input closed, then
// after it was asked to stop.
var grace = 5 * time.Second

// process is one running server process.
type process struct {
	stdin  io.WriteCloser // nil for an HTTP server
	stdout io.Reader      // nil for an HTTP server; it must be read to its end
	done   <-chan struct{}
	kill   func()
}

// server is one MCP server: how to start it, and how to reach it.
type server struct {
	name  string
	cfg   config.MCPServer
	start func(ctx context.Context, stdio bool) (*process, error)
	addr  string    // HTTP: where the Host reaches the server
	vm    *vmServer // nil for a Host server

	// guarded by Service.mu
	state string
	procs int
}

// Service is the MCP servers, as a daemon service.
type Service struct {
	dir  state.Dir
	spec *config.Spec
	run  config.Runner
	ok   Approved
	log  *slog.Logger
	tls  *msb.TLS // tests only: trust a local upstream

	servers map[string]*server
	ln      net.Listener
	ctx     context.Context //nolint:containedctx // the lifetime of the service: Close cancels it
	stop    context.CancelFunc
	wg      sync.WaitGroup
	mu      sync.Mutex
}

// NewService returns the service of the environment. It has work to do only when
// the toolset has MCP servers.
func NewService(d state.Dir, spec *config.Spec, run config.Runner, ok Approved) *Service {
	return &Service{dir: d, spec: spec, run: run, ok: ok, log: slog.Default()}
}

// Needed reports whether the environment has MCP servers.
func Needed(spec *config.Spec) bool { return len(spec.Toolset.MCP.Servers) > 0 }

// Name identifies the service in logs.
func (s *Service) Name() string { return "mcp" }

// Start opens the socket, then starts the HTTP servers and the MicroVMs in the
// background: a server that does not start gives a warning in the log and
// `start` succeeds. A stdio server starts with each connection.
func (s *Service) Start(ctx context.Context) ([]sandbox.Route, error) {
	s.ctx, s.stop = context.WithCancel(context.WithoutCancel(ctx))
	s.servers = map[string]*server{}
	root := append(append([]string{}, s.spec.AllowOutbound...), s.spec.Toolset.MCP.AllowOutbound...)

	for _, n := range slices.Sorted(maps.Keys(s.spec.Toolset.MCP.Servers)) {
		srv, err := s.newServer(ctx, n, root)
		if err != nil {
			return nil, err
		}

		s.servers[n] = srv
	}

	ln, err := sandbox.ListenUnix(ctx, s.dir.Path(socketFile))
	if err != nil {
		return nil, err
	}

	s.ln = ln

	s.wg.Go(s.accept)

	for _, srv := range s.servers {
		switch {
		case srv.cfg.HTTP():
			s.wg.Go(func() { s.runHTTP(srv) })
		case srv.vm != nil: // so that the first connection does not wait for the MicroVM
			s.wg.Go(func() {
				if _, err := srv.vm.sandbox(s.ctx); err != nil {
					s.log.Warn("create the MicroVM", "server", srv.name, "err", err)
					s.setState(srv, state.ServerDead)
				}
			})
		}
	}

	return []sandbox.Route{{HostSocket: s.dir.Path(socketFile), Port: guestproto.MCPPort}}, nil
}

// newServer prepares the server n.
func (s *Service) newServer(ctx context.Context, n string, root []string) (*server, error) {
	cfg := s.spec.Toolset.MCP.Servers[n]
	srv := &server{name: n, cfg: cfg, state: state.ServerIdle}
	hostPort := cfg.Port // a Host server listens on its own port

	if cfg.Host() {
		h := &hostServer{name: n, cfg: cfg, run: s.run, ok: s.ok, log: s.log}
		srv.start = h.start
	} else {
		// A MicroVM left by a dead daemon may still run: start from a clean one.
		remove(ctx, VMName(s.spec.Name, n))

		srv.vm = &vmServer{dir: s.dir, env: s.spec.Name, name: n, cfg: cfg, root: root, run: s.run, log: s.log, tls: s.tls}
		srv.start = srv.vm.start

		if cfg.Port != 0 {
			p, err := msb.FreePort()
			if err != nil {
				return nil, err
			}

			srv.vm.hostPort, hostPort = p, p
		}
	}

	if cfg.HTTP() {
		host := "127.0.0.1" // where msb publishes the port of a MicroVM
		if cfg.Host() {
			host = "localhost" // a server can listen on ::1 only
		}

		srv.addr = net.JoinHostPort(host, strconv.Itoa(hostPort))
		srv.state = state.ServerStarting
	}

	return srv, nil
}

// runHTTP runs the process of an HTTP server until the service closes. It is not
// started again, as when the agent runs it itself.
func (s *Service) runHTTP(srv *server) {
	// A port of the Host that answers already belongs to another program: the
	// sandbox must not reach it.
	if srv.vm == nil && listening(s.ctx, srv.cfg.Port) {
		s.log.Warn("the port is already used on the Host", "server", srv.name, "port", srv.cfg.Port)
		s.setState(srv, state.ServerDead)

		return
	}

	p, err := srv.start(s.ctx, false)
	if err != nil {
		s.log.Warn("start", "server", srv.name, "err", err)
		s.setState(srv, state.ServerDead)

		return
	}

	s.setState(srv, state.ServerUp)

	select {
	case <-p.done:
		s.log.Warn("the server ended", "server", srv.name)
		s.setState(srv, state.ServerDead)
	case <-s.ctx.Done():
		p.kill()
		<-p.done
	}
}

// listening reports whether a program of the Host answers on port.
func listening(ctx context.Context, port int) bool {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	for _, host := range []string{"127.0.0.1", "::1"} {
		c, err := new(net.Dialer).DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
		if err == nil {
			_ = c.Close()

			return true
		}
	}

	return false
}

// RestartDead runs again each HTTP server that does not run. `la-boiste start`
// asks for it.
func (s *Service) RestartDead() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ctx == nil || s.ctx.Err() != nil {
		return
	}

	for _, srv := range s.servers {
		if srv.cfg.HTTP() && srv.state == state.ServerDead {
			srv.state = state.ServerStarting

			s.wg.Go(func() { s.runHTTP(srv) })
		}
	}
}

func (s *Service) accept() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return // Close closed the listener
		}

		s.wg.Go(func() { s.handle(c) })
	}
}

// handle serves one connection of the guest.
func (s *Service) handle(c net.Conn) {
	defer func() { _ = c.Close() }() // the connection is over

	stop := context.AfterFunc(s.ctx, func() { _ = c.Close() })
	defer stop()

	name, err := readName(c)
	if err != nil {
		s.log.Warn("connection", "err", err)

		return
	}

	srv, ok := s.servers[name]
	if !ok {
		s.log.Warn("connection for an unknown server", "server", sandbox.Trunc(name, 80))

		return
	}

	if srv.cfg.HTTP() {
		s.forward(c, srv)

		return
	}

	s.attach(c, srv)
}

// forward links c to the port of an HTTP server, only while its process runs:
// without it, the port can belong to another program.
func (s *Service) forward(c net.Conn, srv *server) {
	s.mu.Lock()
	st := srv.state
	s.mu.Unlock()

	if st != state.ServerUp {
		s.log.Info("the server does not run", "server", srv.name, "state", st)

		return
	}

	up, err := new(net.Dialer).DialContext(s.ctx, "tcp", srv.addr)
	if err != nil {
		s.log.Info("connect to the server", "server", srv.name, "err", err)

		return
	}

	defer func() { _ = up.Close() }()

	// The server can be out of reach of kill (docker run -d): Close ends the
	// stream.
	stop := context.AfterFunc(s.ctx, func() { _ = up.Close() })
	defer stop()

	done := make(chan struct{}, 2)

	for _, p := range [][2]net.Conn{{up, c}, {c, up}} {
		go func() {
			_, _ = io.Copy(p[0], p[1])                               // a reset only ends the copy
			if h, ok := p[0].(interface{ CloseWrite() error }); ok { // the peer can still answer
				_ = h.CloseWrite()
			}

			done <- struct{}{}
		}()
	}

	<-done
	<-done
}

// attach runs one process of a stdio server on c. The end of the input closes
// the input of the process; a process that stays is killed after grace.
func (s *Service) attach(c net.Conn, srv *server) {
	p, err := srv.start(s.ctx, true)
	if err != nil {
		s.log.Warn("start", "server", srv.name, "err", err)
		s.setState(srv, state.ServerDead)

		return
	}

	s.count(srv, 1)
	defer s.count(srv, -1)

	s.wg.Go(func() {
		_, _ = io.Copy(p.stdin, c) // ends with the input, or with the process
		_ = p.stdin.Close()

		select {
		case <-p.done:
		case <-time.After(grace):
			p.kill()
		}
	})

	stop := context.AfterFunc(s.ctx, p.kill)
	defer stop()

	if _, err := io.Copy(c, p.stdout); err != nil {
		p.kill() // nobody reads any more
		_, _ = io.Copy(io.Discard, p.stdout)
	}

	<-p.done
}

func (s *Service) setState(srv *server, st string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	srv.state = st
}

// count adds d to the running processes of a stdio server.
func (s *Service) count(srv *server, d int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	srv.procs += d

	srv.state = state.ServerIdle
	if srv.procs > 0 {
		srv.state = state.ServerUp
	}
}

// readName reads the first line of a connection, one byte at a time: the rest
// belongs to the server.
func readName(c net.Conn) (string, error) {
	if err := c.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return "", err
	}

	var (
		name []byte
		b    [1]byte
	)

	for len(name) <= 128 {
		if _, err := io.ReadFull(c, b[:]); err != nil {
			return "", fmt.Errorf("read the server name: %w", err)
		}

		if b[0] == '\n' {
			return string(name), c.SetReadDeadline(time.Time{})
		}

		name = append(name, b[0])
	}

	return "", fmt.Errorf("the server name is too long")
}

// clientFiles is what the agent reads: the MCP client configuration (JSON) and
// the list of `lbguest mcp list`.
func clientFiles(servers map[string]config.MCPServer) (conf, list []byte) {
	entries := map[string]any{}
	lines := &strings.Builder{}

	for _, n := range slices.Sorted(maps.Keys(servers)) {
		cfg := servers[n]
		if !cfg.HTTP() {
			args := []string{guestproto.MCP, guestproto.MCPConnect, n}
			entries[n] = map[string]any{"type": "stdio", "command": guestBinary, "args": args}
			fmt.Fprintf(lines, "%s\tstdio\t%s %s\n", n, guestBinary, strings.Join(args, " "))

			continue
		}

		url := fmt.Sprintf("http://127.0.0.1:%d%s", cfg.Port, cfg.Path)
		entries[n] = map[string]any{"type": "http", "url": url}
		fmt.Fprintf(lines, "%s\tstreamable-http\t%s\n", n, url)
	}

	conf, _ = json.MarshalIndent(map[string]any{"mcpServers": entries}, "", "  ") // maps of strings: no error

	return append(conf, '\n'), []byte(lines.String())
}

// Provision makes the servers reachable in the sandbox: the lbguest command,
// the client files, and the port of each HTTP server.
func (s *Service) Provision(ctx context.Context, g *sandbox.Guest, _ bool) error {
	conf, list := clientFiles(s.spec.Toolset.MCP.Servers)

	if err := g.LinkBinary(ctx, guestBinary); err != nil {
		return err
	}

	if err := g.Sh(ctx, "mkdir -p /etc/la-boiste"); err != nil {
		return err
	}

	if err := g.WriteFile(ctx, ClientConfig, conf); err != nil {
		return err
	}

	if err := g.WriteFile(ctx, guestproto.MCPList, list); err != nil {
		return err
	}

	ports := map[int]string{}

	for n, cfg := range s.spec.Toolset.MCP.Servers {
		if cfg.HTTP() {
			ports[cfg.Port] = n
		}
	}

	return g.RelayMCP(ctx, ports)
}

// Report gives the state of each server.
func (s *Service) Report() state.Health {
	s.mu.Lock()
	defer s.mu.Unlock()

	h := state.Health{}
	procs := 0

	for _, n := range slices.Sorted(maps.Keys(s.servers)) {
		h.Servers = append(h.Servers, state.ServerHealth{Name: n, State: s.servers[n].state, HTTP: s.servers[n].cfg.HTTP(), Processes: s.servers[n].procs})
		procs += s.servers[n].procs
	}

	h.Detail = grammar.Count(len(h.Servers), "server") + ", " + grammar.Count(procs, "stdio process")

	return h
}

// Close stops every process and removes the MicroVMs of the servers. The state
// of a server lives in its volumes, or on the Host.
func (s *Service) Close() {
	if s.stop == nil {
		return
	}

	s.mu.Lock()
	s.stop()
	s.mu.Unlock()

	if s.ln != nil {
		_ = s.ln.Close()
		_ = os.Remove(s.dir.Path(socketFile)) // a missing socket is fine
	}

	stopped := make(chan struct{})

	go func() {
		s.wg.Wait()
		close(stopped)
	}()

	select {
	case <-stopped:
	case <-time.After(3 * grace): // the daemon stops anyway
		s.log.Warn("some servers did not stop in time")
	}

	for _, srv := range s.servers {
		if srv.vm != nil {
			srv.vm.close(context.Background())
		}
	}
}

// RemoveServers removes the MicroVMs of the servers of an environment, for
// `la-boiste remove`. A volume stays.
func RemoveServers(ctx context.Context, spec *config.Spec) {
	for n, cfg := range spec.Toolset.MCP.Servers {
		if !cfg.Host() {
			remove(ctx, VMName(spec.Name, n))
		}
	}
}
