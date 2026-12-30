package main

import (
	"fmt"

	"la-boiste/experimentations/managedimage/internal/spec"
	"la-boiste/experimentations/managedimage/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// ManagedRepo is T5: the short form managed: "<url>".
type ManagedRepo struct{ base }

var _ = experiment.Register(&ManagedRepo{base{Info: experiment.Info{
	ID: "T5", Name: "managed-repo", Domain: "image",
	Description: "The short form managed: \"<url of the fake repo>\": the tools, env, alias, apk package, dotfile and task of the repository mise.toml are in the sandbox.",
}}})

var repoChecks = [][3]string{
	{"tool-jq", "jq --version", "jq-1.7.1"},
	{"tool-ripgrep", "rg --version", "ripgrep 14.1.1"},
	{"env-from-repo", "echo $FROM_REPO", "repo-value"},
	{"alias-ll", "alias ll", "ls -la"},
	{"package-file", "command -v file", "/usr/bin/file"},
	{"dotfile-gitconfig", "cat ~/.gitconfig", "name = lb-test"},
	{"task-hello", "mise run hello", "hello-from-repo"},
}

func (x *ManagedRepo) Run(e *experiment.E) {
	var url string
	if e.Step("start-repo", func() error {
		r, err := fakeRepo()
		if err != nil {
			return err
		}
		url = r.URL()
		e.Log("fake repository at %s", url)
		return nil
	}) != nil {
		return
	}
	var dir string
	var m *spec.Managed
	if e.Step("generate", func() (err error) {
		src, err := readCUE("t05_managed_repo.cue")
		if err != nil {
			return err
		}
		m, dir, _, err = x.generate("t5", src, fmt.Sprintf("image: managed: %q", url))
		return err
	}) != nil {
		return
	}
	var v *vm.VM
	if e.Step("build-load-start", func() error {
		res, err := x.build(e, dir, "lb-mi-t5:latest", m, nil)
		if err != nil {
			return err
		}
		v, err = x.loadStart(e, res.Tar, "lb-mi-t5:latest", nil)
		return err
	}) != nil {
		return
	}
	for _, c := range repoChecks {
		check(e, v, c[0], c[1], c[2])
	}
}
