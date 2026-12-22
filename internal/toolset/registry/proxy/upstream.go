package proxy

// One upstream registry, seen from the proxy: its credential (or none), the
// authenticated transports of go-containerregistry, and the renewal of a
// credential that comes from a command (fnox, gh, gcloud).

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote/transport"
)

// tokenAge is how long an authenticated transport is reused. A request body is
// streamed, so it cannot be sent again after a 401: the token must be fresh.
// 60 s is the minimum token life of the distribution token specification.
const tokenAge = 50 * time.Second

// renewEvery bounds how often a command runs again (a wrong credential must
// not run it for every request).
const renewEvery = time.Second

type authed struct {
	rt http.RoundTripper
	at time.Time
}

type upstream struct {
	reg      name.Registry
	base     string // scheme://host of the upstream
	user     string
	inner    http.RoundTripper
	renewFn  func() (Secret, error) // nil: the password is static
	log      *slog.Logger
	clientID string // registry host as the VM names it, for logs

	mu         sync.Mutex
	pass       Secret // empty: anonymous
	renewed    time.Time
	transports map[string]authed // one entry per scope set, at most maxTransports
}

// Caps of the caches that a VM can grow with new names: a full cache drops
// one entry at random (it is made again on the next use), except the upload
// sessions, which cannot be made again (see location).
const (
	maxLeaves     = 256 // TLS certificates, by registry host
	maxAnonymous  = 256 // upstreams of unconfigured registries
	maxTransports = 64  // authenticated transports, per upstream
	maxSessions   = 256 // upload sessions
)

// evictOne makes room for one entry in m.
func evictOne[K comparable, V any](m map[K]V, limit int) {
	if len(m) < limit {
		return
	}

	for k := range m { // random order
		delete(m, k)

		return
	}
}

// newUpstream makes the upstream of clientHost. own reaches the upstream host
// itself, other every other host (see split).
func newUpstream(clientHost, rawURL, user string, pass Secret, renew func() (Secret, error), own, other http.RoundTripper, log *slog.Logger) (*upstream, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, fmt.Errorf("registry %s: invalid upstream url", clientHost)
	}

	var opts []name.Option
	if u.Scheme == "http" {
		opts = append(opts, name.Insecure)
	}

	reg, err := name.NewRegistry(u.Host, append(opts, name.StrictValidation)...)
	if err != nil {
		return nil, fmt.Errorf("registry %s: %w", clientHost, err)
	}

	return &upstream{
		reg: reg, base: u.Scheme + "://" + u.Host, user: user, pass: pass, renewFn: renew,
		inner: split{u.Host, own, other}, log: log, clientID: clientHost, transports: map[string]authed{},
	}, nil
}

// transport returns an authenticated transport for the scopes.
func (u *upstream) transport(ctx context.Context, scopes []string) (http.RoundTripper, Secret, error) {
	u.mu.Lock()
	pass := u.pass

	k := pass.Reveal() + "\x00" + strings.Join(scopes, " ")
	if a, ok := u.transports[k]; ok && time.Since(a.at) < tokenAge {
		u.mu.Unlock()

		return a.rt, pass, nil
	}
	u.mu.Unlock()

	auth := authn.Anonymous
	if pass != "" {
		auth = &authn.Basic{Username: u.user, Password: pass.Reveal()}
	}

	rt, err := transport.NewWithContext(ctx, u.reg, auth, u.inner, scopes)
	if err != nil {
		return nil, pass, err
	}

	u.mu.Lock()
	evictOne(u.transports, maxTransports)
	u.transports[k] = authed{rt, time.Now()}
	u.mu.Unlock()

	return rt, pass, nil
}

// do sends the request that build makes. follow: follow redirects (a blob
// download can go to a storage host; the token goes to the registry host
// only). After a 401 with a renewable credential, the command runs again and
// the request is sent again once, if again says that build can make it again
// (no body, or no byte of the body read yet) or if the token server refused
// before the request was sent.
func (u *upstream) do(ctx context.Context, scopes []string, build func() (*http.Request, error), follow bool, again func() bool) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		rt, used, err := u.transport(ctx, scopes)

		var res *http.Response

		sent := err == nil
		if sent {
			var req *http.Request
			if req, err = build(); err != nil {
				return nil, err
			}

			if follow {
				res, err = (&http.Client{Transport: rt}).Do(req)
			} else {
				res, err = rt.RoundTrip(req)
			}
		}

		refused := unauthorized(err) || (err == nil && res.StatusCode == http.StatusUnauthorized)
		if !refused || attempt > 0 || !u.renew(used) {
			return res, err
		}

		if res != nil {
			_ = res.Body.Close() // the 401 is dropped: the request goes again
		}

		if sent && !again() {
			return nil, errors.New("the credential was renewed; send the request again")
		}
	}
}

