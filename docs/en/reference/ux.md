# Reference: user interface

This page describes the display rules shared by all the `la-boiste` commands: frame, symbols, colors, columns, steps, exit codes and language.

The code that draws the screen is in `internal/ui/ui.go` and `internal/ui/glyphs.go`. This page follows that code.

Related pages:

- [user CLI](cli-utilisateur.md): the commands, their arguments and their options.
- [agent-sandbox CLI](cli-agent-sandbox.md): the `la-boiste-agent` commands.
- One sheet per command: [up](ux/up.md), [down](ux/down.md), [status](ux/status.md), [mcp](ux/mcp.md), [registry](ux/registry.md), [ssh](ux/ssh.md), [wake](ux/wake.md), [supervisor](ux/supervisor.md), [motd](ux/motd.md).

## 1. Vocabulary

| Term       | Definition                                                                                           |
| ---------- | ---------------------------------------------------------------------------------------------------- |
| View       | State of a command's screen at a given moment.                                                       |
| Transition | Passage from one view to another: end of a step, failure.                                            |
| Step       | Single action of a command, shown on one line.                                                       |
| Envelope   | The common frame of the output: header, rail, body, summary.                                         |
| Rail       | The vertical `│` line running down the envelope.                                                     |
| Sub-line   | Line that starts with `│` and completes the line above: detail, `»` advice, continuation of a value. |
| Summary    | Last line of the envelope. It starts with `└─` and gives the verdict in one sentence.                |

## 2. Envelope

