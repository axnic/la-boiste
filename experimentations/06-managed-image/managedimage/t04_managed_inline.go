package main

import (
	"errors"

	"la-boiste/experimentations/managedimage/internal/spec"
	"la-boiste/experimentations/managedimage/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// ManagedInline is T4: a full spec with no repository.
type ManagedInline struct{ base }

var _ = experiment.Register(&ManagedInline{base{Info: experiment.Info{
	ID: "T4", Name: "managed-inline", Domain: "image",
	Description: "A full managed spec with no repository (t04_managed_inline.cue): build, load, start. Every item is present in zsh -i as agent. Build time and image size recorded.",
}}})

// inlineChecks are the checks of the T4 spec: name, command, expected text.
var inlineChecks = [][3]string{
	{"runtime-node", "node --version", "v24."},
	{"tool-jq", "jq --version", "jq-1.7.1"},
	{"tool-ripgrep", "rg --version", "ripgrep 14.1.1"},
	{"harness-claude", "claude --version", "Claude Code"},
	{"package-tree", "command -v tree", "/usr/bin/tree"},
	{"alias", "alias ll", "ls -la"},
	{"env", "echo $LB_INLINE", "inline-value"},
	{"task", "mise run hello", "hello-from-inline"},
	{"shell-zsh", "grep '^agent:' /etc/passwd", "/bin/zsh"},
	{"known-host", "cat /etc/ssh/ssh_known_hosts", "github.com ssh-ed25519"},
	{"dotfile", "cat ~/.vimrc", "set number"},
}

func (x *ManagedInline) Run(e *experiment.E) {
	var dir string
	var m *spec.Managed
	if e.Step("generate", func() error {
		src, err := readCUE("t04_managed_inline.cue")
		if err != nil {
			return err
		}
		m, dir, _, err = x.generate("t4", src)
		return err
	}) != nil {
		return
	}
	var tar string
	if e.Step("build-load", func() error {
		res, err := x.build(e, dir, "lb-mi-t4:latest", m, nil)
		if err != nil {
			return err
		}
		tar = res.Tar
		e.Measure("build-seconds", res.Duration.Seconds(), "s")
		e.Measure("image-bytes", float64(imageSize(tar)), "bytes")
		return nil
	}) != nil {
		return
	}
	var v *vm.VM
	if e.Step("start", func() (err error) {
		v, err = x.loadStart(e, tar, "lb-mi-t4:latest", nil)
		return err
	}) != nil {
		return
	}
	for _, c := range inlineChecks {
		check(e, v, c[0], c[1], c[2])
	}
	e.Step("control-missing-fails", func() error {
		r, err := agent(v, "kubectl version --client")
		if err != nil {
			return err
		}
		if r.Code == 0 {
			return errors.New("kubectl is not in the spec but the check passes: a check cannot fail")
		}
		e.Log("kubectl (not in the spec): exit %d", r.Code)
		return nil
	})
}
