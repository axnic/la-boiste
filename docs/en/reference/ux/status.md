# Interface: `la-boiste status`

This sheet describes what `la-boiste status` writes to the screen. The command reads the state and changes nothing.

Location: host. Title: `State of` / `the agent-sandbox`. Inside the agent-sandbox, `la-boiste-agent status` has the same title and the same layout, with the agent checks.

Related pages: [common rules](../ux.md), [command](../cli-utilisateur.md#status), [agent-sandbox command](../cli-agent-sandbox.md#status), [all the lines](../statut.md), [diagnose](../../how-to/diagnostiquer.md).

A single block of lines, values aligned in one column (widest label plus two spaces, sub-lines included). One symbol per line, taken from the verdict: `✓` ok, `▲` warn, `–` skip, `✗` ko. No question, no spinner.

## Views

### State OK

The supervisor answers and no line is KO.

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ State of
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ the agent-sandbox
┌─────────────────────┘
│
✓  supervisor      running for 2h5m3s, 0 session(s) open
✓  agent-sandbox   running
✓  registry        running
–  relay           no port relayed
✓  idle            stop in 29m30s without session
✓  la-boiste-agent responds
✓  vMCP            responds, 2 tool(s)
✓  registry        zot registry:5000 (read only)
│
└─ State OK.
```

With no MCP server linked, the `vMCP` line of `la-boiste status` is skipped (`–`): `–  vMCP            no MCP linked`. This is not a failure.

Code 0.

### Supervisor stopped

No supervisor answers on its socket. This is not a KO.

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ State of
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ the agent-sandbox
┌─────────────────────┘
│
└─ Supervisor stopped: run la-boiste up.
```

Code 0.

### Agent-sandbox stopped

The supervisor answers, but the agent-sandbox container is not running. The `mcp <name>` lines do not exist. The `la-boiste-agent` line goes from `▲` to `✗` after 10 failures in a row.

```text
✗  agent-sandbox   stopped
│                  » run la-boiste up
```

Summary `└─ ✗ State KO: see above.` Code 1.

### Backend or la-boiste-agent KO

```text
✗  mcp flaky       vMCP: failing backend
│
└─ ✗ State KO: see above.
```

Code 1.

### Call failure

The supervisor answers the connection but not the call:

```text
└─ ✗ <error>
```

Code 1.

## Transitions

| From  | Condition                      | To                 | Code |
| ----- | ------------------------------ | ------------------ | ---- |
| start | no supervisor on the socket    | supervisor stopped | 0    |
| start | supervisor reached, no KO line | state OK           | 0    |
| start | at least one KO line           | state KO           | 1    |
| start | the call fails                 | call failure       | 1    |
