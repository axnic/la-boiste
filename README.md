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
  <a href="#compatibility">Compatibility</a> · <a href="#install">Install</a> · <a href="#quick-start">Quick start</a> ·
  <a href="#what-it-protects">What it protects</a> · <a href="#update">Update</a> · <a href="#status">Status</a> · <a href="#why-la-boiste">Why</a>
</p>

_La boiste_ runs an AI coding agent (Claude Code, Codex, Gemini CLI and five others) in a MicroVM: a small virtual
machine with its own kernel, on your computer, the Host. One file, `Boistefile.cue`, describes the sandbox: the agent,
its tools, its volumes and the hosts that it can reach. You connect to the sandbox over SSH, from a terminal or from an
ADE (for example Orca).

## In short

- **What it is.** A command, `la-boiste`, built on msb (microsandbox). Pre-1.0, tested on one Mac with Apple Silicon
  only.
- **What it protects.** The agent does not see your files, your SSH keys or your local network. It reaches only the
  hosts that you list, plus [some other ways out](#what-stays-open). A token in `secrets` enters as a placeholder.
- **What stays open.** An allowed host, for example GitHub or the Claude API, accepts data for any account. A hostile
  agent can send your code there.
- **Your projects.** The sandbox does not see your folders. Code goes in and out with Git, through a forge (GitHub, GitLab)
  or with no forge. The [tutorial](docs/getting-started.md) goes from the install to your project.

## Compatibility

| la boiste      | msb 0.8.5        | Other msb 0.8.x     |
| -------------- | ---------------- | ------------------- |
| Latest release | Built and tested | Targeted, not known |

| Host                        | Status                                                                                       |
| --------------------------- | -------------------------------------------------------------------------------------------- |
| macOS arm64 (Apple Silicon) | Tested                                                                                       |
| Linux arm64, Linux x64      | Not known: no MicroVM ran on Linux                                                           |
| macOS x64 (Intel), Windows  | Not supported. [Verification status](docs/verification.md#platforms-and-resources) says why. |

msb (microsandbox) makes the virtual machines. La boiste uses the msb Go SDK 0.8.5. The behavior with msb 0.9 or later
is not known.

## Requirements

- msb 0.8.5. On Linux, msb needs KVM.
- `ssh` and `git` in the `PATH`.
- Memory: 2G for the sandbox and 4G for the builder. A Mac with 8 GB is not known to work. See
  [Budget of the Host](docs/sandbox/reference.md#budget-of-the-host).
- About 12 GB of free disk space and an Internet connection for the first build.
- A corporate HTTP proxy is not supported.

## Install

On a Mac with Apple Silicon:

1. Install msb 0.8.5. The script puts `msb` in `~/.local/bin`, but it does not add this folder to the `PATH`:

   ```sh
   curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.5
   ```

   You can [verify the script first](docs/cli/how-to-install.md#verify-the-msb-install-script).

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

4. Check that `msb --version`, `la-boiste --version` and `git --version` each print a version: msb 0.8.5, la boiste prints the version of the latest release.

Linux, cosign, mise and the removal: [How to install la boiste](docs/cli/how-to-install.md).

## Quick start

To work on a project of your Mac, follow the [tutorial](docs/getting-started.md) instead.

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
       "la-boiste.dev/boiste/mise/agentic"
       "la-boiste.dev/boiste/mise"
       "la-boiste.dev/boiste/mise/scm"
   )

   name: "quickstart"

   volumes: {
       work:   {kind: "dir"} // your clones
       claude: {kind: "dir"} // sign-in and history of Claude Code
   }

   sandbox: mise.#Sandbox &
       (agentic.claude & {#state: volumes.claude}).#use &
       scm.github.#use &
   {
       mounts: "/home/agent/work": volumes.work
   }
   ```

2. Run `la-boiste check`. It checks the file and the Host, and starts nothing. The output is in
   [`check`](docs/cli/commands.md#check).
3. Run `la-boiste plan`. It shows what `start` will do
4. Run `la-boiste start`, read the changes, and answer `y`. The first build takes some minutes. If you add `secrets`, see
   [Keychain item of msb](docs/sandbox/secrets.md#keychain-item-of-msb).
5. Run `la-boiste ssh`, then `claude`. Open the URL that `claude` shows in the browser of the Host, and paste the code
   back.
6. Run `exit`, then `la-boiste stop`.

## What it protects

The agent runs commands that nobody reads first. A file, a web page or a dependency can give it hostile instructions.
_La boiste_ does not make the agent safe. It limits what it can reach:

- **Your files.** The MicroVM has its own kernel. It sees only its volumes and the Host files that you mount.
  msb and the hypervisor are trusted, and no test tries an escape (see
  [The MicroVM boundary](docs/security-model.md#the-microvm-boundary)).
- **The network.** Deny by default. msb filters it outside the MicroVM, so root in the sandbox cannot change the filter.
  The sandbox cannot reach the Host. It cannot reach your local network, unless you write a rule for an address. How
  such a rule behaves is not known. Both results come from one test with a prototype, not with la boiste
  ([Verification](docs/verification.md#network)).
- **Tokens and keys.** A token in `secrets` enters as a placeholder. SSH keys and registry logins stay on the Host.
- **The configuration.** `start` shows each command, build and network change, and asks you to approve them.

### What stays open

The main limits follow. [Known limits](docs/security-model.md#known-limits) lists all.

- **Allowed hosts are trusted.** GitHub, npm and the Claude hosts accept data for any account. Add only the hosts the
  agent needs. See
  [Hosts that any third party can use](docs/security-model.md#hosts-of-the-helpers-that-any-third-party-can-use).
- **The agent can read the sign-in token of its CLI.** See
  [Sign-in of an agent CLI](docs/sandbox/secrets.md#sign-in-of-an-agent-cli).
- **A secret is usable while the sandbox runs**, with the declared host. Give each token the fewest rights. A
  host that sends the header back gives the real value to the sandbox. See
  [Secrets reference](docs/sandbox/secrets.md#limits).
- **Some rules turn the strict mode of the filter off.** See [Strict mode](docs/sandbox/network-reference.md#strict-mode).
- **`allowOutbound` is not the only path out**. See
  [Channels that are not in `allowOutbound`](docs/security-model.md#channels-that-are-not-in-allowoutbound).
- **A volume is a folder of the Host.** The agent can write files there that run code on the Host. Do not open the folder of a volume with `git`, an editor or Finder. See
  [Volumes and Host files](docs/security-model.md#volumes-and-host-files) and
  [How to work on a repository that you do not trust](docs/sandbox/how-to-work-on-an-untrusted-repository.md).
- **The Daemon**, on the Host, gets requests from the sandbox, and **two environments at once** are tested for files and
  networks only. See [Known limits](docs/security-model.md#known-limits).

## Update

- **The CLI.** Install the new release as in [Install](#install), then follow
  [Apply a change after an update of the CLI](docs/cli/how-to-change-an-environment.md#apply-a-change-after-an-update-of-the-cli).
- **msb.** [Update msb](docs/cli/how-to-install.md#update-msb) gives the version rule and the order with a new CLI. Do
  not use `msb update`.
- **The image.** The agent CLIs are not pinned, and `rebuild` can keep a cached version: see
  [Build cache](docs/sandbox/reference.md#image).
- **Lists are sets (breaking change).** `["a"]` becomes `{"a": true}`. See
  [Upgrade from lists to sets](docs/configuration.md#upgrade-from-lists-to-sets).
- **Security fixes.** See [SECURITY.md](SECURITY.md#how-fixes-are-announced).

## Status

_La boiste_ is pre-1.0: the configuration and the CLI can change between versions. It is largely vibe-coded: I
reviewed a good part of the code, but not all of it.

Each MicroVM run used one Mac with msb 0.8.5. Not known, among others: Linux, an ADE other than Orca (for example VS Code Remote-SSH, see
[How to connect an ADE](docs/sandbox/how-to-connect-an-ade.md#vs-code-remote-ssh)), the sign-in of Codex, a real agent session with a placeholder. See [Verification status](docs/verification.md).

La boiste is for one person, on their own Host. You can share a `Boistefile.cue`, but each person approves their own
copy ([apply a file from another person](docs/cli/how-to-change-an-environment.md#apply-a-boistefile-from-another-person)).

## Why la boiste

I use Orca, which connects to remote machines over SSH. _La boiste_ keeps this model. Also, I found no tool that
manages the tools of an agent (MCP servers, proxies) as code.

A dev container adds a network filter and secrets only if you set them up. La boiste has them built in, with a kernel of its own. A container has the larger ecosystem. To reuse your Dockerfile, see the [Dockerfile example](examples/custom-dockerfile/README.md). See
[About the technical choices](docs/technical-choices.md#other-projects).

## Documentation

All the documentation is in [docs/](docs/README.md). Start with
[Your first sandbox with Claude Code](docs/getting-started.md),
[How to troubleshoot la boiste](docs/cli/troubleshooting.md) and the [examples](examples/README.md): [reuse the Dockerfile of your dev container](examples/custom-dockerfile/README.md) and [work for a client](examples/python-client/README.md). To write a Boistefile for a user, an AI agent reads
[the agent guide](docs/agent-guide.md) first.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE).
