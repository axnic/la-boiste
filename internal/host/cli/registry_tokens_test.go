package cli

import (
	"errors"
	"github.com/axnic/la-boiste/internal/clirun"
	"github.com/axnic/la-boiste/internal/registry"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/axnic/la-boiste/internal/ui"
)

const (
	gcrSecret    = "not-a-real-gcr-credential"
	staticSecret = "ghp_SECRET-STATIC"
)

// fakeCredsModules replaces the modules of the app for the length of a test: gcr is the given fake, static is the real
// module on the temp creds dir, and there is no gh. The real gcloud never runs.
func fakeCredsModules(t *testing.T, gcr registry.Module) {
	t.Helper()

	old := tokenModules

	t.Cleanup(func() { tokenModules = old })

	tokenModules = func(app *clirun.App) map[string]registry.Module {
		return map[string]registry.Module{"gcr": gcr, "static": registry.Static(app.Paths.CredsDir)}
	}
}

// gcrOK is a gcloud that answers gcrSecret.
func gcrOK(string) (registry.Entry, error) {
	return registry.Entry{Username: "oauth2accesstoken", Password: gcrSecret}, nil
}

// TestRegistryAddStaticStoresPAT: add --creds static takes the token on stdin, stores it 0600 outside the repo, gives it to
// zot, and prints no token.
func TestRegistryAddStaticStoresPAT(t *testing.T) {
	fakeCredsModules(t, gcrOK)

	app, out, _ := regTestApp(t, nil, "mac.local", strings.NewReader(staticSecret+"\n"))
	if err := (&RegistryAdd{Spec: "ghcr.io/org", Creds: "static"}).Run(app); err != nil {
		t.Fatalf("add: %v", err)
	}

	fi, err := os.Stat(filepath.Join(app.Paths.CredsDir, "ghcr.io"))
	if err != nil {
		t.Fatalf("token file: %v", err)
	}

	if fi.Mode().Perm() != 0o600 {
		t.Errorf("token file mode %v, want 0600", fi.Mode().Perm())
	}

	if got := readFileT(t, filepath.Join(app.Paths.ZotDir, "credentials.json")); !strings.Contains(got, staticSecret) {
		t.Errorf("zot does not get the token:\n%s", got)
	}

	if strings.Contains(out.String(), staticSecret) {
		t.Errorf("add printed the token:\n%s", out)
	}

	if !strings.Contains(out.String(), "Registre ajouté, token enregistré.") {
		t.Errorf("add did not end with its summary:\n%s", out)
	}
}

// TestRegistryAddPATRefusals: a terminal as input and an empty token are refused before anything is written.
func TestRegistryAddPATRefusals(t *testing.T) {
	fakeCredsModules(t, gcrOK)

	app, out, dir := regTestApp(t, nil, "mac.local", nil)
	before := snapshotDir(t, dir)

	devNull, err := os.Open(os.DevNull) // a character device, as a terminal is
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { devNull.Close() })

	cases := []struct {
		name  string
		stdin io.Reader
		want  string
	}{
		{"terminal input", devNull, "pas dans un terminal"},
		{"empty token", strings.NewReader(" \n"), "token vide"},
	}
	for _, c := range cases {
		out.Reset()

		app.Env.Stdin = c.stdin

		var ex ui.ExitError
		if err := (&RegistryAdd{Spec: "ghcr.io/org", Creds: "static"}).Run(app); !errors.As(err, &ex) || ex.Code != 1 {
			t.Errorf("%s: err = %v, want exit 1", c.name, err)
		}

		if !strings.Contains(out.String(), c.want) {
			t.Errorf("%s: output lacks %q:\n%s", c.name, c.want, out)
		}
	}

	if !reflect.DeepEqual(before, snapshotDir(t, dir)) {
		t.Error("a refused add wrote files")
	}
}

