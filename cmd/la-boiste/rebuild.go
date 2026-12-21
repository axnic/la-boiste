package main

import (
	"context"
	"os"

	"la-boiste/internal/approve"
	"la-boiste/internal/daemon"
	"la-boiste/internal/image"
	"la-boiste/internal/ui"
)

// fileRecord is the file of the state directory that remembers the path of the
// configuration, for list.
const fileRecord = "config_file"

// rebuild stops the environment, removes the sandbox, builds the images again
// and starts with a new sandbox. The volumes stay.
func (e *environment) rebuild(ctx context.Context, args []string) error {
	if _, err := parseFlags("rebuild", takeAllows(args), 0, nil); err != nil {
		return err
	}
	if err := e.checkOwner(); err != nil {
		return err
	}
	if err := e.validate("rebuild", func() map[string]string { return e.toBuild(nil) }, true); err != nil {
		return err
	}
	e.verb = "Rebuilding"
	return e.rebuildWith(ctx, nil, true, "")
}

// staleImages lists the images whose inputs changed since their build, by
// name: "sandbox" and "mcp-<server>". A Dockerfile or its context can change
// with no change of the configuration file.
func (e *environment) staleImages() map[string]bool {
	o := e.imageOptions()
	out := map[string]bool{}
	if s, err := image.Stale(e.dir, image.Sandbox, e.spec.Sandbox.Image, o); err == nil && s {
		out[image.Sandbox] = true
	}
	for n, srv := range e.spec.Toolset.MCP.Servers {
		if s, err := image.Stale(e.dir, "mcp-"+n, srv.Image, o); err == nil && s {
			out["mcp-"+n] = true
		}
	}
	return out
}

// rebuildWith stops, removes the sandbox (when newSandbox), rebuilds the images
// named in only (nil: all of them) and starts again. A MicroVM of an MCP server
// is made again at each start, so a new image of a server needs no new sandbox.
func (e *environment) rebuildWith(ctx context.Context, only map[string]bool, newSandbox bool, why string) error {
	e.head()
	// The caller validated: a refusal must not leave the environment stopped.
	if alive, _ := e.dir.Alive(); alive || daemon.Status(ctx, e.spec.Name) == "running" {
		if err := e.stopSteps(ctx); err != nil {
			return err
		}
	}
	if newSandbox {
		if daemon.Status(ctx, e.spec.Name) != "absent" {
			if err := daemon.Remove(ctx, e.spec.Name); err != nil {
				return err
			}
			e.say(step(ui.Done, "Sandbox", e.spec.Name, "Removed", why))
		}
		os.Remove(e.dir.F("known_hosts")) //nolint:errcheck // a new sandbox has a new host key
	}
	if err := e.resolveHostKeys(ctx, false); err != nil {
		return err
	}
	e.run = approve.Runner(e.dir)
	if err := e.rebuildImages(ctx, only); err != nil {
		return err
	}
	return e.startWith(ctx)
}

func (e *environment) rebuildImages(ctx context.Context, only map[string]bool) error {
	for _, t := range e.imageTargets() {
		if t.img.Ref != "" || only != nil && !only[t.name] {
			continue
		}
		if err := e.buildOne(ctx, t, "rebuild"); err != nil {
			return err
		}
	}
	return nil
}
