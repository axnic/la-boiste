// Package pkitest makes the certificate authority of the gRPC link for the tests: a CA written where mise writes it
// (<state>/run/pki/ca.crt 0644, <state>/run/pki/ca.key 0600, PKCS#8 PEM, no password).
package pkitest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/pki"
	"github.com/axnic/boiste/internal/store"
)

// WriteCA writes a CA under the state dir (store.PKIDir) and returns it loaded. The files are those of store.Paths: CACert and CAKey.
func WriteCA(t testing.TB, state string) *pki.CA {
	t.Helper()

	dir := store.PKIDir(state)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "boiste-test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}

	certPath, keyPath := filepath.Join(dir, "ca.crt"), filepath.Join(dir, "ca.key")
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}

	ca, err := pki.LoadCA(i18n.Printer(func(string) string { return "" }), certPath, keyPath)
	if err != nil {
		t.Fatal(err)
	}

	return ca
}
