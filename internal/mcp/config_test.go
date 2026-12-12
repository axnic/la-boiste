package mcp

import (
	"reflect"
	"strings"
	"testing"
)

// Only url entries are kept, and no env value is read.
// A name must match [a-z0-9-]+.

func TestNormalise(t *testing.T) {
	r, err := Normalise(nil, "web", RawEntry{URL: "http://127.0.0.1:1/mcp"})
	if err != nil || r.Entry == nil || *r.Entry != (Entry{Name: "web", URL: "http://127.0.0.1:1/mcp", Type: "http"}) {
		t.Errorf("url entry: %+v, %v", r, err)
	}

	r, err = Normalise(nil, "web", RawEntry{URL: "http://x/sse", Type: "sse"})
	if err != nil || r.Entry == nil || r.Entry.Type != "sse" {
		t.Errorf("sse entry: %+v, %v", r, err)
	}

	r, err = Normalise(nil, "k8s", RawEntry{Command: "kube"})
	if err != nil || r.Entry != nil || !strings.Contains(r.Skip, "stdio") {
		t.Errorf("stdio entry must be ignored with a reason: %+v, %v", r, err)
	}

	r, err = Normalise(nil, "a", RawEntry{Command: "x", Disabled: true})
	if err != nil || r.Entry != nil || r.Skip != "désactivé" {
		t.Errorf("disabled: %+v, %v", r, err)
	}

	if _, err := Normalise(nil, "a", RawEntry{}); err == nil {
		t.Error("neither command nor url must be refused")
	}
}

func TestValidateURL(t *testing.T) {
	for _, ok := range []string{"http://127.0.0.1:1/mcp", "https://x.example.org/mcp", "http://x/mcp?page=2&q=a:b"} {
		if err := ValidateURL(nil, ok); err != nil {
			t.Errorf("%s refused: %v", ok, err)
		}
	}

	for _, bad := range []string{"", "ftp://x/mcp", "http:///mcp", "http://user:pw@x/mcp", "http://x/mcp?api_key=1", "http://x/mcp?access_token=1"} {
		if err := ValidateURL(nil, bad); err == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
}

func TestHeadersRefused(t *testing.T) {
	if _, err := Normalise(nil, "a", RawEntry{URL: "http://x/mcp", Headers: true}); err == nil || !strings.Contains(err.Error(), "en-têtes") {
		t.Errorf("headers on a url entry must be refused, got %v", err)
	}
}

func TestCommandNeverKept(t *testing.T) {
	r, err := Normalise(nil, "a", RawEntry{Command: "node", Headers: false})
	if err != nil || r.Entry != nil {
		t.Errorf("a command entry must never produce an Entry: %+v, %v", r, err)
	}

	if !strings.Contains(r.Skip, "seules les entrées URL") {
		t.Errorf("the skip reason must say that only URL entries are linked: %q", r.Skip)
	}
}

func TestValidateName(t *testing.T) {
	for _, ok := range []string{"a", "k8s", "grafana-prodbase", "x-1"} {
		if !ValidName(ok) {
			t.Errorf("%q must be valid", ok)
		}
	}

	for _, bad := range []string{"", "bad name", "Upper", "under_score", "a.b", "é"} {
		if ValidName(bad) {
			t.Errorf("%q must be refused", bad)
		}

		if _, err := Normalise(nil, bad, RawEntry{URL: "http://x/mcp"}); err == nil {
			t.Errorf("Normalise(nil, %q) must refuse the name", bad)
		}
	}
}

// A disabled entry is skipped before its name is checked.
func TestDisabledBeforeName(t *testing.T) {
	r, err := Normalise(nil, "bad name", RawEntry{URL: "http://x/mcp", Disabled: true})
	if err != nil || r.Entry != nil || r.Skip != "désactivé" {
		t.Errorf("disabled entry with a bad name: %+v, %v", r, err)
	}
}

func TestDisabledSkipped(t *testing.T) {
	r, err := Normalise(nil, "a", RawEntry{URL: "http://x/mcp", Disabled: true})
	if err != nil || r.Entry != nil || r.Skip == "" {
		t.Errorf("disabled url entry: %+v, %v", r, err)
	}
}

// An Entry carries no environment value. The type has no field that could hold one.
func TestNoEnvValueKept(t *testing.T) {
	for _, f := range reflect.VisibleFields(reflect.TypeFor[Entry]()) {
		if strings.Contains(strings.ToLower(f.Name), "env") {
			t.Errorf("Entry has a field %s that could hold an environment value", f.Name)
		}
	}
}
