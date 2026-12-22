package proxy

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/remote"

	"la-boiste/internal/testutil/fakeup"
)

// rewrite sends every request to one fake upstream: the anonymous registries
// of the tests.
type rewrite struct{ host string }

func (r rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host, req.Host = "http", r.host, ""

	return http.DefaultTransport.RoundTrip(req)
}

// quiet keeps the logs of the proxy out of the test output.
var quiet = slog.New(slog.DiscardHandler)

type env struct {
	p            *Proxy
	priv, anon   *fakeup.Upstream
	client, bare *http.Client // with and without the proxy token
}

func setup(t *testing.T) *env {
	t.Helper()

	e := &env{priv: fakeup.NewBearer("ci", "pw-lbunit"), anon: fakeup.New("", "")}
	t.Cleanup(e.priv.Close)
	t.Cleanup(e.anon.Close)

	p, err := start(t.Context(), Config{
		Registries: []Registry{{Host: "registry.example.com", URL: e.priv.URL(), Username: "ci", Password: "pw-lbunit", Push: []string{"team/*", "x/sticky"}}},
		Logger:     quiet,
	}, func(p *Proxy) { p.anonRT = rewrite{e.anon.Host()} })
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(p.Close)
	e.p = p
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(p.CAPEM())

	mk := func(withToken bool) *http.Client {
		u, _ := url.Parse(p.URL("127.0.0.1").Reveal())
		if !withToken {
			u.User = nil
		}

		return &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(u), TLSClientConfig: &tls.Config{RootCAs: pool}}}
	}
	e.client, e.bare = mk(true), mk(false)

	return e
}

func (e *env) do(t *testing.T, method, rawURL string, hdr ...string) (int, string) {
	t.Helper()

	req, _ := http.NewRequest(method, rawURL, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}

	res, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, rawURL, err)
	}
	defer res.Body.Close()

	b, _ := io.ReadAll(res.Body)

	return res.StatusCode, string(b)
}

func TestPullPushThroughProxy(t *testing.T) {
	e := setup(t)

	want, err := e.priv.Push("team/app", "v1")
	if err != nil {
		t.Fatal(err)
	}

	opt := remote.WithTransport(e.client.Transport)

	ref, _ := name.ParseReference("registry.example.com/team/app:v1")

	d, err := remote.Head(ref, opt)
	if err != nil || d.Digest != want {
		t.Fatalf("pull: %v %v, want %v", d, err, want)
	}

	img, err := remote.Image(ref, opt)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := img.RawConfigFile(); err != nil {
		t.Fatal(err)
	}

	// The Authorization of the VM never goes upstream.
	if code, _ := e.do(t, "GET", "https://registry.example.com/v2/team/app/manifests/v1", "Authorization", "Basic bGJ2bTpsYnZtLWV2aWw="); code != 200 {
		t.Fatalf("manifest GET %d", code)
	}

	auth, _, _ := e.priv.Stats()
	for _, a := range auth {
		if strings.Contains(a, "bGJ2bTpsYnZtLWV2aWw=") {
			t.Fatal("the VM Authorization header reached the upstream")
		}
	}

	push := func(repo string) error {
		r, _ := name.ParseReference("registry.example.com/" + repo + ":p")
		i, _ := random.Image(512, 1)

		return remote.Write(r, i, opt)
	}
	before := len(e.priv.Writes())

	for _, repo := range []string{"team/app", "team/a/b", "x/sticky"} {
		if err := push(repo); err != nil {
			t.Fatalf("push %s: %v", repo, err)
		}
	}

	if len(e.priv.Writes()) == before {
		t.Fatal("control: the allowed pushes wrote nothing upstream")
	}

	before = len(e.priv.Writes())

	for _, repo := range []string{"other/app", "x/sticky2", "team"} {
		if err := push(repo); err == nil || !strings.Contains(err.Error(), "DENIED") {
			t.Errorf("push %s: %v, want DENIED", repo, err)
		}
	}
	// Unconfigured registry: no push.
	r, _ := name.ParseReference("anon.example.com/team/app:p")

	i, _ := random.Image(512, 1)
	if err := remote.Write(r, i, opt); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Errorf("anonymous push: %v", err)
	}

	for _, path := range []string{"/v2/team/app/manifests/" + want.String(), "/v2/team/app/blobs/" + want.String()} {
		if code, _ := e.do(t, "DELETE", "https://registry.example.com"+path); code != 403 {
			t.Errorf("DELETE %s: %d", path, code)
		}
	}

	if n := len(e.priv.Writes()); n != before || len(e.anon.Writes()) != 0 {
		t.Errorf("refused requests wrote upstream: %v %v", e.priv.Writes()[before:], e.anon.Writes())
	}
}

func TestAnonymousPull(t *testing.T) {
	e := setup(t)

	want, err := e.anon.Push("library/alpine", "3")
	if err != nil {
		t.Fatal(err)
	}

	ref, _ := name.ParseReference("docker.io/library/alpine:3")

	d, err := remote.Head(ref, remote.WithTransport(e.client.Transport))
	if err != nil || d.Digest != want {
		t.Fatalf("anonymous pull: %v %v", d, err)
	}

	auth, _, _ := e.anon.Stats()
	if len(auth) != 0 {
		t.Errorf("the anonymous upstream got a credential: %v", auth)
	}
}

