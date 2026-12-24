# About the configuration

This document explains what the user can configure in la boiste and why one file holds all of it. It also explains how the configuration changes with the versions of the CLI. It does not list the fields. To write a Boistefile, read the [agent guide](agent-guide.md) first: it lists the fields, the helpers and the traps. The schema [`internal/config/schema.cue`](../internal/config/schema.cue) gives each field, type and default. The file [`examples/full-reference/Boistefile.cue`](../examples/full-reference/Boistefile.cue) shows each option.

The terms are in the [Glossary](glossary.md). The commands that read the configuration are in [CLI commands](cli/commands.md).

## What the configuration is for

One CUE file describes one environment: a sandbox, its Toolsets and its Daemon. The CLI finds the file by its name, or the option `--config` names it: see [Global option](cli/commands.md#global-options). The CLI reads the file and makes the environment match it. `la-boiste check` finds errors. `la-boiste plan` shows the result.

The file holds no secret value. A value from the Host has a source: `env`, `command` or `file`. See [Secrets reference](sandbox/secrets.md) and [CLI and the Host](cli/host-integration.md#value-sources).

`name` identifies the environment on the Host: the state directory, the MicroVMs and the volumes. Two files with the same `name` are the same environment: `start` and `rebuild` refuse the second file, and name the file that owns it.

## What the configuration covers

The file has one area for each part of the environment. Each area has its own page. This document does not repeat the details.

| Area | What the user declares | Where to read more |
|---|---|---|
| Image | One of three forms: an existing image, a Dockerfile, or a managed image (`mise`). The managed image takes the agent CLIs from a closed catalog of eight. It also takes the tools, the packages, the shell, the dotfiles and the SSH host keys of the Git forges. It also holds the Git identity and the signing key. | [Sandbox reference](sandbox/reference.md) |
| Build | The build network (`build.allowOutbound`), the build secrets and the resources of the builder. With no list, the build reaches the public Internet. | [About the sandbox and its ecosystem](sandbox/composition.md) |
| Resources | The CPUs, the memory and the root disk of each MicroVM. | [Sandbox reference](sandbox/reference.md#resources) |
| Storage | The volumes in `volumes`, and the mounts of each MicroVM. A mount can also give one Host file to a MicroVM. Only volumes stay after a rebuild or a recreated sandbox. | [Sandbox reference](sandbox/reference.md#storage) |
| Network | The rules that each MicroVM can reach: a domain or an IP address, with an optional port. | [About the network of a sandbox](sandbox/network.md) |
| Values | `env` gives a value to a MicroVM. `secrets` gives a placeholder, and msb sends the real value to the hosts in `sendTo`. | [Secrets reference](sandbox/secrets.md) |
| Git and SSH | System configuration of the managed image: the Git identity, and the public key that signs commits (`git.sign`). The CLI writes them in the image at build. `start` applies a change in the file. A new key in the same file of the Host needs `rebuild`. See [Which command applies the change](cli/how-to-change-an-environment.md#which-command-applies-the-change). The SSH agent filter shows only this key. A sandbox from a Dockerfile or an existing image has no Git and SSH settings. | [How to sign commits from the sandbox](sandbox/how-to-sign-commits.md) |
| Toolsets | The registries with their credentials, and each MCP server with its own image, network, values and mounts. | [Secrets reference](sandbox/secrets.md) |

The base of the managed image is Wolfi. The CLI installs `mise` in the image, and the Host needs no `mise`. The CLI makes the login key of the ADE itself. The file has no field for it.

## One file and no levels

La boiste has one file for each environment, and no merge. Levels (user, project and environment) would need merge rules. With them, a file in a repository could widen the network or run a command on the Host.

CUE does the reuse inside one file. A file can join lists with `list.Concat`, and it can keep shared values in variables that start with `_` or `#`. The CLI loads only the configuration file: another `.cue` file in the same folder, also with `package lb`, is not loaded (`check` says `reference "_corp" not found`). A file in a CUE module of your own (a `cue.mod` folder) can import a package of this module, but then it cannot also import `la-boiste.dev/boiste`: `check` says `import failed` on your import. To use the same lists in several environments with the helpers, copy the lists into each file. The helper package `la-boiste.dev/boiste` covers the frequent cases. It has one field for each product: `boiste.claude.outbounds`, `boiste.claude.#use`, `boiste.github.outbounds`, `boiste.github.knownHosts`, `boiste.mise.base` and the functions `boiste.#OnPort` and `boiste.#OnPorts`. The CLI always embeds this package, so the user needs no `cue.mod`. A `cue.mod` folder above the folder of the file does not change this. See the [reference of the boiste library](boiste-library.md).

The network has levels inside the file. A level adds rules. No level can remove a rule of another level.

| MicroVM | Its allow list is the union of |
|---|---|
| Sandbox | The root `allowOutbound`, `sandbox.allowOutbound` |
| MCP server | The root `allowOutbound`, `toolset.mcp.allowOutbound`, the list of the server |
| Builder | `build.allowOutbound` only |

The sandbox and each MCP server have a field `strict` (a boolean). It sets the strict mode of the network filter: see [Strict mode](sandbox/network-reference.md#strict-mode).

`plan` does not show the rules in the order of the file: see [plan](cli/commands.md#plan).

## Why the file asks for approval

A `from: command:` value runs on the Host with the rights of the user. A file from a repository is enough to add one. So `start` shows each new or changed command and asks the user to approve it. The CLI records the approved commands in the state directory, never next to the file. `plan` shows each command and runs none. The rules are in [About the design of the CLI](cli/design.md#start-asks-before-it-runs-a-command).

A file can also open the local network with a private IP address or a CIDR block. `plan` marks each such rule, and `check` gives a warning for it (see [check](cli/commands.md#check)). See [About the security model](security-model.md#the-configuration-file).

## Files next to the configuration

| File | Content | Who writes it |
|---|---|---|
| The configuration (`Boistefile.cue`) | The configuration | The user. Start from an [example](../examples/README.md). |
| `Boistefile.lock` | The host keys that the CLI resolved for `knownHosts: "auto"`, with their fingerprints | The CLI. The user commits this file, so that each build trusts the same host keys and a changed host key is noticed. It does not pin the image. For GitHub, GitLab.com, Bitbucket Cloud, SourceHut and Codeberg, the CLI reads the keys from a source of the forge over HTTPS. If that source fails, the CLI scans the server and gives a warning. For another domain, the first resolution is trust on first use (see [`lock`](cli/commands.md#lock)). `stop` and `remove` never delete it. Delete it, or run `la-boiste lock --update`, to resolve the keys again. |

Relative paths of mounts, Dockerfiles and `file` sources start at the folder of the file. See [Value sources](cli/host-integration.md#value-sources).

## How the configuration changes with the CLI

The configuration and the CLI have versions that change over time. These facts hold:

- The CLI embeds the schema. It is strict and refuses a field that it does not know. A CLI refuses a configuration that uses a field that it does not have.
- The CLI pins the version of `mise` that goes in the image. A new CLI can build a different image from the same configuration.
- The CLI does not pin the base image, the system packages and the `latest` version of an agent CLI. A new build can give a different image from the same configuration and the same CLI. What is pinned is in [Image](sandbox/reference.md#image).
- The program that the Daemon installs in the sandbox for the guest relays comes with the CLI. A new CLI installs its own version.
- When an input of an image changes, `status` reports a stale image, and `start` rebuilds it. `rebuild` forces a rebuild. See [How to change an environment](cli/how-to-change-an-environment.md).

La boiste is in version 0.x. The format of the file can change between two releases. The release workflow generates the notes of each release, and the maintainer reviews them before publication. They are on the [releases page](https://github.com/axnic/la-boiste/releases). A commit that breaks compatibility has the type `+!`, `~!` or `-!` (see [CONTRIBUTING](../CONTRIBUTING.md#commit-conventions)). There is no `CHANGELOG.md` file. Before an update, read the notes, then run `la-boiste check`: it names each field that the new CLI refuses.

For the steps after an update of the CLI, see [How to change an environment](cli/how-to-change-an-environment.md#apply-a-change-after-an-update-of-the-cli).

To make an image more repeatable, give an exact version to each tool in `image.from.mise.tools`, or in the mise configuration of the dotfiles. A prefix such as `"22"` does not pin a tool: see the line `tools` versions of [Image](sandbox/reference.md#image). Set `dotfiles.ref` to a tag or a commit, not to a branch. The managed image has no version field for an agent CLI: to pin one, use a Dockerfile image. See [Sandbox reference](sandbox/reference.md#image).

## See also

- [About the design of the CLI](cli/design.md)
- [CLI and the Host](cli/host-integration.md)
