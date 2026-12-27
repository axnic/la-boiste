# MCP servers

Three MCP servers: GitHub, Grafana and a memory server.

## What it shows

- One MicroVM for each server. A server sees neither the agent nor the other servers.
- Secrets that the MicroVM never holds: it holds a placeholder.
- Network rules at three levels: root, common MCP, server. They add up.
- `transport` is `stdio` (the default, no `port`, no `path`) or `streamable-http` (`port` required, `path` optional, default `/mcp`).
- `command` is optional with an `image`. It replaces the command of the image.
- A `streamable-http` server in a MicroVM must listen on all interfaces (`0.0.0.0`), not on `127.0.0.1`. Else the Daemon cannot reach it.
- `image.from`: an existing image, or a Dockerfile (the memory server).
- A server with no `image` runs on the Host: not in this example. See [Host MCP servers](../../docs/security-model.md#host-mcp-servers).

The agent reaches each server on its own: see [How an agent reaches an MCP server](../../docs/architecture.md#how-an-agent-reaches-an-mcp-server).

## Network of a server

An allowed domain over HTTPS needs TLS interception in msb 0.8.5. Without it, msb resets the connection. La boiste turns it on, on port 443, for each MicroVM with a domain rule, the MCP servers included. You do not configure it. A domain rule on a port other than 443 changes the mode of the filter: see [Strict mode](../../docs/sandbox/network-reference.md#strict-mode).

## State of a server

Each agent session has its own process of a stdio server. All processes of a server run in the same MicroVM, with the same `env`, `command` and mounts. Two processes that write the same file share one state, and can lose a write. The `memory` server keeps its state in one file: two agents that write at the same time can lose an entry. La boiste does not isolate this storage: you configure the server.

An HTTP server has one process for all sessions.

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

## Connect the agent

La boiste does not configure the agent CLI. Declare each server once in each agent CLI, in a session of the sandbox (`la-boiste ssh`). `lbguest mcp list` shows the command or the URL of each server, and `/etc/la-boiste/mcp.json` holds the same list.

```sh
# Claude Code
claude mcp add --scope user github -- lbguest mcp connect github
claude mcp add --scope user memory -- lbguest mcp connect memory
claude mcp add --transport http --scope user grafana http://127.0.0.1:8000/mcp
```

```sh
# Codex
codex mcp add github -- lbguest mcp connect github
codex mcp add memory -- lbguest mcp connect memory
codex mcp add grafana --url http://127.0.0.1:8000/mcp
```

```sh
# Gemini CLI
gemini mcp add --scope user github lbguest mcp connect github
gemini mcp add --scope user memory lbguest mcp connect memory
gemini mcp add --scope user --transport http grafana http://127.0.0.1:8000/mcp
```

For another agent, read its documentation: the command of a stdio server is `lbguest mcp connect <name>`.

`agentic.claude`, `agentic.codex` and `agentic.gemini` (their `#use`) put `~/.claude`, `~/.codex` and `~/.gemini` on volumes. So the declaration stays after a rebuild. Dotfiles cannot write it: the volume hides the files of the image at these paths.

Claude Code accepts the `claude mcp add` forms and calls the tools ([Verification](../../docs/verification.md)). The `codex mcp add` and `gemini mcp add` forms write the correct configuration (2026-12-27). Not known: a tool call from Codex or Gemini CLI.

## Builder and build lists

The memory server has a Dockerfile, so it has its own build. A different build list recreates the builder: see the line "Several images" of [Builder](../../docs/sandbox/reference.md#builder).

`Boistefile.cue` gives one closed build list to the sandbox and to the memory server (`sandbox.image.build.allowOutbound`): the list of the managed image (set by the library `mise`: the base image and `registry.npmjs.org` for Claude Code, which the `npm install` of the server needs too), and the hosts of Docker Hub for the pull of `node:24-alpine` (see [Building your own sandbox image](../../docs/sandbox/tutorial-custom-image.md#step-5-declare-the-image-and-its-build-network)). The builder sets `NODE_EXTRA_CA_CERTS` for its `npm install` (see [Builder](../../docs/sandbox/reference.md#builder)). A closed build of this Dockerfile is verified (see [Verification](../../docs/verification.md)).

A variable is lost after a reboot of the Host. A `command` source is better for daily use.

## Limits

- Check the default command of the GitHub image and the command of the Grafana image in the documentation of each image.
- A server that ends is not started again by itself. A stdio server starts at the next connection. For an HTTP server, run `la-boiste start`.
- OAuth sign-in of an MCP server is out of scope.
- `toolset.mcp` runs local servers only: in a MicroVM, or as a command of the Host. A hosted server has no place in it. Declare a hosted server in the agent CLI, with its domain in `allowOutbound`.
