package main

import (
	experiment "la-boiste/experimentations/sdk"
)

// DockerBuild is T5: docker build (BuildKit of dockerd) as agent.
type DockerBuild struct{ base }

var _ = experiment.Register(&DockerBuild{base{Info: experiment.Info{
	ID: "T5", Name: "docker-build", Domain: "docker",
	Description: "As agent: docker build (BuildKit) of a Dockerfile FROM alpine; a RUN step and docker run print their environment: no proxy variable and no proxy token in it.",
}}})

// probeDockerfile prints the environment of a RUN step.
const probeDockerfile = "FROM " + hubRef + "\nRUN env; echo lbdone\n"

func (x *DockerBuild) Run(e *experiment.E) {
	var env *engineEnv
	if e.Step("sandbox", func() (err error) { env, err = envFor(e, "docker"); return }) != nil {
		return
	}
	if e.Step("write-context", func() error {
		return agentOK(e, env, "mkdir -p ctx && printf "+shQuote(probeDockerfile)+" > ctx/Dockerfile")
	}) != nil {
		return
	}
	e.Step("build-run-env", func() error {
		return envProbe(e, env, "docker build RUN", "docker build --no-cache --progress=plain -t lb/t5 ctx", false)
	})
	e.Step("run-env", func() error {
		return envProbe(e, env, "docker run", "docker run --rm lb/t5 env", false)
	})
}
