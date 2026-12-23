<!-- markdownlint-disable MD033 MD041 -->

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo.full.dark.png">
  <img src="docs/assets/logo.full.png" alt="la boiste" width="260">
</picture>
</p>

<p align="center"><strong>Run Claude Code and other AI coding agents in an isolated virtual machine on your Host.</strong></p>

<p align="center">
<a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/axnic/la-boiste"></a>
<a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/github/license/axnic/la-boiste"></a>
<a href="https://github.com/axnic/la-boiste/actions/workflows/merge_group%2Cpull_request%2Cpush.qa.yaml"><img alt="CI: Quality Assurance" src="https://img.shields.io/github/actions/workflow/status/axnic/la-boiste/merge_group%2Cpull_request%2Cpush.qa.yaml?label=CI"></a>
<a href="https://github.com/axnic/la-boiste/releases"><img alt="Release" src="https://img.shields.io/github/v/release/axnic/la-boiste?include_prereleases"></a>
<a href="docs/README.md"><img alt="Docs" src="https://img.shields.io/badge/docs-docs%2F-blue"></a>
</p>

<p align="center">
<a href="#install">Install</a> ·
<a href="#quick-start">Quick start</a> ·
<a href="#compatibility">Compatibility</a> ·
<a href="#what-it-protects">What it protects</a> ·
<a href="#how-it-works">How it works</a> ·
<a href="#features">Features</a> ·
<a href="#why-la-boiste">Why</a> ·
<a href="docs/README.md">Docs</a> ·
<a href="#contributing">Contributing</a>
</p>

_La boiste_ runs an AI coding agent (Claude Code, Codex, Gemini CLI and five others) in a MicroVM, a small virtual
machine with its own kernel, on your UNIX machine (macOS or Linux), the Host. You describe the sandbox in one file,
`Boistefile.cue`. You connect to it over SSH, from your terminal or from an ADE (an application that drives AI agents
on a remote machine, for example Orca). The agent works in the sandbox. The tokens that you declare as secrets, your
registry credentials and your SSH private keys stay on the Host.

- **A kernel boundary.** Each sandbox is a MicroVM with its own kernel, not a container. Its network is deny by
  default: it reaches only the rules that you list. IPv6 is not verified. If the image has a container engine, the
  registry proxy is a second channel out, for registry API paths only.
- **Secrets stay on the Host.** An API token in `secrets` enters the sandbox as a placeholder. msb adds the real value
  to the HTTP headers outside the sandbox, and only for the hosts that you name. The sign-in of the agent CLI is not
  protected in this way: see [What stays open](#what-stays-open).
- **One file, reviewed before it runs.** The configuration is CUE, checked by a schema. `start` shows what changes and
  asks you to approve each command and build.

Here is a minimal `Boistefile.cue`, the same as [`examples/quickstart`](examples/quickstart/Boistefile.cue). It puts
Claude Code in a sandbox. The sandbox reaches only the hosts of Claude and of GitHub. The build of the image reaches
only the hosts that a Claude Code image needs.

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "quickstart"

volumes: {
	work:   {kind: "dir"} // your clones
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.github.outbounds])
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
```

> [!WARNING]
> GitHub and the Claude hosts accept data for any account. An agent that follows hostile instructions can send your
> code to an account of an attacker on these hosts. Add only the hosts that the agent needs. See
> [Hosts that any third party can use](docs/security-model.md#hosts-of-the-helpers-that-any-third-party-can-use).

```console
$ la-boiste check
Checking quickstart  Boistefile.cue

  ✓ Configuration  parsed, valid against the schema
  ✓ Volumes        2 declared, 2 mounted
  ✓ Network        6 rules, none opens the local network
  ✓ Secrets        none
  ✓ Commands       none
  ✓ Image          sandbox: managed (claude)
  ✓ MCP servers    none
  – Host keys      no "auto" host key
  ✓ Host           msb 0.8.5, ssh, git

