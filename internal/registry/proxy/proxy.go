// Package proxy is the registry proxy of one VM: an HTTPS forward proxy that
// intercepts TLS and serves only the registry API. The VM sets HTTPS_PROXY to
// it with a proxy token, and trusts its CA. For a configured registry the proxy
// adds the credential of the host; any other registry is reached anonymously,
// for pull only. The VM never holds a registry credential.
package proxy

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Secret is a string that never prints: %v, %+v, %#v and JSON show a placeholder.
type Secret string

func (Secret) String() string               { return "[REDACTED]" }
func (Secret) GoString() string             { return "[REDACTED]" }
func (Secret) MarshalText() ([]byte, error) { return []byte("[REDACTED]"), nil }

// Reveal returns the secret. Call it only where the secret must be written.
func (s Secret) Reveal() string { return string(s) }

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
	Addr       string // default 127.0.0.1:0
	Logf       func(format string, args ...any)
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
	logf     func(string, ...any)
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

type session struct {
	host, repo string
	url        *url.URL // upload URL given by the upstream; the VM never sees it
}

// Start listens and serves.
func Start(c Config) (*Proxy, error) {
	if c.Addr == "" {
		c.Addr = "127.0.0.1:0"
	}
	if c.Logf == nil {
		c.Logf = log.Printf
	}
	p := &Proxy{logf: c.Logf, observe: c.OnResponse, anonRT: c.Anonymous, otherRT: publicOnly(),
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
		u, err := newUpstream(h, upstreamURL(r.URL), r.Username, r.Password, r.Renew, plainTransport(), p.otherRT, p.logf)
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

// loadOrNewToken reads the token of a state directory, or makes one (and
// writes it there when dir is set).
func loadOrNewToken(dir string) (Secret, error) {
	path := ""
	if dir != "" {
		path = filepath.Join(dir, "token")
		if b, err := os.ReadFile(path); err == nil && len(b) == 64 {
			return Secret(b), nil
		}
	}
	b := make([]byte, 32)
	rand.Read(b) //nolint:errcheck // never fails
	t := hex.EncodeToString(b)
	if path != "" {
		if err := os.WriteFile(path, []byte(t), 0o600); err != nil {
			return "", err
		}
	}
	return Secret(t), nil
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

// --- The proxy side: CONNECT only ---

func (p *Proxy) authorized(r *http.Request) bool {
	if p.noToken {
		return true
	}
	v, ok := strings.CutPrefix(r.Header.Get("Proxy-Authorization"), "Basic ")
	if !ok {
		return false
	}
	b, err := base64.StdEncoding.DecodeString(v)
	if err != nil {
		return false
	}
	_, pass, _ := strings.Cut(string(b), ":")
	return subtle.ConstantTimeCompare([]byte(pass), []byte(p.token.Reveal())) == 1
}

func (p *Proxy) serveProxy(w http.ResponseWriter, r *http.Request) {
	if !p.authorized(r) {
		w.Header().Set("Proxy-Authenticate", `Basic realm="la-boiste"`)
		p.plain(w, r, http.StatusProxyAuthRequired, "proxy token required")
		return
	}
	if r.Method != http.MethodConnect {
		p.plain(w, r, http.StatusForbidden, "only HTTPS to registries (CONNECT) is allowed")
		return
	}
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		p.plain(w, r, http.StatusBadRequest, "want CONNECT host:port")
		return
	}
	client := FoldHost(net.JoinHostPort(host, port))
	p.mu.Lock()
	_, configured := p.push[client]
	p.mu.Unlock()
	if port != "443" && !configured {
		p.plain(w, r, http.StatusForbidden, "only port 443, or the port of a configured registry, is allowed")
		return
	}
	if !configured && p.pull != nil && !p.pull[client] {
		p.plain(w, r, http.StatusForbidden, "only the configured and the declared pull registries are served")
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		p.plain(w, r, http.StatusInternalServerError, "cannot hijack")
		return
	}
	conn, buf, err := hj.Hijack()
	if err != nil {
		return
	}
	if _, err := conn.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n")); err != nil {
		conn.Close()
		return
	}
	p.logf("connect host=%s", client)
	name := strings.ToLower(host)
	tc := tls.Server(&bufConn{Conn: conn, r: buf.Reader}, &tls.Config{
		MinVersion: tls.VersionTLS12,
		NextProtos: []string{"http/1.1"},
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			return p.ca.leaf(name) // the CONNECT host, never the SNI
		},
	})
	p.conns.push(&hostConn{Conn: tc, host: client})
}

func (p *Proxy) plain(w http.ResponseWriter, r *http.Request, status int, msg string) {
	p.logf("refuse proxy method=%s target=%s status=%d reason=%q", r.Method, r.Host, status, msg)
	http.Error(w, msg, status)
	p.seen(r, r.Host, status, w.Header(), []byte(msg))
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
	u, err := newUpstream(host, upstreamURL("https://"+host), "", "", nil, p.anonRT, p.otherRT, p.logf)
	if err != nil {
		return nil, err
	}
	evictOne(p.anon, maxAnonymous)
	p.anon[host] = u
	return u, nil
}

