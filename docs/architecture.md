# About the components and how they communicate

This document explains how the parts of la boiste fit together and why. The terms are in the [Glossary](glossary.md).

> **In short.** The CLI runs on the Host and starts one Daemon for each environment. The sandbox is a MicroVM. msb filters its network outside the MicroVM. The sandbox has no network route to the Host. It reaches the Host over a few channels of msb (see [Components and channels](#components-and-channels)): one vsock channel to the Daemon, which serves the registry proxy, the SSH agent filter and the MCP service (each one only when the file needs it: see [Services](daemon/reference.md#services)), and the virtiofs of its volumes. The builder is a MicroVM that builds the image. Each MCP server has its own MicroVM, or runs on the Host when it has no image. Credentials and keys stay on the Host. The ADE connects over SSH through `la-boiste connect`.

La boiste runs AI coding agents in a sandbox on the Host. The sandbox runs in a MicroVM, which is the isolation technology. A user drives the agents from an ADE over SSH. The design has one goal: the agent does the work, but it gets no more access than the user declared.

## Overview

![Overview: the CLI starts one Daemon for each environment and opens SSH to the sandbox. msb filters the network of the sandbox. The Daemon serves the registry proxy, the SSH agent filter and the MCP service over one vsock channel.](assets/diagrams/how-it-works.svg)

## Components and channels

| Component | Where it runs | Lifetime | Channel |
|---|---|---|---|
| CLI | A process of the Host | One command | Starts the Daemon, asks it for its state, and opens the SSH stream of msb to the sandbox |
| Daemon | A process of the Host, one for each environment | From `start` to `stop` (see [Daemon reference](daemon/reference.md#process)) | The vsock channel to the sandbox. A control path from the CLI. It creates and stops the sandbox. |
| msb | On the Host, with the SDK that the CLI links. One process of the Host for each MicroVM, with the rights of the user. Other processes: not known | While the environment runs | Filters the network of the sandbox outside the MicroVM, ends TLS for the declared hosts, and holds the real values of `secrets` (see [Secrets reference](sandbox/secrets.md)). The Daemon and the CLI call it through its SDK. |
| Sandbox | A MicroVM, started by msb | While the environment runs | The vsock channel to the Daemon, the network path of msb, virtiofs for its volumes and Host files, the SSH stream and the control path of msb |
| MCP Toolset | A MicroVM for each MCP server with an image | While the environment runs | The MCP service in the Daemon carries its bytes, over stdio or TCP. It has its own network path. |
| Host server | A process of the Host, for each MCP server with no image | The stdio process: one connection. The HTTP process: while the environment runs | The MCP service in the Daemon carries its bytes. |
| Guest relays | Processes in the sandbox | While the sandbox runs | Link the vsock channel to a local address: the registry proxy, the SSH agent and the MCP servers (see [Services](daemon/reference.md#services)) |
| Builder | A MicroVM, one for the Host, shared by all the environments | Created at the first build and stopped after each build. Its disk stays. | The CLI reaches BuildKit on a port of the Host. The network path of msb applies `build.allowOutbound`. |

The same channels are in [Three boundaries](security-model.md#three-boundaries). The image comes from a Dockerfile or from the library `mise`. The CLI sends the build context to BuildKit in the builder, which runs each step with the closed build network and keeps the layers in its cache. The CLI hands the built image to msb. For the facts of the builder, see [Builder](sandbox/reference.md#builder). For the files on the disk of the Host, see [State directory](daemon/reference.md#state-directory) and [msb data on the Host](sandbox/reference.md#msb-data-on-the-host).

## Who talks to whom

![How the parts of la boiste talk to each other: the CLI, the Daemon with its three services, msb, the sandbox, the MCP servers, the ADE and the Internet.](assets/diagrams/who-talks-to-whom.svg)

The user writes one configuration file. `start` saves a frozen copy of the resolved configuration, with no secret value, in the state directory. The Daemon takes its configuration from this copy only. It also reads the sources of `env` and `secrets` on the Host, and gives the values to msb.

The ADE connects with SSH. The `ProxyCommand` of the SSH client calls the CLI. The CLI opens the msb SSH stream to the sandbox. If the Daemon is dead, the CLI can restart it. The rule is in [Daemon reference](daemon/reference.md#process).

Inside the sandbox, the guest relays connect the tools to the vsock channel. The container engine uses the channel for registry traffic. The SSH client uses it to ask for signatures. The agents use it to reach the MCP servers (see [How an agent reaches an MCP server](#how-an-agent-reaches-an-mcp-server)).

The sandbox reaches the Internet only for the declared domains, through msb. Where the TLS of the sandbox ends is in [The cost of TLS interception](sandbox/network.md#the-cost-of-tls-interception). A git push to a real forge also uses this path. SSH to a forge needs a domain rule on port 22, which turns strict mode off (see [Strict mode](sandbox/network-reference.md#strict-mode)).

The signature of a commit is a different path. `git` in the sandbox asks the SSH agent filter, over the vsock channel, to sign the commit with the declared key of the Host. The signature happens before the push, and it does not use the network.

## Why one vsock channel and no route to the Host

A network route to the Host exposes every service that listens on the Host. This includes services that the user forgot. The sandbox has no such route. It has one vsock channel, and the Daemon decides what is on the other end.

Each service that the sandbox can reach is an explicit choice of the Daemon. A service that the Daemon does not relay does not exist for the sandbox.

## Why the network filter is outside the sandbox

The agent can be root in its sandbox. A root user can change firewall rules, routes and DNS settings inside the sandbox. So a filter in the sandbox is not a boundary.

msb applies the filter outside the sandbox. The agent cannot reach it. The agent cannot change the allow list, whatever its privileges ([Verification](verification.md#network)).

## Why the Daemon lives only with the environment

The Daemon exists only while the environment runs. It starts with the environment and stops with it. It is not a `launchd` or `systemd` service.

Thus no process of la boiste stays on the Host when the user stops the environment. The MicroVMs of the MCP Toolsets stop with the environment. msb keeps its state on the Host as files. An msb removal command of an MCP Toolset MicroVM can fail to return, although the MicroVM stopped. The Host needs no root access and no change to a system file. A sandbox without its Daemon has no use when the file needs a service of the Daemon, because these services are not available to it. If the Daemon dies while the environment runs, the next SSH connection can restart it (see [Daemon reference](daemon/reference.md#process)).

## Where an MCP server runs

A server with an `image` runs in its own MicroVM. An MCP server is code that the user did not write. If an attacker compromises it, it must not see the agent or the other MCP servers. In its own MicroVM, it sees neither.

The sandbox never reaches an MCP Toolset over the network. The values and the secrets of such a server go to its own MicroVM, not to the sandbox. For a value in `secrets`, the MCP Toolset holds a secret placeholder. msb puts the real value in place of the placeholder, only in the HTTP headers of requests to the hosts in `sendTo`.

A server with a `command` and no `image` is a Host server. It runs on the Host with the rights of the user, with no MicroVM around it. Use it for a server that needs the Host, or that you already run in your own sandbox tool. See [Host MCP servers](security-model.md#host-mcp-servers).

## How an agent reaches an MCP server

la boiste carries the bytes of a server. It does not speak MCP. So a server behaves as when the agent runs it itself: its names, its features and its sessions are its own.

![The agent runs lbguest mcp connect, or calls a local port. lbguest reaches the MCP service of the Daemon over vsock. The service carries the bytes to a server in a MicroVM, or to a process on the Host.](assets/diagrams/mcp-servers.svg)

The agent declares each server in its own configuration: a command for a stdio server, a URL for an HTTP server. La boiste writes nothing in the configuration of an agent CLI. It writes the list in `/etc/la-boiste/mcp.json`. The commands are in the [mcp-servers example](../examples/mcp-servers/README.md#connect-the-agent). The facts of each path are in [Daemon reference](daemon/reference.md#mcp-service).

The reason for this design is in [About the technical choices](technical-choices.md#no-mcp-aggregator).

## Differences from a local run

An MCP server that runs through la boiste differs from the same server that the agent starts itself in these ways:

- It runs outside the sandbox. A Host server sees the files of the Host, not the code in the sandbox. A server in a MicroVM sees only its image and its mounts. So a server that must work on the code of the project belongs in the sandbox: declare it in the agent, not in the Boistefile.
- A Host server takes the environment of the Daemon, plus its `env`, not the environment of the shell of the agent. It runs in the folder of the configuration file.
- A server follows the life of the environment: `stop` ends it.
- Its error output goes to the log of the Daemon (`la-boiste logs`), not to the agent.
- Its exit code is not passed to the agent.
- A Daemon that is killed hard can leave a Host process.
- A Daemon that an SSH connection restarts takes the environment of that process.

## Why credentials and keys stay on the Host

The sandbox runs code that can be wrong or hostile. A secret in the sandbox can leak. So the credentials that la boiste manages stay on the Host: the values in `secrets`, the registry credentials and the SSH private keys.

The user can still put a value in a MicroVM, on purpose:

- A value in `env` enters the MicroVM. Each process in it can read the value, the agent included.
- A Host file that a mount gives to a MicroVM is in that MicroVM.
- A value in `secrets` enters the MicroVM as a placeholder only. msb holds the real value on the Host.
- The sign-in of an agent CLI is in the files of its volume, in the sandbox. See [Secrets reference](sandbox/secrets.md#sign-in-of-an-agent-cli).

The registry proxy adds the registry credentials on the Host. The SSH agent filter lets the sandbox ask for a signature, but it never gives the private key. The filter accepts only the declared keys. It signs any data with them, so a declared key can also authenticate an SSH connection. If an attacker compromises the sandbox, the attacker can ask for signatures while the environment runs. The attacker cannot take the key away.

## Limits

The limits of this design are in [About the security model](security-model.md#known-limits). The main ones are these:

- The agent can be root in its sandbox.
- msb decrypts the HTTPS traffic of the sandbox.
- A value in `env` or a mounted Host file is readable in its MicroVM.
- A Host MCP server is a way from the sandbox to the Host.
- The registry proxy is open to every public registry by default. See [The open registry proxy](security-model.md#the-open-registry-proxy).
- msb keeps its own state on the Host, out of the state directory.

For the split of the Go code into packages, see [Code layout](code-layout.md).
