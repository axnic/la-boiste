package main

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"la-boiste/internal/image"
	"la-boiste/internal/render"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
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

func (e *environment) statusDoc(ctx context.Context) statusDoc {
	var s statusDoc
	s.Name, s.File = e.spec.Name, e.file
	s.Daemon.Running, s.Daemon.PID = e.dir.Alive()
	s.Ready = e.dir.Exists(state.Ready)
	s.Sandbox = sandbox.Status(ctx, e.spec.Name)
	s.Stale = []staleItem{}
	if e.configChanged(false) {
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
	h, err := state.ReadTrim(e.dir.F(state.SandboxHash))
	return err == nil && status != "absent" && h != e.spec.SandboxHash()
}

// warnStale tells, on stderr, that start keeps the old sandbox.
func (e *environment) warnStale(ctx context.Context) {
	if e.sandboxStale(sandbox.Status(ctx, e.spec.Name)) {
		e.rep.Warn(staleMsg)
	}
}

func (e *environment) status(ctx context.Context, format string) error {
	s := e.statusDoc(ctx)
	if format == "json" {
		return e.ui.JSON(s)
	}
	up := s.Daemon.Running && s.Ready
	verdict := e.ui.Pen.S("2", "stopped")
	switch {
	case up && len(s.Stale) == 0:
		verdict = e.ui.Pen.S("1;32", "running") + ", up " + uptime(e.dir) + ", " + e.ui.Pen.S("32", "up to date")
	case up:
		verdict = e.ui.Pen.S("1;32", "running") + ", up " + uptime(e.dir) + ", " + e.ui.Pen.S("1;33", fmt.Sprintf("%d change(s) to apply", len(s.Stale)))
	case s.Daemon.Running:
		verdict = e.ui.Pen.S("1;33", "starting")
	}
	fmt.Fprintf(e.ui.Out, "%s  %s\n\n", e.ui.Pen.S("1", s.Name), verdict)
	var steps []render.Step
	if s.Daemon.Running {
		steps = append(steps, step(render.Done, "Daemon", "", "running", fmt.Sprintf("pid %d", s.Daemon.PID)))
	} else {
		steps = append(steps, step(render.Skip, "Daemon", "", "not running", ""))
	}
	sym, ok := map[string]render.Symbol{"running": render.Done, "stopped": render.Skip, "absent": render.Skip}[s.Sandbox]
	if !ok {
		sym = render.Warn
	}
	sbx := step(sym, "Sandbox", "", s.Sandbox, "")
	for _, st := range s.Stale {
		if st.Item == "sandbox" {
			sbx.Sym, sbx.Extra = render.Warn, "its configuration changed: start recreates it"
		}
	}
	steps = append(steps, sbx)
	for _, n := range slices.Sorted(maps.Keys(s.Images)) {
		sy, v, d := render.Done, "up to date", image.Built(e.dir, n)
		if len(d) > 12 {
			d = d[:12]
		}
		switch s.Images[n] {
		case imgReference:
			sy, v, d = render.Skip, "existing", "nothing to build"
		case imgMissing:
			sy, v, d = render.Skip, "not built", "start builds it"
		case imgStale:
			sy, v, d = render.Warn, "stale", "its inputs changed"
		}
		steps = append(steps, step(sy, "Image", n, v, d))
	}
	for _, st := range s.Stale {
		if st.Item == "configuration" {
			steps = append(steps, step(render.Warn, "Config", "", "changed", "the file changed since the start"))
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
