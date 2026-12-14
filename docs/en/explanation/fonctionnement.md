# The *la-boiste* overview

This page gives the overview: what the components are, who owns what, how a command reaches the agent-sandbox, and what remains when everything stops.

## The principle: the agent holds nothing, the host decides

A coding agent is useful because it acts. It is risky for the same reason.

The *la-boiste* does not watch what the agent does. The *la-boiste* reduces what the agent owns.

The agent-sandbox therefore has:

- no host Docker socket;
- no registry token;
- no private key;
- no `gcloud` configuration.

Each power is a separate component. The owner connects it themselves, from the host:

- an MCP server, connected to the vMCP;
- a registry prefix, declared in zot;
- an SSH certificate, signed by the host.

What the agent can do outside the stack is what the owner has connected. Nothing else.

One limit is known. The stack does not filter its network egress. The internet and the local network remain reachable. Only the address of `host.docker.internal` (the host loopback) is closed. See [About guard](composants/guard.md).

## Two places, two binaries

The system has two places.

- The **host** is the owner's machine (macOS or Linux). It carries the `la-boiste` binary, the supervisor, Docker, the owner's MCPs, their tokens and their SSH agent.
- The **stack** is the set of containers of the `la-boiste` compose project. It contains `guard`, `agent-sandbox`, `vmcp`, `registry`, `buildkit`, `docker` and `docker-guard`.

The word "agent-sandbox" means the container where the agent works. The word "stack" means all the containers.

Each place has its binary:

| Binary                              | Place         | Role                                            |
| ----------------------------------- | ------------- | ----------------------------------------------- |
| `la-boiste` (`cmd/la-boiste`)             | host          | drives Docker, the configuration and the tokens |
| `la-boiste-agent` (`cmd/la-boiste-agent`) | agent-sandbox | observes: state, banner, gRPC server            |

The agent-sandbox image contains only `la-boiste-agent`. No control command exists there. See [About the two CLIs](lieux/cli.md).

## The components

```mermaid
flowchart LR
  subgraph HOST ["Host"]
    cli["la-boiste (CLI)"]
    sup["supervisor<br/>(detached process)"]
    docker["Docker / docker compose"]
    mcpHote["MCP servers of the owner<br/>(127.0.0.1)"]
    sshAgent["SSH agent"]
  end
  subgraph STACK ["la-boiste compose stack"]
    guard["guard"]
    sandbox["agent-sandbox"]
    vmcp["vmcp"]
    registry["registry (zot)"]
    buildkit["buildkit"]
  end
  cli -->|"gRPC, Unix socket"| sup
  cli --> docker
  sup --> docker
  docker --> STACK
  guard ---|"shares its network"| sandbox
  sandbox -->|"http://vmcp:4483/mcp"| vmcp
  vmcp -->|"host.docker.internal"| mcpHote
  sandbox -->|"registry:5000"| registry
  sandbox -->|"tcp://buildkit:1234"| buildkit
  buildkit -->|"registry:5000"| registry
  sshAgent -.->|"forwarded by ssh"| sandbox
```

| Component       | Where     | Role in one line                                                                    |
| --------------- | --------- | ----------------------------------------------------------------------------------- |
| `la-boiste`        | host      | the only CLI that acts                                                              |
| supervisor      | host      | starts the stack on demand, stops it when idle, reports the state, relays the ports |
| `guard`         | container | owns the agent-sandbox network, denies the host loopback, publishes the ports       |
| `agent-sandbox` | container | sshd, Claude Code, the tools, `la-boiste-agent`                                        |
| `vmcp`          | container | a single MCP access point                                                           |
| `registry`      | container | zot: reads external registries, with no token on the agent side                     |
| `buildkit`      | container | builds images, with no Docker socket                                                |

The supervisor is not a container. It is a host process, started by `la-boiste ssh`, `la-boiste wake` or `la-boiste up`. See [About the supervisor](composants/superviseur.md).

The *la-boiste* does not start the owner's MCPs. The *la-boiste* connects their URL to the vMCP and shows their state.

## Who owns what

The diagram shows, for each component, its volumes, its files and its users.

