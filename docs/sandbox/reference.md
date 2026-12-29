# Sandbox reference

This document describes the sandbox: its image, its users and rights, its paths, its storage, its resources and what an agent sees in it. The terms are in the [Glossary](../glossary.md). For the reasons behind this design, see [About the sandbox and its ecosystem](composition.md).

> **In short.** A sandbox runs its main MicroVM, plus one MicroVM for each MCP server and a shared builder. The CLI builds a Dockerfile and does not know what it holds. A managed image is an image that the library `mise` describes: Wolfi with mise and the agent CLIs of the harness. The base has a digest. The agent CLIs are not pinned. The user `agent` (UID 1000) runs the sessions. It is equal to `root` when the image has `docker`. Only volumes stay after a rebuild. Each main MicroVM has 2 CPUs and 2G of memory by default, and the builder has up to 4G and stops at the end of each build. This page owns the image pin policy, the sandbox fields written at each start, the builder facts and the measures.

The values come from an Apple Silicon Host, with msb 0.8.5. The measures are approximate.

## MicroVMs of a sandbox

| MicroVM | Count | Lifetime | Holds |
|---|---|---|---|
| Main MicroVM | 1 | While the sandbox runs | The agents, the ADE server, the container engine |
| MCP Toolset | 1 for each MCP server with an image | While the sandbox runs | One MCP server, its `env` values, its Host files and its secret placeholders |
| Builder | 1 for the Host, shared by all the sandboxes | From the first build. Each build stops it at its end. Its disks stay. | BuildKit and its layer cache |