// TestCredsRefreshWritesAndKeepsOldTokenOnFailure: refresh writes the gcr token for zot; when gcloud loses its session,
// the old token stays, the reason is reported and the command fails.
func TestCredsRefreshWritesAndKeepsOldTokenOnFailure(t *testing.T) {
	var gcrErr error

	fakeCredsModules(t, func(host string) (registry.Entry, error) {
		if gcrErr != nil {
			return registry.Entry{}, gcrErr
		}

		return gcrOK(host)
	})

	app, out, _ := regTestApp(t, nil, "mac.local", nil)
	if err := (&RegistryAdd{Spec: "europe-west9-docker.pkg.dev/projet/depot"}).Run(app); err != nil {
		t.Fatalf("add: %v", err)
	}

	if err := (&RegistryRefresh{}).Run(app); err != nil {
		t.Fatalf("refresh: %v", err)
	}

	credsFile := filepath.Join(app.Paths.ZotDir, "credentials.json")
	if got := readFileT(t, credsFile); !strings.Contains(got, gcrSecret) {
		t.Errorf("refresh did not write the gcr token:\n%s", got)
	}

	if strings.Contains(out.String(), gcrSecret) {
		t.Errorf("refresh printed the token:\n%s", out)
	}

	if !strings.Contains(out.String(), "✓  Token de europe-west9-docker.pkg.dev : écrit\n") {
		t.Errorf("a written token has no line:\n%s", out)
	}

	gcrErr = errors.New("gcloud auth login sur l'hôte")

	out.Reset()

	var ex ui.ExitError
	if err := (&RegistryRefresh{}).Run(app); !errors.As(err, &ex) || ex.Code != 1 {
		t.Errorf("a failed refresh: err = %v, want exit 1", err)
	}
	// a failed host that kept its token: ▲ then ✗ with the module, then the summary
	kept := "▲  Token de europe-west9-docker.pkg.dev : token précédent gardé\n" +
		"✗  Token de europe-west9-docker.pkg.dev (gcr) : gcloud auth login sur l'hôte\n"
	if !strings.Contains(out.String(), kept) || !strings.Contains(out.String(), "sans token rafraîchi") {
		t.Errorf("the failure is not in the output :\n%s", out)
	}

	if got := readFileT(t, credsFile); !strings.Contains(got, gcrSecret) {
		t.Errorf("the old token was lost:\n%s", got)
	}

}

// TestRegistryRefreshScopeAndRefusals: refresh of one host asks only that host; an undeclared host is refused, and nothing
// is written for it.
func TestRegistryRefreshScopeAndRefusals(t *testing.T) {
	gcrCalled := false

	fakeCredsModules(t, func(host string) (registry.Entry, error) {
		gcrCalled = true
		return gcrOK(host)
	})

	app, _, dir := regTestApp(t, nil, "mac.local", nil)
	if err := (&RegistryAdd{Spec: "europe-west9-docker.pkg.dev/projet/depot"}).Run(app); err != nil {
		t.Fatalf("add: %v", err)
	}

	before := snapshotDir(t, dir)

	var ex ui.ExitError
	if err := (&RegistryRefresh{Prefix: "ghcr.io/org"}).Run(app); !errors.As(err, &ex) || ex.Code != 1 {
		t.Errorf("refresh of an undeclared host: err = %v, want exit 1", err)
	}

	if gcrCalled || !reflect.DeepEqual(before, snapshotDir(t, dir)) {
		t.Error("a refused refresh asked a module or wrote files")
	}

	if err := (&RegistryRefresh{Prefix: "europe-west9-docker.pkg.dev/projet"}).Run(app); err != nil {
		t.Fatalf("refresh of the gcr host: %v", err)
	}

	if !gcrCalled {
		t.Error("refresh of the gcr host did not ask the gcr module")
	}
}

// TestCredsStatusNeverPrintsToken: status shows each host with its module and state, and never a token.
func TestCredsStatusNeverPrintsToken(t *testing.T) {
	fakeCredsModules(t, gcrOK)

	app, out, _ := regTestApp(t, nil, "mac.local", strings.NewReader(staticSecret))
	if err := (&RegistryAdd{Spec: "ghcr.io/org", Creds: "static"}).Run(app); err != nil {
		t.Fatalf("add: %v", err)
	}

	if err := (&RegistryAdd{Spec: "europe-west9-docker.pkg.dev/projet/depot"}).Run(app); err != nil {
		t.Fatalf("add gcr: %v", err)
	}

	out.Reset()

	if err := (&RegistryStatus{}).Run(app); err != nil {
		t.Fatalf("status: %v", err)
	}

	o := out.String()
	if strings.Contains(o, staticSecret) || strings.Contains(o, gcrSecret) {
		t.Errorf("status printed a token:\n%s", o)
	}

	for _, want := range []string{"ghcr.io", "[static] token obtenu", "europe-west9-docker.pkg.dev", "[gcr] token obtenu", "2 hôte(s) avec token."} {
		if !strings.Contains(o, want) {
			t.Errorf("status lacks %q:\n%s", want, o)
		}
	}
}

