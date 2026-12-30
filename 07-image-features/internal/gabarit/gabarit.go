// Package gabarit reads the registry block of a project template (CUE), checks
// it against an embedded schema, applies the defaults and resolves the secrets.
package gabarit

import (
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"

	"la-boiste/experimentations/imagefeatures/internal/proxy"
)

//go:embed schema.cue
var schemaSrc string

// Registry is one configured registry: one credential set.
type Registry struct {
	Name string   `json:"-"` // key in the template
	Host string   `json:"-"` // what image names start with (host[:port]), from URL
	URL  string   `json:"url"`
	Auth Auth     `json:"auth"`
	Push []string `json:"push"` // repository globs; empty: no push
}

type template struct {
	Registry map[string]Registry `json:"registry"`
}

// Parse checks src against the schema and returns the configured registries,
// sorted by name. name is the path of the template: errors show it, and a
// relative fnox config is relative to its directory. A template without a
// registry block gives no registry: every registry is then anonymous.
func Parse(src []byte, name string) ([]Registry, error) {
	ctx := cuecontext.New()
	schema := ctx.CompileString(schemaSrc, cue.Filename("schema.cue"))
	if err := schema.Err(); err != nil {
		return nil, fmt.Errorf("embedded schema is invalid: %w", err)
	}
	user := ctx.CompileBytes(src, cue.Filename(name))
	if err := user.Err(); err != nil {
		return nil, friendly(name, err)
	}
	v := schema.Unify(user)
	if err := v.Validate(cue.Concrete(true)); err != nil {
		return nil, friendly(name, err)
	}
	var t template
	if err := v.Decode(&t); err != nil {
		return nil, friendly(name, err)
	}
	keys := make([]string, 0, len(t.Registry))
	for k := range t.Registry {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	hosts := map[string]string{} // host -> registry name
	out := make([]Registry, 0, len(keys))
	for _, k := range keys {
		r := t.Registry[k]
		at := fmt.Sprintf("%s: registry.%q", name, k)
		if len(k) > 64 || !repoPart.MatchString(k) {
			return nil, errors.New(at + `: invalid name: use lower-case letters and digits, separated by ".", "_" or "-" (64 at most, no "/")`)
		}
		host, err := Host(r.URL)
		if err != nil {
			return nil, fmt.Errorf("%s.url: %w", at, err)
		}
		if other, ok := hosts[host]; ok {
			return nil, fmt.Errorf("%s.url: same registry host %q as registry %q: one host has one credential set; remove one", at, host, other)
		}
		hosts[host] = k
		for _, g := range r.Push {
			if !glob.MatchString(g) {
				return nil, fmt.Errorf("%s.push: invalid glob %q: use lower-case repository path characters and \"*\"", at, g)
			}
		}
		if f := r.Auth.Password.From; f != nil && f.Fnox != nil && !filepath.IsAbs(f.Fnox.Config) {
			if f.Fnox.Config, err = filepath.Abs(filepath.Join(filepath.Dir(name), f.Fnox.Config)); err != nil {
				return nil, fmt.Errorf("%s.auth: fnox config: %w", at, err)
			}
		}
		r.Name, r.Host = k, host
		out = append(out, r)
	}
	return out, nil
}

var (
	repoPart = regexp.MustCompile(`^[a-z0-9]+(?:(?:\.|_|__|-+)[a-z0-9]+)*$`)
	glob     = regexp.MustCompile(`^[a-z0-9._/*-]+$`)
)

// Host is what an image name of the registry at rawURL starts with: the host
// (and port). The Docker Hub aliases give "docker.io". The errors do not quote
// the url: it could hold a password.
func Host(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", errors.New("want https://host[:port]")
	}
	if u.User != nil || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("want https://host[:port] only: no user, path or query (put credentials in auth)")
	}
	return proxy.FoldHost(u.Host), nil
}

// problem is one CUE error, cut into its parts.
type problem struct{ loc, path, msg string }

const (
	authHelp = "use exactly one of ghcr: {}, gcr: {}, or username with password (a string, or {from: ...} with exactly one of env or fnox: {config, profile, key})"
	pinHelp  = "this auth sends a host token, only to its own registry: ghcr needs https://ghcr.io; gcr needs https://gcr.io, https://<zone>.gcr.io or https://<region>-docker.pkg.dev"
	required = "field is required but not present"
)

var quoted = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

// friendly turns a CUE error list into one line per problem:
// "<file>:<line>: <path>: <reason>". The text of CUE is not trusted: it quotes
// values, and a value can be a literal password. No value is echoed.
func friendly(name string, err error) error {
	var ps []problem
	outOfBound := map[string]bool{}
	for _, e := range cueerrors.Errors(err) {
		format, args := e.Msg()
		p := problem{loc: name, path: strings.Join(e.Path(), "."), msg: fmt.Sprintf(format, args...)}
		for _, pos := range cueerrors.Positions(e) {
			if pos.IsValid() && pos.Filename() == name {
				p.loc = fmt.Sprintf("%s:%d", name, pos.Line())
				break
			}
		}
		outOfBound[p.path] = outOfBound[p.path] || strings.Contains(p.msg, "out of bound")
		ps = append(ps, p)
	}
	var lines []string
	seen := map[string]bool{}
	for _, p := range ps {
		before, _, inAuth := strings.Cut(p.path+".", ".auth.")
		switch {
		case strings.Contains(p.msg, "empty disjunction"):
			continue // the branch errors say more
		case inAuth && p.msg == required && p.path == before+".auth":
			p.msg = "auth is required: a configured registry is one credential set (remove the entry for anonymous pull)"
		case p.msg == required:
		case inAuth:
			p.path, p.msg = before+".auth", authHelp
		case strings.HasSuffix(p.msg, "field not allowed"), p.msg == "unknown field":
			p.msg = "unknown field"
		case strings.HasSuffix(p.path, ".url") && outOfBound[p.path]:
			p.msg = pinHelp
		case strings.HasSuffix(p.path, ".push") || strings.Contains(p.path, ".push."):
			p.msg = "use a list of repository globs, for example [\"team/*\"]"
		default:
			p.msg = quoted.ReplaceAllString(p.msg, `"..."`)
		}
		line := p.loc + ": "
		if p.path != "" {
			line += p.path + ": "
		}
		line += p.msg
		if !seen[line] {
			seen[line] = true
			lines = append(lines, line)
		}
	}
	return errors.New(strings.Join(lines, "\n"))
}
