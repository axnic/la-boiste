// Package repo is the fake dotfiles repository: a bare git repository in a
// tmp dir, served over plain HTTP (dumb protocol) on 127.0.0.1. The build VM
// reaches it as host.microsandbox.internal with a host rule on its port.
package repo

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Repo is one fake repository.
type Repo struct {
	dir  string // tmp dir: work/ and dots.git/
	Port int
	srv  *http.Server
}

// New makes the repository with an initial commit of files and serves it.
func New(tmp string, files map[string]string) (*Repo, error) {
	r := &Repo{dir: tmp}
	work := filepath.Join(tmp, "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		return nil, err
	}
	if err := r.git(tmp, "init", "-q", "--bare", "-b", "main", "dots.git"); err != nil {
		return nil, err
	}
	if err := r.git(work, "init", "-q", "-b", "main"); err != nil {
		return nil, err
	}
	if err := r.git(work, "remote", "add", "origin", filepath.Join(tmp, "dots.git")); err != nil {
		return nil, err
	}
	if _, err := r.Commit("initial", files); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	r.Port = ln.Addr().(*net.TCPAddr).Port
	r.srv = &http.Server{Handler: http.FileServer(http.Dir(tmp)), ReadHeaderTimeout: 10 * time.Second, ErrorLog: log.New(io.Discard, "", 0)}
	go r.srv.Serve(ln) //nolint:errcheck // stopped by Close
	return r, nil
}

// URL is the clone URL as the build VM sees it.
func (r *Repo) URL() string {
	return fmt.Sprintf("http://host.microsandbox.internal:%d/dots.git", r.Port)
}

// Commit writes files, commits, pushes to the bare repository and returns
// the commit id.
func (r *Repo) Commit(msg string, files map[string]string) (string, error) {
	work := filepath.Join(r.dir, "work")
	for name, content := range files {
		p := filepath.Join(work, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return "", err
		}
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-q", "-m", msg}, {"push", "-q", "origin", "main"}} {
		if err := r.git(work, args...); err != nil {
			return "", err
		}
	}
	if err := r.git(filepath.Join(r.dir, "dots.git"), "update-server-info"); err != nil {
		return "", err
	}
	out, err := exec.Command("git", "-C", work, "rev-parse", "HEAD").Output()
	return strings.TrimSpace(string(out)), err
}

// git runs git with no user or system config (no signing, no hooks).
func (r *Repo) git(dir string, args ...string) error {
	full := append([]string{"-c", "user.name=lb-test", "-c", "user.email=lb-test@invalid", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, out)
	}
	return nil
}

// Close stops the server.
func (r *Repo) Close() {
	if r.srv != nil {
		r.srv.Close()
	}
}
