package main

import (
	"archive/tar"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestTarContext(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM alpine\n"), 0o644)
	os.Mkdir(filepath.Join(dir, "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "sub", "a"), []byte("x"), 0o644)
	p, err := tarContext(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(p)
	f, _ := os.Open(p)
	defer f.Close()
	got := map[string]bool{}
	for tr := tar.NewReader(f); ; {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		got[h.Name] = true
	}
	for _, n := range []string{"Dockerfile", "sub", "sub/a"} {
		if !got[n] {
			t.Errorf("%s missing from %v", n, got)
		}
	}
}

func TestImageIDAndTail(t *testing.T) {
	if got := imageID("noise\nIMAGE_ID=sha256:abc\n"); got != "sha256:abc" {
		t.Errorf("imageID = %q", got)
	}
	if got := tail("abcdef", 3); got != "def" {
		t.Errorf("tail = %q", got)
	}
}
