---
titre: Sandbox reference
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# Sandbox reference

This document describes the sandbox: its image, its users and rights, its paths, its storage, its resources and what an agent sees in it. The terms are in the [Glossary](../glossary.md). For the reasons behind this design, see [About the sandbox and its ecosystem](composition.md).

The values come from tests on one Mac with Apple Silicon, with msb 0.8.5. They have no statistics.

## MicroVMs of an environment

| MicroVM | Count | Lifetime | Holds |
|---|---|---|---|
| Sandbox | 1 | While the environment runs | The agents, the ADE server, the container engine |
| MCP Toolset | 1 for each MCP server | While the environment runs | One MCP server, its `env` values, its Host files and its secret placeholders |
| Builder | 1 | During an image build only | BuildKit |

The registry proxy and the MCP aggregator are not MicroVMs. They run in the Daemon. See the [Daemon reference](../daemon/reference.md).

## Image

| Item | Value |
|---|---|
| Base | Wolfi (`cgr.dev/chainguard/wolfi-base`), glibc, `apk`. The tag is not pinned. |
| Base packages | `git`, `bash`, `libstdc++` and the shell of the user |
| `mise` | Release binary, version pinned by SHA-256 |
| Default shell of `agent` | `zsh`. The other values of `shell` are `bash` and `fish`. |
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

The helpers of `la-boiste.dev/boiste` keep the state of each harness in a volume and give its hosts. The paths and the hosts come from the documentation of each harness. They are not tested in a sandbox. The sources are in [`harness.cue`](../../internal/config/boiste/harness.cue).

| CLI | Helper and parameters | Variable | Mounts | `boiste.outbounds` entry |
|---|---|---|---|---|
| `claude` | `#ClaudeCode`, `#volume` | `CLAUDE_CONFIG_DIR` | `/home/agent/.claude` | `Anthropic`: `api.anthropic.com`, `claude.ai`, `platform.claude.com` |
| `codex` | `#Codex`, `#codex` | `CODEX_HOME` | `/home/agent/.codex` | `OpenAI`: `api.openai.com`, `auth.openai.com`, `chatgpt.com` |
| `gemini` | `#GeminiCLI`, `#gemini` | None | `/home/agent/.gemini` | `Google`: `generativelanguage.googleapis.com`, `cloudcode-pa.googleapis.com`, `oauth2.googleapis.com` |
| `copilot` | `#CopilotCLI`, `#copilot` | `COPILOT_HOME` | `/home/agent/.copilot` | `GitHubCopilot`: `*.githubcopilot.com`, `github.com`, `api.github.com` |
| `qwen` | `#QwenCode`, `#qwen` | None | `/home/agent/.qwen` | `Qwen`: `chat.qwen.ai`, `dashscope.aliyuncs.com` |
| `auggie` | `#Auggie`, `#auggie` | None | `/home/agent/.augment` | None. The Augment host is not in its documentation. |
| `opencode` | `#OpenCode`, `#opencode` and `#opencodeConfig` | None | `/home/agent/.local/share/opencode` and `/home/agent/.config/opencode` | `OpenCode`: `opencode.ai` |
| `goose` | `#Goose`, `#goose` and `#gooseConfig` | None | `/home/agent/.local/share/goose` and `/home/agent/.config/goose` | None. Add the entry of the provider that you select. |

All the hosts are on port 443. Each helper has its own parameter name, so one `sandbox` can embed several helpers. The [agents example](../../examples/agents/Boistefile.cue) embeds five.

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
| `podman` | `agent`, when the image has `podman` in root mode | Equal to `root` in the sandbox, once a service listens on the socket |

### Container engines

| Engine | Mode | Runs as | Agent access | Builder |
|---|---|---|---|---|
| `docker` | Root only | `root` | Through the group `docker` | BuildKit, through `docker buildx` |
| `podman` | Rootless (default) | `agent` | Direct | `buildah`, as `agent` |
| `podman` | Root | Not started | Remote client, through the group `podman` | Not available |

- `docker` containers use a bridge network.
- `podman` containers use the network of the sandbox in rootless mode.
- In root mode, the image holds the packages, the group `podman` and `CONTAINER_HOST`. The Daemon does not start `podman system service`, and does not write the registry proxy settings for root. A root `podman` has no working engine.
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
| `CONTAINER_HOST` | `unix:///run/podman/podman.sock` | `podman` in root mode, set in the image. No socket exists at this path. |

A session through `su - agent` has no `SSH_AUTH_SOCK`.

