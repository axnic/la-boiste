# About the two CLIs

Two binaries share the work: `la-boiste` on the host, `la-boiste-agent` in the agent-sandbox. This page explains why there are two.

## Two binaries for two roles

| Binary         | Source             | Where it runs | Commands                                                                            |
| -------------- | ------------------ | ------------- | ----------------------------------------------------------------------------------- |
| `la-boiste`       | `cmd/la-boiste`       | host          | `up`, `down`, `status`, `mcp`, `registry`, `ssh`, `wake`, and `supervisor` (hidden) |
| `la-boiste-agent` | `cmd/la-boiste-agent` | agent-sandbox | `status`, `motd`, and `_` (hidden, `_ serve`)                                       |

`mise run build` builds both in `bin/`. `mise run upgrade` starts with that.

The agent-sandbox image only contains `la-boiste-agent`, in `/usr/local/bin/la-boiste-agent`. The agent-sandbox therefore embeds no command that drives Docker or the host.

The `mise` tasks (`install`, `upgrade`, `dotfiles:set`, `dotfiles:unset`, and the others) are not `la-boiste` commands. See the [mise tasks reference](../../reference/taches-mise.md).

## A command that does not exist in a binary

Each binary only contains its own commands. That is what separates the two places.

- A host command run in the agent-sandbox is an unknown command: exit code 2.
- `motd` run with `la-boiste` is an unknown command: code 2.
- `la-boiste-agent status` run on the host does not find the agent server. It prints `agent unreachable` and exits with code 1.

There is no place test by environment variable or by machine name.

The agent-sandbox security rests on what it does not hold. It does not rest on what the binary agrees to do. See [About the agent-sandbox](agent-sandbox.md).

## Two points of view on the same state

Each CLI sees what its machine sees.

- `la-boiste` acts. It writes the configuration, drives Docker, holds the registry tokens.
- `la-boiste-agent` observes. It reads what the agent server reports from the inside. It has neither Docker access nor host access.

`status` exists in both places, with a different point of view:

- on the host: the stack state, as seen by the supervisor;
- in the agent-sandbox: what the agent-sandbox sees of itself.

## What the CLIs do not do, and why

- `la-boiste-agent` fixes nothing. A fix touches Docker or the host, which the agent-sandbox must not reach. It is done from the host. An agent can therefore diagnose without being able to give itself new rights.
- No CLI places a token in the agent-sandbox.
- No CLI starts the owner's MCPs.
- No CLI installs a service at host login and none calls `launchctl`. Everything that runs in the background starts from the command line.

## Going further

- [About the user CLI](cli-utilisateur.md)
- [About the agent-sandbox CLI](cli-agent-sandbox.md)
- Reference: [user CLI](../../reference/cli-utilisateur.md), [agent-sandbox CLI](../../reference/cli-agent-sandbox.md)
- [About the supervisor](../composants/superviseur.md)
- [About the agent-sandbox](agent-sandbox.md)
- Tutorial: [First start](../../tutorial/premier-demarrage.md)
