// Package cli is the command line of the host, `boiste`: the root of the commands that run on the Mac, and the commands
// that drive the supervisor. Each command group lives in its own file; this file builds the tree. The agent-sandbox has
// its own command line (agent/cli).
package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/store"
)

// The name of the binary, as the messages print it.
const hostName = "boiste"

// RunHost runs `boiste` and returns its exit code.
func RunHost(args []string, env store.Env) int {
	env.P = i18n.Printer(env.Getenv)

	return clirun.Execute(newHostRoot(env), args, env)
}

// newHostRoot is the command tree of `boiste`: the commands that run on the Mac.
func newHostRoot(env store.Env) *cobra.Command {
	root := clirun.NewRoot(env.P, hostName, env.P.Sprintf("Drives the boiste agent-sandbox, its MCP servers and its supervisor from the host."))
	root.AddCommand(
		newMcpCmd(env),
		newRegistryCmd(env),
		newUpCmd(env),
		newDownCmd(env),
		newStatusCmd(env),
		newSupervisorCmd(env),
		newWakeCmd(env),
		newSshCmd(env),
	)
	attachCompletions(root)

	return root
}

// leaf is a command that takes exactly the arguments of its usage line and runs fn with them. The Action runs fn
// once the App is built.
func leaf(env store.Env, use, short string, args cobra.PositionalArgs, fn func(app *clirun.App, args []string) error) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, Args: args, RunE: clirun.Action(env, fn)}
}

// newUpCmd is `boiste up`: it builds and starts the agent-sandbox, through the supervisor.
func newUpCmd(env store.Env) *cobra.Command {
	var up Up

	cmd := leaf(env, "up", env.P.Sprintf("builds and starts the agent-sandbox"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return up.Run(app)
	})
	cmd.Flags().BoolVar(&up.Upgrade, "upgrade", false, env.P.Sprintf("rebuilds the images, base images downloaded again; the binaries are built first, by mise run upgrade"))
	cmd.Flags().BoolVar(&up.Force, "force", false, env.P.Sprintf("starts even with open sessions"))

	return cmd
}

// newDownCmd is `boiste down`.
func newDownCmd(env store.Env) *cobra.Command {
	return leaf(env, "down", env.P.Sprintf("stops the whole stack (volumes kept), then the supervisor"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return Down{}.Run(app)
	})
}

// newStatusCmd is `boiste status`.
func newStatusCmd(env store.Env) *cobra.Command {
	return leaf(env, "status", env.P.Sprintf("state of the agent-sandbox, as the supervisor sees it"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return Status{}.Run(app)
	})
}

// newWakeCmd is `boiste wake`: the idle timer of the supervisor.
func newWakeCmd(env store.Env) *cobra.Command {
	return leaf(env, "wake", env.P.Sprintf("idle timer: starts the supervisor if needed and restarts its delay"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return Wake{}.Run(app)
	})
}

// newSupervisorCmd is `boiste supervisor run`, hidden: the detached supervisor boiste starts runs it.
func newSupervisorCmd(env store.Env) *cobra.Command {
	group := clirun.Group(env.P, "supervisor", env.P.Sprintf("supervisor of the agent-sandbox (started in the background by boiste)"))
	group.Hidden = true
	group.AddCommand(leaf(env, "run", env.P.Sprintf("supervisor loop: API on a socket, stop when idle, port relays"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return (&SupervisorRun{}).Run(app)
	}))

	return group
}

// newSshCmd is `boiste ssh [HOST [PORT]]`, the ProxyCommand of the ssh configuration. The port defaults to
// BOISTE_SSH_PORT, then 2222.
func newSshCmd(env store.Env) *cobra.Command {
	var s Ssh

	cmd := &cobra.Command{
		Use:   "ssh [HOST [PORT]]",
		Short: env.P.Sprintf("internal ssh command: opens a session, starts the agent-sandbox if needed, then relays the connection"),
		Args: func(_ *cobra.Command, args []string) error {
			return sshArgs(&s, env, args)
		},
		RunE: clirun.Action(env, func(app *clirun.App, _ []string) error {
			return s.Run(app)
		}),
	}

	return cmd
}

