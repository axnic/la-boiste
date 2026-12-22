// Package proxy is the registry proxy of one VM: an HTTPS forward proxy that
// intercepts TLS and serves only the registry API. The VM sets HTTPS_PROXY to
// it with a proxy token, and trusts its CA. For a configured registry the proxy
// adds the credential of the host; any other registry is reached anonymously,
// for pull only. The VM never holds a registry credential.
package proxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// FoldHost lowercases host[:port], drops ":443" and folds the Docker Hub
// aliases into "docker.io".
func FoldHost(host string) string {
	host = strings.TrimSuffix(strings.ToLower(host), ":443")
	switch host {
	case "index.docker.io", "registry-1.docker.io":
		return "docker.io"
	}

	return host
}

// ProxyUser is the user name of the proxy URL. Only the token is checked.
const ProxyUser = "la-boiste"

// Registry is one configured registry.
type Registry struct {
	Host     string // as the VM names it: host[:port], folded (see FoldHost)
	URL      string // upstream base URL; tests point it to a local registry
	Username string
	Password Secret
	Renew    func() (Secret, error) // nil: the password is static
	Push     []string               // repository globs; empty: no push
}

// Config describes one proxy.
type Config struct {
	Registries []Registry
	Logger     *slog.Logger // default: slog.Default()
	// Listener, when set, is where the proxy serves. Default: 127.0.0.1:0.
	Listener net.Listener
	// StateDir, when set, keeps the CA and the token in files (mode 0600), so
	// that a restarted proxy keeps what the VM already has.
	StateDir string
	// Pull are the unconfigured registries (folded host[:port]) that the VM
	// may pull from anonymously. nil: any public registry (the default).
	// Not nil (opt-in): a CONNECT to any other host is refused, so the proxy
	// is not an egress path around network.allow.
	Pull []string
}

// Timeouts of the two servers. No read or write timeout: a blob stream can
// last long.
const (
	headerTimeout = 30 * time.Second // also bounds the TLS handshake of a tunnel
	idleTimeout   = 2 * time.Minute  // between two requests on one connection
)

const maxHeaderBytes = 64 << 10

// Proxy is a running proxy.
type Proxy struct {
	ln                         net.Listener
	token                      Secret
	ca                         *ca
	log                        *slog.Logger
	anonRT                     http.RoundTripper // unconfigured registries (the public-only dialer)
	headerTimeout, idleTimeout time.Duration
	otherRT                    http.RoundTripper // every host that is not a registry itself
	outer                      *http.Server
	inner                      *http.Server
	conns                      *chanListener
	push                       map[string][]string // host -> globs, configured registries only
	pull                       map[string]bool     // anonymous registries; nil: any host
	mu                         sync.Mutex
	ups                        map[string]*upstream // configured registries
	anon                       map[string]*upstream // unconfigured registries, made on demand, at most maxAnonymous
	sessions                   map[string]session   // upload id -> session, at most maxSessions
}

// Start listens and serves. ctx bounds the start only: the proxy serves until
// Close.
func Start(ctx context.Context, c Config) (*Proxy, error) { return start(ctx, c) }

// option changes a proxy before it serves. Tests only: they reach what
// production never changes.
type option func(*Proxy)

func start(ctx context.Context, c Config, opts ...option) (*Proxy, error) {
	if c.Logger == nil {
		c.Logger = slog.Default()
	}

	p := &Proxy{
		log: c.Logger, otherRT: publicOnly(), headerTimeout: headerTimeout, idleTimeout: idleTimeout,
		push: map[string][]string{}, ups: map[string]*upstream{}, anon: map[string]*upstream{}, sessions: map[string]session{},
	}

	p.anonRT = p.otherRT
	for _, o := range opts {
		o(p)
	}

	if c.Pull != nil {
		p.pull = map[string]bool{}
		for _, h := range c.Pull {
			p.pull[FoldHost(h)] = true
		}
	}

	for _, r := range c.Registries {
		h := FoldHost(r.Host)
		if _, dup := p.ups[h]; dup {
			return nil, fmt.Errorf("registry %s: configured twice", h)
		}

		u, err := newUpstream(h, upstreamURL(r.URL), r.Username, r.Password, r.Renew, plainTransport(), p.otherRT, p.log)
		if err != nil {
			return nil, err
		}

		p.ups[h], p.push[h] = u, r.Push
	}

	var err error
	if c.StateDir != "" {
		p.ca, err = loadOrNewCA(c.StateDir)
	} else {
		p.ca, err = newCA()
	}

	if err != nil {
		return nil, err
	}

	if p.token, err = loadOrNewToken(c.StateDir); err != nil {
		return nil, err
	}

	if p.ln = c.Listener; p.ln == nil {
		if p.ln, err = new(net.ListenConfig).Listen(ctx, "tcp", "127.0.0.1:0"); err != nil {
			return nil, err
		}
	}

	p.conns = newChanListener(p.ln.Addr())
	p.inner = &http.Server{
		Handler:           http.HandlerFunc(p.serveAPI),
		ReadHeaderTimeout: p.headerTimeout, IdleTimeout: p.idleTimeout, MaxHeaderBytes: maxHeaderBytes,
		ConnContext: func(ctx context.Context, c net.Conn) context.Context {
			if hc, ok := c.(*hostConn); ok {
				return withHost(ctx, hc.host)
			}

			return ctx
		}, ErrorLog: log.New(io.Discard, "", 0),
	}

	p.outer = &http.Server{
		Handler:           http.HandlerFunc(p.serveProxy),
		ReadHeaderTimeout: p.headerTimeout, IdleTimeout: p.idleTimeout, MaxHeaderBytes: maxHeaderBytes,
		ErrorLog: log.New(io.Discard, "", 0),
	}
	go p.inner.Serve(p.conns) //nolint:errcheck // ends at Close
	go p.outer.Serve(p.ln)    //nolint:errcheck // ends at Close

	return p, nil
}

