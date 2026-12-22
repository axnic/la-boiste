package main

import (
	"errors"
	"path/filepath"

	"la-boiste/experimentations/managedimage/internal/spec"
	"la-boiste/experimentations/managedimage/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// DockerfileContext is T3: image: dockerfile with a context directory.
type DockerfileContext struct{ base }

var _ = experiment.Register(&DockerfileContext{base{Info: experiment.Info{
	ID: "T3", Name: "dockerfile-context", Domain: "image",
	Description: "image: dockerfile with a context directory (COPY and RUN). Build with the builder, load, start: the file and the marker are in the sandbox.",
}}})

func (x *DockerfileContext) Run(e *experiment.E) {
	var dir string
	if e.Step("write-context", func() error {
		src, err := readCUE("t03_dockerfile_context.cue")
		if err != nil {
			return err
		}
		img, err := spec.Parse(src)
		if err != nil {
			return err
		}
		if img.Dockerfile == nil || img.Dockerfile.File != "Dockerfile" {
			return errors.New("dockerfile form not decoded")
		}
		dir = filepath.Join("testdata", img.Dockerfile.Path)
		return nil
	}) != nil {
		return
	}
	var tar string
	if e.Step("build-load", func() error {
		res, err := x.build(e, dir, "lb-mi-t3:latest", nil, nil)
		tar = res.Tar
		return err
	}) != nil {
		return
	}
	var v *vm.VM
	if e.Step("start", func() (err error) {
		v, err = x.loadStart(e, tar, "lb-mi-t3:latest", nil)
		return err
	}) != nil {
		return
	}
	e.Step("file-present", func() error {
		r, err := v.Exec(bg, "cat /opt/lb/hello.txt /opt/lb/marker", 6e10)
		if err != nil {
			return err
		}
		e.Log("files: %q", r.Out())
		if r.Out() != "hello-from-context\nmarker-from-run" {
			return errors.New("wrong content")
		}
		return nil
	})
}
