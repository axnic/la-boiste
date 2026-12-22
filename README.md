<!-- markdownlint-disable MD033 MD041 -->

<p align="center"><a href="README.md">English</a> · <a href="README.fr.md">Français</a></p>

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo.full.dark.png">
  <img src="docs/assets/logo.full.png" alt="la boiste" width="260">
</picture>
</p>

<p align="center"><strong>AI coding agents keep watch in a sealed box, where no token or key sleeps. Free of tribute, free and local.</strong></p>

<p align="center">
<a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/axnic/la-boiste"></a>
<a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/github/license/axnic/la-boiste"></a>
<a href="https://github.com/axnic/la-boiste/actions/workflows/merge_group%2Cpull_request%2Cpush.qa.yaml"><img alt="CI: Quality Assurance" src="https://img.shields.io/github/actions/workflow/status/axnic/la-boiste/merge_group%2Cpull_request%2Cpush.qa.yaml?label=CI"></a>
<a href="https://github.com/axnic/la-boiste/releases"><img alt="Release" src="https://img.shields.io/github/v/release/axnic/la-boiste?include_prereleases"></a>
<a href="docs/README.md"><img alt="Docs" src="https://img.shields.io/badge/docs-docs%2F-blue"></a>
</p>

*La boiste* runs an AI coding agent (Claude Code, Codex, Gemini CLI and five others) in a MicroVM on your Mac. You
describe the sandbox in one file, `Boistefile.cue`. You connect to it over SSH from your terminal or from an ADE such as
Orca. The agent works in the sandbox, and your credentials stay on your Mac.

- **A real kernel boundary.** Each sandbox is a MicroVM with its own kernel, not a container. Its network is closed:
  only the domains you list are reachable.
- **Secrets stay on the Mac.** An API token enters the sandbox as a placeholder. The real value is added to the request
  outside the sandbox, and only for the hosts you name.
- **One file, reviewed before it runs.** The configuration is CUE, checked by a schema. `start` shows what changes and
  asks you to approve each command and build.

Here is a minimal `Boistefile.cue`. It puts Claude Code in a sandbox that reaches Claude and GitHub, and nothing else.

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "demo"

volumes: {
	work:   {kind: "dir"} // your clones
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.github.outbounds])
}
```

```console
$ la-boiste check
Checking demo  Boistefile.cue

  ✓ Configuration  parsed, valid against the schema
  ✓ Volumes        2 declared, 2 mounted
  ✓ Network        6 rules, none opens the local network
  ✓ Secrets        none
  ✓ Commands       none
  ✓ Image          sandbox: managed (claude)
  ✓ MCP servers    none
  – Host keys      no "auto" host key
  ✓ Host           msb 0.8.5, ssh, git

