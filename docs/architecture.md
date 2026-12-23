# About the components and how they communicate

This document explains how the parts of la boiste fit together and why. The terms are in the [Glossary](glossary.md).

La boiste runs AI coding agents in a sandbox on the Host. The sandbox runs in a MicroVM, which is the isolation technology. A user drives the agents from an ADE over SSH. The design has one goal: the agent does the work, but it gets no more access than the user declared.

## Who talks to whom

```mermaid
flowchart LR
    User["User"]
    ADE["ADE"]
    Internet["Internet<br/>declared domains,<br/>public registries,<br/>git forge"]

    subgraph Host["Host"]
        CLI["CLI"]
        SSHA["Host SSH agent"]
        subgraph Daemon["Daemon"]
            RP["Registry proxy"]
            AF["SSH agent filter"]
            AGG["MCP aggregator"]
        end
        subgraph MSB["msb (microsandbox runtime)"]
            NF["Network filter<br/>TLS interception<br/>DNS proxy<br/>Secret substitution"]
        end
        subgraph AVM["Sandbox (MicroVM)"]
            SSHD["sshd"]
            GR["Guest relays"]
            CE["Container engine"]
            AG["Agents"]
        end
        MVM["MCP Toolsets<br/>(one MicroVM each)"]
    end

    User -->|"commands"| CLI
    CLI -->|"builds images"| MSB
    CLI -->|"starts it,<br/>asks it to stop"| Daemon
    Daemon -->|"creates, starts,<br/>stops the sandbox"| MSB
    ADE -->|"SSH (ProxyCommand calls the CLI,<br/>msb SSH stream)"| SSHD
    CLI -.->|"restarts a dead Daemon<br/>if the file is unchanged"| Daemon
    GR <-->|"vsock channel:<br/>registry, SSH agent signing, MCP"| Daemon
    AF -->|"declared keys only"| SSHA
    RP -->|"registry credentials<br/>added on the Host"| Internet
    AGG -->|"stdio through msb,<br/>or HTTP"| MVM
    AVM -->|"declared domains only"| NF
    MVM -->|"declared domains only"| NF
    NF --> Internet
```

The user writes one configuration file. `start` saves a frozen copy of the resolved configuration, with no secret value, in the state directory. The Daemon reads this copy only.

The ADE connects with SSH. The `ProxyCommand` of the SSH client calls the CLI. The CLI opens the msb SSH stream to the sandbox. If the Daemon is dead, the CLI can restart it. The rule is in [Daemon reference](daemon/reference.md#process).

Inside the sandbox, the guest relays connect the tools to the vsock channel. The container engine uses the channel for registry traffic. The SSH client uses it to ask for signatures. The agents use it to call the MCP aggregator on one URL.

The sandbox reaches the Internet only for the declared domains, through msb. A git push to a real forge also uses this path. The egress filter is for HTTP and TLS, so it can block SSH to the forge.

The signature of a commit is a different path. `git` in the sandbox asks the SSH agent filter, over the vsock channel, to sign the commit with the declared key of the Host. The signature happens before the push, and it does not use the network.

## Why one vsock channel and no route to the Host

A network route to the Host exposes every service that listens on the Host. This includes services that the user forgot. The sandbox has no such route. It has one vsock channel, and the Daemon decides what is on the other end.

Each service that the sandbox can reach is an explicit choice of the Daemon. A service that the Daemon does not relay does not exist for the sandbox.

## Why the network filter is outside the sandbox

The agent can be root in its sandbox. A root user can change firewall rules, routes and DNS settings inside the sandbox. So a filter in the sandbox is not a boundary.

msb applies the filter outside the sandbox. The agent cannot reach it. The agent cannot change the allow list, whatever its privileges.

## Why the Daemon lives only with the environment

The Daemon exists only while the environment runs. It starts with the environment and stops with it. It is not a `launchd` or `systemd` service.

Thus no process of la boiste stays on the Host when the user stops the environment. The MicroVMs of the MCP Toolsets stop with the environment. msb keeps its state on the Host as files. An msb removal command of an MCP Toolset MicroVM can fail to return, although the MicroVM stopped. The Host needs no root access and no change to a system file. A sandbox without its Daemon has no use, because the services of the Host are not available to it. If the Daemon dies while the environment runs, the next SSH connection can restart it (see [Daemon reference](daemon/reference.md#process)).

## Why MCP servers get their own MicroVM

An MCP server is code that the user did not write. If an attacker compromises it, it must not see the agent or the other MCP servers. Each MCP server runs in its own MicroVM, so it sees neither.

The sandbox never reaches an MCP Toolset over the network. The values and the secrets of an MCP server go to its own MicroVM, not to the sandbox. For a value in `secrets`, the MCP Toolset holds a secret placeholder. msb puts the real value in place of the placeholder, only in the HTTP headers of requests to the hosts in `sendTo`.

## Why one MCP aggregator

The agent uses one URL in the sandbox for all MCP servers: `http://127.0.0.1:4483/mcp`. The URL does not change when the user adds a server. So the user declares it once for each agent CLI, in the dotfiles. La boiste writes nothing in the configuration of an agent CLI.

The aggregator is a vMCP server: one MCP server that shows all the MCP servers. It carries all MCP features, not only tools. It is in Go, with the official MCP Go SDK, and it runs in the Daemon. The path of a call is this:

```mermaid
flowchart LR
    A["Agent in the sandbox"] -->|"one URL"| R["Guest relay"]
    R -->|"vsock"| V["Aggregator (in the Daemon)"]
    V -->|"stdio, through the msb SDK"| S["MCP server (MicroVM)"]
    V -->|"HTTP"| H["MCP server (MicroVM)"]
```

- For a `stdio` server (`transport: "stdio"`), the aggregator starts the command in the MicroVM through the msb SDK and uses its input and output. The image needs no `socat` and no shell relay.
- For a `streamable-http` server (`transport: "streamable-http"`), the aggregator connects to `port` and `path` (default `/mcp`) of the MicroVM.
- A tool gets the name `<server>_<tool>`. A server name has no `_`, so the first `_` separates the two parts.
- A prompt gets the name `<server>_<prompt>`. A resource gets the URI `boiste://<server>/` followed by its original URI.
- The aggregator opens one backend session to each server for each agent session when the server has `sessions: "perClient"`. It initializes that session with the capabilities of that agent. So each agent has its own state in a server, if the server does not keep its state in a file. The user configures the storage of a server: see the [example of MCP servers](../examples/mcp-servers/README.md#state-of-a-server-for-each-session). For a stdio server, each agent session starts one process in the MicroVM of the server. The process stops when the agent session ends.
- A request of a server, for example sampling, roots or elicitation, goes to the agent session that owns the backend session.
- The setting `sessions: "shared"` of a server gives one backend session for all agent sessions. The agents then share the state of the server. Use it for a server with no state, to start fewer processes.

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

The limits of this design are in [About the security model](security-model.md#accepted-choices-and-limits). The main ones are these:

- The agent can be root in its sandbox.
- msb decrypts the HTTPS traffic of the sandbox.
- A value in `env` or a mounted Host file is readable in its MicroVM.
- The Daemon parses the output of untrusted MCP servers.
- The registry proxy is open to every public registry by default. See [The open registry proxy](security-model.md#the-open-registry-proxy).
- msb keeps its own state on the Host, out of the state directory.

For the split of the Go code into packages, see [Code layout](code-layout.md).
