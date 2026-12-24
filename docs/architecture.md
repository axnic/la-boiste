# About the components and how they communicate

This document explains how the parts of la boiste fit together and why. The terms are in the [Glossary](glossary.md).

> **In short.** The CLI runs on the Host and starts one Daemon for each environment. The sandbox is a MicroVM. msb filters its network outside the MicroVM. The sandbox has no network route to the Host. It reaches the Host over a few channels of msb (see [Components and channels](#components-and-channels)): one vsock channel to the Daemon, which serves the registry proxy, the SSH agent filter and the MCP aggregator (each one only when the file needs it: see [Services](daemon/reference.md#services)), and the virtiofs of its volumes. The builder is a MicroVM that builds the image. Each MCP server has its own MicroVM. Credentials and keys stay on the Host. The ADE connects over SSH through `la-boiste connect`.

La boiste runs AI coding agents in a sandbox on the Host. The sandbox runs in a MicroVM, which is the isolation technology. A user drives the agents from an ADE over SSH. The design has one goal: the agent does the work, but it gets no more access than the user declared.

## Overview

![Overview: the CLI starts one Daemon for each environment and opens SSH to the sandbox. msb filters the network of the sandbox. The Daemon serves the registry proxy, the SSH agent filter and the MCP aggregator over one vsock channel.](assets/diagrams/how-it-works.svg)

## Components and channels

| Component | Where it runs | Lifetime | Channel |
|---|---|---|---|
| CLI | A process of the Host | One command | Starts the Daemon, asks it for its state, and opens the SSH stream of msb to the sandbox |
| Daemon | A process of the Host, one for each environment | From `start` to `stop` (see [Daemon reference](daemon/reference.md#process)) | The vsock channel to the sandbox. A control path from the CLI. It creates and stops the sandbox. |
| msb | On the Host, with the SDK that the CLI links. One process of the Host for each MicroVM, with the rights of the user. Other processes: not known | While the environment runs | Filters the network of the sandbox outside the MicroVM, ends TLS for the declared hosts, and holds the real values of `secrets` (see [Secrets reference](sandbox/secrets.md)). The Daemon and the CLI call it through its SDK. |
| Sandbox | A MicroVM, started by msb | While the environment runs | The vsock channel to the Daemon, the network path of msb, virtiofs for its volumes and Host files, the SSH stream and the control path of msb |
| MCP Toolset | A MicroVM for each MCP server | While the environment runs | The aggregator in the Daemon calls it over stdio or HTTP. It has its own network path. |
| Guest relays | Processes in the sandbox | While the sandbox runs | Link the vsock channel to a local address: the registry proxy, the SSH agent and the MCP aggregator (see [Services](daemon/reference.md#services)) |
| Builder | A MicroVM, one for the Host, shared by all the environments | Created at the first build and stopped after each build. Its disk stays. | The CLI reaches BuildKit on a port of the Host. The network path of msb applies `build.allowOutbound`. |

The same channels are in [Three boundaries](security-model.md#three-boundaries). The image comes from a Dockerfile or from the library `mise`. The CLI sends the build context to BuildKit in the builder, which runs each step with the closed build network and keeps the layers in its cache. The CLI hands the built image to msb. For the facts of the builder, see [Builder](sandbox/reference.md#builder). For the files on the disk of the Host, see [State directory](daemon/reference.md#state-directory) and [msb data on the Host](sandbox/reference.md#msb-data-on-the-host).

## Who talks to whom

![How the parts of la boiste talk to each other: the CLI, the Daemon with its three services, msb, the sandbox, the MCP servers, the ADE and the Internet.](assets/diagrams/who-talks-to-whom.svg)

The user writes one configuration file. `start` saves a frozen copy of the resolved configuration, with no secret value, in the state directory. The Daemon takes its configuration from this copy only. It also reads the sources of `env` and `secrets` on the Host, and gives the values to msb.

The ADE connects with SSH. The `ProxyCommand` of the SSH client calls the CLI. The CLI opens the msb SSH stream to the sandbox. If the Daemon is dead, the CLI can restart it. The rule is in [Daemon reference](daemon/reference.md#process).

Inside the sandbox, the guest relays connect the tools to the vsock channel. The container engine uses the channel for registry traffic. The SSH client uses it to ask for signatures. The agents use it to call the MCP aggregator on one URL.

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

## Why MCP servers get their own MicroVM

An MCP server is code that the user did not write. If an attacker compromises it, it must not see the agent or the other MCP servers. Each MCP server runs in its own MicroVM, so it sees neither.

The sandbox never reaches an MCP Toolset over the network. The values and the secrets of an MCP server go to its own MicroVM, not to the sandbox. For a value in `secrets`, the MCP Toolset holds a secret placeholder. msb puts the real value in place of the placeholder, only in the HTTP headers of requests to the hosts in `sendTo`.

## Why one MCP aggregator

The agent uses one URL in the sandbox for all MCP servers: `http://127.0.0.1:4483/mcp`. The URL does not change when the user adds a server. So the user declares it once for each agent CLI, in the configuration of that CLI. La boiste writes nothing in the configuration of an agent CLI. With `agentic.<harness>.#use`, this configuration is in the volume of the harness, so the declaration stays after a rebuild. The commands are in the [mcp-servers example](../examples/mcp-servers/README.md#connect-the-agent).

The aggregator is a vMCP server: one MCP server that shows all the MCP servers. It carries all MCP features, not only tools. It is in Go, with the official MCP Go SDK, and it runs in the Daemon. The path of a call is this:

![The agent calls one URL on a guest relay, which reaches the aggregator in the Daemon over vsock. The aggregator reaches each MCP server MicroVM over stdio or HTTP.](assets/diagrams/mcp-aggregator.svg)

- For a `stdio` server (`transport: "stdio"`), the aggregator starts the command in the MicroVM through the msb SDK and uses its input and output. The image needs no `socat` and no shell relay.
- For a `streamable-http` server (`transport: "streamable-http"`), the aggregator connects to `port` and `path` (default `/mcp`) of the MicroVM.
- A tool gets the name `<server>_<tool>`. A server name has no `_`, so the first `_` separates the two parts.
- A prompt gets the name `<server>_<prompt>`. A resource gets the URI `boiste://<server>/` followed by its original URI.
- The aggregator opens one backend session to each server for each agent session when the server has `sessions: "perClient"`. It initializes that session with the capabilities of that agent. So each agent has its own state in a server, if the server does not keep its state in a file. The user configures the storage of a server: see the [example of MCP servers](../examples/mcp-servers/README.md#state-of-a-server-for-each-session). For a stdio server, each agent session starts one process in the MicroVM of the server. The process stops when the agent session ends.
- A request of a server, for example sampling, roots or elicitation, goes to the agent session that owns the backend session.
- The setting `sessions: "shared"` of a server gives one backend session for all agent sessions. The agents then share the state of the server. Use it for a server with no state, to start fewer processes, or for a server with its state in one file that two processes must not write (the `memory` server of the [mcp-servers example](../examples/mcp-servers/README.md)).

A dead server does not stop the aggregator or the other servers. Its tools leave the list, and a call to one of them gives a tool error that names the server. The Daemon starts the server again after a delay, and the tools come back in the same session of the agent. The aggregator sends `list_changed` at each change. It limits the time of each call (2 minutes) and the size of each answer (1 MiB). The example [mcp-servers](../examples/mcp-servers/README.md) runs it. The rules of each feature are in [Daemon reference](daemon/reference.md#mcp-aggregator).

The reasons for one aggregator, and the alternative that the author did not keep, are in [About the technical choices](technical-choices.md#the-mcp-aggregator).

The aggregator reads the output of servers that nobody trusts, in the Daemon, which also holds the registry credentials. This is a cost. The aggregator does not judge the content of tool descriptions, results, prompts or resources, so a hostile server can put instructions in them. See [About the security model](security-model.md#the-mcp-aggregator).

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
- The Daemon parses the output of untrusted MCP servers.
- The registry proxy is open to every public registry by default. See [The open registry proxy](security-model.md#the-open-registry-proxy).
- msb keeps its own state on the Host, out of the state directory.

For the split of the Go code into packages, see [Code layout](code-layout.md).
