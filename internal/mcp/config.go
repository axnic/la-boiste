package mcp

import (
	"errors"
	"fmt"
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

const stdioSkip = "stdio : non relié, seules les entrées URL le sont"

// ValidName reports whether name is made of lowercase letters, digits and dashes. The name prefixes the tool names of the vMCP.
func ValidName(name string) bool { return nameRE.MatchString(name) }

// ValidateURL accepts an http or https URL with a host, no credentials in the URL (user:pass@), and no query parameter whose
// name is sensitive.
func ValidateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("URL invalide : %w", err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("URL : schéma %q refusé (http ou https)", u.Scheme)
	}

	if u.Host == "" {
		return errors.New("URL : hôte absent")
	}

	if u.User != nil {
		return errors.New("URL : identifiants dans l'URL refusés (user:pass@)")
	}

	for k := range u.Query() {
		if registry.IsSensitiveName(k) {
			return fmt.Errorf("URL : paramètre %q refusé (nom sensible)", k)
		}
	}

	return nil
}

// Normalise applies the rules to one entry. An error is a refusal: the config is wrong. A Skip is an entry
// ignored on purpose (disabled, or stdio).
func Normalise(name string, raw RawEntry) (Result, error) {
	if raw.Disabled {
		return Result{Skip: "désactivé"}, nil
	}

	if !ValidName(name) {
		return Result{}, fmt.Errorf("nom invalide %q (minuscules, chiffres, -)", name)
	}

	if raw.URL != "" {
		if raw.Headers {
			return Result{}, fmt.Errorf("%s : en-têtes refusés sur une entrée URL", name)
		}

		if err := ValidateURL(raw.URL); err != nil {
			return Result{}, fmt.Errorf("%s : %w", name, err)
		}

		typ := "http"
		if raw.Type == typeSSE {
			typ = typeSSE
		}

		return Result{Entry: &Entry{Name: name, URL: raw.URL, Type: typ}}, nil
	}

	if raw.Command != "" {
		return Result{Skip: stdioSkip}, nil
	}

	return Result{}, fmt.Errorf("%s : ni commande ni URL", name)
}
