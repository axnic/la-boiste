package main

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"la-boiste/internal/daemon"
	"la-boiste/internal/image"
	"la-boiste/internal/state"
	"la-boiste/internal/ui"
)

type staleItem struct {
	Item   string `json:"item"`
	Reason string `json:"reason"`
}

type statusDoc struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Daemon struct {
		Running bool `json:"running"`
		PID     int  `json:"pid"`
	} `json:"daemon"`
	Ready   bool                `json:"ready"`
	Images  map[string]imgState `json:"images"` // reference, missing, stale or current
	Sandbox string              `json:"sandbox"`
	Stale   []staleItem         `json:"stale"`
}

func (e *environment) statusDoc() statusDoc {
	var s statusDoc
	s.Name, s.File = e.spec.Name, e.file
	s.Daemon.Running, s.Daemon.PID = e.dir.Alive()
	s.Ready = e.dir.Exists(state.Ready)
	s.Sandbox = daemon.Status(context.Background(), e.spec.Name)
	s.Stale = []staleItem{}
	if frozen, _ := os.ReadFile(e.dir.F(state.Frozen)); len(frozen) > 0 && string(frozen) != string(e.json) {
		s.Stale = append(s.Stale, staleItem{"configuration", "the file changed since start: run la-boiste start"})
	}
	if e.sandboxStale(s.Sandbox) {
		s.Stale = append(s.Stale, staleItem{"sandbox", staleMsg})
	}
	s.Images = map[string]imgState{}
	s.Images[image.Sandbox], _ = e.buildState(image.Sandbox, e.spec.Sandbox.Image)
	for n, srv := range e.spec.Toolset.MCP.Servers {
		s.Images["mcp-"+n], _ = e.buildState("mcp-"+n, srv.Image)
	}
	imgs := e.staleImages()
	for _, n := range slices.Sorted(maps.Keys(imgs)) {
		s.Stale = append(s.Stale, staleItem{"image " + n, "its inputs changed: la-boiste start rebuilds it"})
	}
	return s
}

const staleMsg = "sandbox is stale: la-boiste start recreates it"

// sandboxStale reports a sandbox created with another configuration: msb
// applies the network, resources, mounts and env only at creation.
func (e *environment) sandboxStale(status string) bool {
	h, err := os.ReadFile(e.dir.F(state.SandboxHash))
	return err == nil && status != "absent" && strings.TrimSpace(string(h)) != e.spec.SandboxHash()
}

// warnStale tells, on stderr, that start keeps the old sandbox.
func (e *environment) warnStale() {
	if e.sandboxStale(daemon.Status(context.Background(), e.spec.Name)) {
		e.rep.Warn(staleMsg)
	}
}

func (e *environment) status(args []string) error {
	var format string
	if _, err := parseFlags("status", args, 0, func(fs *flag.FlagSet) { fs.StringVar(&format, "format", "human", "") }); err != nil {
		return err
	}
	if err := oneOf("status", "format", format, "human", "json"); err != nil {
		return err
	}
	s := e.statusDoc()
	if format == "json" {
		return e.ui.JSON(s)
	}
	up := s.Daemon.Running && s.Ready
	verdict := e.ui.Pen.S("2", "stopped")
	switch {
	case up && len(s.Stale) == 0:
		verdict = e.ui.Pen.S("1;32", "running") + ", up " + e.uptime() + ", " + e.ui.Pen.S("32", "up to date")
	case up:
		verdict = e.ui.Pen.S("1;32", "running") + ", up " + e.uptime() + ", " + e.ui.Pen.S("1;33", fmt.Sprintf("%d change(s) to apply", len(s.Stale)))
	case s.Daemon.Running:
		verdict = e.ui.Pen.S("1;33", "starting")
	}
	fmt.Fprintf(e.ui.Out, "%s  %s\n\n", e.ui.Pen.S("1", s.Name), verdict)
	var steps []ui.Step
	if s.Daemon.Running {
		steps = append(steps, step(ui.Done, "Daemon", "", "running", fmt.Sprintf("pid %d", s.Daemon.PID)))
	} else {
		steps = append(steps, step(ui.Skip, "Daemon", "", "not running", ""))
	}
	sym, ok := map[string]ui.Symbol{"running": ui.Done, "stopped": ui.Skip, "absent": ui.Skip}[s.Sandbox]
	if !ok {
		sym = ui.Warn
	}
	sbx := step(sym, "Sandbox", "", s.Sandbox, "")
	for _, st := range s.Stale {
		if st.Item == "sandbox" {
			sbx.Sym, sbx.Extra = ui.Warn, "its configuration changed: start recreates it"
		}
	}
	steps = append(steps, sbx)
	for _, n := range slices.Sorted(maps.Keys(s.Images)) {
		sy, v, d := ui.Done, "up to date", image.Built(e.dir, n)
		if len(d) > 12 {
			d = d[:12]
		}
		switch s.Images[n] {
		case imgReference:
			sy, v, d = ui.Skip, "existing", "nothing to build"
		case imgMissing:
			sy, v, d = ui.Skip, "not built", "start builds it"
		case imgStale:
			sy, v, d = ui.Warn, "stale", "its inputs changed"
		}
		steps = append(steps, step(sy, "Image", n, v, d))
	}
	for _, st := range s.Stale {
		if st.Item == "configuration" {
			steps = append(steps, step(ui.Warn, "Config", "", "changed", "the file changed since the start"))
		}
	}
	e.ui.Steps(steps...)
	switch {
	case len(s.Stale) > 0:
		fmt.Fprintf(e.ui.Out, "\n  %s   show the changes\n  %s  apply them\n", e.ui.Pen.S("1;34", "la-boiste plan "+s.Name), e.ui.Pen.S("1;34", "la-boiste start "+s.Name))
	case !up:
		fmt.Fprintf(e.ui.Out, "\n  %s\n", e.ui.Pen.S("1;34", "la-boiste start "+s.Name))
	}
	return nil
}
