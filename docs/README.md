# Documentation

New here? Start with [Getting started](getting-started.md).

## By need

| You want to | Go to |
|---|---|
| install, on macOS or Linux | [Getting started](getting-started.md#install), [other installs](other-installs.md) |
| work on a private repository | [Private repository](tutorials/private-repository.md) |
| let the agent reach a domain, or a local service | [Allow a domain](tutorials/allow-a-domain.md) |
| add a language, a tool, another agent | [Library](configuration/library.md) |
| sign in to Claude Code or Codex | [Sign-in](configuration/library.md#sign-in) |
| use the same rules in several files | [Your own files](configuration/README.md#your-own-files) |
| run several agents | [Library](configuration/library.md#library), [one worktree per agent](tutorials/connect-an-editor.md#several-agents) |
| keep two projects or two clients apart | [One sandbox each](configuration/README.md#name) |
| let an agent work on code that you do not trust | [Untrusted code](security/README.md#untrusted-code) |
| share a configuration with your team | [Share](configuration/README.md#share) |
| use Docker or Podman in the sandbox | [Containers](tutorials/containers.md) |
| give the agent a token or an API key | [Values and secrets](configuration/values-and-secrets.md) |
| sign commits, push over SSH | [Sign commits](tutorials/sign-commits.md) |
| add an MCP server | [MCP server](tutorials/mcp-server.md) |
| use a private npm, PyPI or cargo registry | [Package registries](configuration/library.md#package-registries) |
| pull or push private images | [OCI registries](configuration/toolsets.md#registries) |
| install a tool, for example neovim or tmux | [`tools` and `packages`](configuration/mise.md#fields) |
| use your own Dockerfile | [Own Dockerfile](tutorials/own-dockerfile.md) |
| bring your dotfiles and your shell | [Dotfiles](tutorials/dotfiles.md) |
| connect Orca, VS Code or another SSH client | [Connect an editor](tutorials/connect-an-editor.md) |
| open a web page of the sandbox, copy files in or out | [Access](cli/README.md#access) |
| give more memory, CPU or disk | [Resources](configuration/resources-and-storage.md#resources) |
| keep data after a rebuild | [Volumes](configuration/resources-and-storage.md#storage), [what is kept](architecture/lifecycle.md#what-is-kept) |
| show a reminder after `start` | [Reminders](configuration/at-each-start.md#reminders) |
| understand what `start` asks | [Changes](cli/changes.md) |
| see what runs, stop it, read the logs | [Observe](day-2/observe.md) |
| know what la boiste sends, export traces | [Telemetry](day-2/observe.md#telemetry) |
| complete the commands in your shell | [Completion](cli/README.md#completion) |
| update la boiste, msb or the tools | [Update](day-2/update.md) |
| free disk space, remove a sandbox or a client, uninstall | [Clean up](day-2/clean-up.md) |
| use it behind an HTTP proxy | [Not possible](configuration/network.md#http-proxy) |
| fix an error, recover after a crash | [Troubleshooting](day-2/troubleshooting.md) |

## By theme

- [Configuration](configuration/README.md): everything that goes in the `Boistefile.cue`, and
  [all the fields](configuration/fields.md).
- [Tutorials](tutorials/README.md): one goal, one page.
- [Command line](cli/README.md): the commands, and how to read the changes.
- [Day 2](day-2/README.md): update, clean up, fix, observe.
- [Security](security/README.md): what is protected, the [limits](security/limits.md), and what remains
  [to validate](security/to-validate.md).
- [Architecture](architecture/README.md): how it works.
- [Technical choices](choices.md): why it works this way.
- [Compatibility](compatibility.md): the tested versions.
- [For AI agents](agents.md): the rules and the protocol of an agent that writes a Boistefile.
