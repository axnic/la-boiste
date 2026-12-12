# Reference: files read and written

This page lists the files that `boiste`, the supervisor and the mise tasks read or write, with their owner, mode and format.

Three folders come up often:

| Name on this page | Value                                                                                                          |
| ----------------- | -------------------------------------------------------------------------------------------------------------- |
| `<state>`         | `BOISTE_STATE`, otherwise `$XDG_STATE_HOME/boiste`, otherwise `~/.local/state/boiste`.                         |
| `<config>`        | `$XDG_CONFIG_HOME/boiste`, otherwise `~/.config/boiste`.                                                       |
| `<repository>`    | The repository root (`BOISTE_ROOT`, otherwise the first folder above the binary that contains `compose.yaml`). |

All these files are on the host, outside the agent-sandbox, except where stated.

Related pages: [environment variables](variables-d-environnement.md), [mise tasks](taches-mise.md), [compose.yaml](compose.md), [user CLI](cli-utilisateur.md), [supervisor component](../explanation/composants/superviseur.md).

## Write rules

| Rule                                                                                               | Files                                                                  |
| -------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| Atomic write (temporary file then rename), with a `<file>.bak` copy of the old content, same mode. | `mcp.json`, `config.json`, `vmcp.yaml`, `zot/config.json`              |
| Atomic write without a `.bak` copy (an old copy must not stay on disk).                            | `zot/credentials.json`, `zot/htpasswd`, `creds/<host>`, `share/status` |

`ResolvePaths` creates no folder. Each command creates what it needs.

## Overview

| Path                                 | Written by                                                                                               | Read by                               | Mode                        | Format                |
| ------------------------------------ | -------------------------------------------------------------------------------------------------------- | ------------------------------------- | --------------------------- | --------------------- |
| `<state>/supervisor.sock`            | supervisor                                                                                               | `boiste`                              | 0600                        | Unix socket, gRPC API |
| `<state>/supervisor.sock.lock`       | supervisor                                                                                               | supervisor                            | 0600                        | `flock` lock          |
| `<state>/supervisor.log`             | supervisor (stderr, append)                                                                              | the user                              | 0600                        | timestamped text      |
| `<state>/forward.sock`               | ssh master of the port relay                                                                             | supervisor                            |                             | ssh control socket    |
| `<state>/forward-master.log`         | ssh master of the relay                                                                                  | the user                              |                             | ssh log               |
| `<state>/share/status`               | supervisor                                                                                               | nobody (see below)                    | 0644                        | JSON                  |
| `<state>/vmcp/vmcp.yaml`             | `mcp add`, `mcp remove`                                                                                  | vMCP (mounted read-only)              | 0600 (folder 0700)          | YAML                  |
| `<state>/run/pki/ca.crt`             | `mise run grpc:ca`                                                                                       | supervisor, agent-sandbox             |                             | PEM certificate       |
| `<state>/run/pki/ca.key`             | `mise run grpc:ca`                                                                                       | supervisor; agent-sandbox (root)      | 0600 (folder 0700)          | PEM key               |
| `<state>/secrets/ssh-ca`             | `mise run ssh:ca`                                                                                        | `mise run ssh:certificate:renew`      | 0600 (folder 0700)          | OpenSSH ed25519 key   |
| `<state>/ssh/ca.pub`                 | `mise run ssh:ca`                                                                                        | agent-sandbox's sshd                  | 0644 (folder 0700)          | OpenSSH public key    |
| `<state>/ssh/boiste`, `boiste.pub`   | `mise run ssh:certificate:renew`                                                                         | ssh                                   | 0600 / `ssh-keygen` default | OpenSSH ed25519 key   |
| `<state>/ssh/boiste-cert.pub`        | `mise run ssh:certificate:renew`                                                                         | ssh, `boiste ssh`                     | `ssh-keygen` default        | OpenSSH certificate   |
| `<config>/mcp.json`                  | `mise run setup:dirs`, `mcp add`, `mcp remove`                                                           | `mcp`, supervisor                     | 0600                        | JSON                  |
| `<config>/config.json`               | `registry add`, `registry remove`                                                                        | `registry`                            | 0600                        | JSON                  |
| `<config>/zot/config.json`           | `registry add`, `registry remove`, `up`                                                                  | zot                                   | 0600 (folder 0700)          | JSON                  |
| `<config>/zot/credentials.json`      | `registry refresh`, `registry add`, `registry remove`, `registry token`, `up` (if a zot file is missing) | zot                                   | 0600                        | JSON                  |
| `<config>/zot/htpasswd`              | `registry add`, `registry remove`, `up`                                                                  | zot                                   | 0600                        | text, empty           |
| `<config>/buildkit/buildkitd.toml`   | `registry add`, `registry remove`, `up`                                                                  | BuildKit (folder mounted read-only)   | 0644                        | TOML, generated       |
| `<config>/creds/<host>`              | `registry add --creds static`, `registry token`                                                          | `registry refresh`, `registry status` | 0600 (folder 0700)          | text                  |
| `~/.ssh/config.d/boiste`             | `mise run ssh:config`                                                                                    | ssh                                   | 0644                        | ssh config            |
| `<repository>/.env`                  | `mise run git:identity`, `dotfiles:set`, `dotfiles:unset`                                                | compose                               | 0600                        | `KEY="value"`         |
| `<repository>/compose.override.yaml` | the user                                                                                                 | compose, `boiste`                     |                             | YAML                  |