Result: 8 passed, 1 skipped. quickstart is ready: la-boiste start
```

`check` marks the IP and CIDR rules that open the local network. It cannot know if a domain resolves to a private
address. `la-boiste plan` shows what `la-boiste start` will change, and `start` asks you to approve it. The full `plan`
output is in the [quick start](#quick-start).

> [!NOTE]
> The project is pre-1.0. The configuration, the CLI and the files on disk can still change between versions. See
> [Status](#status).

## Compatibility

| la boiste | msb 0.8.5        | Other msb 0.8.x      |
| --------- | ---------------- | -------------------- |
| v0.0.x    | Built and tested | Targeted, not tested |

| la boiste | macOS arm64 | macOS x64        | Linux arm64  | Linux x64    | Windows arm64    | Windows x64      |
| --------- | ----------- | ---------------- | ------------ | ------------ | ---------------- | ---------------- |
| v0.0.x    | ✅[^tested] | ❌[^unsupported] | ~[^designed] | ~[^designed] | ❌[^unsupported] | ❌[^unsupported] |

[^tested]: Tested. The VM tests, the end-to-end tests and the manual runs were done on this Host.

[^designed]: Designed for, not tested. The release has an archive, but no MicroVM ran on this Host.

[^unsupported]: Not supported. It does not work on this Host. [Verification status](docs/verification.md#platforms-and-resources) gives the reasons.

msb (microsandbox) is the program that makes the virtual machines. La boiste is built on it, with the msb Go SDK 0.8.5.
It is tested with msb 0.8.5. The aim is compatibility with all the msb 0.8.x versions, but only 0.8.5 is tested. The
behavior with msb 0.9 or later is not known. `la-boiste check` shows the version of `msb` on the Host, but it does not
compare it: each version passes the check. This section owns the msb version rule.

"Tested" means the unit tests in CI, and the VM tests, the end-to-end tests and the manual runs on one Mac.
[Verification status](docs/verification.md#how-la-boiste-is-tested) gives each kind of test and its Host.

## Your projects go through Git

The sandbox does not see the folders of your Host (your Mac). A project goes in and out through a Git repository on a
forge, for example GitHub or GitLab: the agent clones the repository in the sandbox, and pushes a branch to the forge.

For a project that is only on your Host, first create a private repository on the forge and push the folder to it.
[GitHub Desktop](https://desktop.github.com) can do this for you. The steps are in
[How to work on one of your projects](docs/sandbox/how-to-work-on-a-project.md).

## Install

> [!WARNING]
> La boiste is designed for UNIX Hosts (macOS and Linux), but it is tested on macOS with Apple Silicon only. It has
> not been tested on Linux. An Intel Mac is not supported. See [Compatibility](#compatibility).

### Requirements

- msb (microsandbox) 0.8.x, the program that makes the virtual machines. See [Compatibility](#compatibility). On
  Linux, msb needs KVM.
- An SSH client (`ssh`) in the `PATH`.
- About 12 GB of free disk space for the first build. The memory and disk budget of one environment is in
  [Budget of the Host](docs/sandbox/reference.md#budget-of-the-host).
- An Internet connection for the first build. A firewall or a proxy between the Host and the Internet must let the
  builder MicroVM reach the build domains. The domains are in [Build hosts](docs/boiste-library.md#build-hosts-mise).
- To verify a release archive: [cosign](https://docs.sigstore.dev) and the [GitHub CLI](https://cli.github.com)
  (`gh`).

### Procedure

1. Install msb 0.8.5 with the install script of msb. The script installs msb in `~/.microsandbox` and puts a link to
   `msb` in `~/.local/bin`. With no `--version`, it installs the latest stable release.

   ```sh
   curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.5
   ```

   Homebrew (`brew install superradcompany/tap/microsandbox`) installs the latest release of msb, which can be a
   version that is not tested. The other ways are in the [msb repository](https://github.com/superradcompany/microsandbox).
   Check the version:

   ```sh
   msb --version
   ```

2. Install `la-boiste`. Use one of these two ways:

   - **Release archive.** Each release has three archives: `la-boiste-<tag>-darwin-arm64.tar.gz`,
     `la-boiste-<tag>-linux-arm64.tar.gz` and `la-boiste-<tag>-linux-amd64.tar.gz`. A Linux archive needs glibc 2.28
     or later. Download the archive and `checksums.txt` from the
     [releases page](https://github.com/axnic/la-boiste/releases), and verify the archive as
     [SECURITY.md](SECURITY.md#verify-a-release) describes. Then extract it, and copy the `la-boiste` binary to a
     folder of your `PATH`, for example `~/.local/bin`:

     ```sh
     tar -xzf la-boiste-<tag>-darwin-arm64.tar.gz
     mkdir -p ~/.local/bin && mv la-boiste ~/.local/bin/
     ```

     On macOS, the binary is signed ad hoc and it is not notarized by Apple. A web browser marks a downloaded file
     with the quarantine attribute, and macOS can then refuse to open `la-boiste`. To remove the attribute, run
     `xattr -d com.apple.quarantine ~/.local/bin/la-boiste`. A file that `gh release download` or `curl` downloads
     does not get this attribute.

   - **mise.** This uses the same release archives, and it does not use a web browser.

     ```sh
     mise use -g github:axnic/la-boiste@latest
     ```

   To contribute, build from source: see [CONTRIBUTING.md](CONTRIBUTING.md#development-environment).

3. Check the result:

   ```sh
   la-boiste --version
   ```

   If the shell says `la-boiste: command not found`, see
   [How to troubleshoot la boiste](docs/cli/troubleshooting.md#the-shell-says-la-boiste-command-not-found).

## Quick start

This is the short path. The tutorial [Your first sandbox with Claude Code](docs/getting-started.md) goes slower and
says what to look for at each step.

In these steps, the Host is your computer, for example your Mac.

1. Make a folder for the environment, and get the file
   [`examples/quickstart/Boistefile.cue`](examples/quickstart/Boistefile.cue) in it:

   ```sh
   mkdir ~/quickstart && cd ~/quickstart
   curl -fsSL -o Boistefile.cue https://raw.githubusercontent.com/axnic/la-boiste/v0.0.2/examples/quickstart/Boistefile.cue
   ```

   You can also copy the file above with an editor. With TextEdit, select **Format > Make Plain Text** first, and make
   sure that the name is `Boistefile.cue`, not `Boistefile.cue.txt`.

   The image of this file holds Claude Code, with the Node.js and npm that Claude Code needs, and `git`. To run
   `npm install` in the sandbox, add `boiste.mise.npm` (`registry.npmjs.org:443`) to `allowOutbound`. For other tools,
   add them in `image: from: mise: tools` and add `boiste.mise.tools` to the build list. See
   [Build hosts](docs/boiste-library.md#build-hosts-mise).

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

   `plan` shows what `start` will do, as the blocks below. Read the network rules here: `allow_outbound` is the list of
   the places where the agent can send data. `build_allow_outbound` is the list of the build.

   <details>
   <summary>Output of <code>la-boiste plan</code></summary>

   ```text
   la-boiste will make these changes to quickstart:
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
         + image                = {
             + source  = "managed"
             + harness = [
                 + "claude",
               ]
             + shell   = "zsh"
             + hash    = "9aab8b856538"   # to build
           }
         + env                  = {
             + "CLAUDE_CONFIG_DIR" = literal
           }
         + mounts               = {
             + "/home/agent/.claude" = volume.claude   # writable
             + "/home/agent/work"    = volume.work   # writable
           }
         + allow_outbound       = [
             + "api.anthropic.com:443",
             + "claude.ai:443",
             + "platform.claude.com:443",
             + "api.github.com:443",
             + "github.com:22",
             + "github.com:443",
           ]
         + build_allow_outbound = [
             + "apk.cgr.dev:443",
             + "cgr.dev:443",
             + "9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com:443",
             + "github.com:443",
             + "release-assets.githubusercontent.com:443",
             + "registry.npmjs.org:443",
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
   `Validate N change(s) and 1 build(s)? [y/N]`. This question asks if you approve the changes of the plan above and
   the build of the image. Answer `y`. It then starts the Daemon, and the Daemon starts the sandbox. To run `start` in
   a script, see [Validation of changes](docs/cli/commands.md#validation-of-changes).

5. Open a shell in the sandbox.

   ```sh
   la-boiste ssh
   ```

   You are the user `agent`. Run `claude`, open the URL that it shows in the browser of the Host, and paste the code
   back. The sign-in stays in the volume `claude`, also after a rebuild. Your files on the Host are not in the
   sandbox: to bring a project in and to get the work out, see
   [How to work on one of your projects](docs/sandbox/how-to-work-on-a-project.md). To use an ADE instead of a shell,
   see [How to connect an ADE to a sandbox](docs/sandbox/how-to-connect-an-ade.md).

6. Stop the environment.

   ```sh
   la-boiste stop
   ```

   The next `start` does not build the image again. `la-boiste remove` deletes the sandbox, its images and its state.

## Update

- **The CLI.** Download the new release archive and verify it, or run
  `mise use -g github:axnic/la-boiste@latest` again. Then follow
  [Apply a change after an update of the CLI](docs/cli/how-to-change-an-environment.md#apply-a-change-after-an-update-of-the-cli).
- **msb.** Stay in the versions that [Compatibility](#compatibility) gives. `msb update` installs the latest release
  of msb, which can be out of them.
- **The image.** The agent CLIs and the base image are not pinned (see
  [Sandbox reference](docs/sandbox/reference.md#image)). Run `la-boiste rebuild` to build the image again.
- **Security fixes.** A fix comes in a new release. [SECURITY.md](SECURITY.md#how-fixes-are-announced) says how a fix
  is announced. Watch the releases of this repository on GitHub.

## What it protects

The agent is a program that runs commands nobody reads before they run. A file, a web page or a dependency can give it
hostile instructions. _La boiste_ does not make the agent safe. It limits what the agent can reach.

In short: the sandbox does not see your files, only its volumes and the Host files that you mount in it. It cannot
reach the services of your Host or of your local network, unless a rule opens a private address. It reaches only the
rules that you list, plus the registry proxy if the image has a container engine. La boiste does not protect what you
put in the sandbox, and it does not check what the agent sends to an allowed host.

| Risk                                              | What la boiste does                                                                                                                                |
| ------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| Reaching your files                               | The sandbox runs in a MicroVM with its own kernel. It sees only the volumes and the files you declare.                                             |
| Sending data to any server                        | The network is deny by default. msb filters it outside the sandbox, so root in the sandbox cannot change the filter.                               |
| Reaching services on your machine or your network | The sandbox has no network route to the Host. It has one vsock channel to the Daemon, which relays only the services it chooses.                   |
| Stealing a token                                  | A secret in `secrets` enters as a placeholder. msb adds the real value to the HTTP headers of requests to the hosts in `sendTo` only.              |
| Stealing a registry credential                    | The registry proxy holds it on the Host. The sandbox gets a token of the proxy.                                                                    |
| Stealing an SSH private key                       | The SSH agent filter signs with the declared key only. The private key never enters.                                                               |
| Running a hostile configuration                   | `start` shows each command, build and network change, and asks you to approve them. The Daemon reads a frozen copy of the file that `start` saved. |
| MCP servers that spy on each other                | Each MCP server runs in its own MicroVM. The sandbox never reaches it over the network. A secret reaches it as a placeholder too.                  |

### What stays open

These items apply to the quickstart:

- **Declared domains are trusted.** The filter does not read the content of requests to a domain you declare. Many
  hosts that helpers declare (a forge, a model API) let any other person keep data with an account of their own.
  [The table of these hosts](docs/security-model.md#hosts-of-the-helpers-that-any-third-party-can-use) classifies them.
- **The sign-in of the agent CLI is in the sandbox.** Claude Code and the other agent CLIs keep their sign-in token in
  the files of their volume. The agent can read it and send it to an allowed host. See
  [Sign-in of an agent CLI](docs/sandbox/secrets.md#sign-in-of-an-agent-cli).
- **No audit log.** There is no record of the network requests, allowed or denied. The Daemon log has one line for
  each signature request of the SSH agent filter.
- **A volume is a folder of the Host.** A `dir` volume is a folder that msb keeps on the Host. The agent can write
  any file in it, for example `.git/hooks`, `.git/config`, `.envrc`, `.vscode/tasks.json` or a mise task. Do not run
  `git`, an editor or a tool of the Host in this folder: these files can run code on the Host. See
  [About the security model](docs/security-model.md#volumes-and-host-files).
- **msb decrypts the HTTPS of the sandbox** to check the domain. A client that pins a certificate can fail.
- **Local access.** msb binds the SSH port of each sandbox on `127.0.0.1`. Each local process can try it, but msb
  accepts only its registered keys. The port of each HTTP MCP server is also on
  `127.0.0.1` of the Host, with no authentication: each local process can call the server.
- **Git over SSH is not verified.** The egress filter works on HTTP and TLS. A clone or a push over SSH can fail.
- **The build list has two more hosts.** The builder adds the Alpine mirrors `cdn.alpinelinux.org` and
  `dl-cdn.alpinelinux.org`, on all ports, to each closed build list. `la-boiste plan` does not show them.

These items apply only if you use the feature in the title:

- **A secret is usable while the environment runs.** An attacker in the sandbox can send a request with the token to
  the declared host. If that host sends the header back, the sandbox reads the real value. The attacker can also ask
  the SSH agent filter to sign any data with the declared key, for example to log in to a forge over SSH where this key
  is registered. A placeholder works in HTTP headers only, so `git` over SSH cannot use one. On a refused secret, la
  boiste keeps the default of msb: the sandbox gets a connection reset. This is not guaranteed. The behavior over
  HTTP/2 is not known: see
  [Secrets reference](docs/sandbox/secrets.md#limits).
- **The build is open by default.** With no `build.allowOutbound`, the build of an image reaches the whole public
  Internet. It is not known if it can reach the Host or the local network. Set the list, as in the example above.
- **Values in `env` and mounted Host files are readable** in their MicroVM. With `rw`, a mount can change the file on
  the Host.
- **Root in the sandbox, if Docker is installed.** Through the group `docker`, the agent can become root in the
  sandbox. Root can read and change all the files of the sandbox, for example the token of the registry proxy. Root
  does not get more access to the Host: the MicroVM is the boundary, not the user rights.
- **The registry proxy is open to every public registry by default.** This is a product choice. It is a second channel
  out, which accepts only registry API paths. Each process that can use the container engine can push to the declared
  repositories.
- **The MCP aggregator has no authentication on its URL**, and it does not judge what a server returns. A hostile
  server can put instructions in a tool description or a result. The aggregator runs in the Daemon, which also holds
  the registry credentials.

The decisions, the limits and what is out of scope are in [About the security model](docs/security-model.md). The
verification status of each statement is in [Verification status](docs/verification.md).

## How it works

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/how-it-works.dark.svg">
  <img src="docs/assets/how-it-works.svg" alt="You and an ADE reach the CLI. The CLI starts the Daemon, which holds the registry proxy, the MCP aggregator and the SSH agent filter, and opens an SSH stream to the sandbox through msb. The sandbox reaches the Internet only through msb." width="760">
</picture>
</p>

- The **CLI** reads `Boistefile.cue`, builds the images (BuildKit in a builder MicroVM) and starts the Daemon.
- The **Daemon** runs only while the environment runs. It starts the sandbox through msb and carries the one vsock
  channel between the Host and the sandbox. It is not a system service.
- The **sandbox** is a MicroVM with the agent, its tools and, if you want, a container engine. Its network goes through
  msb, which filters it outside.
- The **registry proxy** and the **MCP aggregator** run in the Daemon. The aggregator shows all your MCP servers on one
  URL in the sandbox.
- The **ADE** connects over SSH. The `ssh_config` that the CLI writes in the state directory has a `ProxyCommand` that
  calls the CLI. The CLI opens an SSH stream to the sandbox through msb. The CLI does not edit `~/.ssh`.

More in [About the components and how they communicate](docs/architecture.md), with the reasons for each choice in
[About the technical choices](docs/technical-choices.md).

## Features

| Feature                 | What it does                                                                                                                       |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| Custom images           | Besides the managed image (Wolfi and mise), build your own Dockerfile or use an existing image.                                    |
| Closed network          | Deny by default, with domain rules and an optional port. IP, CIDR, UDP and SSH rules are not verified. The build has its own list. |
| Secret placeholders     | `secrets` and `sendTo`: the real value is added outside the sandbox.                                                               |
| Approval by ID          | `start`, `build` and `rebuild` ask before they run a command or build. Scripts pass `--allow-<id>`.                                |
| `check`, `plan`, `lock` | Check the file and the Host, preview the changes, and record the SSH host keys of forges (`"auto"`) in `Boistefile.lock`.          |
| Volumes                 | Only declared volumes survive a rebuild. `la-boiste volume` lists and removes them.                                                |
| MCP Toolsets            | Each MCP server in its own MicroVM, behind one aggregator that carries all MCP features.                                           |
| Registry proxy          | The container engine pulls images through the Host, which adds the credentials.                                                    |
| Helper library          | `la-boiste.dev/boiste`: hosts of forges and harnesses, and `#use` functions. See below.                                            |

### The helper library

The CLI embeds a CUE package, `la-boiste.dev/boiste`. It has one field for each product, a Git forge or an agent CLI.
The package is plain CUE: it makes no network access and reads nothing on the Host.

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

volumes: claude: {kind: "dir"}
sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out // installs Claude Code, keeps its state
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.github.outbounds])
}
```

`boiste.<harness>.#use` installs the agent CLI in the managed image and keeps its sign-in and history in a volume. For
an image that is your own (a Dockerfile or a reference), pass `#install: false`. `boiste.<forge>.outbounds` lists the
hosts of a forge, and `knownHosts` its SSH host keys. A helper opens network access, so read `la-boiste plan` to see the
final rules. The full list is in the [Reference of the boiste library](docs/boiste-library.md).

## Why la boiste

I use Orca, which connects to its remote machines over SSH. _La boiste_ keeps this model: the agent runs in a sandbox,
and you connect to it like a remote. The first version used a Docker container. A container shares the kernel of the
Host, so a kernel flaw reaches your machine. This version uses MicroVMs through msb, so the sandbox has its own kernel.
msb runs on macOS with Apple Silicon and on Linux with KVM. La boiste is tested on the first only.

The other reason is that I found no tool that manages the tools of an agent (MCP servers, proxies, and so on) as code.

> [!IMPORTANT]
> This project is largely vibe-coded. I worked a lot on it and reviewed a good part of the code, but it does not have
> the test of time of software written by hand. Treat it accordingly: read the [security model](docs/security-model.md)
> and the [verification status](docs/verification.md) before you trust it with anything that matters.

## Status

_La boiste_ is pre-1.0 and largely vibe-coded (see the note above). It is tested on one macOS Host with Apple Silicon.
It is not tested on Linux. The documentation describes the product as it is, and
[Verification status](docs/verification.md) says which statements are tested and which are not. The platforms are in
[Compatibility](#compatibility), and the known limits in
[About the security model](docs/security-model.md#known-limits). A clone and a push to GitHub over HTTPS worked in a
manual run (see [Verification status](docs/verification.md#network)). Two main uses are not verified yet: the end of the
sign-in and a real session of Claude Code (see [Verification status](docs/verification.md#agents-and-mcp)), and a clone
and a push over SSH.

La boiste is for one person, on their own Host. It is not designed for several people who work in one environment. It
has no team deployment and no central policy. You can commit a `Boistefile.cue` in a repository and share it, and
review the output of `la-boiste plan` in a pull request. But each person starts and approves their own copy on their
own Host. A corporate HTTP proxy is not supported: msb and the registry proxy connect directly. An ADE other than Orca,
for example VS Code or JetBrains, is not verified.

## Alternatives

Two projects do a similar job. They do not aim at the same need. The facts below come from their repositories on
2026-12-22.

|                 | **la boiste**                                                                   | [coop](https://github.com/trailofbits/coop)                                                   | [paddock](https://github.com/vakovalskii/paddock)                |
| --------------- | ------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| Licence         | MIT                                                                             | Apache-2.0                                                                                    | MIT                                                              |
| Isolation       | MicroVM (msb), network closed by default                                        | One VM for each project (Lima on macOS, Firecracker on Linux)                                 | One container for each user, `cap_drop: ALL`, no direct Internet |
| Where it runs   | Your UNIX machine (macOS or Linux). Tested on macOS with Apple Silicon only.    | Your machine (macOS or Linux)                                                                 | A server, used from a browser                                    |
| How you connect | SSH from any client, `la-boiste ssh`                                            | `coop claude`, `coop codex`, `coop grok`                                                      | Web UI with password and 2FA                                     |
| Credentials     | Placeholders for secrets, registry proxy, SSH agent filter                      | Optional proxy that keeps Anthropic and OpenAI keys on the host. Otherwise, direct forwarding | One harness token for each user, egress through a proxy chain    |
| Several people  | No                                                                              | Several VMs, one for each project                                                             | Yes                                                              |
| Agents          | Claude Code, Codex, Gemini CLI, Copilot CLI, Qwen Code, OpenCode, goose, auggie | Claude Code, Codex, Grok Build                                                                | Codex today, others announced                                    |
| MCP servers     | One MicroVM each, one aggregator                                                | Not documented in its README                                                                  | Tools built in (a CLI and a skill)                               |

What they do better:

- **coop** supports Linux with Firecracker, and its VMs are disposable. Its credential proxy is optional and covers the
  Anthropic and OpenAI keys.
- **paddock** serves several people from one server, with a browser UI, 2FA and a proxy chain for networks where AI
  APIs are blocked.

_La boiste_ adds a closed network with a domain list, secrets of any HTTP service as placeholders, approval of each
change by ID, and MCP servers in their own MicroVM. In return, it is tested only on macOS with Apple Silicon, and it
relies on msb, which is a 0.8 version.

## Documentation

All the documentation is in [docs/](docs/README.md), in English, sorted by [Diátaxis](https://diataxis.fr/). Start with
these pages:

- **Tutorial:** [Your first sandbox with Claude Code](docs/getting-started.md)
- **How-to guides:** [Work on one of your projects](docs/sandbox/how-to-work-on-a-project.md),
  [connect an ADE](docs/sandbox/how-to-connect-an-ade.md),
  [allow a domain](docs/sandbox/how-to-allow-a-domain.md),
  [sign commits](docs/sandbox/how-to-sign-commits.md),
  [troubleshoot](docs/cli/troubleshooting.md)
- **Reference:** [CLI commands](docs/cli/commands.md),
  [Boiste library](docs/boiste-library.md),
  [Sandbox](docs/sandbox/reference.md),
  [Network](docs/sandbox/network-reference.md),
  [Secrets](docs/sandbox/secrets.md)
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
