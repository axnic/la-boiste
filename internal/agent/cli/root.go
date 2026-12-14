// Package cli is the command line of the agent-sandbox, `la-boiste-agent`: the status and the banner the shell shows,
// and `_ serve`, the gRPC server the image starts beside sshd. The image carries this binary only.
package cli

import (
	"github.com/spf13/cobra"

	"github.com/axnic/la-boiste/internal/clirun"
	"github.com/axnic/la-boiste/internal/i18n"
	"github.com/axnic/la-boiste/internal/store"
)

// The name of the binary, as the messages print it.
const agentName = "la-boiste-agent"

// RunAgent runs `la-boiste-agent` and returns its exit code. status also runs on the host, where the agent is unreachable.
func RunAgent(args []string, env store.Env) int {
	i18n.Init(env.Getenv)

	return clirun.Execute(newAgentRoot(env), args, env)
}

// newAgentRoot is the command tree of la-boiste-agent: the commands that run inside the agent-sandbox.
func newAgentRoot(env store.Env) *cobra.Command {
	root := clirun.NewRoot(agentName, i18n.Sprintf("Internal tools of the agent-sandbox: state, banner, agent server."))

	internal := clirun.Group("_", i18n.Sprintf("Internal commands of the agent-sandbox"))
	internal.Hidden = true
	internal.AddCommand(&cobra.Command{
		Use:   "serve",
		Short: i18n.Sprintf("GRPC server of the agent, started beside sshd"),
		Args:  cobra.NoArgs,
		RunE:  clirun.Action(env, func(app *clirun.App, _ []string) error { return Serve{}.Run(app) }),
	})

	root.AddCommand(
		&cobra.Command{
			Use:   "status",
			Short: i18n.Sprintf("State of the agent-sandbox, seen from inside"),
			Args:  cobra.NoArgs,
			RunE:  clirun.Action(env, func(app *clirun.App, _ []string) error { return AgentStatus{}.Run(app) }),
		},
		&cobra.Command{
			Use:   "motd",
			Short: i18n.Sprintf("Login banner of the agent-sandbox"),
			Args:  cobra.NoArgs,
			RunE:  clirun.Action(env, func(app *clirun.App, _ []string) error { return Motd{}.Run(app) }),
		},
		internal,
	)

	return root
}