// TestCredsStatusWithoutHosts: with no registry, status says that everything is read anonymously.
func TestCredsStatusWithoutHosts(t *testing.T) {
	fakeCredsModules(t, gcrOK)

	app, out, _ := regTestApp(t, nil, "mac.local", nil)
	if err := (&RegistryStatus{}).Run(app); err != nil {
		t.Fatalf("status: %v", err)
	}

	if !strings.Contains(out.String(), "Aucun hôte") || !strings.Contains(out.String(), "0 hôte(s) avec token.") {
		t.Errorf("status = %q", out)
	}
}

// TestRegistryAddSecondPrefixReusesToken: a second prefix of a static host reads nothing on stdin, the stored token stays,
// and the config holds both prefixes.
func TestRegistryAddSecondPrefixReusesToken(t *testing.T) {
	fakeCredsModules(t, gcrOK)

	app, _, _ := regTestApp(t, nil, "mac.local", strings.NewReader(staticSecret))
	if err := (&RegistryAdd{Spec: "ghcr.io/org", Creds: "static"}).Run(app); err != nil {
		t.Fatalf("first add: %v", err)
	}

	devNull, err := os.Open(os.DevNull) // a terminal as input: it must not be read
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { devNull.Close() })
	app.Env.Stdin = devNull

	if err := (&RegistryAdd{Spec: "ghcr.io/autre", Creds: "static"}).Run(app); err != nil {
		t.Fatalf("second prefix: %v", err)
	}

	if got := readFileT(t, filepath.Join(app.Paths.CredsDir, "ghcr.io")); got != staticSecret+"\n" {
		t.Errorf("the stored token changed: %q", got)
	}

	cfg := readFileT(t, app.Paths.RegConfig)
	for _, want := range []string{"org", "autre"} {
		if !strings.Contains(cfg, want) {
			t.Errorf("config lacks prefix %s:\n%s", want, cfg)
		}
	}
}

// TestRegistryTokenReplaces: registry token stores a new token for a static host, refuses a terminal and an unknown host.
func TestRegistryTokenReplaces(t *testing.T) {
	fakeCredsModules(t, gcrOK)

	app, out, _ := regTestApp(t, nil, "mac.local", strings.NewReader(staticSecret))
	if err := (&RegistryAdd{Spec: "ghcr.io/org", Creds: "static"}).Run(app); err != nil {
		t.Fatalf("add: %v", err)
	}

	app.Env.Stdin = strings.NewReader("ghp_NEW_TOKEN\n")
	if err := (&RegistryToken{Host: "ghcr.io"}).Run(app); err != nil {
		t.Fatalf("token: %v", err)
	}

	if got := readFileT(t, filepath.Join(app.Paths.CredsDir, "ghcr.io")); got != "ghp_NEW_TOKEN\n" {
		t.Errorf("token file = %q, want the new token", got)
	}

	if strings.Contains(out.String(), "ghp_NEW_TOKEN") || strings.Contains(out.String(), staticSecret) {
		t.Errorf("a token was printed:\n%s", out)
	}

	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { devNull.Close() })
	app.Env.Stdin = devNull

	var ex ui.ExitError
	if err := (&RegistryToken{Host: "ghcr.io"}).Run(app); !errors.As(err, &ex) || ex.Code != 1 {
		t.Errorf("terminal input: err = %v, want exit 1", err)
	}

	app.Env.Stdin = strings.NewReader("x\n")
	if err := (&RegistryToken{Host: "example.org"}).Run(app); !errors.As(err, &ex) || ex.Code != 1 {
		t.Errorf("undeclared host: err = %v, want exit 1", err)
	}
}