// upstreamURL maps the Docker Hub name to its API host.
func upstreamURL(raw string) string {
	u, err := url.Parse(raw)
	if err == nil && FoldHost(u.Host) == "docker.io" {
		u.Host = "registry-1.docker.io"

		return u.String()
	}

	return raw
}

// Token is the proxy token of the VM.
func (p *Proxy) Token() Secret { return p.token }

// CAPEM is the CA certificate that the VM must trust (no private key).
func (p *Proxy) CAPEM() []byte { return p.ca.pem }

// Close stops the proxy and every connection.
func (p *Proxy) Close() {
	p.outer.Close() //nolint:errcheck
	p.inner.Close() //nolint:errcheck
}

// --- The registry side: the requests inside the TLS tunnel ---

// hostKey is the context key of the host named by the CONNECT of a tunnel. Its
// value is a string. The ConnContext of the inner server writes it (withHost),
// and serveAPI reads it (hostFrom).
type hostKey struct{}

// withHost returns ctx with the CONNECT host of the tunnel.
func withHost(ctx context.Context, host string) context.Context {
	return context.WithValue(ctx, hostKey{}, host)
}

// hostFrom returns the CONNECT host that withHost put in ctx.
func hostFrom(ctx context.Context) (string, bool) {
	host, ok := ctx.Value(hostKey{}).(string)

	return host, ok
}

func (p *Proxy) serveAPI(w http.ResponseWriter, r *http.Request) {
	host, ok := hostFrom(r.Context()) // the CONNECT host; the Host header is ignored
	if !ok {
		// The inner server serves only tunnels: this does not occur.
		p.fail(w, r, "", http.StatusInternalServerError, "UNKNOWN", "request outside a tunnel")

		return
	}

	esc := r.URL.EscapedPath()
	if esc == "/v2/" || esc == "/v2" {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			p.fail(w, r, host, http.StatusMethodNotAllowed, "UNSUPPORTED", errMethod.Error())

			return
		}
		// No challenge: the VM must not look for a credential.
		w.Header().Set("Docker-Distribution-Api-Version", "registry/2.0")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if r.Method == http.MethodGet {
			io.WriteString(w, "{}") //nolint:errcheck
		}

		p.seen(r, host, http.StatusOK)

		return
	}

	rt, err := parse(r.Method, esc)
	if err == nil {
		p.mu.Lock()
		globs, configured := p.push[host]
		p.mu.Unlock()

		err = allow(rt, configured, globs)
	}

	if err != nil {
		status := http.StatusForbidden
		if errors.Is(err, errPath) {
			status = http.StatusNotFound
		}

		p.fail(w, r, host, status, "DENIED", err.Error())

		return
	}

	p.forward(w, r, host, rt)
}

// upstreamFor returns the upstream of host: the configured one, or an
// anonymous one made on first use.
func (p *Proxy) upstreamFor(host string) (*upstream, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if u, ok := p.ups[host]; ok {
		return u, nil
	}

	if u, ok := p.anon[host]; ok {
		return u, nil
	}

	u, err := newUpstream(host, upstreamURL("https://"+host), "", "", nil, p.anonRT, p.otherRT, p.log)
	if err != nil {
		return nil, err
	}

	evictOne(p.anon, maxAnonymous)
	p.anon[host] = u

	return u, nil
}
