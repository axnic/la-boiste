# About the agent-sandbox

The agent-sandbox is the container where coding agents work. It has no credentials. Everything it reaches goes through a component that the owner configured on the host.

## The idea

A coding agent is useful if it acts: reading code, building, pushing, calling tools. It is risky for the same reason.

The *boiste* does not watch the agent. The *boiste* reduces what it owns.

The agent-sandbox has no `gcloud`, no GitLab token, no host Docker socket, no private key.

Each power is a separate component that the owner links: an MCP linked to the vMCP, an authorized registry prefix. What the agent can do outside of itself is what the owner has linked.

## What it contains

- An SSH server (sshd): the only entry door.
- Claude Code and development tools, installed with `mise` at the versions pinned in the `Dockerfile`: `claude`, `node`, `fzf`, `kubectl`, `gitleaks`, `rtk`, `crane`, `helm`.
- `git`, `curl`, `jq`, `zsh`.
- The `docker` client and `buildx`. `docker` talks to the agent's [Docker daemon](../composants/docker.md), never to the host's. Images are built by [buildkit](../composants/buildkit.md).
- The `boiste-agent` binary ([agent-sandbox CLI](cli-agent-sandbox.md)). Its gRPC server (`boiste-agent _ serve`) runs next to sshd, under the `boiste-agent` system user.
- The managed Claude profile, in `/etc/claude-code`: a single MCP server (the vMCP) and a `CLAUDE.md`.
- The owner's dotfiles repository, if they registered one.

The volumes and their role are in the [compose reference](../../reference/compose.md).

## Users

| User               | Role                                                                                                                    |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------- |
| `root`             | the entrypoint and sshd                                                                                                 |
| `agent` (uid 1000) | the login user. Its shell is zsh. It owns `~/work` and `~/.claude`                                                      |
| `boiste-agent`     | system user, no shell. It runs `boiste-agent _ serve`. Its only capability is `CHOWN`: it gives the CLI its certificate |

## Container rights

| Setting         | Value                                                                                                                         |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `cap_drop`      | `ALL`                                                                                                                         |
| `cap_add`       | `CHOWN`, `DAC_OVERRIDE`, `SETUID`, `SETGID`, `SYS_CHROOT`, `KILL`, `AUDIT_WRITE`, `FOWNER`: what sshd and the entrypoint need |
| `security_opt`  | `no-new-privileges:true`                                                                                                      |
| network         | that of `guard` (`network_mode: service:guard`)                                                                               |
| published ports | none (`guard` publishes)                                                                                                      |
| `NET_ADMIN`     | absent: it cannot remove the `guard` rule                                                                                     |

## How you get in

SSH access is by certificate only, on the host loopback.

- sshd has no `authorized_keys` (`AuthorizedKeysFile none`).
- sshd only trusts the host's SSH CA (`TrustedUserCAKeys /etc/ssh/boiste-ca.pub`).
- Only the `agent` user can log in (`AllowUsers agent`). Root is refused. Passwords are refused.
- The agent-sandbox only receives the public half of the CA, read-only.
- The certificate lasts 365 days. `boiste ssh` checks it. `mise run ssh:certificate:renew` renews it.
- Agent forwarding (`AllowAgentForwarding`) and TCP port forwarding (`AllowTcpForwarding`) are allowed. The port relay needs them.

The port is published by [guard](../composants/guard.md), not by the agent-sandbox.

## Signed commits and `git push`

Signed commits and `git push` go through the host SSH agent, forwarded in the connection. The agent-sandbox stores no private key.

As long as a session is open, any process of the agent-sandbox can ask this agent for a signature. The protection is the confirmation of each signature by the host SSH agent. Keep it enabled on your keys.

The ssh block does not name an agent. ssh uses the one in `$SSH_AUTH_SOCK` and forwards it (`ForwardAgent yes`). A key must therefore be loaded in the host SSH agent (`ssh-add -L`).

A fixed link, `~/.ssh/agent.sock`, points to the agent of the open session (the `/etc/ssh/sshrc` file maintains it). Processes that live longer than a session use it. This link contains no key. It is dead when the connection that created it closes, until the next connection.

The git identity comes from the repository's `.env` file, written by `mise run git:identity`:

