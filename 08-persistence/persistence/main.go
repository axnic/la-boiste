// Command persistence runs the persistence experimentations: volumes
// declared in the CUE survive a rebuild of the managed image (experiment 06)
// with the container engines of experiment 07.
package main

import experiment "la-boiste/experimentations/sdk"

func main() { experiment.Main(experiment.Config{Name: "08-persistence-persistence"}) }
