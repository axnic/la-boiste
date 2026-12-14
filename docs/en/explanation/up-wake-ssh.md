# Difference between `up`, `wake` and `ssh`

This page explains what `la-boiste up`, `la-boiste wake` and `la-boiste ssh` are for, and why you can't swap one for another.

Related pages: [lifecycle](cycle-de-vie.md), [component interactions](interactions.md), [user CLI commands](../reference/cli-utilisateur.md), [set the idle timeout](../how-to/delai-d-inactivite.md).

## In short

| Command       | Who calls it                        | What it does                                                                                       | What it does not do                              |
| ------------- | ----------------------------------- | -------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| `la-boiste up`   | you                                 | Builds the images, then starts the stack: agent-sandbox, registry, and vMCP if there are backends. | It relays no connection.                         |
| `la-boiste wake` | you, or a script                    | Starts the supervisor if it is not running, then restarts its idle timer.                          | It does not start the agent-sandbox.             |
| `la-boiste ssh`  | the `ProxyCommand` of the ssh block | Opens a session, starts the agent-sandbox if needed, then relays the connection.                   | You do not run it by hand: you run `ssh la-boiste`. |

## `up`: build and start the stack

- `up` builds the images, vMCP included, on every call.
- It builds the images, then starts `guard`, the agent-sandbox, `registry`, `buildkit` and the vMCP if `vmcp.yaml` exists.
- It refuses to run if a session is open. `--force` overrides this refusal.
- `up` builds the images on every call. `--upgrade` only adds `--pull` (`docker compose build --pull`), then the services are recreated.

Use it for the first start, and after a configuration or image change. See [Update the *la-boiste*](../how-to/mettre-a-jour.md).

## `wake`: keep the supervisor awake

- `wake` starts the supervisor if it is not running.
- It restarts its idle timer (`BOISTE_IDLE_MINUTES`).
- It does not start the agent-sandbox and relays nothing.
- It writes nothing in normal operation. Exit code 0.

Reference page: [`la-boiste wake`](../reference/ux/wake.md).

## `ssh`: open a session

- `la-boiste ssh` is called by the `ProxyCommand` of the ssh block. You type `ssh la-boiste`, and ssh runs it.
- It checks the SSH certificate, then starts the supervisor if it is not running.
- It opens a session on the supervisor for the whole length of the connection. An open session keeps the agent-sandbox on.
- If sshd does not answer, the supervisor starts the agent-sandbox and waits for sshd, up to 180 seconds. Two steps are then shown on stderr, each with a spinner: `Starting the agent-sandbox`, then `Waiting for sshd`. stdout stays reserved for the SSH stream.
- If the agent-sandbox is already running, nothing is shown.
- It then relays the connection to sshd.

Reference page: [`la-boiste ssh`](../reference/ux/ssh.md).

## Which one to choose

```mermaid
flowchart TD
  Q{"What do you want to do?"}
  Q -->|"install or change the stack"| UP["la-boiste up"]
  Q -->|"open a terminal in the agent-sandbox"| SSH["ssh la-boiste<br/>(calls la-boiste ssh)"]
  Q -->|"avoid the stop when idle"| WAKE["la-boiste wake"]
```
