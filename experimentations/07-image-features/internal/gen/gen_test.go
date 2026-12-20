package gen

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"la-boiste/experimentations/imagefeatures/internal/spec"
)

func TestGenerate(t *testing.T) {
	img, err := spec.Parse(`image: managed: {repo: "http://h/dots.git", override: {tools: jq: "1.6", packages: tree: "latest", env: A: "b"}, build: secrets: T: from: env: "X"}`)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Generate(img.Managed, ".")
	if err != nil {
		t.Fatal(err)
	}
	df, lb := string(c["Dockerfile"]), string(c["lb.toml"])
	for _, w := range []string{"ADD --chown=agent:agent http://h/dots.git#main", "--mount=type=secret,id=T,env=T", "COPY --chown=agent:agent lb.toml"} {
		if !strings.Contains(df, w) {
			t.Errorf("Dockerfile lacks %q:\n%s", w, df)
		}
	}
	for _, w := range []string{"[tools]\n\"jq\" = \"1.6\"", "\"apk:tree\" = \"latest\"", "[env]\n\"A\" = \"b\""} {
		if !strings.Contains(lb, w) {
			t.Errorf("lb.toml lacks %q:\n%s", w, lb)
		}
	}
	if _, err := spec.Parse(`image: managed: {repo: "u", tools: jq: "1"}`); err == nil {
		t.Error("spec next to repo accepted")
	}
}

func TestHarness(t *testing.T) {
	img, err := spec.Parse(`image: managed: harness: {claude: "1.0.0", goose: "latest"}`)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Generate(img.Managed, ".")
	if err != nil {
		t.Fatal(err)
	}
	df := string(c["Dockerfile"])
	t.Log(df)
	for _, w := range []string{"@anthropic-ai/claude-code@1.0.0", "releases/latest/download/goose-"} {
		if !strings.Contains(df, w) {
			t.Errorf("Dockerfile lacks %q", w)
		}
	}
	if strings.Contains(string(c["lb.toml"]), "claude") {
		t.Error("harness written to mise config")
	}
	if _, err := spec.Parse(`image: managed: harness: cursor: "latest"`); err == nil {
		t.Error("harness outside the catalog accepted")
	}
}

// TestWrapper runs the podman wrapper with a fake real binary that prints
// its arguments: each build command gets --http-proxy=false, others do not.
func TestWrapper(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "podman"), []byte("#!/bin/sh\necho \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	w := strings.Replace(fmt.Sprintf(wrapper, "podman"), "real=/usr/bin/", "real="+dir+"/", 1)
	cases := map[string]string{
		"build -t x .":             "build --http-proxy=false -t x .",
		"bud .":                    "bud --http-proxy=false .",
		"build-using-dockerfile .": "build-using-dockerfile --http-proxy=false .",
		"image build .":            "image build --http-proxy=false .",
		"buildx build .":           "buildx build --http-proxy=false .",
		"run --rm alpine env":      "run --rm alpine env",
		"image ls":                 "image ls",
	}
	for in, want := range cases {
		out, err := exec.Command("sh", append([]string{"-c", w, "podman"}, strings.Fields(in)...)...).Output()
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if got := strings.TrimSpace(string(out)); got != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
}