func unauthorized(err error) bool {
	var te *transport.Error

	return errors.As(err, &te) && te.StatusCode == http.StatusUnauthorized
}

// renew runs the command when the password is still old. It says if the
// password changed. On failure the old password stays; the log says why (the
// error of a command never holds its output).
func (u *upstream) renew(old Secret) bool {
	if u.renewFn == nil {
		return false
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	if u.pass != old {
		return true // renewed by another request
	}

	if time.Since(u.renewed) < renewEvery {
		return false
	}

	u.renewed = time.Now()

	pw, err := u.renewFn()
	if err != nil {
		u.log.Warn("the credential was refused and cannot be renewed", "registry", u.clientID, "err", err)

		return false
	}

	if pw == old {
		return false
	}

	u.pass = pw
	u.transports = map[string]authed{}
	u.log.Info("credential renewed after a 401", "registry", u.clientID)

	return true
}

// publicOnly is the dialer of the anonymous upstreams, and of every host that
// is not the configured registry itself (redirects, token servers): it refuses
// a connection to a non-public address. It checks the address that is dialed,
// after name resolution, so a name that resolves to such an address is refused
// too.
func publicOnly() http.RoundTripper {
	d := &net.Dialer{Timeout: 15 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}

		if !public(ap.Addr()) {
			return fmt.Errorf("%w: %s", errPrivate, ap.Addr())
		}

		return nil
	}}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil
	t.DialContext = d.DialContext

	return t
}

var errPrivate = errors.New("refused: not a public address")

// notPublic are the special-purpose ranges (IANA registries) that the Go
// predicates below do not cover.
var notPublic = func() (ps []netip.Prefix) {
	for _, s := range []string{
		"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24",
		"198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4",
		"::/96",                      // IPv4-compatible (deprecated)
		"::ffff:0:0:0/96",            // IPv4-translated
		"64:ff9b:1::/48",             // local-use NAT64
		"100::/64",                   // discard
		"2001::/23",                  // IETF protocol assignments (Teredo, benchmarking, ORCHID...)
		"2001:db8::/32", "3fff::/20", // documentation
		"fec0::/10", // site-local (deprecated)
	} {
		ps = append(ps, netip.MustParsePrefix(s))
	}

	return ps
}()

var (
	nat64  = netip.MustParsePrefix("64:ff9b::/96")
	sixTo4 = netip.MustParsePrefix("2002::/16")
)

func public(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast() {
		return false
	}

	for _, p := range notPublic {
		if p.Contains(a) {
			return false
		}
	}
	// An IPv6 address that embeds an IPv4 address is public only if that one is.
	b := a.As16()
	switch {
	case nat64.Contains(a):
		return public(netip.AddrFrom4([4]byte(b[12:16])))
	case sixTo4.Contains(a):
		return public(netip.AddrFrom4([4]byte(b[2:6])))
	}

	return true
}

// plainTransport is the dialer of the configured upstreams.
func plainTransport() http.RoundTripper {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil

	return t
}

// split sends the requests to the upstream host itself through own, and every
// other request (a redirect, a token server) through other, in https only. A
// configured registry may be on a private address; where it redirects may not.
type split struct {
	host       string // host:port of the upstream base URL
	own, other http.RoundTripper
}

// RoundTrip implements http.RoundTripper.
func (s split) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host == s.host {
		return s.own.RoundTrip(r)
	}

	if r.URL.Scheme != "https" {
		if r.Body != nil {
			_ = r.Body.Close() // a RoundTripper must close the body, even on error
		}

		return nil, fmt.Errorf("%w: %s is not https", errPrivate, r.URL.Host)
	}

	return s.other.RoundTrip(r)
}
