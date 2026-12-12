# Diagnose a problem

This page helps you read `boiste status` and `boiste-agent status`, then find the logs.

Related pages: [the output of status](../reference/statut.md), [the host CLI](../reference/cli-utilisateur.md), [the agent-sandbox CLI](../reference/cli-agent-sandbox.md), [port forwarding](relais-de-ports.md), [expose your MCP servers](mcp.md).

There are two commands, one per place. `boiste status` runs on the host. `boiste-agent status` runs in the agent-sandbox.

## Read the host state

```sh
boiste status
```

The command queries the supervisor. It prints one line per check. It exits with code 1 if a line is `✗`.

| Line read                                                   | What to do                                                                                                                                                                                                                         |
| ----------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Supervisor stopped: run boiste up.`                        | No supervisor answers. Run `boiste up`. If it does not start, `boiste up` itself shows the last 8 lines of `~/.local/state/boiste/supervisor.log`, each preceded by its date `[AAAA-MM-JJ HH:MM:SS]`. For the rest, read the file. |
| `✗ agent-sandbox  stopped`                                  | Run `boiste up`, or open `ssh boiste`.                                                                                                                                                                                             |
| `✗ registry  stopped`                                       | Run `boiste up`.                                                                                                                                                                                                                   |
| `✗ mcp <name>  vMCP: failing backend`                       | The MCP server `<name>` does not answer. Start it on the host. The *boiste* never restarts it.                                                                                                                                     |
| `✗ mcp <name>  vMCP unreachable from the agent-sandbox ...` | The vMCP does not answer. Run `boiste up`.                                                                                                                                                                                         |
| `▲ mcp <name>  missing from the vMCP health state`          | The vMCP has not read the server yet. Run `boiste status` again later.                                                                                                                                                             |
| `▲ boiste-agent  <n> failure(s): ...`                       | The supervisor cannot reach the agent server. At 10 failures in a row, the line becomes `✗`.                                                                                                                                       |
| `✗ boiste-agent  boiste-agent KO : ...`                     | Read `supervisor.log`. Check that the gRPC link CA exists: `~/.local/state/boiste/run/pki/ca.crt`. Also read `docker compose logs agent-sandbox`.                                                                                  |

When the agent server has been KO for 10 checks in a row, the supervisor recreates the agent-sandbox. It only does so if no session is open.

## Read the state from the inside

In the agent-sandbox (`ssh boiste`):

```sh
boiste-agent status
```

The command asks the agent server for its checks. It exits with code 1 if a line is `✗`, or if the server is unreachable.

| Line read                                                       | What to do                                                                                                                    |
| --------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `✗ vMCP  unreachable ...`                                       | The vMCP is stopped or does not answer. Run `boiste up` on the host.                                                          |
| `– vMCP  no MCP linked`                                         | In `boiste status` only. This is not an error: no MCP server is linked. Link a server if you want one (see [mcp.md](mcp.md)). |
| `✗ vMCP  unreachable on vmcp:4483 ...` in `boiste-agent status` | With no linked MCP, the vMCP does not run, and this probe says so. Link a server (see [mcp.md](mcp.md)).                      |
| `✗ vMCP  no tool exposed`                                       | The vMCP answers, but no backend provides a tool. Look at `boiste mcp list`.                                                  |
| `✗ registry  ...`                                               | On the host: `boiste up`.                                                                                                     |
| `✗ BuildKit  buildkit:1234 unreachable`                         | On the host: `boiste up`.                                                                                                     |
| `▲ Claude MCP  boiste not connected (claude mcp add)`           | The `boiste` server is not connected in Claude. Check `claude mcp list`.                                                      |
| `– Claude MCP  claude not in PATH`                              | Check skipped. This is not a failure.                                                                                         |
| `agent unreachable: ...`                                        | The agent server does not answer. Fix it from the host: `boiste status`, then `supervisor.log`.                               |

## Port 2222 already taken

If `boiste up` fails with `port is already allocated` on 2222, another program already holds this port on `127.0.0.1`. Set another port in `BOISTE_SSH_PORT`, then run `boiste up` again. See [the environment variables](../reference/variables-d-environnement.md).

## An image is not pulled by zot

An image from a host with no declared prefix is pulled directly by BuildKit, without credentials. If it is private, the build fails. Declare a prefix for this host with `boiste registry add <host>/<prefix>`: the host then becomes a BuildKit mirror. See [manage registries](registry.md).

## Read the logs

| Log                        | Where                                                |
| -------------------------- | ---------------------------------------------------- |
| Supervisor                 | `~/.local/state/boiste/supervisor.log`               |
| Port forwarding SSH master | `~/.local/state/boiste/forward-master.log`           |
| Docker services            | `docker compose logs <service>`, from the repository |

For port forwarding, look for the `not relayed` lines in `supervisor.log`.

The format of the supervisor lines is described in [the supervisor sheet](../reference/ux/supervisor.md).