The `BOISTE_MCP_CONFIG`, `BOISTE_CONFIG`, `BOISTE_ZOT_DIR`, `BOISTE_BUILDKIT_DIR` and `BOISTE_CREDS_DIR` variables move `mcp.json`, `config.json`, `zot/`, `buildkit/` and `creds/` respectively.

## Inside the agent-sandbox

| Path in the container        | Source                   | Mode                          | Content                                                        |
| ---------------------------- | ------------------------ | ----------------------------- | -------------------------------------------------------------- |
| `/run/boiste`                | `<state>/share`          | read-only                     | `status`. No token. The agent-sandbox does not read this file. |
| `/etc/boiste/pki/ca.crt`     | `<state>/run/pki/ca.crt` | read-only                     | Certificate of the gRPC link's CA.                             |
| `/etc/boiste/private/ca.key` | `<state>/run/pki/ca.key` | read-only                     | The CA key. The folder is 0700, owned by root.                 |
| `/run/boiste-agent/ca.key`   | entrypoint copy          | 0600, `boiste-agent`          | The only copy readable by the agent's server.                  |
| `/run/boiste-cli`            | written by the server    | 0755 (files owned by `agent`) | `agent-cli.crt` and `agent-cli.key`.                           |
| `/etc/ssh/boiste-ca.pub`     | `<state>/ssh/ca.pub`     | read-only                     | Public half of the SSH CA.                                     |

Never in the agent-sandbox: `<state>/secrets/ssh-ca`, `<config>/zot/` (mounted only in `registry`), `<config>/buildkit/` (mounted only in `buildkit`), `<config>/creds/`, `<config>/config.json`.

## share/status

Written by the supervisor at each cycle (15 seconds) and after each `Refresh`. It contains names and states, never a credential. A write that fails is logged and the cycle continues.

```json
{
  "started": "2026-12-06T17:00:00Z",
  "updated_at": "2026-12-06T17:42:00Z",
  "sessions": 1,
  "sandbox": { "state": "running" },
  "registry": { "state": "running" },
  "vmcp": {
    "state": "running",
    "backends": [{ "name": "echo", "state": "healthy" }]
  }
}
```

| Field                             | Values                                                                                               |
| --------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `sandbox.state`, `registry.state` | `running`, `stopped`, `unknown` (docker does not answer).                                            |
| `vmcp.state`                      | `none` when no backend is linked; otherwise `running`, `stopped` or `unknown`.                       |
| `vmcp.backends[].state`           | The vMCP's health (`healthy`, `unhealthy`, `degraded`...); `unknown` when the vMCP does not give it. |
| `updated_at`                      | Changes at each write.                                                                               |

## supervisor.sock and supervisor.sock.lock

The socket is the supervisor's gRPC API. It is created with 0600. The supervisor closes any connection from a user other than its own. It has no TLS. Its path is at most 103 bytes (macOS limit): a state folder that is too long is refused at startup.

The lock is an exclusive `flock` held for the whole life of the supervisor. A second supervisor exits with `supervisor already running`. After a hard stop, the kernel releases the lock, and the next supervisor removes the socket left in place.

## supervisor.log

One line per event: `<ISO 8601 date with time zone> <message>`. Messages: [ux/supervisor.md](ux/supervisor.md).

## vmcp.yaml

Generated file. It is not edited by hand. Fixed header:

| Key                              | Value                                        |
| -------------------------------- | -------------------------------------------- |
| `name`                           | `boiste`                                     |
| `groupRef`                       | `boiste`                                     |
| `incomingAuth.type`              | `anonymous`                                  |
| `outgoingAuth.source`            | `inline`                                     |
| `aggregation.conflictResolution` | `prefix`, with `prefixFormat: "{workload}_"` |

Then one backend per `mcp.json` entry, sorted by name:

```yaml
backends:
  - name: echo
    url: "http://host.docker.internal:8200/mcp"
    transport: streamable-http
```

`transport` is `sse` for a `type: sse` entry, otherwise `streamable-http`. The file only exists if there is at least one backend. `mcp remove` of the last backend renames it to `vmcp.yaml.bak`. `incomingAuth.type: anonymous` means the vMCP requires no authentication.

## mcp.json

```json
{
  "mcpServers": {
    "echo": { "type": "http", "url": "http://host.docker.internal:8200/mcp" }
  }
}
```

`mcp add` writes `type` and `url`. The entries read may also carry `command` (ignored), `headers` (refused on a `url` entry) and `disabled` (ignored). The document's other keys are kept as they are.

## config.json

