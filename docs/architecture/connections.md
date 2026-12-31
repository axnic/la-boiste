# Connections

## Channel

The sandbox has no network route to the Host. It reaches the Daemon through one [vsock](../choices.md#vsock) channel,
a direct link between a MicroVM and its Host. Small relays in the sandbox turn it into local sockets and ports.

```mermaid
flowchart LR
  T[tools in the sandbox] --> G[local relay]
  G -- vsock --> D[Daemon]
  D --> R[registries]
  D --> A[your SSH agent]
  D --> M[MCP servers]
```

The Daemon offers only these three services, so another service of your Host is out of reach. The relays are not a
security control: every check happens on the Host. See [the boundaries](../security/README.md#boundaries).

## SSH

`start` writes an `ssh_config` in the [state directory](daemon.md#host-files) and prints its path. `la-boiste ssh` uses
it. Your editor or ADE can use it too: see [connect an editor](../tutorials/connect-an-editor.md).

```mermaid
flowchart LR
  C[SSH client] -- ProxyCommand --> L[la-boiste connect]
  L -- starts if dead --> D[Daemon]
  L --> M[msb ssh stream]
  M --> S[sandbox]
```

| Item | Behavior |
|---|---|
| Port | No SSH port is open on the Host. |
| Login | A key that la boiste makes for this sandbox. The [login user](README.md#inside) depends on the image. |
| Host key | Kept across `rebuild`. The client accepts it at the first connection. |
| Stopped sandbox | A connection starts it as the last `start` left it. It does not apply edits of the file. |

The `ProxyCommand` holds the absolute paths of `la-boiste` and of your Boistefile. If you move one of them, run
`la-boiste start` again. For port forwarding, see [access](../cli/README.md#access).

## MCP

The Daemon carries the bytes of each [MCP server](../configuration/toolsets.md#mcp-servers) and does not read them.
There is [no aggregator](../choices.md#no-aggregator): you declare each server in your agent.

```mermaid
flowchart LR
  A[agent] -- lbguest or local URL --> D[Daemon]
  D -- server with image --> V[its own MicroVM]
  D -- server without image --> H[process on the Host]
```

| Transport | Process |
|---|---|
| `stdio` | One new process for each connection. It ends with the connection. |
| `streamable-http` | One process, started with the sandbox, at `http://127.0.0.1:<port><path>` in the sandbox. |

A dead HTTP server stays dead until you run `la-boiste start`. The output of a server goes to
`la-boiste logs`. See [what a server can do](../security/mcp-builder-volumes.md#mcp).

## Registry proxy

The container engine pulls and pushes through a proxy in the Daemon. The proxy adds your
[registry credentials](../configuration/toolsets.md#registries) on the Host: the sandbox never gets them.

```mermaid
flowchart LR
  E[Docker or Podman] --> G[127.0.0.1:5000]
  G -- vsock --> P[proxy in the Daemon]
  P -- adds credential --> R[registry]
```

| Request | Result |
|---|---|
| Pull from any public registry | Allowed, even when `allowOutbound` does not list it. |
| Push | Only to the repositories that your registry entry lists. |
| Delete | Refused. |
| Traffic of containers and `RUN` steps | Does not use the proxy. It follows `allowOutbound`. |

The sandbox holds only a token for the proxy, and trusts its CA. See [keys](../security/secrets.md#keys).

> [!WARNING]
> The proxy uses port 5000 in the sandbox. A local registry on `localhost:5000` answers `407`: use another port.
