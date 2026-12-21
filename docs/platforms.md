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
| Orca, server part and `orca` CLI, over SSH | Tested, with the real Orca server started over `ssh -F <state directory>/ssh_config` and driven by the real `orca` CLI as a stand-in |
| Orca desktop application: adding the host in the interface | Not tested. No `orca` CLI command adds an SSH target. |
| Other ADEs | Not tested |

## Resources

| MicroVM | Default CPUs | Default memory |
|---|---:|---:|
| Sandbox | 2 | 2G |
| MCP server | 1 | 512M |
| Builder | 2 | 4G |

Only 2 CPUs and the memory 3G and 4G are tested. The default memory is 2G. The tests did not use 2G. Heavy uses, such as the server of an ADE (for example Orca) or an agent CLI in a build, are not tested with 2G. The root disk size is optional.

The measures (memory, disk, image sizes and durations) are in [Sandbox reference](sandbox/reference.md#measures). They come from one run on one Mac and have no statistics. A full Host disk caused false build failures in the tests.

## Internet access of the Host for the first build

This section is a requirement on the network of the Host. A firewall or a proxy between the Host and the Internet must let the builder MicroVM reach the build domains.

With no `build.allowOutbound`, the build reaches the whole public Internet. With a list, the list is the whole list. La boiste adds no base list: the user writes each build domain. For a closed build of a `mise` image, the helper `boiste.outbounds.mise` gives the domains of the test, in groups. These are the domains of the managed image in the test:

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

The builder MicroVM also needs `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org`. Each agent CLI adds its own build domains. The agent CLIs from npm need `registry.npmjs.org` and `storage.googleapis.com`. The test did not prove that each domain in the list is necessary. A wildcard rule such as `*.r2.cloudflarestorage.com` is not tested.

## Tested on 2026-12-20

These features have a test from 2026-12-20. Each test ran once, on one Mac, with msb 0.8.5.

| Feature | Result | Source |
|---|---|---|
| Host file mount, `ro` and `rw` | Both modes work. | [Design spec](specs/2026-12-20-configuration-and-cli-design.md#host-files) |
| Secret placeholders for a simulated agent in the sandbox | The real value reached the allowed host in `Authorization: Bearer`, in a custom header and in `Authorization: Basic` (base64). The agent saw the placeholder only, also in an `msb ssh` session. Root found no real value in the MicroVM. Another host got the HTTP 403 `secret_policy_denied` and no request. | [Experiment 10](../experimentations/10-sandbox-secrets/RESULT.md) |
| MCP aggregator, prototype on the Mac | One URL served the tools of a stdio server and of an HTTP server, each in its own MicroVM, with the prefix `<server>_`. The stdio path used `ExecStream` of the msb SDK, with no `socat` in the image. A killed server left the other tools working. Its tools came back in the same session, with `list_changed`. A call over the time limit gave a tool error that named the server. | [Experiment 11](../experimentations/11-mcp-aggregator/RESULT.md) |
| MCP resources through the aggregator prototype | The URL listed the resources and templates of both servers with the prefix `boiste://<server>/`. A read gave the original text. Only the subscribed client got `resources/updated`. The aggregator joined a client in the protocol `2025-11-25` and a server in `2026-07-28`. The resources of a dead server left and came back. | [Experiment 11](../experimentations/11-mcp-aggregator/RESULT.md) |
| MCP features and sessions for each client through the aggregator prototype | Two test clients at the same time each got their own backend sessions, with the capabilities of their client. Prompts, completions, logging, progress, cancellation, sampling, roots and elicitation went to the correct server and client, in the protocol `2025-11-25`. A client with no capability did not get the tools that make requests. The end of a session stopped its stdio processes. A dead server lost its items in each session and got them back. | [Experiment 12](../experimentations/12-mcp-aggregator-full/RESULT.md) |
| Allowed domain over HTTPS in an MCP server MicroVM with no secret | Reset without TLS interception. Worked with TLS interception on port 443. The cause in msb is not known. | [Experiment 11](../experimentations/11-mcp-aggregator/RESULT.md#2-findings-before-the-series) |

## Not tested

This is the full list of the items that the tests did not cover. Other pages give only the limits of their topic. The tables above also show the Host platforms and the ADEs that are not tested.

| Item | Note |
|---|---|
| IPv6 | Not tested, by choice. |
| TCP that is not HTTP | Not tested. |
| Git push to a real forge over SSH | Not tested. The tests used a forge on the Host, through the vsock channel. The egress filter can block SSH to the forge. |
| Sign-in of an agent CLI and a real agent session | Not tested, also for Claude Code. The Claude domains come from the documentation of Claude Code. See [How to sign in to Claude Code in a sandbox](sandbox/how-to-sign-in-to-claude-code.md). |
| Secret placeholders in a real agent session | Not tested. A simulated agent passed. A use that is not HTTP, for example `git` over SSH or a signature, cannot work with a placeholder. |
| A real agent CLI on the URL of the MCP aggregator | Not tested. The declaration of the URL in each of the eight agent CLIs and the limit on the length of a tool name are not tested. |
| MCP features other than tools and resources | Tested only with test clients in `2025-11-25`. The URL of the aggregator cannot serve a client session in the protocol `2026-07-28`. The stateful HTTP handler of the Go SDK does not permit it. Not tested: a subscription after a restart of the server, and a storage of a server for each client session. See [Experiment 12](../experimentations/12-mcp-aggregator-full/RESULT.md). |
| MCP aggregator in the Daemon | Not tested. The prototype ran as a separate program on the Mac. A stop of a server MicroVM, a long outage and a size limit of an answer are not tested. A limit on the number of sessions for each server is open. |
| A domain rule with a port other than 443, over TLS | Not tested. TLS interception covered port 443 only. |
| Wildcard, CIDR, private address, UDP and SSH rules | Not tested. Only domain names are tested. |
| A domain that resolves to a private address | Behavior not known. `plan` cannot mark it. |
| Refusal of the Mac and the local network during an open build | Not tested. |
| Name characters and length that msb accepts for a volume | Not tested. |
| Memory other than 3G and 4G, including the default of 2G | Not tested. |
| Linux and Windows Hosts, and the shells fish and bash | Not tested. The validation ran on macOS with zsh. |
| The agent CLI `goose` | Not tested. |
| A dotfiles source with `ssh://` or `git@` | Not tested. The dotfiles path is proven only with a throwaway local repository. |
| A `.dockerignore` file in a build context | Not tested. |
| A wildcard in `sendTo` | Not tested. |
| A file mount for an MCP server | Not tested. |
| The images of a Grafana and a Kubernetes MCP server | Not tested. The validation used a placeholder server image. |
| Rootless `podman` | Not tested. |
| A `sendTo` host that is a local HTTPS endpoint | Not testable. msb needs port 443 and the CLI has no option for an upstream CA. |
| More than 2 CPUs | Not tested. |
| Several agents at the same time in one sandbox | Not tested. The tests used one worktree. |
| Change of the egress allow list while the sandbox runs | Not tested. A change needs a rebuild. |
| Snapshots | Not tested. The behavior comes from the documentation of msb. The first version has no snapshot command. |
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
