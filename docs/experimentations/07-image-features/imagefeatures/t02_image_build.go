package main

import (
	"fmt"
	"os"
	"slices"
	"strings"

	experiment "la-boiste/experimentations/sdk"
)

// ImageBuild is T2: build and load one image per engine.
type ImageBuild struct{ base }

var _ = experiment.Register(&ImageBuild{base{Info: experiment.Info{
	ID: "T2", Name: "image-build", Domain: "image",
	Description: "Build (BuildKit of experiment 06) and load the docker image, the podman image and the root podman image. Build time and size recorded. Each archive has the files of its engine (control) and no per-instance setting: no /etc/docker/daemon.json, no containers.conf drop-in of the agent, no proxy variable.",
}}})

func (x *ImageBuild) Run(e *experiment.E) {
	for _, engine := range []string{"docker", "podman", "podman-root"} {
		var dir, tar string
		if e.Step("generate-"+engine, func() (err error) {
			src, err := readCUE("t01_" + strings.ReplaceAll(engine, "-", "_") + ".cue")
			if err != nil {
				return err
			}
			_, dir, _, err = x.generate(engine, src)
			return err
		}) != nil {
			continue
		}
		if e.Step("build-"+engine, func() error {
			res, err := x.build(e, dir, engines[engine])
			if err != nil {
				return err
			}
			tar = res.Tar
			st, err := os.Stat(tar)
			if err != nil {
				return err
			}
			e.Measure(engine+"-build-seconds", res.Duration.Seconds(), "s")
			e.Measure(engine+"-image-bytes", float64(st.Size()), "bytes")
			return nil
		}) != nil {
			continue
		}
		e.Step("scan-"+engine, func() error {
			hits, files, err := scanArchive(tar, []string{"_proxy=", "_PROXY=", "Proxy-Authorization"})
			if err != nil {
				return err
			}
			control := map[string]string{"docker": "usr/bin/dockerd", "podman": "usr/bin/podman", "podman-root": "usr/bin/podman"}[engine]
			if !slices.Contains(files, control) {
				return fmt.Errorf("control: %s not in the layers (%d files)", control, len(files))
			}
			for _, f := range files {
				if strings.HasSuffix(f, "etc/docker/daemon.json") || strings.Contains(f, ".config/containers/containers.conf.d/") {
					return fmt.Errorf("per-instance file in the image: %s", f)
				}
			}
			e.Log("%s: %d files in the layers, %s found, proxy strings: %v", engine, len(files), control, hits)
			if len(hits) > 0 {
				return fmt.Errorf("proxy strings in the archive: %v", hits)
			}
			return nil
		})
		e.Step("load-"+engine, func() error { return load(e, tar, engines[engine]) })
	}
}
