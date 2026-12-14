// Command la-boiste is the host command line: it runs on the Mac, and the agent-sandbox runs la-boiste-agent. It parses
// the command line and exits with the code of cli.RunHost.
package main

import (
	"github.com/axnic/la-boiste/internal/store"
	"os"

	"github.com/axnic/la-boiste/internal/host/cli"
)

func main() {
	os.Exit(cli.RunHost(os.Args[1:], store.OSEnv()))
}
