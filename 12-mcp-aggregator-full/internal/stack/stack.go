// Package stack starts the two VMs and the aggregator of the experiment. The
// tests and the manual command (cmd/serve) both use it.
package stack

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"la-boiste/experimentations/mcpaggfull/internal/aggregator"
	"la-boiste/experimentations/mcpaggfull/internal/vm"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// Names of the VMs.
const (
	StdioVM   = vm.Prefix + "stdio"
	HTTPVM    = vm.Prefix + "http"
	guestHTTP = 3001
	memoryPkg = "@modelcontextprotocol/server-memory@2.2.4"
	everyPkg  = "@modelcontextprotocol/server-everything@2.5.0"
)

// Stack is the two VMs and, after StartAggregator, the aggregator.
type Stack struct {
	Stdio, HTTP *vm.VM
	HTTPPort    int
	Agg         *aggregator.Aggregator
	URL         string
	Log         aggregator.Logf // always safe to call; goes to the current logger

	mu  sync.Mutex
	cur aggregator.Logf
}

// Logger is what vm.Create needs.
type Logger interface {
	Log(format string, args ...any)
	Warn(format string, args ...any)
}

func network() *ms.NetworkConfig {
	// TLS interception on 443: without it, the TLS connection to an allowed
	// domain is reset (experiment 11).
	return &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny, Rules: []ms.PolicyRule{
		{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: "registry.npmjs.org"},
	}, TLS: &ms.TLSConfig{InterceptedPorts: []uint16{443}}}
}

// FreePort returns a free port of 127.0.0.1.
func FreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// Up starts the VMs and installs the servers.
func Up(ctx context.Context, lg Logger) (*Stack, error) {
	s := &Stack{cur: lg.Log}
	s.Log = s.logf
	port, err := FreePort()
	if err != nil {
		return nil, err
	}
	s.HTTPPort = port
	vm.Remove(ctx, StdioVM) //nolint:errcheck // left by a crashed run
	vm.Remove(ctx, HTTPVM)  //nolint:errcheck // left by a crashed run
	if s.Stdio, err = vm.Create(ctx, lg, vm.Options{Name: StdioVM, Image: "node:24-alpine", MemoryMiB: 1024, Network: network()}); err != nil {
		return s, err
	}
	if s.HTTP, err = vm.Create(ctx, lg, vm.Options{Name: HTTPVM, Image: "node:24-alpine", MemoryMiB: 1024,
		Network: network(), Publish: map[int]int{guestHTTP: port}}); err != nil {
		return s, err
	}
	for _, x := range []struct {
		v    *vm.VM
		pkgs string
	}{{s.Stdio, memoryPkg + " " + everyPkg}, {s.HTTP, everyPkg}} {
		t := time.Now()
		var res vm.Result
		var err error
		for attempt := 1; attempt <= 3; attempt++ { // the registry resets a connection now and then
			if res, err = x.v.Exec(ctx, "npm install -g --no-fund --no-audit "+x.pkgs, 5*time.Minute); err == nil && res.Code == 0 {
				break
			}
			lg.Warn("npm install vm=%s attempt=%d failed", x.v.Name, attempt)
		}
		if err != nil || res.Code != 0 {
			return s, fmt.Errorf("npm install in %s: %v %s", x.v.Name, err, res.Out())
		}
		lg.Log("npm install done vm=%s duration_ms=%d", x.v.Name, time.Since(t).Milliseconds())
	}
	return s, nil
}

func (s *Stack) logf(f string, a ...any) {
	s.mu.Lock()
	l := s.cur
	s.mu.Unlock()
	l(f, a...)
}

// SetLog changes the logger that the aggregator uses.
func (s *Stack) SetLog(l aggregator.Logf) {
	s.mu.Lock()
	s.cur = l
	s.mu.Unlock()
}

// HTTPServerCmd is the command of the HTTP server in its VM.
func HTTPServerCmd() (string, []string) {
	return "env", []string{"HOST=0.0.0.0", fmt.Sprintf("PORT=%d", guestHTTP), "mcp-server-everything", "streamableHttp"}
}

