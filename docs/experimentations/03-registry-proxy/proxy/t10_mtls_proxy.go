package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// MTLSProxy is experimentation T10: client certificates towards the proxy.
type MTLSProxy struct{ base }

var _ = experiment.Register(&MTLSProxy{base{Info: experiment.Info{
	ID: "T10", Name: "mtls-proxy", Domain: "auth",
	Description: "dockerd with an https:// proxy that requires a client certificate (PASS = observation confirmed). The claim \"dockerd cannot authenticate\" is FALSE with the containerd image store: daemon.json alone gives no certificate and certs.d/<proxy address> is not used, but the certs.d certificate of a registry is presented to the proxy, and certs.d/_default is presented for any registry. Control: the same proxy without the requirement works.",
}}})

// front is a TLS front of the registry proxy: it makes it an https:// proxy,
// and records what the handshakes show.
type front struct {
	ln     net.Listener
	config atomic.Pointer[tls.Config]

	mu     sync.Mutex
	certs  []string // common name of each client certificate received
	errors []string // handshake errors
}

func newFront(target int) (*front, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	f := &front{ln: ln}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(c, target)
		}
	}()
	return f, nil
}

func (f *front) port() int { return f.ln.Addr().(*net.TCPAddr).Port }

func (f *front) serve(c net.Conn, target int) {
	defer c.Close()
	tc := tls.Server(c, f.config.Load())
	err := tc.Handshake()
	f.mu.Lock()
	if err != nil {
		f.errors = append(f.errors, err.Error())
	} else if peers := tc.ConnectionState().PeerCertificates; len(peers) > 0 {
		f.certs = append(f.certs, peers[0].Subject.CommonName)
	}
	f.mu.Unlock()
	if err != nil {
		return
	}
	up, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", target))
	if err != nil {
		return
	}
	defer up.Close()
	go func() { io.Copy(up, tc); up.Close() }() //nolint:errcheck // ends with a side
	io.Copy(tc, up)                             //nolint:errcheck
}

// seen returns and forgets the handshakes.
func (f *front) seen() (certs, errs []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	certs, errs, f.certs, f.errors = f.certs, f.errors, nil, nil
	return certs, errs
}

type keyPair struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

func (k keyPair) certPEM() []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: k.cert.Raw})
}

func (k keyPair) keyPEM() ([]byte, error) {
	b, err := x509.MarshalECPrivateKey(k.key)
	return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: b}), err
}

// newCert makes a certificate signed by parent; parent nil: a CA.
func newCert(cn string, parent *keyPair, use x509.ExtKeyUsage, ips ...net.IP) (keyPair, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return keyPair{}, err
	}
	n, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return keyPair{}, err
	}
	tpl := &x509.Certificate{SerialNumber: n, Subject: pkix.Name{CommonName: cn},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour), IPAddresses: ips}
	signer, signerKey := tpl, key
	if parent == nil {
		tpl.IsCA, tpl.BasicConstraintsValid, tpl.KeyUsage = true, true, x509.KeyUsageCertSign
	} else {
		tpl.KeyUsage, tpl.ExtKeyUsage = x509.KeyUsageDigitalSignature, []x509.ExtKeyUsage{use}
		signer, signerKey = parent.cert, parent.key
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, signer, &key.PublicKey, signerKey)
	if err != nil {
		return keyPair{}, err
	}
	cert, err := x509.ParseCertificate(der)
	return keyPair{cert, key}, err
}

