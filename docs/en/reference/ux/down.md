# Interface: `la-boiste down`

This sheet describes what `la-boiste down` writes to the screen.

Location: host. Title: `Stopping` / `the stack`.

Related pages: [common rules](../ux.md), [command](../cli-utilisateur.md#down).

## Steps

`down` stops all the services of the project, in this order: agent-sandbox, vmcp (if present), guard, registry, buildkit. The volumes stay.

With a running supervisor, there is one step: `Stopping the supervisor`. The supervisor itself stops the whole stack before exiting. The line is written when its process has finished (2 minutes at most).

Without a supervisor, there is one step: `Stopping the containers`. The command runs the same `docker compose stop`.

## Views

### V1: shutdown in progress

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ Stopping
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ the stack
┌─────────────────────┘
│
⠴  Stopping the supervisor
```

### V2: success with a supervisor

```text
✓  Stopping the supervisor
│
└─ la-boiste stopped: all services are down, volumes kept.
```

Code 0.

### V3: success without a supervisor

```text
✓  Stopping the containers
│
└─ la-boiste stopped: all services are down, volumes kept.
```

Code 0.

### V4: container shutdown failure

```text
✗  Stopping the containers : failure (docker, code 1)
│    Error response from daemon: …
│
└─ ✗ down failed: see above.
```

Code 1.

### V5: supervisor shutdown failure

The stop call fails, or the supervisor does not exit within 2 minutes.

```text
✗  Stopping the supervisor : timeout of 2 min exceeded
│
└─ ✗ down failed: see above.
```

Code 1.

### V6: failure before the step

Docker not found:

```text
✗  <error message>
│
└─ ✗ down failed: see above.
```

Code 1.

## Transitions

| From  | Condition                              | To  | Code        |
| ----- | -------------------------------------- | --- | ----------- |
| start | docker not found                       | V6  | 1           |
| start | shutdown started                       | V1  | in progress |
| V1    | the supervisor stops                   | V2  | 0           |
| V1    | no supervisor, containers stopped      | V3  | 0           |
| V1    | no supervisor, shutdown fails          | V4  | 1           |
| V1    | stop call fails, or 2 minutes exceeded | V5  | 1           |