// Servers are the five servers of the experiment.
func (s *Stack) Servers() []*aggregator.Spec {
	stdio, httpSB := s.Stdio.Sandbox(), s.HTTP.Sandbox()
	cmd, args := HTTPServerCmd()
	return []*aggregator.Spec{
		{Name: "everything", Mode: aggregator.PerClient, SB: httpSB, Cmd: cmd, Args: args, Port: s.HTTPPort},
		{Name: "evstdio", Mode: aggregator.PerClient, SB: stdio, Cmd: "mcp-server-everything", Args: []string{"stdio"}},
		{Name: "evshared", Mode: aggregator.Shared, SB: stdio, Cmd: "mcp-server-everything", Args: []string{"stdio"}},
		{Name: "memory", Mode: aggregator.PerClient, SB: stdio, Cmd: "env", Args: []string{"MEMORY_FILE_PATH=/tmp/lb-af-memory-{session}.jsonl", "mcp-server-memory"}},
		{Name: "memshared", Mode: aggregator.Shared, SB: stdio, Cmd: "env", Args: []string{"MEMORY_FILE_PATH=/tmp/lb-af-memshared.jsonl", "mcp-server-memory"}},
	}
}

// StartAggregator starts the aggregator on addr and waits for the shared servers.
func (s *Stack) StartAggregator(addr string) error {
	s.Agg = aggregator.New(s.Log, s.Servers()...)
	url, err := s.Agg.Serve(addr)
	if err != nil {
		return err
	}
	s.URL = url
	return s.Agg.WaitUp(90 * time.Second)
}

// DirectHTTP starts the HTTP server by hand (F1, F2). stop kills it.
func (s *Stack) DirectHTTP(ctx context.Context) (stop func(), err error) {
	cmd, args := HTTPServerCmd()
	h, err := s.HTTP.Sandbox().ExecStream(ctx, cmd, args, ms.WithExecStdinNull())
	if err != nil {
		return nil, err
	}
	go func() { // drain the events
		for {
			ev, err := h.Recv(context.Background())
			if err != nil || ev.Kind == ms.ExecEventExited || ev.Kind == ms.ExecEventDone || ev.Kind == ms.ExecEventFailed {
				return
			}
		}
	}()
	stop = func() { h.Kill(context.Background()); h.Close() } //nolint:errcheck // cleanup
	end := time.Now().Add(30 * time.Second)
	for {
		c, cancel := context.WithTimeout(ctx, 3*time.Second)
		cs, err := mcp.NewClient(&mcp.Implementation{Name: "probe", Version: "0"}, nil).Connect(c,
			&mcp.StreamableClientTransport{Endpoint: fmt.Sprintf("http://127.0.0.1:%d/mcp", s.HTTPPort), HTTPClient: &http.Client{}, DisableStandaloneSSE: true},
			&mcp.ClientSessionOptions{ProtocolVersion: aggregator.BackendProtocol})
		cancel()
		if err == nil {
			cs.Close()
			return stop, nil
		}
		if time.Now().After(end) {
			stop()
			return nil, fmt.Errorf("the HTTP server does not answer: %v", err)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// Down stops the aggregator and removes the VMs.
func (s *Stack) Down(ctx context.Context) {
	if s == nil {
		return
	}
	if s.Agg != nil {
		s.Agg.Close()
	}
	vm.Remove(ctx, StdioVM) //nolint:errcheck // cleanup
	vm.Remove(ctx, HTTPVM)  //nolint:errcheck // cleanup
}

// OpenStdio starts a stdio server in the stdio VM by hand and connects an MCP
// client over its pipes (F14, direct sessions). stop kills the process.
func (s *Stack) OpenStdio(ctx context.Context, cmd string, args ...string) (*mcp.ClientSession, func(), error) {
	h, err := s.Stdio.Sandbox().ExecStream(ctx, cmd, args, ms.WithExecStdinPipe())
	if err != nil {
		return nil, nil, err
	}
	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		for {
			ev, err := h.Recv(context.Background())
			if err != nil {
				return
			}
			switch ev.Kind {
			case ms.ExecEventStdout:
				pw.Write(ev.Data) //nolint:errcheck // reader gone
			case ms.ExecEventExited, ms.ExecEventDone, ms.ExecEventFailed:
				return
			}
		}
	}()
	stop := func() { h.Kill(context.Background()); h.Close() } //nolint:errcheck // cleanup
	c, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "direct", Version: "0"}, nil).Connect(c,
		&mcp.IOTransport{Reader: pr, Writer: h.TakeStdin()}, &mcp.ClientSessionOptions{ProtocolVersion: aggregator.BackendProtocol})
	if err != nil {
		stop()
		return nil, nil, err
	}
	return cs, func() { cs.Close(); stop() }, nil
}
