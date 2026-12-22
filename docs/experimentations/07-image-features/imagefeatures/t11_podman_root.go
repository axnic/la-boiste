package main

import (
	"errors"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// PodmanRoot is T11: podman with rootless: false. The podman service runs
// as root; the agent is a remote client through the socket of the podman
// group; buildah runs as root.
type PodmanRoot struct{ base }

var _ = experiment.Register(&PodmanRoot{base{Info: experiment.Info{
	ID: "T11", Name: "podman-root", Domain: "podman",
	Description: "Podman image with rootless: false. As agent (podman group, CONTAINER_HOST): podman info says rootless=false and remote; pull through the proxy, run, no proxy variable in the container. Builds: positive control without http_proxy = false (podman build and buildah as root see the token); with it, the real binaries (no wrapper) are recorded: does the root mode leak? (experiment 03, as root, saw no leak). The wrappers (default flags) must show no token. Push to team/* accepted, to other/app refused.",
}}})

func (x *PodmanRoot) Run(e *experiment.E) {
	var env *engineEnv
	if e.Step("start-sandbox", func() (err error) { env, err = envFor(e, "podman-root"); return }) != nil {
		return
	}
	e.Step("podman-info-root-remote", func() error {
		r, err := asAgent(e, env, "id && echo $CONTAINER_HOST && podman --version && podman info --format 'rootless={{.Host.Security.Rootless}} remote={{.Host.ServiceIsRemote}} storage={{.Store.GraphDriverName}} cgroup={{.Host.CgroupManager}}'", 2*time.Minute)
		if err := ok(r, err); err != nil {
			return err
		}
		if !strings.Contains(r.Stdout, "rootless=false") || !strings.Contains(r.Stdout, "remote=true") {
			return errors.New("podman of the agent is not a remote client of a root service")
		}
		return nil
	})
	e.Step("buildah-agent-denied", func() error {
		_, err := agentFails(e, env, "/usr/bin/buildah images")
		return err
	})
	e.Step("pull-through-proxy", func() error {
		if err := agentOK(e, env, "podman pull docker.io/library/"+hubRef); err != nil {
			return err
		}
		if !strings.Contains(env.proxyLog(), "path=/v2/library/alpine/manifests/") {
			return errors.New("the proxy log shows no pull of library/alpine")
		}
		return nil
	})
	e.Step("run-no-proxy-env", func() error {
		return envProbe(e, env, "podman run (remote)", "podman run --rm docker.io/library/"+hubRef+" env", false)
	})
	if e.Step("write-context", func() error {
		return agentOK(e, env, "mkdir -p ctx && printf "+shQuote(probeDockerfile)+" > ctx/Dockerfile")
	}) != nil {
		return
	}
	podmanBuild := "build --no-cache -t lb/t11p ctx 2>&1"
	buildahBuild := "build --no-cache -t lb/t11b /home/agent/ctx 2>&1"
	setConf := func(hide bool) error { return setRootConf(e, env, hide) }
	e.Step("control-without-setting", func() error {
		if err := setConf(false); err != nil {
			return err
		}
		if err := envProbe(e, env, "control /usr/bin/podman build (remote), no setting", "/usr/bin/podman "+podmanBuild, true); err != nil {
			return err
		}
		return probe(e, env, "control /usr/bin/buildah build as root, no setting", asRootConf("/usr/bin/buildah "+buildahBuild), true)
	})
	if e.Step("set-http-proxy-false", func() error { return setConf(true) }) != nil {
		return
	}
	// Finding, not a check: does the bug of T8 exist in root mode?
	e.Step("record-real-binaries-with-setting", func() error {
		_, ps, err := envSeen(e, env, "/usr/bin/podman build (remote), with the setting", agentCmd("/usr/bin/podman "+podmanBuild))
		if err != nil {
			return err
		}
		_, bs, err := envSeen(e, env, "/usr/bin/buildah build as root, with the setting", asRootConf("/usr/bin/buildah "+buildahBuild))
		if err != nil {
			return err
		}
		e.Log("root mode with http_proxy = false and no wrapper: podman build leaks=%v, buildah build leaks=%v", ps, bs)
		e.Measure("root-podman-build-leaks-without-wrapper", b2f(ps), "bool")
		e.Measure("root-buildah-build-leaks-without-wrapper", b2f(bs), "bool")
		return nil
	})
	e.Step("podman-build-wrapper-no-proxy", func() error {
		return envProbe(e, env, "podman build (wrapper, remote)", "podman "+podmanBuild, false)
	})
	e.Step("buildah-build-wrapper-no-proxy", func() error {
		return probe(e, env, "buildah build (wrapper) as root", asRootConf("buildah "+buildahBuild), false)
	})
	e.Step("push-inside-glob", func() error {
		return pushCheck(e, env, "podman push lb/t11p push.example.com/team/root:v1", true)
	})
	e.Step("push-outside-glob-refused", func() error {
		return pushCheck(e, env, "podman push lb/t11p push.example.com/other/app:v1", false)
	})
}
