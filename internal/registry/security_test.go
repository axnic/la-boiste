package registry

import (
	"github.com/axnic/boiste/internal/i18n"
	"strings"
	"testing"
)

// Security cases, each with its expectation.

func hostsOf(ts []Target) []string {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, t.Host)
	}

	return out
}

func TestAcceptsClosedPredicates(t *testing.T) {
	for _, h := range []string{"gcr.io", "eu.gcr.io", "us.gcr.io", "europe-west9-docker.pkg.dev"} {
		if !Accepts("gcr", h, Config{}) {
			t.Errorf("gcr must accept %s", h)
		}
	}

	for _, h := range []string{
		"ghcr.io", "gcr.io.evil.com", "evilgcr.io", "a.b.gcr.io", "docker.pkg.dev",
		"x-docker.pkg.dev.evil.com", "quay.io", "",
	} {
		if Accepts("gcr", h, Config{}) {
			t.Errorf("gcr must refuse %q", h)
		}
	}

	if !Accepts("gh", "ghcr.io", Config{}) || Accepts("gh", "gcr.io", Config{}) || Accepts("gh", "ghcr.io.evil.com", Config{}) {
		t.Error("gh predicate: only ghcr.io")
	}

	cfg := Config{StaticHosts: map[string]bool{"registry.example.org": true}}
	if !Accepts("static", "registry.example.org", cfg) {
		t.Error("static must accept a listed host")
	}

	if Accepts("static", "other.example.org", cfg) || Accepts("static", "registry.example.org", Config{}) {
		t.Error("static must refuse an unlisted host, or any host without a static section")
	}

	if Accepts("nope", "gcr.io", cfg) {
		t.Error("unknown module accepts nothing")
	}

	if Accepts("constructor", "gcr.io", cfg) || Accepts("__proto__", "gcr.io", cfg) {
		t.Error("names that look like object properties accept nothing")
	}
}

func TestNoWildcardAnywhere(t *testing.T) {
	for _, s := range []string{"*", "gcr.io/*", "gcr.io/proj/**", "*.gcr.io/proj", "gcr.io/proj/{a,b}", "gcr.io/${P}", "gcr.io/p?"} {
		if !HasGlob(s) {
			t.Errorf("HasGlob(%q) must be true", s)
		}

		if _, _, err := ParseRegistry(i18n.Default(), s); err == nil {
			t.Errorf("ParseRegistry(i18n.Default(), %q) must refuse a glob", s)
		}
	}

	if HasGlob("europe-west9-docker.pkg.dev/proj/charts") {
		t.Error("a plain path is not a glob")
	}

	base := Config{Registries: []Registry{{Host: "gcr.io", Prefixes: []string{"proj"}, Creds: "gcr"}}}
	if errs := ValidateRegistries(i18n.Default(), base); len(errs) != 0 {
		t.Errorf("valid config reported %v", errs)
	}

	host := Config{Registries: []Registry{{Host: "*.gcr.io", Prefixes: []string{"p"}, Creds: "gcr"}}}
	if n := len(ValidateRegistries(i18n.Default(), host)); n != 1 {
		t.Errorf("glob in host: want 1 error, got %d", n)
	}

	prefix := Config{Registries: []Registry{{Host: "gcr.io", Prefixes: []string{"p/**"}, Creds: "gcr"}}}
	if n := len(ValidateRegistries(i18n.Default(), prefix)); n != 1 {
		t.Errorf("glob in prefix: want 1 error, got %d", n)
	}
}

