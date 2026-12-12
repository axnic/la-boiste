package mcp

import (
	"encoding/json"
	"github.com/axnic/boiste/internal/i18n"
	"golang.org/x/text/message"
	"maps"
	"slices"
)

// The entries of mcp.json on the list of `mcp`.

// Kind is the state of an entry on the list.
type Kind int

// Kind values of a row. Healthy and Unhealthy come from the vMCP's report, Linked is a valid url entry the vMCP does not
// report, and Skipped is an entry left out of the check.
const (
	Healthy   Kind = iota // a url entry the vMCP reports healthy
	Unhealthy             // a url entry the vMCP reports unhealthy: Reason says why
	Linked                // a valid url entry the vMCP does not report (no status)
	Skipped               // not linked: stdio, disabled, or refused by the checks; Reason says why
)

// Row is one entry of mcp.json on the list. URL is set for a valid url entry, Reason for an unhealthy or a skipped one.
// Stdio marks a command entry with no URL.
type Row struct {
	Name   string
	Kind   Kind
	URL    string
	Reason string
	Stdio  bool
}

// BackendState is the state the vMCP gives a backend, as the supervisor reports it: OK, or the reason it is not.
type BackendState struct {
	OK     bool
	Reason string
}

// List returns the entries of mcp.json at mcpPath, sorted by name, each with its state. A valid url entry takes the state the
// vMCP gives it in backends, keyed by name; nil when the supervisor does not answer, and then nothing is reported. Without a
// state, a valid url entry is Linked and any other entry is Skipped with its reason. An entry that is not a valid url entry stays
// Skipped even when backends names it: the vMCP has not read the change yet. No header or variable value is kept.
func List(p *message.Printer, mcpPath string, backends map[string]BackendState) ([]Row, error) {
	p = printer(p)

	_, servers, err := readDoc(p, mcpPath, "mcp.json")
	if err != nil {
		return nil, err
	}

	rows := make([]Row, 0, len(servers))
	for _, name := range slices.Sorted(maps.Keys(servers)) {
		var s rawServer
		if err := json.Unmarshal(servers[name], &s); err != nil {
			return nil, i18n.Wrap(p.Sprintf("reading mcp.json: entry %q: %v", name, err), err)
		}

		row := Row{Name: name, Stdio: s.stdio()}

		res, err := Normalise(p, name, RawEntry{URL: s.URL, Type: s.Type, Command: s.Command, Headers: len(s.Headers) > 0, Disabled: s.Disabled})
		switch {
		case err != nil:
			row.Kind, row.Reason = Skipped, err.Error()
		case res.Entry == nil && row.Stdio:
			row.Kind, row.Reason = Skipped, p.Sprintf("ignored: stdio server, only URLs are linked")
		case res.Entry == nil:
			row.Kind, row.Reason = Skipped, p.Sprintf("ignored, %s", res.Skip)
		default:
			row.Kind, row.URL = Linked, res.Entry.URL
			if b, ok := backends[name]; ok {
				row.Kind = Healthy
				if !b.OK {
					row.Kind, row.Reason = Unhealthy, b.Reason
					if row.Reason == "" {
						row.Reason = p.Sprintf("failing")
					}
				}
			}
		}

		rows = append(rows, row)
	}

	return rows, nil
}
