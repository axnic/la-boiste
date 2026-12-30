package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// testAgent is the dedicated source agent of the series (experiment 04): an in-memory keyring
// with two throwaway keys, K1 (declared) and K2 (not declared). No Touch ID,
// no key of the user.
type testAgent struct {
	sock   string
	k1, k2 ssh.PublicKey
	k1PEM  string // OpenSSH private key of K1, for the leak scan
	kr     agent.Agent
	close  func()
}

func newTestAgent() (*testAgent, error) {
	dir, err := os.MkdirTemp("", "lb-e2e-agent-")
	if err != nil {
		return nil, err
	}
	a := &testAgent{sock: filepath.Join(dir, "agent.sock"), kr: agent.NewKeyring()}
	for i := 0; i < 2; i++ {
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		if err := a.kr.Add(agent.AddedKey{PrivateKey: priv, Comment: []string{"k1", "k2"}[i]}); err != nil {
			return nil, err
		}
		s, _ := ssh.NewSignerFromKey(priv)
		if i == 0 {
			a.k1 = s.PublicKey()
			blk, err := ssh.MarshalPrivateKey(priv, "")
			if err != nil {
				return nil, err
			}
			a.k1PEM = string(pem.EncodeToMemory(blk))
		} else {
			a.k2 = s.PublicKey()
		}
	}
	ln, err := net.Listen("unix", a.sock)
	if err != nil {
		return nil, err
	}
	a.close = func() { ln.Close(); os.RemoveAll(dir) }
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go agent.ServeAgent(a.kr, c) //nolint:errcheck // test agent
		}
	}()
	return a, nil
}

func authorized(k ssh.PublicKey) string {
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k)))
}

// secretChunk is a line from the middle of the private key: the leak needle.
func (a *testAgent) secretChunk() string {
	l := strings.Split(strings.TrimSpace(a.k1PEM), "\n")
	return l[len(l)/2]
}
