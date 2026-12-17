package builder

import (
	"os"
	"path/filepath"
	"testing"
)

func ctx(t *testing.T, dockerfile string) string {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "Dockerfile"), []byte(dockerfile), 0o644)
	os.WriteFile(filepath.Join(d, "hello.txt"), []byte("hi\n"), 0o644)
	return d
}

func TestUseCurrent(t *testing.T) {
	f := NewFake()
	Use(f)
	if Current() != Builder(f) {
		t.Fatal("Current must return what Use set")
	}
}

func TestFakeCacheAndNetwork(t *testing.T) {
	f := NewFake()
	d := ctx(t, "FROM alpine\nRUN apk add --no-cache curl\nCOPY hello.txt /hello.txt\n")
	r1, err := f.Build(nil, Request{ContextDir: d, Tag: "x"})
	if err != nil || r1.CachedSteps != 0 {
		t.Fatalf("first build: %+v %v", r1, err)
	}
	r2, _ := f.Build(nil, Request{ContextDir: d, Tag: "x"})
	if r2.CachedSteps != 3 || r2.Duration >= r1.Duration || r2.Digest != r1.Digest {
		t.Fatalf("second build: %+v", r2)
	}
	if _, err := f.Build(nil, Request{ContextDir: d, Tag: "x", AllowHosts: []string{"a.b"}}); err == nil {
		t.Fatal("apk must be blocked when the CDN is not allowed")
	}
}
