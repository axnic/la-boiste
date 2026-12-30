package main

import (
	experiment "la-boiste/experimentations/sdk"
)

// DockerPush is T6: push inside and outside the glob, as agent.
type DockerPush struct{ base }

var _ = experiment.Register(&DockerPush{base{Info: experiment.Info{
	ID: "T6", Name: "docker-push", Domain: "docker",
	Description: "As agent, no docker login: pull of the configured registry (the proxy adds the host credential); push to push.example.com/team/app is accepted (written upstream); push to push.example.com/other/app is refused by the proxy (matches no push glob, no write upstream).",
}}})

// localImage makes a small new image without any registry.
const localImage = "mkdir -p /tmp/lbroot && head -c 4096 /dev/urandom > /tmp/lbroot/data && tar -C /tmp/lbroot -c . | docker import - "

func (x *DockerPush) Run(e *experiment.E) {
	var env *engineEnv
	if e.Step("sandbox", func() (err error) { env, err = envFor(e, "docker"); return }) != nil {
		return
	}
	e.Step("pull-configured-registry", func() error { return agentOK(e, env, "docker pull push.example.com/team/app:v1") })
	e.Step("push-inside-glob", func() error {
		return pushCheck(e, env, localImage+"push.example.com/team/pushed:v1 && docker push push.example.com/team/pushed:v1", true)
	})
	e.Step("push-outside-glob-refused", func() error {
		return pushCheck(e, env, localImage+"push.example.com/other/app:v1 >/dev/null && docker push push.example.com/other/app:v1", false)
	})
}
