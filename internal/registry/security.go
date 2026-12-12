package registry

import (
	"errors"
	"fmt"
	"golang.org/x/text/message"
	"regexp"
	"strings"
)

// The only place that decides which host receives a token.
// A token is written for a host only if:
//  1. the owner wrote that host in `registries` (never deduced, never asked by the agent-sandbox),
//  2. the entry names a credentials module (Creds),
//  3. the module's closed predicate (Accepts) accepts exactly that host.
// No wildcard anywhere: a glob character in a host or a prefix is refused.

var (
	gcrRE  = regexp.MustCompile(`^([a-z0-9-]+\.)?gcr\.io$|^[a-z0-9-]+-docker\.pkg\.dev$`)
	hostRE = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}$`)
	segRE  = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9._-]*[a-z0-9])?$`)
	globRE = regexp.MustCompile(`[*?\[\]{}$<>]`)
	// Detection list for sensitive names, case-insensitive. It detects; it guarantees nothing.
	sensitiveRE = regexp.MustCompile(`(?i)bearer|authorization|token|secret|password|api[-_]?key|key|sig|session|cookie|credentials|pwd`)
)

// Registry is one `registries` entry of config.json. An empty Creds means anonymous: never a token target.
type Registry struct {
	Host     string
	Prefixes []string
	Creds    string
}

// Config is what the security rules read: the registries and the hosts listed under creds.static.
type Config struct {
	Registries  []Registry
	StaticHosts map[string]bool
}

// Target is a host that may receive a token, with the module that serves it.
type Target struct {
	Host  string
	Creds string
}

// HasGlob reports whether s contains a glob or template character.
func HasGlob(s string) bool { return globRE.MatchString(s) }

// IsSensitiveName reports whether a URL parameter or a variable name looks like a secret.
func IsSensitiveName(name string) bool { return sensitiveRE.MatchString(name) }

// Accepts is the closed predicate of a credentials module: true only for the hosts that module can serve.
// An unknown module accepts nothing.
func Accepts(module, host string, cfg Config) bool {
	switch module {
	case "gcr":
		return gcrRE.MatchString(host)
	case "gh":
		return host == "ghcr.io"
	case "static":
		return cfg.StaticHosts[host]
	}

	return false
}

// ParseRegistry turns "host/prefix" into its host and prefix. Nothing that looks like a glob, and no
// incomplete path, is accepted.
func ParseRegistry(p *message.Printer, spec string) (host, prefix string, err error) {
	s := strings.TrimSpace(spec)
	if HasGlob(s) {
		return "", "", errors.New(p.Sprintf("glob or pattern forbidden: a prefix is a full path (project, or project/repository)"))
	}

	parts := strings.Split(s, "/")

	host, segs := parts[0], parts[1:]
	if !hostRE.MatchString(host) {
		return "", "", errors.New(p.Sprintf("invalid host: %s (lowercase DNS name, no port or scheme)", orEmpty(host)))
	}

	if len(segs) == 0 {
		return "", "", errors.New(p.Sprintf("missing prefix: %s/<project>[/<repository>]", host))
	}

	for _, x := range segs {
		if !segRE.MatchString(x) {
			return "", "", errors.New(p.Sprintf("invalid segment: %q (lowercase, digits, . _ -, no empty segment)", x))
		}
	}

	return host, strings.Join(segs, "/"), nil
}

// Covers returns the entry of have that already serves prefix: the same path, or a parent path.
func Covers(have []string, prefix string) (string, bool) {
	for _, h := range have {
		if prefix == h || strings.HasPrefix(prefix, h+"/") {
			return h, true
		}
	}

	return "", false
}

// ValidateRegistries lists the errors of cfg: globs, and a creds module that does not accept its host.
// An empty list means valid.
func ValidateRegistries(p *message.Printer, cfg Config) []string {
	var errs []string

	for i, r := range cfg.Registries {
		at := fmt.Sprintf("registries[%d]", i)
		if HasGlob(r.Host) {
			errs = append(errs, at+p.Sprintf(".host: missing, or glob forbidden"))
			continue
		}

		for _, x := range r.Prefixes {
			if HasGlob(x) {
				errs = append(errs, p.Sprintf("%s.prefixes: %q glob forbidden", at, x))
			}
		}

		if r.Creds != "" && !Accepts(r.Creds, r.Host, cfg) {
			errs = append(errs, p.Sprintf("%s: the module %q does not accept %s", at, r.Creds, r.Host))
		}
	}

	return errs
}

// TokenTargets returns the hosts that may receive a token. It fails on an invalid config, so a caller can
// never write a token from a file that did not pass validation.
func TokenTargets(p *message.Printer, cfg Config) ([]Target, error) {
	if errs := ValidateRegistries(p, cfg); len(errs) > 0 {
		return nil, errors.New(strings.Join(errs, "\n"))
	}

	var out []Target

	for _, r := range cfg.Registries {
		if r.Creds != "" {
			out = append(out, Target{Host: r.Host, Creds: r.Creds})
		}
	}

	return out, nil
}

func orEmpty(s string) string {
	if s == "" {
		return "(vide)"
	}

	return s
}