```mermaid
erDiagram
  HOST ||--|| SUPERVISOR : "starts, detached"
  HOST ||--|| STATE_DIR : "owns"
  HOST ||--|| CONFIG_DIR : "owns"
  SUPERVISOR ||--|| SUPERVISOR_SOCKET : "listens on"
  STATE_DIR ||--|| SUPERVISOR_SOCKET : "contains"
  STATE_DIR ||--|| GRPC_CA : "contains (run/pki)"
  STATE_DIR ||--|| SSH_CA : "contains (secrets, ssh)"
  STATE_DIR ||--|| SHARE_DIR : "contains (share)"
  STATE_DIR ||--|| VMCP_DIR : "contains (vmcp)"
  CONFIG_DIR ||--|| MCP_JSON : "contains"
  CONFIG_DIR ||--|| CONFIG_JSON : "contains"
  CONFIG_DIR ||--|| ZOT_DIR : "contains (zot)"
  CONFIG_DIR ||--|| BUILDKIT_DIR : "contains (buildkit)"
  CONFIG_DIR ||--|| CREDS_DIR : "contains (creds)"
  GUARD ||--|| AGENT_SANDBOX : "shares its network with"
  GUARD ||--o{ PUBLISHED_PORT : "publishes"
  AGENT_SANDBOX ||--o{ VOLUME : "mounts"
  AGENT_SANDBOX ||--o{ USER : "runs"
  AGENT_SANDBOX }o--|| GRPC_CA : "mounts ca.crt, and ca.key for root only"
  AGENT_SANDBOX }o--|| SHARE_DIR : "mounts read-only"
  AGENT_SANDBOX }o--|| SSH_CA : "mounts ca.pub read-only"
  VMCP }o--|| VMCP_DIR : "mounts read-only"
  REGISTRY }o--|| ZOT_DIR : "mounts read-only, alone"
  REGISTRY ||--|| VOLUME : "registry-data"
  BUILDKIT }o--|| BUILDKIT_DIR : "mounts read-only"
  BUILDKIT ||--|| VOLUME : "buildkit-cache"

  PUBLISHED_PORT {
    string ssh "127.0.0.1:2222 to 22"
    string agent "127.0.0.1:4484 to 4484"
  }
  USER {
    string root "entrypoint and sshd"
    string agent "uid 1000, zsh shell, login"
    string boiste_agent "system, no shell, gRPC server"
  }
  VOLUME {
    string agent_work "repositories of the agent"
    string claude_home "Claude login and settings"
    string ssh_hostkeys "sshd host key, machine-id"
  }
  SSH_CA {
    string ssh_ca "private key, host only, 0600"
    string ca_pub "public half, mounted in the agent-sandbox"
  }
  GRPC_CA {
    string ca_crt "certificate, mounted"
    string ca_key "key, 0600, never readable by agent"
  }
```

The diagram reads as follows:

- The SSH CA key never leaves the host. No container mounts it.
- The gRPC CA key is mounted alone, in a folder that only root can open. The entrypoint makes a copy of it for the `la-boiste-agent` user. The `agent` user never reads it.
- Only the `registry` container mounts the zot folder, where the tokens are.
- The `static` tokens (`creds/`) are mounted nowhere.
- The `share/` folder contains no token. It contains the state written by the supervisor.

The exact paths, modes and formats are in the [state files reference](../reference/fichiers-d-etat.md) and the [compose reference](../reference/compose.md).

## How a command reaches the agent-sandbox

A `la-boiste` command never starts a shell in the agent-sandbox. It goes through the supervisor, or through ssh. The supervisor only reads the container state with a few `docker compose exec` commands (network listeners, vMCP health).

```mermaid
flowchart TD
  subgraph HOST ["Host"]
    cmd["la-boiste up, down, status, mcp, registry, wake"]
    sshc["ssh la-boiste"]
    proxy["la-boiste ssh (ProxyCommand)"]
    sup["supervisor"]
    comp["docker compose"]
  end
  subgraph STACK ["Compose stack"]
    guard["guard (127.0.0.1:2222)"]
    sshd["sshd (agent-sandbox)"]
    agentSrv["la-boiste-agent _ serve<br/>(agent-sandbox, port 4484)"]
  end
  cmd -->|"gRPC, Unix socket, 0600"| sup
  sshc --> proxy
  proxy -->|"opens a session"| sup
  proxy -->|"relays the bytes"| guard
  guard --> sshd
  sup -->|"up, stop, ps, exec"| comp
  comp --> STACK
  sup -->|"gRPC mTLS, 127.0.0.1:4484"| guard
  guard --> agentSrv
```

