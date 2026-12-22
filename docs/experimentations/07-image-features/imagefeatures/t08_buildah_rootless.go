package main

import (
	experiment "la-boiste/experimentations/sdk"
)

// BuildahRootless is T8: buildah as agent, with the proxy of the drop-in.
type BuildahRootless struct{ base }

var _ = experiment.Register(&BuildahRootless{base{Info: experiment.Info{
	ID: "T8", Name: "buildah-rootless", Domain: "podman",
	Description: "As agent: buildah build of a Dockerfile FROM alpine. Positive control first: without http_proxy = false a RUN step sees the proxy token. With it, podman 6 and buildah 1.43 still pass the proxy to builds: the image wrappers (first in PATH) add --http-proxy=false. podman build and buildah build with default flags (wrappers), and the real /usr/bin/podman and /usr/bin/buildah with --http-proxy=false, show no proxy variable and no token in RUN; the real /usr/bin/buildah without the flag leaks (control); the real /usr/bin/podman build without the flag is recorded (finding). Push to team/* accepted (written upstream), push to other/app refused by the proxy.",
}}})

func (x *BuildahRootless) Run(e *experiment.E) {
	var env *engineEnv
	if e.Step("sandbox", func() (err error) { env, err = envFor(e, "podman"); return }) != nil {
		return
	}
	if e.Step("write-context", func() error {
		return agentOK(e, env, "mkdir -p ctx && printf "+shQuote(probeDockerfile)+" > ctx/Dockerfile")
	}) != nil {
		return
	}
	e.Step("wrappers-first-in-path", func() error {
		return agentOK(e, env, "test \"$(command -v podman)\" = /usr/local/bin/podman && test \"$(command -v buildah)\" = /usr/local/bin/buildah")
	})
	pu := env.p.URL(env.gw).Reveal()
	build := "buildah build --no-cache -t lb/t8 ctx 2>&1"
	e.Step("control-run-env-without-setting", func() error {
		if err := env.v.WriteFile(bg, podmanConf, podmanDropIn(pu, false)); err != nil {
			return err
		}
		return envProbe(e, env, "control /usr/bin/buildah RUN, no setting", "/usr/bin/"+build, true)
	})
	if e.Step("set-http-proxy-false", func() error {
		return env.v.WriteFile(bg, podmanConf, podmanDropIn(pu, true))
	}) != nil {
		return
	}
	e.Step("podman-build-no-proxy-in-run-env", func() error {
		return envProbe(e, env, "podman build RUN", "podman build --no-cache -t lb/t8p ctx 2>&1", false)
	})
	e.Step("podman-build-http-proxy-false", func() error {
		// The real binary: the flag alone, no wrapper.
		return envProbe(e, env, "/usr/bin/podman build --http-proxy=false RUN", "/usr/bin/podman build --no-cache --http-proxy=false -t lb/t8p ctx 2>&1", false)
	})
	// Default flags: through the wrappers of the image.
	e.Step("buildah-build-no-proxy-in-run-env", func() error {
		return envProbe(e, env, "buildah build RUN", build, false)
	})
	e.Step("control-real-buildah-leaks", func() error {
		return envProbe(e, env, "control /usr/bin/buildah RUN, with the setting (podman 6 bug)", "/usr/bin/buildah build --no-cache -t lb/t8 ctx 2>&1", true)
	})
	e.Step("buildah-build-http-proxy-false", func() error {
		return envProbe(e, env, "/usr/bin/buildah build --http-proxy=false RUN", "/usr/bin/buildah build --no-cache --http-proxy=false -t lb/t8 ctx 2>&1", false)
	})
	// Finding, not a check (as T11): does the real podman build leak too?
	e.Step("record-real-podman-with-setting", func() error {
		_, seen, err := envSeen(e, env, "/usr/bin/podman build RUN, with the setting", agentCmd("/usr/bin/podman build --no-cache -t lb/t8p ctx 2>&1"))
		if err != nil {
			return err
		}
		e.Measure("rootless-podman-build-leaks-without-wrapper", b2f(seen), "bool")
		return nil
	})
	e.Step("push-inside-glob", func() error {
		return pushCheck(e, env, "buildah push lb/t8 docker://push.example.com/team/built:v1", true)
	})
	e.Step("push-outside-glob-refused", func() error {
		return pushCheck(e, env, "buildah push lb/t8 docker://push.example.com/other/app:v1", false)
	})
}
