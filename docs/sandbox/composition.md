---
titre: About the sandbox and its ecosystem
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# About the sandbox and its ecosystem

This document answers one question: what makes a sandbox, and why is it built this way? It discusses the parts of the sandbox, the parts around it, its lifecycle and its accepted limits. The terms are in the [Glossary](../glossary.md). The facts (paths, users, sizes, measures) are in the [Sandbox reference](reference.md).

## The problem

An AI coding agent needs a real machine. It installs packages, runs tests, builds images and makes commits. It also runs code that nobody read, and it can be wrong or hostile.

A plain container on the Host shares the kernel of the Host. A full virtual machine is slow to start and heavy to keep. La boiste uses a MicroVM: a small virtual machine with its own kernel, which starts in a few seconds. The reasons for this choice are in [About the technical choices](../technical-choices.md).

The MicroVM is only the isolation technology. The sandbox is the product concept: the place where the agents of one environment do their work. The sandbox needs other parts to be useful. Together, these parts make one environment.

## What is inside the sandbox

A sandbox is a MicroVM that runs one image. The image holds the tools. These are a Wolfi base, the agent CLIs (the harness), the tools that `mise` installs and the dotfiles of the user. As an option, the image also holds one container engine.

The image is immutable. The agent CLIs do not update themselves. A change of a tool means a new image and a rebuild. This rule makes the content of a sandbox predictable. Two sandboxes from one image start with the same tools.

The runtime adds at each start what must not be in the image: a new registry proxy token and a new CA for each instance. It writes them in paths that no volume can hold. Thus a token never survives in a volume, and an image never holds a token.

Inside the sandbox, small guest relays connect local sockets and ports to the vsock channel. Through them, the agent signs commits, pulls images and calls MCP servers. The agent sees a local socket or a local port. It does not see the Host.

## What is around the sandbox

```mermaid
flowchart LR
    ADE["ADE"]
    subgraph Host["Host"]
        CLI["CLI"]
        subgraph Daemon["Daemon (one per environment)"]
            RP["Registry proxy (Toolset)"]
            AF["SSH agent filter"]
            AGG["MCP aggregator"]
        end
        SB["Sandbox (MicroVM)"]
        MCP1["MCP Toolset (MicroVM)"]
        BLD["Builder (MicroVM, only during a build)"]
    end
    ADE -->|"SSH"| SB
    CLI -->|"starts"| Daemon
    CLI -->|"builds the image"| BLD
    SB <-->|"vsock channel"| Daemon
    AGG -->|"MCP calls"| MCP1
```

Four kinds of parts surround the sandbox:

- **The CLI.** The user types `la-boiste` commands on the Host. See [About the design of the CLI](../cli/design.md).
- **The Daemon.** A Host process that lives as long as the environment. It carries the vsock channel and holds the Host-side Toolsets. See [About the Daemon](../daemon/about.md).
- **The Toolsets.** Side tools that the agents use. The registry proxy runs inside the Daemon. Each MCP server runs in its own MicroVM. The MCP aggregator in the Daemon shows all their tools to the agent on one URL.
- **The ADE.** For example Orca. It connects to the sandbox over SSH, creates the worktrees and runs the agent sessions. La boiste gives the SSH target and nothing more.

The flows between these parts are in [About the components and how they communicate](../architecture.md).

## How many MicroVMs, and why

Each choice follows the trust of the code:

- **The sandbox gets one MicroVM.** All agents of one environment share it. They work on the same projects and use the same tools, so a split between them gives little.
- **Each MCP server gets its own MicroVM.** An MCP server is code that the user did not write. In its own MicroVM, a compromised server sees neither the agent nor the other MCP servers. Its secrets also stay out of the sandbox.
- **The registry proxy stays in the Daemon.** It must hold the registry credentials, and these credentials must stay on the Host. A MicroVM for the proxy would put them in a guest. The proxy is also small and trusted code of la boiste.
- **The builder gets a temporary MicroVM.** The build needs another network than the sandbox: package mirrors and release servers, which the agent does not need. A build secret goes to one build step only and never reaches the image.

