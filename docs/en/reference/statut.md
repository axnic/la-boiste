# Reference: `status` output

This page gives the lines that `la-boiste status` (on the host) and `la-boiste-agent status` (in the agent-sandbox) print, with their meaning.

Both commands read the state and change nothing. To interpret a line that is failing: [diagnostiquer.md](../how-to/diagnostiquer.md).

Related pages: [user CLI](cli-utilisateur.md), [agent-sandbox CLI](cli-agent-sandbox.md), [`status` sheet](ux/status.md), [`motd` sheet](ux/motd.md).

## Format

One line per check: a symbol, a label, then a detail. A `»` hint may follow on a sub-line.

| Verdict    | Symbol           |
| ---------- | ---------------- |
| ok         | `✓`              |
| warn       | `▲`              |
| skip       | `–`              |
| ko         | `✗`              |
| no verdict | `✗` (read as KO) |

```text
✓  supervisor      running for 2h5m3s, 1 session(s) open
✓  agent-sandbox   running
✓  registry        running
–  relay           no port relayed
✓  idle            1 session(s) open: no stop
✓  mcp echo        linked
✓  la-boiste-agent    responds
✓  vMCP            responds, 1 tool(s)
✓  MCP echo        1 tool(s)
✓  registry        zot registry:5000 (read only)
✓  BuildKit        buildkit:1234
✓  Claude MCP      la-boiste connected
│
└─ State OK.
```

The supervisor's duration is written the way Go writes it: `2h5m3s`.

## `la-boiste status` lines (host)

The supervisor builds these lines at each call, in this order.

| Label           | Values                                                                                                                                                                                                                              |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `supervisor`    | `running for <duration>, <n> session(s) open` (ok).                                                                                                                                                                                 |
| `agent-sandbox` | `running` (ok); `stopped` with the hint `run la-boiste up` (ko); `state unknown: <error>` (warn) when docker does not answer.                                                                                                          |
| `vMCP`          | Same form as `agent-sandbox`. The line exists only if `mcp.json` has at least one linked backend.                                                                                                                                   |
| `registry`      | Same form as `agent-sandbox`.                                                                                                                                                                                                       |
| `relay`         | `no port relayed` (skip); `<n> port(s) relayed` (ok); `no relay` (skip) if the relay is not configured.                                                                                                                             |
| `idle`          | `stop after idle disabled (BOISTE_IDLE_MINUTES=0)` (skip); `<n> session(s) open: no stop` (ok); `stop in <duration> without session` (ok).                                                                                          |
| `mcp <name>`    | One per backend, only when the agent-sandbox is running. `linked` (ok); `vMCP: failing backend` (ko); `vMCP: <state>` (warn); `missing from the vMCP health state` (warn); `vMCP unreachable from the agent-sandbox: <error>` (ko). |
| `la-boiste-agent`  | `not probed yet` (skip); `responds` (ok); `<n> failure(s): <error>` (warn, fewer than 10 failures in a row); `la-boiste-agent KO: <n> failures: <error>` (ko, 10 failures in a row).                                                   |

When `la-boiste-agent` answers, its own lines follow (next section).

The `mcp <name>` lines come from the vMCP's health. The supervisor reads it from the agent-sandbox (`curl http://vmcp:4483/api/backends/health`), because the host does not reach the vMCP. vMCP states: `healthy`, `degraded`, `unhealthy`, `unknown`.

## `la-boiste-agent status` lines (agent-sandbox)

The agent's server computes them in the agent-sandbox.

| Label           | Values                                                                                                                                                  |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `vMCP`          | `responds, <n> tool(s)` (ok); `unreachable on vmcp:4483: <error>`, `tools/list: <error>` or `no tool exposed` (ko).                                     |
| `MCP <backend>` | `<n> tool(s)` (ok). One line per backend, based on the prefix of the tool names (`<backend>_<tool>`).                                                   |
| `registry`      | `zot registry:5000 (read only)` (ok, HTTP 200); `zot registry:5000 reachable, authentication required` (ok, HTTP 401); `HTTP <code>` or the error (ko). |
| `BuildKit`      | `buildkit:1234` (ok); `buildkit:1234 unreachable` (ko).                                                                                                 |
| `Claude MCP`    | `la-boiste connected` (ok); `la-boiste not connected (claude mcp add)` (warn); `claude not in PATH` (skip); the execution error (ko).                         |

With no linked MCP, the `vMCP` line of `la-boiste status` is skipped: `–  vMCP  no MCP linked`. The supervisor is what skips it. `la-boiste-agent status`, run in the agent-sandbox, does not skip it: its probe prints `✗  vMCP  unreachable on vmcp:4483: <error>`.

Probe timeouts: 5 seconds for the vMCP, the registry and BuildKit (1 second for the BuildKit connection), 60 seconds for `claude mcp list`.

The registry answers 401 to a client without credentials: this is the expected answer, because the agent-sandbox has no credentials.

## Supervisor stopped

On the host, a stopped supervisor is not a KO. The command writes the header, then `└─ Supervisor stopped: run la-boiste up.` with code 0.

## Exit code

| Code | Case                                                                                                            |
| ---- | --------------------------------------------------------------------------------------------------------------- |
| 0    | No KO line. The warn and skip lines do not count.                                                               |
| 1    | At least one ko line or one with no verdict. Summary `└─ ✗ State KO: see above.` Or call error: `└─ ✗ <error>`. |

## State file written by the supervisor

The supervisor also writes `<state>/share/status`, at each cycle (every 15 seconds) and after each `Refresh`. Nobody reads it: the agent-sandbox does not open it. Format: [fichiers-d-etat.md](fichiers-d-etat.md#sharestatus).
