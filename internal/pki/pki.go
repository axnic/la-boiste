// Package pki holds the certificates of the gRPC link between the host supervisor and the agent-sandbox: the certificate
// authority that mise creates, the leaf certificates each end issues for itself, and the TLS configurations built on them.
package pki

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"strconv"
	"sync"
	"syscall"
	"time"

	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/store"
)

// Lifetime is the validity of a leaf certificate. Each end renews its own certificate every RenewEvery, well before it expires.
const (
	Lifetime   = 6 * time.Hour
	RenewEvery = 4 * time.Hour
)

// The common names of the certificates of the link. The agent-sandbox's server trusts the names it is given per method
// (agent/server), and the supervisor checks that it talks to the agent's server.
const (
	CNSupervisor = "boiste-supervisor" // the host supervisor, the only caller of Sign
	CNAgent      = "boiste-agent"      // the agent-sandbox's server
	CNAgentCLI   = "boiste-agent-cli"  // the CLI inside the agent-sandbox: it reads Status only
)

// retryEvery is the pause before a failed renewal is tried again: the certificate in use stays valid until its end.
const retryEvery = time.Minute

// CA is the certificate authority of the gRPC link. Its key is read by the host supervisor and by the agent-sandbox's server only.
type CA struct {
	Cert *x509.Certificate
	key  crypto.Signer
	p    *message.Printer // formats the messages of the CA; nil when the CA was not loaded
}

// printer is the printer of the CA's messages: the one it was loaded with, French otherwise.
func (ca *CA) printer() *message.Printer {
	if ca.p != nil {
		return ca.p
	}

	return i18n.Printer(func(string) string { return "" })
}

// LoadCACertificate reads the CA certificate alone, without its key: a client verifies the link with it and signs nothing.
// p formats the messages of the errors.
func LoadCACertificate(p *message.Printer, certPath string) (*CA, error) {
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return nil, i18n.Wrap(p.Sprintf("gRPC CA certificate: %v", err), err)
	}

	block, _ := pem.Decode(certPEM)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New(p.Sprintf("gRPC CA certificate: PEM CERTIFICATE expected (%s)", certPath))
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, i18n.Wrap(p.Sprintf("gRPC CA certificate: %v", err), err)
	}

	if !cert.IsCA {
		return nil, errors.New(p.Sprintf("gRPC CA certificate: not a certificate authority (%s)", certPath))
	}

	return &CA{Cert: cert, p: p}, nil
}

// maxKeyMode is the most a key of the CA may grant: its owner reads and writes it, nobody else does.
const maxKeyMode = 0o600

// LoadCA reads the CA certificate and its key, both PEM. The key is PKCS#8 or SEC 1 (EC) and unencrypted, and is refused
// unless only its owner can read it, and the current user owns it.
func LoadCA(p *message.Printer, certPath, keyPath string) (*CA, error) {
	ca, err := LoadCACertificate(p, certPath)
	if err != nil {
		return nil, err
	}

	if err := checkKeyFile(p, keyPath); err != nil {
		return nil, err
	}

	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, i18n.Wrap(p.Sprintf("gRPC CA key: %v", err), err)
	}

	kb, _ := pem.Decode(keyPEM)
	if kb == nil {
		return nil, errors.New(p.Sprintf("gRPC CA key: PEM expected (%s)", keyPath))
	}

	key, err := parseKey(p, kb.Bytes)
	if err != nil {
		return nil, err
	}

	ca.key = key

	return ca, nil
}

// checkKeyFile refuses a key that its owner does not hold alone: a mode wider than maxKeyMode, or an owner other than the
// current user.
func checkKeyFile(p *message.Printer, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return i18n.Wrap(p.Sprintf("gRPC CA key: %v", err), err)
	}

	if mode := info.Mode().Perm(); mode&^maxKeyMode != 0 {
		return errors.New(p.Sprintf("gRPC CA key: mode %s refused, %s at most (%s)", fmt.Sprintf("%04o", mode), fmt.Sprintf("%04o", maxKeyMode), path))
	}

	if st, ok := info.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Getuid() {
		return errors.New(p.Sprintf("gRPC CA key: owner uid %s, the current user's (uid %s) expected (%s)", strconv.Itoa(int(st.Uid)), strconv.Itoa(os.Getuid()), path))
	}

	return nil
}

// parseKey reads a PKCS#8 key, or an EC key in SEC 1 form.
func parseKey(p *message.Printer, der []byte) (crypto.Signer, error) {
	if k, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		if s, ok := k.(crypto.Signer); ok {
			return s, nil
		}

		return nil, errors.New(p.Sprintf("key cannot sign"))
	}

	k, err := x509.ParseECPrivateKey(der)
	if err != nil {
		return nil, errors.New(p.Sprintf("unreadable key (PKCS#8 or EC expected)"))
	}

	return k, nil
}

