# About the user CLI

The user CLI is `la-boiste`, the binary the owner runs on the host to start, stop and tune the agent-sandbox. This page explains its role and its choices. The commands are in the [reference](../../reference/cli-utilisateur.md).

## The role

The agent-sandbox has no credentials and fixes nothing by itself. Everything that touches its life goes through a tool on the owner's side. `la-boiste` is that tool.

Its commands fall into three families:

| Family                      | Commands                                                                                                                                         |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| keep it running             | `up`, `down`, `status`                                                                                                                           |
| link what the owner exposes | `mcp add`, `mcp list`, `mcp remove`, `registry list`, `registry add`, `registry remove`, `registry refresh`, `registry status`, `registry token` |
| internal, started by ssh    | `ssh`, `wake`, `supervisor run` (hidden)                                                                                                         |

Setup and updates are `mise` tasks, not `la-boiste` commands: `mise run install`, `mise run upgrade`, `mise run dotfiles:set`, `mise run dotfiles:unset`, `mise run ssh:certificate:renew`. See the [mise tasks reference](../../reference/taches-mise.md).

`la-boiste` finds `compose.yaml` and the images in the repository. It walks up the folders from its binary to `compose.yaml`. The `BOISTE_ROOT` variable gives the root directly.

## What it chooses not to do

`la-boiste` is the link between what the owner owns and the agent-sandbox. It owns nothing in their place.

- It never starts the owner's MCPs. It links them to the vMCP and shows their state.
- It puts no token in the agent-sandbox or in the repository. Registry tokens stay on the host.
- It installs no service at host startup.
- `mise run upgrade` does not run `git pull`. Updating the repository stays an action of the owner.

## How the SSH connection starts everything

The ssh block of `~/.ssh/config.d/la-boiste` defines two aliases:

| Alias           | Path                                                                                         | Use                         |
| --------------- | -------------------------------------------------------------------------------------------- | --------------------------- |
| `la-boiste`        | goes through `la-boiste ssh` (ProxyCommand), with `ControlMaster auto` and `ControlPersist 10m` | everyday use                |
| `la-boiste-direct` | same target, without ProxyCommand or multiplexing                                            | the supervisor's port relay |

Both have the same identity: the `ssh/boiste` key and the `ssh/boiste-cert.pub` certificate, in the state folder.

`la-boiste ssh` verifies the certificate. It never signs it. It fails if the certificate is missing, expired, or has less than 30 days left. The message asks you to run `mise run ssh:certificate:renew`.

Both aliases forward the host SSH agent (`ForwardAgent yes`). It is used to push.

On every connection, `la-boiste ssh` starts the supervisor if needed and opens a session on it. The supervisor starts the stack if needed. Then `la-boiste ssh` relays the connection.

Nothing starts outside an SSH connection or a `la-boiste` command. After a host restart, no *la-boiste* process comes back on its own. See [Lifecycle](../cycle-de-vie.md#after-a-host-restart).

## `up`, `down` and the update

`la-boiste up`:

1. prepares the zot files;
2. starts the supervisor if needed;
3. asks it to write `buildkitd.toml`, build the images and recreate the services.

The supervisor names all the services in the compose command: `guard`, `agent-sandbox`, `registry`, `buildkit` and, if there are backends, `vmcp`.

`la-boiste up` refuses while sessions are open, unless `--force` is used.

`la-boiste up` builds the images on every call. `--upgrade` only adds `--pull`: base images are downloaded again. It does not recompile the binaries: `mise run upgrade` does that first.

`la-boiste down` stops the supervisor, then shuts down all the project's services: `agent-sandbox`, `vmcp` (if present), `guard`, `registry`, `buildkit`. Volumes are kept.

## What changes when you link or remove an MCP

`mcp add` and `mcp remove`:

1. validate the configuration;
2. write `vmcp.yaml` then `mcp.json`;
3. ask the supervisor to recreate the vMCP.

Recreating the vMCP cuts the MCP connections still open, but it waits until no SSH session is open. The client reconnects.

The supervisor itself is not restarted. It rereads the list of backends, then recreates the `vmcp` service. With no open session, it is immediate. Otherwise, it happens at the first round without a session. Without a supervisor, the next `la-boiste up` recreates the vMCP.

See [About vMCP](../composants/vmcp.md).

## What it reads and what it keeps

| Folder                              | Content                                                                            |
| ----------------------------------- | ---------------------------------------------------------------------------------- |
| `<config>` (`~/.config/boiste`)     | `mcp.json`, `config.json`, `zot/`, `buildkit/`, `creds/`                           |
| `<state>` (`~/.local/state/boiste`) | supervisor socket, lock and log, `vmcp/`, `share/`, `run/pki/`, `ssh/`, `secrets/` |
| `~/.ssh/config.d/la-boiste`            | the ssh block                                                                      |

`la-boiste` drives Docker with `docker compose`. It looks for `docker` in fixed locations, not in the `PATH`. It calls `gcloud` or `gh` for registry tokens. It runs `thv vmcp validate` in a throwaway container to validate `vmcp.yaml`.

`la-boiste` is the only one to hold registry tokens. The formats and paths are in the [state files reference](../../reference/fichiers-d-etat.md).

## Going further

- [About the two CLIs](cli.md)
- [About the agent-sandbox CLI](cli-agent-sandbox.md)
- [About the supervisor](../composants/superviseur.md)
- [About the agent-sandbox](agent-sandbox.md)
- Reference: [user CLI](../../reference/cli-utilisateur.md), [state files](../../reference/fichiers-d-etat.md), [status](../../reference/statut.md), [mise tasks](../../reference/taches-mise.md)
- Guides: [link an MCP](../../how-to/mcp.md), [manage registries](../../how-to/registry.md), [diagnose](../../how-to/diagnostiquer.md), [update](../../how-to/mettre-a-jour.md)
- Tutorial: [First start](../../tutorial/premier-demarrage.md)
