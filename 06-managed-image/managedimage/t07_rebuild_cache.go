package main

import (
	"fmt"
	"strings"

	"la-boiste/experimentations/managedimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

// RebuildCache is T7: the cache state of each step after a change.
type RebuildCache struct{ base }

var _ = experiment.Register(&RebuildCache{base{Info: experiment.Info{
	ID: "T7", Name: "rebuild-cache", Domain: "cache",
	Description: "The CUE of T6 again (all cached), after a new commit in the repository (rebuilt from the repository step on), after a changed override tool (rebuilt from COPY lb.toml on).",
}}})

// split returns the steps before and from the first step whose name holds
// marker. The FROM step is left out: BuildKit resolves it each time.
func split(steps []builder.Step, marker string) (before, from []builder.Step, ok bool) {
	for i, s := range steps {
		if strings.Contains(s.Name, marker) {
			for _, b := range steps[:i] {
				if !strings.Contains(b.Name, "] FROM ") {
					before = append(before, b)
				}
			}
			return before, steps[i:], true
		}
	}
	return nil, nil, false
}

func states(steps []builder.Step) string {
	var b strings.Builder
	for _, s := range steps {
		c := "run"
		if s.Cached {
			c = "cached"
		}
		fmt.Fprintf(&b, "\n  %s: %s", c, trunc(s.Name, 90))
	}
	return b.String()
}

func (x *RebuildCache) Run(e *experiment.E) {
	var url string
	if e.Step("start-repo", func() error {
		r, err := fakeRepo()
		if err != nil {
			return err
		}
		url = r.URL()
		return nil
	}) != nil {
		return
	}
	build := func(tag, rg string) (builder.Result, error) {
		srcs, err := overrideCUE(url, rg)
		if err != nil {
			return builder.Result{}, err
		}
		m, dir, _, err := x.generate(tag, srcs...)
		if err != nil {
			return builder.Result{}, err
		}
		return x.build(e, dir, "lb-mi-"+tag+":latest", m, nil)
	}
	counts := map[string][2]int{}
	digests := map[string]string{}
	record := func(name string, r builder.Result) {
		c, n := r.Cached()
		counts[name] = [2]int{c, n}
		digests[name] = r.Digest
		e.Measure(name+"-cached", float64(c), "steps")
		e.Measure(name+"-run", float64(n), "steps")
		e.Log("%s:%s", name, states(r.Steps))
	}
	// The cache of T6 may be gone (builder recreated): build once first.
	if e.Step("first-build", func() error {
		r, err := build("t7a", "14.1.0")
		if err == nil {
			record("first-build", r)
		}
		return err
	}) != nil {
		return
	}
	e.Step("rebuild-same", func() error {
		r, err := build("t7b", "14.1.0")
		if err != nil {
			return err
		}
		record("rebuild-same", r)
		for _, s := range r.Steps {
			if !s.Cached && !strings.Contains(s.Name, "] FROM ") {
				return fmt.Errorf("step run again with no change: %s", s.Name)
			}
		}
		if r.Digest == "" || r.Digest != digests["first-build"] {
			return fmt.Errorf("same CUE and commit, other image digest: %s, first build %s", r.Digest, digests["first-build"])
		}
		return nil
	})
	// expect checks the cache states, and that the change gives a new image
	// digest (prev is the build before this one).
	expect := func(name, marker, prev string, r builder.Result) error {
		record(name, r)
		if r.Digest == "" || r.Digest == digests[prev] {
			return fmt.Errorf("%s: the change gives the same image digest %s as %s", name, r.Digest, prev)
		}
		before, from, ok := split(r.Steps, marker)
		if !ok {
			return fmt.Errorf("no step with %q", marker)
		}
		for _, s := range before {
			if !s.Cached {
				return fmt.Errorf("step before %q was run: %s", marker, s.Name)
			}
		}
		for _, s := range from {
			if s.Cached {
				return fmt.Errorf("step from %q on was cached: %s", marker, s.Name)
			}
		}
		return nil
	}
	e.Step("rebuild-new-commit", func() error {
		id, err := shared.repo.Commit("change README", map[string]string{"README.md": "commit " + randHex(4) + "\n"})
		if err != nil {
			return err
		}
		e.Log("new commit %s", id[:12])
		r, err := build("t7c", "14.1.0")
		if err != nil {
			return err
		}
		return expect("rebuild-new-commit", "dots.git", "rebuild-same", r)
	})
	e.Step("rebuild-new-override", func() error {
		r, err := build("t7d", "14.0.3")
		if err != nil {
			return err
		}
		return expect("rebuild-new-override", "lb.toml", "rebuild-new-commit", r)
	})
	e.Step("control-step-count", func() error {
		a, b, c := counts["rebuild-same"], counts["rebuild-new-commit"], counts["rebuild-new-override"]
		if a == b && b == c {
			return fmt.Errorf("the three rebuilds give the same counts %v: the measure cannot change", a)
		}
		return nil
	})
}
