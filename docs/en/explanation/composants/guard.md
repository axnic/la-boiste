# About guard

`guard` (compose service `guard`) owns the agent-sandbox network and closes off its access to the host loopback.

## The problem

The owner's MCPs listen on the host loopback. The agent-sandbox reaches the host through `host.docker.internal`.

Without a safeguard, the agent could call a local host service directly. It would bypass the vMCP, which must be the only path to those tools.

`guard` closes that path.

## What it is

A minimal container: a Debian image with `iptables`. At startup, it follows this path:

```mermaid
flowchart TD
  start["start"] --> clean["clears its ready signal"]
  clean --> resolve["resolves host.docker.internal"]
  resolve --> ok{"address found?"}
  ok -->|"no"| stop["stops, with no rule and no ready signal"]
  ok -->|"yes"| rule["sets the REJECT rule towards this address<br/>(iptables -I OUTPUT -d address -j REJECT)"]
  rule --> ready["signals that it is ready"]
  ready --> wait["waits (sleep infinity)"]
```

The address is not fixed. It is `0.250.250.254` with Docker Desktop. Under Linux, it is the address Docker gives to `host-gateway`.

The container hostname is `la-boiste`. The agent-sandbox sees it, because it shares the `guard` network.

## Why a dedicated container that shares its network

A rule set by the agent-sandbox itself is worthless: it could remove it.

Here, `agent-sandbox` has no network of its own. It uses that of `guard` (`network_mode: service:guard`). It has no published port and no `NET_ADMIN` capability. It cannot touch the rule.

The startup order is enforced by compose. `agent-sandbox` waits for the `guard` health check to succeed. This check verifies that `guard` has signaled that it is ready. It runs every 2 seconds, 30 tries at most. No request from the agent-sandbox goes out before the rule is in place.

If `guard` restarts without `agent-sandbox`, the rule is set again. The agent-sandbox then has no network route until it is restarted. Its own health check detects it: it checks sshd and a default route.

## The rights of `guard`

| Setting        | Value                    | Reason                                                 |
| -------------- | ------------------------ | ------------------------------------------------------ |
| `user`         | `0:0` (root)             | `iptables` requires it                                 |
| `cap_drop`     | `ALL`                    | no default capability                                  |
| `cap_add`      | `NET_ADMIN`              | set the `REJECT` rule: it is the only capability added |
| `security_opt` | `no-new-privileges:true` | no privilege escalation                                |
| `init`         | `true`                   | responds to signals                                    |
| `restart`      | `unless-stopped`         |                                                        |

`NET_ADMIN` is the only reason this container exists. It is given to `guard`, which neither reads nor transforms traffic, and never to the agent-sandbox.

## Published ports

`guard` publishes two ports, both on the host loopback:

| Host port                                     | To                                | Use                                        |
| --------------------------------------------- | --------------------------------- | ------------------------------------------ |
| `127.0.0.1:2222` (variable `BOISTE_SSH_PORT`) | port 22: agent-sandbox sshd       | SSH connection                             |
| `127.0.0.1:4484`                              | port 4484: `la-boiste-agent _ serve` | the supervisor queries the agent over mTLS |

Nothing else of the agent-sandbox is published.

## What `guard` does not cover

The boundary is narrow.

- It only filters the address of `host.docker.internal`. The internet and the local network stay reachable from the agent-sandbox. There is no egress filtering.
- It does not protect against a host service bound to `0.0.0.0`. Such a service stays reachable through the host IP on the local network. Linked MCPs must therefore listen on `127.0.0.1`. See [Expose your MCPs](../../how-to/mcp.md).
- It only covers `agent-sandbox`. `vmcp`, `registry` and `buildkit` are not in its network namespace. The rule does not apply to them, nor to the build steps of `buildkit`. The agent Docker daemon has its own guard, a second instance of this image: see [About docker](docker.md).
- It neither reads nor transforms traffic. It keeps no volume and no secret.

## Portability

Resolving the address at startup covers Docker Desktop and Linux. The Linux path is provided for by the code. It is not verified on a real Linux.

## How it fits together

```mermaid
flowchart LR
  host["host 127.0.0.1:2222"] --> guard["guard :22"] --> sshd["sshd (agent-sandbox, same network)"]
  sandbox["agent-sandbox"] -->|"internet, local network"| pass["passes"]
  sandbox -->|"address of host.docker.internal"| reject["REJECT (guard rule)"]
```

## Going further

- [About the agent-sandbox](../lieux/agent-sandbox.md)
- [About vMCP](vmcp.md): the only path to the host MCPs
- [Overview](../fonctionnement.md)
- Guide: [Expose your MCPs to the agent-sandbox](../../how-to/mcp.md)
- Reference: [compose](../../reference/compose.md)
