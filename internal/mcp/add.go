package mcp

import (
	"encoding/json"
	"errors"
	"github.com/axnic/boiste/internal/i18n"
	"golang.org/x/text/message"
	"path/filepath"

	"github.com/axnic/boiste/internal/store"
)

// `mcp add <nom> <url>`: the checks, the validation, the writes, then the restart of the host vMCP.

// AddOptions holds the paths and the two injected actions of `mcp add`. Validate checks the generated vmcp.yaml text
// before anything is written (`thv vmcp validate` in a temporary container). Restart restarts
// the host vMCP, which cuts its MCP sessions.
type AddOptions struct {
	P        *message.Printer   // formats the errors; French when nil
	MCP      string             // mcp.json (0600)
	VMCPYaml string             // vmcp/vmcp.yaml (0600 in its 0700 directory)
	Validate func(string) error // checks the vmcp.yaml text before it is written
	Restart  func() error       // restarts the host vMCP
}

// Add puts the entry raw under name in mcp.json, regenerates vmcp.yaml from the url entries, then restarts the host
// vMCP. Only a url entry is stored. A command, a headers field, a bad name, credentials in the URL, a sensitive
// query parameter or a name already in mcp.json is refused, and nothing is written. Existing entries are kept as
// they are.
//
// Order: vmcp.yaml, then mcp.json, then the restart, as in Remove. Validation runs before any write, so a failed
// validation has nothing to undo.
func Add(name string, raw RawEntry, o AddOptions) error {
	if raw.Command != "" {
		return errors.New(printer(o.P).Sprintf("boiste: %s: command refused, only URL entries are linked", name))
	}
	// Disabled is never set here, so Normalise returns an entry or an error.
	res, err := Normalise(o.P, name, RawEntry{URL: raw.URL, Type: raw.Type, Headers: raw.Headers})
	if err != nil {
		return i18n.Wrap(printer(o.P).Sprintf("boiste: %v", err), err)
	}

	doc, servers, err := readDoc(o.P, o.MCP, "mcp.json")
	if err != nil {
		return err
	}

	if _, ok := servers[name]; ok {
		return errors.New(printer(o.P).Sprintf("boiste: %q is already in %s (mcp remove first)", name, o.MCP))
	}

	body, err := json.Marshal(map[string]string{"type": res.Entry.Type, "url": res.Entry.URL})
	if err != nil {
		return err
	}

	servers[name] = body

	return apply(doc, servers, Options{
		MCP: o.MCP, VMCPYaml: o.VMCPYaml, Validate: o.Validate,
		Restart: func(bool) error { return o.Restart() },
	})
}

// WriteVMCP writes the vmcp.yaml text at path: the directory is 0700, created when missing, and the file
// is 0600, the mode the vMCP's uid 1000 reads. The previous file is kept as .bak.
func WriteVMCP(path, yaml string) error {
	if err := store.EnsureDir(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	return store.WriteAtomic(path, []byte(yaml), 0o600)
}
