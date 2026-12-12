package mcp

import (
	"errors"
	"github.com/axnic/boiste/internal/i18n"
	"golang.org/x/text/message"
	"net/url"
	"regexp"

	"github.com/axnic/boiste/internal/registry"
)

// Rules of one mcp.json entry. Only url entries are reachable: a stdio entry (command)
// is never kept, never written, never stored. No environment value is read or written. An
// invalid name is refused, and a command is ignored, and only URL entries are linked.

var nameRE = regexp.MustCompile(`^[a-z0-9-]+$`)

// RawEntry is one entry of mcp.json as the I/O layer reads it. An empty URL or Command means absent.
type RawEntry struct {
	URL      string
	Type     string
	Headers  bool
	Command  string
	Disabled bool
}

// Entry is an entry the agent-sandbox may reach: a URL, declared as it is in the vMCP. It has no environment field.
type Entry struct {
	Name string
	URL  string
	Type string // "http" or "sse"
}

// Result holds either a kept Entry, or the reason an entry was ignored on purpose. Never both.
type Result struct {
	Entry *Entry
	Skip  string
}

func stdioSkip(p *message.Printer) string {
	return printer(p).Sprintf("stdio: not linked, only URL entries are")
}

// ValidName reports whether name is made of lowercase letters, digits and dashes. The name prefixes the tool names of the vMCP.
func ValidName(name string) bool { return nameRE.MatchString(name) }

// ValidateURL accepts an http or https URL with a host, no credentials in the URL (user:pass@), and no query parameter whose
// name is sensitive.
func ValidateURL(p *message.Printer, raw string) error {
	p = printer(p)

	u, err := url.Parse(raw)
	if err != nil {
		return i18n.Wrap(p.Sprintf("invalid URL: %v", err), err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New(p.Sprintf("URL: scheme %q refused (http or https)", u.Scheme))
	}

	if u.Host == "" {
		return errors.New(p.Sprintf("URL: host missing"))
	}

	if u.User != nil {
		return errors.New(p.Sprintf("URL: credentials in the URL refused (user:pass@)"))
	}

	for k := range u.Query() {
		if registry.IsSensitiveName(k) {
			return errors.New(p.Sprintf("URL: parameter %q refused (sensitive name)", k))
		}
	}

	return nil
}

// Normalise applies the rules to one entry. An error is a refusal: the config is wrong. A Skip is an entry
// ignored on purpose (disabled, or stdio).
func Normalise(p *message.Printer, name string, raw RawEntry) (Result, error) {
	p = printer(p)

	if raw.Disabled {
		return Result{Skip: p.Sprintf("disabled")}, nil
	}

	if !ValidName(name) {
		return Result{}, errors.New(p.Sprintf("invalid name %q (lowercase, digits, -)", name))
	}

	if raw.URL != "" {
		if raw.Headers {
			return Result{}, errors.New(p.Sprintf("%s: headers refused on a URL entry", name))
		}

		if err := ValidateURL(p, raw.URL); err != nil {
			return Result{}, i18n.Wrap(p.Sprintf("%s: %v", name, err), err)
		}

		typ := "http"
		if raw.Type == typeSSE {
			typ = typeSSE
		}

		return Result{Entry: &Entry{Name: name, URL: raw.URL, Type: typ}}, nil
	}

	if raw.Command != "" {
		return Result{Skip: stdioSkip(p)}, nil
	}

	return Result{}, errors.New(p.Sprintf("%s: neither command nor URL", name))
}
