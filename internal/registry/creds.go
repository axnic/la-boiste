// Package creds gives zot the tokens of the registries. A module fetches the token of one host; only a host of
// TokenTargets (declared by the owner, with a module that accepts it) is ever asked. Tokens reach
// credentials.json through WriteCredentials, and never argv, the environment or a log.
package registry

import (
	"errors"
	"golang.org/x/text/message"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/axnic/boiste/internal/store"
)

// Module returns the token of host. It is called only for a host that a target names with this module.
type Module func(host string) (Entry, error)

// Dirs are the directories of the package: Creds (one 0600 file per static host, dir 0700), Zot (credentials.json
// and config.json of zot).
type Dirs struct{ Creds, Zot string }

// Failure is a host whose token could not be fetched. Its previous token, if any, is kept.
type Failure struct{ Host, Creds, Reason string }

// Report is what a refresh did: the hosts whose token was fetched now, the hosts that kept their previous one, and
// the failures.
type Report struct {
	Written, Kept []string
	Failed        []Failure
}

// Outcome is how a host ended: its new token written, a failure that kept its previous token, or a failure with none.
type Outcome int

// Outcome values of a token refresh. Written: the new token is stored. Kept: the refresh failed and the previous token stays.
// Failed: the refresh failed and there is no previous token to keep.
const (
	Written Outcome = iota
	Kept
	Failed
)

// Progress is called when a host starts (done false) and when it ends (done true, with its outcome and the reason of
// a failure). module is the module that asks for the host. A host that is not asked gets no call. Nil means no callback.
type Progress func(host, module string, done bool, outcome Outcome, reason string)

// Scope limits the asks of a refresh. Module, when not empty, asks only the targets of that module; Host, when not
// empty, only the target of that host. The zero Scope asks every target.
type Scope struct{ Module, Host string }

func (s Scope) has(t Target) bool {
	return (s.Module == "" || t.Creds == s.Module) && (s.Host == "" || t.Host == s.Host)
}

// Build asks the module of each token target of cfg for its token, keyed by host, within sc. A missing module, a failing
// one or an empty token is a Failure.
func Build(p *message.Printer, cfg Config, mods map[string]Module, sc Scope) (map[string]Entry, []Failure, error) {
	targets, err := TokenTargets(p, cfg)
	if err != nil {
		return nil, nil, err
	}

	entries, failed := build(p, targets, mods, sc, nil, nil)

	return entries, failed, nil
}

// build asks each target in turn. old, the tokens already written, decides whether a failed host is Kept or Failed.
func build(p *message.Printer, targets []Target, mods map[string]Module, sc Scope, old map[string]Entry, progress Progress) (map[string]Entry, []Failure) {
	entries := map[string]Entry{}

	var failed []Failure

	for _, t := range targets {
		if !sc.has(t) {
			continue
		}

		if progress != nil {
			progress(t.Host, t.Creds, false, Written, "")
		}

		e, err := fetch(p, mods, t)
		if err != nil {
			failed = append(failed, Failure{Host: t.Host, Creds: t.Creds, Reason: err.Error()})

			if progress != nil {
				outcome := Failed
				if _, ok := old[t.Host]; ok {
					outcome = Kept
				}

				progress(t.Host, t.Creds, true, outcome, err.Error())
			}

			continue
		}

		entries[t.Host] = e
		if progress != nil {
			progress(t.Host, t.Creds, true, Written, "")
		}
	}

	return entries, failed
}

func fetch(p *message.Printer, mods map[string]Module, t Target) (Entry, error) {
	m, ok := mods[t.Creds]
	if !ok {
		return Entry{}, errors.New(p.Sprintf("module %s unavailable", t.Creds))
	}

	e, err := m(t.Host)
	if err == nil && e.Password == "" {
		err = errors.New(p.Sprintf("empty token"))
	}

	return e, err
}

// Refresh fetches the tokens within sc (Build) and writes credentials.json. A host that failed or was not asked for keeps
// its previous token while it is still a target; one that is no longer a target loses it. An invalid config writes
// nothing. config.json, when it exists, gets a new mtime: zot reloads credentials.json when config.json changes.
// progress, when not nil, reports each host asked (see Progress).
func Refresh(p *message.Printer, cfg Config, d Dirs, mods map[string]Module, sc Scope, progress Progress) (Report, error) {
	targets, err := TokenTargets(p, cfg)
	if err != nil {
		return Report{}, err
	}

	old, err := ReadCredentials(d.Zot)
	if err != nil {
		return Report{}, err
	}

	entries, failed := build(p, targets, mods, sc, old, progress)
	next := map[string]Entry{}

	for _, t := range targets {
		if e, ok := old[t.Host]; ok {
			next[t.Host] = e
		}
	}

	maps.Copy(next, entries)

	if err := WriteCredentials(d.Zot, next); err != nil {
		return Report{}, err
	}

	if err := touchConfig(d.Zot); err != nil {
		return Report{}, err
	}

	var kept []string

	for h := range next {
		if _, ok := entries[h]; !ok {
			kept = append(kept, h)
		}
	}

	slices.Sort(kept)

	return Report{Written: slices.Sorted(maps.Keys(entries)), Kept: kept, Failed: failed}, nil
}

// Set stores the token read from r (stdin in the CLI, never argv) for host, which must be a static target of cfg
// The file is dir/host, 0600, in a 0700 dir, written without a .bak copy: a removed token must not stay on disk.
func Set(p *message.Printer, cfg Config, d Dirs, host string, r io.Reader) error {
	targets, err := TokenTargets(p, cfg)
	if err != nil {
		return err
	}

	if !slices.ContainsFunc(targets, func(t Target) bool { return t.Host == host && t.Creds == "static" }) {
		return errors.New(p.Sprintf("%s is not declared with the static module", host))
	}

	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	token := strings.TrimSpace(string(b))
	if token == "" {
		return errors.New(p.Sprintf("empty token, nothing written"))
	}

	if err := store.EnsureDir(d.Creds, 0o700); err != nil {
		return err
	}

	return store.WriteAtomicNoBak(filepath.Join(d.Creds, host), []byte(token+"\n"), 0o600)
}

// touchConfig gives config.json a new mtime when it exists.
func touchConfig(zotDir string) error {
	now := time.Now()

	err := os.Chtimes(filepath.Join(zotDir, "config.json"), now, now)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return err
}