Example:

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ Stopping
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ the stack
┌─────────────────────┘
│
✓  Stopping the supervisor
│
└─ la-boiste stopped: all services are down, volumes kept.
```

| Zone       | Content                                                                                        |
| ---------- | ---------------------------------------------------------------------------------------------- |
| Header     | The logo (two lines of six braille signs), the rail in column 22, then the title on two lines. |
| Rule       | Under the header: `┌`, 21 times `─`, then `┘` which joins the rail.                            |
| Empty rail | A lone `│` line, just under the rule.                                                          |
| Body       | Lines with a symbol, sub-lines.                                                                |
| Summary    | `└─` followed by the verdict.                                                                  |

Rules:

1. The title fits on two lines, to the right of the rail.
2. A lone `│` line separates two groups of lines.
3. The summary starts with `└─`. A success summary has no symbol.
4. A failure ends with `└─ ✗ <text>` and exit code 1.
5. A step fits on one line.

### Outside the envelope

| Output                    | Format                                                                                                                               |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `--help`                  | cobra text (the library that reads the command line). Code 0.                                                                        |
| Usage error               | cobra message on stderr, code 2.                                                                                                     |
| `ssh`                     | stdout carries only the bytes of the ssh relay. A failure gives a `la-boiste: <message>` line on stderr. See [ux/ssh.md](ux/ssh.md). |
| `wake`                    | No output. A failure gives a `<message>` line on stderr, preceded by `la-boiste:`. See [ux/wake.md](ux/wake.md).                     |
| `supervisor run`          | Dated log lines, without a symbol, on stderr. See [ux/supervisor.md](ux/supervisor.md).                                              |
| Error before the envelope | A `<binary>: <message>` line on stderr, code 1. A message that already starts with `la-boiste` is not preceded by the binary name.   |

The cobra decoration (`Usage:`, `Flags:`, `Available Commands:`) and its usage messages stay in English, whatever the language. The command help texts follow the language: English by default, French with `BOISTE_LANG=fr`.

### `la-boiste-agent motd` banner

The banner has a header and a body, with no summary. A lone `└` closes the frame. See [ux/motd.md](ux/motd.md).

## 3. Symbols

The table follows `internal/ui/glyphs.go` and `internal/ui/ui.go`.

| Symbol      | Meaning                              | Color         | SGR code |
| ----------- | ------------------------------------ | ------------- | -------- |
| `✓`         | Succeeded, or in good state.         | green         | `32`     |
| `▲`         | Warning: not blocking, worth a look. | yellow        | `33`     |
| `✗`         | Failure: blocking.                   | red           | `31`     |
| `?`         | Unknown: the probe did not answer.   | dimmed        | `2`      |
| `●`         | Neutral information.                 | blue          | `94`     |
| `–`         | Skipped, not applicable.             | dimmed        | `2`      |
| `»`         | Advice: what to do next.             | dimmed        | `2`      |
| `⠴ ⠦ ⠖ ⠲`   | Spinner: action in progress.         | cyan          | `36`     |
| `│ ┌ ┘ └ ─` | Frame.                               | dimmed        | `2`      |
| `━`         | Gauge cell.                          | see section 4 |          |

Each symbol has a single meaning. The symbols stay distinct without color.

`la-boiste` asks no question and has no menu: the `◆` and `›` glyphs and the `◇  <title>` section do not exist.

### Width

- Every sub-line (detail, help, `More`) and every line of the `up` log is truncated to 120 columns, rail included. A longer line ends with `…`.
- `✓ ✗ »` are of neutral width.
- `◇ ● ▲ –` are of ambiguous width. A double-width terminal shifts the columns.
- The spinner signs are braille characters, of width 1.

## 4. Colors

| Element                                                                          | Color             | SGR code   |
| -------------------------------------------------------------------------------- | ----------------- | ---------- |
| Logo (the two lines of braille signs)                                            | white             | `97`       |
| Title, to the right of the rail (in full, the word `la-boiste` included)         | gray              | `90`       |
| Rail, frame, rule, `»` advice                                                    | dimmed            | `2`        |
| Label of a table                                                                 | blue              | `94`       |
| Result (after `:` in a free line)                                                | dimmed            | `2`        |
| Command quoted in a summary (`To check: la-boiste status.`, `run la-boiste up.`) | dimmed and italic | `2;3`      |
| Date of a `supervisor.log` line shown by `up` (`[2026-12-11 21:28:17]`)          | dimmed            | `2`        |
| `✓`                                                                              | green             | `32`       |
| `▲`                                                                              | yellow            | `33`       |
| `✗`                                                                              | red               | `31`       |
| `●`                                                                              | blue              | `94`       |
| `?` and `–`                                                                      | dimmed            | `2`        |
| Spinner and `◇`                                                                  | cyan              | `36`       |
| Gauge: used part                                                                 | magenta           | `35`       |
| Gauge: remainder                                                                 | dark gray         | `38;5;237` |

Rules:

- No color if the `NO_COLOR` variable has a non-empty value.
- No color outside a terminal (pipe, log, CI).
- The `la-boiste-agent motd` banner is always in color, even when written to a file.
- The `✓ ✗ ▲ ●` symbols found inside a value are colored like the line symbols.

## 5. Lines and columns

```text
●  User            agent@boiste
✓  supervisor      running for 2h5m3s, 1 session(s) open
│                  » advice
```

| Element                   | Rule                                                                                                                                                                                    |
| ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Free line                 | Symbol in column 0, two spaces, text in column 3.                                                                                                                                       |
| Table                     | Label in columns 3 to 18 (16 columns), value from column 19.                                                                                                                            |
| Label too long            | From 16 characters on, the value stays on the same line, two spaces after the label. In `status`, all values start in one column: the widest label plus two spaces, sub-lines included. |
| Multi-line value          | `│` in column 0, then the value in column 19.                                                                                                                                           |
| Detail                    | Output of a command, in sub-lines from column 5. Ten lines at most: the last ten.                                                                                                       |
| `»` advice                | Sub-line: column 19 in a table, column 5 under a free line.                                                                                                                             |
| Result                    | In a free line, what follows the first `:` is written dimmed.                                                                                                                           |
| Durations (`ui.Duration`) | `18 s`, `1 min 42`, `30 min`, `2 h 05`.                                                                                                                                                 |
| Summary                   | `└─ <sentence>` or `└─ ✗ <sentence>`.                                                                                                                                                   |

A detail or a message never shows a token or a secret value.

## 6. Steps and spinner

A step fits on one line: the label, then `:` and the result.

- On a terminal, the line carries a spinner during the action. It changes sign every 100 ms (`⠴ ⠦ ⠖ ⠲`).
- At the end, the line is rewritten with `✓`, `▲` or `✗`, then `:` and the result.
- If the step lasts more than 5 seconds, the duration is added in parentheses, for example `(1 min 42)`.
- Outside a terminal: no animation and no start line. Only the final line is written.
- A failure writes the end of the command output in sub-lines (ten at most).

Ctrl-C during a spinner:

1. The spinner stops.
2. The line is erased and the cursor goes back.
3. The signal is passed on to the rest of the process. With no other handler, the process ends.

No cancellation line and no summary are written.

Commands that show a spinner: `up`, `down`, `ssh` (only when the agent-sandbox starts, on stderr), `mcp add`, `mcp remove` (`Updating the vMCP` line), `registry refresh` (one line per host), `registry add --creds static` and `registry token` (same line per host, after the token is stored).

## 7. Locations

Two binaries exist: `la-boiste` on the host and `la-boiste-agent` in the agent-sandbox. A command of one binary does not exist in the other: it is an unknown command, with a usage error and code 2.

| Location                          | Commands                                                                            |
| --------------------------------- | ----------------------------------------------------------------------------------- |
| Host (`la-boiste`)                | `up`, `down`, `status`, `mcp`, `registry`, `ssh`, `wake`, `supervisor run` (hidden) |
| Agent-sandbox (`la-boiste-agent`) | `status`, `motd`, `_ serve` (hidden)                                                |

## 8. Exit codes

The codes are decided in `internal/clirun/run.go`.

| Code | Case                                                    |
| ---- | ------------------------------------------------------- |
| 0    | Success.                                                |
| 1    | Any other error, including a KO line of `status`.       |
| 2    | Usage error: unknown command, argument or option.       |
| 10   | `supervisor run`: agent-sandbox stopped for inactivity. |

`--help` and no argument show the help with code 0.

Summary formats:

| Situation              | Format                              |
| ---------------------- | ----------------------------------- |
| Success                | `└─ <sentence>`                     |
| Success with next step | `└─ To check: la-boiste status.`    |
| Success with figure    | `└─ 2 prefix(es) declared.`         |
| Failure                | `└─ ✗ <command> failed: see above.` |
| KO state               | `└─ ✗ State KO: see above.`         |

## 9. Titles per command

| Command                               | Line 1                                 | Line 2                      |
| ------------------------------------- | -------------------------------------- | --------------------------- |
| `up`                                  | Starting (`Updating` with `--upgrade`) | the agent-sandbox           |
| `down`                                | Stopping                               | the stack                   |
| `status`, `la-boiste-agent status`    | State of                               | the agent-sandbox           |
| `mcp list`                            | MCP servers                            | linked to the vMCP          |
| `mcp add`                             | Adding                                 | an MCP server               |
| `mcp remove`                          | Removing                               | an MCP server               |
| `registry list`, `add`, `remove`      | OCI registries                         | read by zot                 |
| `registry refresh`, `status`, `token` | Tokens                                 | of the registries           |
| `la-boiste-agent motd`                | Welcome to                             | the la-boiste agent-sandbox |
| `ssh`, `wake`, `supervisor run`       | no header                              |                             |

## 10. Language

The language is English by default. `BOISTE_LANG=fr` switches the display to French: labels, summaries, errors. The language is read once, when the command starts, in the order `BOISTE_LANG`, `LC_ALL`, `LANG`: the first variable that is set decides. Only the prefix counts (`fr_FR.UTF-8` is French). Any other value, unset included, gives English.

A message with no French translation is shown in English. These stay as they are, in all languages:

- technical names (docker, zot, vMCP, BuildKit, ssh);
- the outputs of external tools;
- the names of commands, files and variables.
