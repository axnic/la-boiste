// Command msb runs the sandbox-vm experimentations for the msb tool.
package main

import (
	experiment "la-boiste/experimentations/sdk"

	_ "la-boiste/experimentations/microsandbox/integration"
	_ "la-boiste/experimentations/microsandbox/lifecycle"
	_ "la-boiste/experimentations/microsandbox/memory"
	_ "la-boiste/experimentations/microsandbox/network"
	_ "la-boiste/experimentations/microsandbox/scenario"
)

func main() {
	experiment.Main(experiment.Config{Name: "01-sandbox-vm-msb"})
}
