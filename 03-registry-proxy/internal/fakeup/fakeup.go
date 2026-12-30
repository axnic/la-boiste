// Package fakeup is a registry upstream for tests: an in-memory OCI registry
// with optional basic auth. It lets the tests prove that the proxy sends the
// credentials, without a real token and without Docker Hub.
package fakeup

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

// Upstream is a running fake registry.
type Upstream struct {
	srv  *httptest.Server
	user string
	pass func() string // the accepted password; "" accepts nothing

	mu       sync.Mutex
	seenAuth []string // Authorization headers received
	denied   int      // requests refused for a missing or wrong credential
	requests int
	writes   []string // "METHOD path?query" of every request that is not a read
	bearer   bool
	tokens   map[string]issued // token -> grant
	scopes   []string          // every scope asked to the token server
	hook     func(*http.Request)
}

// SetHook runs f on every request, before the credential check.
func (u *Upstream) SetHook(f func(*http.Request)) {
	u.mu.Lock()
	u.hook = f
	u.mu.Unlock()
}

type issued struct {
	pass   string // the token dies when this password is not accepted any more
	scopes []string
}

// New starts the upstream on 127.0.0.1. With user empty, it is anonymous.
func New(user, pass string) *Upstream { return start(user, func() string { return pass }, false) }

// NewBearer is New with the token flow: the registry asks for a Bearer token,
// given by /token for the basic credential, limited to the asked scopes.
func NewBearer(user, pass string) *Upstream {
	return NewRotating(user, func() string { return pass })
}

// NewRotating is NewBearer with a password that can change: only the current
// one, and the tokens given for it, are accepted.
func NewRotating(user string, pass func() string) *Upstream { return start(user, pass, true) }

func start(user string, pass func() string, bearer bool) *Upstream {
	u := &Upstream{user: user, pass: pass, bearer: bearer, tokens: map[string]issued{}}
	reg := registry.New(registry.Logger(log.New(io.Discard, "", 0)))
	u.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u.mu.Lock()
		u.requests++
		if a := r.Header.Get("Authorization"); a != "" {
			u.seenAuth = append(u.seenAuth, a)
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			u.writes = append(u.writes, r.Method+" "+r.URL.RequestURI())
		}
		hook := u.hook
		u.mu.Unlock()
		if hook != nil {
			hook(r)
		}
		if u.bearer {
			if u.serveToken(w, r) {
				return
			}
		} else if u.user != "" {
			if !u.basicOK(r) {
				u.mu.Lock()
				u.denied++
				u.mu.Unlock()
				w.Header().Set("WWW-Authenticate", `Basic realm="fakeup"`)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		reg.ServeHTTP(w, r)
	}))
	return u
}

func (u *Upstream) basicOK(r *http.Request) bool {
	gu, gp, ok := r.BasicAuth()
	return ok && gu == u.user && gp != "" && gp == u.pass()
}

// serveToken answers /token and refuses a request without a token that grants
// it. It returns false when the request may go to the registry.
func (u *Upstream) serveToken(w http.ResponseWriter, r *http.Request) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if r.URL.Path == "/token" {
		if !u.basicOK(r) {
			u.denied++
			w.WriteHeader(http.StatusUnauthorized)
			return true
		}
		b := make([]byte, 16)
		rand.Read(b) //nolint:errcheck
		tok := "lbtok-" + hex.EncodeToString(b)
		u.tokens[tok] = issued{u.pass(), r.URL.Query()["scope"]}
		u.scopes = append(u.scopes, r.URL.Query()["scope"]...)
		fmt.Fprintf(w, `{"token":%q}`, tok)
		return true
	}
	need, action := "", "pull"
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		action = "push"
	}
	if p, ok := strings.CutPrefix(r.URL.Path, "/v2/"); ok {
		for _, k := range []string{"/manifests/", "/blobs/"} {
			if repo, _, ok := strings.Cut(p, k); ok {
				need = "repository:" + repo + ":"
			}
		}
	}
	tok, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	g, ok := u.tokens[tok]
	if ok && g.pass == u.pass() && (need == "" || slices.ContainsFunc(g.scopes, func(s string) bool {
		actions, found := strings.CutPrefix(s, need)
		return found && slices.Contains(strings.Split(actions, ","), action)
	})) {
		return false
	}
	u.denied++
	w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer realm=%q,service="fakeup"`, "http://"+r.Host+"/token"))
	w.WriteHeader(http.StatusUnauthorized)
	return true
}

// Writes returns "METHOD path?query" for every request that was not a read.
func (u *Upstream) Writes() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]string(nil), u.writes...)
}

// Tokens returns the tokens given and the scopes asked (bearer mode).
func (u *Upstream) Tokens() (tokens, scopes []string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for t := range u.tokens {
		tokens = append(tokens, t)
	}
	return tokens, append([]string(nil), u.scopes...)
}

// URL is the base URL, for example http://127.0.0.1:41234.
func (u *Upstream) URL() string { return u.srv.URL }

// Host is host:port.
func (u *Upstream) Host() string { return strings.TrimPrefix(u.srv.URL, "http://") }

// Port is the TCP port.
func (u *Upstream) Port() int { return u.srv.Listener.Addr().(*net.TCPAddr).Port }

// Close stops the upstream: its port then refuses connections.
func (u *Upstream) Close() { u.srv.Close() }

// Push stores a small random image as repo:tag and returns its digest.
func (u *Upstream) Push(repo, tag string) (v1.Hash, error) {
	img, err := random.Image(2048, 2)
	if err != nil {
		return v1.Hash{}, err
	}
	ref, err := name.ParseReference(fmt.Sprintf("%s/%s:%s", u.Host(), repo, tag), name.Insecure)
	if err != nil {
		return v1.Hash{}, err
	}
	opts := []remote.Option{}
	if u.user != "" {
		opts = append(opts, remote.WithAuth(basic{u.user, u.pass()}))
	}
	if err := remote.Write(ref, img, opts...); err != nil {
		return v1.Hash{}, err
	}
	return img.Digest()
}

// Stats returns the Authorization headers received, the number of refused
// requests and the number of requests.
func (u *Upstream) Stats() (auth []string, denied, requests int) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]string(nil), u.seenAuth...), u.denied, u.requests
}

type basic struct{ u, p string }

func (b basic) Authorization() (*authn.AuthConfig, error) {
	return &authn.AuthConfig{Username: b.u, Password: b.p}, nil
}
