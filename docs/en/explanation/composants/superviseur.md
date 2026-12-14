# About the supervisor

The supervisor is the host program that starts the stack when a session opens, stops it when it is no longer used, and reports its state to `la-boiste`.

## Why it exists

A stack that runs all the time uses resources for nothing. Stopping it by hand is tedious. A program that knows whether it is in use is needed.

This program cannot be in the agent-sandbox. An internal process must not decide its own shutdown. It must not have access to Docker either.

The supervisor therefore lives on the host, outside Docker, with the owner's rights.

It has a second role. The agent-sandbox does not see the host. Someone on the host must know what is running: containers, port relays, vMCP backends, `la-boiste-agent`.

## How it starts

The supervisor is not a compose service. It is the `la-boiste supervisor run` command.

`la-boiste ssh`, `la-boiste wake` and `la-boiste up` start it if nobody answers on the socket. It is started detached:

- in a new session, without a terminal;
- with `stdin` on `/dev/null`;
- with `stdout` and `stderr` appended to `supervisor.log` (mode 0600).

```mermaid
sequenceDiagram
  participant C as la-boiste (ssh, wake, up)
  participant S as la-boiste supervisor run
  participant F as state folder
  C->>F: does the supervisor.sock socket answer? (1 s)
  alt nobody answers
    C->>S: starts, detached
    S->>S: reads BOISTE_IDLE_MINUTES (positive integer or zero)
    S->>F: loads the gRPC CA (ca.crt, ca.key)
    S->>S: issues itself a boiste-supervisor certificate
    S->>F: takes the supervisor.sock.lock lock
    S->>F: creates supervisor.sock (mode 0600)
    C->>F: waits for the socket to answer, 5 s at most
  end
```

The supervisor refuses to start in these cases:

- `BOISTE_IDLE_MINUTES` is not a positive integer or zero;
- the gRPC CA is missing (`ca.crt`): the message asks you to run `mise run install` or `mise run grpc:ca`;
- the CA key is readable by others, or belongs to another user;
- another supervisor holds the lock (message `supervisor already running`);
- the socket path is too long (103 bytes at most);
- `docker` or `ssh` cannot be found (the supervisor exits with code 1 and writes it to `supervisor.log`).

If the supervisor does not respond after 5 seconds, the command fails and points to `supervisor.log`.

### The API

The supervisor serves a gRPC API on the Unix socket `supervisor.sock`, in the state folder.

- The socket has mode 0600. The state folder has mode 0700.
- The server closes any connection coming from another user.
- There is no TLS on this socket. The file mode is enough.
- A `flock` lock on `supervisor.sock.lock` guarantees that only one supervisor runs.

| Call      | Effect                                                                            |
| --------- | --------------------------------------------------------------------------------- |
| `Status`  | returns the checks, restarts the idle clock                                       |
| `Session` | stream open for a whole ssh connection; starts the stack if sshd does not respond |
| `Refresh` | applies a change: vMCP, registry or agent-sandbox target                          |
| `Stop`    | stops the whole stack, then ends the supervisor                                   |

The supervisor's calls to `la-boiste-agent` go over the network, with mTLS. See [Interactions](../interactions.md#certificate-renewal).

## Sessions

Each `ssh la-boiste` connection goes through `la-boiste ssh`. This command opens a `Session` call and keeps it open as long as the connection lives. The supervisor counts these calls.

When sshd does not respond, the supervisor starts the stack, then tells `la-boiste ssh` that it can relay.

## The round: every 15 seconds

During a `la-boiste up`, the round skips the container check: the agent-sandbox does not exist yet.

```mermaid
flowchart TD
  start["round (every 15 s)"] --> ps{"is the agent-sandbox container running?"}
  ps -->|"stopped"| exit0["logs, exits (code 0)"]
  ps -->|"yes, or state unknown"| probe["probes la-boiste-agent (mTLS)"]
  probe --> pending["recreates the marked services,<br/>if there is no session"]
  pending --> status["writes share/status"]
  status --> active{"session open?"}
  active -->|"yes"| reset["the idle clock restarts"]
  active -->|"no"| idle{"idle for<br/>BOISTE_IDLE_MINUTES?"}
  idle -->|"no"| start
  idle -->|"yes, and the value is not 0"| stop["closes the relay,<br/>compose stop of the whole stack,<br/>exits (code 10)"]
  reset --> start
```

A second loop runs every 5 seconds: the port relay.

### What counts as activity

- an open session;
- a received command (`Status`, `Refresh`, `Stop`): it restarts the clock.

There is no duration cap.

### What the idle shutdown does

