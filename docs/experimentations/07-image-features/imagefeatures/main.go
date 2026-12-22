// Command imagefeatures runs the image features experimentations: a managed
// image (experiment 06) with one container engine, docker (root) or podman
// and buildah (rootless), wired at run time to the registry proxy of
// experiment 03.
package main

import experiment "la-boiste/experimentations/sdk"

func main() { experiment.Main(experiment.Config{Name: "07-image-features-imagefeatures"}) }