func (p *Proxy) forward(w http.ResponseWriter, r *http.Request, host string, rt route) {
	up, err := p.upstreamFor(host)
	if err != nil {
		p.fail(w, r, host, http.StatusBadGateway, "UNKNOWN", "invalid registry host")
		return
	}
	in := r.URL.Query()
	digest := in.Get("digest")
	if digest != "" && !digestRe.MatchString(digest) {
		p.fail(w, r, host, http.StatusBadRequest, "DIGEST_INVALID", "invalid digest")
		return
	}
	upload := rt.kind == "blobs/uploads"
	target, _ := url.Parse(up.base + "/v2/" + rt.repo + "/" + rt.kind + "/" + rt.ref)
	q := url.Values{}
	actions := "pull"
	if rt.write {
		actions = "push,pull"
	}
	scopes := []string{"repository:" + rt.repo + ":" + actions}
	mounted := ""
	switch {
	case upload && rt.ref != "":
		p.mu.Lock()
		s, ok := p.sessions[rt.ref]
		p.mu.Unlock()
		if !ok || s.host != host || s.repo != rt.repo {
			p.fail(w, r, host, http.StatusNotFound, "BLOB_UPLOAD_UNKNOWN", "unknown upload session")
			return
		}
		c := *s.url
		target, q = &c, c.Query()
	case upload:
		// Cross-repository mount: within this registry only (the query names a
		// repository, never a host); the destination is allowed (checked above).
		if from, mount := in.Get("from"), in.Get("mount"); repoName.MatchString(from) && digestRe.MatchString(mount) {
			mounted = mount
			q.Set("mount", mount)
			q.Set("from", from)
			scopes = append(scopes, "repository:"+from+":pull")
		}
	case rt.kind == "tags/list":
		for _, k := range []string{"n", "last"} {
			if v := in.Get(k); v != "" {
				q.Set(k, v)
			}
		}
		target.Path = strings.TrimSuffix(target.Path, "/")
	case rt.kind == "referrers":
		if v := in.Get("artifactType"); v != "" {
			q.Set("artifactType", v)
		}
	}
	if digest != "" {
		q.Set("digest", digest)
	}
	target.RawQuery = q.Encode()

	withBody := r.Method != http.MethodGet && r.Method != http.MethodHead && r.ContentLength != 0
	vmBody := &countingBody{r: r.Body}
	build := func() (*http.Request, error) {
		var body io.Reader // streamed, never buffered
		if withBody {
			body = vmBody
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, target.String(), body)
		if err != nil {
			return nil, err
		}
		if withBody {
			req.ContentLength = r.ContentLength
			// The upstream refuses an expired credential before the body is
			// sent: the request can then go again with a renewed one.
			req.Header.Set("Expect", "100-continue")
		}
		// Only these headers go out: never the Authorization of the VM.
		for _, h := range []string{"Accept", "Content-Type", "Content-Range", "Range"} {
			if v := r.Header.Values(h); len(v) > 0 {
				req.Header[h] = v
			}
		}
		return req, nil
	}
	follow := r.Method == http.MethodGet || r.Method == http.MethodHead
	res, err := up.do(r.Context(), scopes, build, follow, func() bool { return !withBody || vmBody.n == 0 })
	if err != nil {
		msg := "the upstream registry did not answer"
		switch {
		case errors.Is(err, errPrivate):
			msg = errPrivate.Error()
			p.fail(w, r, host, http.StatusForbidden, "DENIED", msg)
			return
		case unauthorized(err):
			p.fail(w, r, host, http.StatusForbidden, "DENIED", "the upstream registry refused the credential")
			return
		}
		p.logf("upstream error host=%s err=%v", host, redactErr(err))
		p.fail(w, r, host, http.StatusBadGateway, "UNKNOWN", msg)
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 {
		status, code := res.StatusCode, "UNKNOWN"
		var body struct{ Errors []struct{ Code string } }
		if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&body) == nil && len(body.Errors) > 0 && errorCode(body.Errors[0].Code) {
			code = body.Errors[0].Code
		}
		switch {
		case status == http.StatusUnauthorized || status == http.StatusForbidden:
			status, code = http.StatusForbidden, "DENIED" // a 401 would make the VM look for a credential
		case status < 400:
			status = http.StatusBadGateway
		}
		p.fail(w, r, host, status, code, "the upstream registry refused the request (HTTP "+http.StatusText(res.StatusCode)+")")
		return
	}

	// Only these headers reach the VM: no cookie, no challenge, no upstream URL.
	out := w.Header()
	for _, h := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Docker-Content-Digest", "Docker-Distribution-Api-Version", "Etag", "Range", "Oci-Chunk-Min-Length", "Oci-Subject", "Oci-Filters-Applied"} {
		if v := res.Header.Get(h); v != "" {
			out.Set(h, v)
		}
	}
	if rt.write {
		out.Del("Content-Length") // the body is dropped
		out.Del("Content-Range")
		loc, err := p.location(host, target, res, rt, digest, mounted)
		if err != nil {
			p.fail(w, r, host, http.StatusBadGateway, "UNKNOWN", "the upstream registry gave an unusable Location")
			return
		}
		out.Set("Location", loc)
		w.WriteHeader(res.StatusCode)
		p.seen(r, host, res.StatusCode, out, nil)
		return
	}
	w.WriteHeader(res.StatusCode)
	var sent bytes.Buffer
	if r.Method != http.MethodHead {
		src := io.Reader(res.Body)
		if p.observe != nil {
			// ponytail: tests only, the whole body stays in memory.
			src = io.TeeReader(src, &sent)
		}
		io.Copy(w, src) //nolint:errcheck // the VM sees a short body
	}
	p.seen(r, host, res.StatusCode, out, sent.Bytes())
}

