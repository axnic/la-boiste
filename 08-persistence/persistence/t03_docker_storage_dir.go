package main

import (
	"fmt"

	"la-boiste/experimentations/persistence/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// DockerStorageDir is T3: the docker storage on dir volumes (virtiofs).
type DockerStorageDir struct{ base }

var _ = experiment.Register(&DockerStorageDir{base{Info: experiment.Info{
	ID: "T3", Name: "docker-storage-dir", Domain: "engine",
	Description: "/var/lib/docker on a dir volume (virtiofs). Records the storage driver of dockerd and if a container runs, or the error; if no container runs, the fallback --storage-driver=vfs is tried and recorded. dockerd must start and run a container (a start alone does not prove the storage: run 1). PASS if a container runs with the default driver or with the recorded fallback.",
}}})

func (x *DockerStorageDir) Run(e *experiment.E) {
	x.dropVolumes("t3-docker")
	var ref string
	if e.Step("image", func() (err error) { ref, err = x.image(e, "docker", "a"); return }) != nil {
		return
	}
	sb := sbSpec{name: "t3", engine: "docker", image: ref, vols: map[string]spec.Volume{
		"/var/lib/docker": {Named: "t3-docker", Kind: "dir"},
	}}
	// try starts dockerd with args and runs one container: the record of
	// one storage driver on the dir volumes.
	var env *engineEnv
	try := func(label, args string) error {
		if env != nil {
			env.close()
		}
		sb.dockerArgs = args
		var err error
		if env, err = x.start(e, sb); err != nil {
			return fmt.Errorf("%s: dockerd does not start: %s", label, trunc(mask(err.Error()), 1200))
		}
		d, err := dockerDriver(e, env)
		if err != nil {
			return err
		}
		e.Log("%s: dockerd up, driver %q", label, d)
		if err := agentOK(e, env, "docker run --rm "+hubRef+" echo lb-run-ok"); err != nil {
			return fmt.Errorf("%s: driver %q, a container does not run: %s", label, d, trunc(err.Error(), 1200))
		}
		e.Log("%s: driver %q, a container runs", label, d)
		return nil
	}
	var defaultOK bool
	e.Step("default-driver", func() error {
		err := try("default driver", "")
		defaultOK = err == nil
		e.Measure("dir-default-driver-works", b2f(defaultOK), "bool")
		if err != nil {
			e.Log("record: %v", err) // a record: the fallback step decides
		}
		return nil
	})
	e.Step("fallback-vfs", func() error {
		if defaultOK {
			e.Log("no fallback needed")
			return nil
		}
		err := try("fallback --storage-driver=vfs", "--storage-driver=vfs")
		e.Measure("dir-vfs-works", b2f(err == nil), "bool")
		return err
	})
}
