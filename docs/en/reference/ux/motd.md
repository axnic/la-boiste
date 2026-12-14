# Interface: `la-boiste-agent motd`

This sheet describes the banner that `la-boiste-agent motd` writes each time an interactive session opens in the agent-sandbox.

Location: agent-sandbox. Title: `Welcome to` / `the la-boiste agent-sandbox`. The banner is always in color and never makes the login fail (code 0).

Related pages: [common rules](../ux.md), [command](../cli-agent-sandbox.md#motd), [check lines](../statut.md).

## Format

The banner has no summary. It contains, in order:

1. the header;
2. the `User` line;
3. one line per agent check;
4. a lone `│` line, then the information (`Disk (~/work)`, `Repositories`, `Load`);
5. a lone `└`.

The gauge under `Disk (~/work)` is a line of 20 `━` cells: the used part in magenta, the rest in dark gray. The figure after `/` is the volume size. If no information is readable, neither the `│` line nor the information is written.

## Views

### V1: no fault

The agent server answers and all checks are `✓`.

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ Welcome to
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ the la-boiste agent-sandbox
┌─────────────────────┘
│
●  User            agent@boiste
✓  vMCP            responds, 3 tool(s)
✓  MCP gitlab      2 tool(s)
✓  MCP memex       1 tool(s)
✓  registry        zot registry:5000 (read only)
✓  BuildKit        buildkit:1234
✓  Claude MCP      la-boiste connected
│
●  Disk (~/work)   12.3G used, 40.1G free
│                  ━━━━━━━━━━━━━━━━━━━━  / 52.4G
●  Repositories    7 in ~/work
●  Load            0.42 0.38 0.35
└
```

### V2: faulty checks

At least one check is `✗` or `▲` (vMCP unreachable, BuildKit unreachable, Claude not connected). The banner is displayed anyway.

```text
●  User            agent@boiste
✓  vMCP            responds, 3 tool(s)
✗  BuildKit        buildkit:1234 unreachable
–  Claude MCP      claude not in PATH
```

### V3: agent server unreachable

The server is not started, or the CLI certificate is missing. A single check line, `agent`, in `✗`, with the error. The other checks are absent.

```text
●  User            agent@boiste
✗  agent           agent unreachable: <error>
```

### V4: work volume unreadable

`~/work` cannot be read. The `Disk (~/work)` and `Repositories` lines are absent. `Load` remains, if `/proc/loadavg` can be read.

### V5: usage error

Unknown option or argument: cobra usage message, outside the envelope, stderr, code 2.

`la-boiste motd` does not exist: on the host, `motd` is an unknown command (code 2). `la-boiste-agent motd` run on the host shows view V3.

## Transitions

| Condition                          | View               | Code |
| ---------------------------------- | ------------------ | ---- |
| server reachable, no faulty check  | V1                 | 0    |
| server reachable, one faulty check | V2                 | 0    |
| server unreachable                 | V3                 | 0    |
| `~/work` unreadable                | V4                 | 0    |
| `/proc/loadavg` unreadable         | `Load` line absent | 0    |
| unknown option                     | V5                 | 2    |
