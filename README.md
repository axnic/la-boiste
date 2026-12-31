<!-- markdownlint-disable MD033 MD041 -->

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo.full.dark.png">
  <img src="docs/assets/logo.full.png" alt="la boiste" width="260">
</picture>
</p>

<p align="center"><strong>Configure sandboxes for AI agents, in one file.</strong></p>

<p align="center">
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/axnic/la-boiste"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/github/license/axnic/la-boiste"></a>
  <a href="https://github.com/axnic/la-boiste/actions/workflows/merge_group%2Cpull_request%2Cpush.qa.yaml"><img alt="CI: Quality Assurance" src="https://img.shields.io/github/actions/workflow/status/axnic/la-boiste/merge_group%2Cpull_request%2Cpush.qa.yaml?label=CI"></a>
  <a href="https://github.com/axnic/la-boiste/releases"><img alt="Release" src="https://img.shields.io/github/v/release/axnic/la-boiste?include_prereleases"></a>
  <a href="docs/README.md"><img alt="Docs" src="https://img.shields.io/badge/docs-docs%2F-blue"></a>
</p>

_La boiste_ configures sandboxes for AI agents. You describe a sandbox in one file, `Boistefile.cue`: the agent (Claude
Code, Codex, Gemini CLI and others), its tools, its volumes and the hosts that it can reach. The agent runs in its own
MicroVM, on your computer, and you connect to it over SSH.

- **Closed by default.** The agent does not see your files, your SSH keys or your local network. It reaches only the hosts
  that you list.
- **Your secrets stay on your computer.** The sandbox gets a placeholder, and the real token goes only to the hosts that
  you name.
- **You approve the changes.** `start` shows each new command, build and host before it applies them.

A sandbox limits what an agent can reach. It does not make the agent safe: read the [limits](docs/security/limits.md).

## Install

Install msb with the [microsandbox quickstart](https://docs.microsandbox.dev/getting-started/quickstart), then `la-boiste`
with [mise](https://mise.jdx.dev/getting-started.html):

```sh
mise use -g github:axnic/la-boiste
la-boiste doctor
```

No mise, or another way: [Getting started](docs/getting-started.md#install). Systems and versions:
[Compatibility](docs/compatibility.md).

## Quick start

```sh
la-boiste init ~/first-sandbox && cd ~/first-sandbox
la-boiste start
la-boiste ssh
```

In the sandbox, run `claude`. [Getting started](docs/getting-started.md) explains each step.

Or let your agent do it, with Claude:

```sh
curl -fsSL https://raw.githubusercontent.com/axnic/la-boiste/main/llms.txt | claude
```

## Documentation

| You want to                    | Go to                                                                         |
| ------------------------------ | ----------------------------------------------------------------------------- |
| do one precise thing           | [The documentation, by need](docs/README.md)                                  |
| write your `Boistefile.cue`    | [Configuration](docs/configuration/README.md), [examples](examples/README.md) |
| follow a guide                 | [Tutorials](docs/tutorials/README.md)                                         |
| update, clean up, fix an error | [Day 2](docs/day-2/README.md)                                                 |
| know what is protected         | [Security](docs/security/README.md)                                           |
| know how it works, and why     | [Architecture](docs/architecture/README.md), [choices](docs/choices.md)       |

## Status

_La boiste_ is pre-1.0: the file format and the commands can change. It is a personal project, largely vibe-coded.
[What remains to validate](docs/security/to-validate.md) lists what nobody has proven yet.

To contribute, see [CONTRIBUTING.md](CONTRIBUTING.md). To report a vulnerability, see [SECURITY.md](SECURITY.md).
License: [MIT](LICENSE).
