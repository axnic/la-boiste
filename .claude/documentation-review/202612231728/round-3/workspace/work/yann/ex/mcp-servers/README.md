# MCP servers

Three MCP servers: GitHub, Grafana and a memory server.

## What it shows

- One MicroVM for each server. A server sees neither the agent nor the other servers.
- Secrets that the MicroVM never holds: it holds a placeholder.
- Network rules at three levels: root, common MCP, server. They add up.
- `transport` is required: `stdio` (no `port`, no `path`) or `streamable-http` (`port` required, `path` optional, default `/mcp`).
- `command` is optional. It replaces the command of the image.
- A `streamable-http` server must listen on all interfaces (`0.0.0.0`), not on `127.0.0.1`. Else the Daemon cannot reach it and the server gives no tool.
- `sessions` is `perClient` (default) or `shared`. With `perClient`, each client session gets its own session to the server, and its own process for a stdio server. `shared` fits a server with no state, or a state in one file (the `memory` server). See [State of a server for each session](#state-of-a-server-for-each-session).
- `image.from`: an existing image, or a Dockerfile (the memory server).

## What an MCP client gets

The agent connects to one URL: the aggregator of the Daemon. These rules apply:

- Each tool gets the name `<server>_<tool>`, for example `memory_read_graph`. Each prompt gets the name `<server>_<prompt>`.
- Each resource gets the URI `boiste://<server>/` followed by its original URI, for example `boiste://memory/<original URI>`. A read through this URI returns the original resource.
- Completions, log messages, progress, cancellation and subscriptions go to the correct server and to the correct client.
- With `perClient`, a server sees the capabilities of its client only. It can send sampling, roots and elicitation requests only if its client declares them. With `shared`, the aggregator sends a request of the server to the client of the call in progress, and refuses a request outside a call.
- If a server stops, its tools, prompts and resources leave the lists, and the client gets `list_changed`. A call to the server returns an error that names the server. The items come back after the restart, in the same client session.
- The secret of a stdio server is a placeholder in its process.

## Network of a server

An allowed domain over HTTPS needs TLS interception in msb 0.8.5. Without it, msb resets the connection. La boiste turns it on, on port 443, for each MicroVM with a domain rule, the MCP servers included. You do not configure it. A domain rule on a port other than 443 changes the mode of the filter: see [Strict mode](../../docs/sandbox/network-reference.md#strict-mode).

## State of a server for each session

`perClient` isolates the processes of a server, not its storage. All processes of a server run in the same MicroVM. They get the same `env`, the same `command` and the same mounts. So two processes that write the same file share one state, for example `server-memory` with its default file.

La boiste does not isolate the storage of a server. You configure the server. Select one of these choices:

- **The state must be common to all sessions.** Set `sessions: "shared"`. The `memory` server in `Boistefile.cue` uses this choice.
- **Each session must have its own state.** Keep `perClient` only if the server keeps its state in its process, or gives each process its own file. Read the documentation of the server.

The configuration has no value for each session. For example, a `{session}` token in `env` or in `command` is not available. So the configuration cannot give each session its own file path.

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
# The fnox secret GITHUB_MCP_TOKEN: a fine-grained, read-only token.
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

`boiste.claude.#use` and `boiste.codex.#use` put `~/.claude` and `~/.codex` on volumes, with `CLAUDE_CONFIG_DIR` and `CODEX_HOME`. So the declaration stays after a rebuild. Dotfiles cannot write it: the volume hides the files of the image at these paths.

Verified: `claude mcp list` shows the aggregator as connected (manual run). Not verified: the exact `claude mcp add` line above, that the declaration stays after a rebuild, a tool call by an agent, and Codex. The Codex keys come from the [MCP page of Codex](https://learn.chatgpt.com/docs/extend/mcp?surface=cli), read on 2026-12-23.

## Builder and build lists

The memory server has a Dockerfile, so it has its own build. A build list that differs from the list of the sandbox creates the builder again, and its layer cache is lost: see the line "Several images" of [Builder](../../docs/sandbox/reference.md#builder).

`Boistefile.cue` gives one closed build list, `_build`, to the sandbox and to the memory server: `boiste.mise.base` for the managed image, `boiste.mise.npm` (`registry.npmjs.org`) for Claude Code and for the `npm install` of the server, and the hosts of Docker Hub for the pull of `node:24-alpine` (see [Building your own sandbox image](../../docs/sandbox/tutorial-custom-image.md#step-5-declare-the-image-and-its-build-network)). The builder sets `NODE_EXTRA_CA_CERTS` for its `npm install` (see [Builder](../../docs/sandbox/reference.md#builder)). A closed build of this Dockerfile is verified (see [Verification](../../docs/verification.md)).

A variable is lost after a reboot of the Host. A `command` source is better for daily use.

## Limits

- Check the default command of the GitHub image and the command of the Grafana image in the documentation of each image.
- A perClient server starts at the first session: the first `tools/list` right after `initialize` can be empty.
- A failing server is retried with a growing delay (1 s, doubling up to 30 s), and the log shows each try.
- OAuth sign-in of an MCP server is out of scope.
