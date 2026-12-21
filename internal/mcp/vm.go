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

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/internal/config"
	"la-boiste/internal/image"
	"la-boiste/internal/netrule"
	"la-boiste/internal/secrets"
	"la-boiste/internal/state"
)

// maxLifetime is the longest life of a MicroVM that the runtime accepts.
const maxLifetime = 183 * 24 * time.Hour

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

	hostPort int           // HTTP: the port of 127.0.0.1 that reaches the server
	tls      *ms.TLSConfig // tests only: trust a local upstream

	mu sync.Mutex
	sb *ms.Sandbox
}

// vmName is the name of the MicroVM of a server of an environment.
func vmName(env, server string) string { return env + "-mcp-" + server }

func (v *vmServer) vmName() string { return vmName(v.env, v.name) }

// endpoint is the URL of the MCP endpoint of an HTTP server, seen from the Host.
func (v *vmServer) endpoint() string {
	if v.cfg.Port == 0 {
		return ""
	}
	return (&url.URL{Scheme: "http", Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(v.hostPort)), Path: v.cfg.Path}).String()
}

// sandbox returns the running MicroVM, and creates it if needed.
func (v *vmServer) sandbox(ctx context.Context) (*ms.Sandbox, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.sb != nil {
		if st, err := v.sb.Status(ctx); err == nil && strings.EqualFold(string(st), "running") {
			return v.sb, nil
		}
		v.sb.Close() //nolint:errcheck // release only
		v.sb = nil
	}
	remove(ctx, v.vmName()) // a stopped or crashed one, or one of a dead daemon
	opts, err := v.options(ctx)
	if err != nil {
		return nil, err
	}
	var sb *ms.Sandbox
	for attempt := 1; attempt <= 3; attempt++ { // the SDK fails now and then on the registry
		if sb, err = ms.CreateSandbox(ctx, v.vmName(), opts...); err == nil {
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

func (v *vmServer) options(ctx context.Context) ([]ms.SandboxOption, error) {
	img, err := ensureImage(ctx, v.dir, v.name, v.cfg.Image, v.run)
	if err != nil {
		return nil, fmt.Errorf("image: %w", err)
	}
	mem, err := config.MiB(v.cfg.Resources.Memory)
	if err != nil {
		return nil, err
	}
	// Everything is denied but the rules. TLS interception: without it, msb
	// resets HTTPS to an allowed domain, and it cannot read the headers to
	// substitute a secret. No AllowDNS rule: the DNS proxy then answers only the
	// names of the rules (experiment 05, T8 and T17).
	net := &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny}
	allow := append(append([]string{}, v.root...), v.cfg.AllowOutbound...)
	if len(allow) > 0 {
		net.TLS = &ms.TLSConfig{}
	}
	if v.tls != nil {
		net.TLS = v.tls
	}
	net.Rules = rules(allow)
	o := []ms.SandboxOption{ms.WithImage(img), ms.WithRegistryAnonymous(), ms.WithMemory(mem),
		ms.WithCPUs(uint8(v.cfg.Resources.CPUs)), ms.WithNetwork(net), ms.WithMaxDuration(maxLifetime)}
	env, err := secrets.Env(v.cfg.Env, v.run)
	if err != nil {
		return nil, err
	}
	if len(env) > 0 {
		o = append(o, ms.WithEnv(env))
	}
	entries, err := secrets.Entries(v.cfg.Secrets, v.run)
	if err != nil {
		return nil, err
	}
	if len(entries) > 0 {
		o = append(o, ms.WithSecrets(entries...))
	}
	mounts, err := secrets.Mounts(v.env, v.cfg.Mounts)
	if err != nil {
		return nil, err
	}
	if len(mounts) > 0 {
		o = append(o, ms.WithMounts(mounts))
	}
	if v.cfg.Port != 0 {
		o = append(o, ms.WithPortBindings(ms.PortBinding{Bind: "127.0.0.1", HostPort: uint16(v.hostPort), GuestPort: uint16(v.cfg.Port)}))
	}
	return o, nil
}

// rules maps "target[:port][/udp]" to msb rules.
func rules(allow []string) []ms.PolicyRule { return netrule.Rules(allow) }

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
	if sb, err := ms.GetSandbox(ctx, name); err == nil {
		sb.Kill(ctx) //nolint:errcheck // a stopped one is removed anyway
		sb.Close()   //nolint:errcheck // release only
	}
	ms.RemoveSandbox(ctx, name) //nolint:errcheck // absent is fine
}

// Start runs the server. It is the Runner of the aggregator. `command` replaces
// the command of the image, split into arguments, with no shell.
func (v *vmServer) Start(ctx context.Context, stdio bool, out io.Writer) (Proc, io.WriteCloser, error) {
	sb, err := v.sandbox(ctx)
	if err != nil {
		return nil, nil, err
	}
	opts := []ms.ExecOption{ms.WithExecStdinNull()}
	if stdio {
		opts = []ms.ExecOption{ms.WithExecStdinPipe()}
	}
	var h *ms.ExecHandle
	if args := strings.Fields(v.cfg.Command); len(args) > 0 {
		h, err = sb.ExecStream(ctx, args[0], args[1:], opts...)
	} else {
		h, err = sb.ExecDefaultStream(ctx, opts...)
	}
	if err != nil {
		return nil, nil, err
	}
	p := &vmProc{h: h, done: make(chan struct{})}
	var sink io.WriteCloser
	if stdio {
		sink = h.TakeStdin()
	}
	go p.pump(v.log.With("server", v.name), out)
	return p, sink, nil
}

// vmProc is one process in a MicroVM, started with ExecStream.
type vmProc struct {
	mu   sync.Mutex
	h    *ms.ExecHandle
	pid  uint32
	done chan struct{}
}

func (p *vmProc) PID() uint32 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.pid
}

func (p *vmProc) Kill()                 { p.h.Kill(context.Background()) } //nolint:errcheck // already dead is fine
func (p *vmProc) Done() <-chan struct{} { return p.done }

func (p *vmProc) pump(log *slog.Logger, out io.Writer) {
	defer close(p.done)
	if c, ok := out.(io.Closer); ok {
		defer c.Close()
	}
	for {
		ev, err := p.h.Recv(context.Background())
		if err != nil {
			log.Info("process: recv", "service", "mcp", "err", err)
			return
		}
		switch ev.Kind {
		case ms.ExecEventStarted:
			p.mu.Lock()
			p.pid = ev.PID
			p.mu.Unlock()
		case ms.ExecEventStdout:
			if out != nil {
				out.Write(ev.Data) //nolint:errcheck // reader gone
			}
		case ms.ExecEventStderr:
			log.Info("process: stderr", "service", "mcp", "line", trunc(string(ev.Data)))
		case ms.ExecEventExited, ms.ExecEventFailed, ms.ExecEventDone:
			log.Info("process: ended", "service", "mcp", "pid", p.PID(), "code", ev.ExitCode)
			return
		}
	}
}

func trunc(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 160 {
		s = s[:160] + "..."
	}
	return s
}

// ensureImage builds the image of a server if needed. A panic in the builder
// must not kill the daemon: the aggregator tries again later.
func ensureImage(ctx context.Context, d state.Dir, server string, img config.Image, run config.Runner) (ref string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("image build panic: %v", r)
		}
	}()
	return image.Ensure(ctx, d, "mcp-"+server, img, image.Options{Run: run})
}
