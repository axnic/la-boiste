package proxy

import (
	"bufio"
	"crypto/subtle"
	"crypto/tls"
	"encoding/base64"
	"net"
	"net/http"
	"strings"
	"sync"
)

// --- The proxy side: CONNECT only ---

func (p *Proxy) authorized(r *http.Request) bool {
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
	host, client, ok := p.admitConnect(w, r)
	if ok {
		p.openTunnel(w, r, host, client)
	}
}

// admitConnect checks that r is an authorized CONNECT to a registry that the
// proxy serves. It returns the host of r and its folded host:port. When it
// refuses r, it answers the VM and returns false.
func (p *Proxy) admitConnect(w http.ResponseWriter, r *http.Request) (host, client string, ok bool) {
	if !p.authorized(r) {
		w.Header().Set("Proxy-Authenticate", `Basic realm="la-boiste"`)
		p.plain(w, r, http.StatusProxyAuthRequired, "proxy token required")

		return "", "", false
	}

	if r.Method != http.MethodConnect {
		p.plain(w, r, http.StatusForbidden, "only HTTPS to registries (CONNECT) is allowed")

		return "", "", false
	}

	host, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		p.plain(w, r, http.StatusBadRequest, "want CONNECT host:port")

		return "", "", false
	}

	client = FoldHost(net.JoinHostPort(host, port))

	p.mu.Lock()
	_, configured := p.push[client]
	p.mu.Unlock()

	if port != "443" && !configured {
		p.plain(w, r, http.StatusForbidden, "only port 443, or the port of a configured registry, is allowed")

		return "", "", false
	}

	if !configured && p.pull != nil && !p.pull[client] {
		p.plain(w, r, http.StatusForbidden, "only the configured and the declared pull registries are served")

		return "", "", false
	}

	return host, client, true
}

// openTunnel answers the CONNECT r, then hands its TLS tunnel to the inner
// server.
func (p *Proxy) openTunnel(w http.ResponseWriter, r *http.Request, host, client string) {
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
		_ = conn.Close() // the tunnel failed already

		return
	}

	p.log.Info("connect", "host", client)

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
	p.log.Warn("refuse proxy", "method", r.Method, "target", r.Host, "status", status, "reason", msg)
	http.Error(w, msg, status)
	p.seen(r, r.Host, status)
}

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

// Read implements io.Reader: it reads the buffer first, then the connection.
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
		_ = c.Close() // the inner server is closed: drop the tunnel
	}
}

// Accept implements net.Listener: it returns the next tunnel.
func (l *chanListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

// Close implements net.Listener. The tunnels pushed after it are closed.
func (l *chanListener) Close() error {
	l.once.Do(func() { close(l.done) })

	return nil
}

// Addr implements net.Listener.
func (l *chanListener) Addr() net.Addr { return l.addr }
