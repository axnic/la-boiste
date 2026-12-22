package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// composeFile: one service, one named volume. The image comes through the
// registry proxy of the host (vsock), not through the egress of the VM.
const composeFile = `services:
  app:
    image: alpine:3.21
    command: ["sleep", "infinity"]
    volumes: ["data:/data"]
volumes:
  data: {}
`

// composeData is the content written in the compose volume (T5), read again
// after the rebuild (T8).
var composeData string

// Compose is T5: step 3 of the PRD plan.
type Compose struct{ base }

var _ = experiment.Register(&Compose{base{Info: experiment.Info{
	ID: "T5", Name: "compose-service-volume", Domain: "docker",
	Description: "In the Orca terminal of the worktree, the agent runs docker compose up with one service (alpine:3.21, pulled through the registry proxy over vsock) and one named volume, writes a file through the service and reads it back.",
	DependsOn:   []string{"T3"},
}}})

func (x *Compose) Run(e *experiment.E) {
	_, err := need(e)
	if err == nil && (W.orca == nil || worktree == "") {
		err = errors.New("no Orca worktree: T3 failed")
	}
	if e.Step("sandbox-and-worktree", func() error { return err }) != nil {
		return
	}
	var term string
	if e.Step("write-compose-file", func() error {
		_, err := W.ssh(e, "printf %s "+shQuote(composeFile)+" > "+worktree+"/compose.yaml", time.Minute)
		if err == nil {
			term, err = W.orca.terminal(e, worktree)
		}
		return err
	}) != nil {
		return
	}
	if e.Step("compose-up", func() error {
		start := time.Now()
		out, code, err := W.orca.run(e, &W, term, "docker compose -p e2e up -d --wait", 6*time.Minute)
		e.Measure("compose-up-first-ms", float64(time.Since(start).Milliseconds()), "ms")
		if err == nil && code != 0 {
			err = fmt.Errorf("exit %d: %s", code, trunc(out, 500))
		}
		return err
	}) != nil {
		return
	}
	composeData = "e2e-" + randHex(6)
	e.Step("write-and-read-volume", func() error {
		out, code, err := W.orca.run(e, &W, term, "docker compose -p e2e exec -T app sh -c 'echo "+composeData+" > /data/f && cat /data/f'", 2*time.Minute)
		if err == nil && (code != 0 || !strings.Contains(out, composeData)) {
			err = fmt.Errorf("exit %d: %q", code, out)
		}
		return err
	})
	e.Step("image-pulled-through-proxy", func() error {
		b := W.logTail(400)
		if !strings.Contains(b, "library/alpine") {
			return fmt.Errorf("no alpine request in the proxy log")
		}
		return nil
	})
}
