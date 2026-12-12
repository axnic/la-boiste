package registry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildKitConfigMirrorsOnlyPrefixedHosts(t *testing.T) {
	cfg := Config{Registries: []Registry{
		{Host: "eu.gcr.io", Prefixes: []string{"project"}},
		{Host: "ghcr.io"},
		{Host: "docker.io", Prefixes: []string{"library"}},
	}}

	got := string(BuildKitConfig(cfg))
	for _, want := range []string{
		`[registry."docker.io"]` + "\n  mirrors = [\"registry:5000/docker.io\"]",
		`[registry."eu.gcr.io"]` + "\n  mirrors = [\"registry:5000/eu.gcr.io\"]",
		`[registry."registry:5000"]` + "\n  http = true",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("config lacks %q:\n%s", want, got)
		}
	}

	if strings.Contains(got, "ghcr.io") {
		t.Errorf("a host without prefix is mirrored:\n%s", got)
	}

	if strings.Index(got, "docker.io") > strings.Index(got, "eu.gcr.io") {
		t.Errorf("hosts are not sorted:\n%s", got)
	}
}

func TestBuildKitConfigWithoutRegistriesOnlyHTTP(t *testing.T) {
	got := string(BuildKitConfig(Config{}))
	if strings.Contains(got, "mirrors") || !strings.Contains(got, `[registry."registry:5000"]`) {
		t.Errorf("empty config = %q", got)
	}
}

func TestWriteBuildKitFileReplacesAtomically(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "buildkit")

	if err := WriteBuildKitFile(dir, Config{}); err != nil {
		t.Fatal(err)
	}

	cfg := Config{Registries: []Registry{{Host: "eu.gcr.io", Prefixes: []string{"project"}}}}
	if err := WriteBuildKitFile(dir, cfg); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(dir, "buildkitd.toml"))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(raw), "registry:5000/eu.gcr.io") {
		t.Errorf("file not rewritten: %s", raw)
	}

	info, err := os.Stat(filepath.Join(dir, "buildkitd.toml"))
	if err != nil {
		t.Fatal(err)
	}

	if info.Mode().Perm() != 0o644 {
		t.Errorf("mode = %v, want 0644", info.Mode().Perm())
	}
}