// Issue returns a certificate for cn, signed by the CA, valid for life from now. It is usable as a server and as a client
// certificate, and carries dns and ips as its subject alternative names.
func (ca *CA) Issue(cn string, dns []string, ips []net.IP, now time.Time, life time.Duration) (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		return tls.Certificate{}, err
	}

	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    now.Add(-time.Minute),
		NotAfter:     now.Add(life),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		DNSNames:     dns,
		IPAddresses:  ips,
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.Cert, &key.PublicKey, ca.key)
	if err != nil {
		return tls.Certificate{}, err
	}

	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return tls.Certificate{}, err
	}

	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, nil
}

// pool returns the CA as the root of the verification.
func (ca *CA) pool() *x509.CertPool {
	p := x509.NewCertPool()
	p.AddCert(ca.Cert)

	return p
}

// Identity is the certificate one end of the link presents. It is issued at once by NewIdentity, then renewed by Run.
type Identity struct {
	ca  *CA
	cn  string
	dns []string
	ips []net.IP

	mu   sync.RWMutex
	cert tls.Certificate
}

// NewIdentity issues the first certificate of cn, with dns and ips as subject alternative names.
func NewIdentity(ca *CA, cn string, dns []string, ips []net.IP) (*Identity, error) {
	id := &Identity{ca: ca, cn: cn, dns: dns, ips: ips}
	if err := id.Renew(); err != nil {
		return nil, err
	}

	return id, nil
}

// Renew issues a new certificate now. The one in use is replaced only when this succeeds.
func (id *Identity) Renew() error {
	c, err := id.ca.Issue(id.cn, id.dns, id.ips, time.Now(), Lifetime)
	if err != nil {
		return err
	}

	id.mu.Lock()
	id.cert = c
	id.mu.Unlock()

	return nil
}

// Certificate returns the certificate in use.
func (id *Identity) Certificate() (tls.Certificate, error) {
	id.mu.RLock()
	defer id.mu.RUnlock()

	return id.cert, nil
}

// Run calls onIssue with the certificate in use (nil: none), then renews it every `every` until ctx ends, and calls onIssue
// with each new one. A failed renewal is retried after a minute, while the certificate in use is still valid.
func (id *Identity) Run(ctx context.Context, every time.Duration, onIssue func(tls.Certificate)) {
	notify := func() {
		if onIssue != nil {
			c, _ := id.Certificate()
			onIssue(c)
		}
	}

	notify()

	wait := every
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}

		if err := id.Renew(); err != nil {
			wait = retryEvery
			continue
		}

		wait = every
		notify()
	}
}

// ServerTLS is the TLS configuration of a server: it presents get's certificate, and accepts only the clients whose
// certificate the CA signed. Who may call what is decided on top of that, by the peer's common name.
func ServerTLS(get func() (tls.Certificate, error), ca *CA) *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS13,
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			c, err := get()
			return &c, err
		},
		ClientAuth: tls.RequireAndVerifyClientCert,
		ClientCAs:  ca.pool(),
	}
}

// ClientTLS is the TLS configuration of a client: it presents get's certificate, and accepts only a server whose certificate the
// CA signed and whose common name is peerCN.
func ClientTLS(get func() (tls.Certificate, error), ca *CA, peerCN string) *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS13,
		GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
			c, err := get()
			return &c, err
		},
		RootCAs: ca.pool(),
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 || cs.PeerCertificates[0].Subject.CommonName != peerCN {
				return errors.New(ca.printer().Sprintf("pki: the server is not %s", peerCN))
			}

			return nil
		},
	}
}

// LoadCertificate reads a certificate and its key written in PEM, as the agent-sandbox's server writes them for its CLI.
func LoadCertificate(certPath, keyPath string) (tls.Certificate, error) {
	return tls.LoadX509KeyPair(certPath, keyPath)
}

// WriteCertificate writes c as PEM: the certificate chain to certPath (0644), its key to keyPath (0600). Both are written in place.
func WriteCertificate(c tls.Certificate, certPath, keyPath string, owner int) error {
	der, err := x509.MarshalPKCS8PrivateKey(c.PrivateKey)
	if err != nil {
		return err
	}

	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})

	var certPEM []byte
	for _, d := range c.Certificate {
		certPEM = append(certPEM, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: d})...)
	}

	if err := store.WriteAtomicNoBak(keyPath, keyPEM, 0o600); err != nil {
		return err
	}

	if err := store.WriteAtomicNoBak(certPath, certPEM, 0o644); err != nil {
		return err
	}

	if owner >= 0 {
		if err := os.Chown(keyPath, owner, owner); err != nil {
			return err
		}

		return os.Chown(certPath, owner, owner)
	}

	return nil
}
