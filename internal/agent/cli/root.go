// Package cli is the command line of the agent-sandbox, `boiste-agent`: the status and the banner the shell shows,
// and `_ serve`, the gRPC server the image starts beside sshd. The image carries this binary only.
package cli

import (
	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/store"
)

// The name of the binary, as the messages print it.
const agentName = "boiste-agent"

// AgentCLI is the root of `boiste-agent`: the commands that run inside the agent-sandbox. status also runs on the host,
// where the agent is unreachable.
type AgentCLI struct {
	Status   AgentStatus   `cmd:"" help:"état de l'agent-sandbox, vu de l'intérieur"`
	Motd     Motd          `cmd:"" help:"bannière de connexion de l'agent-sandbox"`
	Internal AgentInternal `cmd:"" name:"_" hidden:"" help:"commandes internes de l'agent-sandbox"`
}

// AgentInternal groups the commands the image runs itself, not a person: `boiste-agent _ serve` starts beside sshd.
type AgentInternal struct {
	Serve Serve `cmd:"" help:"serveur gRPC de l'agent, lancé à côté de sshd"`
}

// RunAgent runs `boiste-agent` and returns its exit code.
func RunAgent(args []string, env store.Env) int {
	var cli AgentCLI
	return clirun.Run(&cli, agentName, "Outils internes de l'agent-sandbox : état, bannière, serveur de l'agent.", args, env)
}
