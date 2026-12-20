package main

import (
	"errors"

	experiment "la-boiste/experimentations/sdk"
)

// RebuildNewImage is T2: the volumes survive a rebuild with a new image.
type RebuildNewImage struct{ base }

var _ = experiment.Register(&RebuildNewImage{base{Info: experiment.Info{
	ID: "T2", Name: "rebuild-new-image", Domain: "persistence",
	Description: "Image A (docker image, version a), dir volumes on /home/agent/work and /home/agent/.claude (owner agent). Files written as agent in the volumes, and as root in /home/agent, /etc and /opt. Image B (A plus the package jq), sandbox removed (not the volumes) and created from B: the volume files are intact with owner agent, the files outside are gone, jq is there (and not in A: control).",
}}})

func (x *RebuildNewImage) Run(e *experiment.E) {
	x.dropVolumes("work", "claude")
	var refA, refB string
	if e.Step("generate-build-load-a", func() (err error) { refA, err = x.image(e, "docker", "a"); return }) != nil {
		return
	}
	src, err := readCUE("t02_rebuild.cue")
	if err != nil {
		e.Step("volumes", func() error { return err })
		return
	}
	v, err := vols(src)
	if err != nil {
		e.Step("volumes", func() error { return err })
		return
	}
	sb := sbSpec{name: "t2", image: refA, vols: v}
	var env *engineEnv
	if e.Step("start-a", func() (err error) {
		if env, err = x.start(e, sb); err != nil {
			return err
		}
		if root(e, env, "! command -v jq") != nil {
			return errors.New("control: jq already in image A")
		}
		return nil
	}) != nil {
		return
	}
	work, claude := "lb-t2-work-"+randHex(4), "lb-t2-claude-"+randHex(4)
	if e.Step("write-in-volumes", func() error {
		if err := agentOK(e, env, "echo "+work+" > work/t2.txt && echo "+claude+" > .claude/t2.txt"); err != nil {
			return err
		}
		if err := fileIs(e, env, "/home/agent/work/t2.txt", work, "agent"); err != nil {
			return err
		}
		return fileIs(e, env, "/home/agent/.claude/t2.txt", claude, "agent")
	}) != nil {
		return
	}
	outside := []string{"/home/agent/t2-out.txt", "/etc/t2-out.txt", "/opt/t2-out.txt"}
	if e.Step("write-outside", func() error {
		return root(e, env, "for f in "+outside[0]+" "+outside[1]+" "+outside[2]+"; do echo out > $f; done && ls -l "+outside[0]+" "+outside[1]+" "+outside[2])
	}) != nil {
		return
	}
	if e.Step("build-load-b", func() (err error) { refB, err = x.image(e, "docker", "b"); return }) != nil {
		return
	}
	if e.Step("recreate-same-volumes", func() (err error) { env, err = x.rebuild(e, env, sb, refB); return }) != nil {
		return
	}
	e.Step("volume-files-intact", func() error {
		if err := fileIs(e, env, "/home/agent/work/t2.txt", work, "agent"); err != nil {
			return err
		}
		return fileIs(e, env, "/home/agent/.claude/t2.txt", claude, "agent")
	})
	e.Step("outside-files-gone", func() error { return absent(e, env, outside...) })
	e.Step("image-b-change-present", func() error { return root(e, env, "command -v jq && jq --version") })
}
