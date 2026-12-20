---
titre: About the configuration
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# About the configuration

This document explains what the user can configure in la boiste, at which level, and how the configuration changes with the versions of the CLI. It does not show a syntax.

> [!NOTE]
> The format of the configuration is not defined. This document gives no key name, no file name and no example. It describes concepts only.

The terms are in the [Glossary](glossary.md). The commands that read the configuration are in [CLI commands](cli/commands.md).

## What the configuration is for

One configuration describes one environment: a sandbox, its Toolsets and its Daemon. The CLI reads the configuration and makes the environment match it. `la-boiste init` writes a default configuration. `la-boiste check` finds errors. `la-boiste plan` shows the result.

The configuration holds no secret value. A secret has a name and a source. See [Secrets reference](sandbox/secrets.md).

## What the configuration covers

The configuration has one area for each part of the environment. Each area has its own page. This document does not repeat the details.

| Area | What the user declares | Where to read more |
|---|---|---|
| Image | The agent CLIs, from a closed catalog of eight. The tools, the packages, the shell and the dotfiles. The SSH host keys of the Git forges. The container engine. The user can also give an image that the user builds. | [Sandbox reference](sandbox/reference.md) |
| Build | The domains that the build can reach. The build network is not the sandbox network. | [About the sandbox and its ecosystem](sandbox/composition.md) |
| Resources | The memory and the number of CPUs. The default memory of msb is low. | [Sandbox reference](sandbox/reference.md#resources) |
| Storage | The volumes. Only declared volumes stay after a rebuild. | [Sandbox reference](sandbox/reference.md) |
| Network | The domains that the sandbox can reach, and the registries with their secret sources. | [About the network of a sandbox](sandbox/network.md) |
| Git and SSH | The Git identity, the public keys that the SSH agent filter shows, and the choice to sign commits. | [How to sign commits from the sandbox](sandbox/how-to-sign-commits.md) |
| Toolsets | Each MCP server, with its own domains and secrets. For OAuth, see the secrets reference. | [Secrets reference](sandbox/secrets.md) |
| ADE access | The SSH access of the ADE. The CLI makes the login key itself. | [How to connect an ADE to a sandbox](sandbox/how-to-connect-an-ade.md) |

The base of the image is Wolfi. The CLI installs `mise` in the image, and the Host needs no `mise`.

## The levels

Three levels can hold configuration. The levels are an intent of the author. The merge rules between levels are not decided.

| Level | Scope | Examples of what belongs there |
|---|---|---|
| User | All the environments of one user | The dotfiles, the shell, the aliases, the Git identity, the declared SSH keys, the sources of the secrets, the choice of agent CLIs |
| Project | One code project, shared by the people who work on it | The tools and the runtimes of the project, the packages, the domains that the project needs, the registries, the MCP servers |
| Environment | One environment on one Host | The memory and the CPUs, the path of the Host folders for the volumes, local overrides |

How to choose the level of an item:

- If the item is a personal taste, put it at the user level.
- If the item is a need of the code, put it at the project level.
- If the item depends on the Host, put it at the environment level.

One rule has a test. A value that overrides a dotfiles repository wins, and the other values of the repository stay. The author expects a more specific level to win in the same way.

Not decided:

- How the lists combine. For the allowed domains, a level can add to the list or replace it.
- Whether a lower level can widen the network that a higher level allows.
- Where the files of each level live.

## How the configuration changes with the CLI

The configuration and the CLI have versions that change over time. The author did not fix a policy for this. These facts hold now:

- The CLI is strict. It refuses a field that it does not know. An old CLI refuses a configuration that uses a new field. A new CLI refuses a field that it removed.
- The CLI pins the version of `mise` that goes in the image. A new CLI can build a different image from the same configuration.
- The CLI does not pin the base image, the system packages and the `latest` version of an agent CLI. A new build can give a different image from the same configuration and the same CLI.
- The program that the Daemon installs in the sandbox for the guest relays comes with the CLI. A new CLI installs its own version.
- A change of the image needs a rebuild of the sandbox. See [How to change an environment](cli/how-to-change-an-environment.md).

For the steps after an update of the CLI, see [How to change an environment](cli/how-to-change-an-environment.md#apply-a-change-after-an-update-of-the-cli).

To make an image repeatable, fix the versions of the agent CLIs and of the tools in the configuration.

Not decided:

- A version number for the configuration.
- A tool that migrates an old configuration.
- A rule of compatibility between a CLI and a configuration of another version.

## See also

- [About the design of the CLI](cli/design.md)
- [CLI and the Host](cli/host-integration.md)
- [Platforms](platforms.md)
