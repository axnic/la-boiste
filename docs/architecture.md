---
titre: About the components and how they communicate
statut: draft
date: 2026-12-20
auteur: Alexandre
---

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
        MVM["MCP Toolset (MicroVM)"]
    end

    User -->|"commands"| CLI
    CLI -->|"builds images"| MSB
    CLI -->|"starts it,<br/>asks it to stop"| Daemon
    Daemon -->|"creates, starts,<br/>stops the sandbox"| MSB
    ADE -->|"SSH (ProxyCommand calls the CLI,<br/>msb SSH stream)"| SSHD
    CLI -.->|"restarts the Daemon<br/>if it is dead"| Daemon
    GR <-->|"vsock channel:<br/>registry, SSH agent signing, MCP"| Daemon
    AF -->|"declared keys only"| SSHA
    RP -->|"registry credentials<br/>added on the Host"| Internet
    Daemon -->|"relays MCP calls"| MVM
    AVM -->|"declared domains only"| NF
    MVM -->|"declared domains only"| NF
    NF --> Internet
```

The ADE connects with SSH. The `ProxyCommand` of the SSH client calls the CLI. The CLI opens the msb SSH stream to the sandbox. If the Daemon is dead, the CLI restarts it.

Inside the sandbox, the guest relays connect the tools to the vsock channel. The container engine uses the channel for registry traffic. The SSH client uses it to ask for signatures. The agents use it to call MCP servers.

The sandbox reaches the Internet only for the declared domains, through msb. A git push to a real forge also uses this path, but this is not tested. The egress filter is for HTTP and TLS, so it can block SSH to the forge. The Host key signs the commit through the SSH agent filter.

## Why one vsock channel and no route to the Host

A network route to the Host exposes every service that listens on the Host. This includes services that the user forgot. The sandbox has no such route. It has one vsock channel, and the Daemon decides what is on the other end.

Each service that the sandbox can reach is an explicit choice of the Daemon. A service that the Daemon does not relay does not exist for the sandbox.

## Why the network filter is outside the sandbox

The agent can be root in its sandbox. A root user can change firewall rules, routes and DNS settings inside the sandbox. So a filter in the sandbox is not a boundary.

msb applies the filter outside the sandbox. The agent cannot reach it. The agent cannot change the allow list, whatever its privileges.

## Why the Daemon lives only with the environment

The Daemon exists only while the environment runs. It starts with the environment and stops with it. It is not a `launchd` or `systemd` service.

Thus no process of la boiste stays on the Host when the user stops the environment. The MicroVMs of the MCP Toolsets stop with the environment. msb keeps its state on the Host as files. The tests confirmed that the sandbox MicroVM stopped at each stop. For an MCP Toolset MicroVM, one test saw an msb removal command that did not return, although the MicroVM stopped. The Host needs no root access and no change to a system file. A sandbox without its Daemon has no use, because the services of the Host are not available to it. If the Daemon dies while the environment runs, the next SSH connection restarts it.

## Why MCP servers get their own MicroVM

An MCP server is code that the user did not write. If an attacker compromises it, it must not see the agent or the other MCP servers. Each MCP server runs in its own MicroVM, so it sees neither.

The Daemon relays the MCP calls. The sandbox never reaches the MCP Toolset over the network. The secrets of an MCP server stay in its own MicroVM, out of the sandbox. The MCP Toolset holds a secret placeholder. msb puts the real value in place of the placeholder, only in requests to a declared domain.

## Why credentials and keys stay on the Host

The sandbox runs code that can be wrong or hostile. A secret in the sandbox can leak. So the secrets stay on the Host.

The registry proxy adds the registry credentials on the Host. The SSH agent filter lets the sandbox ask for a signature, but it never gives the private key. The filter accepts only the declared keys and only signing requests. If an attacker compromises the sandbox, the attacker can ask for signatures while the environment runs. The attacker cannot take the key away.

## Limits

The limits of this design are in [About the security model](security-model.md#accepted-choices-and-limits). The main ones are these:

- The agent can be root in its sandbox.
- msb decrypts the HTTPS traffic of the sandbox.
- The registry proxy is open to every public registry by default. See [The open registry proxy](security-model.md#the-open-registry-proxy).
- msb keeps its own state on the Host, out of the state directory.
