# About the technical choices

> **In short.** La boiste uses msb for the MicroVMs, BuildKit in a MicroVM for the images, Wolfi and mise for the managed image (a CUE library), one vsock channel to the Host, and one Daemon for each environment. Each choice comes from an experiment on one Mac. Two similar projects, coop and paddock, are compared at the end.
>
> Sections: [msb](#the-microvm-manager-msb), [BuildKit](#the-image-builder-buildkit-in-a-microvm), [build network](#the-build-network-is-not-the-sandbox-network), [managed image](#the-managed-image-wolfi-and-mise), [container engines](#the-container-engines-in-the-sandbox), [one channel](#one-channel-not-a-network), [Daemon](#a-daemon-for-each-environment-not-a-system-service), [TLS interception](#tls-interception), [code cloned](#the-code-is-cloned-in-the-sandbox-not-mounted), [no MCP aggregator](#no-mcp-aggregator), [guide for AI agents](#one-step-at-a-time-for-an-ai-agent), [alternatives that stay open](#alternatives-that-stay-open), [other projects](#other-projects).

This document explains why la boiste uses its main technologies, and which alternatives the author did not keep. The terms are in the [Glossary](glossary.md). The way the parts communicate is in [About the components and how they communicate](architecture.md).

Each choice of technology comes from an [experimentation](experimentations/). In two cases, the data did not force the choice, and the author decided. This document says where.

## The MicroVM manager: msb

La boiste needs a manager of micro virtual machines on the Host. The author compared two tools: msb (microsandbox) and smolvm. The comparison had 27 tests: memory, performance, storage, network, lifecycle, integration and guest.

Network isolation was mandatory. Neither tool met it fully. Neither tool can declare a rule between two MicroVMs. Both had gaps on the egress filter and on the isolation checks.

msb did better on the other points:

- The egress allow list of msb takes domain names. The list of smolvm takes IP addresses and CIDR blocks only.
- msb supports named volumes on macOS. smolvm does not, so its storage and rebuild tests could not run.
- The cold start of msb was about four times faster: a median of 282 ms to SSH, against 1270 ms.

The author chose msb because it is simpler and had fewer gaps. The data alone did not force this choice. msb is a 0.8 version, which is a beta. La boiste uses msb 0.8.7 and its Go SDK.

## The image builder: BuildKit in a MicroVM

The CLI must build an OCI image from a Dockerfile, then load it in msb. The author compared four ways:

| Way | Strong point | Weak point |
|---|---|---|
| Docker daemon on the Host | Fast | Needs a daemon on the Host. No allow list for each build. |
| BuildKit in a MicroVM | Typed Go client, no CLI to drive | Daemon in a MicroVM. Larger Host binary. |
| buildah in a MicroVM | Smaller Host binary, no daemon | The Host drives a CLI and parses its text output. |
| Registry library, no VM | No daemon, no VM | Cannot run `RUN` steps. |

Only BuildKit and buildah passed all the build needs, with an allow list of hosts for each build. The author chose BuildKit because it has a typed Go client. The Host does not drive a CLI or parse text. BuildKit also gives structured status events and an exact count of cached steps. The data alone did not force this choice.

The cost is real. The BuildKit daemon runs in a builder MicroVM. The Host binary is larger. A change of the build network creates the builder again. The layer cache is on its own volume, so it stays.

## The build network is not the sandbox network

The build needs domains that the sandbox does not need, such as the package sources. The sandbox needs domains that the build does not need. So each one has its own allow list.

With no build list, the build reaches the whole public Internet. It is not known if it can also reach the Host and the local network. With a list, the builder MicroVM reaches only the declared build domains and the two Alpine mirrors that the builder needs to start. A sandbox does not resolve the build domains. A build secret goes in the one `RUN` step that needs it, and in no layer of the image.

## The managed image: Wolfi and mise

The CLI builds a Dockerfile and does not know what it holds. The CUE library `mise` writes the Dockerfile of the managed image from the inputs of the user. The base is Wolfi, a small distribution with glibc and `apk`.

The tools and runtimes come from mise, but mise runs only in the build. The Host does not need mise. The library is plain CUE with no access to the Host, so the same inputs give the same Dockerfile.

The agent CLIs are not installed with mise. They come from a closed catalog of eight agent CLIs. Each one installs where its own install method puts it. The catalog is in [Sandbox reference](sandbox/reference.md). The steps that install them are last in the Dockerfile. A large layer early in the build made each later step copy it, and the builder disk grew too much.

## The container engines in the sandbox

The agents need to build and run containers. The image can have Docker, with BuildKit and root, or Podman and buildah, without root. Rootless Podman passes the token of the registry proxy into a build. So the image wraps `podman build` and `buildah build` to turn off this proxy pass. The detail is in [About the sandbox and its ecosystem](sandbox/composition.md).

## One channel, not a network

The sandbox reaches the Host through one vsock channel, not through a network route. A network route exposes each service that listens on the Host. With vsock, the Daemon chooses each service. The reasons are in [About the components and how they communicate](architecture.md).

## A Daemon for each environment, not a system service

The Daemon lives only while its environment runs. It is not a `launchd` or `systemd` service. So the Host needs no root access and no change to a system file. When the environment stops, no process of it stays on the Host. The MicroVMs of the MCP Toolsets stop with the environment. msb keeps its own state on the Host as files, as [About the security model](security-model.md#known-limits) explains. The detail is in [About the Daemon](daemon/about.md).

## TLS interception

With domain rules and no TLS interception, msb resets HTTPS to an allowed domain. HTTP passes. So la boiste enables the TLS interception of msb when the allow list of a MicroVM has at least one rule (an IP rule too). msb can then read the domain name of each HTTPS request. The cost is in [About the security model](security-model.md).

In an MCP server MicroVM with no secret, a domain rule alone, and a domain rule with a published port, reset HTTPS too. A domain rule with TLS interception on port 443 works. A secret also turns on the interception. The cause in msb 0.8.5 is not known.

## The code is cloned in the sandbox, not mounted

The user clones the code in the sandbox. La boiste does not mount a folder of the Host (see [Volumes and Host files](security-model.md#volumes-and-host-files)). An agent that could change files on the Host could change files that the Host later runs. The cost: the code goes in and out with Git, through a forge in the allow list, or with no forge through the SSH path of the sandbox (see [Files and code in and out with no forge](cli/commands.md#files-and-code-in-and-out-with-no-forge)).

## No MCP aggregator

La boiste carries the bytes of each MCP server and does not speak MCP. An earlier version had an aggregator in the Daemon: one URL for all servers, tool names with a prefix, shared sessions, limits, restarts and call statistics.

The author removed it. It was much code for comfort. It also made a server behave differently from a local run, and the Daemon had to read the output of servers that nobody trusts, next to the registry credentials. Now a server behaves as when the agent runs it itself. The cost: the agent declares each server, and la boiste gives no limit and no statistics on the calls.

The author also did not keep an adapter for each agent CLI in the CLI. It conflicts with the dotfiles of the user. The user declares each server, once, in the dotfiles.

The behavior is in [About the components and how they communicate](architecture.md#how-an-agent-reaches-an-mcp-server).

## One step at a time for an AI agent

An AI agent that gets the complete procedure at once skips parts of it. So [`la-boiste onboarding`](cli/commands.md#onboarding) prints one step for each run. The test results are in [Verification status](verification.md#cli).

## Alternatives that stay open

- **buildah** stays the alternative builder, for its smaller Host binary.
- **smolvm** stays the alternative MicroVM manager. See [Compatibility](../README.md#compatibility) for the Hosts of msb.
- **Pinned agent CLIs.** The Wolfi base image has a digest, but the agent CLIs are not pinned. A new agent CLI changes the build. See [Sandbox reference](sandbox/reference.md#image).

## Other projects

Two projects do a similar job. They do not aim at the same need. The facts below come from their repositories on 2026-12-22.

| | **la boiste** | [coop](https://github.com/trailofbits/coop) | [paddock](https://github.com/vakovalskii/paddock) |
|---|---|---|---|
| Licence | MIT | Apache-2.0 | MIT |
| Isolation | MicroVM (msb), network closed by default | One VM for each project (Lima on macOS, Firecracker on Linux) | One container for each user, `cap_drop: ALL`, no direct Internet |
| Where it runs | Your UNIX machine (macOS or Linux). Tested on macOS with Apple Silicon only. | Your machine (macOS or Linux) | A server, used from a browser |
| How you connect | SSH from any client, `la-boiste ssh` | `coop claude`, `coop codex`, `coop grok` | Web UI with password and 2FA |
| Credentials | Placeholders for secrets, registry proxy, SSH agent filter | Optional proxy that keeps Anthropic and OpenAI keys on the host. Otherwise, direct forwarding | One harness token for each user, egress through a proxy chain |
| Several people | No | Several VMs, one for each project | Yes |
| Agents | Claude Code, Codex, Gemini CLI, Copilot CLI, Qwen Code, OpenCode, goose, auggie | Claude Code, Codex, Grok Build | Codex today, others announced |
| MCP servers | One MicroVM each, or a Host process | Not documented in its README | Tools built in (a CLI and a skill) |

What they do better:

- **coop** supports Linux with Firecracker, and its VMs are disposable. Its credential proxy is optional and covers the Anthropic and OpenAI keys.
- **paddock** serves several people from one server, with a browser UI, 2FA and a proxy chain for networks where AI APIs are blocked.

A container is the other common way to isolate an agent. The table compares the two patterns. A pattern can be set up in many ways, so the cells give the usual setup. Docker Sandboxes was not checked.

| | **la boiste** | A container behind an egress proxy | A dev container | Docker Sandboxes |
|---|---|---|---|---|
| Kernel | Its own, in a MicroVM | Shared with the other containers of the same Linux kernel (on macOS, the Linux VM of the container engine) | As a container | Not checked |
| Network filter | msb, outside the MicroVM, on domain names | The proxy, outside the container, when the container has no other route out. You set up this network. | Only if you set it up | Not checked |
| Secrets | Placeholders: the real value stays on the Host | In the container, unless the proxy adds them | Only if you set it up | Not checked |
| Configuration | One `Boistefile.cue`. `plan` shows it before `start`, and you approve each change by ID. | The files of the container engine and of the proxy | `devcontainer.json` | Not checked |

What a container does better:

- A proxy that supports `CONNECT` or SOCKS can carry any TCP protocol, for example a database. With la boiste, a protocol that is not HTTP needs strict mode off or an IP rule (see [Strict mode](sandbox/network-reference.md#strict-mode)).
- The ecosystem: images, tools and editors that already work with containers.
- Linux: containers run on Linux every day. La boiste is not known to work on Linux.

_La boiste_ adds a closed network with a domain list, secrets of any HTTP service as placeholders, approval of each change by ID, and MCP servers in their own MicroVM. In return, it is tested only on macOS with Apple Silicon, and it relies on msb, which is a 0.8 version.

## See also

- [About the security model](security-model.md)
- [About the configuration](configuration.md)
