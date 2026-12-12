//go:build integration

package stack

import (
	"archive/tar"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// rootExcluded are the top-level entries of the repo that the root .dockerignore must drop: local
// state, VCS and build output. Nested paths with the same names (such as .claude under images/) are kept.
var rootExcluded = []string{".gateway", "dist", ".git", ".claude", ".egm-review", ".remember", ".scratch", ".superpowers"}

// TestDockerignoreExcludesSecrets builds a scratch image whose only layer copies the repo root, so the root
// .dockerignore applies, and checks the names of the copied entries. The output is a tar file: no image is
// tagged, pushed or run, and only entry names are read, never file contents.
func TestDockerignoreExcludesSecrets(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("repo root %s: %v", root, err)
	}

	dir := t.TempDir()

	dockerfile := filepath.Join(dir, "Dockerfile")
	if err := os.WriteFile(dockerfile, []byte("FROM scratch\nCOPY . /ctx\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(dir, "ctx.tar")

	build := exec.Command("docker", "buildx", "build", "--output", "type=tar,dest="+out, "-f", dockerfile, root)
	if msg, err := build.CombinedOutput(); err != nil {
		t.Fatalf("docker buildx build: %v\n%s", err, msg)
	}

	names := contextEntries(t, out)

	var excluded []string

	for _, p := range names {
		if isExcluded(p) {
			excluded = append(excluded, p)
		}
	}

	if len(excluded) > 0 {
		t.Errorf("%d excluded entries in the context, first ones: %v", len(excluded), excluded[:min(len(excluded), 10)])
	}

	// The agent-sandbox image builds its binary from cmd/, internal/ and pkg/ (images/agent-sandbox/Dockerfile): the Go tree must reach it.
	want := []string{"go.mod", "cmd", "internal", "pkg", "images/agent-sandbox/fs"}

	for _, w := range want {
		if !slices.ContainsFunc(names, func(p string) bool { return p == w || strings.HasPrefix(p, w+"/") }) {
			t.Errorf("context lacks %s", w)
		}
	}
}

// isExcluded reports whether the context entry p (slash-separated, relative to the repo root) must be absent:
// a top-level excluded directory, any node_modules, or any env file other than .env.example.
func isExcluded(p string) bool {
	parts := strings.Split(p, "/")
	if slices.Contains(rootExcluded, parts[0]) {
		return true
	}

	for _, part := range parts {
		if part == "node_modules" || (strings.HasPrefix(part, ".env") && part != ".env.example") {
			return true
		}
	}

	return false
}

// contextEntries lists the paths copied under /ctx in the exported tar, relative to the repo root.
func contextEntries(t *testing.T, tarPath string) []string {
	t.Helper()

	f, err := os.Open(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var names []string

	r := tar.NewReader(f)
	for {
		hdr, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			t.Fatal(err)
		}

		name := strings.TrimPrefix(strings.TrimSuffix(hdr.Name, "/"), "ctx/")
		if name == "" || name == "ctx" {
			continue
		}

		names = append(names, name)
	}

	if len(names) == 0 {
		t.Fatal("exported context is empty")
	}

	return names
}
