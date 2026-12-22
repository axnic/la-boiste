package main

import (
	"errors"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// DockerPullRun is T4: pull through the proxy and run, as agent.
type DockerPullRun struct{ base }

var _ = experiment.Register(&DockerPullRun{base{Info: experiment.Info{
	ID: "T4", Name: "docker-pull-run", Domain: "docker",
	Description: "As agent: docker pull alpine (Docker Hub, anonymous) through the proxy (the proxy log shows it), docker run of a command; the state of the default bridge network is recorded.",
}}})

func (x *DockerPullRun) Run(e *experiment.E) {
	var env *engineEnv
	if e.Step("sandbox", func() (err error) { env, err = envFor(e, "docker"); return }) != nil {
		return
	}
	e.Step("pull-through-proxy", func() error {
		if err := agentOK(e, env, "docker pull "+hubRef); err != nil {
			return err
		}
		if !strings.Contains(env.proxyLog(), "path=/v2/library/alpine/manifests/") {
			return errors.New("the proxy log shows no pull of library/alpine")
		}
		return nil
	})
	e.Step("run", func() error {
		r, err := asAgent(e, env, "docker run --rm "+hubRef+" echo lb-run-ok", 2*time.Minute)
		if err := ok(r, err); err != nil {
			return err
		}
		if !strings.Contains(r.Stdout, "lb-run-ok") {
			return errors.New("no output of the container")
		}
		return nil
	})
	e.Step("bridge-network-state", func() error {
		r, err := asAgent(e, env, "docker run --rm "+hubRef+" ip -o -4 addr show eth0", 2*time.Minute)
		if err != nil {
			return err
		}
		e.Measure("bridge-works", b2f(r.Code == 0 && strings.Contains(r.Stdout, "inet ")), "bool")
		return nil
	})
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
