# Sandbox reference

This document describes the sandbox: its image, its users and rights, its paths, its storage, its resources and what an agent sees in it. The terms are in the [Glossary](../glossary.md). For the reasons behind this design, see [About the sandbox and its ecosystem](composition.md).

> **In short.** The sandbox runs one MicroVM, plus one for each MCP server and a shared builder. The managed image is Wolfi with mise and the agent CLIs of the harness, not pinned. The user `agent` (UID 1000) runs the sessions. It is equal to `root` when the image has `docker`. Only volumes stay after a rebuild. Each sandbox has 2 CPUs and 2G of memory by default, and the builder has up to 4G and stays on after a build. This page owns the image pin policy, the builder facts and the measures.

The values come from an Apple Silicon Host, with msb 0.8.5. The measures are approximate.

## MicroVMs of an environment

| MicroVM | Count | Lifetime | Holds |
|---|---|---|---|
| Sandbox | 1 | While the environment runs | The agents, the ADE server, the container engine |
| MCP Toolset | 1 for each MCP server | While the environment runs | One MCP server, its `env` values, its Host files and its secret placeholders |
| Builder | 1 for the Host, shared by all the environments | From the first build. It stays on after the build. | BuildKit and its layer cache |

The sandbox and each MCP Toolset have a field `strict`, which sets the strict mode of their network filter: see [Strict mode](network-reference.md#strict-mode).

The registry proxy and the MCP aggregator are not MicroVMs. They run in the Daemon. See the [Daemon reference](../daemon/reference.md).

### Builder

| Item | Value |
|---|---|
| Name in msb | `lb-builder` |
| Image | `alpine:3.21`. msb pulls it on the Host. It is a tag, not pinned by digest. |
| Start | At the first build. The builder installs BuildKit from the Alpine mirrors `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org`. |
| After a build | It stays on, so that the next build uses its layer cache. |
| Created again | When `build.allowOutbound` or `build.resources` differ from the last build, also between two environments. Also when the builder does not run at the next build, for example after `msb stop lb-builder`. The layer cache is then lost, and the next build is slower (in one test, 1 min 10 s and not 14 s). The effect of a restart of the Host is not tested. |
| Network | The `build.allowOutbound` of the image, plus the two Alpine mirrors on all ports. With no `build.allowOutbound`, the whole public Internet. `la-boiste plan` does not show the Alpine mirrors. |
| CA in a `RUN` step | With a closed list, the builder gives each `RUN` step its CA bundle, which holds the CA of msb, and sets `NODE_EXTRA_CA_CERTS`, for the managed image and for a Dockerfile. A Dockerfile does not set it. Verified with the Dockerfile of [Building your own sandbox image](tutorial-custom-image.md). Also verified with the Dockerfile of the `memory` MCP server (`node:24-alpine`, `RUN npm install -g`), with the closed list `boiste.mise.base`, `boiste.mise.npm` and the three Docker Hub hosts (see [Verification](../verification.md)). Not known with other base images. |
| Several images | Each image builds with its own `build` block. An MCP server with a Dockerfile whose `build.allowOutbound` or `build.resources` differs from the sandbox thus creates the builder again at each build of the two images. Prefer one common list for the sandbox and the servers: put it in one field, for example `_build`, and use it in each `build`. The order of the rules has no effect. |
| Hosts of Docker Hub | In [Building your own sandbox image](tutorial-custom-image.md#step-5-declare-the-image-and-its-build-network). |
| Stop or removal | La boiste has no command for it. Use msb: `msb stop lb-builder` stops it, and `msb remove --force lb-builder` removes it. After each command, the next build creates the builder again, with no layer cache. Verified: both commands worked, and the next build created the builder again. |

## Image

| Item | Value |
|---|---|
| Image reference | The `from` of an existing image has the form `[host[:port]/]path[:tag][@digest]`, for example `alpine:3` or `ghcr.io/org/app:1`. `check` tests only this form, offline: it does not ask the registry if the image exists. A placeholder such as `app:<version>` fails with `invalid image reference: expected ...`. |
| Architecture | The architecture of the Host: `arm64` or `amd64` (x64). A custom image must be for this architecture too. |
| Base | Wolfi (`cgr.dev/chainguard/wolfi-base:latest`), glibc, `apk`. Not pinned: each build uses the image of the tag `latest` at that time. |
| Base packages | `git`, `bash`, `libstdc++`, `openssh-client`, `curl`, `ca-certificates` and the shell of the user |
| `mise` | Release binary, version pinned by SHA-256 in the CLI |
| Node.js of a harness | A harness that installs from npm (`claude`, `codex`, `gemini`, `opencode`, `copilot`, `qwen`, `auggie`) adds the Wolfi packages `nodejs-24` and `npm`. A `node` in `tools` installs with mise, and the mise shims come first in the `PATH` of the sandbox, so `node` is then the version of `tools`. |
| Agent CLI versions | Not pinned. A build installs the latest version from npm (`goose`: the latest GitHub release). The schema has no version field for a harness. To pin a version, use a Dockerfile image. |
| `dotfiles` | A git repository with a mise configuration (`config.toml` or `mise.toml` at its root). The build clones it into `~/.config/mise` and runs `mise dotfiles apply`. It brings `tools`, the aliases and the `[dotfiles]` of mise. It is not a stow or chezmoi repository. With `dotfiles`, `tools` and `aliases` are schema errors. Not verified: a build where `tools` or aliases come from the repository (see [Verification status](../verification.md#build-and-image)). |
| `tools` | Each key is a mise tool name, with an optional backend prefix, for example `"pipx:jupyterlab"`. `check` does not check the names, so a wrong name fails at the build. mise gets the version string: an exact version, for example `"0.5.11"`, pins the tool. `"latest"` or a prefix such as `"22"` does not: the build takes the newest matching version. A closed build with `tools` needs `boiste.mise.tools` in `build.allowOutbound` (see [mise](../boiste-library.md#build-hosts-mise)). A tool from PyPI also needs `pypi.org:443` and `files.pythonhosted.org:443` in the build list (not verified). A `pipx:` tool also needs `uv` (or `pipx`) and `python` in `tools`, for example `{python: "3.13.1", uv: "0.5.11", "pipx:jupyterlab": "4.3.4"}` (not verified). |
| Build cache | The builder MicroVM keeps a layer cache. A step whose text did not change can come from the cache. So a `rebuild` can keep an older version of an agent CLI. La boiste has no option to build with no cache. To get the newest agent CLIs, remove the builder with `msb remove --force lb-builder`, then run `rebuild`. The layer cache is lost (see [Builder](#builder)). Not verified: that this gives the newest version, or when the cache gives a new version. The planned version field for each harness will replace this workaround. |
| Default shell of `agent` | `zsh`. The other values of `shell` are `bash` and `fish`. |
| Shell startup | The image writes the `mise activate` line of the shell in system files. `zsh`: `/etc/zsh/zshrc` and `/etc/zshrc`. `bash`: `/etc/profile.d/mise.sh`, `/etc/bash.bashrc` and `/etc/bash/bashrc`. `fish`: `/etc/fish/conf.d/mise.fish`. A dotfile in your home (`~/.zshrc`, `~/.bashrc`, `~/.config/fish`) does not replace these files (from the code; not verified on a MicroVM). For a `msb ssh` session and a command passed to SSH, see [Environment variables](#environment-variables). |
| Final image user | `root` |
| Harness self-update | Off. The image is immutable. |
| Container engine | None, `docker`, or `podman`. One engine at most. |
| Git identity and signing key | `git` of the managed image only. A Dockerfile image or an existing image has none. |

### Harness catalog

The harness is a closed catalog of 8 agent CLIs. `mise` does not install them.

| CLI | Install location |
|---|---|
| `claude`, `codex`, `gemini`, `opencode`, `copilot`, `qwen`, `auggie` | `/usr/local` (npm global prefix), owned by `root` |
| `goose` | `/home/agent/.local/bin`, owned by `agent` |

`cursor` is not in the catalog. The IDE installs its own CLI.

The package `la-boiste.dev/boiste` has one product for each harness, except `auggie`: `boiste.<harness>`. Its `outbounds` gives the hosts of the harness. Its function `#use` installs the harness in the managed image and keeps the state of the harness in a volume. See the [reference of the boiste library](../boiste-library.md#harnesses).

### Image sizes

| Image | Archive size |
|---|---:|
| With `claude` and `node` | 418.8 MiB |
| With the 8 agent CLIs | 958.0 MiB |
| With `docker` and no agent CLI | 225.5 MiB |
| With `podman` and no agent CLI | 173.0 MiB |

To build a custom image, see [Building your own sandbox image](tutorial-custom-image.md).

## Users and rights

| User | UID:GID | Home | Role |
|---|---|---|---|
| `root` | 0:0 | `/root` | Runtime setup, `dockerd`, `containerd` |
| `agent` | 1000:1000 | `/home/agent` | SSH login of the ADE, agent sessions |

### Groups

| Group | Member | Effect |
|---|---|---|
| `docker` | `agent`, when the image has `docker` | Equal to `root` in the sandbox |

### Container engines

| Engine | Mode | Runs as | Agent access | Builder |
|---|---|---|---|---|
| `docker` | Root only | `root` | Through the group `docker` | BuildKit, through `docker buildx` |
| `podman` | Rootless only | `agent` | Direct | `buildah`, as `agent` |

- `docker` containers use a bridge network.
- `podman` containers use the network of the sandbox.
- The `podman` images hold two wrappers, `podman` and `buildah`, first in `PATH`. They add `--http-proxy=false` to build commands. See [Secrets reference](secrets.md).

## What an agent sees

### Paths and sockets

| Path or address | Content |
|---|---|
| `/home/agent` | Home of `agent` |
| `/run/lb/ssh-agent.sock` | Filtered SSH agent of the Host. Value of `SSH_AUTH_SOCK` in an SSH session. |
| `http://127.0.0.1:4483/mcp` | The one URL of the MCP aggregator, for all MCP servers, relayed to the Daemon. Present when the file declares an MCP server. |
| `/etc/gitconfig` | Git name, email and signing setup, written in the image at build |

The private SSH keys are never in the sandbox. The sandbox has no file of allowed signers, so `git log --format=%G?` in the sandbox gives `N`. The Host verifies the signatures. See [How to sign commits from the sandbox](how-to-sign-commits.md).

### Environment variables

| Variable | Value | Condition |
|---|---|---|
| `SSH_AUTH_SOCK` | `/run/lb/ssh-agent.sock` | SSH login session of `agent` |
| `PATH` | Includes `/home/agent/.local/bin` | Always |
| `MISE_ENV` | `lb` | Always |
| `MISE_YES` | `1` | Always |
| `SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE`, `CURL_CA_BUNDLE` | `/etc/ssl/certs/ca-certificates.crt` (one file for all three) | Set by msb in the MicroVM; seen with a closed network |
| `NODE_EXTRA_CA_CERTS` | `/.msb/tls/ca.pem` | Set by msb in the MicroVM; seen with a closed network |

A session through `su - agent` has no `SSH_AUTH_SOCK`. La boiste sets none of the four CA variables: msb sets them (seen 2026-12-23, msb 0.8.5, in the guest of an environment with a closed network, where TLS interception is on). An image of your own gets the same variables when the interception is on, and la boiste turns it on (verified 2026-12-23, msb 0.8.5, `msb run` with `alpine:3.21`, `--no-net --net-rule allow@example.com:tcp:443 --tls-intercept`: the three bundle variables and `NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem` were set, the CA of msb was in the bundle, and `wget https://example.com` worked with no option). Without `--tls-intercept`, msb sets no variable and `/.msb/tls` is empty.

Python tools (verified 2026-12-23, msb 0.8.5, managed image with `tools: {python: "3.12", uv: "latest"}`, uv 0.14.0). The Python runtime is verified. A closed build is not verified. In that run, `pip install` works with or without `SSL_CERT_FILE`, because pip uses the system store. `uv pip install` works because msb sets `SSL_CERT_FILE` and `REQUESTS_CA_BUNDLE`. Without them, `uv` fails with `invalid peer certificate: UnknownIssuer` and prints a hint to use `--tls-ca-store system`, which works. `uv sync` uses the same settings (not run). `--native-tls` does not exist in this version of uv. PyPI needs the rules `pypi.org:443` and `files.pythonhosted.org:443` (both worked). `uv python install 3.13` downloads from `https://github.com/astral-sh/python-build-standalone/releases/...`: uv tries `releases.astral.sh:443` first, then falls back to `github.com:443`, which redirects to `release-assets.githubusercontent.com:443` (verified 2026-12-23, msb 0.8.5, uv 0.14.0, Python 3.13.18). With only `github.com:443`, it failed ("Failed to fetch"). With `github.com:443` and `release-assets.githubusercontent.com:443`, it installed. `releases.astral.sh:443` is optional.

`msb ssh` starts `/bin/sh` and sets no `SHELL`. The image sets `SHELL` and hands an interactive session over to the login shell of `agent`. A command that you pass, `la-boiste ssh -- <cmd>`, runs as `sh -c`: it has no `SSH_AUTH_SOCK` and no alias. Its `PATH` has the mise shims, because the image sets `ENV PATH` (verified 2026-12-23, msb 0.8.5). Use `la-boiste ssh -- <login shell> -lic '<command line>'` to get `SSH_AUTH_SOCK` and the aliases. The login shell is the `shell` of the image (see [ssh](../cli/commands.md#ssh)).

### Per-instance files

The runtime writes these files at each start. Each instance gets a new registry proxy token and a new CA.

| Path | Content | Engine | Owner and mode |
|---|---|---|---|
| `/etc/docker/daemon.json` | Registry proxy token | `docker` | `root`, not readable by `agent` |
| `/home/agent/.config/containers/containers.conf.d/90-la-boiste.conf` | Registry proxy token | `podman` | `agent`, 600 |
| `/usr/local/share/ca-certificates`, `/etc/ssl/certs` | CA of the registry proxy | All | `root` |

The CA of msb for TLS interception is also in the sandbox. See [Network reference](network-reference.md).

### Network

The sandbox has no network route to the Host. For the egress rules and the error that a denied request gives, see [Network reference](network-reference.md).

## Storage

### Root file system

The root file system comes from the image. msb keeps it when the sandbox stops and starts again. A rebuild replaces it.

### Volume kinds

The user declares each volume in `volumes`, then mounts it by reference. msb manages the volumes on the Host.

| Kind | Backing on the Host | Size | Engine storage |
|---|---|---|---|
| `dir` | A folder that msb keeps, shared with virtiofs | Size of the folder | Not supported. `dockerd` starts, but the first container fails. |
| `disk` | An ext4 disk image, sparse file | Fixed capacity | Supported (`overlayfs` for `docker`, `overlay` for `podman`) |

Use `dir` for files and datasets, and `disk` for engine storage. The speed of the two kinds is not measured.

### Volume lifetime

| Volume | Lifetime |
|---|---|
| Named volume | Lives after the sandbox. Survives a rebuild. |
| Owned volume | Private to one sandbox. Removed with the sandbox. Does not survive a rebuild. |
| Orphan volume | A named volume that its environment no longer declares (`undeclared`), or whose environment was removed (`orphan`). La boiste does not remove it automatically. `la-boiste volume ls` shows it, and `la-boiste volume prune` removes it. |

A named volume keeps the kind and the size that it had when msb created it. `start` and `rebuild` compare each declared volume with the volume on the Host (the kind, and the capacity of a `disk` in msb). If the kind or the size is different, they fail before they stop, build or start anything. The error names the volume, the kind and size on the Host, and the declared kind and size. `rebuild` keeps the volumes, so it cannot apply the change. To apply it:

1. Copy the data of the volume that you must keep (see [Files and code in and out with no forge](../cli/commands.md#files-and-code-in-and-out-with-no-forge)).
2. Run `la-boiste stop`.
3. Run `la-boiste volume rm <env>_<volume>`. This removes the data of the volume.
4. Run `la-boiste start`. It creates the volume again with the declared kind and size.

`la-boiste status` shows the volume as `! Volume <env>_<volume> changed`, with the two values and the command to run.

### Host files

A mount of kind `file` gives one file of the Host to one MicroVM. It is not a volume, and it is not in `volumes`.

| Item | Value |
|---|---|
| Default mode | `ro`, read-only |
| `rw` | The MicroVM can change the file on the Host. |
| A folder | Refused by `check`. See [Volumes and Host files](../security-model.md#volumes-and-host-files). |
| Special paths | None. The CLI has no special rule for any path, `.ssh` included. |
| Owner in the MicroVM | Root. The schema has no owner field. See [Secrets reference](secrets.md#host-files). |

### Ownership

| Volume | Path | Owner |
|---|---|---|
| Named `dir` | Under `/home/agent` | `agent` (1000:1000) |
| Owned or `disk` | Under `/home/agent` | `agent`. The runtime runs a `chown` that is not recursive. |
| `disk` | Outside `/home/agent` | `root` |

### Reserved paths

A volume must not be equal to, a parent of, or a child of a reserved path. The runtime writes per-instance secrets in these paths.

| Reserved path |
|---|
| `/etc/docker` |
| `/etc/la-boiste` |
| `/home/agent/.config/containers` |
| `/usr/local/share/ca-certificates` |
| `/etc/ssl/certs` |

As a result, these paths are also refused as volumes: `/`, `/etc`, `/home/agent/.config`, `/home/agent`. The comparison is by path component. Thus `/etc/docker2` and `/home/agent/work` are valid volume paths.

### Engine storage

| Engine | Path | Default backing | Default size |
|---|---|---|---|
| `docker` | `/var/lib/docker` | `tmpfs` | 2 GiB |
| `podman` | `/home/agent/.local/share/containers` | `tmpfs`, owner `agent` | 2 GiB |
| `podman` | `/var/tmp` | `tmpfs`, mode 1777 | 1 GiB |

- A `tmpfs` path uses the memory of the sandbox. Its content is lost at each stop.
- A declared `disk` volume on the path replaces the `tmpfs`.
- Only a `disk` volume keeps the engine storage after a stop. A crash can corrupt it. See [How to recover after a crash](how-to-recover-after-a-crash.md).
- Docker 29 keeps its `containerd` data under `/var/lib/docker/containerd`. `/var/lib/containerd` is not used.

## What survives

| Item | Stop, then start | Rebuild | Sandbox removed |
|---|---|---|---|
| Files of the root file system | Kept | Lost | Lost |
| Named volume (`dir` or `disk`) | Kept | Kept | Kept |
| Owned volume | Unknown | Lost | Lost |
| Engine storage on `tmpfs` | Lost | Lost | Lost |
| Engine storage on a `disk` volume | Kept | Kept | Kept |
| Compose volumes on a `disk` volume | Kept | Kept | Kept |
| Registry proxy token and CA | Replaced | Replaced | Lost |
| SSH host key of the sandbox | Unknown | Replaced | Lost |
| ADE server files outside a volume | Kept | Lost | Lost |

- Running processes do not survive a stop.
- `la-boiste remove` keeps the named volumes. See [CLI commands](../cli/commands.md#remove).
- La boiste has no snapshot command. See [CLI commands](../cli/commands.md#deferred).

## Effects of a kill

`la-boiste stop` runs a stop sequence that avoids these effects. The sequence is in the [Daemon reference](../daemon/reference.md#stop-sequence). A kill of the MicroVM without the sequence has these effects:

| Effect | Observation |
|---|---|
| Recent writes | The last seconds of writes with no `sync` are lost, also the file creation, in a `disk` volume and in the root file system. |
| ext4 journal | `disk` volumes mounted again after the kill. The kernel log showed `EXT4-fs: recovery complete`. |

## Resources

This section is the single place for the measures of la boiste. Other pages link here.

### Settings

| MicroVM | Default CPUs | Default memory |
|---|---:|---:|
| Sandbox | 2 | 2G |
| MCP server | 1 | 512M |
| Builder | 2 | 4G |

| Resource | Range |
|---|---|
| CPUs | 1 to 8 |
| Memory | Size in `M` or `G` |
| Root disk | Size in `M` or `G`. Optional. |

The defaults of la boiste replace the defaults of msb. A heavy use, such as the server of an ADE or an agent CLI in a build, can need more than the default of 2G.

### Budget of the Host

This table adds the defaults for one environment. The memory of a MicroVM is its upper limit, not the memory that it uses: the measures below give the use at idle.

| Item | Memory | Disk of the Host |
|---|---:|---|
| Sandbox | 2G (3G or more with Orca, see [How to connect an ADE](how-to-connect-an-ade.md)) | The image, see [Image sizes](#image-sizes), and the volumes |
| Each MCP server | 512M | Its image |
| Builder | 4G, also after the build | A sparse disk of 16 GiB that grows and does not shrink |
| First build, total | | About 12 GB free, see [Requirements](../../README.md#requirements) |

The builder stays on after a build. To get its memory back, stop it as [Builder](#builder) says. The layer cache is then lost.

A Mac with 8 GB of memory is not tested. On such a Mac, close the other applications during the first build, then run `msb stop lb-builder`.

### Measures

With msb 0.8.5 and the default resources (2 CPUs, 2G).

| Measure | Value |
|---|---:|
| Start, no engine, from the command to `ready` | 0.5 s |
| Start, with `docker` | 1.7 s |
| First SSH command | about 0.2 s |
| Stop, no engine | 0.4 s |
| Stop, with `docker`, no agent process | 1.4 s |
| Memory used in the sandbox at idle, no engine | 35 MiB |
| Memory used in the sandbox at idle, with `docker` | 116 MiB |
| Resident memory of the MicroVM process on the Host at idle, no engine | about 180 MiB |
| Resident memory of the MicroVM process on the Host at idle, with `docker` | about 670 MiB |
| Image build, `claude` only | 67 s |
| Image build, 8 agent CLIs | 129 s |
| Rebuild of a stale image, with the layers in cache | 14 s |
| `disk` volume of 4 GiB on the Host, after the pull of `alpine` | about 12 MB allocated |

- The build times depend on the layers that the builder already holds.
- The builder has a sparse disk of 16 GiB that grows on the Host.

## msb data on the Host

| Item | Location |
|---|---|
| Named `disk` volume | `~/.microsandbox/volumes/<name>/disk.raw` |
| Owned volumes | `~/.microsandbox/sandboxes/<sandbox>/owned-volumes/` |

msb gets each volume as `<name>_<volume>`, where `<name>` is the name of the environment. A name has no `_`, so the prefix is not ambiguous. The naming scheme of the MicroVMs is not defined. msb also keeps images, snapshots and the builder disk on the Host. The full list, and the files that the CLI writes, are in [CLI and the Host](../cli/host-integration.md).

## See also

- [About the sandbox and its ecosystem](composition.md)
- [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md)
- [How to remove a sandbox](how-to-remove-a-sandbox.md)
- [How to recover after a crash](how-to-recover-after-a-crash.md)
- [Network reference](network-reference.md)
- [Secrets reference](secrets.md)
