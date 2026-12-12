// Package cli is the command line of the agent-sandbox, `boiste-agent`: the status and the banner the shell shows,
// and `_ serve`, the gRPC server the image starts beside sshd. The image carries this binary only.
package cli

import (
	"github.com/spf13/cobra"

	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/store"
)

// The name of the binary, as the messages print it.
const agentName = "boiste-agent"

// RunAgent runs `boiste-agent` and returns its exit code. status also runs on the host, where the agent is unreachable.
func RunAgent(args []string, env store.Env) int {
	env.P = i18n.Printer(env.Getenv)

	return clirun.Execute(newAgentRoot(env), args, env)
}

// newAgentRoot is the command tree of boiste-agent: the commands that run inside the agent-sandbox.
func newAgentRoot(env store.Env) *cobra.Command {
	root := clirun.NewRoot(env.P, agentName, env.P.Sprintf("Internal tools of the agent-sandbox: state, banner, agent server."))

	internal := clirun.Group(env.P, "_", env.P.Sprintf("internal commands of the agent-sandbox"))
	internal.Hidden = true
	internal.AddCommand(&cobra.Command{
		Use:   "serve",
		Short: env.P.Sprintf("gRPC server of the agent, started beside sshd"),
		Args:  cobra.NoArgs,
		RunE:  clirun.Action(env, func(app *clirun.App, _ []string) error { return Serve{}.Run(app) }),
	})

	root.AddCommand(
		&cobra.Command{
			Use:   "status",
			Short: env.P.Sprintf("state of the agent-sandbox, seen from inside"),
			Args:  cobra.NoArgs,
			RunE:  clirun.Action(env, func(app *clirun.App, _ []string) error { return AgentStatus{}.Run(app) }),
		},
		&cobra.Command{
			Use:   "motd",
			Short: env.P.Sprintf("login banner of the agent-sandbox"),
			Args:  cobra.NoArgs,
			RunE:  clirun.Action(env, func(app *clirun.App, _ []string) error { return Motd{}.Run(app) }),
		},
		internal,
	)

	return root
}
