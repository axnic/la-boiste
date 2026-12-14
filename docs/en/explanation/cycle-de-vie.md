# Lifecycle of the agent-sandbox

This page describes the states of the agent-sandbox, what moves it from one to the other, what keeps it from stopping, and what survives each change.

The agent-sandbox does not run all the time. It turns on when you connect. It turns off when nobody uses it any more.

This page is about the working container. For all the components together, see the [overview](fonctionnement.md).

## Two states

Docker knows "running" and "stopped". These pages distinguish two states, which apply to the whole stack.

| State   | What runs                                                                                                                  | Supervisor |
| ------- | -------------------------------------------------------------------------------------------------------------------------- | ---------- |
| **On**  | `agent-sandbox` running, sshd answers. `guard` and `buildkit` run too. `registry` runs. `vmcp` runs if there are backends. | yes        |
| **Off** | no service of the project runs any more                                                                                    | no         |

The idle timeout keeps nothing on: when it expires, the whole stack turns off.

Turning back on needs no rebuild and no reinstall: the containers and volumes still exist.

`la-boiste status` answers `Supervisor stopped: run la-boiste up.` when the stack is off.

Idle shutdown and `la-boiste down` both lead to the off state: they stop all the services of the project.

```mermaid
stateDiagram-v2
  [*] --> Off
  Off --> On: ssh la-boiste or la-boiste up
  On --> Off: idle or la-boiste down
  On --> On: la-boiste up (containers recreated)
  On --> Off: Docker or the host stops
```

If the `agent-sandbox` container stops on its own, the supervisor exits with code 0. It does not stop `guard`, `registry`, `buildkit` or `vmcp`.

## What turns it on

Two actions turn the stack on.

### An SSH connection

The `la-boiste` alias goes through `la-boiste ssh` (the ProxyCommand). This command:

1. checks the SSH certificate;
2. starts the supervisor if it is not running;
3. opens a session on the supervisor for the whole connection;
4. waits for the supervisor to say "ready";
5. relays the connection to sshd.

If sshd does not answer, the supervisor starts `guard`, `agent-sandbox`, `registry`, `buildkit`, and `vmcp` when there are backends. The supervisor waits for sshd, 180 seconds at most.

`la-boiste ssh` shows these steps on stderr, with one spinner per step, in this order: `Starting the agent-sandbox`, then `Waiting for sshd`. stdout stays reserved for the SSH stream. Nothing is shown if the agent-sandbox is already running.

`la-boiste ssh` never builds an image.

Two simultaneous connections start the stack only once. The supervisor is unique: a lock on its socket enforces this.

### `la-boiste up`

`la-boiste up` starts the supervisor if needed. It then asks it to build the images and recreate the services.

`la-boiste up` refuses while sessions are open. The `--force` option overrides this.

After `la-boiste up`, a supervisor exists. It will stop the stack when idle.

### Why the session counts from the moment it opens

Between the container start and the first connection, the supervisor could see an unused stack and stop it. The session opened by `la-boiste ssh` already exists at that point. It covers this window.

`la-boiste wake` only starts the supervisor and restarts its idle timer.

## What turns it off

### Idleness

The supervisor runs one cycle every 15 seconds. If nothing has been active for the idle timeout (30 minutes by default), it:

1. closes the port relay;
2. stops the whole stack: `agent-sandbox`, `vmcp`, `guard`, `registry` and `buildkit`;
3. exits with code 10.

The supervisor therefore lives as long as the agent-sandbox is on.

The timeout is set with `BOISTE_IDLE_MINUTES`. The value `0` disables the shutdown. See [Set the idle timeout](../how-to/delai-d-inactivite.md).

There is no duration cap. A process of the agent-sandbox does not decide its own shutdown. The decision is on the host.

### `la-boiste down`

`la-boiste down` stops all the services of the project, in this order: `agent-sandbox`, `vmcp` (if present), `guard`, `registry`, `buildkit`. The volumes are kept.

It first asks the supervisor to stop the stack, then to exit. Without a supervisor, it stops all the services directly.

The final message is: `la-boiste stopped: all services are down, volumes kept.`

Idle shutdown stops the same services.

### The update