func TestRefusals(t *testing.T) {
	e := setup(t)
	// No token: 407.
	res, err := e.bare.Get("https://registry.example.com/v2/")
	if err == nil {
		res.Body.Close()
	}

	if err == nil || !strings.Contains(err.Error(), "Proxy Authentication Required") {
		t.Errorf("without token: %v", err)
	}

	if code, _ := e.do(t, "GET", "https://registry.example.com/v2/"); code != 200 {
		t.Errorf("control: /v2/ with token: %d", code)
	}
	// Not the registry API.
	for _, path := range []string{"/", "/token?scope=x", "/v2/_catalog", "/v2/team/%2e%2e/x/manifests/v1"} {
		if code, _ := e.do(t, "GET", "https://registry.example.com"+path); code != 404 {
			t.Errorf("GET %s: %d", path, code)
		}
	}
	// Plain HTTP through the proxy, and CONNECT to another port.
	if code, _ := e.do(t, "GET", "http://registry.example.com/v2/"); code != 403 {
		t.Errorf("plain http: %d", code)
	}

	if got := rawConnect(t, e.p, "example.com:22"); !strings.Contains(got, "403") {
		t.Errorf("CONNECT :22: %q", got)
	}

	if got := rawConnect(t, e.p, "example.com:443"); !strings.Contains(got, "200") {
		t.Errorf("control: CONNECT :443: %q", got)
	}
}

func TestPrivateAddressRefused(t *testing.T) {
	up := fakeup.New("", "")
	defer up.Close()

	p, err := Start(t.Context(), Config{Logger: quiet})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(p.CAPEM())
	u, _ := url.Parse(p.URL("127.0.0.1").Reveal())

	c := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(u), TLSClientConfig: &tls.Config{RootCAs: pool}}}
	for _, host := range []string{"127.0.0.1", "localhost", "10.0.0.1", "169.254.169.254"} {
		res, err := c.Get("https://" + host + "/v2/a/manifests/v1")
		if err != nil {
			t.Fatalf("%s: %v", host, err)
		}

		b, _ := io.ReadAll(res.Body)
		res.Body.Close()

		if res.StatusCode != 403 || !strings.Contains(string(b), "not a public address") {
			t.Errorf("%s: %d %s", host, res.StatusCode, b)
		}
	}

	if _, _, n := up.Stats(); n != 0 {
		t.Errorf("the local upstream got %d requests", n)
	}
}

func rawConnect(t *testing.T, p *Proxy, target string) string {
	t.Helper()

	c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", p.Port()))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	u, _ := url.Parse(p.URL("x").Reveal())
	pw, _ := u.User.Password()
	req, _ := http.NewRequest(http.MethodConnect, "http://"+target, nil)
	req.Host = target
	req.SetBasicAuth(ProxyUser, pw)
	req.Header.Set("Proxy-Authorization", req.Header.Get("Authorization"))
	req.Header.Del("Authorization")
	req.Write(c) //nolint:errcheck
	line, _ := bufio.NewReader(c).ReadString('\n')

	return line
}

// With Pull set, the proxy serves the declared registries only: a CONNECT to
// any other host is refused before a tunnel exists.
func TestPullListRefusesOtherHosts(t *testing.T) {
	p, err := Start(t.Context(), Config{
		Logger: quiet, Pull: []string{"docker.io"},
		Registries: []Registry{{Host: "registry.example.com", URL: "https://registry.example.com"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	for target, want := range map[string]string{
		"undeclared.example.org:443": " 403 ",
		"registry-1.docker.io:443":   " 200 ", // control: the declared pull registry
		"registry.example.com:443":   " 200 ", // control: the configured registry
	} {
		if got := rawConnect(t, p, target); !strings.Contains(got, want) {
			t.Errorf("CONNECT %s: %q, want %q", target, got, want)
		}
	}
}

// Without Pull (the default), the proxy stays open to every public registry:
// a CONNECT to any host on 443 gets a tunnel.
func TestNoPullListIsOpen(t *testing.T) {
	p, err := Start(t.Context(), Config{Logger: quiet})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	if got := rawConnect(t, p, "undeclared.example.org:443"); !strings.Contains(got, " 200 ") {
		t.Errorf("CONNECT without a pull list: %q, want a tunnel (200)", got)
	}
}

// Port is the TCP port of the proxy on the host.
func (p *Proxy) Port() int {
	if a, ok := p.ln.Addr().(*net.TCPAddr); ok {
		return a.Port
	}

	return 0
}

// URL is the HTTPS_PROXY value for a VM that reaches the host at gw.
func (p *Proxy) URL(gw string) Secret {
	return Secret(fmt.Sprintf("http://%s:%s@%s", ProxyUser, p.token.Reveal(), net.JoinHostPort(gw, fmt.Sprint(p.Port()))))
}
