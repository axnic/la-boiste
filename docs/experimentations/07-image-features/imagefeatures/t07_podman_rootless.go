package main

import (
	"errors"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// PodmanRootless is T7: podman as agent, with no root.
type PodmanRootless struct{ base }

var _ = experiment.Register(&PodmanRootless{base{Info: experiment.Info{
	ID: "T7", Name: "podman-rootless", Domain: "podman",
	Description: "Podman sandbox (drop-in of the agent, 0600, with the proxy and http_proxy = false): podman info as agent says rootless, with the storage driver, the uid map, the cgroup manager and the network command recorded; pull alpine through the proxy and run a command.",
}}})

func (x *PodmanRootless) Run(e *experiment.E) {
	var env *engineEnv
	if e.Step("start-sandbox", func() (err error) { env, err = envFor(e, "podman"); return }) != nil {
		return
	}
	e.Step("tools", func() error {
		return agentOK(e, env, "podman --version && buildah --version && command -v newuidmap && command -v newgidmap && cat /proc/self/uid_map")
	})
	e.Step("podman-info-rootless", func() error {
		r, err := asAgent(e, env, "podman info --format 'rootless={{.Host.Security.Rootless}} storage={{.Store.GraphDriverName}} cgroup={{.Host.CgroupManager}} cgroupv={{.Host.CgroupsVersion}} net={{.Host.RootlessNetworkCmd}} uidmap={{json .Host.IDMappings.UIDMap}}'", 2*time.Minute)
		if err := ok(r, err); err != nil {
			return err
		}
		if !strings.Contains(r.Stdout, "rootless=true") {
			return errors.New("podman is not rootless")
		}
		return nil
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
	e.Step("run", func() error {
		r, err := asAgent(e, env, "podman run --rm docker.io/library/"+hubRef+" sh -c 'echo lb-run-ok; id -u'", 2*time.Minute)
		if err := ok(r, err); err != nil {
			return err
		}
		if !strings.Contains(r.Stdout, "lb-run-ok") {
			return errors.New("no output of the container")
		}
		return nil
	})
	e.Step("run-no-proxy-env", func() error {
		return envProbe(e, env, "podman run", "podman run --rm docker.io/library/"+hubRef+" env", false)
	})
}
