// Package exp holds the 8 experimentations of 02-build-image. They run
// against the builder set with builder.Use and adapt to its Caps.
package exp

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"la-boiste/experimentations/buildimage/internal/builder"
	"la-boiste/experimentations/buildimage/internal/exp/helpers"
	experiment "la-boiste/experimentations/sdk"
)

// catalog lists the experimentations in run order, to know which one runs last
// for a given command line (see lastSelected).
var catalog = []struct{ ID, Domain string }{
	{"T1", "build"}, {"T2", "build"}, {"T3", "build"}, {"T4", "build"},
	{"T5", "load"}, {"T6", "build"}, {"T7", "host"}, {"T8", "network"},
}

// lastSelected returns the ID of the last experimentation that runs for the
// flags --id and --domain in args. The SDK exits after Main, so the last one
// stops the builder (VM or daemon helpers) in its Teardown.
func lastSelected(args []string) string {
	var ids, domains []string
	for i, a := range args {
		a = strings.TrimLeft(a, "-")
		k, v, hasV := strings.Cut(a, "=")
		if !hasV && i+1 < len(args) {
			v = args[i+1]
		}
		switch k {
		case "id":
			ids = strings.Split(v, ",")
		case "domain":
			domains = strings.Split(v, ",")
		}
	}
	last := ""
	for _, c := range catalog {
		if (len(ids) == 0 || slices.Contains(ids, c.ID)) && (len(domains) == 0 || slices.Contains(domains, c.Domain)) {
			last = c.ID
		}
	}
	return last
}

// artifacts are the archives T1 and T2 leave for T5. They are removed by the
// teardown of T5, T7 and T8 (whichever runs), never earlier.
var artifacts struct{ t1, t2 *builder.Result }

func cleanArtifacts() {
	for _, r := range []*builder.Result{artifacts.t1, artifacts.t2} {
		if r != nil {
			removeTar(r.Tar)
		}
	}
	artifacts.t1, artifacts.t2 = nil, nil
}

// removeTar removes an archive and its directory when that directory is then
// empty. It never removes a non-empty directory, so a builder that returns a
// tar in a shared directory loses nothing else.
func removeTar(tar string) {
	os.Remove(tar)
	os.Remove(filepath.Dir(tar))
}

// base is embedded by every experimentation. Setup starts the builder, and
// Teardown removes temporary directories and stops the builder after the last
// selected experimentation.
type base struct {
	experiment.Info
	dirs []string // temporary directories, removed with RemoveAll
	tars []string // archives returned by builds, removed with removeTar
}

func (b *base) Setup(e *experiment.E) error {
	bl := builder.Current()
	if bl == nil {
		return errors.New("no builder: call builder.Use before experiment.Main")
	}
	e.Log("approach=%s caps=%+v", bl.Name(), bl.Caps())
	return bl.Start(e)
}

func (b *base) Teardown(e *experiment.E) {
	for _, d := range b.dirs {
		os.RemoveAll(d)
	}
	for _, t := range b.tars {
		removeTar(t)
	}
	b.dirs, b.tars = nil, nil
	if bl := builder.Current(); bl != nil && lastSelected(os.Args[1:]) == b.ID {
		bl.Stop(e)
	}
}

// mkdir creates a temporary directory that Teardown removes.
func (b *base) mkdir() (string, error) {
	d, err := os.MkdirTemp("", "lb-b-ctx-")
	if err == nil {
		b.dirs = append(b.dirs, d)
	}
	return d, err
}

// fixture returns the path of testdata/<name>, found from the source location
// so it works from any working directory.
func fixture(name string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "testdata", name)
}

// copyFixture copies testdata/<name> into a new temporary directory, so that
// an experimentation can modify it.
func (b *base) copyFixture(name string) (string, error) {
	dst, err := b.mkdir()
	if err != nil {
		return "", err
	}
	src := fixture(name)
	return dst, filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(filepath.Join(dst, rel))
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}

// build runs one build, logs the outcome and schedules the removal of the
// archive at Teardown. Use keep to hand the archive over to artifacts.
func (b *base) build(e *experiment.E, r builder.Request) (builder.Result, error) {
	res, err := builder.Current().Build(e, r)
	if err != nil {
		return res, fmt.Errorf("build %s: %w", r.Tag, err)
	}
	e.Log("built tag=%s ms=%d cached=%d digest=%s tar=%s", r.Tag, res.Duration.Milliseconds(), res.CachedSteps, res.Digest, res.Tar)
	b.tars = append(b.tars, res.Tar)
	return res, nil
}

// keep stops Teardown from removing the archive of res: it now belongs to
// the artifacts, removed by cleanArtifacts.
func (b *base) keep(res builder.Result) {
	b.tars = slices.DeleteFunc(b.tars, func(t string) bool { return t == res.Tar })
}

// expectFile checks that the image in tar holds name with exactly want as
// content (or any content when want is nil).
func expectFile(tar, name string, want []byte) error {
	img, err := helpers.ReadArchive(tar)
	if err != nil {
		return err
	}
	if len(img.Layers) == 0 {
		return errors.New("archive has no layer")
	}
	_, got, ok := img.Find(name)
	switch {
	case !ok:
		return fmt.Errorf("%s not found in the %d layers of the %s archive", name, len(img.Layers), img.Format)
	case want != nil && string(got) != string(want):
		return fmt.Errorf("%s is %q, want %q", name, got, want)
	}
	return nil
}
