# Open on the host a server started in the agent-sandbox

This page explains how to reach, from the host, a server running in the agent-sandbox.

A server listening on `127.0.0.1` in the agent-sandbox is reachable on the same port of the host `127.0.0.1`. No command needs to be run.

Related pages: [the supervisor](../explanation/composants/superviseur.md), [the interactions](../explanation/interactions.md), [the idle timeout](delai-d-inactivite.md), [diagnose](diagnostiquer.md).

## How it works

```mermaid
flowchart LR
    N["Host browser<br/>127.0.0.1:5173"] --> F["ssh tunnel<br/>supervisor master"]
    F -->|"la-boiste-direct<br/>port 2222"| G["guard<br/>127.0.0.1:2222"]
    G --> A["agent-sandbox<br/>server on 127.0.0.1:5173"]
    S["Supervisor<br/>every 5 s"] -.->|"reads /proc/net/tcp"| A
    S -.->|"opens or closes the relays"| F
```

Every 5 seconds, the supervisor reads the listeners of the agent-sandbox. It opens a forward for each new port. It closes the forward of a port that disappears.

## Before you start

- The agent-sandbox is started (`ssh la-boiste` or `la-boiste up`). The supervisor is therefore running.
- `mise run install` has written the SSH block: the forward uses the `la-boiste-direct` alias.

## Forward a port

1. In the agent-sandbox, start your server bound to `127.0.0.1`. Example: a development server on port 5173.
2. Wait about ten seconds.
3. On the host, open `http://127.0.0.1:5173`.

The port is the same on both sides.

## What is not forwarded

| Case                                                                          | Reason                                                                                                                        |
| ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| Listening on `0.0.0.0`                                                        | Only `127.0.0.1` is forwarded.                                                                                                |
| Port 22                                                                       | It is sshd.                                                                                                                   |
| Listener of a process that does not belong to the `agent` user, or unreadable | The supervisor reads the sockets as `agent`.                                                                                  |
| Process whose executable matches `BOISTE_RELAY_IGNORE_EXE`                    | Variable for a client's runtime. It is set in `compose.override.yaml`. See [the overlays](../../../overlays/README.md). |
| Port already in use on the host                                               | The supervisor never takes the place of a host server.                                                                        |

## See why a port is not forwarded

```sh
grep 'not relayed' ~/.local/state/boiste/supervisor.log
```

Example: `port 5173 not relayed: ... address already in use`. The message is written once. Free the port on the host: the forward opens on the next round.

## Forwarding and inactivity

A forwarded port does not count as activity. Only an open SSH session keeps the agent-sandbox on. When it stops for inactivity, the forward is closed.

The traffic going through the forward is not measured. Only the existence of the forward counts.

On shutdown, the supervisor closes the forward first. If the supervisor is killed with `kill -9`, the forward stays open. The next supervisor replaces it.
