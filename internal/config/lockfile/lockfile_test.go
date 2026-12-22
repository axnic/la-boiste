package lockfile

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/ssh"
)

func hostKey(t *testing.T) ssh.Signer {
	t.Helper()

	_, priv, _ := ed25519.GenerateKey(rand.Reader)

	s, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

// sshServer starts an SSH server with the host key sg, and returns its address.
func sshServer(t *testing.T, sg ssh.Signer) string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { ln.Close() })

	cfg := &ssh.ServerConfig{NoClientAuth: true}
	cfg.AddHostKey(sg)

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}

			go func() {
				defer c.Close()

				ssh.NewServerConn(c, cfg) //nolint:errcheck // the client aborts
			}()
		}
	}()

	return ln.Addr().String()
}

func TestRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "Boistefile.lock")

	l, err := Load(p)
	if err != nil || len(l.KnownHosts) != 0 {
		t.Fatalf("missing file: %v %v", l, err)
	}

	l.KnownHosts["b.example.com"] = []Key{{Type: "ssh-ed25519", Key: "AAAA", Fingerprint: "SHA256:x"}}

	l.KnownHosts["a.example.com"] = nil
	if err := l.Save(p); err != nil {
		t.Fatal(err)
	}

	got, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}

	if ks := got.KnownHosts["b.example.com"]; len(ks) != 1 || ks[0] != l.KnownHosts["b.example.com"][0] {
		t.Errorf("keys = %v", ks)
	}
}

// A server with one ed25519 key: the scan finds it, and the algorithms the
// server does not have are skipped.
func TestScan(t *testing.T) {
	sg := hostKey(t)

	keys, err := scan(context.Background(), sshServer(t, sg))
	if err != nil {
		t.Fatal(err)
	}

	if len(keys) != 1 || keys[0].Fingerprint != ssh.FingerprintSHA256(sg.PublicKey()) {
		t.Errorf("keys = %+v", keys)
	}
}
