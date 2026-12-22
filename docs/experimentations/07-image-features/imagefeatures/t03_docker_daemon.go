package main

import (
	"errors"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// DockerDaemon is T3: the runtime setup of the docker sandbox.
type DockerDaemon struct{ base }

var _ = experiment.Register(&DockerDaemon{base{Info: experiment.Info{
	ID: "T3", Name: "docker-daemon", Domain: "docker",
	Description: "Proxy of experiment 03 and docker sandbox (only TCP to the proxy port): CA, daemon.json (root, 0600), cgroup v2, dockerd and its containerd as root. docker info works as agent through the docker group; versions, drivers, security options and start time recorded.",
}}})

func (x *DockerDaemon) Run(e *experiment.E) {
	var env *engineEnv
	if e.Step("start-sandbox", func() (err error) { env, err = envFor(e, "docker"); return }) != nil {
		return
	}
	e.Step("docker-info-as-agent", func() error {
		r, err := asAgent(e, env, "id && docker info --format 'server={{.ServerVersion}} storage={{.Driver}} cgroup={{.CgroupDriver}} cgroupv={{.CgroupVersion}} security={{.SecurityOptions}} proxy={{if .HTTPSProxy}}set{{end}}'", 2*time.Minute)
		if err := ok(r, err); err != nil {
			return err
		}
		if !strings.Contains(r.Stdout, "proxy=set") {
			return errors.New("docker info: the daemon has no proxy")
		}
		return nil
	})
	e.Step("versions", func() error {
		_, err := sh(e, env, "docker version --format 'client={{.Client.Version}} server={{.Server.Version}}'; docker buildx version; containerd --version; runc --version | head -1", time.Minute)
		return err
	})
}
