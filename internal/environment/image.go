package environment

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/image"
	"la-boiste/internal/runtime/state"
)

// ImageState is what a build must do for an image. The values are the ones of
// image.State.
type ImageState string

// States of an image.
const (
	ImageReference ImageState = "reference" // an existing reference: nothing to build
	ImageMissing   ImageState = "missing"   // not built yet
	ImageStale     ImageState = "stale"     // its inputs changed since the build
	ImageCurrent   ImageState = "current"   // built from the current inputs
)

// BuildReason is why an operation builds an image. The zero value is
// ReasonUnknown; the presentation gives each reason its words.
type BuildReason int

// The reasons of a build.
const (
	ReasonUnknown BuildReason = iota
	ReasonMissing             // the image is not built yet
	ReasonStale               // its inputs changed since the build
	ReasonRebuild             // rebuild builds every image built from a file
	ReasonAll                 // build --all builds the current images too
)

// Build is an image that an operation will build, and why.
type Build struct {
	Image  string // "sandbox" or "mcp-<server>"
	Reason BuildReason
}

// BuildError tells that an image did not build. When it comes from Start or
// Rebuild, nothing was stopped or started.
type BuildError struct {
	Image string // "sandbox" or "mcp-<server>"
	Err   error  // the error of the build
}

// Error names the image and the error of the build.
func (e *BuildError) Error() string { return fmt.Sprintf("build image %s: %v", e.Image, e.Err) }

// Unwrap returns the error of the build.
func (e *BuildError) Unwrap() error { return e.Err }

// BuildResult counts the images of Environment.Build.
type BuildResult struct {
	Built   int // images built
	Skipped int // images already up to date, or existing references
}

// images is what this package asks package image about the built images. Its
// answers need the image store of msb, so a test replaces it.
var images = struct {
	state   func(dir state.Dir, name string, img config.Image) (string, error)
	stale   func(dir state.Dir, name string, img config.Image) (bool, error)
	built   func(dir state.Dir, name string) string
	ref     func(dir state.Dir, name string) string
	list    func() ([]image.Info, error)
	rebuild func(ctx context.Context, dir state.Dir, name string, img config.Image, o image.Options) (string, error)
	remove  func(dir state.Dir) ([]string, error)
	prune   func(dir state.Dir) []string
}{
	state: image.State, stale: image.Stale, built: image.Built, ref: image.Ref,
	list: image.List, rebuild: image.Rebuild, remove: image.Remove, prune: image.Prune,
}

// target is one image of the environment: the sandbox or an MCP server.
type target struct {
	name string // "sandbox" or "mcp-<server>"
	img  config.Image
}

// targets lists the images of the environment, the sandbox first.
func (e *Environment) targets() []target {
	var out []target

	for machine := range e.Spec.Machines() {
		out = append(out, target{name: machine.ImageName(), img: machine.Image})
	}

	return out
}

func (e *Environment) imageOptions() image.Options {
	return image.Options{Run: e.run, NoCache: e.noCache}
}

// imageState is the state of one image of the environment.
func (e *Environment) imageState(t target) (ImageState, error) {
	st, err := images.state(e.Dir, t.name, t.img)

	return ImageState(st), err
}

// PendingBuilds lists the images that Start or Build must build, in the order
// of the build: the missing ones, the stale ones, and the current ones too
// when all is true.
func (e *Environment) PendingBuilds(all bool) []Build {
	var out []Build

	for _, t := range e.targets() {
		st, _ := e.imageState(t) // an image whose state is unknown is not listed
		switch {
		case st == ImageMissing:
			out = append(out, Build{Image: t.name, Reason: ReasonMissing})
		case st == ImageStale:
			out = append(out, Build{Image: t.name, Reason: ReasonStale})
		case st == ImageCurrent && all:
			out = append(out, Build{Image: t.name, Reason: ReasonAll})
		}
	}

	return out
}

// MissingImage is a *MissingImageError when an image was never built: a start
// with no build is then not possible.
func (e *Environment) MissingImage() error {
	for _, b := range e.PendingBuilds(false) {
		if b.Reason == ReasonMissing {
			return &MissingImageError{Image: b.Image}
		}
	}

	return nil
}

// RebuildTargets lists the images that Rebuild builds: every image built from a
// file.
func (e *Environment) RebuildTargets() []Build {
	var out []Build

	for _, t := range e.targets() {
		if t.img.Ref != "" {
			continue
		}

		reason := ReasonRebuild
		if st, _ := e.imageState(t); st == ImageStale {
			reason = ReasonStale
		}

		out = append(out, Build{Image: t.name, Reason: reason})
	}

	return out
}

// InputHash is the hash of the current inputs of an image.
func (e *Environment) InputHash(name string) (string, error) {
	for _, t := range e.targets() {
		if t.name == name {
			return image.Hash(t.img)
		}
	}

	return "", fmt.Errorf("hash image %s: no such image", name)
}

