---
titre: Platforms
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# Platforms

This document lists the Host platforms, the versions and the resources of la boiste. It also lists what the tests did not cover. The terms are in the [Glossary](glossary.md).

## Host

| Item | Value |
|---|---|
| Operating system | macOS |
| Processor | Apple Silicon (arm64) |
| Linux Host | Not supported. Not tested. |
| Intel Mac | Not supported. Not tested. |
| Root access on the Host | Not necessary |
| System service | None. The Daemon is not a `launchd` service. |

## Required software on the Host

| Software | Version | Use |
|---|---|---|
| msb (microsandbox) | 0.8.5 | Makes the MicroVMs. The CLI uses its Go SDK. |
| SSH client | The SSH client of macOS | Connects to the sandbox. |

Install msb with this command:

```text
brew install superradcompany/tap/microsandbox
```

## Sandbox

| Item | Value |
|---|---|
| Architecture of the guest | arm64 |
| Base image | Wolfi (`cgr.dev/chainguard/wolfi-base`), not pinned by digest |
| Agent user | `agent` |
| Final user of the image | `root` |
| Tools manager in the image | mise |
| Image builder | BuildKit, in a builder MicroVM |

## Agent CLIs

The image can contain the agent CLIs of a closed catalog of eight CLIs. The catalog and the install paths are in [Sandbox reference](sandbox/reference.md). The tests installed the eight CLIs in the image, and each one answered to `--version`.

## ADE

| ADE | Status |
|---|---|
| Orca, server part and `orca` CLI, over SSH | Tested |
| Orca desktop application | Not tested |
| Other ADEs | Not tested |

## Resources

The measures (memory, disk, image sizes and durations) are in [Sandbox reference](sandbox/reference.md#measures). They come from one run on one Mac and have no statistics. A full Host disk caused false build failures in the tests.

## Internet access of the Host for the first build

This section is a requirement on the network of the Host. A firewall or a proxy between the Host and the Internet must let the builder MicroVM reach the build domains. These are the domains of the base list in the test:

```text
cgr.dev
.r2.cloudflarestorage.com
apk.cgr.dev
github.com
objects.githubusercontent.com
release-assets.githubusercontent.com
api.github.com
raw.githubusercontent.com
nodejs.org
mise-versions.jdx.dev
mise.jdx.dev
```

The builder MicroVM also needs `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org`. Each agent CLI adds its own build domains. The test did not prove that each domain in the list is necessary.

## Not tested

This is the full list of the items that the tests did not cover. Other pages give only the limits of their topic. The tables above also show the Host platforms and the ADEs that are not tested.

| Item | Note |
|---|---|
| IPv6 | Not tested, by choice. |
| TCP that is not HTTP | Not tested. |
| Git push to a real forge over SSH | Not tested. The tests used a forge on the Host, through the vsock channel. The egress filter can block SSH to the forge. |
| Sign-in of an agent CLI and a real agent session | Not tested, also for Claude Code. The Claude domains come from the documentation of Claude Code. See [How to sign in to Claude Code in a sandbox](sandbox/how-to-sign-in-to-claude-code.md). |
| Secret placeholders for an agent in the sandbox | Not tested. The tests used them for an MCP Toolset only. |
| Several agents at the same time in one sandbox | Not tested. The tests used one worktree. |
| Change of the egress allow list while the sandbox runs | Not tested. A change needs a rebuild. |
| Snapshots | Not tested. The behavior comes from the documentation of msb. |
| Reconnection time of the Daemon through the `ProxyCommand` | Not measured. The measured time used a restart process that the product may not keep. |
| A client that pins a certificate | Not tested with the TLS interception of msb. |
| A private dotfiles repository | Not tested. |
| A private container registry | Not tested. Only anonymous Docker Hub. |
| Linux Host, Intel Mac | Not tested. |
| More than one Mac | Not tested. Each result comes from one Mac. |
| Two sandboxes on one `disk` volume | Not supported. This can corrupt the volume. |

## See also

- [About the technical choices](technical-choices.md)
- [Your first sandbox with Claude Code](getting-started.md)
- [Sandbox reference](sandbox/reference.md)