// sshArgs sets the host and the port of ssh from its arguments. A port that is not a number is a usage error.
func sshArgs(s *Ssh, env store.Env, args []string) error {
	if len(args) > 2 {
		return fmt.Errorf("%s", env.P.Sprintf("ssh: at most two arguments, HOST and PORT"))
	}

	s.Host = "127.0.0.1"
	if len(args) >= 1 {
		s.Host = args[0]
	}

	s.Port = 2222
	if v := env.Getenv("BOISTE_SSH_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("%s", env.P.Sprintf("BOISTE_SSH_PORT is not a number: %q", v))
		}

		s.Port = p
	}

	if len(args) == 2 {
		p, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("%s", env.P.Sprintf("ssh: the port is not a number: %q", args[1]))
		}

		s.Port = p
	}

	return nil
}

// newMcpCmd is `boiste mcp`: add, list and remove.
func newMcpCmd(env store.Env) *cobra.Command {
	group := clirun.Group(env.P, "mcp", env.P.Sprintf("manages the MCP servers linked to the vMCP"))
	group.AddCommand(
		leaf(env, "add NAME URL", env.P.Sprintf("adds an MCP server (by its URL) to the vMCP and restarts the vMCP"), cobra.ExactArgs(2), func(app *clirun.App, args []string) error {
			return (&McpAdd{Name: args[0], URL: args[1]}).Run(app)
		}),
		leaf(env, "list", env.P.Sprintf("lists the mcp.json entries with their state, without changing anything"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
			return (&McpList{}).Run(app)
		}),
		leaf(env, "remove NAME", env.P.Sprintf("removes a backend, regenerates vmcp.yaml and restarts the vMCP"), cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
			return (&McpRemove{Name: args[0]}).Run(app)
		}),
	)

	return group
}

// newRegistryCmd is `boiste registry`: the prefixes zot reads, and their tokens.
func newRegistryCmd(env store.Env) *cobra.Command {
	group := clirun.Group(env.P, "registry", env.P.Sprintf("manages the OCI registries the agent-sandbox can read, through zot"))

	var add RegistryAdd
	addCmd := leaf(env, "add SPEC", env.P.Sprintf("adds a prefix"), cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
		add.Spec = args[0]
		return add.Run(app)
	})
	addCmd.Flags().StringVar(&add.Creds, "creds", "", env.P.Sprintf("token module: gcr (GCR, Artifact Registry), gh (ghcr.io, gh auth token) or static (PAT read on stdin at the first declaration, then reused; never as an argument); default: gcr for a GCR host, otherwise anonymous"))

	group.AddCommand(
		leaf(env, "list", env.P.Sprintf("declared registries (registries section of config.json)"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
			return (&RegistryList{}).Run(app)
		}),
		addCmd,
		leaf(env, "remove SPEC", env.P.Sprintf("removes a prefix"), cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
			return (&RegistryRemove{Spec: args[0]}).Run(app)
		}),
		leaf(env, "refresh [PREFIX]", env.P.Sprintf("asks for the tokens now (all, or those of one host), writes credentials.json; a failure keeps the old token"), cobra.MaximumNArgs(1), func(app *clirun.App, args []string) error {
			r := &RegistryRefresh{}
			if len(args) == 1 {
				r.Prefix = args[0]
			}

			return r.Run(app)
		}),
		leaf(env, "status", env.P.Sprintf("per host: module, whether a token was obtained, token date; never the value"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
			return (&RegistryStatus{}).Run(app)
		}),
		leaf(env, "token HOST", env.P.Sprintf("replaces the PAT of a host declared with --creds static (read on stdin, never as an argument)"), cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
			return (&RegistryToken{Host: args[0]}).Run(app)
		}),
	)

	return group
}
