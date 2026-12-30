package helpers

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func tarOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for n, c := range files {
		w.WriteHeader(&tar.Header{Name: n, Size: int64(len(c)), Mode: 0o644, Typeflag: tar.TypeReg})
		w.Write([]byte(c))
	}
	w.Close()
	return b.Bytes()
}

func gz(b []byte) []byte {
	var o bytes.Buffer
	w := gzip.NewWriter(&o)
	w.Write(b)
	w.Close()
	return o.Bytes()
}

func write(t *testing.T, files map[string]string) string {
	p := filepath.Join(t.TempDir(), "a.tar")
	if err := os.WriteFile(p, tarOf(t, files), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func digest(b []byte) string { s := sha256.Sum256(b); return "sha256:" + hex.EncodeToString(s[:]) }

func TestOCIArchiveWhiteoutAndOrder(t *testing.T) {
	l1 := gz(tarOf(t, map[string]string{"./etc/a": "old", "gone": "x"}))
	l2 := gz(tarOf(t, map[string]string{"./etc/a": "new", ".wh.gone": ""}))
	cfg := []byte(`{"config":{"Cmd":["cat","/etc/a"]}}`)
	man := []byte(`{"config":{"digest":"` + digest(cfg) + `"},"layers":[{"digest":"` + digest(l1) + `"},{"digest":"` + digest(l2) + `"}]}`)
	idx := []byte(`{"manifests":[{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"` + digest(man) + `"}]}`)
	blob := func(b []byte) string { return "blobs/sha256/" + digest(b)[7:] }
	img, err := ReadArchive(write(t, map[string]string{
		"index.json": string(idx), blob(man): string(man), blob(cfg): string(cfg), blob(l1): string(l1), blob(l2): string(l2),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if img.Format != "oci" || len(img.Layers) != 2 || !slices.Equal(img.Config.Cmd, []string{"cat", "/etc/a"}) {
		t.Fatalf("image: %+v", img)
	}
	if n, d, ok := img.Find("/etc/a"); !ok || n != 1 || string(d) != "new" {
		t.Errorf("etc/a: %d %q %v", n, d, ok)
	}
	if _, _, ok := img.Find("gone"); ok {
		t.Error("whiteout ignored")
	}
}

func TestDockerArchive(t *testing.T) {
	l := tarOf(t, map[string]string{"hello.txt": "hi"})
	img, err := ReadArchive(write(t, map[string]string{
		"manifest.json": `[{"Config":"c.json","Layers":["l/layer.tar"]}]`,
		"c.json":        `{"config":{"Env":["A=1"]}}`,
		"l/layer.tar":   string(l),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if _, d, ok := img.Find("/hello.txt"); !ok || string(d) != "hi" || img.Format != "docker" || img.Config.Env[0] != "A=1" {
		t.Fatalf("%+v %q %v", img, d, ok)
	}
	if len(img.DiffIDs()) != 1 {
		t.Error("DiffIDs")
	}
}

func TestUnknownArchive(t *testing.T) {
	if _, err := ReadArchive(write(t, map[string]string{"x": "y"})); err == nil {
		t.Fatal("want error")
	}
}
