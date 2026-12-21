// Package proxy is the registry proxy of one VM: an HTTPS forward proxy that
// intercepts TLS and serves only the registry API. The VM sets HTTPS_PROXY to
// it with a proxy token, and trusts its CA. For a configured registry the proxy
// adds the credential of the host; any other registry is reached anonymously,
// for pull only. The VM never holds a registry credential.
package proxy

import (
	"context"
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

// Exchange is one response of the proxy to the VM, for the tests.
type Exchange struct {
	Method, Host, Path string
	Status             int
	Header             http.Header
	Body               []byte // what the VM got
}

// Config describes one proxy.
type Config struct {
	Registries []Registry
	Addr       string         // default 127.0.0.1:0
	Logger     *slog.Logger   // default: slog.Default()
	OnResponse func(Exchange) // optional
	// Anonymous is the transport of the unconfigured registries; nil: the
	// public-only dialer. Tests only. Redirects and token servers of every
	// registry always use the public-only dialer.
	Anonymous http.RoundTripper
	// Listener, when set, replaces Addr (the daemon of 04 gives a Unix socket).
	Listener net.Listener
	// StateDir, when set, keeps the CA and the token in files (mode 0600), so
	// that a restarted proxy keeps what the VM already has.
	StateDir string
	// NoToken accepts every client: the socket identifies the VM (T3).
	NoToken bool
	// Pull are the unconfigured registries (folded host[:port]) that the VM
	// may pull from anonymously. nil: any public registry (the default, as
	// experiment 03). Not nil (opt-in): a CONNECT to any other host is
	// refused, so the proxy is not an egress path around network.allow.
	Pull []string
}

// Timeouts of the two servers. No read or write timeout: a blob stream can
// last long. Variables for the tests.
var (
	headerTimeout = 30 * time.Second // also bounds the TLS handshake of a tunnel
	idleTimeout   = 2 * time.Minute  // between two requests on one connection
)

const maxHeaderBytes = 64 << 10

// Proxy is a running proxy.
type Proxy struct {
	ln       net.Listener
	token    Secret
	noToken  bool
	ca       *ca
	log      *slog.Logger
	observe  func(Exchange)
	anonRT   http.RoundTripper
	otherRT  http.RoundTripper // every host that is not a registry itself
	outer    *http.Server
	inner    *http.Server
	conns    *chanListener
	push     map[string][]string // host -> globs, configured registries only
	pull     map[string]bool     // anonymous registries; nil: any host
	mu       sync.Mutex
	ups      map[string]*upstream // configured registries
	anon     map[string]*upstream // unconfigured registries, made on demand, at most maxAnonymous
	sessions map[string]session   // upload id -> session, at most maxSessions
}

// Start listens and serves.
func Start(c Config) (*Proxy, error) {
	if c.Addr == "" {
		c.Addr = "127.0.0.1:0"
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	p := &Proxy{log: c.Logger, observe: c.OnResponse, anonRT: c.Anonymous, otherRT: publicOnly(),
		push: map[string][]string{}, ups: map[string]*upstream{}, anon: map[string]*upstream{}, sessions: map[string]session{}}
	if p.anonRT == nil {
		p.anonRT = p.otherRT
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
	p.noToken = c.NoToken
	if p.ln = c.Listener; p.ln == nil {
		if p.ln, err = net.Listen("tcp", c.Addr); err != nil {
			return nil, err
		}
	}
	p.conns = newChanListener(p.ln.Addr())
	p.inner = &http.Server{Handler: http.HandlerFunc(p.serveAPI),
		ReadHeaderTimeout: headerTimeout, IdleTimeout: idleTimeout, MaxHeaderBytes: maxHeaderBytes,
		ConnContext: func(ctx context.Context, c net.Conn) context.Context {
			return context.WithValue(ctx, hostKey{}, c.(*hostConn).host)
		}, ErrorLog: log.New(io.Discard, "", 0)}
	p.outer = &http.Server{Handler: http.HandlerFunc(p.serveProxy),
		ReadHeaderTimeout: headerTimeout, IdleTimeout: idleTimeout, MaxHeaderBytes: maxHeaderBytes,
		ErrorLog: log.New(io.Discard, "", 0)}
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

// Port is the TCP port of the proxy on the host.
func (p *Proxy) Port() int {
	if a, ok := p.ln.Addr().(*net.TCPAddr); ok {
		return a.Port
	}
	return 0
}

// Token is the proxy token of the VM.
func (p *Proxy) Token() Secret { return p.token }

// CAPEM is the CA certificate that the VM must trust (no private key).
func (p *Proxy) CAPEM() []byte { return p.ca.pem }

// URL is the HTTPS_PROXY value for a VM that reaches the host at gw.
func (p *Proxy) URL(gw string) Secret {
	return Secret(fmt.Sprintf("http://%s:%s@%s", ProxyUser, p.token.Reveal(), net.JoinHostPort(gw, fmt.Sprint(p.Port()))))
}

// Close stops the proxy and every connection.
func (p *Proxy) Close() {
	p.outer.Close() //nolint:errcheck
	p.inner.Close() //nolint:errcheck
}

// --- The registry side: the requests inside the TLS tunnel ---

type hostKey struct{}

func (p *Proxy) serveAPI(w http.ResponseWriter, r *http.Request) {
	host := r.Context().Value(hostKey{}).(string) // the CONNECT host; the Host header is ignored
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
		p.seen(r, host, http.StatusOK, w.Header(), nil)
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
		if err == errPath {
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