A design with one MicroVM for all parts is simpler. It also puts the MCP secrets and the agent in the same place. A design with one MicroVM for each agent gives stronger walls between agents. The cost is memory and start time for each agent, and the agents of one project gain little from it.

## Why the agent user is not a security wall

The agents run as a separate user, `agent`. This looks like a security wall. With `docker`, it is not one. The group `docker` is equal to `root` in the sandbox. So the agent can be root in its own sandbox, for the life of the instance.

La boiste accepts this. The security boundary is the MicroVM and the controls on the Host: the network filter of msb, the Daemon and the secrets on the Host. A root user in the sandbox cannot change any of them. This is why the [network filter is outside the sandbox](../architecture.md#why-the-network-filter-is-outside-the-sandbox).

A user who wants an agent that is not root can choose `podman` in rootless mode. The tests did not check that the agent has no other path to root. The users and groups are in the [Sandbox reference](reference.md#users-and-rights).

## Why a rebuild is normal

A rebuild makes a new sandbox from the image. All files outside the declared volumes go away. Only the declared volumes stay.

This design makes the rebuild the normal way to change the tools. The user changes the configuration, the CLI builds a new image, and a rebuild applies it. The projects, the agent data and the engine cache stay, if the user declared them as volumes. Everything else comes back clean. A sandbox thus cannot drift far from its image over time.

The engine cache needs a `disk` volume to survive. Without it, the engine storage is in memory and is lost at each stop. The volume kinds and the reserved paths are in the [Sandbox reference](reference.md#storage).

## Lifecycle

A sandbox is running or stopped. A rebuild replaces it with a new sandbox. A removal ends it. The [CLI commands](../cli/commands.md) give the exact behavior of each step.

```mermaid
stateDiagram-v2
    [*] --> Running: start
    Running --> Stopped: stop
    Stopped --> Running: start
    Running --> Running: rebuild (new sandbox, same volumes)
    Stopped --> [*]: remove
```

### Why the stop is a procedure

A MicroVM can stop in one instant, like a power cut. The tests show the cost:

- The engine cache broke after a kill with no engine stop and no `sync`.
- The writes of the last seconds were lost.
- The lock of an ADE server stayed in a volume, and the new server refused to start.

So the stop is a procedure, not a signal. The Daemon asks the agent processes and the engines to stop, and waits. Then it kills only the agent processes that remain. It never kills an engine, because a killed engine is the cause of the corrupt cache. Then it writes the data to the disk and stops the MicroVM.

If a process survives or an engine does not stop cleanly, the Daemon stops the MicroVM anyway and `stop` reports the failure. The user then knows that the state is not clean. The next start can find a stale lock in a volume. The sequence is in the [Daemon reference](../daemon/reference.md#stop-sequence). The recorded effects of a kill are in the [Sandbox reference](reference.md#effects-of-a-kill). The recovery is in [How to recover after a crash](how-to-recover-after-a-crash.md).

The same reason applies before a disk snapshot: stop the sandbox first. Snapshots are deferred. See [How to use snapshots](how-to-use-snapshots.md).

## Accepted limits

La boiste knows these limits. It accepts them, or the tests do not cover them.

- **The agent can be root in its sandbox** when the image has `docker`. The boundary is the MicroVM and the Host controls.
- **Two mounts of one `disk` volume can corrupt it.** The schema refuses two mounts of one `disk` volume in one file. msb gets each volume as `<name>_<volume>` (proposal), so two environments with different names do not share a volume. Two files with the same `name` are the same environment.
- **The data after a crash is not guaranteed.** Writes of the last seconds can be lost, and the engine cache can break.
- **The base image is not pinned.** A new Wolfi image can change the content of a rebuild.
- **The `podman` build wrappers protect the build steps, not the agent.** The agent can call the real binary. See the [Secrets reference](secrets.md).
- **A real agent session was never tested.** No agent CLI signed in and ran in the tests.

The global list of untested points is in [Platforms](../platforms.md#not-tested). The network limits are in [About the network of a sandbox](network.md). The threat model is in [About the security model](../security-model.md).

## See also

- [Sandbox reference](reference.md)
- [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md)
- [About the Daemon](../daemon/about.md)
- [About the configuration](../configuration.md)