```json
{
  "version": 2,
  "registries": [
    {
      "host": "europe-west9-docker.pkg.dev",
      "prefixes": ["project/repo"],
      "creds": "gcr"
    }
  ],
  "creds": { "static": { "hosts": { "ghcr.io": {} } } }
}
```

| Field                   | Value                                                |
| ----------------------- | ---------------------------------------------------- |
| `registries[].host`     | Registry host.                                       |
| `registries[].prefixes` | Full paths (`project` or `project/repository`).      |
| `registries[].creds`    | `gcr`, `gh`, `static`, or absent (anonymous access). |
| `creds.static.hosts`    | Hosts declared with the `static` module.             |

No token is written in this file. Keys that `boiste` does not manage are kept.

## zot/config.json, zot/credentials.json and zot/htpasswd

`zot/config.json` is generated from `config.json`:

- storage in `/var/lib/registry`, with cleanup (`gc`);
- listens on `0.0.0.0:5000`;
- `htpasswd` authentication with an empty file: nobody can write;
- an access rule `anonymousPolicy: read` for each prefix (and what it contains);
- a `**` rule that is always present, with no right for anyone: an undeclared repository is refused;
- the `sync` extension in `onDemand` mode, with `credentialsFile: /etc/zot/credentials.json`.

`zot/credentials.json` maps a host to a credential:

```json
{
  "europe-west9-docker.pkg.dev": {
    "username": "oauth2accesstoken",
    "password": "<token>"
  }
}
```

User names: `oauth2accesstoken` (`gcr`), `token` (`gh` and `static`).

Only the `registry` service mounts this folder. `registry refresh` writes `credentials.json`, then updates the date of `zot/config.json`, which makes zot reread the tokens. A host that is no longer declared loses its token at the next write. `zot` refuses to start without `credentials.json`: the CLI's writes create the file, empty at minimum.

## creds/<host>

One file per `static` host: the token, followed by a newline. A file whose permissions exceed 0600 is flagged by `registry status` (`permissions too wide (chmod 600)`).

## run/pki

`ca.crt` and `ca.key`: the gRPC link's CA, created once by `mise run grpc:ca` (smallstep `step`, valid for 10 years, key without a password). It is neither in `share/` nor in the repository.

The key is 0600. `boiste` refuses it if other users can read it or if it belongs to another user.

In the agent-sandbox, the key is mounted on `/etc/boiste/private/ca.key`, in a 0700 folder owned by root. The entrypoint, which runs as root, copies it to `/run/boiste-agent/ca.key` (0600, owner `boiste-agent`). That is the only copy readable by the agent's server. The `agent` user can neither list nor open these two locations.

Why: the key signs the gRPC link's certificates. Whoever reads it can speak in the supervisor's place.

The supervisor and the agent's server each issue themselves a 6-hour certificate from the CA. These certificates stay in memory, except the agent-sandbox CLI's, written in `/run/boiste-cli`.

## SSH CA and SSH keys

| File                               | Role                                                                                                                                                       |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `<state>/secrets/ssh-ca`           | Private key of the SSH CA. No container mounts it.                                                                                                         |
| `<state>/ssh/ca.pub`               | Public half. sshd uses it as `TrustedUserCAKeys`.                                                                                                          |
| `<state>/ssh/boiste`, `boiste.pub` | The user's key.                                                                                                                                            |
| `<state>/ssh/boiste-cert.pub`      | The user's certificate: 365 days, principal `agent`, options `permit-pty`, `permit-agent-forwarding`, `permit-port-forwarding`, nothing else (`-O clear`). |

`boiste ssh` reads the certificate and never signs it. See [taches-mise.md](taches-mise.md) for the signing.

## SSH block

`~/.ssh/config.d/boiste` defines two hosts.

| Host            | Content                                                                                                                                                                                                                                                                                                                                                                                        |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `boiste`        | `HostName 127.0.0.1`, `Port <BOISTE_SSH_PORT or 2222>`, `User agent`, `IdentityFile <state>/ssh/boiste`, `CertificateFile <state>/ssh/boiste-cert.pub`, `IdentitiesOnly yes`, `ForwardAgent yes`, `StrictHostKeyChecking accept-new`, `ProxyCommand <repository>/bin/boiste ssh %h %p`, `ControlMaster auto`, `ControlPath ~/.ssh/boiste.ctl`, `ControlPersist 10m`, `ServerAliveInterval 30`. |
| `boiste-direct` | The same identity lines, without `ProxyCommand` or multiplexing. The supervisor uses it for the port relay.                                                                                                                                                                                                                                                                                    |

The block names no `IdentityAgent`. The host's SSH agent is forwarded (`ForwardAgent yes`) to sign commits and push. Not verified on Linux.

## .env

File at the repository root, 0600, ignored by git. Each line has the form `KEY="value"`. Keys: `GIT_USER_NAME`, `GIT_USER_EMAIL`, `GIT_SIGNING_KEY`, `GIT_PUSH_KEY`, `DOTFILES_REPO`, `GIT_KNOWN_HOSTS`. See [variables-d-environnement.md](variables-d-environnement.md).
