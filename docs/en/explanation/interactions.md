# Component interactions

This page follows the flows one by one: who talks to whom, in what order, and by what path.

The [overview](fonctionnement.md) shows who is where. This page shows what happens over time.

One thread ties all the flows together. The agent-sandbox holds nothing. Each time it needs a capability, that capability goes through a component that holds it. No path adds power to the agent-sandbox.

The diagrams follow the code. The durations quoted are those in the code.

## Start the stack: `la-boiste up`

`la-boiste up` builds the image and recreates the containers. The supervisor does the work.

```mermaid
sequenceDiagram
  actor U as User
  participant C as la-boiste up
  participant Z as zot files
  participant S as supervisor
  participant D as docker compose
  participant P as stack (containers)
  U->>C: la-boiste up [--upgrade] [--force]
  C->>C: checks that the state folder is absolute
  C->>Z: writes config.json and htpasswd if they are missing
  C->>S: ping on supervisor.sock
  alt the supervisor does not answer
    C->>S: starts la-boiste supervisor run, detached (log: supervisor.log)
    Note over S: loads the gRPC CA, issues itself a certificate,<br/>opens the socket, takes the lock
    C->>S: waits for the socket to answer, 5 s at most
  end
  C->>S: Refresh(target sandbox, upgrade, force)
  alt sessions open and no --force
    S-->>C: refused: n session(s) open
  else
    S->>S: marks "up in progress" (the rounds do not conclude to a stop)
    S->>S: writes buildkitd.toml
    S->>D: compose build (with --pull if --upgrade), on every up
    S->>D: compose up -d --build --force-recreate<br/>guard agent-sandbox registry buildkit [vmcp if vmcp.yaml exists]
    D->>P: starts the services
    S-->>C: done
    C-->>U: To check: la-boiste status.
  end
```

Points to remember:

- `la-boiste up` does not talk to Docker itself. The supervisor runs `docker compose`.
- The gRPC CA must exist before the supervisor. Without it, the supervisor does not start.
- The client waits at most 20 minutes. A long build is allowed.
- `--upgrade` re-downloads the base images (`--pull`). It does not recompile the binaries: that is the job of `mise run build`.

## The SSH connection: `la-boiste ssh` and the session

The `la-boiste` alias of the ssh block goes through `la-boiste ssh`, the ProxyCommand. This command opens a **session** on the supervisor for the whole connection.

```mermaid
sequenceDiagram
  participant C as ssh (client)
  participant P as la-boiste ssh
  participant S as supervisor
  participant D as docker compose
  participant G as guard (127.0.0.1:2222)
  participant X as sshd (agent-sandbox)
  C->>P: runs the ProxyCommand (host, port)
  P->>P: reads ssh/boiste-cert.pub (ssh-keygen -L)
  alt certificate missing, expired or less than 30 days left
    P-->>C: error on stderr: run mise run ssh:certificate:renew
  end
  P->>S: starts the supervisor if needed (5 s at most)
  P->>S: Session (stream open for the whole connection)
  S->>S: sessions + 1
  S->>X: does sshd listen on port 22? (reads /proc/net/tcp through compose exec)
  opt sshd does not answer
    S->>D: compose up -d guard agent-sandbox registry buildkit [vmcp] (no --build)
    D-->>X: guard, agent-sandbox, registry and buildkit start
    S->>X: waits for sshd, 180 s at most, one check per second
  end
  S-->>P: first event: ready
  P->>G: opens the TCP connection to 127.0.0.1:2222
  G->>X: sshd :22
  C-->>X: ssh exchange (SSH agent forwarded)
  C->>P: end of the connection
  P->>S: closes the stream
  S->>S: sessions - 1, the idle clock restarts if it was the last one
```

Points to remember:

