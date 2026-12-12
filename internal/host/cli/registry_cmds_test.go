package cli

import (
	"bytes"
	"errors"
	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/store"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/axnic/boiste/internal/ui"

	"github.com/alecthomas/kong"
)

// regTestApp returns an App whose paths all sit under a fresh temp dir, the output it prints, and that dir. vars and
// host are the environment (the host with nil and mac.local); stdin is what the command reads on its input.
func regTestApp(t *testing.T, vars map[string]string, host string, stdin io.Reader) (*clirun.App, *bytes.Buffer, string) {
	t.Helper()

	env, out, _ := fakeEnv(vars, host)
	env.Stdin = stdin
	dir := t.TempDir()
	p := store.Paths{
		Root:        filepath.Join(dir, "repo"),
		RegConfig:   filepath.Join(dir, "config", "config.json"),
		ZotDir:      filepath.Join(dir, "config", "zot"),
		BuildKitDir: filepath.Join(dir, "config", "buildkit"),
		CredsDir:    filepath.Join(dir, "config", "creds"),
		Share:       filepath.Join(dir, "state", "share"),
	}

	return &clirun.App{UI: ui.New(out), Paths: p, Env: env}, out, dir
}

// snapshotDir maps every file under dir to its content, so that a test can tell what a command wrote.
func snapshotDir(t *testing.T, dir string) map[string]string {
	t.Helper()

	got := map[string]string{}

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		b, err := os.ReadFile(path)
		got[path] = string(b)

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return got
}

func readFileT(t *testing.T, path string) string {
	t.Helper()

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

// TestRegistryAddListRemove: add writes config.json (0600) and zot's files, list shows the prefix with its module,
// a second add changes nothing, remove takes the prefix out again.
func TestRegistryAddListRemove(t *testing.T) {
	app, out, _ := regTestApp(t, nil, "mac.local", nil)

	const spec = "europe-west9-docker.pkg.dev/projet/depot"

	if err := (&RegistryAdd{Spec: spec}).Run(app); err != nil {
		t.Fatalf("add: %v", err)
	}

	fi, err := os.Stat(app.Paths.RegConfig)
	if err != nil {
		t.Fatal(err)
	}

	if fi.Mode().Perm() != 0o600 {
		t.Errorf("config.json mode %v, want 0600", fi.Mode().Perm())
	}

	cfg := readFileT(t, app.Paths.RegConfig)
	if !strings.Contains(cfg, `"creds": "gcr"`) {
		t.Errorf("a GCR host must get the gcr module:\n%s", cfg)
	}

	if zot := readFileT(t, filepath.Join(app.Paths.ZotDir, "config.json")); !strings.Contains(zot, "europe-west9-docker.pkg.dev/projet/depot") {
		t.Errorf("zot config lacks the prefix:\n%s", zot)
	}

	out.Reset()

	if err := (&RegistryList{}).Run(app); err != nil {
		t.Fatalf("list: %v", err)
	}

	if !strings.Contains(out.String(), spec) || !strings.Contains(out.String(), "token gcr") {
		t.Errorf("list = %q, want the prefix with token gcr", out)
	}

	out.Reset()

	if err := (&RegistryAdd{Spec: spec}).Run(app); err != nil {
		t.Fatalf("second add: %v", err)
	}

	if got := readFileT(t, app.Paths.RegConfig); got != cfg {
		t.Error("a second add changed config.json")
	}

	if !strings.Contains(out.String(), "déjà") {
		t.Errorf("second add said %q, want déjà présent", out)
	}

	if err := (&RegistryRemove{Spec: spec}).Run(app); err != nil {
		t.Fatalf("remove: %v", err)
	}

	if zot := readFileT(t, filepath.Join(app.Paths.ZotDir, "config.json")); strings.Contains(zot, "europe-west9") {
		t.Errorf("zot still serves the removed prefix:\n%s", zot)
	}

	out.Reset()

	if err := (&RegistryRemove{Spec: spec}).Run(app); err != nil {
		t.Fatalf("remove absent: %v", err)
	}

	if !strings.Contains(out.String(), "absent") {
		t.Errorf("removing an absent prefix said %q", out)
	}
}

// TestRegistryAddStaticHost: --creds static declares the host as a static target, and its PAT is read on stdin.
func TestRegistryAddStaticHost(t *testing.T) {
	app, _, _ := regTestApp(t, nil, "mac.local", strings.NewReader(staticSecret))
	if err := (&RegistryAdd{Spec: "ghcr.io/org", Creds: "static"}).Run(app); err != nil {
		t.Fatalf("add: %v", err)
	}

	cfg := readFileT(t, app.Paths.RegConfig)
	for _, want := range []string{`"creds": "static"`, `"ghcr.io": {}`} {
		if !strings.Contains(cfg, want) {
			t.Errorf("config.json lacks %s:\n%s", want, cfg)
		}
	}
}

// TestRegistryAddRefusesBadSpecs: a glob, a missing prefix, the gh module (none yet) and gcr on an anonymous host
// are refused, and nothing is written.
func TestRegistryAddRefusesBadSpecs(t *testing.T) {
	app, _, dir := regTestApp(t, nil, "mac.local", nil)

	cases := []struct {
		name string
		cmd  *RegistryAdd
	}{
		{"glob", &RegistryAdd{Spec: "gcr.io/*"}},
		{"no prefix", &RegistryAdd{Spec: "gcr.io"}},
		{"gh on another host", &RegistryAdd{Spec: "example.org/x", Creds: "gh"}},
		{"gcr on an anonymous host", &RegistryAdd{Spec: "example.org/x", Creds: "gcr"}},
	}
	for _, c := range cases {
		var ex ui.ExitError
		if err := c.cmd.Run(app); !errors.As(err, &ex) || ex.Code != 1 {
			t.Errorf("%s: err = %v, want exit 1", c.name, err)
		}
	}

	if len(snapshotDir(t, dir)) != 0 {
		t.Error("a refused add wrote files")
	}
}

// TestCommandsParseAsDeclared: the Kong tags give the expected arguments and flags, and no flag can carry a token.
func TestCommandsParseAsDeclared(t *testing.T) {
	type root struct {
		Registry Registry `cmd:""`
	}

	parse := func(args ...string) (*root, error) {
		var r root

		p, err := kong.New(&r, kong.Name("boiste"), kong.Exit(func(int) {}))
		if err != nil {
			t.Fatal(err)
		}

		_, err = p.Parse(args)

		return &r, err
	}

	r, err := parse("registry", "add", "ghcr.io/org", "--creds", "static")
	if err != nil || r.Registry.Add.Spec != "ghcr.io/org" || r.Registry.Add.Creds != "static" {
		t.Errorf("registry add: %+v, %v", r, err)
	}

	r, err = parse("registry", "refresh", "ghcr.io")
	if err != nil || r.Registry.Refresh.Prefix != "ghcr.io" {
		t.Errorf("registry refresh: %+v, %v", r, err)
	}

	for _, args := range [][]string{{"registry", "list"}, {"registry", "remove", "ghcr.io/org"}, {"registry", "refresh"}, {"registry", "status"}} {
		if _, err := parse(args...); err != nil {
			t.Errorf("%q: %v", args, err)
		}
	}
	// The token comes on stdin only: no flag carries it.
	for _, args := range [][]string{{"registry", "add", "ghcr.io/org", "--creds", "static", "--token", "x"}, {"registry", "add", "ghcr.io/org", "--stdin"}} {
		if _, err := parse(args...); err == nil {
			t.Errorf("%q parsed: a token flag exists", args)
		}
	}
}
