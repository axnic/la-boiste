// Command la-boiste-agent is the command line of the agent-sandbox: the image carries it, and the host runs la-boiste.
// It parses the command line and exits with the code of cli.RunAgent.
package main

import (
	"github.com/axnic/la-boiste/internal/store"
	"os"

	"github.com/axnic/la-boiste/internal/agent/cli"
)

func main() {
	os.Exit(cli.RunAgent(os.Args[1:], store.OSEnv()))
}
