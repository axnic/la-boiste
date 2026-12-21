package lock

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func hostKey(t *testing.T) ssh.Signer {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	s, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return s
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
	if d := got.Domains(); len(d) != 2 || d[0] != "a.example.com" {
		t.Errorf("domains = %v", d)
	}
	if lines := got.Lines("b.example.com"); len(lines) != 1 || lines[0] != "b.example.com ssh-ed25519 AAAA" {
		t.Errorf("lines = %v", lines)
	}
}

func TestGitHub(t *testing.T) {
	sg := hostKey(t)
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sg.PublicKey())))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"ssh_keys": []string{line}})
	}))
	defer srv.Close()
	old := GitHubMeta
	GitHubMeta = srv.URL
	defer func() { GitHubMeta = old }()
	l := &Lock{KnownHosts: map[string][]Key{}}
	if err := l.Resolve(context.Background(), "github.com"); err != nil {
		t.Fatal(err)
	}
	k := l.KnownHosts["github.com"]
	if len(k) != 1 || k[0].Fingerprint != ssh.FingerprintSHA256(sg.PublicKey()) {
		t.Errorf("keys = %+v", k)
	}
}

// A server with one ed25519 key: the scan finds it, and the algorithms the
// server does not have are skipped.
func TestScan(t *testing.T) {
	sg := hostKey(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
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
	keys, err := scan(context.Background(), ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0].Fingerprint != ssh.FingerprintSHA256(sg.PublicKey()) {
		t.Errorf("keys = %+v", keys)
	}
}