Result: 8 passed, 1 skipped. demo is ready: la-boiste start
```

`la-boiste plan` shows what `la-boiste start` will change, and `start` asks you to approve it. The full `plan` output
is in the [quick start](#quick-start).

> [!NOTE]
> The project is pre-1.0. The configuration, the CLI and the files on disk can still change between versions. See
> [Status](#status).

## Install

You need a Mac with Apple Silicon. Linux and Intel Macs are not supported. The other requirements are in
[Platforms](docs/platforms.md).

Requirements on the Mac:

- [msb (microsandbox)](https://github.com/superradcompany/microsandbox) 0.8.5. Install it with
  `brew install superradcompany/tap/microsandbox`.
- An SSH client (`ssh`) in the `PATH`. The one of macOS works.
- About 12 GB of free disk space, and an Internet connection for the first build.

Then choose one way to get `la-boiste`.

**Release archive.** Download the archive for macOS arm64 from the
[releases page](https://github.com/axnic/la-boiste/releases), verify it as [SECURITY.md](SECURITY.md) describes, and
copy the `la-boiste` binary to a folder of your `PATH`.

**mise.**

```sh
mise use -g github:axnic/la-boiste@latest
```

**From source.** You need [mise](https://mise.jdx.dev/), which installs Go.

```sh
git clone https://github.com/axnic/la-boiste && cd la-boiste
mise trust && mise install
mise run build            # makes bin/la-boiste
```

The `build` task first cross-compiles the guest program `lbguest` into `internal/runtime/sandbox`, then builds the CLI.
Copy `bin/la-boiste` to a folder of your `PATH`.

Check the result:

```sh
la-boiste --help
```

## Quick start

This is the short path. The tutorial [Your first sandbox with Claude Code](docs/getting-started.md) goes slower and
says what to look for at each step.

1. Make a folder for the environment, and save the file above as `Boistefile.cue` in it. You can also copy
   [`examples/quickstart/Boistefile.cue`](examples/quickstart/Boistefile.cue).

   ```sh
   mkdir ~/demo && cd ~/demo
   ```

2. Check the file and the Host.

   ```sh
   la-boiste check
   ```

   `check` prints one line for each check: the schema, the volumes, the network rules, the secrets, the commands, the
   image, the MCP servers, the host keys and the Host (msb, `ssh`, `git`). If a check fails, it shows the faulty line
   and the reason, for all the errors at once. It starts nothing.

3. Read the plan.

   ```sh
   la-boiste plan
   ```

   `plan` shows what `start` will do, as the blocks below. Read the network rules here: this is the list of the places
   where the agent can send data.

   <details>
   <summary>Output of <code>la-boiste plan</code></summary>

   ```text
   la-boiste will make these changes to demo:
   Legend: + add  ~ change  - remove

     # volume.claude will be created
     + volume "claude" {
         + kind = "dir"
       }

     # volume.work will be created
     + volume "work" {
         + kind = "dir"
       }

     # sandbox will be created
     + sandbox {
         + image          = {
             + source  = "managed"
             + harness = [
                 + "claude",
               ]
             + shell   = "zsh"
             + hash    = "9aab8b856538"   # to build
           }
         + env            = {
             + "CLAUDE_CONFIG_DIR" = literal
           }
         + mounts         = {
             + "/home/agent/.claude" = volume.claude   # writable
             + "/home/agent/work"    = volume.work   # writable
           }
         + allow_outbound = [
             + "api.anthropic.com:443",
             + "claude.ai:443",
             + "platform.claude.com:443",
             + "api.github.com:443",
             + "github.com:22",
             + "github.com:443",
           ]
       }

   Plan: 3 to add, 0 to change, 0 to remove, 1 to build.
   ```

   </details>

4. Start the environment.

   ```sh
   la-boiste start
   ```

   `start` builds the image on the first run, which takes some minutes. Before it builds, it shows the changes and asks
   `Validate N change(s) and 1 build(s)? [y/N]`. Answer `y`. It then starts the Daemon, and the Daemon starts the
   sandbox. Without a terminal (a script, CI, an AI agent), `start` prints one ID for each change and exits with code 3.
   You validate with `la-boiste start --allow-<id>`. There is no flag that validates everything. See
   [Validation of changes](docs/cli/commands.md#validation-of-changes).

5. Open a shell in the sandbox.

   ```sh
   la-boiste ssh
   ```

   You are the user `agent`. Clone a project in `~/work`, run `claude` and sign in. The sign-in stays in the volume
   `claude`, also after a rebuild. To use an ADE instead of a shell, see
   [How to connect an ADE to a sandbox](docs/sandbox/how-to-connect-an-ade.md).

6. Stop the environment.

   ```sh
   la-boiste stop
   ```

   The next `start` does not build the image again. `la-boiste remove` deletes the sandbox, its images and its state.

## What it protects

The agent is a program that runs commands nobody reads before they run. A file, a web page or a dependency can give it
hostile instructions. *La boiste* does not make the agent safe. It limits what the agent can reach.

| Risk                                          | What la boiste does                                                                                                                                |
| --------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| Reaching your files                           | The sandbox runs in a MicroVM with its own kernel. It sees only the volumes and the files you declare.                                             |
| Sending data to any server                    | The network is deny by default. msb filters it outside the sandbox, so root in the sandbox cannot change the filter.                               |
| Reaching services on your Mac or your network | The sandbox has no network route to the Host. It has one vsock channel to the Daemon, which relays only the services it chooses.                   |
| Stealing a token                              | A secret in `secrets` enters as a placeholder. msb adds the real value to the HTTP headers of requests to the hosts in `sendTo` only.              |
| Stealing a registry credential                | The registry proxy holds it on the Host. The sandbox gets a token of the proxy.                                                                    |
| Stealing a signing key                        | The SSH agent filter lets the sandbox ask for signatures with the declared keys. The private key never enters.                                     |
| Running a hostile configuration               | `start` shows each command, build and network change, and asks you to approve them. The Daemon reads a frozen copy of the file that `start` saved. |
| MCP servers that spy on each other            | Each MCP server runs in its own MicroVM. The sandbox never reaches it over the network. A secret reaches it as a placeholder too.                  |

What stays open:

- **Declared domains are trusted.** The filter does not read the content of requests to a domain you declare. Many
  hosts that helpers declare (a forge, a model API) let any other person keep data with an account of their own.
  [The table of these hosts](docs/security-model.md#hosts-of-the-helpers-that-any-third-party-can-use) classifies them.
- **A secret is usable while the environment runs.** An attacker in the sandbox can ask for a signature, or send a
  request with the token to the declared host. The attacker cannot take the secret away. A placeholder works in HTTP
  headers only, so `git` over SSH cannot use one.
- **Values in `env` and mounted Host files are readable** in their MicroVM. With `rw`, a mount can change the file on
  the Mac.
- **Root in the sandbox.** The agent can be root, through the group `docker`. The MicroVM is the boundary, not the user
  rights.
- **msb decrypts the HTTPS of the sandbox** to check the domain. A client that pins a certificate can fail.
- **The registry proxy is open to every public registry by default.** This is a product choice. It is a second channel
  out, which accepts only registry API paths.
- **The MCP aggregator has no authentication on its URL**, and it does not judge what a server returns. A hostile
  server can put instructions in a tool description or a result.
- **Local access.** msb binds the SSH port of each sandbox on `127.0.0.1`. Each local process can try it, but msb
  accepts only its registered keys.
- **Git over SSH** can be blocked, because the egress filter is for HTTP and TLS.

The decisions and the limits are in [About the security model](docs/security-model.md). The verification status of each
statement is in [Verification status](docs/verification.md).

## How it works

```mermaid
flowchart LR
    User["You"] -->|"la-boiste commands"| CLI
    ADE["ADE or terminal"] -->|"SSH"| SB

    subgraph Host["Your Mac (Host)"]
        CLI["CLI"]
        subgraph D["Daemon (one per environment)"]
            RP["Registry proxy"]
            AGG["MCP aggregator"]
            AF["SSH agent filter"]
        end
        MSB["msb<br/>network filter, secret substitution"]
        SSHA["Host SSH agent"]
        MCPVM["MCP servers<br/>(one MicroVM each)"]
        SB["Sandbox (MicroVM)<br/>agents, container engine"]
    end

    CLI -->|"starts"| D
    D -->|"creates, stops"| MSB
    MSB --- SB
    SB <-->|"one vsock channel"| D
    AF --> SSHA
    AGG --> MCPVM
    SB -->|"declared domains only"| MSB
    MSB --> Net["Internet"]
    RP -->|"registry credentials<br/>added on the Host"| Net
