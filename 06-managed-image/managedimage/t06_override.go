package main

import (
	"fmt"
	"strings"

	"la-boiste/experimentations/managedimage/internal/spec"
	"la-boiste/experimentations/managedimage/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// Override is T6: a repository and an override.
type Override struct{ base }

var _ = experiment.Register(&Override{base{Info: experiment.Info{
	ID: "T6", Name: "override", Domain: "image",
	Description: "A repository and an override (ripgrep 14.1.0 over 14.1.1, EDITOR, alias ll): the override wins, the other values of the repository stay.",
}}})

// overrideCUE is the spec of T6 and T7: t06_override.cue, the URL of the
// fake repository, and the ripgrep version if rg is not empty.
func overrideCUE(url, rg string) ([]string, error) {
	src, err := readCUE("t06_override.cue")
	if err != nil {
		return nil, err
	}
	srcs := []string{src, fmt.Sprintf("image: managed: repo: url: %q", url)}
	if rg != "" {
		srcs = append(srcs, fmt.Sprintf("image: managed: override: tools: ripgrep: %q", rg))
	}
	return srcs, nil
}

func (x *Override) Run(e *experiment.E) {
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
	var dir string
	var m *spec.Managed
	if e.Step("generate", func() (err error) {
		srcs, err := overrideCUE(url, "")
		if err != nil {
			return err
		}
		m, dir, _, err = x.generate("t6", srcs...)
		return err
	}) != nil {
		return
	}
	var v *vm.VM
	if e.Step("build-load-start", func() error {
		res, err := x.build(e, dir, "lb-mi-t6:latest", m, nil)
		if err != nil {
			return err
		}
		v, err = x.loadStart(e, res.Tar, "lb-mi-t6:latest", nil)
		return err
	}) != nil {
		return
	}
	e.Step("override-wins", func() error {
		r, err := agent(v, `rg --version | head -1; echo "EDITOR=$EDITOR"; alias ll`)
		if err != nil {
			return err
		}
		e.Log("override values: %s", lastLines(r.Stdout, 3))
		for _, w := range []string{"ripgrep 14.1.0", "EDITOR=nano", "ll='ls -l'"} {
			if !containsLine(r.Stdout, w) {
				return fmt.Errorf("override not applied: want %q in %q", w, r.Stdout)
			}
		}
		return nil
	})
	e.Step("repo-values-stay", func() error {
		r, err := agent(v, `jq --version; echo "FROM_REPO=$FROM_REPO"`)
		if err != nil {
			return err
		}
		e.Log("repository values: %s", lastLines(r.Stdout, 2))
		for _, w := range []string{"jq-1.7.1", "FROM_REPO=repo-value"} {
			if !containsLine(r.Stdout, w) {
				return fmt.Errorf("repository value lost: want %q in %q", w, r.Stdout)
			}
		}
		return nil
	})
}

// containsLine is true when a line of s starts with w.
func containsLine(s, w string) bool {
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, w) {
			return true
		}
	}
	return false
}
