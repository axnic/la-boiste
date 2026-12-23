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

_La boiste_ runs an AI coding agent (Claude Code, Codex, Gemini CLI and five others) in a MicroVM: a small virtual
machine with its own kernel, on your computer, the Host. One file, `Boistefile.cue`, describes the sandbox: the agent,
its tools, its volumes and the hosts that it can reach. You connect to the sandbox over SSH, from a terminal or from an
ADE (for example Orca).

## In short

- **What it is.** A command, `la-boiste`, built on msb (microsandbox). Pre-1.0, tested on one Mac with Apple Silicon
  only.
- **What it protects.** The agent does not see your files, your SSH keys or your local network. It reaches only the
  hosts that you list, plus the [channels that stay open](#what-stays-open). A token in `secrets` is a placeholder: the real value stays on the Host.
- **What stays open.** An allowed host, for example GitHub or the Claude API, accepts data for any account. A hostile
  agent can send your code there. See [What stays open](#what-stays-open).
- **Your projects.** The sandbox does not see your folders. Code goes in and out with Git, through a forge (GitHub, GitLab)
  or with no forge. The [tutorial](docs/getting-started.md) goes from the install to your own project.

Sections: [Compatibility](#compatibility) · [Install](#install) · [Quick start](#quick-start) ·
[What it protects](#what-it-protects) · [Update](#update) · [Status](#status) · [Why](#why-la-boiste)

## Compatibility

| la boiste | msb 0.8.5        | Other msb 0.8.x      |
| --------- | ---------------- | -------------------- |
| v0.0.x    | Built and tested | Targeted, not tested |

| Host                        | Status                                                                                       |
| --------------------------- | -------------------------------------------------------------------------------------------- |
| macOS arm64 (Apple Silicon) | Tested                                                                                       |
| Linux arm64, Linux x64      | Designed for, not tested: no MicroVM ran on Linux                                            |
| macOS x64 (Intel), Windows  | Not supported. [Verification status](docs/verification.md#platforms-and-resources) says why. |

msb (microsandbox) makes the virtual machines. La boiste is built with the msb Go SDK 0.8.5. The behavior with msb 0.9 or later
is not known. `la-boiste check` shows the version of `msb`, but it does not compare it. This section owns the msb
version rule.

## Requirements

- msb 0.8.5. On Linux, msb needs KVM.
- `ssh` and `git` in the `PATH`. If `git --version` asks you to install the command line developer tools, accept.
- Memory: the sandbox has 2G and the builder 4G, and the builder stays on after a build. A Mac with 8 GB is not tested:
  close the other applications during the first build, then run `msb stop lb-builder`.
  See [Budget of the Host](docs/sandbox/reference.md#budget-of-the-host).
- About 12 GB of free disk space and an Internet connection for the first build. A corporate HTTP proxy is not
  supported.

## Install

On a Mac with Apple Silicon, in a terminal:

1. Install msb 0.8.5. The script puts `msb` in `~/.local/bin`, but it does not add this folder to the `PATH`:

   ```sh
   curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.5
   ```

2. Add `~/.local/bin` to the `PATH` of `zsh`, the shell of macOS:

   ```sh
   echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile
   export PATH="$HOME/.local/bin:$PATH"
   ```

3. Download the latest release of `la-boiste`, check it (the output ends with `OK`), and install it:

   ```sh
   cd "$(mktemp -d)"
   TAG=$(curl -fsSL -o /dev/null -w '%{url_effective}' https://github.com/axnic/la-boiste/releases/latest | sed 's#.*/##')
   curl -fsSLO https://github.com/axnic/la-boiste/releases/download/$TAG/la-boiste-$TAG-darwin-arm64.tar.gz
   curl -fsSLO https://github.com/axnic/la-boiste/releases/download/$TAG/checksums.txt
   shasum -a 256 --ignore-missing -c checksums.txt
   tar -xzf la-boiste-$TAG-darwin-arm64.tar.gz
   mkdir -p ~/.local/bin && mv la-boiste ~/.local/bin/ && cd
   ```

4. Check that `msb --version`, `la-boiste --version` and `git --version` each print a version.

Linux, cosign, mise and the removal: [How to install la boiste](docs/cli/how-to-install.md).

## Quick start

To work on a project of your Mac, follow the [tutorial](docs/getting-started.md) instead. It also brings the project
into the sandbox.

1. Get [`examples/quickstart/Boistefile.cue`](examples/quickstart/Boistefile.cue) in a new folder:

   ```sh
   mkdir ~/quickstart && cd ~/quickstart
   TAG=$(curl -fsSL -o /dev/null -w '%{url_effective}' https://github.com/axnic/la-boiste/releases/latest | sed 's#.*/##')
   curl -fsSL -o Boistefile.cue https://raw.githubusercontent.com/axnic/la-boiste/$TAG/examples/quickstart/Boistefile.cue
   ```

   It puts Claude Code in a sandbox that reaches only the hosts of Claude and of GitHub:

   ```cue
   package lb

   import (
       "la-boiste.dev/boiste"
       "la-boiste.dev/boiste/agentic"
   )

   name: "quickstart"

   volumes: {
       work:   {kind: "dir"} // your clones
       claude: {kind: "dir"} // sign-in and history of Claude Code
   }

   sandbox: {
       (agentic.claude.#use & {#state: volumes.claude}).out
       mounts: "/home/agent/work": volumes.work
       allowOutbound: agentic.claude.outbounds & {"github.com:443": true, "api.github.com:443": true}
       image: build: allowOutbound: boiste.mise.base & boiste.mise.npm
   }
   ```

2. Check the file and the Host. It starts nothing:

   ```console
   $ la-boiste check
   Checking quickstart  Boistefile.cue

     ✓ Configuration  parsed, valid against the schema
     ✓ Volumes        2 declared, 2 mounted
     ✓ Network        5 rules, none opens the local network
     ✓ Secrets        none
     ✓ Commands       none
     ✓ Image          sandbox: managed (claude)
     ✓ MCP servers    none
     – Host keys      no "auto" host key
     ✓ Host           msb 0.8.5, ssh, git

   Result: 8 passed, 1 skipped. quickstart is ready: la-boiste start
   ```

3. Run `la-boiste plan`. It shows what `start` will do and ends with
   `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`
4. Run `la-boiste start`, read the changes, and answer `y`. The first build takes some minutes.
5. Run `la-boiste ssh`, then `claude`. Open the URL that `claude` shows in the browser of the Host, and paste the code
   back.
6. Run `exit`, then `la-boiste stop`.

## What it protects

The agent runs commands that nobody reads first. A file, a web page or a dependency can give it hostile instructions.
_La boiste_ does not make the agent safe. It limits what it can reach:

- **Your files.** The MicroVM has its own kernel. It sees only its volumes and the Host files that you mount.
- **The network.** Deny by default. msb filters it outside the MicroVM, so root in the sandbox cannot change the filter.
  The sandbox has no route to the Host, and no private address unless a rule opens it (such a rule is not verified).
- **Tokens and keys.** A token in `secrets` enters as a placeholder. SSH keys and registry logins stay on the Host.
- **The configuration.** `start` shows each command, build and network change, and asks you to approve them.

### What stays open

The eight main limits. The full list is in [About the security model](docs/security-model.md#known-limits).

- **Allowed hosts are trusted.** GitHub, npm and the Claude hosts accept data for any account. Add only the hosts the
  agent needs. See
  [Hosts that any third party can use](docs/security-model.md#hosts-of-the-helpers-that-any-third-party-can-use).
- **The agent can read the sign-in token of its CLI** and send it to an allowed host. See
  [Sign-in of an agent CLI](docs/sandbox/secrets.md#sign-in-of-an-agent-cli).
- **A secret is usable while the sandbox runs**, with the declared host. Give each token the fewest rights. See
  [Secrets reference](docs/sandbox/secrets.md#limits).
- **A domain rule on a port other than 443, or on UDP, turns the strict mode of the filter off.** Use an IP or CIDR rule to keep it on. See [Strict mode](docs/sandbox/network-reference.md#strict-mode).
- **`allowOutbound` is not the only path out.** See
  [Channels that are not in `allowOutbound`](docs/security-model.md#channels-that-are-not-in-allowoutbound).
- **A volume is a folder of the Host.** The agent can write files there that run code on the Host, for example
  `.git/hooks`. Do not open this folder (`~/.microsandbox/volumes/<name>_<volume>/`) with `git`, an editor or Finder.
  See [Volumes and Host files](docs/security-model.md#volumes-and-host-files).
- **The Daemon is code of la boiste on the Host** that the sandbox reaches over vsock. A defect in it would run with your
  rights. See [Known limits](docs/security-model.md#known-limits).
- **Two environments at the same time**: tested for files and networks only. See
  [Known limits](docs/security-model.md#known-limits).

## Update

- **The CLI.** Install the new release as in [Install](#install), then follow
  [Apply a change after an update of the CLI](docs/cli/how-to-change-an-environment.md#apply-a-change-after-an-update-of-the-cli).
- **msb.** Stay in the versions of [Compatibility](#compatibility). `msb update` can go out of them.
- **The image.** The agent CLIs are not pinned. `la-boiste rebuild` builds the image again.
- **Upgrade to 0.1.0 (breaking change).** The lists of the file are sets now: `["a"]` becomes `{"a": true}`. `check`
  refuses the old form. See [Upgrade to 0.1.0](docs/configuration.md#upgrade-to-010).
- **Security fixes.** See [SECURITY.md](SECURITY.md#how-fixes-are-announced).

## Status

_La boiste_ is pre-1.0: the configuration and the CLI can change between versions. It is largely vibe-coded: I
reviewed a good part of the code, but not all of it.

Each MicroVM run used one Mac with msb 0.8.5. Verified: the ways around the network filter fail, no route to the Host,
the secret placeholders, a clone and a push to GitHub over HTTPS, the sign-in and a session of Claude Code. Not
verified: that the sign-in stays after a new `ssh`, its API key mode (a key in `secrets`), Linux, an ADE
other than Orca. Details: [Verification status](docs/verification.md).

La boiste is for one person, on their own Host. You can share a `Boistefile.cue`, but each person approves their own
copy.

## Why la boiste

I use Orca, which connects to remote machines over SSH. _La boiste_ keeps this model. Also, I found no tool that
manages the tools of an agent (MCP servers, proxies) as code.

Other tools also isolate an agent. La boiste puts four points together: a kernel of its own, a filter outside the sandbox that root in it cannot change, secrets as
placeholders, and one configuration file that `plan` shows before `start`. The reasons are in
[About the technical choices](docs/technical-choices.md).

## Documentation

All the documentation is in [docs/](docs/README.md). Start with
[Your first sandbox with Claude Code](docs/getting-started.md),
[How to troubleshoot la boiste](docs/cli/troubleshooting.md) and the [examples](examples/README.md). What the agent can
reach with your file:
[How to describe the access of an environment](docs/sandbox/how-to-describe-the-access-of-an-environment.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE).
