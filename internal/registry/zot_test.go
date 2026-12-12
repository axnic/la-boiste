package registry

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/axnic/boiste/internal/i18n"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func mode(t *testing.T, path string) fs.FileMode {
	t.Helper()

	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	return fi.Mode().Perm()
}

func TestZotConfigOneRulePerPrefix(t *testing.T) {
	cfg := Config{
		Registries: []Registry{
			{Host: "europe-west9-docker.pkg.dev", Prefixes: []string{"proj-a/charts"}, Creds: "gcr"},
			{Host: "ghcr.io", Prefixes: []string{"acme"}, Creds: "static"},
			{Host: "gcr.io", Prefixes: []string{"proj-b"}, Creds: "gcr"},
		},
		StaticHosts: map[string]bool{"ghcr.io": true},
	}

	b, err := ZotConfig(i18n.Default(), cfg, "http")
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Contains(b, []byte(`"*"`)) {
		t.Fatal("a glob reached the zot config")
	}

	var z struct {
		Storage struct {
			RootDirectory string `json:"rootDirectory"`
		} `json:"storage"`
		HTTP struct {
			Port          string `json:"port"`
			AccessControl struct {
				Repositories map[string]struct {
					AnonymousPolicy []string `json:"anonymousPolicy"`
				} `json:"repositories"`
			} `json:"accessControl"`
		} `json:"http"`
		Extensions struct {
			Sync struct {
				CredentialsFile string `json:"credentialsFile"`
				Registries      []struct {
					URLs     []string `json:"urls"`
					OnDemand bool     `json:"onDemand"`
					Content  []struct {
						Prefix      string `json:"prefix"`
						Destination string `json:"destination"`
					} `json:"content"`
				} `json:"registries"`
			} `json:"sync"`
		} `json:"extensions"`
	}
	if err := json.Unmarshal(b, &z); err != nil {
		t.Fatal(err)
	}

	if z.HTTP.Port != "5000" || z.Storage.RootDirectory != "/var/lib/registry" {
		t.Errorf("port %q, rootDirectory %q", z.HTTP.Port, z.Storage.RootDirectory)
	}

	repos := z.HTTP.AccessControl.Repositories
	wantRepos := []string{"europe-west9-docker.pkg.dev/proj-a/charts", "europe-west9-docker.pkg.dev/proj-a/charts/**", "ghcr.io/acme", "ghcr.io/acme/**", "gcr.io/proj-b", "gcr.io/proj-b/**"}
	slices.Sort(wantRepos)
	// The "**" rule is the deny for every other repository: it is checked apart from the prefix rules.
	deny, ok := repos["**"]
	if !ok || len(deny.AnonymousPolicy) != 0 {
		t.Errorf(`"**" rule %v, want present with no anonymous policy`, deny)
	}

	delete(repos, "**")

	if got := slices.Sorted(maps.Keys(repos)); !slices.Equal(got, wantRepos) {
		t.Errorf("access rules %v, want %v", got, wantRepos)
	}

	for k, r := range repos {
		if !slices.Equal(r.AnonymousPolicy, []string{"read"}) {
			t.Errorf("%s: anonymousPolicy %v", k, r.AnonymousPolicy)
		}
	}

	sync := z.Extensions.Sync
	if sync.CredentialsFile != "/etc/zot/credentials.json" {
		t.Errorf("credentialsFile %q", sync.CredentialsFile)
	}

	var urls []string
	for _, r := range sync.Registries {
		urls = append(urls, r.URLs[0])
		if !r.OnDemand {
			t.Errorf("%v: not onDemand", r.URLs)
		}
	}

	if !slices.Equal(urls, []string{"http://europe-west9-docker.pkg.dev", "http://ghcr.io", "http://gcr.io"}) {
		t.Errorf("sync urls %v", urls)
	}

	c := sync.Registries[1].Content
	if len(c) != 2 || c[0].Prefix != "acme" || c[1].Prefix != "acme/**" || c[0].Destination != "/ghcr.io" || c[1].Destination != "/ghcr.io" {
		t.Errorf("ghcr.io sync content %+v", c)
	}

	// a glob, or a creds module that refuses its host: nothing is generated, nothing is written
	zdir := filepath.Join(t.TempDir(), "zot")

	for _, r := range []Registry{
		{Host: "*.gcr.io", Prefixes: []string{"p"}, Creds: "gcr"},
		{Host: "gcr.io", Prefixes: []string{"p/**"}, Creds: "gcr"},
		{Host: "ghcr.io", Prefixes: []string{"p"}, Creds: "gcr"},
	} {
		bad := Config{Registries: []Registry{r}}
		if _, err := ZotConfig(i18n.Default(), bad, "http"); err == nil {
			t.Errorf("%+v: ZotConfig accepted", r)
		}

		if err := WriteZotFiles(i18n.Default(), zdir, bad, "http"); err == nil {
			t.Errorf("%+v: WriteZotFiles accepted", r)
		}
	}

	if _, err := os.Stat(zdir); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("a refused config wrote the zot files")
	}

	// a hand-edited config.json with a glob is refused at load
	conf := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(conf, []byte(`{"version":2,"registries":[{"host":"*.gcr.io","prefixes":["p"]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(i18n.Default(), conf); err == nil {
		t.Error("Load accepted a glob in config.json")
	}
}

func TestZotFiles0600Dir0700(t *testing.T) {
	zdir := filepath.Join(t.TempDir(), "zot")
	if err := os.Mkdir(zdir, 0o755); err != nil { // a wider mode is set back to 0700
		t.Fatal(err)
	}

	cfg := Config{Registries: []Registry{{Host: "gcr.io", Prefixes: []string{"proj-b"}, Creds: "gcr"}}}
	if err := WriteZotFiles(i18n.Default(), zdir, cfg, "http"); err != nil {
		t.Fatal(err)
	}

	if m := mode(t, zdir); m != 0o700 {
		t.Errorf("zot dir mode %v", m)
	}

	if m := mode(t, filepath.Join(zdir, "config.json")); m != 0o600 {
		t.Errorf("config.json mode %v", m)
	}

	creds := filepath.Join(zdir, "credentials.json")
	if m := mode(t, creds); m != 0o600 {
		t.Errorf("credentials.json mode %v", m)
	}

	b, err := os.ReadFile(creds)
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]Entry
	if err := json.Unmarshal(b, &got); err != nil || len(got) != 0 {
		t.Fatalf("credentials.json after a plain add holds %s", b)
	}
}

func TestCredentialsBeforeConfig(t *testing.T) {
	zdir := filepath.Join(t.TempDir(), "zot")
	cfg := Config{
		Registries: []Registry{
			{Host: "gcr.io", Prefixes: []string{"proj-b"}, Creds: "gcr"},
			{Host: "ghcr.io", Prefixes: []string{"acme"}, Creds: "static"},
		},
		StaticHosts: map[string]bool{"ghcr.io": true},
	}
	pat := Entry{Username: "u", Password: "pat"}

	// a token of a host no longer declared goes with the write
	if err := WriteCredentials(zdir, map[string]Entry{"ghcr.io": pat, "quay.io": {Username: "u", Password: "old"}}); err != nil {
		t.Fatal(err)
	}

	if err := WriteZotFiles(i18n.Default(), zdir, cfg, "http"); err != nil {
		t.Fatal(err)
	}

	if got, err := ReadCredentials(zdir); err != nil || !reflect.DeepEqual(got, map[string]Entry{"ghcr.io": pat}) {
		t.Fatalf("credentials after the write: %+v %v", got, err)
	}

	// config.json cannot be written: the credentials were written first, so the pruned set is already on disk
	if err := WriteCredentials(zdir, map[string]Entry{"ghcr.io": pat, "quay.io": {Username: "u", Password: "old"}}); err != nil {
		t.Fatal(err)
	}

	conf := filepath.Join(zdir, "config.json")
	if err := os.Remove(conf); err != nil {
		t.Fatal(err)
	}

	if err := os.Mkdir(conf, 0o700); err != nil {
		t.Fatal(err)
	}

	if err := WriteZotFiles(i18n.Default(), zdir, cfg, "http"); err == nil {
		t.Fatal("config.json is a directory: want an error")
	}

	if got, _ := ReadCredentials(zdir); !reflect.DeepEqual(got, map[string]Entry{"ghcr.io": pat}) {
		t.Fatalf("credentials not written before config.json: %+v", got)
	}
}
