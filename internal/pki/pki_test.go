package pki_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/pki"
	"github.com/axnic/boiste/internal/pki/pkitest"
	"github.com/axnic/boiste/internal/store"
)

// A leaf certificate lasts Lifetime, carries its names, and verifies against the CA only.
func TestIssueLifetimeNamesAndChain(t *testing.T) {
	ca := pkitest.WriteCA(t, t.TempDir())
	now := time.Now()

	c, err := ca.Issue(pki.CNSupervisor, []string{"boiste"}, []net.IP{net.IPv4(127, 0, 0, 1)}, now, pki.Lifetime)
	if err != nil {
		t.Fatal(err)
	}

	leaf := c.Leaf
	if leaf.Subject.CommonName != pki.CNSupervisor {
		t.Errorf("CN = %q", leaf.Subject.CommonName)
	}

	if d := leaf.NotAfter.Sub(now); d < pki.Lifetime-time.Minute || d > pki.Lifetime+time.Minute {
		t.Errorf("validity from now = %s, want %s", d, pki.Lifetime)
	}

	pool := x509.NewCertPool()
	pool.AddCert(ca.Cert)

	if _, err := leaf.Verify(x509.VerifyOptions{Roots: pool, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		t.Errorf("chain: %v", err)
	}

	other := pkitest.WriteCA(t, t.TempDir())
	if _, err := leaf.Verify(x509.VerifyOptions{Roots: poolOf(other), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err == nil {
		t.Error("a certificate verified against another CA")
	}
}

func poolOf(ca *pki.CA) *x509.CertPool {
	p := x509.NewCertPool()
	p.AddCert(ca.Cert)

	return p
}

// Run renews the certificate in use: the serial changes, and onIssue sees each new one.
func TestIdentityRenews(t *testing.T) {
	ca := pkitest.WriteCA(t, t.TempDir())

	id, err := pki.NewIdentity(ca, pki.CNAgent, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	first, _ := id.Certificate()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	seen := make(chan tls.Certificate, 4)
	go id.Run(ctx, 10*time.Millisecond, func(c tls.Certificate) {
		select {
		case seen <- c:
		default:
		}
	})

	deadline := time.After(5 * time.Second)
	for {
		select {
		case c := <-seen:
			if c.Leaf.SerialNumber.Cmp(first.Leaf.SerialNumber) != 0 {
				return
			}
		case <-deadline:
			t.Fatal("the certificate was not renewed")
		}
	}
}

// startTLS serves on a loopback listener with the server configuration, and returns its address.
func startTLS(t *testing.T, conf *tls.Config) string {
	t.Helper()

	lis, err := tls.Listen("tcp", "127.0.0.1:0", conf)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = lis.Close() })

	go func() {
		for {
			c, err := lis.Accept()
			if err != nil {
				return
			}

			go func() {
				defer func() { _ = c.Close() }()
				if tc, ok := c.(*tls.Conn); ok && tc.Handshake() == nil {
					// A clean close: the client reads an EOF, which is the accepted case.
					return
				}
			}()
		}
	}()

	return lis.Addr().String()
}

// handshake reports whether the client gets through the link to addr. In TLS 1.3 the client's handshake ends before the
// server has checked the client's certificate: the server's refusal arrives on the first read, so the test reads once. The
// accepting test server closes the connection cleanly, which is an EOF.
func handshake(addr string, conf *tls.Config) error {
	c, err := tls.Dial("tcp", addr, conf)
	if err != nil {
		return err
	}

	defer func() { _ = c.Close() }()

	if err := c.Handshake(); err != nil {
		return err
	}

	if _, err := c.Read(make([]byte, 1)); err != nil && !errors.Is(err, io.EOF) {
		return err
	}

	return nil
}

// The link is mTLS: a peer without a certificate, one from another CA, or the wrong name is refused on both sides.
func TestLinkRefusesUnknownPeers(t *testing.T) {
	dir := t.TempDir()
	ca := pkitest.WriteCA(t, dir)
	evil := pkitest.WriteCA(t, t.TempDir())

	srvID, err := pki.NewIdentity(ca, pki.CNAgent, []string{pki.CNAgent}, []net.IP{net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}

	sup, err := pki.NewIdentity(ca, pki.CNSupervisor, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	foreign, err := pki.NewIdentity(evil, pki.CNSupervisor, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	addr := startTLS(t, pki.ServerTLS(srvID.Certificate, ca))

	good := pki.ClientTLS(sup.Certificate, ca, pki.CNAgent)
	if err := handshake(addr, good); err != nil {
		t.Fatalf("the supervisor is refused: %v", err)
	}

	noCert := &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: poolOf(ca), ServerName: "127.0.0.1"}
	if err := handshake(addr, noCert); err == nil {
		t.Error("a client without a certificate got through")
	}

	fromOther := pki.ClientTLS(foreign.Certificate, ca, pki.CNAgent)
	if err := handshake(addr, fromOther); err == nil {
		t.Error("a certificate of another CA got through")
	}

	wrongName := pki.ClientTLS(sup.Certificate, ca, pki.CNSupervisor)
	if err := handshake(addr, wrongName); err == nil {
		t.Error("the client accepted a server that is not the agent")
	}
}

// LoadCA refuses a key that anyone but its owner can read, and accepts the 0600 one of the CA.
func TestLoadCARefusesOpenKey(t *testing.T) {
	root := t.TempDir()
	pkitest.WriteCA(t, root)
	certPath := filepath.Join(store.PKIDir(root), "ca.crt")
	keyPath := filepath.Join(store.PKIDir(root), "ca.key")

	if _, err := pki.LoadCA(frP(), certPath, keyPath); err != nil {
		t.Fatalf("0600 key refused: %v", err)
	}

	for _, mode := range []os.FileMode{0o640, 0o644, 0o604} {
		if err := os.Chmod(keyPath, mode); err != nil {
			t.Fatal(err)
		}

		_, err := pki.LoadCA(frP(), certPath, keyPath)
		if err == nil {
			t.Fatalf("key mode %04o loaded", mode)
		}

		if !strings.Contains(err.Error(), "refusé") {
			t.Errorf("mode %04o: error %q does not say the mode is refused", mode, err)
		}
	}
}

// frP is the printer of the tests: the default language, French.
func frP() *message.Printer {
	return i18n.Printer(func(string) string { return "" })
}
