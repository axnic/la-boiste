package proxy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"

	"la-boiste/internal/testutil/fakeup"
)

// clientFor is an HTTP client of the VM: the proxy with its token, its CA.
func clientFor(p *Proxy) *http.Client {
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(p.CAPEM())
	u, _ := url.Parse(p.URL("127.0.0.1").Reveal())

	return &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(u), TLSClientConfig: &tls.Config{RootCAs: pool}}}
}

// A configured registry may be on a private address; a redirect from it to
// another host goes through the public-only dialer, in https only.
func TestRedirectToOtherHostIsPublicOnly(t *testing.T) {
	var hits atomic.Int32

	secret := func(w http.ResponseWriter, r *http.Request) { hits.Add(1); io.WriteString(w, "LBSECRET") }

	plain := httptest.NewServer(http.HandlerFunc(secret))
	defer plain.Close()

	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(secret))
	defer tlsSrv.Close()

	lport := strings.TrimPrefix(tlsSrv.URL, "https://127.0.0.1")

	d := func(i int) string { return fmt.Sprintf("sha256:%064x", i) }
	targets := map[string]string{
		d(1): plain.URL + "/s",                   // http, other host
		d(2): tlsSrv.URL + "/s",                  // https, loopback
		d(3): "https://localhost" + lport + "/s", // a name that resolves to loopback
		d(4): "/same",                            // same host: the control
	}

	reg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v2/":
		case r.URL.Path == "/same":
			io.WriteString(w, "same-host-ok")
		default:
			l, ok := targets[r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]]
			if !ok {
				http.NotFound(w, r)

				return
			}

			http.Redirect(w, r, l, http.StatusTemporaryRedirect)
		}
	}))
	defer reg.Close()

	p, err := Start(t.Context(), Config{Registries: []Registry{{Host: "registry.example.com", URL: reg.URL}}, Logger: quiet})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	c := clientFor(p)

	get := func(i int) (int, string) {
		res, err := c.Get("https://registry.example.com/v2/team/app/blobs/" + d(i))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()

		b, _ := io.ReadAll(res.Body)

		return res.StatusCode, string(b)
	}
	if code, body := get(4); code != 200 || body != "same-host-ok" {
		t.Fatalf("control: same-host redirect: %d %q", code, body)
	}

	for i := 1; i <= 3; i++ {
		code, body := get(i)
		if code != 403 || strings.Contains(body, "LBSECRET") || !strings.Contains(body, "not a public address") {
			t.Errorf("redirect to %s: %d %q", targets[d(i)], code, body)
		}
	}

	if n := hits.Load(); n != 0 {
		t.Errorf("the local servers got %d requests", n)
	}
}

func TestPublicAddresses(t *testing.T) {
	for _, c := range []struct {
		addr string
		want bool
	}{
		{"1.1.1.1", true},
		{"2606:4700:4700::1111", true},
		{"64:ff9b::101:101", true}, // NAT64 of 1.1.1.1
		{"2002:101:101::1", true},  // 6to4 of 1.1.1.1
		{"::ffff:1.1.1.1", true},   // IPv4-mapped
		{"127.0.0.1", false},
		{"10.1.2.3", false},
		{"172.16.0.1", false},
		{"192.168.1.1", false},
		{"169.254.169.254", false},
		{"100.64.0.1", false},
		{"0.1.2.3", false},
		{"0.0.0.0", false},
		{"192.0.0.8", false},
		{"192.0.2.1", false},
		{"198.18.0.1", false},
		{"198.19.255.255", false},
		{"198.51.100.1", false},
		{"203.0.113.1", false},
		{"240.0.0.1", false},
		{"255.255.255.255", false},
		{"224.0.0.1", false},
		{"192.88.99.1", false},
		{"::1", false},
		{"::", false},
		{"fe80::1", false},
		{"fc00::1", false},
		{"fd12::1", false},
		{"fec0::1", false},
		{"ff02::1", false},
		{"2001:db8::1", false},
		{"3fff::1", false},
		{"::ffff:127.0.0.1", false},
		{"::ffff:10.0.0.1", false},
		{"::7f00:1", false},
		{"::ffff:0:7f00:1", false},
		{"64:ff9b::7f00:1", false},
		{"64:ff9b::a00:1", false},
		{"64:ff9b::a9fe:a9fe", false},
		{"64:ff9b:1::101:101", false},
		{"2002:7f00:1::1", false},
		{"2002:a00:1::1", false},
		{"2002:c0a8:101::1", false},
		{"2001::1", false},
		{"2001:2::1", false},
		{"2001:10::1", false},
		{"100::1", false},
	} {
		if got := public(netip.MustParseAddr(c.addr)); got != c.want {
			t.Errorf("public(%s) = %v, want %v", c.addr, got, c.want)
		}
	}
}

