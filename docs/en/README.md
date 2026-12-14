# The *la-boiste* documentation

This page is the index of the English documentation.

The documentation follows [Diátaxis](https://diataxis.fr/): one document, one type. The explanation pages are in `explanation/`. Their type describes them, not their subject.

| I want to       | Go to                                                          |
| --------------- | -------------------------------------------------------------- |
| Learn           | [tutorial/premier-demarrage.md](tutorial/premier-demarrage.md) |
| Do a task       | [how-to/](how-to/)                                             |
| Look up a value | [reference/](reference/)                                       |
| Understand      | [explanation/](explanation/)                                   |

## Learn

- [Tutorial: from clone to a first SSH session](tutorial/premier-demarrage.md)

## Do a task

- [Expose your MCP servers to the agent-sandbox](how-to/mcp.md)
- [Add a registry and refresh its credentials](how-to/registry.md)
- [Apply a dotfiles repository to the agent-sandbox](how-to/dotfiles.md)
- [Configure git in the agent-sandbox](how-to/identite-git.md)
- [Renew the SSH certificate](how-to/certificat-ssh.md)
- [Open on the host a server started in the agent-sandbox](how-to/relais-de-ports.md)
- [Set the idle timeout](how-to/delai-d-inactivite.md)
- [Update the *la-boiste*](how-to/mettre-a-jour.md)
- [Reset and uninstall](how-to/remise-a-zero-et-desinstallation.md)
- [Diagnose a problem](how-to/diagnostiquer.md)

## Look up a value

- [User CLI (`la-boiste`)](reference/cli-utilisateur.md)
- [Agent-sandbox CLI (`la-boiste-agent`)](reference/cli-agent-sandbox.md)
- [mise tasks](reference/taches-mise.md)
- [Environment variables](reference/variables-d-environnement.md)
- [compose.yaml](reference/compose.md)
- [Files read and written](reference/fichiers-d-etat.md)
- [Output of `status`](reference/statut.md)
- [User interface: common rules](reference/ux.md)
- User interface: one sheet per command
  - [`up`](reference/ux/up.md)
  - [`down`](reference/ux/down.md)
  - [`status`](reference/ux/status.md)
  - [`ssh`](reference/ux/ssh.md)
  - [`wake`](reference/ux/wake.md)
  - [`supervisor`](reference/ux/supervisor.md)
  - [`mcp`](reference/ux/mcp.md)
  - [`registry`](reference/ux/registry.md)
  - [`motd`](reference/ux/motd.md)

## Understand

### The system

- [Overview](explanation/fonctionnement.md): the components, who owns what, how a command reaches the agent-sandbox
- [Interactions between components](explanation/interactions.md): the flows, with one sequence diagram per flow
- [Agent-sandbox lifecycle](explanation/cycle-de-vie.md): states, start, stop, certificates
- [The difference between up, wake and ssh](explanation/up-wake-ssh.md): what each command does, and what it does not do

### The places

- [The agent-sandbox](explanation/lieux/agent-sandbox.md)
- [The two CLIs](explanation/lieux/cli.md)
- [The user CLI](explanation/lieux/cli-utilisateur.md)
- [The agent-sandbox CLI](explanation/lieux/cli-agent-sandbox.md)

### The components

- [guard](explanation/composants/guard.md)
- [vMCP](explanation/composants/vmcp.md)
- [registry](explanation/composants/registry.md)
- [buildkit](explanation/composants/buildkit.md)
- [supervisor](explanation/composants/superviseur.md)

## Other documents in the repository

- [Repository README](../../README.en.md)
- [Contributing](../../CONTRIBUTING.md)
- [End-to-end tests](../../tests/e2e/README.md)
- [Client overlay](../../override/README.md)