- `la-boiste ssh` never signs a certificate. It only checks.
- `la-boiste ssh` never builds an image. A slow wake-up caused by a build would be unpredictable. Building is an explicit action: `la-boiste up`.
- The session counts from the moment it opens. It covers the time when sshd does not exist yet.
- The supervisor does not connect to sshd to find out whether it answers. It reads the kernel's socket table. sshd penalizes a source whose connections send no authentication.
- Nothing is written to stdout outside the relay, because ssh owns stdout. Errors go to stderr.
- `la-boiste wake` wakes nothing. It starts the supervisor if needed and restarts its idle timer.
- The `la-boiste-direct` alias targets the same destination without `la-boiste ssh`. The port relay uses it: the supervisor must not open a session on itself.

## Idle shutdown

The supervisor runs one cycle every 15 seconds.

```mermaid
sequenceDiagram
  participant S as supervisor
  participant D as docker compose
  participant A as la-boiste-agent (agent-sandbox)
  participant R as port relay
  loop every 15 s
    S->>D: ps agent-sandbox
    alt container stopped
      S->>S: logs and exits (code 0)
    end
    S->>A: Status over mTLS (probe)
    S->>D: recreates the marked services, if no session
    S->>S: writes share/status
    alt session open
      S->>S: the idle clock restarts
    else nothing active for BOISTE_IDLE_MINUTES (30 by default)
      S->>R: closes the ssh master
      S->>D: compose stop of the whole stack
      S->>S: logs and exits (code 10)
    end
  end
```

Points to remember:

- An open SSH session counts as activity. A relayed port does not.
- A command received by the supervisor (`status`, `wake`, `up`, `mcp`, `registry`) also restarts the timer.
- The value `0` of `BOISTE_IDLE_MINUTES` disables the shutdown.
- The shutdown stops the whole stack: `agent-sandbox`, `vmcp`, `guard`, `registry` and `buildkit`. The volumes are kept.
- The idle timeout keeps nothing on.
- If the shutdown fails, a new attempt happens at the next cycle.
- The supervisor lives as long as the agent-sandbox. When the container is no longer running, the supervisor exits.
- There is no duration cap. An open session keeps the agent-sandbox on.

See [Lifecycle](cycle-de-vie.md) and [Set the idle timeout](../how-to/delai-d-inactivite.md).

## Certificate renewal

There are two families of certificates. They do not mix.

### The user's SSH certificate

The owner renews it, with a `mise` task. The certificate lasts 365 days.

```mermaid
sequenceDiagram
  actor U as User
  participant P as la-boiste ssh
  participant T as mise run ssh:certificate:renew
  participant K as ssh-keygen
  participant F as state folder (ssh/, secrets/)
  U->>P: ssh la-boiste
  P->>F: reads boiste-cert.pub
  P-->>U: refused if missing, expired or less than 30 days left
  U->>T: mise run ssh:certificate:renew
  T->>F: creates the la-boiste key if it is missing
  T->>K: ssh-keygen -L: end date of the certificate
  alt still valid for at least 30 days
    T-->>U: nothing to do
  else
    T->>K: ssh-keygen -s secrets/ssh-ca -n agent -V +365d
    K->>F: writes boiste-cert.pub
    T-->>U: certificate signed, valid for 365 days
  end
```

The SSH CA key stays on the host. The agent-sandbox receives only the public half (`/etc/ssh/boiste-ca.pub`). sshd accepts only certificates signed by this CA.

### The gRPC link certificates

Each end issues its own certificate from the gRPC CA. Nobody renews them by hand.

```mermaid
sequenceDiagram
  participant S as supervisor (host)
  participant A as la-boiste-agent _ serve (agent-sandbox)
  participant F as /run/boiste-cli
  participant L as la-boiste-agent status, motd
  Note over S,A: gRPC CA: ca.crt everywhere, ca.key on the host and for la-boiste-agent only
  S->>S: issues a boiste-supervisor certificate (6 h)
  A->>A: issues la-boiste-agent (6 h) and boiste-agent-cli (6 h)
  A->>F: writes the certificate and the key of the CLI, owned by agent
  loop every 4 h
    S->>S: issues a new certificate
    A->>A: issues new certificates
    A->>F: rewrites the certificate of the CLI
  end
  Note over S,A: an issue fails: new attempt after 1 min,<br/>the old certificate stays valid
  S->>A: Status.Get over TLS 1.3, certificates on both sides
  A->>A: accepts only boiste-supervisor and boiste-agent-cli
  L->>A: Status.Get with the certificate of the CLI
```

