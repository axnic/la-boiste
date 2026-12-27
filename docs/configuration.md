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
| Image | An existing image, or a Dockerfile (inline or in a file) with its build rules. The library `mise` writes the Dockerfile of a managed image: the agent CLIs, the tools, the packages, the shell, the dotfiles and the container engine. | [Sandbox reference](sandbox/reference.md), [boiste library](boiste-library.md#the-package-mise) |
| Build | The build network (`build.allowOutbound`), the build secrets and the resources of the builder. With no list, the build reaches the public Internet. The library `mise` always sets a list. | [About the sandbox and its ecosystem](sandbox/composition.md) |
| Resources | The CPUs, the memory and the root disk of each MicroVM. | [Sandbox reference](sandbox/reference.md#resources) |
| Storage | The volumes in `volumes`, and the mounts of each MicroVM. A mount can also give one Host file to a MicroVM. Only volumes stay after a rebuild or a recreated sandbox. | [Sandbox reference](sandbox/reference.md#storage) |
| Network | The rules that each MicroVM can reach: a domain or an IP address, with an optional port. | [About the network of a sandbox](sandbox/network.md) |
| Values | `env` gives a value to a MicroVM. `secrets` gives a placeholder, and msb sends the real value to the hosts in `sendTo`. | [Secrets reference](sandbox/secrets.md) |
| Git and SSH | The fields `knownHosts`, `files` and `sshAgent` of the sandbox. The library `mise` uses them for the Git identity (`/etc/gitconfig`), the SSH host keys and the public key that signs commits. The CLI writes them at each start, so a change needs no rebuild. The SSH agent filter shows only this key. | [How to sign commits from the sandbox](sandbox/how-to-sign-commits.md), [Sandbox reference](sandbox/reference.md#sandbox-fields-written-at-each-start) |
| Toolsets | The registries with their credentials, and each MCP server: with its own image, network, values and mounts, or as a command of the Host with its values. | [Secrets reference](sandbox/secrets.md) |

The base of the managed image is Wolfi. The library installs `mise` in the image, and the Host needs no `mise`. The CLI makes the login key of the ADE itself. The file has no field for it.

## One file and no levels

La boiste has one file for each environment, and no merge. Levels (user, project and environment) would need merge rules. With them, a file in a repository could widen the network or run a command on the Host.

CUE does the reuse inside one file. A file can join sets with `&` (see [Sets](#sets)), and it can keep shared values in variables that start with `_` or `#`. The CLI loads only the configuration file: another `.cue` file in the same folder, also with `package lb`, is not loaded (`check` says `reference "_corp" not found`). A file in a CUE module of your own (a `cue.mod` folder) can import a package of this module, but then it cannot also import `la-boiste.dev/boiste`: `check` says `import failed` on your import. To use the same sets in several environments with the helpers, copy the sets into each file. The helper packages cover the frequent cases: `la-boiste.dev/boiste` (`boiste.#OnPort`, `boiste.#OnPorts`), `la-boiste.dev/boiste/mise` (`mise.#Sandbox`), `la-boiste.dev/boiste/mise/agentic` (`agentic.claude.#use`), `la-boiste.dev/boiste/mise/scm` (`scm.github.#use`) and `la-boiste.dev/boiste/mise/lang` (`lang.node.#use`). The CLI always embeds these packages, so the user needs no `cue.mod`. A `cue.mod` folder above the folder of the file does not change this. See the [reference of the boiste library](boiste-library.md).

The network has levels inside the file. A level adds rules. For the values `true`, `false` and `null` of a rule and for the groups `@public` and `@private`, see [Rules](sandbox/network-reference.md#rules).

| MicroVM | Its allow list is the union of |
|---|---|
| Sandbox | The root `allowOutbound`, `sandbox.allowOutbound` |
| MCP server with an image | The root `allowOutbound`, `toolset.mcp.allowOutbound`, the list of the server |
| Builder | `build.allowOutbound` only |

The sandbox and each MCP server with an image have a field `strict` (a boolean). It sets the strict mode of the network filter: see [Strict mode](sandbox/network-reference.md#strict-mode). The field `allowPrivateDomains` (a boolean) lets a declared name have a private address: see [Private domains](sandbox/network-reference.md#private-domains).

`plan` does not show the rules in the order of the file: see [plan](cli/commands.md#plan).

## Sets

A field that holds a list of values is a set, not a list: `allowOutbound` (root, `sandbox`, MCP servers and `image.build`), `packages` of `#mise`, the `push` of a registry and the `sendTo` of a secret. Each value is a key, and its value is `true`.

```cue
allowOutbound: {"github.com:443": true, "api.github.com:443": true}
```

Why sets: CUE merges two sets with `&`, and a value that is in both sets stays once. Two lists cannot merge, so a file had to join them with `list.Concat`. The order of the values has no effect. `plan` sorts the rules (see [plan](cli/commands.md#plan)).

- Join sets with `&`: `(boiste.#OnPort & {#port: 443, #hosts: ["a.org"]}).out & {"example.org:443": true}`. The `outbounds` of a product, `#OnPort(...).out` and `#OnPorts(...).out` are sets. A product opens its own hosts with `#use`: a rule set to `null` removes one (`"claude.ai:443": null`), and `false` denies it. See [Reference of the boiste library](boiste-library.md).
- A `sendTo` set must hold at least one domain. An empty `sendTo` is an error: `sendTo needs at least one domain`.
- A field that is a list of parameters of a helper (`#hosts`, `#ports`) stays a list.
- A set in the old form, `["example.org:443"]`, is an error. `la-boiste check` says: `this field is a set: write {"value": true} instead of ["value"]`.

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
- The library pins the version of `mise` that goes in the image. A new CLI has a new library, so it can build a different image from the same configuration.
- The CLI does not pin the system packages and the `latest` version of an agent CLI. The library `mise` pins the Wolfi base image by digest. A new build can give a different image from the same configuration and the same CLI. What is pinned is in [Image](sandbox/reference.md#image).
- The program that the Daemon installs in the sandbox for the guest relays comes with the CLI. A new CLI installs its own version.
- When an input of an image changes, `status` reports a stale image, and `start` rebuilds it. `rebuild` forces a rebuild. To get newer versions of what is not pinned, see [Update the tools and the agent CLIs](cli/how-to-change-an-environment.md#update-the-tools-and-the-agent-clis).

La boiste is in version 0.x. The format of the file can change between two releases. The release workflow generates the notes of each release, and the maintainer reviews them before publication. They are on the [releases page](https://github.com/axnic/la-boiste/releases). A commit that breaks compatibility has the type `+!`, `~!` or `-!` (see [CONTRIBUTING](../CONTRIBUTING.md#commit-conventions)). There is no `CHANGELOG.md` file. Before an update, read the notes, then run `la-boiste check`: it names each field that the new CLI refuses.

## Upgrade from lists to sets

The latest release has three breaking changes. The lists of the file are sets (see [Sets](#sets)), the helper library is split into packages, and the managed image moves from the CLI to the library `mise` (see [The managed image is a library](#the-managed-image-is-a-library)). The CLI does not read the old list form, and it keeps no alias for the old names.

1. Run `la-boiste check`. It names each field that is still a list.
2. Write each list as a set: `["a", "b"]` becomes `{"a": true, "b": true}`.
3. Replace `list.Concat([a, b, ["c"]])` with `a & b & {"c": true}`. Remove `import "list"` if nothing else uses it.
4. Run `la-boiste check` again, then `la-boiste plan`. The plan and the order of the rules do not change.

### Names of the helpers

The package `la-boiste.dev/boiste` keeps `#OnPort` and `#OnPorts`. The harnesses move to `la-boiste.dev/boiste/mise/agentic`, and the Git forges move to `la-boiste.dev/boiste/mise/scm`. Each package is its own import.

| Old name | New name | Import |
|---|---|---|
| `boiste.<harness>.#use` | `(agentic.<harness> & {...}).#use` (see [Products](#products)) | `la-boiste.dev/boiste/mise/agentic` |
| `boiste.<harness>.outbounds` | No longer needed: `#use` opens the hosts. The data stays in `agentic.<harness>.outbounds`. | `la-boiste.dev/boiste/mise/agentic` |
| `boiste.<forge>.knownHosts` | `scm.<forge>.knownHosts` (data), or `#ssh: true` on the product | `la-boiste.dev/boiste/mise/scm` |
| `boiste.<forge>.outbounds` | `scm.<forge>.#use` (HTTPS only), or `(scm.<forge> & {#ssh: true}).#use` for SSH | `la-boiste.dev/boiste/mise/scm` |
| `boiste.#OnPort`, `boiste.#OnPorts` | No change | `la-boiste.dev/boiste` |
| `boiste.mise.base`, `.tools`, `.npm` | Removed: see [The managed image is a library](#the-managed-image-is-a-library) | `la-boiste.dev/boiste/mise` |

`<harness>` is `claude`, `codex`, `gemini`, `copilot`, `qwen`, `opencode` or `goose`. `<forge>` is `github`, `gitlab`, `bitbucket`, `codeberg`, `azuredevops` or `sourcehut`.

1. Replace each old name with the new name.
2. Fix the imports: add one line for each new package that the file uses. Remove `la-boiste.dev/boiste` if no field uses `boiste.` any more: CUE refuses an import that nothing uses.
3. Run `la-boiste check`. An old name gives `undefined field: claude`, for example for `boiste.claude`.

```cue
import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

volumes: claude: {kind: "dir"}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use &
{
	allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["pypi.org"]}).out
}
```

### Products

A product is now a value with parameters, and `#use` is its result. The parameters move from `#use` to the product, `.out` does not exist any more, and a hidden field `_x` is not needed.

Before:

```cue
_claude: agentic.claude.#use & {#state: volumes.claude}
sandbox: {
	_claude.out
	(mise.#Image & _claude.#mise).out
	allowOutbound: agentic.claude.outbounds & scm.github.outbounds
}
```

After:

```cue
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(scm.github & {#ssh: true}).#use // SSH needs #ssh: true
```

1. Write `(agentic.claude & {#state: v}).#use` for `(agentic.claude.#use & {#state: v}).out`. The same for `lang`: `(lang.node.pnpm & {#version: "22"}).#use`.
2. Unify `mise.#Sandbox` and each `#use` into `sandbox` with `&`. The inputs of the image go in `#mise: {...}` of the same value.
3. Remove `agentic.claude.outbounds & ...`. A `#use` opens the hosts of its product (port 443 only). To remove one, write `"claude.ai:443": null` in `allowOutbound`. With a `#registries` entry that has `default: true`, the public registry of a `lang` product stays closed. The old `#registry` of the development versions is now `#registries`, a map by name: `#registry: {url: U, host: H}` becomes `#registries: default: {url: U, host: H, default: true}`. There is no alias: `#registry` is an error that names `#registries`.
4. `scm.github.#use` opens HTTPS only. Git over SSH is a parameter: `(scm.github & {#ssh: true}).#use` adds the rule on port 22 and the host key. A rule on port 22 turns the strict mode off: see [Strict mode](sandbox/network-reference.md#strict-mode).
5. Without `mise.#Sandbox`, `#mise` is ignored: the image is yours.

### The managed image is a library

La boiste (the CLI) does not know what an image holds. An image is a Dockerfile (inline or in a file) and the build rules: the build network (`allowOutbound`), the `secrets` and the resources. The CLI builds it, hashes it and caches it. The library `la-boiste.dev/boiste/mise` describes the managed image: Wolfi, mise, the tools, the harness, the shell, the container engine and the Git identity. See [The package mise](boiste-library.md#the-package-mise).

Changes that break a file:

1. `image: from: mise: {...}` does not exist any more. `la-boiste check` says so. Write `sandbox: mise.#Sandbox & {#mise: {...}}` (see the example below).
2. `boiste.mise.base`, `.tools` and `.npm` do not exist any more. The library sets the build network: the hosts that the content needs are in `sandbox.image.build.allowOutbound`. Add other hosts in `#mise.buildOutbound`, or in your own `image.build.allowOutbound`: it merges with the one of the library with `&`. `"host:443": false` in `#mise.buildOutbound` or in `image.build.allowOutbound` closes a build host of the library or of a product; the build then fails at that host.
3. The build network of a managed image is always closed. Before, a missing `build.allowOutbound` meant an open build. An empty set still means closed. A missing `build.allowOutbound` in an image with your own Dockerfile still means open.
4. The wiring `_x`, `_x.out` and `_x.#mise` does not exist any more: see [Products](#products). `#install: false` still means: do not add the product to the image.
5. `knownHosts` and the Git identity apply at each start, not at the build. A change does not rebuild the image. The sandbox has the fields `knownHosts`, `files`, `sshAgent`, `containerEngine` and `provision` for this: see [Sandbox fields written at each start](sandbox/reference.md#sandbox-fields-written-at-each-start).
6. `la-boiste plan` does not show `source = "managed"`, the harness, the tools and the shell any more. It shows `source = "dockerfile"`, `container_engine`, `build_allow_outbound`, `ssh_agent_key`, `files` and `provision` (a hash of the content; its lines that change; never a value or a secret, so write no secret in a content).
7. The span attribute `image.kind` of the OpenTelemetry traces does not exist any more.
8. A `node` in `#mise.tools` still needs `packages: {libatomic: true}`. This did not change. The Node.js products of the library add it themselves.

Before:

```cue
sandbox: {
	(agentic.claude.#use & {#state: volumes.claude}).out
	image: from: mise: {
		tools: {node: "22"}
		git: {name: "Me", email: "me@example.org"}
		knownHosts: scm.github.knownHosts
	}
	image: build: allowOutbound: boiste.mise.base & boiste.mise.tools & boiste.mise.npm
}
```

After:

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

volumes: claude: {kind: "dir"}

sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
	#mise: {
		tools: {node: "22"}
		packages: {libatomic: true}
		git: {name: "Me", email: "me@example.org"}
		knownHosts: scm.github.knownHosts
	}
}
```

For the steps after an update of the CLI, see [How to change an environment](cli/how-to-change-an-environment.md#apply-a-change-after-an-update-of-the-cli).

To make an image more repeatable, give an exact version to each tool in `#mise.tools`, or in the mise configuration of the dotfiles. A prefix such as `"22"` does not pin a tool: see the line `tools` versions of [Image](sandbox/reference.md#image). Set `dotfiles.ref` to a tag or a commit, not to a branch. The managed image has no version field for an agent CLI: to pin one, use a Dockerfile image. See [Sandbox reference](sandbox/reference.md#image).

## See also

- [About the design of the CLI](cli/design.md)
- [CLI and the Host](cli/host-integration.md)
