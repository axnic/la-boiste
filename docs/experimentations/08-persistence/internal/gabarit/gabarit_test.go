package gabarit

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

const valid = `
registry: {
  hub: {url: "https://index.docker.io", auth: {username: "u", password: from: env: "X"}}
  gh: {url: "https://ghcr.io", auth: ghcr: {}, push: ["*"]}
  gar: {url: "https://europe-docker.pkg.dev/", auth: gcr: {}}
  vault: {url: "https://r.example.com:5000", auth: {username: "u", password: from: fnox: {config: "fnox.toml", profile: "a,b", key: "TOK"}}, push: ["toto/*", "x/sticky"]}
  lit: {url: "https://l.example.com", auth: {username: "u", password: "hunter2"}}
}
`

func TestParse(t *testing.T) {
	rs, err := Parse([]byte(valid), "/tpl/dir/t.cue")
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]Registry{}
	var hosts []string
	for _, r := range rs {
		by[r.Name] = r
		hosts = append(hosts, r.Host)
	}
	if got := fmt.Sprint(hosts); got != "[europe-docker.pkg.dev ghcr.io docker.io l.example.com r.example.com:5000]" {
		t.Errorf("hosts %s", got)
	}
	if len(by["hub"].Push) != 0 || fmt.Sprint(by["vault"].Push) != "[toto/* x/sticky]" {
		t.Errorf("push: %v %v", by["hub"].Push, by["vault"].Push)
	}
	if f := by["vault"].Auth.Password.From.Fnox; f.Config != filepath.Join("/tpl/dir", "fnox.toml") || f.Profile != "a,b" {
		t.Errorf("fnox: %+v", f)
	}
	lit := by["lit"].Auth
	if lit.Password.Literal.Reveal() != "hunter2" {
		t.Error("literal password lost")
	}
	if s := fmt.Sprintf("%v %+v %#v %v", lit, lit, lit, rs); strings.Contains(s, "hunter2") {
		t.Errorf("literal printed: %s", s)
	}
	if rs, err := Parse([]byte(`x: 1`), "t.cue"); err != nil || len(rs) != 0 {
		t.Errorf("no registry block: %v %v", rs, err)
	}
}

func TestParseErrors(t *testing.T) {
	auth := `auth: {username: "u", password: "hunter2"}`
	reg := func(s string) string { return `registry: a: {url: "https://a.io", ` + s + `}` }
	for name, c := range map[string]struct{ src, want string }{
		"no url":        {`registry: a: {` + auth + `}`, "url: field is required"},
		"no auth":       {`registry: a: url: "https://a.io"`, "auth is required"},
		"no password":   {reg(`auth: username: "u"`), "password: field is required"},
		"two auths":     {reg(`auth: {ghcr: {}, gcr: {}}`), "exactly one of ghcr"},
		"two sources":   {reg(`auth: {username: "u", password: from: {env: "A", fnox: {config: "c", profile: "p", key: "k"}}}`), "exactly one of env or fnox"},
		"fnox no key":   {reg(`auth: {username: "u", password: from: fnox: {config: "c", profile: "p"}}`), "fnox.key: field is required"},
		"ghcr host":     {reg(`auth: ghcr: {}`), "only to its own registry"},
		"gcr host":      {`registry: a: {url: "https://gcr.io.evil.io", auth: gcr: {}}`, "only to its own registry"},
		"push bool":     {reg(auth + `, push: true`), "list of repository globs"},
		"push string":   {reg(auth + `, push: "yes"`), "list of repository globs"},
		"push glob":     {reg(auth + `, push: ["Team/[a]"]`), "invalid glob"},
		"cache":         {reg(auth + `, cache: {}`), "unknown field"},
		"duplicate":     {`registry: {a: {url: "https://docker.io", ` + auth + `}, b: {url: "https://registry-1.docker.io", ` + auth + `}}`, `same registry host "docker.io"`},
		"name dots":     {`registry: "..": {url: "https://a.io", ` + auth + `}`, "invalid name"},
		"name slash":    {`registry: "a/b": {url: "https://a.io", ` + auth + `}`, "invalid name"},
		"name case":     {`registry: "GHCR": {url: "https://a.io", ` + auth + `}`, "invalid name"},
		"url userinfo":  {`registry: a: {url: "https://u:hunter2@a.io", ` + auth + `}`, "want https://host"},
		"url http":      {`registry: a: {url: "http://a.io", ` + auth + `}`, "want https://host"},
		"url path":      {`registry: a: {url: "https://a.io/v2", ` + auth + `}`, "no user, path or query"},
		"typo":          {reg(auth + `, autth: {}`), "unknown field"},
		"syntax":        {`registry: {`, "t.cue"},
		"lit conflict":  {reg(`auth: {username: "u", password: "hunter2", password: "hunter3"}`), "auth"},
		"lit and ghcr":  {reg(`auth: {ghcr: {}, password: "hunter2"}`), "auth"},
		"lit as url":    {`registry: a: {url: "hunter2", ` + auth + `}`, "url"},
		"lit misplaced": {reg(auth + `, password: "hunter2"`), "unknown field"},
		"lit hidden":    {`_p: "hunter2", _p: "hunter3"` + "\n" + reg(auth), "conflicting"},
		"lit syntax":    {reg(`auth: {username: "u", password: "hunter2" "hunter3"}`), "t.cue"},
	} {
		_, err := Parse([]byte(c.src), "t.cue")
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "hunter") {
			t.Errorf("%s: err=%v, want %q", name, err, c.want)
		}
	}
}
