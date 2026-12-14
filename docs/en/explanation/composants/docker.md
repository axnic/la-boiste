# About docker

`docker` (compose service `docker`) runs a rootless Docker daemon in a container. The agent-sandbox starts its own containers there, through the `DOCKER_HOST` socket. `docker-guard` owns its network and closes off access to the host.

## The problem

The agent must be able to start containers: test an image, run a database, build with a tool that requires a daemon. The host Docker socket would give it the whole host. Such a socket is root access to the workstation.

`docker` gives the agent a daemon of its own, separate from the host's. It has no host mount and no published port. Its containers see neither the host socket nor the services of the stack.

## What it is

Two containers, in the same network namespace:

- `docker-guard`: the [guard](guard.md) image. It owns the network namespace, sets the `REJECT` rule toward `host.docker.internal`, then signals that it is ready.
- `docker`: the `docker:28-dind-rootless` image, pinned by digest. Its daemon runs without root. It joins the network namespace of `docker-guard` (`network_mode: service:docker-guard`), and starts only once the rule is in place.

The daemon socket lives in the `docker-sock` volume. It belongs to uid 1000, the `agent` user. Only the agent-sandbox mounts it, on `/run/boiste-docker`, with `DOCKER_HOST` pointing at it.

```mermaid
flowchart LR
  guard["docker-guard<br/>(owns the netns, REJECT rule)"] -->|"shared netns"| daemon["docker<br/>(rootless daemon)"]
  daemon -->|"nested containers"| nested["containers of the agent"]
  sandbox["agent-sandbox"] -->|"socket in docker-sock"| daemon
  nested -.->|"host.docker.internal: REJECT"| host["host"]
```

## What the rule covers

The `docker-guard` rule sets two `REJECT` rules toward the address of `host.docker.internal`: one on `OUTPUT`, for the daemon itself, and one on `FORWARD`, for the nested containers. The traffic of nested containers goes through `FORWARD`, not `OUTPUT`. A rule on `OUTPUT` alone would therefore let those containers through.

Verified with Docker Desktop (macOS): a nested container on the default network, or with `--network host`, no longer reaches the host at this address. Neither does the daemon. Without the rule, both reach it.

## Why elevated privileges

The rootless daemon does not run without these settings. Each one has a reason.

| Setting             | Value          | Reason                                                                                            |
| ------------------- | -------------- | ------------------------------------------------------------------------------------------------- |
| `seccomp`           | `unconfined`   | the daemon creates user namespaces, which the default profile blocks                              |
| `apparmor`          | `unconfined`   | same reason                                                                                       |
| `systempaths`       | `unconfined`   | without it, `/proc` stays masked in the daemon, and mounting `/proc` for a nested container fails |
| `devices`           | `/dev/net/tun` | rootlesskit creates a `tap0` interface for the daemon network                                     |
| `no-new-privileges` | absent         | rootlesskit runs `newuidmap`, a setuid binary, which this option prevents                         |
| `cap_drop`          | absent         | the daemon keeps Docker's default capabilities                                                    |
| `privileged`        | never          | not needed: the settings above are enough                                                         |

`docker-guard` keeps its own profile: `cap_drop: ALL`, `cap_add: NET_ADMIN` only, `no-new-privileges`.

## What this opens up

These settings weaken the daemon's isolation, compared with a daemon without extended privileges.

- A nested container escapes its namespace through a kernel or daemon flaw. It then ends up in the `docker` container, with its default capabilities. The `docker` container has no host mount and no published port, but it is not a kernel sandbox.
- Under Docker Desktop, the daemon runs in Docker's Linux VM, not on macOS. A daemon flaw affects the VM, not the workstation directly. Under Linux, the rootless daemon stays non-root on the host, but the kernel stays shared.
- Nested containers reach the internet and the local network. Only the address of `host.docker.internal` is rejected.
- Pulled images are in the `docker-data` volume. They survive a recreation of the container, but a `la-boiste down -v` deletes them.

The choice is accepted: the agent needs containers, and this daemon is the least risky route we found. The host socket is never mounted.

## What is not verified

- The Linux path has not been tested on a real Linux. The daemon and the rule were verified with Docker Desktop only.
- The settings are those of the `docker:28-dind-rootless` image at the given digest. Another version may require other settings.
- The isolation test reproduces the compose topology with `docker run`, not the full stack.

## Going further

- [About guard](guard.md): the same image, for the agent-sandbox
- [About the agent-sandbox](../lieux/agent-sandbox.md)
- [Overview](../fonctionnement.md)
- Reference: [compose](../../reference/compose.md)
