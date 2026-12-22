package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"la-boiste/experimentations/registryproxy/internal/gabarit"
	experiment "la-boiste/experimentations/sdk"
)

// ConfigParse is experimentation T1: the CUE template.
type ConfigParse struct{ base }

var _ = experiment.Register(&ConfigParse{base{Info: experiment.Info{
	ID: "T1", Name: "config-parse", Domain: "template",
	Description: "A valid CUE template (one registry = one credential set + push globs) parses with its defaults; invalid templates give readable errors without the secret; credential sources run the expected command (fakes).",
}}})

// Run parses one template with every auth type, invalid templates, then
// resolves credentials with fake CLIs.
func (x *ConfigParse) Run(e *experiment.E) {
	var regs map[string]gabarit.Registry
	if e.Step("parse-each-auth-type", func() error {
		rs, err := gabarit.Parse([]byte(gabaritSrc("T1_config-parse.cue")), "valid.cue")
		if err != nil {
			return err
		}
		regs = map[string]gabarit.Registry{}
		for _, r := range rs {
			regs[r.Name] = r
			x.logf(e, "registry %s host=%s push=%v", r.Name, r.Host, r.Push)
		}
		switch {
		case regs["ghcr"].Auth.GHCR == nil || regs["gcp"].Auth.GCR == nil:
			return errors.New("ghcr or gcr auth lost")
		case regs["vault"].Auth.Password.From.Fnox == nil || !filepath.IsAbs(regs["vault"].Auth.Password.From.Fnox.Config):
			return errors.New("the fnox source or its absolute config path is missing")
		case regs["hub"].Auth.Password.From.Env != "LB_T1_UNSET_TOKEN" || regs["lit"].Auth.Password.Literal == "":
			return errors.New("env source or literal password lost")
		}
		return nil
	}) != nil {
		return
	}
	e.Step("hosts-and-push-defaults", func() error {
		got := fmt.Sprint(regs["hub"].Host, " ", regs["vault"].Host, " ", regs["hub"].Push, " ", regs["ghcr"].Push, " ", regs["vault"].Push)
		if want := "docker.io vault.example.com:5000 [] [*] [toto/* toto/sticky]"; got != want {
			return fmt.Errorf("got %q, want %q", got, want)
		}
		return nil
	})
	e.Step("no-registry-block-is-valid", func() error {
		rs, err := gabarit.Parse([]byte(gabaritSrc("T2_anonymous-pull.cue")), "empty.cue")
		if err != nil || len(rs) != 0 {
			return fmt.Errorf("want no registry and no error, got %v %v", rs, err)
		}
		return nil
	})

	for _, c := range []struct{ name, want string }{
		{"no-auth", "auth is required"},
		{"push-bool", "list of repository globs"},
		{"push-glob", "invalid glob"},
		{"cache", "unknown field"},
		{"two-auths", "exactly one of ghcr"},
		{"two-sources", "exactly one of env or fnox"},
		{"fnox-no-key", "fnox.key: field is required"},
		{"ghcr-host", "only to its own registry"},
		{"gcr-host", "only to its own registry"},
		{"duplicate-host", `same registry host "docker.io"`},
		{"name", "invalid name"},
		{"url-password", "want https://host"},
		{"url-http", "want https://host"},
		{"typo", "unknown field"},
		{"literal-conflict", "auth"},
		{"literal-with-ghcr", "auth"},
		{"literal-misplaced", "unknown field"},
	} {
		e.Step("invalid-"+c.name, func() error {
			_, err := gabarit.Parse([]byte(gabaritSrc("T1_config-parse_"+c.name+".cue")), c.name+".cue")
			if err == nil {
				return errors.New("an invalid template was accepted")
			}
			if strings.Contains(err.Error(), "lbliteral") {
				return errors.New("the error echoes a literal password") // not logged
			}
			x.logf(e, "error for %s:\n%s", c.name, err)
			if !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), c.name+".cue") {
				return fmt.Errorf("error does not say %q with the file name: %v", c.want, err)
			}
			return nil
		})
	}

	e.Step("literal-password-never-prints", func() error {
		a := regs["lit"].Auth
		b, err := json.Marshal(a.Password)
		if err != nil {
			return err
		}
		if strings.Contains(fmt.Sprintf("%v %+v %#v %s", a, a, a, b), "lbliteral") {
			return errors.New("a literal password prints")
		}
		return nil
	})

	e.Step("secret-env-missing", func() error {
		_, err := resolve([]gabarit.Registry{regs["hub"]}, nil)
		if err == nil || !strings.Contains(err.Error(), "LB_T1_UNSET_TOKEN") {
			return fmt.Errorf("want an error naming LB_T1_UNSET_TOKEN, got %v", err)
		}
		x.logf(e, "missing env gives: %v", err)
		return nil
	})

	var dir string
	if e.Step("fake-clis", func() (err error) { dir, err = x.fakeCLIs(); return }) != nil {
		return
	}
	e.Step("cli-sources-resolve", func() error {
		file := filepath.Join(dir, "template.cue")
		rs, err := parseTemplate(file, gabaritSrc("T1_config-parse_clis.cue"))
		if err != nil {
			return err
		}
		ps, err := resolve(rs, nil)
		if err != nil {
			return err
		}
		want := map[string]string{
			"fnox":   "--config " + filepath.Join(dir, "fnox.toml") + " --profile base,ci --non-interactive --no-daemon get -- REGISTRY_TOKEN",
			"gh":     "auth token --hostname github.com",
			"gcloud": "auth print-access-token",
		}
		for c, w := range want {
			b, _ := os.ReadFile(filepath.Join(dir, "state-"+c, "args"))
			got := strings.TrimSpace(string(b))
			x.logf(e, "%s %s", c, got)
			if got != w {
				return fmt.Errorf("%s got %q, want %q", c, got, w)
			}
		}
		for _, p := range ps {
			x.logf(e, "resolved host=%s user=%s renewable=%v", p.Host, p.Username, p.Renew != nil)
			if p.Password == "" || p.Renew == nil {
				return fmt.Errorf("%s: no password or not renewable", p.Host)
			}
		}
		return nil
	})
}