// N > cap distinct names: every cache stays at its cap (the upload sessions
// refuse the extra ones, see TestLiveUploadSessionsSurviveAFullTable).
func TestCachesCapped(t *testing.T) {
	up := fakeup.New("", "")
	defer up.Close()

	p, err := Start(t.Context(), Config{Registries: []Registry{{Host: "registry.example.com", URL: up.URL()}}, Logger: quiet})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	const extra = 50
	for i := range maxLeaves + extra {
		if _, err := p.ca.leaf(fmt.Sprintf("h%d.example.com", i)); err != nil {
			t.Fatal(err)
		}
	}

	for i := range maxAnonymous + extra {
		if _, err := p.upstreamFor(fmt.Sprintf("h%d.example.com", i)); err != nil {
			t.Fatal(err)
		}
	}

	sent, _ := url.Parse(up.URL() + "/v2/team/app/blobs/uploads/")

	for i := range maxSessions + extra {
		res := &http.Response{StatusCode: http.StatusAccepted, Header: http.Header{"Location": {fmt.Sprintf("/v2/team/app/blobs/uploads/u%d", i)}}}

		_, err := p.location("registry.example.com", sent, res, route{repo: "team/app", kind: "blobs/uploads"}, "", "")
		if full := i >= maxSessions; full != errors.Is(err, errTooManyUploads) || (!full && err != nil) {
			t.Fatalf("session %d: %v", i, err)
		}
	}

	u := p.ups["registry.example.com"]
	for i := range maxTransports + extra {
		if _, _, err := u.transport(context.Background(), []string{fmt.Sprintf("repository:r%d:pull", i)}); err != nil {
			t.Fatal(err)
		}
	}

	p.mu.Lock()
	got := map[string][2]int{
		"leaves":     {len(p.ca.leaves), maxLeaves},
		"anonymous":  {len(p.anon), maxAnonymous},
		"sessions":   {len(p.sessions), maxSessions},
		"transports": {len(u.transports), maxTransports},
	}
	_, configured := p.ups["registry.example.com"]
	p.mu.Unlock()

	for k, v := range got {
		if v[0] != v[1] {
			t.Errorf("%s: %d entries, cap %d", k, v[0], v[1])
		}
	}

	if !configured {
		t.Error("the configured registry was evicted")
	}
}

