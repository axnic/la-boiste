# Network and telemetry

This page lists the hosts that the *la-boiste* contacts: at install time, when building the images,
and while the agent works. It also says what the *la-boiste* never sends.

## No telemetry in the *la-boiste*

The *la-boiste*'s code sends no usage data, no error report and no identifier to any service run by the
publisher. There is no account to create, no *la-boiste* API key, and no automatic update: versions
are changed by hand, with `mise run upgrade` or `la-boiste up --upgrade`.

## When installing on the host

These hosts are contacted by `mise install`, `mise run build` and `docker compose build`:

| Host                  | Why                                                                                          |
| --------------------- | -------------------------------------------------------------------------------------------- |
| `mise.run`            | Installing mise itself, if it is not already on the machine.                                 |
| `github.com`          | Downloading the tools declared in `.mise.toml` (go, node, commitlint, gitleaks, bats, step). |
| `proxy.golang.org`    | Go dependencies, at `mise run build` and when building the Go images.                        |
| `registry.npmjs.org`  | npm tools: commitlint (`ci:commitlint`).                                                     |
| Docker Hub            | Base images (`golang`, `debian`) and the stack's images (zot registry, BuildKit).            |
| `download.docker.com` | The `docker-ce-cli` and `docker-buildx-plugin` packages of the agent-sandbox.                |
| Debian repositories   | Debian's `apt` (`deb.debian.org` by default) for the images' packages.                       |
| Your dotfiles URL     | Clone of the dotfiles repository, if `DOTFILES_REPO` is set. You choose the host.            |

Versions are pinned (`.mise.toml`, the Dockerfiles' `ARG` arguments, mise checksums), but the
downloads still go through these hosts.

## While the agent works

- **MCP servers**: the *la-boiste* does not start them and does not choose their hosts. The vMCP links them,
  and they reach their own services.
- **Claude Code**: it calls Anthropic's services to answer. The *la-boiste* does not control these calls, and does not
  block them.
- **Agent-sandbox**: its network stays open, internet and local network included. `guard` only denies
  `host.docker.internal`. See [the agent-sandbox network](../explanation/composants/guard.md).

## What is left to configure in your dotfiles

The *la-boiste* does not disable Claude Code's telemetry. If you want to turn it off, set it in the agent-sandbox's
dotfiles (`DOTFILES_REPO`), not in the image.
