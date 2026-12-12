package registry

import (
	"encoding/json"
	"errors"
	"golang.org/x/text/message"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/axnic/boiste/internal/store"
)

// Paths as the zot container sees them (compose: the zot dir -> /etc/zot:ro, registry-data -> /var/lib/registry).
const (
	zotInContainerDir  = "/etc/zot"
	zotInContainerData = "/var/lib/registry"
)

// Entry is one host of zot's credentials.json: the token the sync sends to that host.
type Entry struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// ZotConfig returns the zot config.json for cfg: per declared prefix one access rule (anonymous read, on the path
// and on what it contains) and one sync entry. A glob, or a creds module that refuses its host, is an error.
// scheme is "https" when empty.
func ZotConfig(p *message.Printer, cfg Config, scheme string) ([]byte, error) {
	if errs := ValidateRegistries(p, cfg); len(errs) > 0 {
		return nil, errors.New(strings.Join(errs, "\n"))
	}

	if scheme == "" {
		scheme = "https"
	}
	// The "**" rule refuses every repository not declared below, to anonymous clients too. It is always written: zot 2.1.23
	// lets a push through after a reload from a config that had no such rule (tests/e2e 080).
	repos := map[string]any{"**": map[string]any{"anonymousPolicy": []string{}, "defaultPolicy": []string{}}}
	syncRegs := []map[string]any{}

	for _, r := range cfg.Registries {
		if len(r.Prefixes) == 0 {
			continue
		}

		var content []map[string]any

		for _, x := range r.Prefixes {
			for _, p := range []string{x, x + "/**"} {
				repos[r.Host+"/"+p] = map[string]any{"anonymousPolicy": []string{"read"}}
				content = append(content, map[string]any{"prefix": p, "destination": "/" + r.Host, "stripPrefix": false})
			}
		}

		syncRegs = append(syncRegs, map[string]any{"urls": []string{scheme + "://" + r.Host}, "onDemand": true, "content": content})
	}
	// Auth is on, with no user in htpasswd: nobody logs in to write. Without auth, an empty repositories list leaves no access
	// control at all, and zot lets anyone push (seen on zot 2.1.23).
	doc := map[string]any{
		"distSpecVersion": "1.1.1",
		"storage":         map[string]any{"rootDirectory": zotInContainerData, "gc": true},
		"http":            map[string]any{"address": "0.0.0.0", "port": "5000", "auth": map[string]any{"htpasswd": map[string]any{"path": zotInContainerDir + "/htpasswd"}}, "accessControl": map[string]any{"repositories": repos}},
		"log":             map[string]any{"level": "info"},
	}
	if len(syncRegs) > 0 {
		doc["extensions"] = map[string]any{"sync": map[string]any{"enable": true, "credentialsFile": zotInContainerDir + "/credentials.json", "registries": syncRegs}}
	}

	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}

	return append(b, '\n'), nil
}

// ReadCredentials reads dir/credentials.json. A missing file is an empty set.
func ReadCredentials(dir string) (map[string]Entry, error) {
	m := map[string]Entry{}
	_, err := store.ReadJSON(filepath.Join(dir, "credentials.json"), &m)

	return m, err
}

// WriteCredentials writes dir/credentials.json (0600, dir 0700). zot re-reads it when config.json changes.
func WriteCredentials(dir string, m map[string]Entry) error {
	if err := store.EnsureDir(dir, 0o700); err != nil {
		return err
	}

	if m == nil {
		m = map[string]Entry{}
	}

	b, err := json.MarshalIndent(m, "", "  ") //nolint:gosec // G117: zot reads the password from this 0600 credentials file
	if err != nil {
		return err
	}

	return store.WriteAtomicNoBak(filepath.Join(dir, "credentials.json"), append(b, '\n'), 0o600)
}

// WriteZotFiles writes dir/config.json generated from cfg, and dir/credentials.json pruned to the hosts that are
// still token targets (a removed registry loses its token at once; the file is created empty when absent, since
// zot refuses a missing credentialsFile). Nothing is written when cfg is invalid. Credentials go first: zot reloads
// both when config.json changes.
func WriteZotFiles(p *message.Printer, dir string, cfg Config, scheme string) error {
	conf, err := ZotConfig(p, cfg, scheme)
	if err != nil {
		return err
	}

	targets, err := TokenTargets(p, cfg)
	if err != nil {
		return err
	}

	keep := map[string]bool{}
	for _, t := range targets {
		keep[t.Host] = true
	}

	creds, err := ReadCredentials(dir)
	if err != nil {
		return err
	}

	for h := range creds {
		if !keep[h] {
			delete(creds, h)
		}
	}
	// htpasswd is empty on purpose (see ZotConfig). It exists before config.json names it; a file already there is kept.
	if err := store.EnsureDir(dir, 0o700); err != nil {
		return err
	}

	if _, err := os.Stat(filepath.Join(dir, "htpasswd")); errors.Is(err, fs.ErrNotExist) {
		if err := store.WriteAtomicNoBak(filepath.Join(dir, "htpasswd"), nil, 0o600); err != nil {
			return err
		}
	}

	if err := WriteCredentials(dir, creds); err != nil {
		return err
	}

	return store.WriteAtomic(filepath.Join(dir, "config.json"), conf, 0o600)
}