| Variable                          | Effect in the agent-sandbox                                                                                                                            |
| --------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GIT_USER_NAME`, `GIT_USER_EMAIL` | commit author                                                                                                                                          |
| `GIT_SIGNING_KEY`                 | public key that signs commits. Without it, commits are not signed                                                                                      |
| `GIT_PUSH_KEY`                    | public key for push. If it is empty or equal to the signing key, ssh takes the keys of the forwarded agent. Otherwise, `git push` only offers this key |

These are public keys. The git file is rewritten at every startup (`~/.config/git/config`).

## Startup

At startup, the entrypoint (root) does, in order:

1. gives `~/work`, `~/.claude` and the folders of `BOISTE_CLIENT_DIRS` to the `agent` user;
2. keeps the sshd host key on the `ssh-hostkeys` volume and prepares the environment of ssh sessions;
3. restores the `machine-id` kept on that volume;
4. writes the git configuration;
5. creates the `buildx` builder `boiste`;
6. copies the gRPC CA key for `boiste-agent`;
7. starts `boiste-agent _ serve` in the background;
8. starts sshd in the foreground.

A preparation step that fails does not stop the startup.

The container health check verifies that sshd is listening and that a default route exists.

## The shell and dotfiles

The login shell is zsh. The image provides a minimal configuration: `/etc/zsh/zshenv`, `/etc/zsh/zshrc` (PATH, `mise`, history, prompt) and an empty `~/.zshrc`. The `zshrc` displays the `boiste-agent motd` banner on every interactive session.

A dotfiles repository is imported **at image build time**, not at startup. The `DOTFILES_REPO` variable of the `.env` file designates it. The repository is cloned by `mise bootstrap --only dotfiles,tools`: its files are deployed and its tools installed. A private repository over ssh is cloned by the host SSH agent, forwarded at build time. See [Apply dotfiles](../../how-to/dotfiles.md).

## What it does not do, and why

- It holds no credentials. This is its central property.
- It cannot remove the [guard](../composants/guard.md) rule.
- It does not filter its egress: the internet and the local network stay open. Only the address of `host.docker.internal` is closed.
- It pushes no image: no registry credentials, and [registry](../composants/registry.md) refuses writes.
- It does not shut itself down. The [supervisor](../composants/superviseur.md) does.
- No control command exists in its image.

## What it can reach

```mermaid
flowchart LR
  sandbox["agent-sandbox"]
  vmcp["vmcp:4483 (no authentication)"]
  registry["registry:5000 (read)"]
  buildkit["buildkit:1234"]
  net["internet and local network"]
  hostlo["host.docker.internal (loopback of the host)"]
  sshagent["SSH agent of the host (during a session)"]
  sandbox --> vmcp
  sandbox --> registry
  sandbox --> buildkit
  sandbox --> net
  sandbox -.->|"signing, push"| sshagent
  sandbox -.->|"refused by guard"| hostlo
```

- It reaches the vMCP, without authentication. It reaches the linked MCPs through this path only.
- It reads the registry prefixes declared through `registry:5000`, without a token.
- It builds through `buildkit:1234`.
- It reaches the internet and the local network.
- It does not reach `host.docker.internal`: the `guard` rule refuses it.
- A host service bound to `0.0.0.0` stays reachable through the host IP on the local network.

## What stops when idle

The whole stack stops: `agent-sandbox`, `vmcp`, `guard`, `registry` and `buildkit`. See [About the supervisor](../composants/superviseur.md).

## Portability

The code targets macOS and Linux. `guard` resolves `host.docker.internal` at startup. The `registry` image is multi-architecture. The SSH agent is the one in `$SSH_AUTH_SOCK`. None of this is verified on a real Linux.

## Going further

- [About guard](../composants/guard.md), [vMCP](../composants/vmcp.md), [registry](../composants/registry.md), [buildkit](../composants/buildkit.md), [the supervisor](../composants/superviseur.md)
- [About the two CLIs](cli.md)
- [Overview](../fonctionnement.md) and [Interactions between components](../interactions.md)
- Reference: [compose](../../reference/compose.md), [state files](../../reference/fichiers-d-etat.md)
- Guide: [Expose your MCPs to the agent-sandbox](../../how-to/mcp.md)
- Tutorial: [First start](../../tutorial/premier-demarrage.md)