Three paths exist:

| Path                                     | Use                                                                                                                |
| ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| supervisor Unix socket (gRPC, mode 0600) | `up`, `down`, `status`, `wake`, `mcp`, `registry`, `ssh`                                                           |
| `docker compose`                         | the supervisor starts, stops and queries the containers; `down` without a supervisor stops the containers directly |
| gRPC over mTLS on `127.0.0.1:4484`       | the supervisor queries `la-boiste-agent`                                                                              |

The detail of each flow is in [Component interactions](interactions.md).

## How ports and the registry flow

```mermaid
flowchart LR
  subgraph HOST ["Host"]
    navigateur["browser, tools<br/>127.0.0.1:PORT"]
    sup["supervisor<br/>(ssh master, forward.sock)"]
    cfg["config.json, zot/"]
  end
  subgraph STACK ["Stack"]
    dev["dev server of the agent<br/>127.0.0.1:PORT"]
    sandbox["agent-sandbox"]
    zot["registry (zot)"]
    bk["buildkit"]
  end
  ext["external registries"]
  navigateur --> sup
  sup -->|"ssh -L to la-boiste-direct"| dev
  cfg -->|"mounted read-only"| zot
  sandbox -->|"registry:5000, read"| zot
  bk -->|"registry:5000, read"| zot
  zot -->|"https, token of the host"| ext
```

- **Ports.** A server listening on `127.0.0.1` in the agent-sandbox is relayed to the same port on the host's `127.0.0.1`. See [Relay a port](../how-to/relais-de-ports.md).
- **Registry.** The agent-sandbox and `buildkit` read through `registry:5000`. Only zot talks to the external registries, with the host's token. See [About registry](composants/registry.md).

## The shared network

`guard` owns the network namespace of the agent-sandbox. In `compose.yaml`, the agent-sandbox is declared with `network_mode: service:guard`. It has no published port and no `NET_ADMIN` capability.

Two consequences:

- The deny rule is set by `guard` before the agent-sandbox starts. The agent-sandbox cannot remove it.
- The SSH and gRPC ports are published by `guard`. You therefore enter through `guard`.

`vmcp`, `registry` and `buildkit` are outside this namespace. They must reach what the agent-sandbox must not reach: the host's MCPs and the external registries.

## What remains when everything stops

The agent's work is in Docker volumes, not on the host. The host repository is not mounted in the agent-sandbox.

| What remains                      | Where                                     |
| --------------------------------- | ----------------------------------------- |
| Agent repositories                | volume `agent-work`                       |
| Claude login and settings         | volume `claude-home`                      |
| sshd host key and `machine-id`    | volume `ssh-hostkeys`                     |
| Registry cache                    | volume `registry-data`                    |
| Build cache                       | volume `buildkit-cache`                   |
| A client's volumes                | `compose.override.yaml` (see `overlays/`) |
| SSH CA, login key and certificate | host state folder (`secrets/`, `ssh/`)    |
| gRPC CA                           | host state folder (`run/pki/`)            |
| Configuration, tokens             | host configuration folder                 |
| Git config of the agent           | volume `git-config`                       |
| Dotfiles repository               | `.env` file of the repository             |

What does not remain:

- processes (a shell, a dev server, a running agent);
- SSH sessions and port relays;
- everything written in the container outside the volumes, when the container is recreated.

The image is rebuilt by `la-boiste up`. The dotfiles and the managed Claude profile are part of the image.

Detail per transition: [Lifecycle of the agent-sandbox](cycle-de-vie.md).

## Going further

- [Component interactions](interactions.md): who talks to whom, with sequence diagrams
- [Lifecycle of the agent-sandbox](cycle-de-vie.md): states, idle shutdown, certificate renewal
- Places: [the agent-sandbox](lieux/agent-sandbox.md), [the two CLIs](lieux/cli.md), [the user CLI](lieux/cli-utilisateur.md), [the agent-sandbox CLI](lieux/cli-agent-sandbox.md)
- Components: [guard](composants/guard.md), [vMCP](composants/vmcp.md), [registry](composants/registry.md), [buildkit](composants/buildkit.md), [supervisor](composants/superviseur.md)
- Reference: [compose](../reference/compose.md), [state files](../reference/fichiers-d-etat.md)
- Tutorial: [First start](../tutorial/premier-demarrage.md)
