package proxy

import (
	"strings"
	"testing"
)

func TestMatch(t *testing.T) {
	for _, c := range []struct {
		glob, repo string
		want       bool
	}{
		{"*", "a", true},
		{"*", "a/b/c", true},
		{"toto/*", "toto/sticky", true},
		{"toto/*", "toto/a/b", true}, // "*" crosses "/"
		{"toto/*", "toto", false},
		{"toto/*", "totox/a", false},
		{"toto/sticky", "toto/sticky", true},
		{"toto/sticky", "toto/sticky2", false},
		{"toto/sticky", "toto/stick", false},
		{"a*b", "ab", true},
		{"a*b", "axxb", true},
		{"a*b", "axxbc", false},
		{"ab*b", "ab", false},
		{"*/app", "team/app", true},
		{"*/app", "team/app2", false},
	} {
		if got := matchAny([]string{c.glob}, c.repo); got != c.want {
			t.Errorf("%q ~ %q = %v, want %v", c.glob, c.repo, got, c.want)
		}
	}

	if matchAny(nil, "a") || matchAny([]string{}, "a") {
		t.Error("an empty list must refuse")
	}

	if matchAny([]string{"*"}, "a/../b") || matchAny([]string{"*"}, "A") {
		t.Error("an invalid repository name must refuse")
	}
}

const dg = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestParse(t *testing.T) {
	for _, c := range []struct {
		method, path string
		write        bool
		err          error
	}{
		{"GET", "/v2/library/alpine/manifests/3.21", false, nil},
		{"HEAD", "/v2/library/alpine/manifests/" + dg, false, nil},
		{"GET", "/v2/library/alpine/blobs/" + dg, false, nil},
		{"GET", "/v2/library/alpine/tags/list", false, nil},
		{"GET", "/v2/a/referrers/" + dg, false, nil},
		{"POST", "/v2/team/app/blobs/uploads/", true, nil},
		{"PATCH", "/v2/team/app/blobs/uploads/abc", true, nil},
		{"PUT", "/v2/team/app/blobs/uploads/abc", true, nil},
		{"GET", "/v2/team/app/blobs/uploads/abc", true, nil},
		{"PUT", "/v2/team/app/manifests/v1", true, nil},
		{"DELETE", "/v2/team/app/manifests/" + dg, false, errDelete},
		{"DELETE", "/v2/team/app/blobs/" + dg, false, errDelete},
		{"GET", "/v2/team/app/blobs/notadigest", false, errMethod},
		{"POST", "/v2/team/app/manifests/v1", false, errMethod},
		{"PATCH", "/v2/team/app/blobs/uploads/", false, errMethod},
		{"HEAD", "/v2/team/app/blobs/uploads/abc", false, errMethod},
		{"POST", "/v2/team/app/blobs/uploads/abc", false, errMethod},
		{"PATCH", "/v2/team/app/manifests/v1", false, errMethod},
		{"PUT", "/v2/team/app/manifests/" + dg, true, nil},
		{"GET", "/v2/a/referrers/v1", false, errMethod},
		{"GET", "/v2/a/tags/list/x", false, errMethod},
		{"PUT", "/v2/team/app/blobs/" + dg, false, errMethod},
		{"GET", "/", false, errPath},
		{"GET", "/token", false, errPath},
		{"GET", "/v2/_catalog", false, errPath},
		{"GET", "/v2/team/../other/manifests/v1", false, errPath},
		{"GET", "/v2/team/%2e%2e/other/manifests/v1", false, errPath},
		{"GET", "/v2/team%2Fapp/manifests/v1", false, errPath},
		{"GET", "/v2/team//app/manifests/v1", false, errPath},
		{"GET", "/v2/Team/app/manifests/v1", false, errPath},
		{"PUT", "/v2/team/app/manifests/v1/../x", false, errPath},
	} {
		r, err := parse(c.method, c.path)
		if err != c.err || (err == nil && r.write != c.write) {
			t.Errorf("%s %s: write=%v err=%v, want write=%v err=%v", c.method, c.path, r.write, err, c.write, c.err)
		}
	}

	r, _ := parse("PUT", "/v2/a/manifests/manifests/v1")
	if r.repo != "a/manifests" || r.ref != "v1" {
		t.Errorf("repo %q ref %q", r.repo, r.ref)
	}
}

func TestAllow(t *testing.T) {
	read, _ := parse("GET", "/v2/x/manifests/v1")

	write, _ := parse("PUT", "/v2/team/app/manifests/v1")
	for _, c := range []struct {
		r          route
		configured bool
		push       []string
		want       error
	}{
		{read, false, nil, nil},
		{read, true, nil, nil}, // pull: the whole registry
		{write, false, []string{"*"}, errNoCreds},
		{write, true, nil, errNotMatch},
		{write, true, []string{"other/*"}, errNotMatch},
		{write, true, []string{"team/*"}, nil},
		{write, true, []string{"team/app"}, nil},
		{write, true, []string{"*"}, nil},
	} {
		if got := allow(c.r, c.configured, c.push); got != c.want {
			t.Errorf("%+v configured=%v push=%v: %v, want %v", c.r, c.configured, c.push, got, c.want)
		}
	}

	if !strings.Contains(errNoCreds.Error(), "not configured") {
		t.Error(errNoCreds)
	}
}
