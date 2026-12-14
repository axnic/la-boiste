# Interface: `la-boiste ssh`

This sheet describes what `la-boiste ssh` writes: nothing on stdout except the relay bytes, and one line on stderr on failure.

Location: host. No header and no symbol. When the agent-sandbox starts, one spinner per step is shown on stderr.

`la-boiste ssh` is the `ProxyCommand` of the ssh block. It checks the certificate, starts the supervisor if it is not running, opens a session on it for the whole connection, then relays ssh to sshd. If sshd does not answer, the supervisor starts the stack (`guard`, the agent-sandbox, `registry`, `buildkit`, and `vmcp` if `vmcp.yaml` exists) and waits for sshd to listen, for up to 180 seconds. These two steps are shown on stderr (see "Agent-sandbox starting").

Related pages: [common rules](../ux.md), [command](../cli-utilisateur.md#ssh), [mise tasks](../taches-mise.md), [lifecycle](../../explanation/cycle-de-vie.md).

## Certificate check

The command reads `<state>/ssh/boiste-cert.pub`. It never signs. It fails if the certificate is missing, expired or valid for less than 30 days. A recent certificate causes no write.

## Views

### Relay running

The supervisor answers, the session is open, sshd answers (if the agent-sandbox has just started, the two steps below were shown on stderr). The command copies stdin to sshd and sshd's answer to stdout. Code 0 at the end of the connection. The session closes with it. If it was the last one, the idle clock restarts.

### Certificate missing, expired or about to expire

The supervisor is not started and the relay does not begin. Only one of these lines on stderr, code 1:

```text
la-boiste: SSH certificate missing: run `mise run ssh:certificate:renew`
la-boiste: SSH certificate expired on <date>: run `mise run ssh:certificate:renew`
la-boiste: SSH certificate valid until <date>, less than 30 days: run `mise run ssh:certificate:renew`
```

Other possible messages: `la-boiste: SSH certificate unreadable: <detail>`.

### Agent-sandbox starting

sshd does not answer. The supervisor sends the command each step as it begins (`step` field of the session event). The command shows it on stderr, with one spinner per step. stdout stays reserved for the SSH stream. The two steps follow each other in this order:

1. `Starting the agent-sandbox`: the supervisor starts the stack;
2. `Waiting for sshd`: the supervisor waits for sshd to answer, 180 seconds at most.

Each spinner ends with `done` when the next step begins, or when the agent-sandbox is ready. If startup fails, the running spinner ends as a failure (`✗`), then the message of the next view is written.

If the agent-sandbox is already running and sshd answers, nothing is shown.

### Agent-sandbox not ready

After 180 seconds without sshd, or if startup fails. One line on stderr, code 1:

```text
la-boiste: supervisor: agent-sandbox not ready: <supervisor error>
```

### Supervisor not started

No answer after 5 seconds. One line on stderr, code 1:

```text
la-boiste: the supervisor did not start within 5s: read <state>/supervisor.log
```

### Relay impossible

The connection to sshd fails at the time of the relay. One `la-boiste: <connection error>` line on stderr, code 1.

## Transitions

| From                   | Condition                                     | To                      | Code |
| ---------------------- | --------------------------------------------- | ----------------------- | ---- |
| start                  | certificate missing, expired or under 30 days | certificate refused     | 1    |
| start                  | no supervisor answer after 5 s                | supervisor not started  | 1    |
| start                  | supervisor reached, sshd answers              | relay running           |      |
| start                  | supervisor reached, sshd does not answer      | agent-sandbox starting  |      |
| agent-sandbox starting | sshd answers within 180 s                     | relay running           |      |
| agent-sandbox starting | timeout exceeded or startup fails             | agent-sandbox not ready | 1    |
| relay running          | connection to sshd refused                    | relay impossible        | 1    |
| relay running          | end of the ssh connection                     | end                     | 0    |
