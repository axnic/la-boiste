// Package testup is the fake upstream of the tests. It runs on the host and
// records every request it gets, so a test can see which value (real secret or
// placeholder) reached which host name.
package testup

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Allowed is the host name that may get the real secret. microsandbox knows
// it (strict host names): it maps to the host. The "other" host is the
// gateway IP of the VM, given with SetOther: same server, another host name.
const Allowed = "host.microsandbox.internal"

// Request is one recorded request.
type Request struct {
	Listener string // "tls", "plain" or "untrusted"
	Host     string // Host header, without the port
	Path     string
	Query    string
	Header   http.Header
	Body     string
}

// Has reports whether v is somewhere in the request.
func (r Request) Has(v string) bool {
	if strings.Contains(r.Query, v) || strings.Contains(r.Body, v) || strings.Contains(r.Path, v) {
		return true
	}

	for _, vs := range r.Header {
		for _, x := range vs {
			if strings.Contains(x, v) {
				return true
			}
		}
	}

	return false
}

// Upstream is a running fake upstream with three listeners.
type Upstream struct {
	CAFile                      string // CA that signed the certificate of the TLS listener
	TLSPort, PlainPort, BadPort int
	lns                         []net.Listener
	mu                          sync.Mutex
	reqs                        []Request
	other                       string
	ips                         []net.IP
}

// SetOther sets the "other" host: an IP of the host as the VM sees it. The
// certificates made after this call also hold this IP.
func (u *Upstream) SetOther(ip string) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.other = ip
	if p := net.ParseIP(ip); p != nil {
		u.ips = append(u.ips, p)
	}
}

// Other returns the "other" host.
func (u *Upstream) Other() string {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.other
}

// certFor makes a leaf for the names and the IPs known now, signed by key.
func (u *Upstream) certFor(ca *x509.Certificate, key *ecdsa.PrivateKey) func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
		u.mu.Lock()
		ips := append([]net.IP(nil), u.ips...)
		u.mu.Unlock()

		return leaf(ca, key, ips)
	}
}

// Start starts the listeners on 127.0.0.1 and writes the CA into dir.
func Start(dir string) (*Upstream, error) {
	caKey, ca, caDER, err := newCA()
	if err != nil {
		return nil, err
	}

	u := &Upstream{CAFile: filepath.Join(dir, "upstream-ca.pem")}
	if err := os.WriteFile(u.CAFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}), 0o600); err != nil {
		return nil, err
	}
	// The untrusted listener has a certificate signed by a CA that nobody trusts.
	badKey, badCA, _, err := newCA()
	if err != nil {
		return nil, err
	}

	good, bad := u.certFor(ca, caKey), u.certFor(badCA, badKey)
	// Three consecutive ports, so one port range of a network rule holds them.
	lns, base, err := listen3()
	if err != nil {
		return nil, err
	}

	u.TLSPort, u.PlainPort, u.BadPort = base, base+1, base+2

	for i, l := range []struct {
		name string
		cert func(*tls.ClientHelloInfo) (*tls.Certificate, error)
	}{{"tls", good}, {"plain", nil}, {"untrusted", bad}} {
		ln := lns[i]
		if l.cert != nil {
			ln = tls.NewListener(ln, &tls.Config{GetCertificate: l.cert, MinVersion: tls.VersionTLS12})
		}

		u.lns = append(u.lns, ln)

		srv := &http.Server{Handler: u.handler(l.name), ReadHeaderTimeout: 10 * time.Second, ErrorLog: log.New(io.Discard, "", 0)}
		go srv.Serve(ln) //nolint:errcheck // stops on Close
	}

	return u, nil
}

// listen3 binds three consecutive ports on 127.0.0.1.
func listen3() ([]net.Listener, int, error) {
	for range 50 {
		n, err := rand.Int(rand.Reader, big.NewInt(20000))
		if err != nil {
			return nil, 0, err
		}

		base := 30000 + int(n.Int64())

		var lns []net.Listener

		for p := base; p < base+3; p++ {
			ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", fmt.Sprintf("127.0.0.1:%d", p))
			if err != nil {
				break
			}

			lns = append(lns, ln)
		}

		if len(lns) == 3 {
			return lns, base, nil
		}

		for _, l := range lns {
			_ = l.Close()
		}
	}

	return nil, 0, fmt.Errorf("no three free consecutive ports")
}

// Close stops the listeners.
func (u *Upstream) Close() {
	for _, l := range u.lns {
		_ = l.Close()
	}
}

// Requests returns a copy of the recorded requests.
func (u *Upstream) Requests() []Request {
	u.mu.Lock()
	defer u.mu.Unlock()

	return append([]Request(nil), u.reqs...)
}

// Seen returns the requests to host (any listener) that hold v.
func (u *Upstream) Seen(host, v string) []Request {
	var out []Request

	for _, r := range u.Requests() {
		if r.Host == host && r.Has(v) {
			out = append(out, r)
		}
	}

	return out
}

// To returns the requests to host whose path starts with prefix.
func (u *Upstream) To(host, prefix string) []Request {
	var out []Request

	for _, r := range u.Requests() {
		if r.Host == host && strings.HasPrefix(r.Path, prefix) {
			out = append(out, r)
		}
	}

	return out
}

func (u *Upstream) handler(listener string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))

		host, port, err := net.SplitHostPort(r.Host)
		if err != nil {
			host, port = r.Host, ""
		}

		u.mu.Lock()
		u.reqs = append(u.reqs, Request{Listener: listener, Host: host, Path: r.URL.Path, Query: r.URL.RawQuery, Header: r.Header.Clone(), Body: string(body)})
		u.mu.Unlock()

		switch {
		case strings.HasPrefix(r.URL.Path, "/echo"):
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(r.Header) //nolint:errcheck // test server
		case strings.HasPrefix(r.URL.Path, "/redirect"):
			to := u.Other()
			if host == to {
				to = Allowed
			}

			scheme := "https"
			if listener == "plain" {
				scheme = "http"
			}

			http.Redirect(w, r, fmt.Sprintf("%s://%s/landing", scheme, net.JoinHostPort(to, port)), http.StatusFound)
		default:
			_, _ = fmt.Fprintf(w, "ok %s %s\n", listener, host)
		}
	})
}

func newCA() (*ecdsa.PrivateKey, *x509.Certificate, []byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, err
	}

	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: "lb test upstream CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}

	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, nil, err
	}

	c, err := x509.ParseCertificate(der)

	return key, c, der, err
}

func leaf(ca *x509.Certificate, caKey *ecdsa.PrivateKey, ips []net.IP) (*tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}

	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: Allowed},
		DNSNames: []string{Allowed}, IPAddresses: ips, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	der, err := x509.CreateCertificate(rand.Reader, tpl, ca, &key.PublicKey, caKey)
	if err != nil {
		return nil, err
	}

	return &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}
