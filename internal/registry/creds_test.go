package registry

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/axnic/boiste/internal/i18n"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A token goes only to a host the owner declared with a module that accepts it, never
// to argv, the environment or a log. The gcloud here is a fake script in its own temp dir, never the real one.

const (
	gcrToken = "GCR-TOKEN-MARKER-0123"
	pat      = "GHP-PAT-MARKER-4567"
)

// testConfig has a gcr host, a static host and an anonymous host.
func testConfig() Config {
	return Config{
		Registries: []Registry{
			{Host: "europe-west1-docker.pkg.dev", Prefixes: []string{"my-project/helm"}, Creds: "gcr"},
			{Host: "ghcr.io", Prefixes: []string{"acme"}, Creds: "static"},
			{Host: "quay.io", Prefixes: []string{"acme-org"}},
		},
		StaticHosts: map[string]bool{"ghcr.io": true},
	}
}

// fixture: every file the package writes lives under root; the fake gcloud lives in another temp dir, so the
// token markers found under root are the ones the package wrote. While flag exists, the fake gcloud fails.
type fixture struct {
	root, bin, flag string
	d               Dirs
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	root, binDir := t.TempDir(), t.TempDir()
	f := fixture{root: root, flag: filepath.Join(binDir, "fails"), d: Dirs{
		Creds: filepath.Join(root, "creds"), Zot: filepath.Join(root, "zot"),
	}}
	f.bin = writeScript(t, binDir, "gcloud", `if [ -f '`+f.flag+`' ]; then echo "ERROR: Reauthentication failed" >&2; exit 1; fi
echo `+gcrToken)

	return f
}

func (f fixture) mods() map[string]Module {
	return map[string]Module{"gcr": GCR(i18n.Default(), f.bin), "static": Static(i18n.Default(), f.d.Creds)}
}

func writeScript(t *testing.T, dir, name, body string) string {
	t.Helper()

	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	return p
}

func assertMode(t *testing.T, path string, want fs.FileMode) {
	t.Helper()

	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if got := fi.Mode().Perm(); got != want {
		t.Errorf("%s: mode %o, want %o", path, got, want)
	}
}

