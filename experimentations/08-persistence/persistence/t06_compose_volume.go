package main

import (
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// ComposeVolume is T6: a compose named volume survives a rebuild.
type ComposeVolume struct{ base }

var _ = experiment.Register(&ComposeVolume{base{Info: experiment.Info{
	ID: "T6", Name: "compose-volume", Domain: "engine",
	Description: "Docker storage on a disk volume. docker compose (plugin of the image): one service (alpine, sleep) with one named compose volume; a file written through the service; rebuild (image b, same volumes); compose up again: the file is in the compose volume with the same content.",
}}})

const composeFile = `services:
  s:
    image: alpine:3.21
    command: ["sleep", "3600"]
    volumes: ["data:/data"]
volumes:
  data: {}
`

func (x *ComposeVolume) Run(e *experiment.E) {
	x.dropVolumes("t6-docker")
	var refA, refB string
	if e.Step("images", func() (err error) {
		if refA, err = x.image(e, "docker", "a"); err != nil {
			return err
		}
		refB, err = x.image(e, "docker", "b")
		return err
	}) != nil {
		return
	}
	sb := sbSpec{name: "t6", engine: "docker", image: refA, vols: diskVols("t6")}
	var env *engineEnv
	if e.Step("start-docker", func() (err error) { env, err = x.start(e, sb); return }) != nil {
		return
	}
	up := "mkdir -p /tmp/lbc && printf " + shQuote(composeFile) + " > /tmp/lbc/compose.yaml && cd /tmp/lbc && docker compose -p lbps up -d --wait"
	if e.Step("compose-available", func() error { return agentOK(e, env, "docker compose version") }) != nil {
		return
	}
	if e.Step("compose-up", func() error { return agentOK(e, env, up) }) != nil {
		return
	}
	data := "lb-t6-" + randHex(4)
	if e.Step("write-data", func() error {
		return agentOK(e, env, "cd /tmp/lbc && docker compose -p lbps exec -T s sh -c 'echo "+data+" > /data/f'")
	}) != nil {
		return
	}
	if e.Step("rebuild", func() (err error) { env, err = x.rebuild(e, env, sb, refB); return }) != nil {
		return
	}
	if e.Step("compose-up-again", func() error { return agentOK(e, env, up) }) != nil {
		return
	}
	e.Step("data-present", func() error {
		r, err := asAgent(e, env, "cd /tmp/lbc && docker compose -p lbps exec -T s cat /data/f", 2*time.Minute)
		if err := ok(r, err); err != nil {
			return err
		}
		if !strings.Contains(r.Stdout, data) {
			return fmt.Errorf("compose volume content %q, want %q", strings.TrimSpace(r.Stdout), data)
		}
		return nil
	})
}
