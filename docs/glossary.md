# Glossary

This document defines the terms of la boiste. It gives one definition for each term. The terms are in two groups: core terms and supporting terms. Each group is in alphabetical order. The product fixes all these terms.

For the way the components work together, see [About the components and how they communicate](architecture.md).

> **In short.** One definition for each term of la boiste, in two groups.
>
> Sections: [Core terms](#core-terms) · [Supporting terms](#supporting-terms)

## Core terms

### ADE

AI development environment: an application that drives AI coding agents on a remote machine, for example Orca. The ADE connects to the sandbox over SSH. It creates the git worktrees and runs the agent sessions. La boiste supplies the SSH target and nothing more.

### CLI

The `la-boiste` command. The user runs it on the Host. The CLI reads the configuration, builds the images and starts the Daemon.

Not to confuse with: the agent CLIs of the harness, such as Claude Code. Those programs run in the sandbox.

### Daemon

A Host process that exists only while a sandbox runs. Each sandbox has its own Daemon. `la-boiste start` starts it. The Daemon starts the main MicroVM, carries the channel between the Host and this MicroVM, and stops it when `la-boiste stop` asks it to stop. It is not a system service: it does not use `launchd` or `systemd`.

### Host

The machine where the sandboxes run. The Host is a UNIX machine (macOS or Linux). [Compatibility](../README.md#compatibility) gives the tested platforms.

### Main MicroVM

The MicroVM of a sandbox in which the agents run. The field `sandbox` of the configuration file describes it. The CLI output names it `sandbox`: in `status` (line `Sandbox`), in the name of its image (column `IMAGE` of `image ls`) and in `plan`.

Not to confuse with: the sandbox, which is all that the file makes.

### MicroVM

The isolation technology of la boiste. A micro virtual machine with its own kernel. msb (microsandbox) makes it on the hypervisor of the Host. The [main MicroVM](#main-microvm) and each Toolset that is not a Host process are MicroVMs.

Not to confuse with: the sandbox. The MicroVM is the technology. The sandbox is the product concept.

### Sandbox

Everything that one configuration file makes: the [main MicroVM](#main-microvm) where the agents run, the MCP servers and other Toolsets, the volumes, the secrets, the network openings and its Daemon. The `name` of the file identifies the sandbox on the Host. Its network is deny-by-default. msb filters the network outside the MicroVMs.

### Toolset

A side tool that the agents use but that is not in the main MicroVM. Examples are the registry proxy and an MCP server. A Toolset can be a Host process or run in its own MicroVM. The registry proxy runs in the Daemon. An MCP server with an image runs in its own MicroVM. A [Host server](#host-server) runs on the Host.

## Supporting terms

### Agent

An AI coding CLI, such as Claude Code, that runs in the sandbox. The managed image installs the agents of the [harness](#harness).

### Host server

An MCP server with a `command` and no `image`. It runs on the Host with the rights of the user. See [Host MCP servers](security-model.md#host-mcp-servers).

### MCP service

The service of the Daemon that carries the bytes between the main MicroVM and each MCP server. It does not speak MCP.

### Approved commands

The command strings that the user approved: the `from: command:` values and the commands of the [Host servers](#host-server). The CLI records them in the state directory. The Daemon runs no other command. See [Approval of commands](cli/commands.md#approval-of-commands).

### Configuration file

The CUE file of a sandbox, `Boistefile.cue`. The search rules are in [Global options](cli/commands.md#global-options).

### Egress allow list

The rules that a MicroVM can reach. Each rule is `target[:port][/udp]`. The target is a domain, an IP address or a CIDR block. What a rule with no port opens is in [Rules](sandbox/network-reference.md#rules). A domain does not cover its subdomains. msb applies the list outside the MicroVM. msb uses TLS interception and a DNS proxy. The DNS proxy answers only for the declared names, unless `"@public"` is set.

### Forge

A Git hosting service, such as GitHub or GitLab. The option `--git-provider` of `init` selects it. The library has the hosts of some forges: `scm.github.#use` opens the HTTPS hosts of GitHub. Code can also go in and out with no forge: see [Files and code in and out with no forge](cli/commands.md#files-and-code-in-and-out-with-no-forge).

### Frozen copy

The resolved configuration that `start` saves in the state directory, with no secret value. The Daemon reads this copy only. A later edit of the file has no effect until the next `start`.

### Guest relay

A small program in the sandbox. It maps a local socket or a local port to one vsock port.

### Harness

The agent CLIs that the managed image contains, from a closed catalog of eight (input `harness` of `#mise`). The catalog is in [Sandbox reference](sandbox/reference.md#harness-catalog).

### Host file

One file of the Host that a mount of kind `file` gives to one MicroVM. It is read-only by default. With `rw`, the MicroVM can change the file on the Host. Also called a single-file mount.

### Host socket

A Unix socket of the Host, in the state directory, for one service of the Daemon: the registry proxy, the SSH agent filter or the MCP service. Mode 0600. A route links it to one vsock port of the sandbox. See [Daemon reference](daemon/reference.md#services).

### Image

The OCI image of the main MicroVM or of an MCP server in a MicroVM. It is an existing image, or a Dockerfile that the CLI builds. The CLI names a built image `<sandbox>@<image>:<hash>` (see [image](cli/commands.md#image)). The CLI does not know what the image holds. A library can write the Dockerfile: see [Managed image](#managed-image).

### Lock file

The file `Boistefile.lock`, next to the configuration file, whatever its name. It records the host keys that the CLI resolved for `knownHosts: "auto"`, with their fingerprints. The user commits it.

### Managed image

An image that the CUE library `mise` describes (`mise.#Sandbox`): Wolfi, mise, the harness, the tools and the packages. The library writes its Dockerfile, and the CLI builds it like any Dockerfile. The CLI does not know the term. Do not call it "the mise image".

### Rebuild

The removal of the main MicroVM and the creation of a new one from the image. Only the declared volumes stay.

### Registry proxy

A Toolset in the Daemon: an HTTPS proxy for the images of the container engine of the sandbox, with the registry credentials on the Host. The rules are in [Network reference](sandbox/network-reference.md#registry-proxy).

### Secret placeholder

A fake value in a MicroVM, for a value in `secrets`. msb replaces it with the real value in the HTTP headers that go to the hosts in `sendTo` only.

### Snapshot

A copy that msb makes of the disk of a MicroVM. With the full mode, the copy also holds the memory and the processes. The Host files that the sandbox mounts are not in the copy. La boiste has no snapshot command.

### SSH agent filter

A part of the Daemon. It exposes to the sandbox only the declared key of the Host SSH agent (`sshAgent`, which `git.sign` of `#mise` sets). It signs any data with this key, so the key can also authenticate an SSH connection. The private keys never enter the sandbox. The rules are in [Daemon reference](daemon/reference.md#ssh-agent-filter).

### SSH stream

The SSH connection from the Host to the sandbox. `la-boiste connect` runs `msb ssh serve --stdio <name>`, which links the input and output of the SSH client to the SSH server of the MicroVM. It does not use the vsock channel of the Daemon. Also called the msb SSH stream.

### State directory

The Host folder where the CLI keeps the state of a sandbox, for example the `ssh_config` file, the frozen copy and the approved commands. Outside this folder, the CLI writes only `Boistefile.lock` and one entry in the `authorized_keys` file of msb. The CLI never edits `~/.ssh`. msb keeps its own state in `~/.microsandbox`, out of this folder.

### Strict mode

A mode of the network filter of msb (`--net-strict`). With strict mode on, a domain rule applies only to a request whose name msb can read (TLS and HTTP). With strict mode off, a domain rule applies to the addresses of the domain. The field `strict` sets it. See [Strict mode](sandbox/network-reference.md#strict-mode).

### Volume

Storage that stays after a rebuild. The user declares it in `volumes`, then mounts it by reference. The CLI names it `<sandbox>@<volume>`. msb manages the volume on the Host, with the name `<name>_<volume>`. There are two kinds:

| Kind | Meaning |
|---|---|
| `dir` | A folder that msb keeps on the Host and shares with virtiofs. |
| `disk` | An ext4 disk image, with a fixed size. |

Engine storage, such as `/var/lib/docker`, needs the kind `disk`.

### Vsock channel

The path from the sandbox to the services of the Daemon: the registry proxy, the SSH agent filter and the MCP service. The sandbox has no network route to the Host. Two other paths go through msb: the SSH stream of `la-boiste connect`, and the control path of msb that the Daemon uses to run commands and write files in the sandbox. See [Network reference](sandbox/network-reference.md#flows).