```

- The **CLI** reads `Boistefile.cue`, builds the images (BuildKit in a builder MicroVM) and starts the Daemon.
- The **Daemon** runs only while the environment runs. It starts the sandbox through msb and carries the one vsock
  channel between the Host and the sandbox. It is not a `launchd` service.
- The **sandbox** is a MicroVM with the agent, its tools and, if you want, a container engine. Its network goes through
  msb, which filters it outside.
- The **registry proxy** and the **MCP aggregator** run in the Daemon. The aggregator shows all your MCP servers on one
  URL in the sandbox.
- The **ADE** connects over SSH. The `ssh_config` that the CLI writes in the state directory has a `ProxyCommand` that
  calls the CLI. The CLI does not edit `~/.ssh`.

More in [About the components and how they communicate](docs/architecture.md), with the reasons for each choice in
[About the technical choices](docs/technical-choices.md).

## Features

| Feature                 | What it does                                                                                                                                                                       |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Eight agent CLIs        | Claude Code, Codex, Gemini CLI, Copilot CLI, Qwen Code, OpenCode, goose and auggie, from a closed catalog. See the [sandbox reference](docs/sandbox/reference.md#harness-catalog). |
| Three image forms       | A managed image (Wolfi and mise: tools, packages, shell, dotfiles), your own Dockerfile, or an existing image.                                                                     |
| Closed network          | Deny by default, with a domain or IP rule and an optional port. The build has its own list, apart from the sandbox.                                                                |
| Secret placeholders     | `secrets` and `sendTo`: the real value is added outside the sandbox.                                                                                                               |
| Approval by ID          | `start`, `build` and `rebuild` ask before they run a command or build. Scripts pass `--allow-<id>`.                                                                                |
| `check`, `plan`, `lock` | Check the file and the Host, preview the changes, and record the SSH host keys of forges (`"auto"`) in `Boistefile.lock`.                                                          |
| Volumes                 | Only declared volumes survive a rebuild. `la-boiste volume` lists and removes them.                                                                                                |
| ADE over SSH            | `la-boiste ssh` and a generated `ssh_config`. Orca is verified. Other ADEs are not. See [Platforms](docs/platforms.md#ade).                                                        |
| Commit signing          | Sign commits with a key of the Host SSH agent. The key never enters the sandbox.                                                                                                   |
| MCP Toolsets            | Each MCP server in its own MicroVM, behind one aggregator that carries all MCP features.                                                                                           |
| Registry proxy          | The container engine pulls images through the Host, which adds the credentials.                                                                                                    |
| Helper library          | `la-boiste.dev/boiste`: hosts of forges and harnesses, and `#use` functions. See below.                                                                                            |

