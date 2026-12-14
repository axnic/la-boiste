# Interface: `la-boiste up`

This sheet describes what `la-boiste up` writes to the screen, view by view.

Location: host. Title: `Starting` / `the agent-sandbox`, or `Updating` / `the agent-sandbox` with `--upgrade`.

Related pages: [common rules](../ux.md), [options and exit codes](../cli-utilisateur.md#up), [update the *la-boiste*](../../how-to/mettre-a-jour.md).

## Steps

1. Check of the state and of docker. A failure writes a `✗` line with no step label.
2. `Preparing the registry files`: writes the zot files if some are missing.
3. `Starting the agent-sandbox`: a single call to the supervisor. It builds the images then starts the services. A single line covers both.

With `--upgrade`, step 3 first rebuilds the images with `--pull`. `up --upgrade` does not compile the binaries: see [taches-mise.md](../taches-mise.md) (`upgrade`).

## Views

### V1: startup in progress

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ Starting
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ the agent-sandbox
┌─────────────────────┘
│
✓  Preparing the registry files: ready
⠴  Starting the agent-sandbox
```

No summary: the command is not finished.

### V2: success

```text
✓  Preparing the registry files: ready
✓  Starting the agent-sandbox : running (22 s)
│
└─ To check: la-boiste status.
```

With `--upgrade`, the summary is `└─ Update done.` Code 0.

### V3: startup failure

Docker fails, or the supervisor refuses. The supervisor message or the end of the docker output is in a sub-line.

```text
✗  Starting the agent-sandbox : failed
│    <supervisor message>
│
└─ ✗ up failed: see above.
```

With open sessions: `<n> session(s) open: up refused (--force to force)`. Code 1.

If the supervisor does not answer within the timeout, `up` also shows the last 8 lines of `<state>/supervisor.log`. The date of each line is in square brackets, dimmed, in the format `[YYYY-MM-DD HH:MM:SS]`. A log line without a date is shown as is. If the log is unreadable, `up` writes `log unreadable: <path>`.

```text
✗  Starting the agent-sandbox : failed
│    the supervisor did not start within <duration>
│    [2026-12-11 21:28:17] <log message>
│    ...
│
└─ ✗ up failed: see above.
```

### V4: failure before the steps

Docker not found or state directory not absolute:

```text
✗  <error message>
│
└─ ✗ up failed: see above.
```

zot files not written:

```text
✗  Preparing the registry files: failure
│    <error message>
│
└─ ✗ up failed: see above.
```

Code 1.

### V5: timeout exceeded

A docker command or the call to the supervisor exceeds 20 minutes.

```text
✗  Starting the agent-sandbox : timeout of 20 min exceeded
│
└─ ✗ up failed: see above.
```

Code 1.

### V6: output without a terminal

No animation, no start line, no color. Only the final lines are written.

## Transitions

| From  | Condition                            | To  | Code        |
| ----- | ------------------------------------ | --- | ----------- |
| start | docker not found, state not absolute | V4  | 1           |
| start | zot files not written                | V4  | 1           |
| start | preparation succeeded                | V1  | in progress |
| V1    | services started                     | V2  | 0           |
| V1    | supervisor refuses, or docker fails  | V3  | 1           |
| V1    | 20 minutes exceeded                  | V5  | 1           |
