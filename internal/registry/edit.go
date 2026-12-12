package registry

import (
	"errors"
	"github.com/axnic/boiste/internal/i18n"
	"golang.org/x/text/message"
	"maps"
	"slices"
)

// Change says what Add or Remove did. Covered names the entry that already serves the prefix when nothing was added.
type Change struct {
	Changed bool
	Covered string
}

// Add returns cfg with spec (host/prefix) served by zot. creds names a credentials module, which must be in known
// (the modules this build has) and must accept the host; "" keeps the host's module, or gets gcr for a GCR host.
// Adding a path that a served parent already covers changes nothing, unless creds asks for another module.
// On error cfg is not changed (the result is a copy).
func Add(p *message.Printer, cfg Config, spec, creds string, known map[string]bool) (Config, Change, error) {
	host, prefix, err := ParseRegistry(p, spec)
	if err != nil {
		return cfg, Change{}, i18n.Wrap(p.Sprintf("%s: %v", spec, err), err)
	}

	next := clone(cfg)

	if creds != "" {
		if err := setCreds(p, next, host, creds, known); err != nil {
			return cfg, Change{}, err
		}
	}

	at := indexOf(next, host)
	cur := ""

	var have []string
	if at >= 0 {
		cur, have = next.Registries[at].Creds, next.Registries[at].Prefixes
	}

	by, covered := Covers(have, prefix)
	if covered && (creds == "" || creds == cur) {
		return cfg, Change{Covered: by}, nil
	}

	mod := creds
	if mod == "" {
		mod = cur
	}

	if mod == "" && Accepts("gcr", host, next) {
		mod = "gcr"
	}

	if !covered {
		have = append(have, prefix)
	}

	reg := Registry{Host: host, Prefixes: have, Creds: mod}
	if at >= 0 {
		next.Registries[at] = reg
	} else {
		next.Registries = append(next.Registries, reg)
	}

	return next, Change{Changed: true}, nil
}

// setCreds checks that creds names a known module that accepts host, and marks host static when creds is static. On error
// the caller returns its untouched config.
func setCreds(p *message.Printer, next Config, host, creds string, known map[string]bool) error {
	if !known[creds] {
		return errors.New(p.Sprintf("token module %q unknown or unavailable for %s", creds, host))
	}

	if creds == "static" {
		next.StaticHosts[host] = true
	}

	if !Accepts(creds, host, next) {
		return errors.New(p.Sprintf("the module %q does not accept %s: its token is never sent to it, refused", creds, host))
	}

	return nil
}

// Remove returns cfg without the prefix spec. A host left with no prefix is dropped. A prefix not listed changes nothing.
func Remove(p *message.Printer, cfg Config, spec string) (Config, Change, error) {
	host, prefix, err := ParseRegistry(p, spec)
	if err != nil {
		return cfg, Change{}, i18n.Wrap(p.Sprintf("%s: %v", spec, err), err)
	}

	at := indexOf(cfg, host)
	if at < 0 || !slices.Contains(cfg.Registries[at].Prefixes, prefix) {
		return cfg, Change{}, nil
	}

	next := clone(cfg)
	r := &next.Registries[at]

	r.Prefixes = slices.DeleteFunc(r.Prefixes, func(x string) bool { return x == prefix })
	if len(r.Prefixes) == 0 {
		next.Registries = slices.Delete(next.Registries, at, at+1)
	}

	return next, Change{Changed: true}, nil
}

func indexOf(cfg Config, host string) int {
	return slices.IndexFunc(cfg.Registries, func(r Registry) bool { return r.Host == host })
}

// clone copies what Add and Remove change, so that the caller's config is never modified.
func clone(cfg Config) Config {
	out := Config{Registries: make([]Registry, 0, len(cfg.Registries)), StaticHosts: map[string]bool{}}
	for _, r := range cfg.Registries {
		r.Prefixes = slices.Clone(r.Prefixes)
		out.Registries = append(out.Registries, r)
	}

	maps.Copy(out.StaticHosts, cfg.StaticHosts)

	return out
}