Points to remember:

- The server refuses any caller whose certificate name is not in its list. A method that is not in the list is refused.
- The CLI certificate cannot sign anything. It is used to read the state.
- The client checks that the server is named `la-boiste-agent`.

## An MCP added: `la-boiste mcp add`

The whole write side stays on the host.

```mermaid
sequenceDiagram
  actor U as User
  participant C as la-boiste mcp add
  participant H as host files
  participant T as docker run (thv vmcp validate)
  participant S as supervisor
  participant D as docker compose
  participant V as vmcp
  participant A as agent-sandbox
  U->>C: la-boiste mcp add name url
  C->>C: checks the name, the URL (http or https, no credentials or sensitive parameter), that the name is absent
  C->>H: reads mcp.json
  C->>C: generates vmcp.yaml for all the url entries
  C->>T: validates vmcp.yaml (vMCP image, no network, read-only)
  T-->>C: valid or refused (nothing is written)
  C->>H: writes vmcp.yaml (0600), then mcp.json (0600)
  C->>S: Refresh(target vMCP)
  Note over C,S: no supervisor: nothing is sent,<br/>the next la-boiste up recreates the vMCP
  S->>H: rereads the backend names in mcp.json
  alt a session is open
    S->>S: marks vmcp, recreated at the first round with no session
  else
    S->>D: compose up -d --force-recreate vmcp
    D-->>V: starts, rereads vmcp.yaml
  end
  C-->>U: name linked to the vMCP (the MCP sessions in progress are cut)
  loop at every round and every status
    S->>A: compose exec : curl http://vmcp:4483/api/backends/health
    A->>V: asks for the health
    V-->>A: health of each backend
    A-->>S: answer
  end
```

Points to remember:

- Validation runs before any write. A failure therefore has nothing to undo.
- `mcp add` cuts the MCP sessions in progress. The MCP client redoes its initialization.
- The vMCP keeps no state of its own. It reflects the host's list.
- Health is measured from the agent-sandbox. This is the path the agent takes. The host cannot reach the vMCP: no port is published.
- The supervisor reports a backend that is down. It never restarts it.
- When the last backend is removed, `vmcp.yaml` keeps the built-in backend. The supervisor recreates the `vmcp` service.

See [About vMCP](composants/vmcp.md) and [Expose your MCPs](../how-to/mcp.md).

## The registry

### Declare a prefix: `la-boiste registry add`

```mermaid
sequenceDiagram
  actor U as User
  participant C as la-boiste registry add
  participant H as configuration folder (config.json, zot/)
  participant S as supervisor
  participant D as docker compose
  participant Z as zot (registry)
  U->>C: la-boiste registry add host/prefix [--creds module]
  C->>C: validates the syntax, refuses wildcards
  opt --creds static and first addition of the host
    U->>C: token on stdin
  end
  C->>H: writes buildkitd.toml
  C->>H: writes zot/config.json, credentials.json, htpasswd
  C->>H: writes config.json (registries section)
  C->>S: Refresh(target registry)
  alt a session is open
    S->>S: marks registry and buildkit, recreated at the first round with no session
  else
    S->>D: compose up -d --force-recreate registry buildkit
    D-->>Z: starts with the new configuration
  end
  opt static token
    C->>H: writes creds/host (0600), then credentials.json
  end
```

### Get a token: `la-boiste registry refresh`

```mermaid
sequenceDiagram
  actor U as User
  participant C as la-boiste registry refresh
  participant M as module (gcloud, gh, static file)
  participant H as zot/ (config.json, credentials.json)
  participant Z as zot
  U->>C: la-boiste registry refresh [host]
  C->>H: reads config.json (hosts declared with a module)
  loop for each host concerned
    C->>M: asks for the token of this host
    M-->>C: token, or failure (the old token is kept)
  end
  C->>H: writes credentials.json (0600), then touches zot/config.json
  H-->>Z: zot sees the date of config.json and rereads the credentials
```

