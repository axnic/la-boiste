# About registry

`registry` (compose service `registry`) lets the agent-sandbox read images and charts from external registries, without giving it a token.

## The problem

Building an image or pulling a chart often requires reading a private registry. That takes a token.

Putting that token in the agent-sandbox puts it within reach of any coding agent.

`registry` moves the authentication. The agent-sandbox asks an intermediary. The intermediary holds the token and only reads.

## What it is

zot, an OCI registry, used as a read-only cache (pull-through). The image is `ghcr.io/project-zot/zot:v2.1.23`, pinned by its digest. It is the full variant: the `sync` extension is not in the minimal variant.

The agent-sandbox and `buildkit` reach it at `registry:5000`, over plain HTTP. This happens on the compose network only. No port is published on the host.

When the agent-sandbox requests `registry:5000/<host>/<path>`, zot fetches the image from the external registry `<host>`, keeps it in the `registry-data` volume, then serves it. Garbage collection (`gc`) is enabled.

## Who holds what

- Tokens live on the host. `la-boiste` generates the zot folder (`<config>/zot/`): `config.json`, `credentials.json`, `htpasswd`. This folder is mounted read-only in the `registry` service only, on `/etc/zot`.
- A folder is mounted, not a file. This way zot sees the atomic replacement of files. `create_host_path` is disabled: a missing folder stops `up` instead of being created by root.
- Neither the agent-sandbox nor `buildkit` sees this folder.
- The tokens of the `static` module are in `<config>/creds/<host>`. They are not mounted anywhere.
- An explicit list bounds what is readable: the `registries` section of `config.json`. A prefix is a full path (project, or project/repository). Wildcards are refused.

## Token modules

A token is only written for a host that the owner wrote themselves in `registries`, with a module that this host accepts. The code that decides is `internal/registry/security.go`.

There are three modules:

- `gcr`: for Google.
  - `gcr.io`
  - `<region>.gcr.io`
  - `<region>-docker.pkg.dev`
- `gh`: for GitHub.
  - `ghcr.io`
- `static`: for a personal token.
  - Hosts declared with `--creds static`.

| Module   | Accepted hosts                                         | Token                                                       | Lifetime                   |
| -------- | ------------------------------------------------------ | ----------------------------------------------------------- | -------------------------- |
| `gcr`    | `gcr.io`, `<region>.gcr.io`, `<region>-docker.pkg.dev` | `gcloud auth print-access-token` (user `oauth2accesstoken`) | about 1 hour               |
| `gh`     | `ghcr.io` only                                         | `gh auth token` (user `token`)                              | that of the `gh` token     |
| `static` | the hosts declared with `--creds static`               | content of the `<config>/creds/<host>` file (user `token`)  | that of the personal token |

Rules:

- A token is never sent to a host other than its own.

> [!WARNING]
>
> - The `gh` token grants the rights of the whole GitHub account. Prefer a `static` token with a narrow scope.
> - The `gcr` token grants the owner's GCP rights for about an hour.
> - The whole agent-sandbox can read the prefixes authorized with this token. Declare narrow prefixes.

- The `gcloud` and `gh` binaries are looked up in `/opt/homebrew/bin`, `/usr/local/bin`, `/usr/bin` and `/bin`, not in the `PATH`. The `GCLOUD_BIN` and `GH_BIN` variables give another path.

### Renewal

Tokens are never renewed automatically, by design. The owner runs `la-boiste registry refresh`.

The command writes `credentials.json`, then updates the date of `zot/config.json`. zot watches this date and reloads its credentials, without restarting.

A failure keeps the old token. The command then exits with code 1.

For a `gcr` token, which lasts about an hour, you therefore need to run the command again. See [Manage registries](../../how-to/registry.md).

## Why read-only

Nobody has write rights on zot. The agent-sandbox can build without ever being able to publish. Reading a registry is a broad but recoverable right. Writing to it is not.

This refusal relies on the configuration `la-boiste` generates:

