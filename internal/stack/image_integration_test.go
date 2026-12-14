//go:build integration

package stack

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"debug/elf"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The built agent-sandbox image. It is built by hand from the repo root:
//
//	docker build -f images/agent-sandbox/Dockerfile -t boiste-sandbox:test .
//
// The tests never build, tag or remove it, and fail when it is missing. They only run it (--rm) and save it.

const sandboxImage = "boiste-sandbox:test"

// envWord is a `.env` file name in a history line, not `.env.example`.
var envWord = regexp.MustCompile(`(^|[\s/])\.env(\s|$|/)`)

func requireImage(t *testing.T, image string) {
	t.Helper()

	if err := exec.Command("docker", "image", "inspect", image).Run(); err != nil {
		t.Fatalf("image %s not built: docker build -f images/agent-sandbox/Dockerfile -t %s . (%v)", image, image, err)
	}
}

func exitCode(err error) int {
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ee):
		return ee.ExitCode()
	}

	return -1
}

// TestSandboxImageHasBinary: the binary is in the image as an arm64 ELF, and it refuses on the wrong host.
func TestSandboxImageHasBinary(t *testing.T) {
	requireImage(t, sandboxImage)

	// --entrypoint: entrypoint.sh ignores its arguments and ends in sshd. BOISTE_INSIDE=1 with another
	// hostname is "unknown place": agent-sandbox commands refuse with exit 2. Without the variable, the binary
	// fails earlier (no compose.yaml above it, exit 1).
	refusal, err := exec.Command("docker", "run", "--rm", "--hostname", "x", "-e", "BOISTE_INSIDE=1",
		"--entrypoint", "la-boiste-agent", sandboxImage, "motd").CombinedOutput()
	if got := exitCode(err); got != 2 || !strings.Contains(string(refusal), "se lance sur") {
		t.Errorf("la-boiste-agent motd on hostname x: exit %d, want 2 with the wrong-place message: %s", got, refusal)
	}

	bin, err := exec.Command("docker", "run", "--rm", "--entrypoint", "cat", sandboxImage, "/usr/local/bin/la-boiste-agent").Output()
	if err != nil {
		t.Fatalf("docker run cat /usr/local/bin/la-boiste-agent: %v", err)
	}

	ef, err := elf.NewFile(bytes.NewReader(bin))
	if err != nil {
		t.Fatalf("/usr/local/bin/la-boiste-agent is not an ELF file: %v", err)
	}

	if ef.Machine != elf.EM_AARCH64 {
		t.Errorf("/usr/local/bin/la-boiste-agent machine = %v, want EM_AARCH64 (linux/arm64)", ef.Machine)
	}

	for _, p := range ef.Progs {
		if p.Type == elf.PT_INTERP {
			t.Error("/usr/local/bin/la-boiste-agent is dynamically linked: CGO_ENABLED=0 is expected")
		}
	}
}

// TestImageHasNoSecrets: no path of secrets/, .env or .git/ is in any layer, and the history
// does not mention them. Only names are read or printed, never file contents.
func TestImageHasNoSecrets(t *testing.T) {
	requireImage(t, sandboxImage)

	names, layers := imageEntries(t, sandboxImage)
	t.Logf("%d layers, %d entries", layers, len(names))

	var hits []string

	for _, n := range names {
		if kind := secretName(n); kind != "" {
			hits = append(hits, kind+" "+n)
		}
	}

	if len(hits) > 0 {
		t.Errorf("%d forbidden paths in the layers, first ones: %v", len(hits), hits[:min(len(hits), 10)])
	}

	history, err := exec.Command("docker", "history", "--no-trunc", "--format", "{{.CreatedBy}}", sandboxImage).Output()
	if err != nil {
		t.Fatalf("docker history: %v", err)
	}

	mentions := 0

	for line := range strings.SplitSeq(string(history), "\n") {
		if strings.Contains(line, "secrets/") || envWord.MatchString(line) {
			mentions++
		}
	}

	if mentions > 0 {
		t.Errorf("%d history lines mention secrets/ or .env", mentions)
	}
}

// secretName says which forbidden kind a path of the image is, or "" when it is none. Path components only.
func secretName(name string) string {
	for part := range strings.SplitSeq(strings.Trim(strings.TrimPrefix(name, "./"), "/"), "/") {
		switch {
		case part == "secrets":
			return "secrets/"
		case part == ".git":
			return ".git/"
		case part == ".env" || (strings.HasPrefix(part, ".env.") && part != ".env.example"):
			return ".env"
		}
	}

	return ""
}

// imageEntries returns the entry names of every layer of image, and the number of layers. The image is saved
// to a tar file (docker save, read-only); the layers are streamed, not extracted.
func imageEntries(t *testing.T, image string) (names []string, layers int) {
	t.Helper()

	file := filepath.Join(t.TempDir(), "image.tar")
	if out, err := exec.Command("docker", "save", image, "-o", file).CombinedOutput(); err != nil {
		t.Fatalf("docker save: %v: %s", err, out)
	}

	var manifest []struct{ Layers []string }

	walkTar(t, file, func(name string, r io.Reader) {
		if name == "manifest.json" {
			if err := json.NewDecoder(r).Decode(&manifest); err != nil {
				t.Fatalf("manifest.json: %v", err)
			}
		}
	})

	if len(manifest) != 1 {
		t.Fatalf("manifest.json lists %d images, want 1", len(manifest))
	}

	pending := make(map[string]bool, len(manifest[0].Layers))
	for _, l := range manifest[0].Layers {
		pending[l] = true
	}

	walkTar(t, file, func(name string, r io.Reader) {
		if pending[name] {
			delete(pending, name)
			names = append(names, layerEntries(t, name, r)...)
		}
	})

	if len(pending) > 0 {
		t.Fatalf("%d layers listed in manifest.json are missing from the archive", len(pending))
	}

	return names, len(manifest[0].Layers)
}

// walkTar calls fn with the name and content of each entry of the tar file at file.
func walkTar(t *testing.T, file string, fn func(name string, r io.Reader)) {
	t.Helper()

	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	tr := tar.NewReader(f)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return
		}

		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}

		fn(hdr.Name, tr)
	}
}

// layerEntries returns the entry names of one layer, which is a tar file, gzip-compressed or not.
func layerEntries(t *testing.T, name string, r io.Reader) []string {
	t.Helper()

	br := bufio.NewReader(r)

	var src io.Reader = br
	if magic, _ := br.Peek(2); bytes.Equal(magic, []byte{0x1f, 0x8b}) {
		gz, err := gzip.NewReader(br)
		if err != nil {
			t.Fatalf("layer %s: %v", name, err)
		}

		src = gz
	}

	tr := tar.NewReader(src)

	var names []string

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return names
		}

		if err != nil {
			t.Fatalf("layer %s: %v", name, err)
		}

		names = append(names, hdr.Name)
	}
}
