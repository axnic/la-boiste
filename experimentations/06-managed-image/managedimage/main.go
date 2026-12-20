// Command managedimage runs the managed image experimentations: a CUE
// template becomes a generated Dockerfile and mise override, BuildKit (the
// builder of experiment 02, in a micro-VM) builds it, microsandbox loads it
// and starts a sandbox from it.
package main

import experiment "la-boiste/experimentations/sdk"

func main() { experiment.Main(experiment.Config{Name: "06-managed-image-managedimage"}) }