// Run points dockerd to a front without, then with, a required client
// certificate, and tries each place where dockerd reads one.
func (x *MTLSProxy) Run(e *experiment.E) {
	anon := x.fakeUpstream("", "")
	var p *proxy.Proxy
	var open, strict *front
	if e.Step("start-proxy-and-tls-fronts", func() (err error) {
		if _, err = anon.Push("team/app", "v1"); err != nil {
			return err
		}
		if p, err = proxy.Start(proxy.Config{Logf: func(f string, a ...any) { x.logf(e, "proxy: "+f, a...) }, Anonymous: rewrite{anon.Host()}}); err != nil {
			return err
		}
		x.onCleanup(p.Close)
		trackToken(p)
		for _, f := range []**front{&open, &strict} {
			if *f, err = newFront(p.Port()); err != nil {
				return err
			}
			ln := (*f).ln
			x.onCleanup(func() { ln.Close() })
		}
		return nil
	}) != nil {
		return
	}
	var v *vm.VM
	var gw string
	if e.Step("start-vm-dockerd", func() (err error) {
		v, gw, err = x.dockerVM(e, "lb-r-t10", p, open.port(), strict.port())
		return
	}) != nil {
		return
	}

	// useProxy restarts dockerd with f as its https:// proxy.
	useProxy := func(f *front) error {
		url := fmt.Sprintf("https://%s:%s@%s:%d", proxy.ProxyUser, p.Token().Reveal(), gw, f.port())
		if err := v.WriteFile(bg, "/etc/docker/daemon.json", []byte(fmt.Sprintf(`{"proxies": {"http-proxy": %q, "https-proxy": %q}}`, url, url))); err != nil {
			return err
		}
		if err := x.vmOK(e, v, `p=$(cat /var/run/docker.pid); kill $p; for i in $(seq 100); do kill -0 $p 2>/dev/null || exit 0; sleep 0.2; done; exit 1`); err != nil {
			return err
		}
		return x.startDockerd(e, v)
	}
	var client keyPair
	// install puts the client certificate in /etc/docker/certs.d/<dir>.
	install := func(dir string) error {
		d := "/etc/docker/certs.d/" + dir
		if err := x.vmOK(e, v, "rm -rf /etc/docker/certs.d && mkdir -p "+d); err != nil {
			return err
		}
		key, err := client.keyPEM()
		if err != nil {
			return err
		}
		if err := v.WriteFile(bg, d+"/client.cert", client.certPEM()); err != nil {
			return err
		}
		return v.WriteFile(bg, d+"/client.key", key)
	}
	// pull pulls reg/team/app:v1 through strict and says what the front got.
	pull := func(reg string) (ok bool, certs, errs []string, err error) {
		strict.seen()
		r, err := x.sh(e, v, "docker rmi -f "+reg+"/team/app:v1 >/dev/null 2>&1; docker pull "+reg+"/team/app:v1", 2*time.Minute)
		if err != nil {
			return false, nil, nil, err
		}
		certs, errs = strict.seen()
		x.logf(e, "pull %s: ok=%v client certificates=%v handshake errors=%v", reg, r.Code == 0, slices.Compact(certs), slices.Compact(errs))
		return r.Code == 0, certs, errs, nil
	}
	// refused checks that the pull fails because no certificate was sent.
	refused := func(reg string) error {
		ok, certs, errs, err := pull(reg)
		if err != nil {
			return err
		}
		if ok || len(certs) > 0 || !strings.Contains(strings.Join(errs, "\n"), "didn't provide a certificate") {
			return fmt.Errorf("pull ok=%v certificates=%v errors=%v", ok, certs, errs)
		}
		return nil
	}

	if e.Step("control-https-proxy-without-client-cert", func() error {
		ca, err := newCert("lb test proxy CA", nil, 0)
		if err != nil {
			return err
		}
		server, err := newCert("lb test proxy", &ca, x509.ExtKeyUsageServerAuth, net.ParseIP(gw))
		if err != nil {
			return err
		}
		if client, err = newCert("lb-test-client", &ca, x509.ExtKeyUsageClientAuth); err != nil {
			return err
		}
		pool := x509.NewCertPool()
		pool.AddCert(ca.cert)
		cfg := &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{server.cert.Raw}, PrivateKey: server.key}}}
		open.config.Store(cfg)
		req := cfg.Clone()
		req.ClientAuth, req.ClientCAs = tls.RequireAndVerifyClientCert, pool
		strict.config.Store(req)
		if err := v.WriteFile(bg, "/usr/local/share/ca-certificates/lb-front.crt", ca.certPEM()); err != nil {
			return err
		}
		if err := x.vmOK(e, v, "cat /usr/local/share/ca-certificates/lb-front.crt >> /etc/ssl/certs/ca-certificates.crt"); err != nil {
			return err
		}
		if err := useProxy(open); err != nil {
			return err
		}
		return x.vmOK(e, v, "docker pull open.example.com/team/app:v1")
	}) != nil {
		return
	}
	if e.Step("client-cert-required-no-daemon-setting-fails", func() error {
		if err := useProxy(strict); err != nil {
			return err
		}
		return refused("none.example.com")
	}) != nil {
		return
	}
	e.Step("certs.d-of-proxy-address-not-presented", func() error {
		if err := install(fmt.Sprintf("%s:%d", gw, strict.port())); err != nil {
			return err
		}
		return refused("proxydir.example.com")
	})
	e.Step("certs.d-of-a-registry-is-presented-to-the-proxy", func() error {
		if err := install("perreg.example.com"); err != nil {
			return err
		}
		ok, certs, errs, err := pull("perreg.example.com")
		if err == nil && (!ok || !slices.Contains(certs, "lb-test-client")) {
			err = fmt.Errorf("pull ok=%v certificates=%v errors=%v", ok, certs, errs)
		}
		return err
	})
	e.Step("certs.d-covers-that-registry-only", func() error {
		return refused("other.example.com")
	})
	e.Step("certs.d-docker.io-is-presented-for-docker-hub", func() error {
		if err := install("docker.io"); err != nil {
			return err
		}
		ok, certs, errs, err := pull("docker.io")
		if err == nil && (!ok || !slices.Contains(certs, "lb-test-client")) {
			err = fmt.Errorf("pull ok=%v certificates=%v errors=%v", ok, certs, errs)
		}
		return err
	})
	e.Step("certs.d-_default-is-presented-for-any-registry", func() error {
		if err := install("_default"); err != nil {
			return err
		}
		for _, reg := range []string{"fallback.example.com", "another.example.org", "docker.io"} {
			ok, certs, errs, err := pull(reg)
			if err == nil && (!ok || !slices.Contains(certs, "lb-test-client")) {
				err = fmt.Errorf("%s: pull ok=%v certificates=%v errors=%v", reg, ok, certs, errs)
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
	e.Step("record-image-store", func() error { return x.vmOK(e, v, "docker info -f '{{.Driver}} {{.DriverStatus}}'") })
}
