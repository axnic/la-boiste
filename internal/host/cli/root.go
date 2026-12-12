// Package cli is the command line of the host, `boiste`: the Kong root of the commands that run on the Mac, and
// the commands that drive the supervisor. Each command group lives in its own file. The agent-sandbox has its own
// command line (agent/cli).
package cli

import (
	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/store"
)

// The name of the binary, as the messages print it.
const hostName = "boiste"

// CLI is the root of `boiste`: the global flags and the commands that run on the Mac.
type CLI struct {
	Mcp        Mcp        `cmd:"" help:"gère les serveurs MCP reliés au vMCP"`
	Registry   Registry   `cmd:"" help:"gère les registres OCI que l'agent-sandbox peut lire, via zot"`
	Up         Up         `cmd:"" help:"construit et démarre l'agent-sandbox"`
	Down       Down       `cmd:"" help:"arrête toute la pile (volumes conservés), puis le superviseur"`
	Status     Status     `cmd:"" help:"état de l'agent-sandbox, vu par le superviseur"`
	Supervisor Supervisor `cmd:"" hidden:"" help:"superviseur de l'agent-sandbox (lancé en arrière-plan par boiste)"`
	Wake       Wake       `cmd:"" help:"minuterie d'inactivité : démarre le superviseur au besoin et relance son délai"`
	Ssh        Ssh        `cmd:"" help:"commande interne de ssh : ouvre une session, démarre l'agent-sandbox au besoin, puis relaie la connexion"`
}

// RunHost runs `boiste` and returns its exit code.
func RunHost(args []string, env store.Env) int {
	var cli CLI
	return clirun.Run(&cli, hostName, "Pilote l'agent-sandbox de boiste, ses MCP et son superviseur depuis l'hôte.", args, env)
}
