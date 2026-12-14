# Interface: `la-boiste wake`

This sheet describes what `la-boiste wake` writes: nothing in normal operation.

Location: host. No header, no symbol.

`wake` starts the supervisor if it is not running, then queries it. The call restarts the idle clock. The command does not start the agent-sandbox and relays nothing: that is the job of [`la-boiste ssh`](ssh.md).

Related pages: [common rules](../ux.md), [command](../cli-utilisateur.md#wake), [set the idle timeout](../../how-to/delai-d-inactivite.md).

## Views

### Timer restarted

The supervisor answers, either already running or started by the command within 5 seconds. Nothing on stdout, nothing on stderr. Code 0.

### Supervisor not started

No answer after 5 seconds. One line on stderr, code 1:

```text
la-boiste: the supervisor did not start within 5s: read <state>/supervisor.log
```

### Launch failure

The path of `la-boiste` or the state directory is not absolute, or the launch fails. One `la-boiste: <message>` line on stderr, code 1.

## Transitions

| From  | Condition                            | To                     | Code |
| ----- | ------------------------------------ | ---------------------- | ---- |
| start | the supervisor answers               | timer restarted        | 0    |
| start | no supervisor, it answers within 5 s | timer restarted        | 0    |
| start | no answer after 5 s                  | supervisor not started | 1    |
| start | launch refused                       | launch failure         | 1    |
