// Example experiments program: go run . --list ; go run . --domain demo
// Each experimentation lives in its own tN_*.go file and registers itself in
// init; this file only starts the program.
package main

import experiment "la-boiste/experimentations/sdk"

func main() {
	experiment.Main(experiment.Config{Name: "example"})
}
