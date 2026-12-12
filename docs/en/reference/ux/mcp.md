# Interface: `boiste mcp`

This sheet describes what `boiste mcp list`, `mcp add` and `mcp remove` write to the screen.

Location: host. None of these commands asks a question. `boiste mcp` alone shows the help of the group.

Related pages: [common rules](../ux.md), [commands](../cli-utilisateur.md#mcp), [expose your MCPs](../../how-to/mcp.md), [vMCP](../../explanation/composants/vmcp.md).

Errors are written inside the envelope, on stdout. Only cobra usage errors are outside the envelope (code 2).

## mcp list

Title: `MCP servers` / `linked to the vMCP`. The command writes no file.

One line per `mcp.json` entry, sorted by name. The label is the entry name.

| Case                                                                                             | Symbol | Text                                                  |
| ------------------------------------------------------------------------------------------------ | ------ | ----------------------------------------------------- |
| The vMCP reports the entry healthy                                                               | `✓`    | the URL                                               |
| The vMCP reports the entry failing                                                               | `✗`    | the reason (`failing` if it is empty)              |
| Valid `url` entry that the vMCP does not report (supervisor stopped, or backend not yet re-read) | `✓`    | the URL                                               |
| stdio entry                                                                                      | `▲`    | `ignored: stdio server, only URLs are linked` |
| Disabled entry                                                                                   | `▲`    | `ignored, disabled`                                   |
| Entry refused by the rules (name, URL, headers)                                                  | `▲`    | the reason                                            |

An entry that is not a valid `url` entry stays `▲` even if the supervisor state mentions it.

Summary: `└─ N MCP reachable, M failing.` with `, K unknown status` if K > 0. N counts the healthy entries, M the failing entries, K the valid entries without a state. Ignored entries are not counted. With no entry: a `●  No entry in mcp.json` line, then `0 MCP reachable, 0 failing.`

```text
✓  gitlab          https://gitlab.example/mcp
✗  web             timeout
▲  k8s             ignored: stdio server, only URLs are linked
│
└─ 1 MCP reachable, 1 failing.
```

Code 0. If `mcp.json` cannot be read: a `✗` line with the cause, then `└─ ✗ mcp failed: see above.`, code 1.

## mcp add

`boiste mcp add <name> <url>`. Title: `Adding` / `an MCP server`.

Lines, in order:

| Line                                                                                                                     | Meaning                                          |
| ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------ |
| `✓  vmcp.yaml validation: valid`                                                                                    | `thv vmcp validate` accepted the generated file. |
| `✓  writing mcp.json: <name> added`                                                                                 | The files are written.                           |
| `▲  Updating the vMCP: reloaded by the supervisor, the MCP sessions in progress are cut; the clients reconnect` | The supervisor received the request.             |

Summary: `└─ <name> linked to the vMCP.`

Failures:

- Name or URL refused, duplicate, `mcp.json` unreadable: one `✗ adding <name>: <reason>` line, nothing is written.
- Validation refused: `✗  vmcp.yaml validation: refused`, the `thv` output in sub-lines, nothing is written.
- vMCP update fails: `✗  Updating the vMCP: failed, <error>`. The files are already written.

Failure summary: `└─ ✗ mcp add failed: see above.` Code 1.

If the image is missing, the validation line is refused with `image <image> missing: run mise run image:build`. The validation uses the image `boiste-vmcp:0.68.0`, which `mise run install` builds (`image:build` task), then `boiste up` rebuilds (see [cli-utilisateur.md](../cli-utilisateur.md#mcp)).

## mcp remove

`boiste mcp remove <name>`. Title: `Removing` / `an MCP server`. The lines are those of `mcp add`, with `writing mcp.json: <name> removed`, or `<name> removed, no backend left` for the last one. With no backend left, the validation line is not written.

Summary: `└─ <name> removed.` For the last backend: `└─ <name> removed. The vMCP is stopped: no backend.` The supervisor then stops the `vmcp` service (see [cli-utilisateur.md](../cli-utilisateur.md#mcp)).

A name absent from `mcp.json` gives `✗  removing <name>: no backend "<name>" in mcp.json`, nothing is written, `└─ ✗ mcp remove failed: see above.`, code 1.

## Transitions

| Command         | Condition                 | Result                                   | Code |
| --------------- | ------------------------- | ---------------------------------------- | ---- |
| `list`          | `mcp.json` readable       | lines and tally                          | 0    |
| `list`          | `mcp.json` unreadable     | `✗` and failure summary                  | 1    |
| `add`, `remove` | rule refused              | `✗` and failure summary, nothing written | 1    |
| `add`, `remove` | validation refused        | `✗` with the detail, nothing written     | 1    |
| `add`, `remove` | writes done, vMCP updated | success summary                          | 0    |
| `add`, `remove` | writes done, update fails | `✗` and failure summary                  | 1    |
| all             | missing argument          | cobra usage error                        | 2    |
