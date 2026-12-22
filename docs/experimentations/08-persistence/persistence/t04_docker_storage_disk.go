package main

import (
	"fmt"

	experiment "la-boiste/experimentations/sdk"
)

// DockerStorageDisk is T4: the docker storage on disk volumes (ext4).
type DockerStorageDisk struct{ base }

var _ = experiment.Register(&DockerStorageDisk{base{Info: experiment.Info{
	ID: "T4", Name: "docker-storage-disk", Domain: "engine",
	Description: "/var/lib/docker on a disk volume (4G, ext4): dockerd starts with overlayfs; pull alpine through the proxy (manifest request in the proxy log: control); rebuild (image b, same volumes, new proxy, no ext4 journal replay): the image is still in the cache, and the proxy log of the new instance has no manifest request.",
}}})

func (x *DockerStorageDisk) Run(e *experiment.E) {
	x.dropVolumes("t4-docker")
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
	sb := sbSpec{name: "t4", engine: "docker", image: refA, vols: diskVols("t4")}
	var env *engineEnv
	if e.Step("start-docker", func() (err error) {
		if env, err = x.start(e, sb); err != nil {
			return err
		}
		return wantDriver(e, env, "overlayfs")
	}) != nil {
		return
	}
	if e.Step("pull-through-proxy", func() error {
		if err := agentOK(e, env, "docker pull "+hubRef); err != nil {
			return err
		}
		n := manifests(env)
		e.Log("manifest requests for alpine: %d", n)
		if n == 0 {
			return fmt.Errorf("control: no manifest request in the proxy log")
		}
		return nil
	}) != nil {
		return
	}
	if e.Step("rebuild", func() (err error) {
		if env, err = x.rebuild(e, env, sb, refB); err != nil {
			return err
		}
		return wantDriver(e, env, "overlayfs")
	}) != nil {
		return
	}
	e.Step("image-still-cached", func() error {
		return agentOK(e, env, "docker image inspect "+hubRef+" --format '{{.Id}}' && docker run --rm "+hubRef+" echo lb-run-ok")
	})
	e.Step("no-new-pull", func() error {
		if n := manifests(env); n != 0 {
			return fmt.Errorf("%d manifest requests after the rebuild", n)
		}
		return nil
	})
}

func wantDriver(e *experiment.E, env *engineEnv, want string) error {
	d, err := dockerDriver(e, env)
	if err != nil {
		return err
	}
	e.Log("docker storage driver %q", d)
	if d != want {
		return fmt.Errorf("driver %q, want %q", d, want)
	}
	return nil
}