### Read an image: the agent-sandbox, buildkit and zot

```mermaid
flowchart LR
  subgraph HOST ["Host"]
    cfg["declared prefixes (config.json)"] -->|"registry add / remove"| zc["generated zot/config.json:<br/>anonymous read per prefix,<br/>** rule that refuses the rest"]
    tok["tokens (registry refresh)"] --> cj["zot/credentials.json"]
    cfg -->|"registry add / remove, up"| bt["generated buildkit/buildkitd.toml:<br/>one registry:5000/host mirror per host with a prefix"]
  end
  zc -->|"mounted read-only"| zot["zot"]
  cj -->|"mounted read-only, in this container only"| zot
  agent["agent-sandbox"] -->|"registry:5000, read"| zot
  bk["buildkit"] -->|"registry:5000, read"| zot
  bt -->|"mounted read-only"| bk
  bk -->|"host without prefix: pulls directly, without credentials"| pub["origin host"]
  zot -->|"https, token of the host"| ext["external registries"]
```

The declared prefixes serve two purposes at once:

- the list of what zot fetches upstream (the `onDemand` sync);
- the list of what an anonymous reader is allowed to request.

A single declaration feeds both, and a third use: `la-boiste` derives `buildkitd.toml` from it. You cannot have a prefix that is pulled but not protected. An undeclared prefix answers 401.

BuildKit reads a `buildkitd.toml` file that `la-boiste` generates from `config.json`:

- a host that has at least one prefix becomes a `registry:5000/<host>` mirror: its image goes through zot;
- a host without a prefix has no mirror: BuildKit pulls its image directly, without credentials.

Zot enables authentication, with an empty `htpasswd` file. Nobody has credentials to write. Without this authentication, an empty rule list would control no access, and anyone could push. See [About registry](composants/registry.md).

## Building an image

```mermaid
sequenceDiagram
  participant S as agent-sandbox (docker buildx)
  participant B as buildkit (tcp://buildkit:1234)
  participant R as registry (zot, registry:5000)
  participant E as external registry
  participant I as internet (public images)
  S->>B: docker buildx build, la-boiste builder (remote driver): sends the context
  alt FROM registry:5000/host/path:tag
    B->>R: pulls the image (HTTP, configured in buildkitd.toml, generated by la-boiste)
    alt prefix declared
      R->>E: https, token of the host (onDemand sync)
      E-->>R: image, cached (registry-data volume)
      R-->>B: image
    else prefix not declared
      R-->>B: 401
    end
  else FROM public image
    B->>I: pulls the image directly
    I-->>B: image
  end
  B->>B: runs the steps (cache: buildkit-cache volume)
  B-->>S: result: local cache or OCI archive
  Note over S,E: nothing is pushed: no token on the buildkit side, no write right on the zot side
```

Points to remember:

- The agent-sandbox has only the `docker` client and `buildx`. The `la-boiste` builder (remote driver) is created by the entrypoint at start.
- The engine is separate. The agent-sandbox does not have the host Docker socket: it runs its containers in [the Docker daemon](composants/docker.md), which has no mount from the host.
- `registry:5000` is not `localhost`. `buildkitd.toml` tells it that this registry speaks HTTP. `la-boiste` generates this file from `config.json`: one `registry:5000/<host>` mirror per host that has a prefix.
- `buildkit` is not in the `guard` network. The `guard` rules do not apply to the build steps, which can reach the internet.
- `buildkit` runs with `seccomp` and `apparmor` set to `unconfined`, to create its user namespaces (rootless).

## The port relay

The supervisor relays the agent-sandbox's listening ports to the host. A relayed port does not keep the agent-sandbox on: only an open SSH session counts.

