# Toolsets

## Registries

`toolset.registries` gives the container engine access to private OCI (image) registries. A proxy on the Host
[adds the credential](../architecture/connections.md#registry-proxy): the sandbox never holds it.

```cue
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/preset"
)

name: "private-images"

volumes: docker: {kind: "disk", size: "20G"}

sandbox: mise.#Sandbox & (preset.container.docker & {#state: volumes.docker}).#use

toolset: registries: "ghcr.io": {
	username: "my-user"
	password: from: command: "pass show ghcr-token"
	push: "my-org/app": true
}
```

In the sandbox, without `docker login`:

```sh
docker pull ghcr.io/my-org/app:latest
docker tag ghcr.io/my-org/app:latest ghcr.io/my-org/app:dev
docker push ghcr.io/my-org/app:dev
```

| Field | Value |
|---|---|
| The key | The registry host, with an optional port. `docker.io` for Docker Hub. |
| `username`, `password` | Required. `password` takes a [source](values-and-secrets.md#sources). |
| `push` | The repositories that accept a push. `*` matches any characters, `/` included. Without it, pull only. |

- Only the [container engine](library.md#container-engine) of the sandbox uses this proxy. `image.from` and the build
  do not.
- A registry with a private address is refused. A password that cannot be read does not stop the start.

> [!WARNING]
> Through this proxy, the sandbox can pull from
> [any public registry](../security/secrets.md#keys), even without a rule in `allowOutbound`.

This is not `#registries`, which sets the
[package registries of a language](library.md#package-registries), for example npm or pip.

## MCP servers

`toolset.mcp.servers` declares MCP servers. With `image`, a server runs in its own MicroVM. Without `image`, its
`command` [runs on the Host](../architecture/connections.md#mcp), with
[your rights](../security/mcp-builder-volumes.md#mcp).

```cue
toolset: mcp: servers: {
	grafana: {
		transport: "streamable-http"
		port:      8000
		image: from: "grafana/mcp-grafana:2.10.0"
		command: "/app/mcp-grafana -t streamable-http -address 0.0.0.0:8000"
		env: GRAFANA_URL: "https://grafana.example.com"
		secrets: GRAFANA_SERVICE_ACCOUNT_TOKEN: {from: env: "GRAFANA_TOKEN", sendTo: "grafana.example.com": true}
		allowOutbound: "grafana.example.com:443": true
	}
	files: command: "npx -y @modelcontextprotocol/server-filesystem ./shared"
}
```

| Field | With `image` | Without `image` (Host) |
|---|---|---|
| `command` | Replaces the command of the image. Split at spaces, no shell, no quotes. | Required. Runs with `/bin/sh`. |
| `env` | Yes | Yes |
| `secrets`, `mounts`, `resources`, network fields | Yes | No |

`transport` is `"stdio"` (default) or `"streamable-http"`, which requires `port` and accepts `path` (default `"/mcp"`).

- An HTTP server in a MicroVM must listen on `0.0.0.0`, not on `127.0.0.1`.
- Two HTTP servers cannot share a port. The port of a Host server must be free on the Host.
- `image` takes the [same forms](image.md#image) as for the sandbox; an image in `from` must be public.
- See [network levels](network.md#levels) and [values and secrets](values-and-secrets.md). A server keeps data only in
  its volumes. If an HTTP server stops, run `la-boiste start`.

`start` asks you to approve the command of a Host server. La boiste does not register the
servers in your agent: follow [Add an MCP server](../tutorials/mcp-server.md).
