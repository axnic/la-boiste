package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/axnic/boiste/internal/exec"
)

// signCert makes a CA and a user key in dir, and signs the user key for validity (ssh-keygen -V). It returns the path of
// the certificate. The tests make their certificates here: the CLI never signs one.
func signCert(t *testing.T, dir, validity string) string {
	t.Helper()

	run := func(args ...string) {
		t.Helper()

		res, err := exec.Run(exec.Cmd{Name: "/usr/bin/ssh-keygen", Args: args, Timeout: 30 * time.Second})
		if err != nil || res.Code != 0 {
			t.Fatalf("ssh-keygen %v: %v %s", args, err, res.Stderr)
		}
	}

	ca, key := filepath.Join(dir, "ca"), filepath.Join(dir, "user")
	run("-q", "-t", "ed25519", "-N", "", "-f", ca)
	run("-q", "-t", "ed25519", "-N", "", "-f", key)
	run("-q", "-s", ca, "-I", "test", "-n", "agent", "-V", validity, "-O", "clear", "-O", "permit-pty", key+".pub")

	return key + "-cert.pub"
}

func TestCheckCertificate(t *testing.T) {
	if err := checkCertificate(testP(), filepath.Join(t.TempDir(), "missing-cert.pub"), time.Now()); err == nil || !strings.Contains(err.Error(), "ssh:certificate:renew") {
		t.Fatalf("missing certificate: err = %v, want the renewal message", err)
	}

	fresh := signCert(t, t.TempDir(), "+365d")
	if err := checkCertificate(testP(), fresh, time.Now()); err != nil {
		t.Fatalf("fresh certificate refused: %v", err)
	}

	short := signCert(t, t.TempDir(), "+10d")
	if err := checkCertificate(testP(), short, time.Now()); err == nil || !strings.Contains(err.Error(), "moins de 30 jours") {
		t.Fatalf("certificate with 10 days left: err = %v, want the renewal message", err)
	}

	if err := checkCertificate(testP(), fresh, time.Now().Add(400*24*time.Hour)); err == nil || !strings.Contains(err.Error(), "expiré") {
		t.Fatalf("expired certificate: err = %v, want the expired message", err)
	}
}

func TestCheckCertificateDoesNotWrite(t *testing.T) {
	cert := signCert(t, t.TempDir(), "+365d")

	before, err := os.ReadFile(cert)
	if err != nil {
		t.Fatal(err)
	}

	if err := checkCertificate(testP(), cert, time.Now()); err != nil {
		t.Fatal(err)
	}

	after, _ := os.ReadFile(cert)
	if !bytes.Equal(before, after) {
		t.Error("the check rewrote the certificate")
	}
}
