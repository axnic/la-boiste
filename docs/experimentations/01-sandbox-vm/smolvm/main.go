// Command smol runs the sandbox-vm experimentations for the smol tool.
package main

import (
	experiment "la-boiste/experimentations/sdk"

	_ "la-boiste/experimentations/smolvm/integration"
	_ "la-boiste/experimentations/smolvm/lifecycle"
	_ "la-boiste/experimentations/smolvm/memory"
	_ "la-boiste/experimentations/smolvm/network"
	_ "la-boiste/experimentations/smolvm/scenario"
)

func main() {
	experiment.Main(experiment.Config{Name: "01-sandbox-vm-smol"})
}
