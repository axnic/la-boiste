package cli

import (
	"bytes"
	"golang.org/x/text/message"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/store"
	"github.com/axnic/boiste/internal/supervisor/client"
	"github.com/axnic/boiste/internal/ui"
)

// sshApp returns an App whose state folder is a temp dir, the state folder, and the output it prints.
func sshApp(t *testing.T) (*clirun.App, string, *bytes.Buffer) {
	t.Helper()

	state := t.TempDir()
	out := &bytes.Buffer{}

	return &clirun.App{P: testP(), UI: ui.New(out), Paths: store.Paths{State: state}}, state, out
}

// placeCert puts a certificate signed for validity at the owner's place in the state folder, as the renewal task leaves it.
func placeCert(t *testing.T, state, validity string) string {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(state, "ssh"), 0o700); err != nil {
		t.Fatal(err)
	}

	src := signCert(t, t.TempDir(), validity)
	dst := filepath.Join(state, "ssh", "boiste-cert.pub")

	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(dst, b, 0o644); err != nil {
		t.Fatal(err)
	}

	return dst
}

// stubSSH replaces the supervisor and the relay for a test: they fail the test when called unless the test sets them.
// relayed records that the relay ran. The originals are restored at the end.
func stubSSH(t *testing.T, relayed *bool) {
	t.Helper()

	oe, or := sshEnsureFn, sshRelayFn

	t.Cleanup(func() { sshEnsureFn, sshRelayFn = oe, or })

	sshEnsureFn = func(client.EnsureConfig) error { return nil }
	sshRelayFn = func(_ *message.Printer, _ string, _ string, _ io.Reader, _ io.Writer, _ func(string)) error {
		*relayed = true
		return nil
	}
}

func TestSshRefusesAMissingCertificate(t *testing.T) {
	app, _, _ := sshApp(t)
	relayed := false

	stubSSH(t, &relayed)
	sshEnsureFn = func(client.EnsureConfig) error {
		t.Fatal("the supervisor was started without a certificate")
		return nil
	}

	err := (&Ssh{Host: "127.0.0.1", Port: 2222}).Run(app)
	if err == nil || !strings.Contains(err.Error(), "ssh:certificate:renew") {
		t.Fatalf("err = %v, want the renewal message", err)
	}

	if relayed {
		t.Error("a connection was relayed without a certificate")
	}
}

func TestSshRefusesAnExpiringCertificate(t *testing.T) {
	app, state, _ := sshApp(t)
	relayed := false

	placeCert(t, state, "+10d")
	stubSSH(t, &relayed)

	err := (&Ssh{Host: "127.0.0.1", Port: 2222}).Run(app)
	if err == nil || !strings.Contains(err.Error(), "moins de 30 jours") {
		t.Fatalf("err = %v, want the expiring message", err)
	}

	if relayed {
		t.Error("a connection was relayed with an expiring certificate")
	}
}

func TestSshAcceptsARecentCertificateWithoutWriting(t *testing.T) {
	app, state, _ := sshApp(t)
	cert := placeCert(t, state, "+365d")

	before, err := os.ReadFile(cert)
	if err != nil {
		t.Fatal(err)
	}

	relayed := false

	stubSSH(t, &relayed)

	if err := (&Ssh{Host: "127.0.0.1", Port: 2222}).Run(app); err != nil {
		t.Fatalf("recent certificate refused: %v", err)
	}

	if !relayed {
		t.Error("the connection was not relayed")
	}

	after, err := os.ReadFile(cert)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Error("ssh rewrote the certificate")
	}
}
