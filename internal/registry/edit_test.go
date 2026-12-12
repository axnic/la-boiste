package registry

import (
	"bytes"
	"encoding/json"
	"github.com/axnic/boiste/internal/i18n"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAddRemoveIdempotentValidated(t *testing.T) {
	dir := t.TempDir()
	conf := filepath.Join(dir, "config.json")
	zdir := filepath.Join(dir, "zot")
	known := map[string]bool{"gcr": true, "static": true} // gh has no module yet

	// edit does what the CLI does: operate, write the zot files, then save config.json.
	// An operation that is refused or changes nothing writes nothing.
	edit := func(op func(Config) (Config, Change, error)) (Change, error) {
		cfg, err := Load(i18n.Default(), conf)
		if err != nil {
			t.Fatal(err)
		}

		next, ch, err := op(cfg)
		if err != nil || !ch.Changed {
			return ch, err
		}

		if err := WriteZotFiles(i18n.Default(), zdir, next, "http"); err != nil {
			return ch, err
		}

		return ch, Save(i18n.Default(), conf, next)
	}
	add := func(spec, creds string) (Change, error) {
		return edit(func(c Config) (Config, Change, error) { return Add(i18n.Default(), c, spec, creds, known) })
	}
	remove := func(spec string) (Change, error) {
		return edit(func(c Config) (Config, Change, error) { return Remove(i18n.Default(), c, spec) })
	}
	must := func(ch Change, err error) Change {
		t.Helper()

		if err != nil {
			t.Fatal(err)
		}

		return ch
	}
	registries := func() []Registry {
		cfg, err := Load(i18n.Default(), conf)
		if err != nil {
			t.Fatal(err)
		}

		return cfg.Registries
	}
	file := func() []byte {
		b, err := os.ReadFile(conf)
		if err != nil {
			t.Fatal(err)
		}

		return b
	}

	if ch := must(add("europe-west9-docker.pkg.dev/proj-a/charts", "")); !ch.Changed {
		t.Fatal("first add did not change anything")
	}

	want := []Registry{{Host: "europe-west9-docker.pkg.dev", Prefixes: []string{"proj-a/charts"}, Creds: "gcr"}}
	if got := registries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after add: %+v", got)
	}

	if fi, err := os.Stat(conf); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("config.json mode: %v %v", fi, err)
	}

	var doc struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(file(), &doc); err != nil || doc.Version != 2 {
		t.Fatalf("config.json version: %+v %v", doc, err)
	}

	once := file()

	if ch := must(add("europe-west9-docker.pkg.dev/proj-a/charts", "")); ch.Changed {
		t.Fatal("second add changed something")
	}

	if ch := must(add("europe-west9-docker.pkg.dev/proj-a/charts/sub", "")); ch.Changed || ch.Covered != "proj-a/charts" {
		t.Fatalf("add under a served prefix: %+v", ch)
	}

	if !bytes.Equal(file(), once) {
		t.Fatal("idempotent add rewrote config.json")
	}

	for _, spec := range []string{"gcr.io/*", "gcr.io/proj/**", "*.gcr.io/proj", "gcr.io", "gcr.io/", "http://gcr.io/proj", "gcr.io:443/proj", "GCR.io/proj", "gcr.io/proj/{a,b}", "localhost/x", "127.0.0.1/x"} {
		if _, err := add(spec, ""); err == nil {
			t.Errorf("%s: accepted", spec)
		}
	}

	for _, creds := range []string{"gcr", "gh", "nope"} { // gcr does not take ghcr.io; gh and nope are unknown
		if _, err := add("ghcr.io/acme", creds); err == nil {
			t.Errorf("ghcr.io/acme --creds %s: accepted", creds)
		}
	}

	if !bytes.Equal(file(), once) {
		t.Fatal("a refused add rewrote config.json")
	}

	must(add("quay.io/acme-org", ""))
	must(add("ghcr.io/acme", "static"))
	must(add("gcr.io/proj-b", ""))

	want = append(want,
		Registry{Host: "quay.io", Prefixes: []string{"acme-org"}},
		Registry{Host: "ghcr.io", Prefixes: []string{"acme"}, Creds: "static"},
		Registry{Host: "gcr.io", Prefixes: []string{"proj-b"}, Creds: "gcr"},
	)
	if got := registries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after anonymous, static and gcr adds: %+v", got)
	}

	cfg, err := Load(i18n.Default(), conf)
	if err != nil {
		t.Fatal(err)
	}

	if !cfg.StaticHosts["ghcr.io"] {
		t.Fatal("static host ghcr.io not saved in creds.static.hosts")
	}

	if ch := must(remove("quay.io/acme-org")); !ch.Changed {
		t.Fatal("remove did not change anything")
	}

	if ch := must(remove("quay.io/acme-org")); ch.Changed {
		t.Fatal("second remove changed something")
	}

	want = []Registry{want[0], want[2], want[3]}
	if got := registries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after remove (empty host dropped): %+v", got)
	}
}