func TestTokenTargetsOnlyDeclaredHosts(t *testing.T) {
	cfg := Config{
		Registries: []Registry{
			{Host: "europe-west1-docker.pkg.dev", Prefixes: []string{"my-project/helm"}, Creds: "gcr"},
			{Host: "ghcr.io", Prefixes: []string{"mon-org"}, Creds: "gh"},
			{Host: "registry.example.org", Prefixes: []string{"equipe"}, Creds: "static"},
			{Host: "quay.io", Prefixes: []string{"acme"}}, // anonymous: never a target
		},
		StaticHosts: map[string]bool{"registry.example.org": true},
	}

	got, err := TokenTargets(i18n.Default(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"europe-west1-docker.pkg.dev", "ghcr.io", "registry.example.org"}
	if strings.Join(hostsOf(got), ",") != strings.Join(want, ",") {
		t.Errorf("targets = %v, want %v", hostsOf(got), want)
	}

	if got, err := TokenTargets(i18n.Default(), Config{}); err != nil || len(got) != 0 {
		t.Errorf("empty config: targets %v, err %v", got, err)
	}
	// condition 3 fails: gcr module for a non-GCR host, gh for another host, static host not listed, unknown module
	for _, r := range []Registry{
		{Host: "quay.io", Creds: "gcr"},
		{Host: "gcr.io", Creds: "gh"},
		{Host: "x.example.org", Creds: "static"},
		{Host: "gcr.io", Creds: "nope"},
	} {
		r.Prefixes = []string{"p"}
		if _, err := TokenTargets(i18n.Default(), Config{Registries: []Registry{r}}); err == nil || !strings.Contains(err.Error(), "n'accepte pas") {
			t.Errorf("%+v: want refusal, got %v", r, err)
		}
	}
	// condition 1 fails: nothing is deduced from the prefixes or from a lookalike host
	if got, err := TokenTargets(i18n.Default(), Config{Registries: []Registry{{Host: "quay.io", Prefixes: []string{"gcr.io/proj"}}}}); err != nil || len(got) != 0 {
		t.Errorf("prefix deduced a target: %v, %v", got, err)
	}

	lookalike := Config{Registries: []Registry{{Host: "gcr.io.evil.com", Prefixes: []string{"p"}, Creds: "gcr"}}}
	if _, err := TokenTargets(i18n.Default(), lookalike); err == nil {
		t.Error("lookalike host must be refused")
	}

	glob := Config{Registries: []Registry{{Host: "*.gcr.io", Prefixes: []string{"p"}, Creds: "gcr"}}}
	if _, err := TokenTargets(i18n.Default(), glob); err == nil || !strings.Contains(err.Error(), "joker") {
		t.Errorf("glob host: want joker refusal, got %v", err)
	}
}

func TestParseRegistryAndCovers(t *testing.T) {
	host, prefix, err := ParseRegistry(i18n.Default(), "europe-west9-docker.pkg.dev/proj-a/charts")
	if err != nil || host != "europe-west9-docker.pkg.dev" || prefix != "proj-a/charts" {
		t.Errorf("ParseRegistry = %q, %q, %v", host, prefix, err)
	}

	for _, bad := range []string{"gcr.io", "gcr.io/", "http://gcr.io/p", "gcr.io:443/p", "GCR.io/p", "localhost/x", "127.0.0.1/x", ""} {
		if _, _, err := ParseRegistry(i18n.Default(), bad); err == nil {
			t.Errorf("ParseRegistry(i18n.Default(), %q) must fail", bad)
		}
	}

	if h, ok := Covers([]string{"proj"}, "proj/sub"); !ok || h != "proj" {
		t.Errorf("Covers(proj, proj/sub) = %q, %v", h, ok)
	}

	if h, ok := Covers([]string{"proj"}, "proj"); !ok || h != "proj" {
		t.Errorf("Covers(proj, proj) = %q, %v", h, ok)
	}

	if _, ok := Covers([]string{"proj"}, "project"); ok {
		t.Error("a prefix covers path segments, not string prefixes")
	}
}

// Detection list, case-insensitive. A detection list, not a guarantee.
func TestIsSensitiveName(t *testing.T) {
	for _, n := range []string{"access_token", "API-KEY", "Authorization", "clientSecret", "password", "sessionid", "X-Amz-Signature", "pwd", "cookie"} {
		if !IsSensitiveName(n) {
			t.Errorf("%q must be sensitive", n)
		}
	}

	for _, n := range []string{"limit", "page", "format"} {
		if IsSensitiveName(n) {
			t.Errorf("%q must not be sensitive", n)
		}
	}
}