// location builds the Location for the VM from our own parts: the upstream
// value stays on the host (it can hold a signed token in its query).
func (p *Proxy) location(host string, sent *url.URL, res *http.Response, rt route, digest, mounted string) (string, error) {
	prefix := "/v2/" + rt.repo + "/"
	switch {
	case rt.kind == "manifests":
		ref := rt.ref
		if d := res.Header.Get("Docker-Content-Digest"); digestRe.MatchString(d) {
			ref = d
		}
		return prefix + "manifests/" + ref, nil
	case res.StatusCode == http.StatusCreated: // blob stored or mounted
		if digest == "" {
			digest = mounted
		}
		return prefix + "blobs/" + digest, nil
	}
	next := sent
	if l := res.Header.Get("Location"); l != "" {
		lu, err := url.Parse(l)
		if err != nil {
			return "", err
		}
		next = sent.ResolveReference(lu)
	} else if rt.ref == "" {
		return "", http.ErrNoLocation
	}
	if next.Scheme != "https" && next.Scheme != sent.Scheme {
		return "", http.ErrNoLocation // never downgrade to clear text
	}
	id := rt.ref
	if id == "" {
		b := make([]byte, 16)
		rand.Read(b) //nolint:errcheck // never fails
		id = hex.EncodeToString(b)
	}
	p.mu.Lock()
	if _, ok := p.sessions[id]; !ok {
		evictOne(p.sessions, maxSessions) // ponytail: a full table drops a random upload, maybe a live one; add an expiry if pushes break
	}
	p.sessions[id] = session{host, rt.repo, next}
	p.mu.Unlock()
	return prefix + "blobs/uploads/" + id, nil
}

// fail answers with a registry-style error.
func (p *Proxy) fail(w http.ResponseWriter, r *http.Request, host string, status int, code, msg string) {
	p.logf("error method=%s host=%s path=%s status=%d reason=%q", r.Method, host, r.URL.EscapedPath(), status, msg)
	b, _ := json.Marshal(map[string]any{"errors": []map[string]string{{"code": code, "message": msg}}})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		w.Write(b) //nolint:errcheck
	}
	p.seen(r, host, status, w.Header(), b)
}

func (p *Proxy) seen(r *http.Request, host string, status int, h http.Header, body []byte) {
	if status < 300 {
		p.logf("ok method=%s host=%s path=%s status=%d", r.Method, host, r.URL.EscapedPath(), status)
	}
	if p.observe != nil {
		p.observe(Exchange{Method: r.Method, Host: host, Path: r.URL.EscapedPath(), Status: status, Header: h.Clone(), Body: body})
	}
}

func errorCode(s string) bool {
	if len(s) == 0 || len(s) > 40 {
		return false
	}
	for _, c := range s {
		if (c < 'A' || c > 'Z') && c != '_' {
			return false
		}
	}
	return true
}

// redactErr drops the query of the URLs that an error quotes (a signed URL).
func redactErr(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		if u, perr := url.Parse(ue.URL); perr == nil {
			u.RawQuery, u.User = "", nil
			return ue.Op + " " + u.String() + ": " + ue.Err.Error()
		}
	}
	return err.Error()
}

// countingBody is the request body of the VM, sent upstream. Close does
// nothing: the server closes the body, and a request refused before its body
// was read (Expect: 100-continue) can go again with the same body.
type countingBody struct {
	r io.Reader
	n int64 // bytes read
}

func (b *countingBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	b.n += int64(n)
	return n, err
}

func (b *countingBody) Close() error { return nil }

// --- Plumbing: the tunnels become connections of the inner server ---

// hostConn is a tunnel and the host named by its CONNECT.
type hostConn struct {
	net.Conn
	host string
}

// bufConn reads first what the HTTP server already buffered.
type bufConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *bufConn) Read(b []byte) (int, error) { return c.r.Read(b) }

// chanListener hands the tunnels to the inner server.
type chanListener struct {
	addr net.Addr
	ch   chan net.Conn
	once sync.Once
	done chan struct{}
}

func newChanListener(a net.Addr) *chanListener {
	return &chanListener{addr: a, ch: make(chan net.Conn), done: make(chan struct{})}
}

func (l *chanListener) push(c net.Conn) {
	select {
	case l.ch <- c:
	case <-l.done:
		c.Close()
	}
}

func (l *chanListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *chanListener) Close() error   { l.once.Do(func() { close(l.done) }); return nil }
func (l *chanListener) Addr() net.Addr { return l.addr }