- The supervisor closes the port relay.
- It stops the whole stack: `agent-sandbox`, `vmcp`, `guard`, `registry` and `buildkit`.
- It exits with code 10.
- When docker does not answer for 4 rounds (one minute), it exits with code 11 and stops nothing: the stack stays as it is, and the next `la-boiste up` starts the supervisor again once docker answers.

Volumes are kept.

### Supervisor exits

| Cause                             | Exit code                     |
| --------------------------------- | ----------------------------- |
| idle shutdown                     | 10                            |
| `Stop` received (`la-boiste down`)   | 0                             |
| `agent-sandbox` container stopped | 0                             |
| `SIGTERM` or `SIGINT` signal      | 0 (the relay is closed first) |
| startup or API server error       | 1                             |

A supervisor killed by `kill -9` cannot close the relay's ssh master. The master stays until the agent-sandbox stops, or until the next supervisor, which replaces it.

## Deferred changes

`mcp add`, `mcp remove` and `registry add|remove` send `Refresh` to the supervisor.

- For the vMCP, the supervisor marks `vmcp`. For the registry, it marks `registry` and `buildkit` (the `buildkitd.toml` file changes too). It recreates the service right away if there is no session. Otherwise, it recreates it at the first round without a session.
- For the `agent-sandbox` target (`la-boiste up`), the supervisor refuses if there are sessions, unless `--force` is used. During the `up`, rounds do not conclude to a shutdown, because the container does not exist yet.
- Without a supervisor, nothing is sent. The next `la-boiste up` applies the change.

When no backend remains, the supervisor recreates the `vmcp` service, which keeps its built-in backend.

## The port relay

A server listening on `127.0.0.1` in the agent-sandbox is reachable on the same port of the host's `127.0.0.1`. It takes about ten seconds. No command is needed.

Rules:

- Only listeners on `127.0.0.1` are relayed. Port 22 never is.
- Only listeners held by a process of the `agent` user are relayed. A listener whose owner is unreadable is not relayed.
- Processes whose executable matches `BOISTE_RELAY_IGNORE_EXE` are ignored (container variable, see `overlays/`).
- A port already taken on the host is refused. The supervisor never replaces the host's server. The refusal is logged once. The port is retried at every relay round.
- The ssh master goes through the `la-boiste-direct` alias (without ProxyCommand). It does not open a session on the supervisor.
- The ssh master writes its own log in `forward-master.log`.

How-to: [Relay a port](../../how-to/relais-de-ports.md).

## How it reports the state

`la-boiste status` calls `Status`. The supervisor answers with checks:

- `supervisor`, with the number of sessions;
- `agent-sandbox`, `vMCP` (if there are backends) and `registry`;
- `relay`;
- `idle`;
- one `mcp <name>` check per backend, when the agent-sandbox runs;
- `la-boiste-agent`, followed by the checks that `la-boiste-agent` reports itself.

The backend health comes from the vMCP. The supervisor reads it from the agent-sandbox: `docker compose exec`, then `curl http://vmcp:4483/api/backends/health`. The host does not reach the vMCP. The supervisor thus measures what the agent sees.

The supervisor also writes `share/status` (JSON) at every round and after every `Refresh`. This file only contains names and states. It contains no token. The agent-sandbox does not read it.

The list of backend names is read from `mcp.json` at startup, then at every vMCP `Refresh`.

The formats are in the [status reference](../../reference/statut.md).

## The health of `la-boiste-agent`

At every round, the supervisor calls `Status.Get` on `127.0.0.1:4484`.

- A failure is counted, with a warning.
- After 10 failures in a row, `la-boiste-agent` is KO.
- The supervisor then restarts the agent-sandbox, only if no session is open. Otherwise it logs and waits.

## What it does not do

- It signs no SSH certificate. `la-boiste ssh` verifies the user's certificate before opening a session.
- It does not start, restart or monitor the owner's MCPs. A failing backend is reported, never restarted.
- It touches no registry token.
- It does not start by itself with the host.

It logs to `supervisor.log`. If `la-boiste ssh`, `wake` or `up` fail to start it, their message points to this log. See [Diagnose](../../how-to/diagnostiquer.md).

## Going further

- [About the user CLI](../lieux/cli-utilisateur.md): `ssh`, `wake`, `down`
- [About the agent-sandbox](../lieux/agent-sandbox.md)
- [About vMCP](vmcp.md): the source of the backend state
- [Lifecycle](../cycle-de-vie.md) and [Interactions between components](../interactions.md)
- Reference: [state files](../../reference/fichiers-d-etat.md), [status](../../reference/statut.md)
- Guides: [relay a port](../../how-to/relais-de-ports.md), [set the idle timeout](../../how-to/delai-d-inactivite.md), [diagnose](../../how-to/diagnostiquer.md)