// A connection without the token is closed when it stays idle, before and
// after a request.
func TestIdleConnectionsClosed(t *testing.T) {
	p, err := start(t.Context(), Config{Logger: quiet}, func(p *Proxy) {
		p.headerTimeout, p.idleTimeout = 300*time.Millisecond, 300*time.Millisecond
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	for _, c := range []struct{ name, send, want string }{
		{"silent", "", ""},
		{"half header", "CONNECT registry.example.com:443 HTTP/1.1\r\n", ""},
		{"idle after a 407 (keep-alive)", "GET http://registry.example.com/v2/ HTTP/1.1\r\nHost: registry.example.com\r\n\r\n", " 407 "},
	} {
		conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", p.Port()))
		if err != nil {
			t.Fatal(err)
		}

		io.WriteString(conn, c.send) //nolint:errcheck
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		start := time.Now()
		b, err := io.ReadAll(conn) // ends when the proxy closes
		conn.Close()

		if err != nil {
			t.Errorf("%s: not closed by the proxy: %v", c.name, err)
		}

		if c.want != "" && !strings.Contains(string(b), c.want) {
			t.Errorf("control %s: %q", c.name, b)
		}

		t.Logf("%s: closed after %s", c.name, time.Since(start).Round(10*time.Millisecond))
	}
}

// The upstream token expires in the middle of a push, between the requests of
// one layer upload: the PATCH and the PUT with a body still work.
func TestUploadBodyAfterExpiry(t *testing.T) {
	var mu sync.Mutex

	cur := "pw-1"
	pass := func() string {
		mu.Lock()
		defer mu.Unlock()

		return cur
	}
	rotate := func(s string) { mu.Lock(); cur = s; mu.Unlock(); time.Sleep(1100 * time.Millisecond) } // renewEvery

	up := fakeup.NewRotating("ci", pass)
	defer up.Close()

	renews := 0

	p, err := Start(t.Context(), Config{Logger: quiet, Registries: []Registry{{
		Host: "registry.example.com", URL: up.URL(), Username: "ci", Password: "pw-1",
		Renew: func() (Secret, error) {
			renews++

			return Secret(pass()), nil
		}, Push: []string{"team/*"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	c := clientFor(p)
	send := func(method, path string, body []byte) *http.Response {
		t.Helper()

		req, _ := http.NewRequest(method, "https://registry.example.com"+path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/octet-stream")

		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}

		io.Copy(io.Discard, res.Body) //nolint:errcheck
		res.Body.Close()

		return res
	}
	blob := bytes.Repeat([]byte("lb-layer-"), 100<<10) // 900 KiB
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256(blob))

	res := send("POST", "/v2/team/app/blobs/uploads/", nil)
	if res.StatusCode != 202 {
		t.Fatalf("POST: %d", res.StatusCode)
	}

	_, denied0, _ := up.Stats()

	rotate("pw-2")

	res = send("PATCH", res.Header.Get("Location"), blob[:len(blob)/2])
	if res.StatusCode != 202 {
		t.Fatalf("PATCH after expiry: %d", res.StatusCode)
	}

	rotate("pw-3")

	res = send("PUT", res.Header.Get("Location")+"?digest="+digest, blob[len(blob)/2:])
	if res.StatusCode != 201 {
		t.Fatalf("PUT after expiry: %d", res.StatusCode)
	}

	if _, denied, _ := up.Stats(); denied == denied0 || renews != 2 {
		t.Fatalf("control: the upstream refused %d times, %d renewals, want 2", denied-denied0, renews)
	}
	// Monolithic upload: POST then one PUT with the whole body, after expiry.
	res = send("POST", "/v2/team/mono/blobs/uploads/", nil)

	rotate("pw-4")

	if res = send("PUT", res.Header.Get("Location")+"?digest="+digest, blob); res.StatusCode != 201 {
		t.Fatalf("monolithic PUT after expiry: %d", res.StatusCode)
	}

	for _, repo := range []string{"team/app", "team/mono"} {
		ref, _ := name.NewDigest(up.Host()+"/"+repo+"@"+digest, name.Insecure)

		l, err := remote.Layer(ref, remote.WithAuth(&authn.Basic{Username: "ci", Password: pass()}))
		if err != nil {
			t.Fatal(err)
		}

		rc, err := l.Compressed()
		if err != nil {
			t.Fatal(err)
		}

		got, _ := io.ReadAll(rc)
		rc.Close()

		if !bytes.Equal(got, blob) {
			t.Fatalf("%s: upstream blob of %d bytes, sent %d", repo, len(got), len(blob))
		}
	}
}

// A full session table must not drop an upload that is in progress: the push
// that owns it would fail with BLOB_UPLOAD_UNKNOWN.
func TestLiveUploadSessionsSurviveAFullTable(t *testing.T) {
	p, err := start(t.Context(), Config{Logger: quiet})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	rt := route{repo: "team/app", kind: "blobs/uploads", write: true}
	start := func() (string, error) {
		res := &http.Response{StatusCode: http.StatusAccepted, Header: http.Header{"Location": {"https://up.example/u?_state=x"}}}
		sent, _ := url.Parse("https://up.example/v2/team/app/blobs/uploads/")
		loc, err := p.location("registry.example.com", sent, res, rt, "", "")

		return path.Base(loc), err
	}

	var ids []string

	for range maxSessions {
		id, err := start()
		if err != nil {
			t.Fatal(err)
		}

		ids = append(ids, id)
	}

	if _, err := start(); !errors.Is(err, errTooManyUploads) {
		t.Errorf("a new upload in a table full of live ones: %v, want errTooManyUploads", err)
	}

	for _, id := range ids {
		if _, ok := p.sessions[id]; !ok {
			t.Fatalf("live upload session %s was evicted", id)
		}
	}
	// An idle upload makes room.
	s := p.sessions[ids[0]]
	s.used = time.Now().Add(-2 * sessionIdle)
	p.sessions[ids[0]] = s

	if _, err := start(); err != nil {
		t.Errorf("a new upload after an idle one: %v", err)
	}

	if _, ok := p.sessions[ids[0]]; ok {
		t.Error("the idle upload session was kept")
	}
}
