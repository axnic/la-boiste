package main

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"la-boiste/internal/approve"
	"la-boiste/internal/config"
	"la-boiste/internal/image"
	"la-boiste/internal/ui"
)

func (e *environment) imageOptions() image.Options {
	return image.Options{ConfigFile: e.file, Run: e.run}
}

// imgState is what a build must do for an image (see image.State).
type imgState string

const (
	imgReference imgState = "reference" // an existing reference: nothing to build
	imgMissing   imgState = "missing"
	imgStale     imgState = "stale" // its inputs changed since the build
	imgCurrent   imgState = "current"
)

// buildState is the state of an image of the environment.
func (e *environment) buildState(name string, img config.Image) (imgState, error) {
	st, err := image.State(e.dir, name, img, e.imageOptions())
	return imgState(st), err
}

// buildImages builds the images that are not built yet, and warns about a
// stale one. It never rebuilds a stale image: la-boiste rebuild does.
func (e *environment) buildImages(ctx context.Context) error {
	for _, t := range e.imageTargets() {
		if st, err := e.buildState(t.name, t.img); err != nil {
			return err
		} else if st == imgMissing {
			if err := e.buildOne(ctx, t, "not built yet"); err != nil {
				return err
			}
		}
	}
	return nil
}

// buildOne builds one image and shows it the same way for build, start and
// rebuild: a line with a spinner, the step and the time in a terminal, the log in a
// file of the state directory, and the end of the log when the build fails.
func (e *environment) buildOne(ctx context.Context, t imageTarget, reason string) error {
	logPath := e.dir.F("build-" + t.name + ".log")
	f, err := os.Create(logPath)
	if err != nil {
		return err
	}
	defer f.Close()
	e.head()
	o := e.imageOptions()
	sp := e.ui.Spinner(f)
	o.Log = sp
	start := time.Now()
	stop := sp.Run(t.name, start)
	_, err = image.Rebuild(ctx, e.dir, t.name, t.img, o)
	stop()
	if err != nil {
		e.say(step(ui.Failed, "Image", t.name, "Failed", took(start)))
		p := e.ui.Pen
		e.rep.Info(fmt.Sprintf("%s\n        %s", p.S("2", strings.ReplaceAll(tail(logPath, 10), "\n    ", "\n        ")), p.S("2", "full log: "+home(logPath))))
		first, _, _ := strings.Cut(err.Error(), "\n")
		return fmt.Errorf("the image '%s' did not build (%s). Nothing was started.", t.name, first)
	}
	detail := took(start)
	if h := image.Built(e.dir, t.name); len(h) >= 12 {
		detail += "   " + h[:12]
		if sz := image.Size(image.Ref(e.dir, t.name)); sz != "" {
			detail += " · " + sz
		}
	}
	e.say(step(ui.Done, "Image", t.name, "Built", detail))
	return nil
}

// build builds the missing and the stale images and starts nothing: the next
// start uses them. The log of each build is a file of the state directory; the
// end of it is shown when a build fails.
func (e *environment) build(args []string) error {
	var all bool
	if _, err := parseFlags("build", takeAllows(args), 0, func(fs *flag.FlagSet) { fs.BoolVar(&all, "all", false, "") }); err != nil {
		return err
	}
	if err := e.checkOwner(); err != nil {
		return err
	}
	ctx := context.Background()
	e.imagesOnly = true // a build shows its images only, not the rest of the plan
	e.verb = "Building"
	if err := e.validate("build", func() map[string]string { return e.pendingBuilds(all) }, false); err != nil {
		return err
	}
	if err := e.resolveHostKeys(ctx, false); err != nil {
		return err
	}
	e.run = approve.Runner(e.dir)

	var built, skipped int
	for _, t := range e.imageTargets() {
		st, err := e.buildState(t.name, t.img)
		if err != nil {
			return err
		}
		reason := map[imgState]string{imgMissing: "not built yet", imgStale: "its inputs changed"}[st]
		switch {
		case st == imgReference:
			e.say(step(ui.Skip, "Image", t.name, "Existing", "nothing to build: "+t.img.Ref))
			skipped++
			continue
		case st == imgCurrent && !all:
			h := image.Built(e.dir, t.name)
			e.say(step(ui.Skip, "Image", t.name, "Up to date", h[:min(12, len(h))]))
			skipped++
			continue
		case st == imgCurrent:
			reason = "--all"
		}
		if err := e.buildOne(ctx, t, reason); err != nil {
			return err
		}
		built++
	}
	fmt.Fprintf(e.ui.Out, "\n%s built, %d up to date. la-boiste start uses %s.\n", e.ui.Pen.S("1;32", fmt.Sprintf("%d", built)+" image(s)"), skipped, map[bool]string{true: "it", false: "them"}[built+skipped == 1])
	return nil
}

// tail gives the last n lines of a file, indented.
func tail(path string, n int) string {
	b, _ := os.ReadFile(path)
	l := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(l) > n {
		l = l[len(l)-n:]
	}
	return "    " + strings.Join(l, "\n    ")
}

// pendingBuilds names the images that start or build must build, with why: the
// missing ones, the stale ones, and all with all.
func (e *environment) pendingBuilds(all bool) map[string]string {
	out := map[string]string{}
	for _, t := range e.imageTargets() {
		st, _ := e.buildState(t.name, t.img)
		switch {
		case st == imgMissing:
			out[t.name] = "not built yet"
		case st == imgStale:
			out[t.name] = "its inputs changed"
		case st == imgCurrent && all:
			out[t.name] = "--all"
		}
	}
	return out
}

// toBuild names the images that rebuild will build (only: those; nil: all that
// are built from a file), with why.
func (e *environment) toBuild(only map[string]bool) map[string]string {
	out := map[string]string{}
	for _, t := range e.imageTargets() {
		if t.img.Ref == "" && (only == nil || only[t.name]) {
			out[t.name] = "rebuild"
			if st, _ := e.buildState(t.name, t.img); st == imgStale {
				out[t.name] = "its inputs changed"
			}
		}
	}
	return out
}

type imageTarget struct {
	name string
	img  config.Image
}

func (e *environment) imageTargets() []imageTarget {
	out := []imageTarget{{image.Sandbox, e.spec.Sandbox.Image}}
	for _, n := range slices.Sorted(maps.Keys(e.spec.Toolset.MCP.Servers)) {
		out = append(out, imageTarget{"mcp-" + n, e.spec.Toolset.MCP.Servers[n].Image})
	}
	return out
}
