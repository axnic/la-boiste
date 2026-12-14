package store

import (
	"os"
	"path/filepath"
	"testing"
)

// repoWithCompose returns a repository root holding compose.yaml, and the binary path under dist/.
func repoWithCompose(t *testing.T) (root, exe string) {
	t.Helper()

	root = t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "compose.yaml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	return root, filepath.Join(root, "dist", "la-boiste")
}

// TestResolvePathsOverrides: the defaults and the environment overrides of the paths (paths.go).
func TestResolvePathsOverrides(t *testing.T) {
	root, exe := repoWithCompose(t)
	home := "/h"

	env, _, _ := fakeEnv(nil, "")

	p, err := ResolvePaths(env, home, exe)
	if err != nil {
		t.Fatal(err)
	}

	cfg := "/h/.config/boiste"
	state := "/h/.local/state/boiste"

	defaults := Paths{
		Root: root, ConfigDir: cfg, MCP: cfg + "/mcp.json", RegConfig: cfg + "/config.json",
		ZotDir: cfg + "/zot", BuildKitDir: cfg + "/buildkit", CredsDir: cfg + "/creds", State: state, Share: state + "/share",
		VMCPDir: state + "/vmcp", VMCPYaml: state + "/vmcp/vmcp.yaml",
		SupervisorLog: state + "/supervisor.log",
		SSHBlock:      "/h/.ssh/config.d/la-boiste",
		CACert:        state + "/run/pki/ca.crt", CAKey: state + "/run/pki/ca.key",
	}
	if p != defaults {
		t.Errorf("defaults:\n got %+v\nwant %+v", p, defaults)
	}

	env, _, _ = fakeEnv(map[string]string{
		"BOISTE_ROOT": "/elsewhere", "XDG_CONFIG_HOME": "/x/cfg", "XDG_STATE_HOME": "/x/state",
		"BOISTE_MCP_CONFIG": "/m.json", "BOISTE_CONFIG": "/c.json", "BOISTE_ZOT_DIR": "/z", "BOISTE_BUILDKIT_DIR": "/b",
		"BOISTE_CREDS_DIR": "/cr", "BOISTE_STATE": "/s",
	}, "")

	p, err = ResolvePaths(env, home, "/nowhere/boiste")
	if err != nil {
		t.Fatal(err)
	}

	if p.Root != "/elsewhere" || p.MCP != "/m.json" || p.RegConfig != "/c.json" || p.ZotDir != "/z" || p.BuildKitDir != "/b" || p.CredsDir != "/cr" {
		t.Errorf("explicit overrides not honoured: %+v", p)
	}

	if p.State != "/s" {
		t.Errorf("BOISTE_STATE must win over XDG_STATE_HOME: state %q", p.State)
	}

	if p.CACert != "/s/run/pki/ca.crt" || p.CAKey != "/s/run/pki/ca.key" {
		t.Errorf("the CA must follow the state, not the repository: %q %q", p.CACert, p.CAKey)
	}

	if p.ConfigDir != "/x/cfg/boiste" {
		t.Errorf("XDG_CONFIG_HOME not used: %q", p.ConfigDir)
	}

	env, _, _ = fakeEnv(nil, "")

	p, err = ResolvePaths(env, home, exe)
	if err != nil {
		t.Fatal(err)
	}

	if p.ConfigDir != "/h/.config/boiste" {
		t.Errorf("config dir without XDG_CONFIG_HOME: %q", p.ConfigDir)
	}

	env, _, _ = fakeEnv(nil, "")
	if _, err := ResolvePaths(env, home, filepath.Join(t.TempDir(), "la-boiste")); err == nil {
		t.Error("no compose.yaml above the binary and no BOISTE_ROOT: want an error")
	}
}

// TestVMCPPath: the vMCP config lives in vmcp/.
func TestVMCPPath(t *testing.T) {
	if got := VMCPYaml("/s"); got != "/s/vmcp/vmcp.yaml" {
		t.Errorf("vmcp: %q", got)
	}
}

// fakeEnv returns an Env reading the given variables: ResolvePaths only reads variables.
func fakeEnv(vars map[string]string, _ string) (Env, any, any) {
	return Env{Getenv: func(k string) string { return vars[k] }}, nil, nil
}

// TestResolvePathsThroughSymlink: the binary reached through a symlink outside the repository (the PATH link of
// install) still finds the repository of its target.
func TestResolvePathsThroughSymlink(t *testing.T) {
	root, exe := repoWithCompose(t)
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(exe, nil, 0o755); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(t.TempDir(), "la-boiste")
	if err := os.Symlink(exe, link); err != nil {
		t.Fatal(err)
	}

	env, _, _ := fakeEnv(nil, "")

	p, err := ResolvePaths(env, "/h", link)
	if err != nil {
		t.Fatal(err)
	}

	want, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}

	if p.Root != want {
		t.Fatalf("Root = %q, want %q", p.Root, want)
	}
}
