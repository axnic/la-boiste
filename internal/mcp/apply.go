package mcp

import (
	"encoding/json"
	"errors"
	"github.com/axnic/boiste/internal/i18n"
	"golang.org/x/text/message"
	"io/fs"
	"maps"
	"os"
	"slices"

	"github.com/axnic/boiste/internal/store"
)

// Options holds the paths and the actions of a change of mcp.json that is applied to the vMCP: remove, rename, URL. Validate
// checks the generated vmcp.yaml text before anything is written. Restart drives the host vMCP: the CLI passes the real
// process control, the tests pass a fake. last is true when no backend is left.
type Options struct {
	P        *message.Printer      // formats the errors; French when nil
	MCP      string                // mcp.json (0600)
	VMCPYaml string                // vmcp/vmcp.yaml (0600)
	Validate func(string) error    // checks the vmcp.yaml text before it is written
	Restart  func(last bool) error // restarts the host vMCP, which cuts its MCP sessions
}

// rawServer is the part of an mcp.json or ~/.claude.json entry that Normalise reads. Header values are only counted.
type rawServer struct {
	URL      string                     `json:"url"`
	Type     string                     `json:"type"`
	Command  string                     `json:"command"`
	Headers  map[string]json.RawMessage `json:"headers"`
	Disabled bool                       `json:"disabled"`
}

// stdio is a command entry with no URL: it is never a backend of the vMCP.
func (s rawServer) stdio() bool { return s.Command != "" && s.URL == "" }

// readDoc reads the JSON file at path, mcp.json or ~/.claude.json: the whole document, and its mcpServers. A missing file
// holds none. shown names the file in the error.
func readDoc(p *message.Printer, path, shown string) (map[string]json.RawMessage, map[string]json.RawMessage, error) {
	doc := map[string]json.RawMessage{}
	if _, err := store.ReadJSON(path, &doc); err != nil {
		return nil, nil, i18n.Wrap(printer(p).Sprintf("reading %s: %v", shown, err), err)
	}

	servers := map[string]json.RawMessage{}
	if v, ok := doc["mcpServers"]; ok {
		if err := json.Unmarshal(v, &servers); err != nil {
			return nil, nil, i18n.Wrap(printer(p).Sprintf("reading %s: mcpServers: %v", shown, err), err)
		}
	}

	if servers == nil { // "mcpServers": null
		servers = map[string]json.RawMessage{}
	}

	return doc, servers, nil
}

// urlEntries checks every entry and returns the url ones, sorted by name: they are the backends of the vMCP. A refused
// entry fails the whole change, as core refuses it.
func urlEntries(p *message.Printer, servers map[string]json.RawMessage) ([]Entry, error) {
	var entries []Entry

	for _, n := range slices.Sorted(maps.Keys(servers)) {
		var s rawServer
		if err := json.Unmarshal(servers[n], &s); err != nil {
			return nil, i18n.Wrap(printer(p).Sprintf("boiste: entry %q: %v", n, err), err)
		}

		res, err := Normalise(p, n, RawEntry{URL: s.URL, Type: s.Type, Command: s.Command, Headers: len(s.Headers) > 0, Disabled: s.Disabled})
		if err != nil {
			return nil, err
		}

		if res.Entry != nil {
			entries = append(entries, *res.Entry)
		}
	}

	return entries, nil
}

// apply writes servers as the mcpServers of doc, regenerates vmcp.yaml from their url entries, then restarts the vMCP.
// The order is the one of Remove: every entry is checked, vmcp.yaml is validated and written, then mcp.json, then the
// restart. A refusal before the writes leaves both files as they were.
func apply(doc, servers map[string]json.RawMessage, o Options) error {
	entries, err := urlEntries(o.P, servers)
	if err != nil {
		return err
	}
	// vmcp.yaml exists only with backends: `up` starts the vMCP when it is there. No backend left: the file goes, and the
	// vMCP is stopped by the supervisor on the restart below.
	if len(entries) > 0 {
		yaml, _, err := GenerateVMCP(entries)
		if err != nil {
			return err
		}

		if err := o.Validate(yaml); err != nil {
			return i18n.Wrap(printer(o.P).Sprintf("boiste: vMCP validation: %v", err), err)
		}

		if err := WriteVMCP(o.VMCPYaml, yaml); err != nil {
			return err
		}
	} else if err := os.Rename(o.VMCPYaml, o.VMCPYaml+".bak"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	raw, err := json.Marshal(servers)
	if err != nil {
		return err
	}

	doc["mcpServers"] = raw

	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}

	if err := store.WriteAtomic(o.MCP, append(out, '\n'), 0o600); err != nil {
		return err
	}

	if err := o.Restart(len(entries) == 0); err != nil {
		return i18n.Wrap(printer(o.P).Sprintf("boiste: vMCP restart: %v", err), err)
	}

	return nil
}
