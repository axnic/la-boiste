// Package stack starts the two VMs and the aggregator of the experiment. The
// tests and the manual command (cmd/serve) both use it.
package stack

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"la-boiste/experimentations/mcpagg/internal/aggregator"
	"la-boiste/experimentations/mcpagg/internal/vm"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// Names of the VMs and of the servers.
const (
	StdioVM     = vm.Prefix + "stdio"
	HTTPVM      = vm.Prefix + "http"
	Memory      = "memory"
	Everything  = "everything"
	SecretVar   = "API_TOKEN"
	guestHTTP   = 3001
	memoryPkg   = "@modelcontextprotocol/server-memory@2.2.4"
	everythPkg  = "@modelcontextprotocol/server-everything@2.5.0"
	hostAllowed = "host.microsandbox.internal"
)

// Stack is the two VMs, the real secret and, after StartAggregator, the aggregator.
type Stack struct {
	Stdio, HTTP *vm.VM
	HTTPPort    int
	Secret      string
	Placeholder string // value of API_TOKEN in the stdio VM
	Agg         *aggregator.Aggregator
	URL         string
	Log         aggregator.Logf // always safe to call; goes to the current logger
	mu          sync.Mutex
	cur         aggregator.Logf
	MemBackend  *aggregator.Stdio
	HTTPBackend *aggregator.HTTP
}

// Logger is what vm.Create needs.
type Logger interface {
	Log(format string, args ...any)
	Warn(format string, args ...any)
}

func network() *ms.NetworkConfig {
	// TLS interception on 443: without it, the TLS connection to an allowed
	// domain is reset (found while this experiment was written).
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

// Up starts the VMs and installs the servers. secret is the real value of
// API_TOKEN: it goes to the SDK only.
func Up(ctx context.Context, lg Logger, secret string) (*Stack, error) {
	s := &Stack{Secret: secret, cur: lg.Log}
	s.Log = s.logf
	port, err := FreePort()
	if err != nil {
		return nil, err
	}
	s.HTTPPort = port
	vm.Remove(ctx, StdioVM) //nolint:errcheck // left by a crashed run
	vm.Remove(ctx, HTTPVM)  //nolint:errcheck // left by a crashed run
	sec := ms.Secret.Env(SecretVar, secret, ms.SecretEnvOptions{Allow: []string{hostAllowed}})
	if s.Stdio, err = vm.Create(ctx, lg, vm.Options{Name: StdioVM, Image: "node:24-alpine", MemoryMiB: 1024,
		Network: network(), Extra: []ms.SandboxOption{ms.WithSecrets(sec)}}); err != nil {
		return nil, err
	}
	if s.HTTP, err = vm.Create(ctx, lg, vm.Options{Name: HTTPVM, Image: "node:24-alpine", MemoryMiB: 1024,
		Network: network(), Publish: map[int]int{guestHTTP: port}}); err != nil {
		return s, err
	}
	for _, x := range []struct {
		v    *vm.VM
		pkgs string
	}{{s.Stdio, memoryPkg + " " + everythPkg}, {s.HTTP, everythPkg}} {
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
	res, err := s.Stdio.Exec(ctx, "printf %s \"$"+SecretVar+"\"", time.Minute)
	if err != nil {
		return s, err
	}
	s.Placeholder = res.Stdout
	return s, nil
}

func (s *Stack) logf(f string, a ...any) {
	s.mu.Lock()
	l := s.cur
	s.mu.Unlock()
	l(f, a...)
}

// SetLog changes the logger that the aggregator and the backends use. A test
// sets its own, so their messages go to the log of the running test.
func (s *Stack) SetLog(l aggregator.Logf) {
	s.mu.Lock()
	s.cur = l
	s.mu.Unlock()
}

// HTTPServerCmd is the command of the HTTP server in its VM.
func HTTPServerCmd() (string, []string) {
	return "env", []string{"HOST=0.0.0.0", fmt.Sprintf("PORT=%d", guestHTTP), "mcp-server-everything", "streamableHttp"}
}

// StartAggregator starts the aggregator on addr (127.0.0.1:0: a free port) and waits for the backends.
func (s *Stack) StartAggregator(addr string) error {
	s.MemBackend = aggregator.NewStdio(s.Log, Memory, s.Stdio.Sandbox(), "mcp-server-memory")
	cmd, args := HTTPServerCmd()
	s.HTTPBackend = aggregator.NewHTTP(s.Log, Everything, s.HTTP.Sandbox(), s.HTTPPort, cmd, args...)
	s.Agg = aggregator.New(s.Log, s.MemBackend, s.HTTPBackend)
	url, err := s.Agg.Serve(addr)
	if err != nil {
		return err
	}
	s.URL = url
	return s.Agg.WaitUp(90 * time.Second)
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