### The helper library

The CLI embeds a CUE package, `la-boiste.dev/boiste`. It has one field for each product, a Git forge or an agent CLI.
The package is plain CUE: it makes no network access and reads nothing on the Host.

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out // installs Claude Code, keeps its state
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.github.outbounds])
}
```

`boiste.<harness>.#use` installs the agent CLI in the managed image and keeps its sign-in and history in a volume. For
an image that is your own (a Dockerfile or a reference), pass `#install: false`. `boiste.<forge>.outbounds` lists the
hosts of a forge, and `knownHosts` its SSH host keys. A helper opens network access, so read `la-boiste plan` to see the
final rules. The full list is in the [Reference of the boiste library](docs/boiste-library.md).

## Alternatives

Two projects do a similar job. They do not aim at the same need. The facts below come from their repositories on
2026-12-22.

|                 | **la boiste**                                                                   | [coop](https://github.com/trailofbits/coop)                                                   | [paddock](https://github.com/vakovalskii/paddock)                |
| --------------- | ------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| Licence         | MIT                                                                             | Apache-2.0                                                                                    | MIT                                                              |
| Isolation       | MicroVM (msb), network closed by default                                        | One VM for each project (Lima on macOS, Firecracker on Linux)                                 | One container for each user, `cap_drop: ALL`, no direct Internet |
| Where it runs   | Your Mac (Apple Silicon)                                                        | Your machine (macOS or Linux)                                                                 | A server, used from a browser                                    |
| How you connect | SSH from any client, `la-boiste ssh`                                            | `coop claude`, `coop codex`, `coop grok`                                                      | Web UI with password and 2FA                                     |
| Credentials     | Placeholders for secrets, registry proxy, SSH agent filter                      | Optional proxy that keeps Anthropic and OpenAI keys on the host. Otherwise, direct forwarding | One harness token for each user, egress through a proxy chain    |
| Several people  | No                                                                              | Several VMs, one for each project                                                             | Yes                                                              |
| Agents          | Claude Code, Codex, Gemini CLI, Copilot CLI, Qwen Code, OpenCode, goose, auggie | Claude Code, Codex, Grok Build                                                                | Codex today, others announced                                    |
| MCP servers     | One MicroVM each, one aggregator                                                | Not documented in its README                                                                  | Tools built in (a CLI and a skill)                               |

What they do better:

- **coop** runs on Linux too (Firecracker), and its VMs are disposable. Its credential proxy is optional and covers the
  Anthropic and OpenAI keys.
- **paddock** serves several people from one server, with a browser UI, 2FA and a proxy chain for networks where AI
  APIs are blocked.

*La boiste* adds a closed network with a domain list, secrets of any HTTP service as placeholders, approval of each
change by ID, and MCP servers in their own MicroVM. In return, it supports only macOS on Apple Silicon, and it relies on
msb, which is a 0.8 version.

## Why la boiste

I use Orca, which connects to its remote machines over SSH. *La boiste* keeps this model: the agent runs in a sandbox,
and you connect to it like a remote. The first version used a Docker container. A container shares the kernel of the
Mac, so a kernel flaw reaches your machine. This version uses MicroVMs through msb, so the sandbox has its own kernel.
The price is the platform: Apple Silicon only, for now.

> [!IMPORTANT]
> This project is largely vibe-coded. I worked a lot on it and reviewed a good part of the code, but it does not have
> the test of time of software written by hand. Treat it accordingly: read the [security model](docs/security-model.md)
> and the [verification status](docs/verification.md) before you trust it with anything that matters.

## Status

*La boiste* is pre-1.0. The documentation describes the product as it is, and
[Verification status](docs/verification.md) says which statements are tested and which are not. The known limits are in
[Platforms](docs/platforms.md#known-limits).

## Documentation

All the documentation is in [docs/](docs/README.md), in English, sorted by [Diátaxis](https://diataxis.fr/). Start with
these pages:

- **Tutorial:** [Your first sandbox with Claude Code](docs/getting-started.md)
- **How-to guides:** [Connect an ADE](docs/sandbox/how-to-connect-an-ade.md),
  [allow a domain](docs/sandbox/how-to-allow-a-domain.md),
  [sign commits](docs/sandbox/how-to-sign-commits.md),
  [troubleshoot](docs/cli/troubleshooting.md)
- **Reference:** [CLI commands](docs/cli/commands.md),
  [Boiste library](docs/boiste-library.md),
  [Sandbox](docs/sandbox/reference.md),
  [Network](docs/sandbox/network-reference.md),
  [Secrets](docs/sandbox/secrets.md),
  [Platforms](docs/platforms.md)
- **Explanation:** [Components](docs/architecture.md),
  [Security model](docs/security-model.md),
  [Technical choices](docs/technical-choices.md),
  [Configuration](docs/configuration.md)

The [examples](examples/README.md) are complete `Boistefile.cue` files, from the
[quickstart](examples/quickstart/README.md) to the [full reference](examples/full-reference/README.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the development environment, the tests and the commit conventions, the
[code of conduct](CODE_OF_CONDUCT.md), and [SECURITY.md](SECURITY.md) to report a vulnerability. The code layout is in
[Code layout](docs/code-layout.md).

## License

[MIT](LICENSE).