`msb ssh` starts `/bin/sh` and sets no `SHELL`. The image sets `SHELL` and hands an interactive session over to the login shell of `agent`. A command that you pass, `la-boiste ssh -- <cmd>`, runs as `sh -c`: it has no `SSH_AUTH_SOCK`, no alias, and a `PATH` with no mise shims. Use `la-boiste ssh -- zsh -lic '<cmd>'` to get them.

### Per-instance files

The runtime writes these files at each start. Each instance gets a new registry proxy token and a new CA.

| Path | Content | Engine | Owner and mode |
|---|---|---|---|
| `/etc/docker/daemon.json` | Registry proxy token | `docker` | `root`, not readable by `agent` |
| `/home/agent/.config/containers/containers.conf.d/90-la-boiste.conf` | Registry proxy token | `podman` rootless | `agent`, 600 |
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

### Volume lifetime

| Volume | Lifetime |
|---|---|
| Named volume | Lives after the sandbox. Survives a rebuild. |
| Owned volume | Private to one sandbox. Removed with the sandbox. Does not survive a rebuild. |
| Orphan volume | A named volume that its environment no longer declares (`undeclared`), or whose environment was removed (`orphan`). La boiste does not remove it automatically. `la-boiste volume ls` shows it, and `la-boiste volume prune` removes it. |

A named volume keeps the kind and the size that it had when msb created it. `start` and `rebuild` compare each declared volume with the volume on the Host (the kind, and the capacity of a `disk` in msb). If the kind or the size is different, they fail before they stop, build or start anything. The error names the volume, the kind and size on the Host, and the declared kind and size. `rebuild` keeps the volumes, so it cannot apply the change. To apply it:

1. Copy the data of the volume that you must keep.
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
| Test | Both modes work on msb 0.8.5 (test of 2026-12-20). |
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
| `podman` rootless | `/home/agent/.local/share/containers` | `tmpfs`, owner `agent` | 2 GiB |
| `podman` rootless | `/var/tmp` | `tmpfs`, mode 1777 | 1 GiB |

- A `tmpfs` path uses the memory of the sandbox. Its content is lost at each stop.
- A declared `disk` volume on the path replaces the `tmpfs`.
- Only a `disk` volume keeps the engine storage after a stop. A crash can corrupt it. See [How to recover after a crash](how-to-recover-after-a-crash.md).
- Docker 29 keeps its `containerd` data under `/var/lib/docker/containerd`. `/var/lib/containerd` is not used.

## What survives

| Item | Stop, then start | Rebuild | Sandbox removed |
|---|---|---|---|
| Files of the root file system | Kept | Lost | Lost |
| Named volume (`dir` or `disk`) | Kept | Kept | Kept |
| Owned volume | Not tested | Lost | Lost |
| Engine storage on `tmpfs` | Lost | Lost | Lost |
| Engine storage on a `disk` volume | Kept | Kept | Kept |
| Compose volumes on a `disk` volume | Kept | Kept | Kept |
| Registry proxy token and CA | Replaced | Replaced | Lost |
| SSH host key of the sandbox | Not tested | Replaced | Lost |
| ADE server files outside a volume | Kept | Lost | Lost |

- "Kept" for the root file system after a stop and start is a test result of msb. Running processes do not survive a stop.
- `la-boiste remove` keeps the named volumes. See [CLI commands](../cli/commands.md#remove).
- Snapshots are deferred. See [How to use snapshots](how-to-use-snapshots.md).

## Effects of a kill

`la-boiste stop` runs a stop sequence that avoids these effects. The sequence is in the [Daemon reference](../daemon/reference.md#stop-sequence). A kill of the MicroVM without the sequence had these recorded effects:

| Effect | Observation |
|---|---|
| Recent writes | 3 s of writes with no `sync` were all lost, also the file creation, in a `disk` volume and in the root file system. |
| ext4 journal | `disk` volumes mounted again after the kill. The kernel log showed `EXT4-fs: recovery complete`. |

## Resources

This section is the single place for the measures of la boiste. Other pages link here.

### Settings

| MicroVM | Default CPUs | Default memory |
|---|---:|---:|
| Sandbox | 2 | 2G |
| MCP server | 1 | 512M |
| Builder | 2 | 4G |

| Resource | Range | Tested value |
|---|---|---|
| CPUs | 1 to 8 | 2 |
| Memory | Size in `M` or `G` | 2G (default) and 4G |
| Root disk | Size in `M` or `G`. Optional. | Not tested |

The defaults of la boiste replace the defaults of msb. The default of 2G is not checked with a heavy use, such as the server of an ADE or an agent CLI in a build.

### Measures

One run on the Host used for the check, with msb 0.8.5 and the default resources (2 CPUs, 2G). No statistics.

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
