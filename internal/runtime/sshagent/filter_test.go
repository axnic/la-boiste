package sshagent

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// TestFilter: a source agent with two keys; the filter declares one.
func TestFilter(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.sock")
	kr := agent.NewKeyring()

	var pubs []ssh.PublicKey

	for range 2 {
		_, priv, _ := ed25519.GenerateKey(rand.Reader)
		if err := kr.Add(agent.AddedKey{PrivateKey: priv}); err != nil {
			t.Fatal(err)
		}

		s, _ := ssh.NewSignerFromKey(priv)
		pubs = append(pubs, s.PublicKey())
	}

	ln, err := net.Listen("unix", src)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}

			go agent.ServeAgent(kr, c) //nolint:errcheck // test agent
		}
	}()

	f, err := NewFilter(src, []string{string(ssh.MarshalAuthorizedKey(pubs[0]))})
	if err != nil {
		t.Fatal(err)
	}

	a, b := net.Pipe()
	go f.Serve(a) //nolint:errcheck // ends with the pipe

	c := agent.NewClient(b)

	keys, err := c.List()
	if err != nil || len(keys) != 1 || string(keys[0].Marshal()) != string(pubs[0].Marshal()) {
		t.Fatalf("list = %v, %v; want only the declared key", keys, err)
	}

	sig, err := c.Sign(pubs[0], []byte("data"))
	if err != nil || pubs[0].Verify([]byte("data"), sig) != nil {
		t.Fatalf("sign with declared key: %v", err)
	}

	if _, err := c.Sign(pubs[1], []byte("data")); err == nil {
		t.Fatal("sign with undeclared key worked")
	}

	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	if err := c.Add(agent.AddedKey{PrivateKey: priv}); err == nil {
		t.Fatal("add worked")
	}

	if err := c.RemoveAll(); err == nil {
		t.Fatal("remove-all worked")
	}

	if all, _ := kr.List(); len(all) != 2 {
		t.Fatalf("source changed: %d keys", len(all))
	}
}