`mise run upgrade` recompiles the binaries. It then runs `la-boiste up --upgrade`, which rebuilds the images (`--pull`) and recreates the containers.

The containers are recreated. Open sessions are cut. This is why `la-boiste up` refuses while sessions are open, unless `--force` is given.

The command does not run `git pull`. See [Update the *la-boiste*](../how-to/mettre-a-jour.md).

### The container stops on its own

If the `agent-sandbox` container is no longer running at a cycle, the supervisor logs the fact and exits with code 0. It stops nothing.

## What prevents shutdown

Only one thing keeps the agent-sandbox on: an open session, that is, a `la-boiste ssh` connection.

A port relayed to the host does not keep it on.

A command received by the supervisor (`la-boiste status`, `la-boiste wake`, and the others) also restarts the timer.

One trap: an ssh `ControlMaster` keeps its connection until `ControlPersist` ends. It counts as a session all that time. The ssh block sets `ControlPersist` to 10 minutes, below the default timeout. Do not raise this value above `BOISTE_IDLE_MINUTES`.

How to use the relay: [Relay a port](../how-to/relais-de-ports.md).

## What survives each change

| Change                             | What survives                                           | What is lost                                                                               |
| ---------------------------------- | ------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| On to off                          | volumes, containers and their file system, host folders | agent-sandbox processes and sessions, port relays, supervisor, everything that was running |
| Off to on                          | everything above                                        | nothing more; the entrypoint restarts `la-boiste-agent`                                       |
| `la-boiste up` (containers recreated) | volumes                                                 | whatever is written outside the volumes, the sessions                                      |

The agent's work is in volumes, not in the container. Do not rely on the container's file system: a recreated container starts from a blank layer.

On every start, the entrypoint:

1. restores the `machine-id` kept on the `ssh-hostkeys` volume;
2. creates the `buildx` builder;
3. copies the gRPC CA key for `la-boiste-agent`;
4. starts `la-boiste-agent _ serve` in the background;
5. starts sshd.

A preparation step that fails does not stop the start. A reachable, partly configured container is better than a container that does not start.

The managed Claude profile and the dotfiles repository are part of the image. They are written at build time, not at start.

The owner's MCPs do not follow this cycle. The *la-boiste* neither starts nor stops them.

## After a host restart

No process of the *la-boiste* restarts with the host. There is no supervisor.

The *la-boiste* starts nothing at host login. It installs no service. It does not call `launchctl`. The stack starts at the first SSH connection, or at `la-boiste up`. This first connection pays for the full start.

Docker, for its part, has a rule. The `compose.yaml` services carry `restart: unless-stopped`. When the Docker daemon restarts, it restarts the containers that had not been explicitly stopped.

- A container stopped by `compose stop` (idle shutdown, `down`) stays stopped.
- A container that was running when the host shut down may restart on its own, without a supervisor.

If it is `agent-sandbox`, the stack is on with nobody to stop it when idle. It will be again after the first connection or the next `la-boiste wake`, which restart the supervisor.

This behavior depends on the Docker daemon. It is not observed in the repository.

## Certificate renewal

Two families of certificates live during this cycle.

| Certificate            | Lifetime | Who renews it                                      | When                                                           |
| ---------------------- | -------- | -------------------------------------------------- | -------------------------------------------------------------- |
| user SSH certificate   | 365 days | the owner, with `mise run ssh:certificate:renew`   | `la-boiste ssh` refuses a certificate with less than 30 days left |
| gRPC link certificates | 6 hours  | the supervisor and `la-boiste-agent`, each for itself | every 4 hours, retry after 1 minute on failure                 |

The two sequence diagrams are in [Component interactions](interactions.md#certificate-renewal).

## Going further

- [About the supervisor](composants/superviseur.md): the loop, the port relay, the reported state
- [About the user CLI](lieux/cli-utilisateur.md): `ssh`, `wake`, `up`, `down`
- [Overview](fonctionnement.md) and [Component interactions](interactions.md)
- Guides: [Set the idle timeout](../how-to/delai-d-inactivite.md), [Update](../how-to/mettre-a-jour.md), [Diagnose](../how-to/diagnostiquer.md)
- Reference: [state files](../reference/fichiers-d-etat.md), [`status` output](../reference/statut.md)
