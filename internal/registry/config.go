// Package registry owns the `registries` section of config.json: the registries the agent-sandbox may read through zot,
// and the zot files generated from them. Paths are parameters.
package registry

import (
	"encoding/json"
	"errors"
	"golang.org/x/text/message"
	"os"
	"path/filepath"
	"strings"

	"github.com/axnic/boiste/internal/store"
)

// fileRegistry is one entry of `registries` as written in config.json.
type fileRegistry struct {
	Host     string   `json:"host"`
	Prefixes []string `json:"prefixes"`
	Creds    string   `json:"creds,omitempty"`
}

// Load reads the registries of config.json at path. Without that file there are none; nothing is written, the first
// Save does it. A glob in a host or a prefix is refused.
func Load(p *message.Printer, path string) (Config, error) {
	var doc struct {
		Registries []fileRegistry `json:"registries"`
		Creds      struct {
			Static struct {
				Hosts map[string]struct{} `json:"hosts"`
			} `json:"static"`
		} `json:"creds"`
	}

	found, err := store.ReadJSON(path, &doc)
	if err != nil {
		return Config{}, err
	}

	var cfg Config

	if found {
		for _, r := range doc.Registries {
			cfg.Registries = append(cfg.Registries, Registry{Host: r.Host, Prefixes: r.Prefixes, Creds: r.Creds})
		}

		cfg.StaticHosts = map[string]bool{}
		for h := range doc.Creds.Static.Hosts {
			cfg.StaticHosts[h] = true
		}
	}

	if errs := ValidateRegistries(p, cfg); len(errs) > 0 {
		return Config{}, errors.New(strings.Join(errs, "\n"))
	}

	return cfg, nil
}

// Save writes cfg into config.json at path (0600, atomic, previous content kept as .bak). Keys this package does
// not own (mcpServers, agent-sandbox, ...) are kept as they are. A config that fails validation is not written.
func Save(p *message.Printer, path string, cfg Config) error {
	if errs := ValidateRegistries(p, cfg); len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}

	doc := map[string]any{}
	if _, err := store.ReadJSON(path, &doc); err != nil {
		return err
	}

	regs := []fileRegistry{}
	for _, r := range cfg.Registries {
		regs = append(regs, fileRegistry{Host: r.Host, Prefixes: append([]string{}, r.Prefixes...), Creds: r.Creds})
	}

	doc["version"] = 2
	doc["registries"] = regs

	// creds.static.hosts: one entry per static host, the owner's values (e.g. a token file) kept as they are.
	creds, _ := doc["creds"].(map[string]any)
	if creds == nil {
		creds = map[string]any{}
	}

	static, _ := creds["static"].(map[string]any)
	if static == nil {
		static = map[string]any{}
	}

	old, _ := static["hosts"].(map[string]any)
	hosts := map[string]any{}

	for h := range cfg.StaticHosts {
		if v, ok := old[h]; ok {
			hosts[h] = v
		} else {
			hosts[h] = map[string]any{}
		}
	}

	if len(hosts) > 0 || doc["creds"] != nil {
		static["hosts"] = hosts
		creds["static"] = static
		doc["creds"] = creds
	}

	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	return store.WriteAtomic(path, append(b, '\n'), 0o600)
}
