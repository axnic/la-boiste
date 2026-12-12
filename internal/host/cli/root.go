// Package cli is the command line of the host, `boiste`: the root of the commands that run on the Mac, and the commands
// that drive the supervisor. Each command group lives in its own file; this file builds the tree. The agent-sandbox has
// its own command line (agent/cli).
package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/store"
)

// The name of the binary, as the messages print it.
const hostName = "boiste"

// RunHost runs `boiste` and returns its exit code.
func RunHost(args []string, env store.Env) int {
	return clirun.Execute(newHostRoot(env), args, env)
}

// newHostRoot is the command tree of `boiste`: the commands that run on the Mac.
func newHostRoot(env store.Env) *cobra.Command {
	root := clirun.NewRoot(hostName, "Pilote l'agent-sandbox de boiste, ses MCP et son superviseur depuis l'hôte.")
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

	cmd := leaf(env, "up", "construit et démarre l'agent-sandbox", cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return up.Run(app)
	})
	cmd.Flags().BoolVar(&up.Upgrade, "upgrade", false, "reconstruit les images, images de base retéléchargées ; les binaires se font avant, par mise run upgrade")
	cmd.Flags().BoolVar(&up.Force, "force", false, "lance malgré les sessions ouvertes")

	return cmd
}

// newDownCmd is `boiste down`.
func newDownCmd(env store.Env) *cobra.Command {
	return leaf(env, "down", "arrête toute la pile (volumes conservés), puis le superviseur", cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return Down{}.Run(app)
	})
}

// newStatusCmd is `boiste status`.
func newStatusCmd(env store.Env) *cobra.Command {
	return leaf(env, "status", "état de l'agent-sandbox, vu par le superviseur", cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return Status{}.Run(app)
	})
}

// newWakeCmd is `boiste wake`: the idle timer of the supervisor.
func newWakeCmd(env store.Env) *cobra.Command {
	return leaf(env, "wake", "minuterie d'inactivité : démarre le superviseur au besoin et relance son délai", cobra.NoArgs, func(app *clirun.App, _ []string) error {
		return Wake{}.Run(app)
	})
}

// newSupervisorCmd is `boiste supervisor run`, hidden: the detached supervisor boiste starts runs it.
func newSupervisorCmd(env store.Env) *cobra.Command {
	group := clirun.Group("supervisor", "superviseur de l'agent-sandbox (lancé en arrière-plan par boiste)")
	group.Hidden = true
	group.AddCommand(leaf(env, "run", "boucle du superviseur : API sur socket, arrêt sur inactivité, relais de ports", cobra.NoArgs, func(app *clirun.App, _ []string) error {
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
		Short: "commande interne de ssh : ouvre une session, démarre l'agent-sandbox au besoin, puis relaie la connexion",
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
		return fmt.Errorf("ssh : au plus deux arguments, HOST et PORT")
	}

	s.Host = "127.0.0.1"
	if len(args) >= 1 {
		s.Host = args[0]
	}

	s.Port = 2222
	if v := env.Getenv("BOISTE_SSH_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("BOISTE_SSH_PORT n'est pas un nombre : %q", v)
		}

		s.Port = p
	}

	if len(args) == 2 {
		p, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("ssh : le port n'est pas un nombre : %q", args[1])
		}

		s.Port = p
	}

	return nil
}

// newMcpCmd is `boiste mcp`: add, list and remove.
func newMcpCmd(env store.Env) *cobra.Command {
	group := clirun.Group("mcp", "gère les serveurs MCP reliés au vMCP")
	group.AddCommand(
		leaf(env, "add NAME URL", "ajoute un serveur MCP (par son URL) au vMCP et redémarre le vMCP", cobra.ExactArgs(2), func(app *clirun.App, args []string) error {
			return (&McpAdd{Name: args[0], URL: args[1]}).Run(app)
		}),
		leaf(env, "list", "liste les entrées de mcp.json avec leur état, sans rien modifier", cobra.NoArgs, func(app *clirun.App, _ []string) error {
			return (&McpList{}).Run(app)
		}),
		leaf(env, "remove NAME", "retire un backend, régénère vmcp.yaml et redémarre le vMCP", cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
			return (&McpRemove{Name: args[0]}).Run(app)
		}),
	)

	return group
}

// newRegistryCmd is `boiste registry`: the prefixes zot reads, and their tokens.
func newRegistryCmd(env store.Env) *cobra.Command {
	group := clirun.Group("registry", "gère les registres OCI que l'agent-sandbox peut lire, via zot")

	var add RegistryAdd
	addCmd := leaf(env, "add SPEC", "ajoute un préfixe", cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
		add.Spec = args[0]
		return add.Run(app)
	})
	addCmd.Flags().StringVar(&add.Creds, "creds", "", "module de tokens : gcr (GCR, Artifact Registry), gh (ghcr.io, gh auth token) ou static (PAT lu sur stdin à la première déclaration, puis réutilisé ; jamais en argument) ; défaut : gcr pour un hôte GCR, sinon anonyme")

	group.AddCommand(
		leaf(env, "list", "registres déclarés (section registries de config.json)", cobra.NoArgs, func(app *clirun.App, _ []string) error {
			return (&RegistryList{}).Run(app)
		}),
		addCmd,
		leaf(env, "remove SPEC", "retire un préfixe", cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
			return (&RegistryRemove{Spec: args[0]}).Run(app)
		}),
		leaf(env, "refresh [PREFIX]", "redemande les tokens maintenant (tous, ou ceux d'un hôte), écrit credentials.json ; un échec garde l'ancien token", cobra.MaximumNArgs(1), func(app *clirun.App, args []string) error {
			r := &RegistryRefresh{}
			if len(args) == 1 {
				r.Prefix = args[0]
			}

			return r.Run(app)
		}),
		leaf(env, "status", "par hôte : module, token obtenu ou non, date du token ; jamais la valeur", cobra.NoArgs, func(app *clirun.App, _ []string) error {
			return (&RegistryStatus{}).Run(app)
		}),
		leaf(env, "token HOST", "remplace le PAT d'un hôte déclaré avec --creds static (lu sur stdin, jamais en argument)", cobra.ExactArgs(1), func(app *clirun.App, args []string) error {
			return (&RegistryToken{Host: args[0]}).Run(app)
		}),
	)

	return group
}
