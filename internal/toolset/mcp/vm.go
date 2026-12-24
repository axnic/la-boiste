package mcp

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/image"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
)

// vmServer is the MicroVM of one MCP server. It is created on first use, and
// created again if it is gone (the aggregator restarts the server with a
// delay that grows).
type vmServer struct {
	dir  state.Dir
	env  string // name of the environment
	name string // name of the server
	cfg  config.MCPServer
	root []string // rules that every MCP server gets: root + toolset.mcp
	run  config.Runner
	log  *slog.Logger

	hostPort int      // HTTP: the port of 127.0.0.1 that reaches the server
	tls      *msb.TLS // tests only: trust a local upstream

	mu sync.Mutex
	sb *msb.Sandbox
}

// VMName is the name of the MicroVM of a server of an environment.
func VMName(env, server string) string { return env + "-mcp-" + server }

func (v *vmServer) vmName() string { return VMName(v.env, v.name) }

// endpoint is the URL of the MCP endpoint of an HTTP server, seen from the Host.
func (v *vmServer) endpoint() string {
	if v.cfg.Port == 0 {
		return ""
	}

	return (&url.URL{Scheme: "http", Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(v.hostPort)), Path: v.cfg.Path}).String()
}

// sandbox returns the running MicroVM, and creates it if needed.
func (v *vmServer) sandbox(ctx context.Context) (*msb.Sandbox, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.sb != nil {
		if v.sb.IsRunning(ctx) {
			return v.sb, nil
		}

		v.sb.Close() //nolint:errcheck // release only
		v.sb = nil
	}

	remove(ctx, v.vmName()) // a stopped or crashed one, or one of a dead daemon

	cfg, err := v.config(ctx)
	if err != nil {
		return nil, err
	}

	var sb *msb.Sandbox
	for attempt := 1; attempt <= 3; attempt++ { // the SDK fails now and then on the registry
		if sb, err = msb.Create(ctx, v.vmName(), cfg); err == nil {
			break
		}

		v.log.Warn("create the MicroVM", "server", v.name, "attempt", attempt, "err", err)
		remove(ctx, v.vmName())

		select {
		case <-time.After(time.Duration(attempt) * 2 * time.Second):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	if err != nil {
		return nil, err
	}

	v.log.Info("MicroVM created", "server", v.name)
	v.sb = sb

	return sb, nil
}

// config is the MicroVM of the server.
func (v *vmServer) config(ctx context.Context) (msb.Config, error) {
	img, err := ensureImage(ctx, v.dir, v.name, v.cfg.Image, v.run)
	if err != nil {
		return msb.Config{}, fmt.Errorf("image: %w", err)
	}

	mem, err := config.MiB(v.cfg.Resources.Memory)
	if err != nil {
		return msb.Config{}, err
	}

	env, err := v.cfg.ReadEnv(v.run)
	if err != nil {
		return msb.Config{}, err
	}

	sec, err := sandbox.Secrets(v.cfg.Secrets, v.run)
	if err != nil {
		return msb.Config{}, err
	}

	mounts, err := sandbox.Mounts(v.env, v.cfg.Workload, nil)
	if err != nil {
		return msb.Config{}, err
	}

	cfg := msb.Config{
		Image:     img,
		MemoryMiB: mem,
		CPUs:      uint8(v.cfg.Resources.CPUs), //nolint:gosec // the schema bounds the CPUs
		Network:   v.network(),
		Env:       env,
		Secrets:   sec,
		Mounts:    mounts,
	}
	if v.cfg.Port != 0 {
		cfg.LoopbackPorts = map[uint16]uint16{uint16(v.hostPort): uint16(v.cfg.Port)} //nolint:gosec // ports fit in 16 bits
	}

	return cfg, nil
}

// network is the outbound policy of the MicroVM. Everything is denied but the
// rules. TLS interception: without it, msb resets HTTPS to an allowed domain,
// and it cannot read the headers to substitute a secret. No rule for DNS: the
// DNS proxy then answers only the names of the rules. A refused HTTP request
// gets a JSON answer that names the policy.
func (v *vmServer) network() *msb.Network {
	allow := append(append([]string{}, v.root...), v.cfg.AllowOutbound...)
	net := &msb.Network{Allow: allow, Deny: v.cfg.DenyOutbound, Profiles: v.cfg.Profiles, HasDenyResponse: true,
		IsRelaxed: config.Relaxed(allow, v.cfg.Strict)}

	if len(net.Allow) > 0 || len(net.Profiles) > 0 {
		net.TLS = &msb.TLS{}
	}

	if v.tls != nil {
		net.TLS = v.tls
	}

	return net
}

// close stops and removes the MicroVM.
func (v *vmServer) close(ctx context.Context) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.sb != nil {
		v.sb.Close() //nolint:errcheck // release only
		v.sb = nil
	}

	remove(ctx, v.vmName())
}

func remove(ctx context.Context, name string) {
	if sb, err := msb.Get(ctx, name); err == nil {
		sb.Kill(ctx) //nolint:errcheck // a stopped one is removed anyway
		sb.Close()   //nolint:errcheck // release only
	}

	msb.Remove(ctx, name) //nolint:errcheck // absent is fine
}

// Start runs the server. It is the Runner of the aggregator. `command` replaces
// the command of the image, split into arguments, with no shell.
func (v *vmServer) Start(ctx context.Context, stdio bool, out io.Writer) (Proc, io.WriteCloser, error) {
	sb, err := v.sandbox(ctx)
	if err != nil {
		return nil, nil, err
	}

	h, err := sb.Stream(ctx, strings.Fields(v.cfg.Command), stdio)
	if err != nil {
		return nil, nil, err
	}

	p := &vmProc{h: h, done: make(chan struct{})}

	var sink io.WriteCloser
	if stdio {
		sink = h.Stdin()
	}

	go p.pump(v.log.With("server", v.name), out)

	return p, sink, nil
}

// vmProc is one process in a MicroVM, started with Stream.
type vmProc struct {
	mu   sync.Mutex
	h    *msb.Process
	pid  uint32
	done chan struct{}
}

// PID implements Proc: the PID of the server process in the MicroVM.
func (p *vmProc) PID() uint32 {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.pid
}

// Kill implements Proc.
func (p *vmProc) Kill() { p.h.Kill(context.Background()) } //nolint:errcheck // already dead is fine

// Done implements Proc.
func (p *vmProc) Done() <-chan struct{} { return p.done }

func (p *vmProc) pump(log *slog.Logger, out io.Writer) {
	defer close(p.done)

	if c, ok := out.(io.Closer); ok {
		defer func() { _ = c.Close() }() // tells the reader that the stream ended
	}

	for {
		ev, err := p.h.Recv(context.Background())
		if err != nil {
			log.Info("process: recv", "service", "mcp", "err", err)

			return
		}

		switch ev.Kind {
		case msb.EventStarted:
			p.mu.Lock()
			p.pid = ev.PID
			p.mu.Unlock()
		case msb.EventStdout:
			if out != nil {
				out.Write(ev.Data) //nolint:errcheck // reader gone
			}
		case msb.EventStderr:
			log.Info("process: stderr", "service", "mcp", "line", sandbox.Trunc(string(ev.Data), 160))
		case msb.EventEnded:
			log.Info("process: ended", "service", "mcp", "pid", p.PID(), "code", ev.ExitCode)

			return
		case msb.EventOther:
			// Nothing to relay.
		}
	}
}

// ensureImage builds the image of a server if needed. A panic in the builder
// must not kill the daemon: the aggregator tries again later.
func ensureImage(ctx context.Context, d state.Dir, server string, img config.Image, run config.Runner) (ref string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("image build panic: %v", r)
		}
	}()

	return image.Ensure(ctx, d, config.MCPImageName(server), img, image.Options{Run: run})
}
