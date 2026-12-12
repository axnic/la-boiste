# Interface: `boiste supervisor run`

This sheet describes what the supervisor writes to its log and how it ends.

Location: host. `supervisor run` is a command hidden from the help. Nobody runs it by hand: `boiste ssh`, `boiste wake` and `boiste up` start it, detached and without a terminal, when no supervisor answers on its socket.

Related pages: [common rules](../ux.md), [command](../cli-utilisateur.md#supervisor), [supervisor component](../../explanation/composants/superviseur.md), [port relay](../../how-to/relais-de-ports.md).

## Screen

The daemon has no screen, no header and no symbol. Its messages go to stderr, which the detached launch redirects to `<state>/supervisor.log` (append, mode 0600).

Line format: `YYYY-MM-DDTHH:MM:SS±HH:MM <message>`.

When `boiste up` fails, it shows the last 8 lines of the file with the date rewritten as `[YYYY-MM-DD HH:MM:SS]`, dimmed. The file keeps the format above.

The supervisor serves the gRPC API on `<state>/supervisor.sock` (mode 0600, connections from another user closed, no TLS). A `flock` lock on `<state>/supervisor.sock.lock` guarantees that only one supervisor runs. A tick happens every 15 seconds, the port relay synchronization every 5 seconds.

## Log messages

| Message                                                                         | When                                                                                          |
| ------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `supervisor ready on <socket>`                                                 | The socket is open.                                                                           |
| `backends reread: <n>`                                                          | The supervisor re-read `mcp.json` (when an `up` starts, or after `mcp add` and `mcp remove`). |
| `mcp.json: rereading the backends: <error> (list kept)`                   | The re-read is impossible.                                                                    |
| `vMCP stopped: no backend`                                                   | No backend left: the `vmcp` service is stopped.                                               |
| `<service>: recreation deferred, <n> session(s) open`                    | The recreation of `vmcp`, or of `registry` and `buildkit`, waits for the sessions to end.     |
| `share/status: <error>`                                                       | The `share/status` file could not be written.                                                 |
| `deferred restart: <error>`                                                | A deferred recreation failed. It is retried on the next tick.                                 |
| `tunnel to the agent-sandbox open`                                            | The relay opens its master ssh connection.                                                    |
| `tunnel cut: the relays are lost, new tunnel (<detail>)`              | The master connection dropped.                                                                |
| `port <n> relayed: 127.0.0.1:<n> of the host to the agent-sandbox`                | A port opened by the agent is relayed.                                                        |
| `port <n>: relay closed`                                                       | The port is no longer open in the agent-sandbox.                                              |
| `port <n>: relay not closed: <error>`                                        | Closing a relay failed.                                                                       |
| `port <n> not relayed: <error>`                                                | Relaying a port failed (for example, port already taken on the host). Written once per error. |
| `relay: <error>`                                                             | The relay synchronization fails. Written once per error.                                      |
| `relay: closing: <error>`                                                 | Closing the relay failed.                                                                     |
| `relay closed`                                                                  | The relay is closed.                                                                          |
| `boiste-agent KO: <n> failures, <n> session(s) open: no restart`  | 10 failures in a row of the agent probe, but a session is open.                               |
| `boiste-agent KO: <n> failures, no session: restarting the agent-sandbox` | 10 failures in a row, no session: the agent-sandbox is recreated.                             |
| `agent-sandbox: restart failed: <error>`                                   | That restart failed.                                                                          |
| `agent-sandbox: state unknown, the supervisor carries on: <error>`              | docker does not report the state of the container.                                            |
| `agent-sandbox: container stopped, the supervisor exits`                         | The container is no longer running.                                                           |
| `idle: stop failed, retry at the next round: <error>`             | The idle shutdown failed.                                                                     |
| `idle: no session for <n> min, agent-sandbox stopped`              | The idle timeout is reached.                                                                  |
| `signal <name>: supervisor exits`                                          | `SIGTERM` or `SIGINT` received.                                                               |

A startup error message is written in the same format, then the supervisor exits with code 1.

## Exit

| Code | Case                                                                                                                                                                                                                                  |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 0    | Signal received, shutdown requested by `boiste down`, or agent-sandbox container stopped.                                                                                                                                             |
| 10   | Whole stack stopped for inactivity. The relay is closed first.                                                                                                                                                                        |
| 1    | Startup error: `BOISTE_IDLE_MINUTES: positive integer expected, got "<v>"`, docker or ssh not found, gRPC CA missing or unreadable (key readable by others, or owned by another user), `supervisor already running`, socket path too long. |

## Transitions

| From  | Condition                                           | To                                         | Code |
| ----- | --------------------------------------------------- | ------------------------------------------ | ---- |
| start | configuration error, or another supervisor is alive | end, dated error line                      | 1    |
| start | valid configuration                                 | loop                                       |      |
| loop  | vMCP `Refresh`                                      | `backends reread` line                      |      |
| loop  | the relay changes                                   | `port <n> …`, `tunnel …`, `relay …` lines |      |
| loop  | idle timeout reached, shutdown succeeds             | end                                        | 10   |
| loop  | idle timeout reached, shutdown fails                | loop                                       |      |
| loop  | container stopped                                   | end                                        | 0    |
| loop  | `boiste down` (`Stop` call)                         | end                                        | 0    |
| loop  | `SIGTERM` or `SIGINT`                               | end                                        | 0    |