The main MicroVM and each MCP Toolset have a field `strict`, which sets the strict mode of their network filter: see [Strict mode](network-reference.md#strict-mode). The field `allowPrivateDomains` opens the names of the local network: see [Private domains](network-reference.md#private-domains).

The registry proxy, the MCP service and the [Host servers](../glossary.md#host-server) are not MicroVMs. The first two run in the Daemon. See the [Daemon reference](../daemon/reference.md).

### Builder

| Item | Value |
|---|---|
| Name in msb | `lb-builder` |
| Image | `alpine:3.21`. msb pulls it on the Host. It is a tag, not pinned by digest. |
| Start | At the first build, the CLI creates the builder and installs BuildKit from the Alpine mirrors `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org`. At a later build, the CLI starts the stopped builder again (about 0.5 s) and starts only `buildkitd` (about 3 s). It runs no `apk add`. The published port of the Host stays the same. |
| After a build | The CLI stops the builder (it does not remove it). Its root disk keeps BuildKit, and the layer cache stays on its volume, so the next build uses the cache. The log shows `builder: stop lb-builder`. |
| Disks | The root disk is 8 GiB. The layer cache is on the msb disk volume `lb-builder-cache`, mounted at `/var/lib/buildkit`, 32 GiB. Both are sparse: the Host pays for the used part only, and the files do not shrink. BuildKit frees old layers when the volume fills up (its default garbage collection, not verified on a full disk). `build.resources.disk` sets the size of the volume. The default and the minimum are `32G`: a smaller value has no effect. If a build wants a larger volume than the one that exists, the CLI removes it and creates a larger one. The cache then starts empty one time, and the log shows `builder: the build cache grows to N MiB: it starts empty`. The volume never shrinks. One cache serves all sandboxes (see [Known limits](../security-model.md#known-limits)). `la-boiste volume ls` and `volume prune` do not show or remove this volume, and `system df` does not count it. |
| Restart | `builder: start lb-builder again` in the log. If the builder is still on (for example, after a crash of the CLI), the log shows `builder: reuse lb-builder`. |
| Lock | A lock serializes the builds. Each image of one command stops and starts the builder again. A second build, also from another process, waits for the first and logs `builder: another build is running, waiting`. Before the CLI starts or creates the builder, it waits until the Host has free memory for the builder (4G by default) plus 1 GiB. It checks every 2 s and logs at most once every 30 s. After 10 minutes it logs `builder: still short of memory, starting anyway` and starts. If the CLI cannot read the free memory, it does not wait. The span `la_boiste.build` has the wait in `builder.wait_seconds`. Verified only with unit tests. Not known with two real processes. |
| Created again | `builder: recreate lb-builder` in the log. It happens when `build.allowOutbound` or `build.resources` differ from the last build, also between two sandboxes. The layer cache stays. This takes about 5 s (measured on the test Host). |
| Network | The `build.allowOutbound` of the image, plus the two Alpine mirrors on all ports. With no `build.allowOutbound`, the whole public Internet. The library `mise` always sets a closed list. An empty set is closed too. The set has rules only: it accepts no `@` key. A rule set to `false` only leaves the host out of the list: it is not a deny rule in a build, so a wildcard, a CIDR or an Alpine mirror can still reach the host. `null` erases a rule of the library (see [Values of a rule](network-reference.md#values-of-a-rule)). `la-boiste plan` does not show the Alpine mirrors. |
| CA in a `RUN` step | With a closed set, the builder gives each `RUN` step its CA bundle, which holds the CA of msb, and sets `NODE_EXTRA_CA_CERTS`, for the managed image and for a Dockerfile. A Dockerfile does not set it. Verified with the Dockerfile of [Building your own sandbox image](tutorial-custom-image.md). Also verified with the Dockerfile of the `memory` MCP server (`node:24-alpine`, `RUN npm install -g`), with a closed list of the build hosts of the library `mise` and the three Docker Hub hosts (see [Verification](../verification.md)). Not known with other base images. |
| Several images | Each image builds with its own `build` block. An MCP server with a Dockerfile whose `build.allowOutbound` or `build.resources` differs from the sandbox thus creates the builder again at each build of the two images. Prefer one common set for the main MicroVM and the servers: put it in one field, for example `_build`, and use it in each `build`. Write it with `&`: two sets merge with `&` and each rule stays once (see [Sets](../configuration.md#sets)). The order of the rules has no effect. |
| Hosts of Docker Hub | In [Building your own sandbox image](tutorial-custom-image.md#step-5-declare-the-image-and-its-build-network). |
| Removal | La boiste has no command for it. Use msb. `msb remove --force lb-builder` removes the builder and keeps the layer cache. To free the cache, then run `msb volume rm lb-builder-cache`. The next build creates both again. |
| Stop by hand | Rarely needed, because each build stops the builder. `msb stop lb-builder` also works. |

## Image

The CLI builds an image from a Dockerfile (inline or in a file) and the build rules: `build.allowOutbound`, `build.secrets` and the resources. It hashes the inputs and keeps the layer cache. It does not know what the image holds. The table below describes the managed image: the image that the CUE library `mise` writes (see [The package mise](../boiste-library.md#the-package-mise)).

| Item | Value |
|---|---|
| Image reference | The `from` of an existing image has the form `[host[:port]/]path[:tag][@digest]`, for example `alpine:3` or `ghcr.io/org/app:1`. `check` tests only this form, offline: it does not ask the registry if the image exists. A placeholder such as `app:<version>` fails with `invalid image reference: expected ...`. |
| Architecture | The architecture of the Host: `arm64` or `amd64` (x64). A custom image must be for this architecture too. |
| Base | Wolfi (`cgr.dev/chainguard/wolfi-base:latest`), glibc, `apk`. Pinned by digest: `cgr.dev/chainguard/wolfi-base:latest@sha256:0832f44406b8c9adac5783a829e2cae1daa7a7f32f56e61135f13151995385fc` (index of 2026-12-22, amd64 and arm64), set as `#base` in `catalog.cue` of the library `mise`. The public registry has only the tag `latest`, so the digest is the only pin. To get a newer base, change the digest in the library. Get it with `crane digest cgr.dev/chainguard/wolfi-base:latest`. |
| Base packages | `git`, `bash`, `libstdc++`, `openssh-client`, `curl`, `ca-certificates` and the shell of the user |
| `mise` | Release binary, version pinned by SHA-256 in the library `mise` |
| Node.js of a harness | A harness that installs from npm (`claude`, `codex`, `gemini`, `opencode`, `copilot`, `qwen`, `auggie`) adds the Wolfi packages `nodejs-24` and `npm`. A `node` in `tools` installs with mise, and the mise shims come first in the `PATH` of the sandbox, so `node` is then the version of `tools`. A `node` in `tools` also needs `packages: {libatomic: true}` (it did not work in the test without it). The `lang.node` products add `libatomic` themselves. |
| Agent CLI versions | Not pinned. A build installs the latest version from npm (`goose`: the latest GitHub release). The library has no version field for a harness. To pin a version, use a Dockerfile image. |
| `dotfiles` | A git repository with a mise configuration (`config.toml` or `mise.toml` at its root). The build clones it into `~/.config/mise` and runs `mise dotfiles apply`. It brings `tools`, the aliases and the `[dotfiles]` of mise. It is not a stow or chezmoi repository: for these, see [Daily driver](../../examples/daily-driver/README.md). With `dotfiles`, `tools` and `aliases` are schema errors. Not known: a build where `tools` or aliases come from the repository (see [Verification status](../verification.md#build-and-image)). |
| `tools` | Each key is a mise tool name, with an optional backend prefix, for example `"pipx:jupyterlab"`. `check` does not check the names, so a wrong name fails at the build. mise gets the version string: an exact version, for example `"0.5.11"`, pins the tool. `"latest"` or a prefix such as `"22"` does not: the build takes the newest matching version, and the image keeps it (see the row `Build cache`). With `mise.#Sandbox`, the library adds the hosts of mise itself, not the download hosts of each tool (a `lang.<language>.#use` product adds those: see [Languages](../boiste-library.md#languages)). Add the other hosts to `#mise.buildOutbound`. A tool from PyPI also needs `pypi.org:443` and `files.pythonhosted.org:443` in the build list (not known). A `pipx:` tool also needs `uv` (or `pipx`) and `python` in `tools`, for example `{python: "3.13.1", uv: "0.5.11", "pipx:jupyterlab": "4.3.4"}` (not known). |
| Build cache | The builder keeps a layer cache (see [Builder](#builder)). A step whose text did not change can come from the cache. The staleness hash covers the text of the inputs (the Dockerfile text, the target, the arguments, the context), not what they resolve to. So a new version of an agent CLI, of an `apk` package, or of a tool with `"latest"` or `"22"` (in `tools`, or in the mise configuration of a dotfiles repository) does not change the hash. `start` and `status` report nothing, and the image keeps the version of the day of its build. A `rebuild` without `--no-cache` can take that version from the cache. To upgrade, see [Update the tools and the agent CLIs](../cli/how-to-change-a-sandbox.md#update-the-tools-and-the-agent-clis). |
| Default shell of `agent` | `zsh`. The other values of `shell` are `bash` and `fish`. |
| Shell startup | The image writes the `mise activate` line of the shell in system files. `zsh`: `/etc/zsh/zshrc` and `/etc/zshrc`. `bash`: `/etc/profile.d/mise.sh`, `/etc/bash.bashrc` and `/etc/bash/bashrc`. `fish`: `/etc/fish/conf.d/mise.fish`. A dotfile in your home (`~/.zshrc`, `~/.bashrc`, `~/.config/fish`) does not replace these files (from the code; not known on a MicroVM). For a `msb ssh` session and a command passed to SSH, see [Environment variables](#environment-variables). |
| Final image user | `root` |
| Harness self-update | Off. The image is immutable. |
| Container engine | None, `docker`, or `podman` (`containerEngine` of `#mise`). One engine at most. |
| Git identity and signing key | `git` of `#mise`. The library writes `/etc/gitconfig` as a `files` entry at each start: it is not in the image. A Dockerfile image has none unless you write the `files` entry yourself. |

### Login message

A managed image shows a message (MOTD) in a new terminal when a tool or an agent CLI has an update:

```text
 ╭─ la boiste · quickstart ────────────────────────────────────╮
 │  jq            1.7.1 → 1.8.2                                │
 │  claude-code   2.1.0 → 2.1.358                              │
 │                                                             │
 │  la-boiste rebuild quickstart --no-cache   on the Host      │
 ╰─────────────────────────────────────────────────────────────╯
```

The box has colours. `NO_COLOR` turns them off. A terminal narrower than the box shows the same lines with no frame. A package from npm shows with no scope (`claude-code`). When only mise tools have an update, the box also gives `mise upgrade`, for the sandbox. When an agent CLI has one, it gives only the rebuild, which updates the tools too.

The message updates nothing: see [Update the tools and the agent CLIs](../cli/how-to-change-a-sandbox.md#update-the-tools-and-the-agent-clis).

| Item | Value |
|---|---|
| Setting | On by default with `mise.#Sandbox`. `#mise: {motd: false}` turns it off. This changes the image, but it is the last step: the build runs no other step again. An image with no tool, no `dotfiles` and no agent CLI from npm has no message. |
| Covered | The mise tools (`tools` and the mise configuration of a dotfiles repository), with `mise outdated`: an exact version stays pinned, and `"24"` reports the newest 24.x. The agent CLIs from npm, with `npm outdated -g`. |
| Not covered | `goose` (a GitHub release), the `apk` packages, the base image, mise, and the tools of the mise file of a project (the check runs from `/`). |
| When it shows | The check finds the new versions in the background, once a day at most, so the first terminal of a new main MicroVM shows nothing. Each new terminal compares them with the installed versions, with no network: a package that you updated is not in the message any more. Nothing shows when all is up to date. |
| Who sees it | The user `agent`, in an interactive shell with a terminal, once for each terminal (not in a nested shell). An agent that runs commands does not see it. |
| Network | The image opens no host for the check. The check needs `mise-versions.jdx.dev:443` for most mise tools (some tools need the host of their own source), and `registry.npmjs.org:443` (or the host of `#mise.npmRegistry`) for the agent CLIs, in `sandbox.allowOutbound`. `agentic.<harness>.#use` does not open the npm registry (the `lang.node` products do). |
| No message | It does not mean that all is up to date. When the network refuses a check, the check finds nothing and the message does not say that the check failed. |
| Files in the sandbox | The result is in `/var/cache/la-boiste/updates`. The script is `/etc/la-boiste/motd`. To force a new check, run `rm /var/cache/la-boiste/checked`, then open two terminals. |
| Existing images | A CLI update that adds or changes the message changes the text of the managed image: `start` rebuilds it once. |

### Prompt

The shell of a managed image has a prompt that tells who and where you are: `agent@demo ~/work $`, with the user in green and the folder in blue. `demo` is the name of the sandbox. Without it, bash shows `bash-5.3$` and zsh shows the host name only.

| Item | Value |
|---|---|
| Setting | On by default with `mise.#Sandbox`. `#mise: {prompt: false}` turns it off. |
| Shells | `bash` and `zsh` read `/etc/la-boiste/prompt.bash` or `/etc/la-boiste/prompt.zsh` from their system rc files. `fish` has the function `fish_prompt` in `/etc/fish/functions`. Only an interactive shell sets it. |
| Your prompt wins | The dotfiles come after the system files: a prompt in your `.bashrc`, `.zshrc` or `config.fish` replaces this one. |
| `NO_COLOR` | The prompt has the same text and no colour. |
| Existing images | The prompt adds a step to the managed image: `start` rebuilds it once. |

### Harness catalog

The harnesses are the agent CLIs of the package `agentic`. `mise` does not install them. This table has the first 8; [the other agents of Orca](../boiste-library.md#the-other-agents-of-orca) has the rest.

| CLI | Install location |
|---|---|
| `claude`, `codex`, `gemini`, `opencode`, `copilot`, `qwen`, `auggie` | `/usr/local` (npm global prefix), owned by `root` |
| `goose` | `/home/agent/.local/bin`, owned by `agent` |

The package `la-boiste.dev/boiste/mise/agentic` has one product for each harness: `agentic.<harness>`. Its `#use` opens the hosts of the harness, adds the harness to `#mise` (the managed image) and keeps the state of the harness in a volume. See the [reference of the boiste library](../boiste-library.md#harnesses).

### Image sizes

| Image | Archive size |
|---|---:|
| With `claude` and `node` | 418.8 MiB |
| With the 8 agent CLIs | 958.0 MiB |
| With `docker` and no agent CLI | 225.5 MiB |
| With `podman` and no agent CLI | 173.0 MiB |

To build a custom image, see [Building your own sandbox image](tutorial-custom-image.md).

## Sandbox fields written at each start

The CLI does not know what the image holds. It writes these fields in the MicroVM at each start, after the image is built. They are not in the image hash: a change does not rebuild the image. The library `mise` sets them for a managed image. You can also set them for an image of your own.

| Field | Content | Rule |
|---|---|---|
| `knownHosts` | Map of a domain to `"auto"` or to `"type key"` | The CLI writes `/etc/ssh/ssh_known_hosts`. It resolves `"auto"` on the Host with `ssh-keyscan` and records the key in `Boistefile.lock`. The daemon reads the result from the state file `guest_known_hosts` (see [Daemon reference](../daemon/reference.md)). |
| `files` | Map of an absolute guest path to `{content, values, mode}` | The CLI writes the file as `root`. `mode` is 4 octal digits, `"0644"` by default (the CLI checks it again before it runs a command). Under `/home/agent`, the CLI gives to `agent` each folder that it creates for the file, and the file itself; a folder that exists is not changed. The path has no `..`. `{{name}}` in `content` is replaced by the value `name` of `values`, read on the Host (a literal, or a source `env`, `command` or `file`). A value has no control character, no double quote and no backslash. |
| `sshAgent` | `key`: a public key, as text or from a source | The filter of the SSH agent signs only with this key. See [How to sign commits](how-to-sign-commits.md). |
| `containerEngine` | `"docker"` or `"podman"` | The CLI connects the engine of the image to the registry proxy of the Host. See [Container engines](#container-engines). |
| `provision` | Map of a name to `{run, optional}` | The CLI runs each `run` as `root` in a shell, at each start, in the sorted order of the names. A failed step with `optional: true` is a warning. A failed step with `optional: false` is an error. |

Order at each start: the owner of the volumes, the engine, `knownHosts`, `files`, then `provision`. A file that comes from `files` is thus on disk when a `provision` step runs.

`la-boiste plan` shows `container_engine`, `ssh_agent_key`, `files` and `provision`. It shows the hash of the content of a file (`content = "..."`) and of the script of a step (`run = "..."`). When the text is new or changed, it shows the lines that changed as written (with `{{name}}` not replaced) in a heredoc closed by the hash, never a value; `--all` shows the whole text. A binary content shows its size only.

> [!IMPORTANT]
> The plan and the validation of `start` show the lines of the `content` of a file and of the `run` of a step that change, and so do the logs of a CI job that runs them. Never write a secret in them: use a `{{name}}` with a value from a secret source (`env`, `command` or `file`).

The library declares these steps: `docker-start` (starts the Docker daemon), `podman-prepare` (tmpfs for the storage of Podman) and `java-ca` (the CA of msb in the JDKs of mise).

Tested on a MicroVM (msb 0.8.5, 2026-12-23) with a managed image that the library built: `/etc/gitconfig` with the signing key, `/etc/ssh/ssh_known_hosts`, the step `podman-prepare` and `podman --version`. Not run: the Docker variant on a real build, and the registry proxy wiring end to end after this change.

## Reminders

`reminders` is what a person has to do in a sandbox, for example a sign-in. La boiste shows each reminder at the end of `start` and `rebuild`, in the sorted order of the names. It runs none of it: you do it when you want.

| Field | Rule |
|---|---|
| `title` | Required. One line, 60 characters maximum. |
| `on` | Required. `check: "<command>"` or `firstStart: true`. |
| `message` | Required. What to do: a command to copy, a link. It is shown as written. |

- `check`: the reminder shows while the command fails. The command runs at each `start`, in the sandbox, as the SSH user, in its login shell. Its output does not show. It stops after 30 seconds.
- `firstStart`: the reminder shows one time. `la-boiste remove` then lets it show again.

```cue
sandbox: reminders: tailscale: {
	title: "Connect the sandbox to your tailnet"
	on: check: "tailscale status"
	message: "la-boiste ssh -- tailscale up --operator=agent"
}
```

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
| `/usr/local/bin/lbguest` | The command of the stdio MCP servers: see [Daemon reference](../daemon/reference.md#mcp-service). Present when the file declares an MCP server. |
| `/etc/la-boiste/mcp.json` | The list of the MCP servers, for an agent |
| `http://127.0.0.1:<port><path>` | One URL for each HTTP MCP server |
| `/etc/gitconfig` | Git name, email and signing setup. The CLI writes it at each start (`files`), when `git` is set in `#mise`. |
| `/etc/ssh/ssh_known_hosts` | The SSH host keys of `knownHosts`, written at each start |

The private SSH keys are never in the sandbox. The sandbox has no file of allowed signers, so `git log --format=%G?` in the sandbox gives `N`. The Host verifies the signatures. See [How to sign commits from the sandbox](how-to-sign-commits.md).

### Environment variables

| Variable | Value | Condition |
|---|---|---|
| `SSH_AUTH_SOCK` | `/run/lb/ssh-agent.sock` | SSH login session of `agent` |
| `PATH` | Includes `/home/agent/.local/bin` | Always |
| `MISE_ENV` | `lb`: mise reads `~/.config/mise/config.lb.toml` | Always |
| `MISE_YES` | `1` | Always |
| `SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE`, `CURL_CA_BUNDLE` | `/etc/ssl/certs/ca-certificates.crt` (one file for all three) | Set by msb in the MicroVM; seen with a closed network |
| `NODE_EXTRA_CA_CERTS` | `/.msb/tls/ca.pem` | Set by msb in the MicroVM; seen with a closed network |

| Variables of | Session of `la-boiste ssh` | `su - agent` |
|---|---|---|
| `secrets` (the placeholder `LB_PH_<NAME>`) | Not known: `su agent -c` stood in for it, and the exact environment of that session was not reproduced | Lost: did not work in the test |
| `env` of the sandbox, and the token variables of `#registries` | Not known | Lost: did not work in the test |
| The CA variables | Not known | Lost: did not work in the test |

Check and repair your session:

1. Run `env` in the session and look for the variable.
2. If a variable is missing, export it by hand, for example `export NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem`.
3. A missing placeholder: `export GH_TOKEN=LB_PH_GH_TOKEN` (the value is `LB_PH_<NAME>`). Not known: that this works. No other workaround is known.

A session through `su - agent` has no `SSH_AUTH_SOCK`. La boiste sets none of the four CA variables itself, apart from the two that its products set (see below): msb sets them (seen 2026-12-23, msb 0.8.5, in the guest of a sandbox with a closed network, where TLS interception is on). An image of your own gets the same variables when the interception is on, and la boiste turns it on (verified 2026-12-23, msb 0.8.5, `msb run` with `alpine:3.21`, `--no-net --net-rule allow@example.com:tcp:443 --tls-intercept`: the three bundle variables and `NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem` were set, the CA of msb was in the bundle, and `wget https://example.com` worked with no option). Without `--tls-intercept`, msb sets no variable and `/.msb/tls` is empty.

Environment variables do not reach a login shell as `agent` (`su - agent`): this did not work in the test. This holds for the four CA variables, the CA variable that `#use` sets, the token variables of `#registries`, the placeholders and a plain `env` variable. In `su - agent`, Node.js (`fetch`, `npm`) and `uv` did not work in the test without the CA variable. `pip`, Go and `cargo` use the system store and worked with no variable. Whether the image of the library differs is not known. The table above gives the result for each kind of variable. The test record is in [Verification](../verification.md#build-and-image). A possible fix, not done: an export in `/etc/profile.d`. It does not cover a login shell of zsh. The library sets some variables in the `env` of the sandbox: the `#use` of the Node.js products (`node`, `node.pnpm`, `node.yarn`, `node.bun`) sets `NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem`, and `python.uv` sets `SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt`. Without TLS interception, `/.msb/tls` is empty. Node.js 26 with `NODE_EXTRA_CA_CERTS` that points to the missing file prints no warning (exit code 0).

Python tools (verified 2026-12-23, msb 0.8.5, managed image with `tools: {python: "3.12", uv: "latest"}`, uv 0.14.0). The Python runtime is verified. A closed build is not known. In that run, `pip install` works with or without `SSL_CERT_FILE`, because pip uses the system store. `uv pip install` works because msb sets `SSL_CERT_FILE` and `REQUESTS_CA_BUNDLE`. Without them, `uv` fails with `invalid peer certificate: UnknownIssuer` and prints a hint to use `--tls-ca-store system`, which works. `uv sync` uses the same settings (not run). `--native-tls` does not exist in this version of uv. PyPI needs the rules `pypi.org:443` and `files.pythonhosted.org:443` (both worked). `uv python install 3.13` downloads from `https://github.com/astral-sh/python-build-standalone/releases/...`: uv tries `releases.astral.sh:443` first, then falls back to `github.com:443`, which redirects to `release-assets.githubusercontent.com:443` (verified 2026-12-23, msb 0.8.5, uv 0.14.0, Python 3.13.18). With only `github.com:443`, it failed ("Failed to fetch"). With `github.com:443` and `release-assets.githubusercontent.com:443`, it installed. `releases.astral.sh:443` is optional.

#### Java tools and the CA of msb

The JVM reads neither `SSL_CERT_FILE` nor `NODE_EXTRA_CA_CERTS`. It reads only a Java key store (JKS or PKCS12). Without a fix, every HTTPS request of Maven and Gradle failed in the test (msb 0.8.5, 2026-12-23) and `curl` worked. A variable cannot fix this. In the test, the JDK of the managed image (Temurin 21) did not accept a PEM file with `-Djavax.net.ssl.trustStore`, with the type `PKCS12`, `JKS` or `PEM`, nor with the system bundle. The image build cannot import the CA: msb makes it when the MicroVM boots (before the first process), and it adds the CA to `/etc/ssl/certs/ca-certificates.crt` at the same time.

So a `provision` step imports the CA at each start of the MicroVM. The product `lang.java.maven` and `lang.java.gradle` declare it (step `java-ca`, optional). For each JDK that mise installed for `agent`, it runs `keytool -importcert` on `lib/security/cacerts` with the alias `lb-msb`. It removes this alias first, so a restart does not add the CA twice. With no `/.msb/tls/ca.pem` (open network) or no JDK, the step does nothing. A failed import is a warning in the daemon log, because the step is optional, and the MicroVM starts. Maven, Gradle, and any other program on the JDK then work with no option (verified 2026-12-23, msb 0.8.5, managed image with `lang.java.maven.#use` and with `lang.java.gradle.#use`: before the step `mvn dependency:get` and a Gradle dependency resolution failed, after it both worked, and a second run of the step was harmless). A JDK that is not in the mise directory of `agent` (a JDK of your own, or a Gradle toolchain that Gradle downloads) is not known: import the CA yourself.

The hosts of the Java tools are in [Languages](../boiste-library.md#languages).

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

One line for each kind: `volumes: work: {kind: "dir"}` and `volumes: store: {kind: "disk", size: "10G"}`. `size` is for `disk` only. For a cache or a project, use `dir`. Use `disk` for the storage of a container engine.

Use `dir` for files and datasets, and `disk` for engine storage. The speed of the two kinds is not measured.

### Volume lifetime

| Volume | Lifetime |
|---|---|
| Named volume | Lives after the sandbox. Survives a rebuild. |
| Owned volume | Private to one sandbox. Removed with the sandbox. Does not survive a rebuild. |
| Orphan volume | A named volume that its sandbox no longer declares (`undeclared`), or whose sandbox was removed (`orphan`). La boiste does not remove it automatically. `la-boiste volume ls` shows it, and `la-boiste volume prune` removes it. |

A named volume keeps the kind and the size that it had when msb created it. `start` and `rebuild` compare each declared volume with the volume on the Host (the kind, and the capacity of a `disk` in msb). If the kind or the size is different, they fail before they stop, build or start anything. The error names the volume, the kind and size on the Host, and the declared kind and size. `rebuild` keeps the volumes, so it cannot apply the change. To apply it:

1. Copy the data of the volume that you must keep (see [Files and code in and out with no forge](../cli/commands.md#files-and-code-in-and-out-with-no-forge)).
2. Run `la-boiste stop`.
3. Run `la-boiste volume rm <name>@<volume>`. This removes the data of the volume.
4. Run `la-boiste start`. It creates the volume again with the declared kind and size.

`la-boiste status` shows the volume as `! Volume <name>@<volume> changed`, with the two values and the command to run.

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
| Any | Parent folders that the mount creates, for example `/home/agent/go` for a mount on `/home/agent/go/pkg/mod` | Not known. If the owner is `root`, a tool cannot write next to the mount. To avoid it, mount a volume on `/home/agent/go` itself: a `dir` volume under `/home/agent` belongs to `agent` (see the rows above). |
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
| SSH host key of the sandbox | Kept (not tested) | Kept | Lost (the file `host_key` is in the state directory, which `remove` deletes) |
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
| Main MicroVM | 2 | 2G |
| MCP server in a MicroVM | 1 | 512M |
| Builder | 2 | 4G |

| Resource | Range |
|---|---|
| CPUs | 1 to 8 |
| Memory | Size in `M` or `G` |
| Root disk | Size in `M` or `G`. Optional. |

The defaults of la boiste replace the defaults of msb. A heavy use, such as the server of an ADE or an agent CLI in a build, can need more than the default of 2G.

### Budget of the Host

This table adds the defaults for one sandbox. The memory of a MicroVM is its upper limit, not the memory that it uses: the measures below give the use at idle.

| Item | Memory | Disk of the Host |
|---|---:|---|
| Main MicroVM | 2G (3G or more with Orca, see [How to connect an ADE](how-to-connect-an-ade.md)) | The image, see [Image sizes](#image-sizes), and the volumes |
| Each MCP server with an image | 512M | Its image |
| Builder | 4G, only during a build | Two sparse disks that grow and do not shrink: see [Builder](#builder) |
| First build, total | | About 12 GB free, see [Requirements](../../README.md#requirements) |

The builder stops at the end of each build and gives its memory back. A `rebuild`, or a `start` that follows a changed image, builds while the sandbox runs: the Host then needs memory for the two MicroVMs. The peak memory of the builder is not measured, so it is not known if a smaller builder is enough.

A Mac with 8 GB of memory is not known to work. On such a Mac, close the other applications during the first build.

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
- The disks of the builder grow on the Host: see [Builder](#builder).

## msb data on the Host

| Item | Location |
|---|---|
| Named `disk` volume | `~/.microsandbox/volumes/<name>/disk.raw` |
| Named `dir` volume | Not known |
| Owned volumes | `~/.microsandbox/sandboxes/<sandbox>/owned-volumes/` |

msb gets each volume as `<name>_<volume>`, where `<name>` is the name of the sandbox. A name has no `_`, so the prefix is not ambiguous. The naming scheme of the MicroVMs is not defined. msb also keeps images, snapshots and the disks of the builder on the Host. The full list, and the files that the CLI writes, are in [CLI and the Host](../cli/host-integration.md).

## See also

- [About the sandbox and its ecosystem](composition.md)
- [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md)
- [How to remove a sandbox](how-to-remove-a-sandbox.md)
- [How to recover after a crash](how-to-recover-after-a-crash.md)
- [Network reference](network-reference.md)
- [Secrets reference](secrets.md)
