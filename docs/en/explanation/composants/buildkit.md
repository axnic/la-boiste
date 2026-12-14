# About buildkit

`buildkit` (compose service `buildkit`) builds the images requested from the agent-sandbox. The agent-sandbox has no Docker socket from the host and no credentials.

## Why a separate build engine

A coding agent must be able to build images without access to the Docker socket, which would amount to giving root access to the machine.

Here, the agent-sandbox only has the `docker buildx` client. The engine runs in a separate service, in rootless mode (no root daemon).

## How it works

1. **The daemon.** A BuildKit daemon listens on `tcp://0.0.0.0:1234`, in the compose network. The agent-sandbox reaches it through `buildkit:1234`.
2. **The context.** The agent-sandbox sends its build context. `buildkit` runs the steps, then returns the result.
3. **Base images**, from the most generic to the most specific:
   - an image from a host with no declared prefix, or a public image: `buildkit` pulls it directly from the host, without credentials;
   - an image from a host that has at least one declared prefix: `FROM <host>/<path>`. BuildKit asks [zot](registry.md) first, thanks to the `registry:5000/<host>` mirror of that host;
   - an image explicitly requested from zot: `FROM registry:5000/<host>/<path>`;
   - last, the fallback: if zot does not answer, BuildKit falls back to the original host. A forgotten prefix costs the cache, not the build.
4. **The `buildkitd.toml` file.** `la-boiste` generates it from `config.json` in `<config>/buildkit/` (`BOISTE_BUILDKIT_DIR`). The folder is mounted read-only on `/etc/buildkit`. BuildKit is recreated on every `la-boiste up` and on every `registry add` or `registry remove`.

`registry:5000` stays on HTTP. A mirror without a host path (`registry:5000` alone) is useless: zot does not resolve the name without the host.

The full path of a private image (agent-sandbox, buildkit, zot, external registry) has no end-to-end test with a real private registry.

## What it does not do

- It pushes nothing. It has no registry credentials, and `registry` refuses writes. A build produces a local cache or an OCI archive.
- It does not have the host Docker socket.
- When idle, it is stopped along with the whole stack. Its cache is in the `buildkit-cache` volume, which is kept.
- It is not in the [guard](guard.md) network. The `guard` rules do not apply to build steps. They can reach the internet. The path from those steps to the host loopback is not tested.
- It has no authentication and no TLS. Any container on the compose network can reach it.

## Security

The rights and limits of `guard`, `registry` and `buildkit`.

### buildkit rights

| Setting                         | Value                                                  | Reason                                                                                      |
| ------------------------------- | ------------------------------------------------------ | ------------------------------------------------------------------------------------------- |
| image                           | `moby/buildkit:v0.35.1-rootless`, pinned by its digest | fixed version                                                                               |
| `security_opt`                  | `seccomp=unconfined`, `apparmor=unconfined`            | Rootless BuildKit must create its own user namespaces. Docker's default profiles prevent it |
| `command`                       | `--oci-worker-no-process-sandbox`                      | rootless mode                                                                               |
| volume                          | `buildkit-cache` on `/home/user/.local/share/buildkit` | build cache                                                                                 |
| `cap_drop`, `no-new-privileges` | not set in `compose.yaml`                              |                                                                                             |

The `seccomp` and `apparmor` profiles are disabled for this service only. That is the price of an engine without a root daemon. This container is therefore less isolated than the others.

### Each component

| Component               | What protects it                                                                                                                                          | What stays open                                                                                                                                   |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| [guard](guard.md)       | `cap_drop: ALL`, `NET_ADMIN` is the only capability added, `no-new-privileges`. It sets the deny rule toward the host, out of reach of the agent-sandbox. | It only filters the address of `host.docker.internal`.                                                                                            |
| [registry](registry.md) | Read-only: nobody has credentials to write. Tokens stay on the host, in a folder mounted in this service only.                                            | No `cap_drop` or `no-new-privileges` in `compose.yaml`.                                                                                           |
| buildkit                | Rootless. No registry credentials, no host Docker socket.                                                                                                 | `seccomp` and `apparmor` disabled. No authentication or TLS: any container on the compose network can reach it. It is not in the `guard` network. |

## How it fits together

```mermaid
sequenceDiagram
  participant S as agent-sandbox
  participant B as buildkit
  participant R as registry
  participant E as external registry
  participant I as internet
  S->>B: docker buildx build, builder la-boiste (tcp://buildkit:1234)
  alt FROM registry:5000/host/path
    B->>R: pulls host/path
    R->>E: https, token of the host (zot side)
    E-->>R: image
    R-->>B: image
  else FROM public image
    B->>I: pulls the image
    I-->>B: image
  end
  B-->>S: result: local cache or OCI archive, no push
```

The full diagram, with the error cases, is in [Interactions](../interactions.md#building-an-image).

## Going further

- [About the agent-sandbox](../lieux/agent-sandbox.md)
- [About registry](registry.md)
- [About guard](guard.md)
- Reference: [compose](../../reference/compose.md)
