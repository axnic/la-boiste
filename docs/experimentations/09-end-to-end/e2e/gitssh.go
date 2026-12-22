package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
)

// gitServer is the Git forge of the tests (experiment 04, T8): a small SSH server on 127.0.0.1 of the
// host that runs git-upload-pack and git-receive-pack on bare repositories of
// root. User "git" accepts key k1, user "k2" accepts key k2. The VM reaches it
// only through a vsock route (daemon TCP service "git").
type gitServer struct {
	ln   net.Listener
	root string
	Logf func(string, ...any)
}

func startGitServer(root string, k1, k2 ssh.PublicKey, logf func(string, ...any)) (*gitServer, error) {
	_, hk, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	signer, err := ssh.NewSignerFromKey(hk)
	if err != nil {
		return nil, err
	}
	allowed := map[string]string{"git": string(k1.Marshal()), "k2": string(k2.Marshal())}
	cfg := &ssh.ServerConfig{PublicKeyCallback: func(m ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
		if want, ok := allowed[m.User()]; ok && want == string(k.Marshal()) {
			return nil, nil
		}
		return nil, fmt.Errorf("key refused for %s", m.User())
	}}
	cfg.AddHostKey(signer)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	g := &gitServer{ln: ln, root: root, Logf: logf}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go g.serve(c, cfg)
		}
	}()
	return g, nil
}

func (g *gitServer) Addr() string { return g.ln.Addr().String() }
func (g *gitServer) Close()       { g.ln.Close() }

func (g *gitServer) serve(c net.Conn, cfg *ssh.ServerConfig) {
	sc, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		g.Logf("git fixture: handshake: %v", err)
		return
	}
	defer sc.Close()
	g.Logf("git fixture: user %s authenticated", sc.User())
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		if nc.ChannelType() != "session" {
			nc.Reject(ssh.UnknownChannelType, "session only") //nolint:errcheck // fixture
			continue
		}
		ch, creqs, err := nc.Accept()
		if err != nil {
			return
		}
		go g.session(ch, creqs)
	}
}

func (g *gitServer) session(ch ssh.Channel, reqs <-chan *ssh.Request) {
	defer ch.Close()
	for r := range reqs {
		if r.Type != "exec" {
			r.Reply(r.Type == "env", nil) //nolint:errcheck // fixture
			continue
		}
		var p struct{ Cmd string }
		ssh.Unmarshal(r.Payload, &p) //nolint:errcheck // checked below
		verb, arg, _ := strings.Cut(p.Cmd, " ")
		repo := filepath.Join(g.root, filepath.Base(strings.Trim(arg, "'\" /")))
		if verb != "git-upload-pack" && verb != "git-receive-pack" {
			r.Reply(false, nil) //nolint:errcheck // fixture
			return
		}
		r.Reply(true, nil) //nolint:errcheck // fixture
		g.Logf("git fixture: %s %s", verb, repo)
		cmd := exec.Command("git", strings.TrimPrefix(verb, "git-"), repo)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = ch, ch, ch.Stderr()
		cmd.Env = gitEnv
		code := 0
		if err := cmd.Run(); err != nil {
			code = 1
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			}
		}
		ch.SendRequest("exit-status", false, ssh.Marshal(struct{ C uint32 }{uint32(code)})) //nolint:errcheck // fixture
		return
	}
}

var _ io.Reader = (ssh.Channel)(nil)