```mermaid
sequenceDiagram
  participant S as supervisor
  participant A as agent-sandbox
  participant M as ssh master (forward.sock)
  participant X as sshd (agent-sandbox)
  loop every 5 s
    S->>A: compose exec : cat /proc/net/tcp
    S->>A: compose exec as agent: which processes hold these sockets
    A-->>S: ports listening on 127.0.0.1 held by the agent
    opt no live ssh master
      S->>M: ssh -f -N -M to la-boiste-direct (ControlPersist=yes)
      M->>X: one sshd session
    end
    S->>S: is the port free on 127.0.0.1 of the host?
    S->>M: ssh -O forward -L 127.0.0.1:port:127.0.0.1:port (new ports)
    S->>M: ssh -O cancel for the ports that are gone
  end
```

Points to remember:

- Only listeners on `127.0.0.1` are relayed. Port 22 never is.
- Only listeners held by a process of the `agent` user are relayed.
- Processes whose executable matches `BOISTE_RELAY_IGNORE_EXE` are ignored. This is useful for a client's runtime (see `overlays/`).
- A port already taken on the host is refused. The refusal is logged once. The port is retried at each cycle.
- The ssh master is not a supervisor session. It does not keep the agent-sandbox on. A relayed port is not one either.

See [Relay a port](../how-to/relais-de-ports.md).

## The health of `la-boiste-agent`

At each cycle, the supervisor calls `Status.Get` on `127.0.0.1:4484` (published by `guard`).

- A failure is counted.
- After 10 failures in a row, `la-boiste-agent` is KO.
- The supervisor then restarts the agent-sandbox, only if no session is open. Otherwise, it logs and waits.

`la-boiste-agent` also reports what the agent-sandbox sees of itself: vMCP and tools, registry, BuildKit, Claude login. `la-boiste status` displays them after the supervisor's checks.

## Who holds what

| Component       | Credentials                                                                                                                                            | Docker access                | Network access                                                                  | Data                              |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------- | ------------------------------------------------------------------------------- | --------------------------------- |
| agent-sandbox   | no token; the host's SSH agent, forwarded during a session; the public half of the SSH CA; a copy of the gRPC CA key, for the `la-boiste-agent` user only | no                           | internet and local network, not the `host.docker.internal` address              | work volumes                      |
| guard           | none                                                                                                                                                   | no                           | publishes `127.0.0.1:2222` and `127.0.0.1:4484`, owns the agent-sandbox network | none                              |
| vmcp            | none (the MCPs keep their own)                                                                                                                         | no                           | reaches the host's MCPs                                                         | read-only configuration           |
| registry (zot)  | read tokens, mounted here only                                                                                                                         | no                           | goes out to the external registries                                             | image cache                       |
| buildkit        | none                                                                                                                                                   | no (own engine, rootless)    | internet, and `registry:5000`                                                   | build cache                       |
| supervisor      | an mTLS certificate issued from the gRPC CA                                                                                                            | yes, with the owner's rights | ssh to the agent-sandbox, gRPC to `la-boiste-agent`                                | socket, lock, log, `share/`       |
| `la-boiste` (host) | all (configuration, tokens, keys, SSH CA)                                                                                                              | yes                          | everything                                                                      | configuration and generated files |

The trust boundary runs between the last two rows and the others. What turns on, turns off, reads a token or writes the configuration lives on the host. The agent-sandbox, `buildkit` and `vmcp` each have a narrow channel. None combines Docker access with a credential.

## Going further

- [Overview](fonctionnement.md): the components and who owns what
- [Lifecycle](cycle-de-vie.md): the states of the agent-sandbox
- [About the agent-sandbox](lieux/agent-sandbox.md)
- Components: [guard](composants/guard.md), [vMCP](composants/vmcp.md), [registry](composants/registry.md), [buildkit](composants/buildkit.md), [supervisor](composants/superviseur.md)
- Guides: [connect an MCP](../how-to/mcp.md), [manage registries](../how-to/registry.md), [relay a port](../how-to/relais-de-ports.md), [diagnose](../how-to/diagnostiquer.md)
- Reference: [compose](../reference/compose.md), [state files](../reference/fichiers-d-etat.md), [status](../reference/statut.md)
