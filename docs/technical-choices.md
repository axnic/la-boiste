# About the technical choices

This document explains why la boiste uses its main technologies, and which alternatives the author did not keep. The terms are in the [Glossary](glossary.md). The way the parts communicate is in [About the components and how they communicate](architecture.md).

Each choice comes from an [experimentation](experimentations/). In two cases, the data did not force the choice, and the author decided. This document says where.

## The MicroVM manager: msb

La boiste needs a manager of micro virtual machines on the Host. The author compared two tools: msb (microsandbox) and smolvm. The comparison had 27 tests: memory, performance, storage, network, lifecycle, integration and guest.

Network isolation was mandatory. Neither tool met it fully. Neither tool can declare a rule between two MicroVMs. Both had gaps on the egress filter and on the isolation checks.

msb did better on the other points:

- The egress allow list of msb takes domain names. The list of smolvm takes IP addresses and CIDR blocks only.
- msb supports named volumes on macOS. smolvm does not, so its storage and rebuild tests could not run.
- The cold start of msb was about four times faster: a median of 282 ms to SSH, against 1270 ms.

The author chose msb because it is simpler and had fewer gaps. The data alone did not force this choice. msb is a 0.8 version, which is a beta. La boiste uses msb 0.8.5 and its Go SDK.

## The image builder: BuildKit in a MicroVM

The CLI must build an OCI image from a Dockerfile, then load it in msb. The author compared four ways:

| Way | Strong point | Weak point |
|---|---|---|
| Docker daemon on the Host | Fast | Needs a daemon on the Host. No allow list for each build. |
| BuildKit in a MicroVM | Typed Go client, no CLI to drive | Daemon in a MicroVM. Larger Host binary. |
| buildah in a MicroVM | Smaller Host binary, no daemon | The Host drives a CLI and parses its text output. |
| Registry library, no VM | No daemon, no VM | Cannot run `RUN` steps. |

Only BuildKit and buildah passed all the build needs, with an allow list of hosts for each build. The author chose BuildKit because it has a typed Go client. The Host does not drive a CLI or parse text. BuildKit also gives structured status events and an exact count of cached steps. The data alone did not force this choice.

The cost is real. The BuildKit daemon runs in a builder MicroVM. The Host binary is larger. A change of the build network creates the builder again, and the cache is lost.

## The build network is not the sandbox network

The build needs domains that the sandbox does not need, such as the package sources. The sandbox needs domains that the build does not need. So each one has its own allow list.

With no build list, the build reaches the whole public Internet. It is not known if it can also reach the Host and the local network. With a list, the builder MicroVM reaches only the declared build domains and the two Alpine mirrors that the builder needs to start. A sandbox does not resolve the build domains. A build secret goes in the one `RUN` step that needs it, and in no layer of the image.

## The managed image: Wolfi and mise

The user describes the image in the configuration. La boiste writes the Dockerfile. The base is Wolfi, a small distribution with glibc and `apk`.

The tools and runtimes come from mise, but mise runs only in the build. The Host does not need mise. The CLI writes the Dockerfile in Go, so the same configuration gives the same Dockerfile.

The agent CLIs are not installed with mise. They come from a closed catalog of eight agent CLIs. Each one installs where its own install method puts it. The catalog is in [Sandbox reference](sandbox/reference.md). The steps that install them are last in the Dockerfile. A large layer early in the build made each later step copy it, and the builder disk grew too much.

## The container engines in the sandbox

The agents need to build and run containers. The image can have Docker, with BuildKit and root, or Podman and buildah, without root. Rootless Podman passes the token of the registry proxy into a build. So the image wraps `podman build` and `buildah build` to turn off this proxy pass. The detail is in [About the sandbox and its ecosystem](sandbox/composition.md).

## One channel, not a network

The sandbox reaches the Host through one vsock channel, not through a network route. A network route exposes each service that listens on the Host. With vsock, the Daemon chooses each service. The reasons are in [About the components and how they communicate](architecture.md).

## A Daemon for each environment, not a system service

The Daemon lives only while its environment runs. It is not a `launchd` or `systemd` service. So the Host needs no root access and no change to a system file. When the environment stops, no process of it stays on the Host. The MicroVMs of the MCP Toolsets stop with the environment. msb keeps its own state on the Host as files, as [About the security model](security-model.md#accepted-choices-and-limits) explains. The detail is in [About the Daemon](daemon/about.md).

## TLS interception

With domain rules and no TLS interception, msb resets HTTPS to an allowed domain. HTTP passes. So la boiste enables the TLS interception of msb when the allow list of a MicroVM contains domains. msb can then read the domain name of each HTTPS request. The cost is in [About the security model](security-model.md).

In an MCP server MicroVM with no secret, a domain rule alone, and a domain rule with a published port, reset HTTPS too. A domain rule with TLS interception on port 443 works. A secret also turns on the interception. The cause in msb 0.8.5 is not known.

## The code is cloned in the sandbox, not mounted

The user clones the code in the sandbox. La boiste does not mount a folder of the Host (see [Volumes and Host files](security-model.md#volumes-and-host-files)). An agent that could change files on the Host could change files that the Host later runs. The cost: the sandbox needs network access to the forge.

## The MCP aggregator

The agent reaches all the MCP servers through one aggregator, on one URL. The aggregator carries all MCP features, not only tools. It is in Go, with the official MCP Go SDK, and it runs in the Daemon. The author compared two ways:

| Way | Strong point | Weak point |
|---|---|---|
| Own aggregator in the Daemon | Takes stdio servers through the msb SDK, with nothing to add in the image | Code to write and to keep. It reads the output of untrusted servers. |
| `thv vmcp` of ToolHive | Exists | Takes URL backends only, so each stdio server needs an HTTP bridge |

The author also did not keep an adapter for each agent CLI in the CLI. It conflicts with the dotfiles of the user. The user declares the URL once, in the dotfiles.

The behavior is in [About the components and how they communicate](architecture.md#why-one-mcp-aggregator).

## Alternatives that stay open

- **buildah** stays the alternative builder, for its smaller Host binary.
- **smolvm** stays the alternative MicroVM manager. See [Compatibility](../README.md#compatibility) for the Hosts of msb.
- **The aggregator in a separate process.** It can move out of the Daemon, so that the code that parses untrusted output holds no credential. This is not decided.
- **A pinned base image and pinned agent CLIs.** The Wolfi base image is not pinned by digest, and the agent CLIs are not pinned. A new base image or a new agent CLI changes the build. See [Sandbox reference](sandbox/reference.md#image).

## See also

- [About the security model](security-model.md)
- [About the configuration](configuration.md)
