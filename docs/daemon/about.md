---
titre: About the Daemon
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# About the Daemon

This document explains what the Daemon does and why it exists. The terms are in the [Glossary](../glossary.md). The place of the Daemon among the other components is in [About the components and how they communicate](../architecture.md). The facts and values are in the [Daemon reference](reference.md). The steps are in [How to check and restart the Daemon](how-to-operate.md).

## Why a sandbox needs a Daemon

The sandbox has no network route to the Host. This is a design choice: a route would expose every service that listens on the Host. But the agents need some services of the Host. They need to pull images, to sign commits, and to call MCP servers.

The Daemon provides these services. It is a process on the Host. It exists only while the environment runs, and each environment has its own Daemon. The sandbox talks to the Daemon through one vsock channel. The Daemon decides what is at the other end of the channel.

```mermaid
flowchart LR
    subgraph Host["Host"]
        subgraph D["Daemon"]
            RP["Registry proxy"]
            AF["SSH agent filter"]
            MR["MCP relay"]
        end
        SA["Host SSH agent"]
        MCP["MCP Toolset (MicroVM)"]
    end
    subgraph S["Sandbox (MicroVM)"]
        GR["Guest relays"]
        T["Container engine, git, agents"]
    end
    T --> GR
    GR <-->|"vsock channel"| D
    RP -->|"adds credentials"| Reg["Registries"]
    AF -->|"declared keys only"| SA
    MR --> MCP
    D -.->|"starts, repairs"| S
```

## What the Daemon does

The Daemon does five jobs.

**It serves the registry proxy.** The container engine in the sandbox pulls and pushes images through the proxy. The proxy runs inside the Daemon. It adds the registry credentials on the Host, so the sandbox never holds them. It allows a push only to the declared repositories. The sandbox does not use the network allow list for this traffic. The proxy is open to every public registry by default. See [The open registry proxy](../security-model.md#the-open-registry-proxy).

**It filters the SSH agent.** The sandbox asks the Daemon to sign with an SSH key. The filter lists and signs with the declared keys only. It refuses all other requests. The private key stays in the SSH agent of the Host. Commit signing uses this path. A `git push` over SSH to a real forge was not tested, and the network filter can block SSH to the forge. See [How to sign commits from the sandbox](../sandbox/how-to-sign-commits.md).

**It relays MCP calls.** Each MCP server runs in its own MicroVM. The sandbox cannot reach it over the network. The Daemon relays the calls from the sandbox to the MCP server.

**It keeps the sandbox running.** Every second, the Daemon checks that the MicroVM runs and that its services work. If the MicroVM stops, the Daemon starts it again. If the MicroVM does not exist, the Daemon creates it. If a service in the sandbox is missing, the Daemon installs or restarts it. This is the provisioning.

**It stops the sandbox in a safe order.** A stop without a clean shutdown corrupted the cache of the container engine in the experiments. So `la-boiste stop` asks the Daemon to stop the agents and the engines first, then the MicroVM. The sequence and the failure case are in [Daemon reference](reference.md#stop-sequence).

## Why the Daemon has no system service

The Daemon is not a `launchd` or `systemd` service. The CLI starts it with `la-boiste start`, as a detached process. It uses no root access and changes no system file. All its files are in the state directory. msb keeps its own state outside this directory. See [CLI and the Host](../cli/host-integration.md#files-of-msb).

A process that nobody supervises can die. The design handles this in two ways:

- The next SSH connection starts the Daemon again if it is dead. The `ProxyCommand` of the SSH client calls the CLI, and the CLI does this check.
- Locks show if a process is alive. A held lock means the process lives. A process ID can be reused by another process, so the Daemon does not use it.

The experiments also used a second small process that restarts the Daemon after each exit. The product has not yet decided if it keeps this process. See the limits below.

## Why the guest relays are not the security boundary

The guest relays run in the sandbox. A root agent can stop them or change them. This is not a risk to the Host. If a guest relay is dead, the service fails and nothing leaks. All the checks are on the Host side, in the Daemon.

## What happens when something fails

| Event | What the Daemon does |
|---|---|
| The Daemon process dies | The sandbox keeps running, without its services. The next Daemon takes the MicroVM back. It kills the old guest relays, which closes the dead connections, and starts new relays. |
| The MicroVM dies | The Daemon sees it in about one second. It starts the MicroVM and provisions it again. |
| A user stops the MicroVM with `msb stop` | The Daemon starts it again. Use `la-boiste stop` to stop an environment. |
| The provisioning fails | The Daemon tries again every second while the MicroVM runs. The Daemon is not ready until the provisioning succeeds. |
| A registry secret is not set | The Daemon starts without that registry. Pulls and pushes to it fail. Nothing leaks. |

While no Daemon runs, a connection from the sandbox stays blocked. Nothing leaks, because the sandbox has no route to the Host.

## Limits

- The Daemon holds one channel for all services. Each route of the channel accepts at most 256 connections. The clients of one route share this limit.
- The sandbox has no services between the death of the Daemon and the start of the new one. The experiments measured 0.65 s with a restarter process that runs the Daemon again, and about 3.5 seconds after a MicroVM crash. The product may not keep the restarter. The time of the `ProxyCommand` path is not measured.
- If nothing restarts a dead Daemon, the sandbox has no services until the next SSH connection.
- The Daemon reads registry secrets when it starts. A Daemon that an SSH connection starts after a Host reboot does not have the environment variables of the user. The registry is then skipped. The product must read the secrets from a secret store when it uses them. See [Secret sources](../cli/host-integration.md#secret-sources).
- A process of the same Host user can reach the host sockets of the Daemon. The state directory has mode 0700, so other Host users cannot.
- For what was not tested, see [Platforms](../platforms.md). One run on one Mac gave all the results, with no statistics.
