// Package cli is the command line of the host, `la-boiste`: the root of the commands that run on the Mac, and the commands
// that drive the supervisor. Each command group lives in its own file; this file builds the tree. The agent-sandbox has
// its own command line (agent/cli).
package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/axnic/la-boiste/internal/clirun"
	"github.com/axnic/la-boiste/internal/i18n"
	"github.com/axnic/la-boiste/internal/store"
)

// The name of the binary, as the messages print it.
const hostName = "la-boiste"

// RunHost runs `la-boiste` and returns its exit code.
func RunHost(args []string, env store.Env) int {
	i18n.Init(env.Getenv)

	return clirun.Execute(newHostRoot(env), args, env)
}

// newHostRoot is the command tree of `la-boiste`: the commands that run on the Mac.
func newHostRoot(env store.Env) *cobra.Command {
	root := clirun.NewRoot(hostName, i18n.Sprintf("Drives the la-boiste agent-sandbox, its MCP servers and its supervisor from the host."))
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

// newUpCmd is `la-boiste up`: it builds and starts the agent-sandbox, through the supervisor.
func newUpCmd(env store.Env) *cobra.Command {
	var up Up

	cmd := leaf(env, "up", i18n.Sprintf("Builds and starts the agent-sandbox"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return up.Run(app)
	})
	cmd.Flags().BoolVar(&up.Upgrade, "upgrade", false, i18n.Sprintf("rebuilds the images, base images downloaded again; the binaries are built first, by mise run upgrade"))
	cmd.Flags().BoolVar(&up.Force, "force", false, i18n.Sprintf("starts even with open sessions"))

	return cmd
}

// newDownCmd is `la-boiste down`.
func newDownCmd(env store.Env) *cobra.Command {
	return leaf(env, "down", i18n.Sprintf("Stops the whole stack (volumes kept), then the supervisor"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return Down{}.Run(app)
	})
}

// newStatusCmd is `la-boiste status`.
func newStatusCmd(env store.Env) *cobra.Command {
	return leaf(env, "status", i18n.Sprintf("State of the agent-sandbox, as the supervisor sees it"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return Status{}.Run(app)
	})
}

// newWakeCmd is `la-boiste wake`: the idle timer of the supervisor.
func newWakeCmd(env store.Env) *cobra.Command {
	return leaf(env, "wake", i18n.Sprintf("Idle timer: starts the supervisor if needed and restarts its delay"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return Wake{}.Run(app)
	})
}

// newSupervisorCmd is `la-boiste supervisor run`, hidden: the detached supervisor la-boiste starts runs it.
func newSupervisorCmd(env store.Env) *cobra.Command {
	group := clirun.Group("supervisor", i18n.Sprintf("Supervisor of the agent-sandbox (started in the background by la-boiste)"))
	group.Hidden = true
	group.AddCommand(leaf(env, "run", i18n.Sprintf("Supervisor loop: API on a socket, stop when idle, port relays"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return (&SupervisorRun{}).Run(app)
	}))

	return group
}

// newSshCmd is `la-boiste ssh [HOST [PORT]]`, the ProxyCommand of the ssh configuration. The port defaults to
// BOISTE_SSH_PORT, then 2222.
func newSshCmd(env store.Env) *cobra.Command {
	var s Ssh

	cmd := &cobra.Command{
		Use:   "ssh [HOST [PORT]]",
		Short: i18n.Sprintf("Internal ssh command: opens a session, starts the agent-sandbox if needed, then relays the connection"),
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
		return fmt.Errorf("%s", i18n.Sprintf("ssh: at most two arguments, HOST and PORT"))
	}

	s.Host = "127.0.0.1"
	if len(args) >= 1 {
		s.Host = args[0]
	}

	s.Port = 2222
	if v := env.Getenv("BOISTE_SSH_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("%s", i18n.Sprintf("BOISTE_SSH_PORT is not a number: %q", v))
		}

		s.Port = p
	}

	if len(args) == 2 {
		p, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("%s", i18n.Sprintf("ssh: the port is not a number: %q", args[1]))
		}

		s.Port = p
	}

	return nil
}

// newMcpCmd is `la-boiste mcp`: add, list and remove.
func newMcpCmd(env store.Env) *cobra.Command {
	group := clirun.Group("mcp", i18n.Sprintf("Manages the MCP servers linked to the vMCP"))
	group.AddCommand(
		leaf(env, "add NAME URL", i18n.Sprintf("Adds an MCP server (by its URL) to the vMCP and restarts the vMCP"), cobra.ExactArgs(2), func(app *clirun.App, args []string) error {
			return (&McpAdd{Name: args[0], URL: args[1]}).Run(app)
		}),
		leaf(env, "list", i18n.Sprintf("Lists the mcp.json entries with their state, without changing anything"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
			return (&McpList{}).Run(app)
		}),
		leaf(env, "remove NAME", i18n.Sprintf("Removes a backend, regenerates vmcp.yaml and restarts the vMCP"), cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
			return (&McpRemove{Name: args[0]}).Run(app)
		}),
	)

	return group
}

// newRegistryCmd is `la-boiste registry`: the prefixes zot reads, and their tokens.
func newRegistryCmd(env store.Env) *cobra.Command {
	group := clirun.Group("registry", i18n.Sprintf("Manages the OCI registries the agent-sandbox can read, through zot"))

	var add RegistryAdd
	addCmd := leaf(env, "add SPEC", i18n.Sprintf("Adds a prefix"), cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
		add.Spec = args[0]
		return add.Run(app)
	})
	addCmd.Flags().StringVar(&add.Creds, "creds", "", i18n.Sprintf("token module: gcr (GCR, Artifact Registry), gh (ghcr.io, gh auth token) or static (PAT read on stdin at the first declaration, then reused; never as an argument); default: gcr for a GCR host, otherwise anonymous"))

	group.AddCommand(
		leaf(env, "list", i18n.Sprintf("Declared registries (registries section of config.json)"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
			return (&RegistryList{}).Run(app)
		}),
		addCmd,
		leaf(env, "remove SPEC", i18n.Sprintf("Removes a prefix"), cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
			return (&RegistryRemove{Spec: args[0]}).Run(app)
		}),
		leaf(env, "refresh [PREFIX]", i18n.Sprintf("Asks for the tokens now (all, or those of one host), writes credentials.json; a failure keeps the old token"), cobra.MaximumNArgs(1), func(app *clirun.App, args []string) error {
			r := &RegistryRefresh{}
			if len(args) == 1 {
				r.Prefix = args[0]
			}

			return r.Run(app)
		}),
		leaf(env, "status", i18n.Sprintf("Per host: module, whether a token was obtained, token date; never the value"), cobra.NoArgs, func(app *clirun.App, _ []string) error {
			return (&RegistryStatus{}).Run(app)
		}),
		leaf(env, "token HOST", i18n.Sprintf("Replaces the PAT of a host declared with --creds static (read on stdin, never as an argument)"), cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
			return (&RegistryToken{Host: args[0]}).Run(app)
		}),
	)

	return group
}
