package mcp

import (
	"errors"
	"github.com/axnic/boiste/internal/i18n"
	"path/filepath"
)

// `mcp remove <nom>`.

// Remove deletes the backend name from mcp.json, regenerates vmcp.yaml from the url entries that remain, then
// restarts the host vMCP. With no backend left it writes vmcp.yaml with an empty backends list and restarts the vMCP
// with no backend, without stopping it. An unknown name, a remaining entry that core refuses, or a refused
// validation writes nothing.
//
// Order: validation, then vmcp.yaml, then mcp.json, then the restart. mcp.json is the source of truth: if a crash comes
// between the two writes, mcp.json still names the backend, so running the same command again finishes the job.
func Remove(name string, o Options) error {
	doc, servers, err := readDoc(o.MCP, "mcp.json")
	if err != nil {
		return err
	}

	if _, ok := servers[name]; !ok {
		return errors.New(i18n.Sprintf("boiste: no backend %q in %s", name, filepath.Base(o.MCP)))
	}

	delete(servers, name)

	return apply(doc, servers, o)
}
