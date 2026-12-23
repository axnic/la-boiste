// Package registry is the registry proxy service of the daemon: the container
// engine of the MicroVM pulls and pushes through it, and never holds a
// registry credential.
package registry

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/toolset/registry/proxy"
)

// port is the vsock port, and the TCP port of the guest relay (127.0.0.1).
const port = 5000

// Service runs the registry proxy on a Unix socket of the state directory and
// relays it into the MicroVM.
type Service struct {
	d    state.Dir
	spec *config.Spec
	run  config.Runner
	ln   net.Listener
	px   *proxy.Proxy

	skipped int // registries with no password, skipped at Start
}

// New returns the registry service of spec. run reads the passwords that come
// from a command.
func New(d state.Dir, spec *config.Spec, run config.Runner) *Service {
	return &Service{d: d, spec: spec, run: run}
}

// Name identifies the service in logs.
func (s *Service) Name() string { return "registry" }

func (s *Service) sock() string { return s.d.Path("registry.sock") }

// Start opens the socket and the proxy. A registry whose password is not
// available is skipped with a warning: the daemon still starts.
func (s *Service) Start(ctx context.Context) ([]sandbox.Route, error) {
	regs := registries(s.spec, s.run)
	s.skipped = len(s.spec.Toolset.Registries) - len(regs)

	ln, err := sandbox.ListenUnix(ctx, s.sock())
	if err != nil {
		return nil, err
	}
	// The CA and the token live in the state directory: a restarted daemon
	// keeps what the MicroVM already trusts. No Pull list: open to every public
	// registry (product choice).
	s.px, err = proxy.Start(ctx, proxy.Config{Registries: regs, Listener: ln, StateDir: string(s.d), Logger: slog.Default().With("service", "registry")})
	if err != nil {
		_ = ln.Close() // the start failed: the proxy error is the one to report

		return nil, err
	}

	s.ln = ln

	return []sandbox.Route{{HostSocket: s.sock(), Port: port}}, nil
}

// registries reads the credentials of the configured registries.
func registries(spec *config.Spec, run config.Runner) []proxy.Registry {
	var regs []proxy.Registry

	for host, r := range spec.Toolset.Registries {
		pass, err := readPassword(r, run)
		if err != nil {
			slog.Warn("registry skipped: no password", "registry", host, "err", err)

			continue
		}

		reg := proxy.Registry{Host: host, URL: "https://" + host, Username: r.Username, Password: proxy.Secret(pass), Push: r.Push}
		if r.Password.From.Command != "" { // a command renews the credential after a 401
			src := r.Password.From
			reg.Renew = func() (proxy.Secret, error) {
				v, err := src.Read(run)

				return proxy.Secret(v), err
			}
		}

		regs = append(regs, reg)
	}

	return regs
}

func readPassword(r config.Registry, run config.Runner) (string, error) {
	if r.Password.From == (config.Source{}) {
		return "", nil // anonymous
	}

	return r.Password.From.Read(run)
}

// Provision relays the proxy port of the MicroVM to the service. With restart,
// it first stops the relay of a previous daemon.
func (s *Service) Provision(ctx context.Context, g *sandbox.Guest, restart bool) error {
	return g.RelayTCP(ctx, fmt.Sprintf("127.0.0.1:%d", port), port, restart)
}

// Report gives the address of the proxy in the sandbox, and the registries
// skipped for want of a password.
func (s *Service) Report() state.Health {
	h := state.Health{Detail: fmt.Sprintf("127.0.0.1:%d", port)}
	if s.skipped > 0 {
		h.Detail += fmt.Sprintf(", %d registry(ies) skipped: no password", s.skipped)
	}

	if s.px != nil {
		h.Requests, h.Bytes = s.px.Traffic()
	}

	return h
}

// CAPEM is the CA that the MicroVM must trust.
// It is nil until the service has started.
func (s *Service) CAPEM() []byte {
	if s.px == nil {
		return nil
	}

	return s.px.CAPEM()
}

// ProxyURL is the proxy of the container engine in the MicroVM. It holds the
// token: write it to a 0600 file, never to a log. It is empty until the service
// has started.
func (s *Service) ProxyURL() proxy.Secret {
	if s.px == nil {
		return ""
	}

	return proxy.Secret(fmt.Sprintf("http://%s:%s@127.0.0.1:%d", proxy.ProxyUser, s.px.Token().Reveal(), port))
}

// Close stops the proxy and removes its socket.
func (s *Service) Close() {
	if s.px != nil {
		s.px.Close()
	}

	_ = os.Remove(s.sock()) // the socket may never have been made
}