// staleImages names the images whose inputs changed since their build:
// "sandbox" and "mcp-<server>". A Dockerfile or its context can change with
// no change of the configuration file.
func (e *Environment) staleImages() map[string]bool {
	out := map[string]bool{}

	for _, t := range e.targets() {
		if stale, err := images.stale(e.Dir, t.name, t.img); err == nil && stale {
			out[t.name] = true
		}
	}

	return out
}

// Build builds the missing and the stale images (all of them when all is
// true) and starts nothing: the next start uses them. The caller validates the
// builds first (see PendingBuilds) and gives the runner (see WithRunner).
func (e *Environment) Build(ctx context.Context, rep Reporter, all bool) (BuildResult, error) {
	o := &operation{Environment: e, rep: rep, verb: "Building"}

	var result BuildResult
	if err := o.resolveHostKeys(ctx, false); err != nil {
		return result, err
	}

	for _, t := range e.targets() {
		st, err := e.imageState(t)
		if err != nil {
			return result, err
		}

		switch {
		case st == ImageReference:
			o.say(OutcomeSkipped, "Image", t.name, "Existing", "nothing to build: "+t.img.Ref)

			result.Skipped++

			continue
		case st == ImageCurrent && !all:
			o.say(OutcomeSkipped, "Image", t.name, "Up to date", shortHash(images.built(e.Dir, t.name)))

			result.Skipped++

			continue
		}

		if err := o.buildOne(ctx, t); err != nil {
			return result, err
		}

		result.Built++
	}

	return result, nil
}

// buildMissing builds the images that are not built yet. It never rebuilds a
// stale image: Rebuild does.
func (o *operation) buildMissing(ctx context.Context) error {
	for _, t := range o.targets() {
		st, err := o.imageState(t)
		if err != nil {
			return err
		}

		if st != ImageMissing {
			continue
		}

		if err := o.buildOne(ctx, t); err != nil {
			return err
		}
	}

	return nil
}

// rebuildImages builds again the images built from a file: the ones named in
// only, or all of them when only is nil. The sandbox of an older image is then
// stale: if the operation ends before it replaces it, the next start does.
func (o *operation) rebuildImages(ctx context.Context, only map[string]bool) error {
	for _, t := range o.targets() {
		if t.img.Ref != "" || only != nil && !only[t.name] {
			continue
		}

		if err := o.buildOne(ctx, t); err != nil {
			return err
		}

		if t.name == image.Sandbox {
			if err := o.Dir.WriteFile(state.SandboxHash, []byte("older image")); err != nil {
				return err
			}
		}
	}

	return nil
}

// buildOne builds one image. Its log goes to a file of the state directory;
// the end of the log goes to the Reporter when the build fails.
func (o *operation) buildOne(ctx context.Context, t target) error {
	logPath := o.Dir.Path("build-" + t.name + ".log")

	logFile, err := os.Create(logPath)
	if err != nil {
		return err
	}

	defer func() { _ = logFile.Close() }() // the log only helps the user: a lost line is no failure

	o.head()
	opts := o.imageOptions()
	progress, finish := o.rep.Build(t.name, logFile)
	opts.Log = progress
	start, before := time.Now(), images.built(o.Dir, t.name)
	_, err = images.rebuild(ctx, o.Dir, t.name, t.img, opts)

	finish()

	if err != nil {
		o.send(Step{Outcome: OutcomeFailed, Kind: "Image", Name: t.name, Action: "Failed", Took: time.Since(start)})
		o.rep.BuildFailed(logPath, lastLines(logPath, 10))

		return &BuildError{Image: t.name, Err: err}
	}

	took := time.Since(start)

	// The sandbox that exists has the image before: the next start replaces it.
	// Its hash does not tell, when only a Dockerfile or its context changed.
	if t.name == image.Sandbox && before != images.built(o.Dir, t.name) && o.Dir.Exists(state.SandboxHash) {
		if err := o.Dir.WriteFile(state.SandboxHash, []byte("older image")); err != nil {
			return err
		}
	}

	step := Step{Outcome: OutcomeDone, Kind: "Image", Name: t.name, Action: "Built", Took: took}
	if hash := images.built(o.Dir, t.name); len(hash) >= 12 {
		step.Detail, step.Bytes = hash[:12], imageBytes()[images.ref(o.Dir, t.name)]
	}

	o.send(step)

	return nil
}

// imageBytes gives the size of each image of msb, by reference. An image of
// unknown size is absent.
func imageBytes() map[string]int64 {
	out := map[string]int64{}

	l, _ := images.list() // no list: no size
	for _, i := range l {
		out[i.Ref] = i.Bytes
	}

	return out
}

// shortHash is the first 12 characters of a hash, as docker shows an ID.
func shortHash(hash string) string { return hash[:min(12, len(hash))] }

// lastLines gives the last n lines of a file. A file that cannot be read
// gives one empty line.
func lastLines(path string, n int) []string {
	b, _ := os.ReadFile(path) // a missing log shows as empty
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")

	return lines[max(0, len(lines)-n):]
}
