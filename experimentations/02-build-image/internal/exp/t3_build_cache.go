package exp

import (
	"fmt"
	"os"
	"path/filepath"

	"la-boiste/experimentations/buildimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

// BuildCache is experimentation T3: the build cache.
type BuildCache struct{ base }

var _ = experiment.Register(&BuildCache{base{Info: experiment.Info{
	ID: "T3", Name: "build-cache", Domain: "build",
	Description: "A second identical build is faster; changing hello.txt rebuilds only the later steps.",
}}})

var _ experiment.Setuper = (*BuildCache)(nil)
var _ experiment.Teardowner = (*BuildCache)(nil)

// Run builds cold, builds again, then builds after a change of hello.txt.
func (x *BuildCache) Run(e *experiment.E) {
	name := "simple"
	if builder.Current().Caps().Run {
		name = "run" // RUN before COPY: the change must not rebuild the RUN layer
	}
	var dir string
	if e.Step("prepare", func() (err error) { dir, err = x.copyFixture(name); return }) != nil {
		return
	}
	var r [3]builder.Result
	steps := []struct {
		name    string
		noCache bool
		prepare func() error
	}{
		{"cold", true, nil},
		{"same-input", false, nil},
		{"changed-input", false, func() error {
			return os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("changed by T3\n"), 0o644)
		}},
	}
	for i, s := range steps {
		if e.Step("build-"+s.name, func() error {
			if s.prepare != nil {
				if err := s.prepare(); err != nil {
					return err
				}
			}
			res, err := x.build(e, builder.Request{ContextDir: dir, Tag: "lb-b-t3:latest", NoCache: s.noCache})
			r[i] = res
			e.Measure("build-"+s.name, float64(res.Duration.Milliseconds()), "ms")
			e.Measure("cached-steps-"+s.name, float64(res.CachedSteps), "steps")
			return err
		}) != nil {
			return
		}
	}
	cacheVerdict(e, r)
}

// cacheVerdict compares the three builds.
//
// second-faster: PASS if build 2 is strictly faster than build 1. Otherwise
// PARTIAL with both times when build 2 reports cached steps (or the count is
// unknown), FAIL when it reports none (no cache at all).
func cacheVerdict(e *experiment.E, r [3]builder.Result) {
	switch {
	case r[1].Duration < r[0].Duration:
		e.Step("second-faster", func() error { return nil })
	case r[1].CachedSteps == 0:
		e.Step("second-faster", func() error {
			return fmt.Errorf("second build %s is not faster than the cold build %s and no step was cached", r[1].Duration, r[0].Duration)
		})
	default:
		e.Partial("second-faster", fmt.Sprintf("second build %s is not faster than the cold build %s (cached steps: %d)", r[1].Duration, r[0].Duration, r[1].CachedSteps))
	}
	if r[1].CachedSteps < 0 {
		e.Partial("partial-rebuild", "the approach does not report cached steps (CachedSteps=-1)")
		return
	}
	switch {
	case r[2].CachedSteps == 0:
		e.Partial("partial-rebuild", "changing hello.txt rebuilt every step: no step was cached")
	case r[2].CachedSteps >= r[1].CachedSteps:
		e.Partial("partial-rebuild", fmt.Sprintf("changing hello.txt did not invalidate a step (cached %d, was %d)", r[2].CachedSteps, r[1].CachedSteps))
	default:
		e.Step("partial-rebuild", func() error { return nil })
	}
}
