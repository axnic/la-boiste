# About vMCP

`vmcp` (compose service `vmcp`) is the single MCP access point of the agent-sandbox: one URL, which groups the MCPs the owner has linked.

## Why a single access point

The owner's MCPs run on the host. They hold their credentials (Kubernetes, GitLab, and others).

Giving them to the agent-sandbox would mean giving it these credentials.

The vMCP is the boundary. The agent-sandbox only sees one URL: `http://vmcp:4483/mcp`. What each MCP holds stays in the MCP, on the host.

The vMCP is the `thv vmcp` server from ToolHive, in version v0.68.0 (image `images/vmcp`). It has no published port. It is reachable on the compose network only.

The coding agent has no other MCP configuration. The managed file `/etc/claude-code/managed-mcp.json` declares a single server, `la-boiste`, which points to this URL. It is read-only for the agent.

## How it works

The vMCP groups the linked backends behind a single address. It prefixes each tool with the name of its backend (`<name>_<tool>`).

Its `vmcp.yaml` configuration is generated on the host. `mcp add` and `mcp remove` produce it from the `url` entries of `mcp.json`. The `<state>/vmcp` folder is mounted read-only on `/etc/boiste`.

Only `url` entries are linked. A stdio entry is not a network service: you must expose it over HTTP first. See [Expose your MCPs](../../how-to/mcp.md).

The vMCP reaches each backend through `host.docker.internal`. It is not in the [guard](guard.md) network namespace. It therefore reaches what `guard` denies to the agent-sandbox. That is why it is the only path.

The vMCP exposes a health check of its backends: `/api/backends/health`. The [supervisor](superviseur.md) reads it (hence `la-boiste status`). `la-boiste-agent` also probes the vMCP (hence `la-boiste-agent status`).

### A recreation on every change

`mcp add` and `mcp remove` regenerate `vmcp.yaml`. The supervisor then recreates the `vmcp` service.

The recreation waits until no SSH session is open. When it happens, it cuts the MCP connections still open, for example those of an agent started without an SSH session. The MCP client redoes its initialization.

- With no open ssh session, the recreation is immediate.
- With an open session, it happens at the first round without a session (a round lasts 15 seconds).
- Without a supervisor, nothing is sent. The next `la-boiste up` recreates the vMCP.

A freshly linked backend may show as KO while the vMCP starts. The next round fixes it.

### No backend, no vMCP

The `vmcp` service only starts if `vmcp.yaml` exists. This file only exists if there is at least one backend.

When the last backend is removed, `vmcp.yaml` keeps the built-in backend (`builtin`, the `mcp-boiste` service): the vMCP stays up, and Claude connects without `mcp add`.

Without a supervisor, the running `vmcp` container is not stopped. It is stopped at the next shutdown (`la-boiste down`, or idle).

While there is no backend, the `vMCP` check of `la-boiste status` is skipped (`no MCP linked`), not KO. The `la-boiste-agent status` probe shows `✗ unreachable on vmcp:4483`.

## What it does not do, and why

- **It does not authenticate its callers.** `vmcp.yaml` declares `incomingAuth: anonymous`. Any process of the agent-sandbox can call the linked MCPs. So can anything on the compose network. The boundary is the list of linked backends. It is a known and intended risk.
- It filters neither tools nor rights. The owner chooses their MCPs and their rights (for example a read-only Kubernetes MCP). The *la-boiste* does not manage rights.
- It has no audit log, no Docker socket, and no published port.
- It does not start the MCPs. They run on the host, started by the owner. A failing backend is reported, never restarted.
- The identity behind an MCP (sessions, tokens) is the owner's.

A rule to know: a linked MCP must listen on `127.0.0.1` on the host side. An MCP bound to `0.0.0.0` is directly reachable by the agent-sandbox, through the host IP on the local network, without going through `vmcp`.

## Container rights

| Setting        | Value                                             |
| -------------- | ------------------------------------------------- |
| `cap_drop`     | `ALL`                                             |
| `security_opt` | `no-new-privileges:true`                          |
| image user     | `agent`, uid 1000 (not root)                      |
| `extra_hosts`  | `host.docker.internal:host-gateway`               |
| volume         | `<state>/vmcp` mounted read-only on `/etc/boiste` |
| `thv` update   | disabled (`TOOLHIVE_SKIP_UPDATE_CHECK=true`)      |

## How it fits together

```mermaid
flowchart LR
  claude["code agent (agent-sandbox)"] -->|"http://vmcp:4483/mcp"| vmcp["vmcp"]
  vmcp -->|"host.docker.internal:PORT1"| mcpa["MCP 1 (host, 127.0.0.1)"]
  vmcp -->|"host.docker.internal:PORT2"| mcpb["MCP 2 (host, 127.0.0.1)"]
  mcpjson["mcp.json (host)"] -->|"mcp add, mcp remove"| vmcpyaml["vmcp.yaml"]
  vmcpyaml -->|"the supervisor recreates vmcp"| vmcp
  sup["supervisor (host)"] -->|"compose exec in the agent-sandbox"| health["curl vmcp:4483/api/backends/health"]
  health --> status["la-boiste status"]
```

The sequence diagram of `mcp add` is in [Interactions](../interactions.md#an-mcp-added-boiste-mcp-add).

## Going further

- [About the agent-sandbox](../lieux/agent-sandbox.md)
- [About guard](guard.md)
- [About the supervisor](superviseur.md)
- [About the user CLI](../lieux/cli-utilisateur.md)
- Guide: [Expose your MCPs to the agent-sandbox](../../how-to/mcp.md)
- Reference: [user CLI](../../reference/cli-utilisateur.md), [status](../../reference/statut.md)
