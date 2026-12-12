//go:build integration

package registry

import (
	"github.com/axnic/boiste/internal/i18n"
	"os/exec"
	"path/filepath"
	"testing"
)

// The zot config written by WriteZotFiles is accepted by the pinned zot image. Needs Docker and the image pulled.
func TestZotVerifyPinnedImage(t *testing.T) {
	const image = "ghcr.io/project-zot/zot:v2.1.23"
	if err := exec.Command("docker", "image", "inspect", image).Run(); err != nil {
		t.Skipf("image %s absente (docker pull)", image)
	}

	dir := t.TempDir()

	cfg := Config{Registries: []Registry{
		{Host: "europe-west9-docker.pkg.dev", Prefixes: []string{"proj-a/charts"}, Creds: "gcr"},
		{Host: "ghcr.io", Prefixes: []string{"acme"}},
	}}
	if err := WriteZotFiles(i18n.Default(), dir, cfg, "http"); err != nil {
		t.Fatal(err)
	}
	// No --entrypoint: the image's entrypoint is its binary for the host architecture (zot-linux-amd64 or zot-linux-arm64).
	out, err := exec.Command("docker", "run", "--rm", "-v", dir+":/etc/zot:ro", image, "verify", filepath.Join("/etc/zot", "config.json")).CombinedOutput()
	if err != nil {
		t.Fatalf("zot verify: %v\n%s", err, out)
	}
}
