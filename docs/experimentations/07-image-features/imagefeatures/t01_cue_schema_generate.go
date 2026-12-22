package main

import (
	"bytes"
	"fmt"
	"strings"

	"la-boiste/experimentations/imagefeatures/internal/gen"
	"la-boiste/experimentations/imagefeatures/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// CueSchemaGenerate is T1: the features block of the schema and its steps.
type CueSchemaGenerate struct{ base }

var _ = experiment.Register(&CueSchemaGenerate{base{Info: experiment.Info{
	ID: "T1", Name: "cue-schema-generate", Domain: "generator",
	Description: "features docker, podman (rootless by default) and podman with rootless: false give their Dockerfile steps, and each podman mode lacks the steps of the other, twice byte-identical; both together, empty, builder, an unknown feature, rootless on docker and a non-bool rootless are refused; the podman context holds the two wrappers (--http-proxy=false on build, bud, build-using-dockerfile, image build, buildx build), the docker context none; the context holds no proxy setting (no daemon.json, no containers.conf drop-in, no _proxy=). No VM.",
}}})

func genSpec(file string) (gen.Context, error) {
	src, err := readCUE(file)
	if err != nil {
		return nil, err
	}
	img, err := spec.Parse(src)
	if err != nil {
		return nil, err
	}
	return gen.Generate(img.Managed, ".")
}

func (x *CueSchemaGenerate) Run(e *experiment.E) {
	want := map[string][]string{
		"t01_docker.cue":      {"apk add --no-cache docker-29", "addgroup agent docker"},
		"t01_podman.cue":      {"apk add --no-cache podman buildah", "agent:100000:65536 > /etc/subuid", "/etc/containers/registries.conf", "COPY --chmod=755 lb-wrap/ /usr/local/bin/"},
		"t01_podman_root.cue": {"apk add --no-cache podman buildah", "addgroup agent podman", "ENV CONTAINER_HOST=unix:///run/podman/podman.sock", "/etc/containers/registries.conf", "COPY --chmod=755 lb-wrap/ /usr/local/bin/"},
	}
	// Each mode lacks the steps of the other one.
	notWant := map[string][]string{
		"t01_podman.cue":      {"addgroup agent podman", "CONTAINER_HOST"},
		"t01_podman_root.cue": {"/etc/subuid", "newuidmap"},
	}
	for file, ws := range want {
		e.Step("generate-"+strings.TrimSuffix(strings.TrimPrefix(file, "t01_"), ".cue"), func() error {
			a, err := genSpec(file)
			if err != nil {
				return err
			}
			b, err := genSpec(file)
			if err != nil {
				return err
			}
			df := string(a["Dockerfile"])
			if !bytes.Equal(a["Dockerfile"], b["Dockerfile"]) {
				return fmt.Errorf("two generations differ")
			}
			for _, w := range ws {
				if !strings.Contains(df, w) {
					return fmt.Errorf("Dockerfile lacks %q", w)
				}
			}
			for _, w := range notWant[file] {
				if strings.Contains(df, w) {
					return fmt.Errorf("Dockerfile holds %q of the other podman mode", w)
				}
			}
			// The wrappers: in both podman modes, none for docker.
			for _, tool := range []string{"podman", "buildah"} {
				wr, has := a["lb-wrap/"+tool]
				if has != strings.Contains(file, "podman") {
					return fmt.Errorf("lb-wrap/%s in the context: %v", tool, has)
				}
				if has && (!strings.Contains(string(wr), "real=/usr/bin/"+tool) || !strings.Contains(string(wr), "build|bud|build-using-dockerfile)") || !strings.Contains(string(wr), "image|buildx)") || strings.Count(string(wr), "--http-proxy=false") != 2) {
					return fmt.Errorf("lb-wrap/%s does not add --http-proxy=false to the build commands:\n%s", tool, wr)
				}
			}
			for name, c := range a {
				for _, bad := range []string{"daemon.json", "containers.conf.d", "_proxy=", "_PROXY="} {
					if strings.Contains(string(c), bad) {
						return fmt.Errorf("%s holds %q: a per-instance setting in the image", name, bad)
					}
				}
			}
			e.Log("%s: Dockerfile ends with:\n%s", file, df[strings.LastIndex(df[:len(df)-1], "\nRUN")+1:])
			return nil
		})
	}
	refused := map[string]string{
		"both-refused":              `image: managed: features: {docker: {}, podman: {}}`,
		"empty-refused":             `image: managed: features: {}`,
		"builder-refused":           `image: managed: features: {docker: {}, builder: "buildkit"}`,
		"unknown-refused":           `image: managed: features: k8s: {}`,
		"docker-rootless-refused":   `image: managed: features: docker: rootless: true`,
		"rootless-not-bool-refused": `image: managed: features: podman: rootless: "no"`,
	}
	for name, src := range refused {
		e.Step(name, func() error {
			if _, err := spec.Parse(src); err == nil {
				return fmt.Errorf("accepted: %s", src)
			} else {
				e.Log("%s: %s", name, trunc(strings.ReplaceAll(err.Error(), "\n", " | "), 300))
			}
			return nil
		})
	}
}
