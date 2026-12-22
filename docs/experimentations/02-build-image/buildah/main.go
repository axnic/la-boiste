// Command buildah runs the build-image experimentations with the buildah approach.
package main

import (
	"la-boiste/experimentations/buildimage/internal/builder"
	_ "la-boiste/experimentations/buildimage/internal/exp"
	experiment "la-boiste/experimentations/sdk"
)

func main() {
	builder.Use(newBuilder())
	experiment.Main(experiment.Config{Name: "02-build-image-buildah"})
}
