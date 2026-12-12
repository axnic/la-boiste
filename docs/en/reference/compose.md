# Reference: compose.yaml

This page describes the `compose.yaml` file at the root of the repository: the project, the network, the eight services, their rights, their volumes and their ports.

Compose is the `docker compose` tool, which starts several containers from one file. The supervisor and `boiste up` always call it with `-f <repository>/compose.yaml`, and add `-f compose.override.yaml` if that file exists next to it.

Related pages: [environment variables](variables-d-environnement.md), [files read and written](fichiers-d-etat.md), [the agent-sandbox](../explanation/lieux/agent-sandbox.md), [guard](../explanation/composants/guard.md), [Docker](../explanation/composants/docker.md), [BuildKit](../explanation/composants/buildkit.md), [registry](../explanation/composants/registry.md), [vMCP](../explanation/composants/vmcp.md).

## Project and network

| Item                  | Value                                                                                   |
| --------------------- | --------------------------------------------------------------------------------------- |
| Project name          | `${BOISTE_PROJECT:-boiste}`. Containers, volumes and images follow this name.           |
| `default` network     | Named `${BOISTE_PROJECT:-boiste}`. The name is fixed so that no other project takes it. |
| agent-sandbox network | No network of its own: `network_mode: service:guard`. It shares the network of `guard`. |

## Services

| Service         | Image                                                                       | Restart          | Depends on                                                  |
| --------------- | --------------------------------------------------------------------------- | ---------------- | ----------------------------------------------------------- |
| `guard`         | built from `images/guard`                                                   | `unless-stopped` | nothing                                                     |
| `agent-sandbox` | built from `images/agent-sandbox/Dockerfile` (context: the repository root) | `unless-stopped` | `guard` (healthy), `buildkit` (started), `docker` (healthy) |
| `mcp-boiste`    | built from `images/mcp-boiste` (context: the repository root)               | `unless-stopped` | nothing                                                     |
| `vmcp`          | built from `images/vmcp`                                                    | `unless-stopped` | nothing                                                     |
| `registry`      | `ghcr.io/project-zot/zot:v2.1.23` (pinned by digest)                        | `unless-stopped` | nothing                                                     |
| `buildkit`      | `moby/buildkit:v0.35.1-rootless` (pinned by digest)                         | `unless-stopped` | nothing                                                     |
| `docker-guard`  | built from `images/guard`                                                   | `unless-stopped` | nothing                                                     |
| `docker`        | `docker:28-dind-rootless` (pinned by digest), built from `images/docker`    | `unless-stopped` | `docker-guard` (healthy)                                    |

Services that `boiste up` and the supervisor start:

- `guard`;
- `agent-sandbox`;
- `registry`;
- `buildkit`;
- `docker` and `docker-guard`;
- `vmcp`, only if `<state>/vmcp/vmcp.yaml` exists.

The supervisor names them all in the compose command, for `up` as for a wake-up through `ssh`.

### guard

| Key             | Value                                                                                                 |
| --------------- | ----------------------------------------------------------------------------------------------------- |
| Machine name    | `boiste`                                                                                              |
| User            | `0:0`, with `init: true`                                                                              |
| Capabilities    | `cap_drop: [ALL]`, `cap_add: [NET_ADMIN]`                                                             |
| `security_opt`  | `no-new-privileges:true`                                                                              |
| `extra_hosts`   | `host.docker.internal:host-gateway`                                                                   |
| Published ports | `127.0.0.1:${BOISTE_SSH_PORT:-2222}:22` (sshd) and `127.0.0.1:4484:4484` (`boiste-agent` gRPC server) |
| Health check    | `test -f /run/guard.ready`, every 2 s, timeout 3 s, 30 attempts                                       |

Why `NET_ADMIN`: guard sets the rule `iptables -I OUTPUT -d <address> -j REJECT`. `<address>` is the address of `host.docker.internal` in the container, resolved at startup. This rule denies the agent-sandbox access to the host's loopback. The `/run/guard.ready` file is only written once the rule is in place, so the agent-sandbox always starts after the rule. If `host.docker.internal` does not resolve, guard exits with an error without setting any rule.

The address is `0.250.250.254` with Docker Desktop, and the address that Docker gives to `host-gateway` on Linux. Not verified on a real Linux.

### agent-sandbox

