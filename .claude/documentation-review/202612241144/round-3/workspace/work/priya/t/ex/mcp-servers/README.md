# MCP servers

Three MCP servers: GitHub, Grafana and a memory server.

## What it shows

- One MicroVM for each server. A server sees neither the agent nor the other servers.
- Secrets that the MicroVM never holds: it holds a placeholder.
- Network rules at three levels: root, common MCP, server. They add up.
- `transport` is required: `stdio` (no `port`, no `path`) or `streamable-http` (`port` required, `path` optional, default `/mcp`).
- `command` is optional. It replaces the command of the image.
- A `streamable-http` server must listen on all interfaces (`0.0.0.0`), not on `127.0.0.1`. Else the Daemon cannot reach it and the server gives no tool.
- `sessions` is `perClient` (default) or `shared`: see [State of a server for each session](#state-of-a-server-for-each-session).
- `image.from`: an existing image, or a Dockerfile (the memory server).

The agent connects to one URL: the aggregator of the Daemon. The names of tools, prompts and resources, and the behavior when a server stops, are in [Why one MCP aggregator](../../docs/architecture.md#why-one-mcp-aggregator).

## Network of a server

An allowed domain over HTTPS needs TLS interception in msb 0.8.5. Without it, msb resets the connection. La boiste turns it on, on port 443, for each MicroVM with a domain rule, the MCP servers included. You do not configure it. A domain rule on a port other than 443 changes the mode of the filter: see [Strict mode](../../docs/sandbox/network-reference.md#strict-mode).

## State of a server for each session

`perClient` isolates the processes of a server, not its storage: all processes of a server run in the same MicroVM, with the same `env`, `command` and mounts. Two processes that write the same file share one state, for example `server-memory` with its default file. La boiste does not isolate this storage: you configure the server. The aggregator side is in [Why one MCP aggregator](../../docs/architecture.md#why-one-mcp-aggregator).

- **The state must be common to all sessions.** Set `sessions: "shared"`. The `memory` server uses it.
- **Each session must have its own state.** Keep `perClient` only if the server keeps its state in its process, or gives each process its own file. The configuration has no value for each session (no `{session}` token in `env` or `command`).

## Files

| File | Use |
|---|---|
| `Boistefile.cue` | The environment |
| `memory/Dockerfile` | The image of the memory server |
| `.env.example` | The variable that the Grafana server needs |

## Run

1. Check the image tags, and replace `example.com` with your domains.
2. Run:

```sh
cp .env.example .env         # then fill it in
set -a; . ./.env; set +a
# fnox.toml holds a dummy GITHUB_MCP_TOKEN (needs fnox: mise use -g fnox). Replace it with a fine-grained, read-only token.
la-boiste check
la-boiste plan
la-boiste start
```

The agent reaches each server through the Daemon.

## Connect the agent

La boiste does not configure the agent CLI. Declare the URL of the aggregator, `http://127.0.0.1:4483/mcp`, once in each agent CLI, in a session of the sandbox (`la-boiste ssh`):

```sh
# Claude Code
claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp
claude mcp list
```

```toml
# Codex: add to ~/.codex/config.toml
[mcp_servers.boiste]
url = "http://127.0.0.1:4483/mcp"
```

`agentic.claude` and `agentic.codex` (their `#use`) put `~/.claude` and `~/.codex` on volumes, with `CLAUDE_CONFIG_DIR` and `CODEX_HOME`. So the declaration stays after a rebuild. Dotfiles cannot write it: the volume hides the files of the image at these paths.

Verified: `claude mcp list` shows the aggregator as connected (manual run). Not known: the exact `claude mcp add` line above, that the declaration stays after a rebuild, a tool call by an agent, and Codex. The Codex keys come from the [MCP page of Codex](https://learn.chatgpt.com/docs/extend/mcp?surface=cli), read on 2026-12-23.

## Builder and build lists

The memory server has a Dockerfile, so it has its own build. A different build list recreates the builder: see the line "Several images" of [Builder](../../docs/sandbox/reference.md#builder).

`Boistefile.cue` gives one closed build list to the sandbox and to the memory server (`sandbox.image.build.allowOutbound`): the list of the managed image (set by the library `mise`: the base image and `registry.npmjs.org` for Claude Code, which the `npm install` of the server needs too), and the hosts of Docker Hub for the pull of `node:24-alpine` (see [Building your own sandbox image](../../docs/sandbox/tutorial-custom-image.md#step-5-declare-the-image-and-its-build-network)). The builder sets `NODE_EXTRA_CA_CERTS` for its `npm install` (see [Builder](../../docs/sandbox/reference.md#builder)). A closed build of this Dockerfile is verified (see [Verification](../../docs/verification.md)).

A variable is lost after a reboot of the Host. A `command` source is better for daily use.

## Limits

- Check the default command of the GitHub image and the command of the Grafana image in the documentation of each image.
- A perClient server starts at the first session: the first `tools/list` right after `initialize` can be empty.
- A failing server is retried with a growing delay (1 s, doubling up to 30 s), and the log shows each try.
- OAuth sign-in of an MCP server is out of scope.
- `toolset.mcp` runs local servers only: each server needs an `image` and runs in its own MicroVM. A hosted server has no place in it. A hosted server that you declare in the agent CLI, with its domain in `allowOutbound`: not known.
