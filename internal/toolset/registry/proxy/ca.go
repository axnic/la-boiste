package proxy

// The certificate authority of one proxy. The VM trusts its certificate; the
// private key never leaves the host process.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// CAValidity is the life of the CA of one proxy. It must exceed the maximum
// life of a VM (vm.MaxLifetime): the VM trusts this CA until it stops.
const CAValidity = 365 * 24 * time.Hour

type ca struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
	pem  []byte

	mu     sync.Mutex
	leaves map[string]*tls.Certificate // by host name, at most maxLeaves
}

func newCA() (*ca, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}

	tpl := &x509.Certificate{
		SerialNumber:          serial(),
		Subject:               pkix.Name{CommonName: "la-boiste registry proxy"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(CAValidity),
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}

	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}

	return &ca{
		cert: cert, key: key, leaves: map[string]*tls.Certificate{},
		pem: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
	}, nil
}

// loadOrNewCA reads the CA of a state directory, or makes one and writes it
// there (mode 0600). A restarted daemon keeps the CA that the VM trusts.
func loadOrNewCA(dir string) (*ca, error) {
	keyPath, certPath := filepath.Join(dir, "ca-key.pem"), filepath.Join(dir, "ca.pem")
	kb, kerr := os.ReadFile(keyPath)

	cb, cerr := os.ReadFile(certPath)
	if kerr == nil && cerr == nil {
		kblk, _ := pem.Decode(kb)

		cblk, _ := pem.Decode(cb)
		if kblk == nil || cblk == nil {
			return nil, fmt.Errorf("bad CA files in %s", dir)
		}

		key, err := x509.ParseECPrivateKey(kblk.Bytes)
		if err != nil {
			return nil, err
		}

		cert, err := x509.ParseCertificate(cblk.Bytes)
		if err != nil {
			return nil, err
		}

		return &ca{cert: cert, key: key, leaves: map[string]*tls.Certificate{}, pem: cb}, nil
	}

	c, err := newCA()
	if err != nil {
		return nil, err
	}

	der, err := x509.MarshalECPrivateKey(c.key)
	if err != nil {
		return nil, err
	}

	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		return nil, err
	}

	return c, os.WriteFile(certPath, c.pem, 0o600)
}

// leaf returns a certificate for host, signed by the CA.
func (c *ca) leaf(host string) (*tls.Certificate, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if l, ok := c.leaves[host]; ok {
		return l, nil
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}

	tpl := &x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: host},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     c.cert.NotAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	if ip := net.ParseIP(host); ip != nil {
		tpl.IPAddresses = []net.IP{ip}
	} else {
		tpl.DNSNames = []string{host}
	}

	der, err := x509.CreateCertificate(rand.Reader, tpl, c.cert, &key.PublicKey, c.key)
	if err != nil {
		return nil, err
	}

	l := &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}

	evictOne(c.leaves, maxLeaves)
	c.leaves[host] = l

	return l, nil
}

func serial() *big.Int {
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))

	return n
}