| Key                       | Value                                                                                                                                    |
| ------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| Network                   | `service:guard`: no port of its own, no `NET_ADMIN`. It cannot remove guard's rule.                                                      |
| Capabilities              | `cap_drop: [ALL]`, `cap_add: [CHOWN, DAC_OVERRIDE, SETUID, SETGID, SYS_CHROOT, KILL, AUDIT_WRITE, FOWNER]` (eight capabilities)          |
| `security_opt`            | `no-new-privileges:true`                                                                                                                 |
| Health check (Dockerfile) | sshd answers on `127.0.0.1:22` and a default route exists. Every 30 s, timeout 3 s.                                                      |
| Build arguments           | `GIT_KNOWN_HOSTS`, `DOTFILES_REPO`, `DOTFILES_STAMP`, and `ssh: default` (the host's SSH agent, to clone a private dotfiles repository). |
| Login user                | `agent` (uid 1000), zsh shell. Login by SSH certificate only.                                                                            |
| Server user               | `boiste-agent`, a system user without a shell, which runs `boiste-agent _ serve`.                                                        |

What the agent-sandbox does not have: no registry credentials (it cannot push anything), no direct access to the host's loopback, no port published by itself, no private SSH CA key. It keeps access to the internet and to the local network.

Container environment variables:

| Variable          | Value                                                               |
| ----------------- | ------------------------------------------------------------------- |
| `BOISTE_INSIDE`   | `1`                                                                 |
| `GIT_SIGNING_KEY` | Read from `.env`. Empty: commits are not signed.                    |
| `GIT_USER_NAME`   | Read from `.env`.                                                   |
| `GIT_USER_EMAIL`  | Read from `.env`.                                                   |
| `GIT_PUSH_KEY`    | Read from `.env`. Empty: ssh takes the keys of the forwarded agent. |

At each startup, the entrypoint rewrites `~/.config/git/config` with these values:

- the name and the email, if given;
- the signing settings (`gpg.format ssh`, `commit.gpgsign`, `tag.gpgsign`, `allowed_signers`) only if `GIT_SIGNING_KEY` is given;
- `core.sshCommand` with the `~/.ssh/boiste-push.pub` key only if `GIT_PUSH_KEY` is given and differs from `GIT_SIGNING_KEY`.

Volumes and mounts:

| Source                   | Target                       | Mode      |
| ------------------------ | ---------------------------- | --------- |
| `agent-work` (volume)    | `/home/agent/work`           | write     |
| `claude-home` (volume)   | `/home/agent/.claude`        | write     |
| `ssh-hostkeys` (volume)  | `/etc/ssh/keys`              | write     |
| `<state>/run/pki/ca.crt` | `/etc/boiste/pki/ca.crt`     | read-only |
| `<state>/run/pki/ca.key` | `/etc/boiste/private/ca.key` | read-only |
| `<state>/share`          | `/run/boiste`                | read-only |
| `<state>/ssh/ca.pub`     | `/etc/ssh/boiste-ca.pub`     | read-only |

The `ca.crt` and `ca.key` mounts have `create_host_path: false`: a missing file stops `up` instead of creating a folder in its place. The `ca.key` key is mounted alone, in a folder that only root can open. Details: [fichiers-d-etat.md](fichiers-d-etat.md#runpki).

The `ssh-hostkeys` volume keeps sshd's host key and `/etc/machine-id`.

### vmcp

| Key             | Value                                                                      |
| --------------- | -------------------------------------------------------------------------- |
| Command         | `thv vmcp serve --config /etc/boiste/vmcp.yaml --host 0.0.0.0 --port 4483` |
| Capabilities    | `cap_drop: [ALL]`                                                          |
| `security_opt`  | `no-new-privileges:true`                                                   |
| `extra_hosts`   | `host.docker.internal:host-gateway` (to reach the host's MCP servers)      |
| Published ports | none                                                                       |
| Volume          | `<state>/vmcp` to `/etc/boiste`, read-only                                 |

The vMCP has no authentication: `incomingAuth.type` is `anonymous` in `vmcp.yaml`. Any process in the agent-sandbox can call it. Only the compose network leads to it, because no port is published.

### registry

| Key                 | Value                                                                                                                                 |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| Port                | `5000`, no published port                                                                                                             |
| Volumes             | `registry-data` to `/var/lib/registry`; `BOISTE_ZOT_DIR` (default `<config>/zot`) to `/etc/zot`, read-only, `create_host_path: false` |
| Docker health check | none. The agent probes zot over HTTP (`status` and banner), the supervisor reads the container state.                                 |

`registry` is the only service that mounts the tokens (`credentials.json`). The whole folder is mounted: a mounted file would keep the old file after an atomic rename.

### buildkit

| Key             | Value                                                                                                                                                                                       |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Command         | `--addr tcp://0.0.0.0:1234 --oci-worker-no-process-sandbox --config /etc/buildkit/buildkitd.toml`                                                                                           |
| `security_opt`  | `seccomp=unconfined`, `apparmor=unconfined`                                                                                                                                                 |
| Volumes         | `buildkit-cache` to `/home/user/.local/share/buildkit`; `${BOISTE_BUILDKIT_DIR:-<config>/buildkit}` to `/etc/buildkit`, read-only (folder generated by `boiste`, contains `buildkitd.toml`) |
| Published ports | none                                                                                                                                                                                        |

Why `seccomp` and `apparmor` are disabled: rootless BuildKit needs to create user namespaces, which Docker's default profile blocks. This service has no `cap_drop`: it keeps Docker's default capabilities. `buildkitd.toml` declares `registry:5000` as plain HTTP.

## Ports

| Host                                 | Service | Container port                    |
| ------------------------------------ | ------- | --------------------------------- |
| `127.0.0.1:2222` (`BOISTE_SSH_PORT`) | `guard` | 22 (agent-sandbox's sshd)         |
| `127.0.0.1:4484`                     | `guard` | 4484 (`boiste-agent` gRPC server) |

On the compose network only: `vmcp:4483`, `registry:5000`, `buildkit:1234`.

## Named volumes

`registry-data`, `agent-work`, `claude-home`, `ssh-hostkeys`, `buildkit-cache`, `docker-sock`, `docker-data`, plus those of a `compose.override.yaml`. `boiste down` removes no volume.

## compose.override.yaml

A `compose.override.yaml` file placed next to `compose.yaml` is added to it. Compose reads it by itself when no `-f` is given, and `boiste` adds it to its calls. Git ignores it. A client puts its volumes and variables for `agent-sandbox` in it.

| Variable                  | Effect                                                                              |
| ------------------------- | ----------------------------------------------------------------------------------- |
| `BOISTE_CLIENT_DIRS`      | List (space-separated) of folders that the entrypoint creates and gives to `agent`. |
| `BOISTE_RELAY_IGNORE_EXE` | `find -lname` pattern of the executables whose listeners are not relayed.           |

Full example: `override/` (an overlay for a client).

## Variables read by compose

| Variable                                                             | Effect                                                                                                          | Default                                               |
| -------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- |
| `BOISTE_PROJECT`                                                     | Name of the project and of the network.                                                                         | `boiste`                                              |
| `BOISTE_STATE`                                                       | Mounted state folder.                                                                                           | `${XDG_STATE_HOME:-${HOME}/.local/state}/boiste`      |
| `BOISTE_ZOT_DIR`                                                     | zot folder.                                                                                                     | `${XDG_CONFIG_HOME:-${HOME}/.config}/boiste/zot`      |
| `BOISTE_BUILDKIT_DIR`                                                | Folder of `buildkitd.toml`, mounted in `buildkit`.                                                              | `${XDG_CONFIG_HOME:-${HOME}/.config}/boiste/buildkit` |
| `BOISTE_VMCP_IMAGE`                                                  | Name of the `vmcp` service's image.                                                                             | `boiste-vmcp:0.68.0`                                  |
| `XDG_STATE_HOME`, `XDG_CONFIG_HOME`, `HOME`                          | Used to compute the defaults above when `BOISTE_STATE`, `BOISTE_ZOT_DIR` and `BOISTE_BUILDKIT_DIR` are not set. | see these variables                                   |
| `BOISTE_SSH_PORT`                                                    | Port published by `guard` for sshd.                                                                             | `2222`                                                |
| `GIT_USER_NAME`, `GIT_USER_EMAIL`, `GIT_SIGNING_KEY`, `GIT_PUSH_KEY` | The agent-sandbox's git identity.                                                                               | empty                                                 |
| `GIT_KNOWN_HOSTS`, `DOTFILES_REPO`, `DOTFILES_STAMP`                 | Build arguments of the agent-sandbox image.                                                                     | empty                                                 |

`BOISTE_IDLE_MINUTES` is not read by compose: the supervisor reads it.