func leaks(t *testing.T, root, secret string, allowed ...string) []string {
	t.Helper()

	var out []string

	err := filepath.WalkDir(root, func(p string, de fs.DirEntry, err error) error {
		if err != nil || de.IsDir() {
			return err
		}

		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}

		if bytes.Contains(b, []byte(secret)) && !slices.Contains(allowed, p) {
			out = append(out, p)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return out
}

func TestGCRTokenAndReason(t *testing.T) {
	dir := t.TempDir()

	e, err := GCR(i18n.Default(), writeScript(t, dir, "ok", "echo "+gcrToken))("europe-west1-docker.pkg.dev")
	if err != nil {
		t.Fatal(err)
	}

	if e != (Entry{Username: "oauth2accesstoken", Password: gcrToken}) {
		t.Errorf("entry = %+v", e)
	}

	for _, tc := range []struct{ name, body, reason string }{
		{"reauth", `echo "ERROR: Reauthentication failed" >&2; exit 1`, "gcloud auth login sur l'hôte"},
		{"first line of stderr", `echo "ERROR: boom" >&2; echo more >&2; exit 2`, "ERROR: boom"},
		{"exit 0 without a token", `exit 0`, "gcloud auth print-access-token a échoué"},
	} {
		_, err := GCR(i18n.Default(), writeScript(t, dir, tc.name, tc.body))("h")
		if err == nil || err.Error() != tc.reason {
			t.Errorf("%s: err = %v, want %q", tc.name, err, tc.reason)
		}
	}

	if _, err := GCR(i18n.Default(), filepath.Join(dir, "absent"))("h"); err == nil {
		t.Error("a missing gcloud binary must be an error")
	}
}

func TestBuildBindsTokenToHost(t *testing.T) {
	var calls []string

	mods := map[string]Module{
		"gcr": func(host string) (Entry, error) {
			calls = append(calls, "gcr "+host)
			return Entry{Username: "oauth2accesstoken", Password: gcrToken}, nil
		},
		"static": func(host string) (Entry, error) {
			calls = append(calls, "static "+host)
			return Entry{Username: "token", Password: pat}, nil
		},
	}

	entries, failed, err := Build(i18n.Default(), testConfig(), mods, Scope{})
	if err != nil {
		t.Fatal(err)
	}

	if len(failed) != 0 {
		t.Fatalf("failed = %v", failed)
	}

	want := map[string]Entry{
		"europe-west1-docker.pkg.dev": {Username: "oauth2accesstoken", Password: gcrToken},
		"ghcr.io":                     {Username: "token", Password: pat},
	}
	if !maps.Equal(entries, want) {
		t.Errorf("entries = %+v, want %+v", entries, want)
	}

	if got := []string{"gcr europe-west1-docker.pkg.dev", "static ghcr.io"}; !slices.Equal(calls, got) {
		t.Errorf("calls = %v, want %v: quay.io is anonymous, never asked", calls, got)
	}

	// gcr on ghcr.io, on an undeclared or a lookalike host, on globs: refused before any module is asked
	calls = nil

	for _, regs := range [][]Registry{
		{{Host: "ghcr.io", Prefixes: []string{"acme"}, Creds: "gcr"}},
		{{Host: "quay.io", Prefixes: []string{"x"}, Creds: "gcr"}},
		{{Host: "gcr.io.evil.com", Prefixes: []string{"x"}, Creds: "gcr"}},
		{{Host: "*.gcr.io", Prefixes: []string{"x"}, Creds: "gcr"}},
		{{Host: "*", Prefixes: []string{"x"}, Creds: "gcr"}},
		{{Host: "gcr.io", Prefixes: []string{"*"}, Creds: "gcr"}},
		{{Host: "gcr.io", Prefixes: []string{"p/**"}, Creds: "gcr"}},
	} {
		if _, _, err := Build(i18n.Default(), Config{Registries: regs}, mods, Scope{}); err == nil {
			t.Errorf("%+v: accepted", regs)
		}
	}

	if len(calls) != 0 {
		t.Errorf("modules were asked for an invalid config: %v", calls)
	}

	// a host that is only a prefix of something else is not a target
	entries, _, err = Build(i18n.Default(), Config{Registries: []Registry{{Host: "quay.io", Prefixes: []string{"gcr.io/proj"}}}}, mods, Scope{})
	if err != nil || len(entries) != 0 || len(calls) != 0 {
		t.Errorf("anonymous host: entries %v, calls %v, err %v", entries, calls, err)
	}

	// a module that does not exist is a failure, not a silent skip
	entries, failed, _ = Build(i18n.Default(), Config{Registries: []Registry{{Host: "ghcr.io", Prefixes: []string{"a"}, Creds: "gh"}}}, nil, Scope{})
	if len(entries) != 0 || len(failed) != 1 || failed[0].Host != "ghcr.io" || !strings.Contains(failed[0].Reason, "non disponible") {
		t.Errorf("missing module: entries %v, failed %+v", entries, failed)
	}

	// only= limits the asks to one module; a failing or empty module does not stop the others
	calls = nil
	if _, _, err := Build(i18n.Default(), testConfig(), mods, Scope{Module: "static"}); err != nil || !slices.Equal(calls, []string{"static ghcr.io"}) {
		t.Errorf("only static: calls %v, err %v", calls, err)
	}

	mods["static"] = func(string) (Entry, error) { return Entry{}, errors.New("vide") }

	entries, failed, _ = Build(i18n.Default(), testConfig(), mods, Scope{})
	if len(entries) != 1 || entries["europe-west1-docker.pkg.dev"].Password != gcrToken || len(failed) != 1 || failed[0].Host != "ghcr.io" {
		t.Errorf("half failing: entries %v, failed %+v", entries, failed)
	}

	mods["static"] = func(string) (Entry, error) { return Entry{Username: "token"}, nil }

	_, failed, _ = Build(i18n.Default(), testConfig(), mods, Scope{Module: "static"})
	if len(failed) != 1 || failed[0].Reason != "token vide" {
		t.Errorf("empty token: failed %+v", failed)
	}
}

func TestSetStatusRefreshCLI(t *testing.T) {
	f := newFixture(t)
	cfg := testConfig()

	// set: refused for a host that is not declared with static, nothing stored
	for _, h := range []string{"quay.io", "europe-west1-docker.pkg.dev", "unknown.example.org", "*", "*.gcr.io"} {
		if err := Set(i18n.Default(), cfg, f.d, h, strings.NewReader(pat)); err == nil {
			t.Errorf("Set(i18n.Default(), %q) accepted", h)
		}
	}

	if _, err := os.Stat(f.d.Creds); !errors.Is(err, fs.ErrNotExist) {
		t.Error("a refused host left a creds dir behind")
	}

	if err := Set(i18n.Default(), cfg, f.d, "ghcr.io", strings.NewReader(pat+"\n")); err != nil {
		t.Fatal(err)
	}

	assertMode(t, f.d.Creds, 0o700)
	assertMode(t, filepath.Join(f.d.Creds, "ghcr.io"), 0o600)

	rep, err := Refresh(i18n.Default(), cfg, f.d, f.mods(), Scope{}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{"europe-west1-docker.pkg.dev", "ghcr.io"}; !slices.Equal(rep.Written, want) || len(rep.Failed) != 0 {
		t.Fatalf("refresh = %+v, want written %v", rep, want)
	}

	got, err := ReadCredentials(f.d.Zot)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]Entry{
		"europe-west1-docker.pkg.dev": {Username: "oauth2accesstoken", Password: gcrToken},
		"ghcr.io":                     {Username: "token", Password: pat},
	}
	if !maps.Equal(got, want) {
		t.Errorf("credentials.json = %+v, want %+v", got, want)
	}

	assertMode(t, f.d.Zot, 0o700)
	assertMode(t, filepath.Join(f.d.Zot, "credentials.json"), 0o600)
	// the gcr token only in credentials.json; the PAT only in its file and in credentials.json
	if l := leaks(t, f.root, gcrToken, filepath.Join(f.d.Zot, "credentials.json")); len(l) != 0 {
		t.Errorf("gcr token leaked into %v", l)
	}

	if l := leaks(t, f.root, pat, filepath.Join(f.d.Creds, "ghcr.io"), filepath.Join(f.d.Zot, "credentials.json")); len(l) != 0 {
		t.Errorf("PAT leaked into %v", l)
	}

	// status: presence and dates, never a value
	rows, err := Status(i18n.Default(), cfg, f.d, f.mods())
	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 2 || !rows[0].OK || !rows[1].OK || !rows[0].InCredentialsFile || !rows[1].InCredentialsFile ||
		rows[0].TokenFile || !rows[1].TokenFile || rows[1].TokenDate.IsZero() || rows[1].CredentialsDate.IsZero() {
		t.Errorf("status rows = %+v", rows)
	}

	if s := fmt.Sprint(rows); strings.Contains(s, gcrToken) || strings.Contains(s, pat) {
		t.Errorf("status prints a token: %s", s)
	}

	// gcloud loses its session: the old token is kept, the reason is reported, status says not ok
	if err := os.WriteFile(f.flag, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	rep, err = Refresh(i18n.Default(), cfg, f.d, f.mods(), Scope{Module: "gcr"}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(rep.Failed) != 1 || rep.Failed[0].Host != "europe-west1-docker.pkg.dev" || rep.Failed[0].Reason != "gcloud auth login sur l'hôte" {
		t.Errorf("failed = %+v", rep.Failed)
	}

	if got, _ := ReadCredentials(f.d.Zot); got["europe-west1-docker.pkg.dev"].Password != gcrToken {
		t.Error("old gcr token not kept after a failed refresh")
	}

	if rows, _ = Status(i18n.Default(), cfg, f.d, f.mods()); rows[0].OK || rows[0].Reason != "gcloud auth login sur l'hôte" {
		t.Errorf("status after failure = %+v", rows[0])
	}
}

func TestRefreshInvalidConfigWritesNothing(t *testing.T) {
	f := newFixture(t)
	if err := Set(i18n.Default(), testConfig(), f.d, "ghcr.io", strings.NewReader(pat)); err != nil {
		t.Fatal(err)
	}

	if _, err := Refresh(i18n.Default(), testConfig(), f.d, f.mods(), Scope{}, nil); err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(filepath.Join(f.d.Zot, "credentials.json"))
	if err != nil {
		t.Fatal(err)
	}

	for _, regs := range [][]Registry{
		{{Host: "ghcr.io", Prefixes: []string{"a"}, Creds: "gcr"}},
		{{Host: "*.gcr.io", Prefixes: []string{"a"}, Creds: "gcr"}},
	} {
		if _, err := Refresh(i18n.Default(), Config{Registries: regs}, f.d, f.mods(), Scope{}, nil); err == nil {
			t.Errorf("%+v: refresh accepted an invalid config", regs)
		}

		after, _ := os.ReadFile(filepath.Join(f.d.Zot, "credentials.json"))
		if !bytes.Equal(before, after) {
			t.Errorf("%+v: credentials.json changed", regs)
		}

	}
}

func TestStaticRefusesReadableFile(t *testing.T) {
	f := newFixture(t)

	cfg := testConfig()
	if err := Set(i18n.Default(), cfg, f.d, "ghcr.io", strings.NewReader(pat)); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(f.d.Creds, "ghcr.io")
	if e, err := Static(i18n.Default(), f.d.Creds)("ghcr.io"); err != nil || e.Password != pat {
		t.Fatalf("0600 file: entry %+v, err %v", e, err)
	}

	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Static(i18n.Default(), f.d.Creds)("ghcr.io"); err == nil || !strings.Contains(err.Error(), "droits trop larges") {
		t.Errorf("0644 file: err = %v, want droits trop larges", err)
	}

	if _, failed, _ := Build(i18n.Default(), cfg, f.mods(), Scope{Module: "static"}); len(failed) != 1 {
		t.Errorf("0644 file: failed = %+v", failed)
	}

	if _, err := Static(i18n.Default(), f.d.Creds)("quay.io"); err == nil || !strings.Contains(err.Error(), "absent") {
		t.Errorf("absent file: err = %v", err)
	}
}

func TestTokenNeverInArgv(t *testing.T) {
	f := newFixture(t)
	argvLog := filepath.Join(t.TempDir(), "argv")

	bin := writeScript(t, t.TempDir(), "gcloud", `printf '%s\n' "$*" >> '`+argvLog+`'; echo `+gcrToken)
	if _, err := Refresh(i18n.Default(), testConfig(), f.d, map[string]Module{"gcr": GCR(i18n.Default(), bin)}, Scope{Module: "gcr"}, nil); err != nil {
		t.Fatal(err)
	}

	if b, err := os.ReadFile(argvLog); err != nil || string(b) != "auth print-access-token\n" {
		t.Errorf("gcloud argv = %q, err %v: the token must not be in argv", b, err)
	}
}

func TestTokenNotInSupervisorEnv(t *testing.T) {
	f := newFixture(t)
	if err := Set(i18n.Default(), testConfig(), f.d, "ghcr.io", strings.NewReader(pat)); err != nil {
		t.Fatal(err)
	}

	if _, err := Refresh(i18n.Default(), testConfig(), f.d, f.mods(), Scope{}, nil); err != nil {
		t.Fatal(err)
	}

	for _, kv := range os.Environ() {
		if strings.Contains(kv, gcrToken) || strings.Contains(kv, pat) {
			t.Errorf("the environment holds a token in variable %q", strings.SplitN(kv, "=", 2)[0])
		}
	}
}