- Authentication is enabled (`http.auth.htpasswd`).
- The `htpasswd` file is empty. Nobody has credentials to write.
- An existing `htpasswd` file is kept.
- Each declared prefix gets an anonymous read rule: the prefix and `prefix/**`.
- A `**` rule with no rights at all is always written, even with an empty list. Any undeclared repository is refused, for reading and for writing.

> [!NOTE]
> Example with zot 2.1.23:
>
> - Without authentication, an empty rule list controls no access. Anyone can push. This is why authentication stays active, even with no declared prefix.
> - Without the `**` rule, a push goes through after a hot reload of the configuration (e2e test 080).

The zot responses:

| Request                           | Response                             |
| --------------------------------- | ------------------------------------ |
| read of a declared prefix         | 200                                  |
| read of an undeclared repository  | 401                                  |
| write                             | 401                                  |
| `GET /v2/` (`la-boiste-agent` probe) | 200 or 401, both mean "zot responds" |

`buildkit` pushes nothing either. A build produces a local cache or an OCI archive.

## The BuildKit mirror

A host declared with at least one prefix is also a BuildKit mirror: `registry:5000/<host>`. BuildKit asks zot first, which keeps the image in cache and authenticates. A host without a prefix has no mirror. See [About buildkit](buildkit.md).

## Configuration changes

`la-boiste registry add` and `la-boiste registry remove` follow this path:

```mermaid
flowchart TD
  start["registry add or registry remove"] --> check["validates the prefix"]
  check --> bk["writes buildkitd.toml"]
  bk --> zot["writes the zot files"]
  zot --> cfg["writes config.json"]
  cfg --> ask["asks the supervisor to recreate registry and buildkit"]
  ask --> wait{"SSH session open?"}
  wait -->|"no"| now["recreated right away"]
  wait -->|"yes"| later["recreated when the last session closes"]
```

Without a supervisor, the change is picked up at the next startup.

A removed host loses its token in `credentials.json` as soon as it is written. When the last prefix of a host is removed, its personal token `<config>/creds/<host>` is deleted too.

## What it does not do

- It gives no token to the agent-sandbox or to `buildkit`.
- It does not read an undeclared registry.
- When idle, it is stopped along with the whole stack.
- It has no Docker health check. The binary name changes depending on the architecture and the image has no shell. `la-boiste-agent` probes it over HTTP (`GET /v2/`).
- Compose gives it neither `cap_drop` nor `no-new-privileges`.

`la-boiste up` and the startup by the supervisor name `registry` explicitly, because `agent-sandbox` does not depend on it. This way `registry:5000` responds as soon as the agent-sandbox runs.

## Portability

The image is multi-architecture (linux/amd64 and linux/arm64). The Linux path is not verified on a real Linux.

## How it fits together

```mermaid
flowchart TD
  client["agent-sandbox or buildkit"] -->|"GET registry:5000/host/path"| zot["zot"]
  zot --> auth{"prefix declared?"}
  auth -->|"no"| r401["401"]
  auth -->|"yes"| cache{"in cache?"}
  cache -->|"yes"| serve["serves"]
  cache -->|"no"| ext["external registry: https with the token of the host"]
  ext --> store["cached (registry-data)"]
  store --> serve
  subgraph HOST ["Host"]
    add["registry add, registry remove"] --> cfg["config.json"] --> gen["zot/config.json (generated)"]
    creds["registry refresh"] --> credfile["zot/credentials.json (0600)"]
    creds --> touch["updates the date of zot/config.json"] --> reload["zot rereads the credentials"]
  end
  reload -.-> zot
  gen -.->|"read by"| zot
```

The sequence diagrams of `registry add` and `registry refresh` are in [Interactions](../interactions.md#the-registry).

## Going further

- [About the agent-sandbox](../lieux/agent-sandbox.md)
- [About buildkit](buildkit.md): reads base images through here
- [About the user CLI](../lieux/cli-utilisateur.md)
- [About the supervisor](superviseur.md)
- Guide: [Manage registries](../../how-to/registry.md)
- Reference: [user CLI](../../reference/cli-utilisateur.md), [state files](../../reference/fichiers-d-etat.md), [compose](../../reference/compose.md)
