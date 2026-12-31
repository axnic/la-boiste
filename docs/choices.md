# Technical choices

## msb

msb runs the MicroVMs, rather than smolvm. See [msb](architecture/README.md#msb).
It filters the network on domain names, has named volumes on macOS, and starts faster.
Tests: [01-sandbox-vm](https://github.com/axnic/la-boiste/tree/experimentations/01-sandbox-vm).

## BuildKit

Images build with [BuildKit in a MicroVM](architecture/builder.md), rather than buildah or Docker on the Host.
It gives a typed Go client and structured progress, needs no Docker on the Host, and takes a network list per build.
Tests: [02-build-image](https://github.com/axnic/la-boiste/tree/experimentations/02-build-image).

## Wolfi mise

The [managed image](configuration/mise.md) is Wolfi with tools from mise.
Wolfi is a small base with glibc and `apk`. mise installs the tools at build time, so the Host does not need it.
Tests: [06-managed-image](https://github.com/axnic/la-boiste/tree/experimentations/06-managed-image).

## CUE

One [CUE file](configuration/README.md#file) describes a sandbox, with no user or project levels.
CUE gives types, sets that merge, and reuse. Levels would let a file in a repository widen your network.

## vsock

The sandbox reaches the Host through [one vsock channel](architecture/connections.md#channel), not a network route.
A route exposes every service that listens on the Host. With vsock, the Daemon chooses each service.
Tests: [04-host-channel](https://github.com/axnic/la-boiste/tree/experimentations/04-host-channel).

## Daemon

Each sandbox has [its own Daemon](architecture/daemon.md#daemon), rather than a system service.
The Host needs no root access and no system file change. After `stop`, no la boiste process stays.

## Clone

You [clone the code in the sandbox](getting-started.md#your-code). la boiste does not mount a Host folder.
An agent that writes files on the Host can change files that the Host runs later. See
[volumes and Host files](security/mcp-builder-volumes.md#volumes).

## No aggregator

la boiste carries the bytes of [each MCP server](architecture/connections.md#mcp). An earlier aggregator is gone.
It was much code, changed how servers behaved, and read untrusted output next to the registry credentials.
Tests: [11](https://github.com/axnic/la-boiste/tree/experimentations/11-mcp-aggregator) and
[12](https://github.com/axnic/la-boiste/tree/experimentations/12-mcp-aggregator-full).

## Others

la boiste started from two needs: keep the SSH workflow of an ADE, and [describe](getting-started.md#what-it-is)
the tools of an agent as code.

| Other | Difference |
|---|---|
| [coop](https://github.com/trailofbits/coop) | One disposable VM per project. Choose it for that simplicity. |
| [paddock](https://github.com/vakovalskii/paddock) | A server for several people, with a web UI. la boiste is for one person. |
| Dev container | Shares a kernel. Network filter and secrets are yours to set up. It has a larger ecosystem. |
