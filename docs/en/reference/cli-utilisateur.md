# Reference: user CLI

This page lists all the commands of `la-boiste`, the program that runs on the host, with their arguments, options and exit codes.

The host is the owner's machine (macOS or Linux), where `la-boiste`, the supervisor and Docker run. Behavior on Linux is not verified end to end.

Related pages:

- [agent-sandbox CLI](cli-agent-sandbox.md): the `la-boiste-agent` commands.
- [mise tasks](taches-mise.md): `install`, `build`, `upgrade` and the repository's other tasks.
- [Environment variables](variables-d-environnement.md).
- [User interface](ux.md) and the `ux/` sheets: what each command writes.
- [Role of the CLI](../explanation/lieux/cli.md) and [host CLI](../explanation/lieux/cli-utilisateur.md).

## Syntax

```text
la-boiste <command> [<subcommand>] [arguments] [options]
```

With no argument, `la-boiste` prints the help (code 0). `--help` gives the help of a command or a group. There are no other global options.

## Exit codes

| Code | Case                                                    |
| ---- | ------------------------------------------------------- |
| 0    | Success.                                                |
| 1    | Any other error, including `status` when a line is KO.  |
| 2    | Usage error: unknown command, argument or option.       |
| 10   | `supervisor run`: agent-sandbox stopped for inactivity. |

## Command inventory

| Command                                                                     | Role                                                | Shown in help |
| --------------------------------------------------------------------------- | --------------------------------------------------- | ------------- |
| [`up`](#up)                                                                 | Build and start the agent-sandbox.                  | yes           |
| [`down`](#down)                                                             | Stop all the project's services and the supervisor. | yes           |
| [`status`](#status)                                                         | Show the state as seen by the supervisor.           | yes           |
| [`mcp list`](#mcp), [`mcp add`](#mcp), [`mcp remove`](#mcp)                 | Manage the MCP servers linked to the vMCP.          | yes           |
| [`registry list`](#registry), `add`, `remove`, `refresh`, `status`, `token` | Manage the registries read by zot and their tokens. | yes           |
| [`wake`](#wake)                                                             | Restart the inactivity timer.                       | yes           |
| [`ssh`](#ssh)                                                               | Internal ssh command (ProxyCommand).                | yes           |
| [`supervisor run`](#supervisor)                                             | The supervisor loop.                                | no (hidden)   |

The mise tasks (`install`, `build`, `upgrade`, `dotfiles:set`...) are not `la-boiste` commands: they are in [taches-mise.md](taches-mise.md).

## up

`la-boiste up [--upgrade] [--force]`

Prepares the zot files, starts the supervisor if it is not running, then asks it to recreate the services.

| Option      | Default | Effect                                                                                                                                                                      |
| ----------- | ------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `--upgrade` | no      | Adds `--pull` to the `docker compose build` that `up` runs on every call: the base images are downloaded again. Then recreates the services. Does not compile the binaries. |
| `--force`   | no      | Runs despite open ssh sessions.                                                                                                                                             |

Steps:

1. Checks that the state folder is an absolute path and that `docker` is found.
2. Writes the zot files if one is missing (`config.json`, `htpasswd` or `credentials.json`).
3. Starts the supervisor (detached) if it does not answer.
4. Asks the supervisor to recreate `guard`, `agent-sandbox`, `registry`, `buildkit` and, if `vmcp.yaml` exists, `vmcp`: it writes `buildkitd.toml`, runs `docker compose build` (with `--pull` if `--upgrade`), then `docker compose up -d --build --force-recreate`.

With open sessions and without `--force`, the supervisor refuses: `<n> session(s) open: up refused (--force to force)`.

Maximum timeout: 20 minutes (supervisor call and docker command). Sheet: [ux/up.md](ux/up.md).

## down

`la-boiste down`

No options. Shuts down all the project's services, in this order: `agent-sandbox`, `vmcp` and `mcp-boiste` (if there is a vMCP), `guard`, `registry`, `buildkit`. With a supervisor: asks it to stop the whole stack, then to exit, and waits for it to finish (2 minutes at most). Without a supervisor: runs `docker compose stop` directly on the project's services. Volumes are kept. Final message: `la-boiste stopped: all services are down, volumes kept.` Sheet: [ux/down.md](ux/down.md).

## status

`la-boiste status`

No options. Asks the supervisor for its checks and prints them, one line per check. Code 1 if a line is KO. A stopped supervisor is not an error: `Supervisor stopped: run la-boiste up.` with code 0. Each call restarts the inactivity clock. Lines: [statut.md](statut.md). Sheet: [ux/status.md](ux/status.md).

## mcp

A group with no action of its own: `la-boiste mcp` alone prints the group's help. Guide: [../how-to/mcp.md](../how-to/mcp.md). Sheet: [ux/mcp.md](ux/mcp.md).

| Subcommand   | Arguments      | Effect                                                                                                                                |
| ------------ | -------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `mcp list`   | none           | Prints each `mcp.json` entry with its state, then `N MCP reachable, M failing.` (with `, K unknown status` if K > 0). Writes nothing. |
| `mcp add`    | `<name> <url>` | Adds the entry to `mcp.json`, regenerates `vmcp.yaml`, then notifies the supervisor.                                                  |
| `mcp remove` | `<name>`       | Removes the entry, regenerates `vmcp.yaml`, then notifies the supervisor.                                                             |

Rules for `mcp add`:

| Item       | Rule                                                                                                                                                                                                                                                                                          |
| ---------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `<name>`   | Lowercase letters, digits and `-` (`^[a-z0-9-]+$`).                                                                                                                                                                                                                                           |
| `<url>`    | `http` or `https` scheme, host present, no credentials in the URL (`user:pass@`), no parameter whose name contains `bearer`, `authorization`, `token`, `secret`, `password`, `api-key`, `api_key`, `apikey`, `key`, `sig`, `session`, `cookie`, `credentials` or `pwd` (upper or lower case). |
| Duplicate  | Refused: `"<name>" is already in <mcp.json> (mcp remove first)`.                                                                                                                                                                                                                              |
| Type       | `mcp add` writes `type: http`.                                                                                                                                                                                                                                                                |
| Validation | `vmcp.yaml` is validated before anything is written, by `thv vmcp validate` in a throwaway container of the `boiste-vmcp:0.68.0` image (`BOISTE_VMCP_IMAGE` changes the image). The container has `--pull never --network none --read-only`.                                                  |

The vMCP image is named in `compose.yaml`: `${BOISTE_VMCP_IMAGE:-boiste-vmcp:0.68.0}`. `mise run install` builds it (task `image:build`), so `mcp add` works before the first `up`. `la-boiste up` then rebuilds all the images on every call, the vMCP included, even without a backend.

Order of writes: validation, `vmcp.yaml`, `mcp.json`, then `Updating the vMCP`. If a rule is refused or validation fails, nothing is written.

vMCP update: the command sends `Refresh(TARGET_VMCP)` to the supervisor. The supervisor rereads the backends, then recreates the vMCP right away if there are no sessions, or when the sessions close otherwise. Running MCP sessions are cut. Without a supervisor, nothing is sent: the next `up` recreates the vMCP.

`mcp remove` of the last backend: `vmcp.yaml` keeps the built-in backend, and the supervisor recreates the `vmcp` service. The command prints `<name> removed. No MCP server is linked: the vMCP runs its built-in backend.` Without a supervisor, nothing is recreated.

Only `url` entries are linked. An entry with `disabled: true` or a stdio entry (`command`) is ignored. A `url` entry with `headers` is refused.

## registry

A group with no action of its own. Guide: [../how-to/registry.md](../how-to/registry.md). Sheet: [ux/registry.md](ux/registry.md).

| Subcommand         | Arguments and options                 | Effect                                                                                     |
| ------------------ | ------------------------------------- | ------------------------------------------------------------------------------------------ |
| `registry list`    | none                                  | One line per prefix: `<host>/<prefix>  [anonymous]` or `[token <module>]`.                 |
| `registry add`     | `<host>/<prefix>`, `--creds <module>` | Adds a prefix.                                                                             |
| `registry remove`  | `<host>/<prefix>`                     | Removes a prefix.                                                                          |
| `registry refresh` | `[<host>\|<host>/<prefix>]`           | Asks for the tokens again and writes `credentials.json`.                                   |
| `registry status`  | none                                  | One line per host with a token: module, token obtained or not, dates. Never a value.       |
| `registry token`   | `<host>`                              | Replaces the token of a host declared with `--creds static`. The token is read from stdin. |

Rules for `registry add`:

| Item              | Rule                                                                                                                                                               |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Host              | Lowercase DNS name, without port or scheme.                                                                                                                        |
| Prefix            | At least one segment (`project` or `project/repository`), in lowercase, digits, `.`, `_`, `-`.                                                                     |
| Wildcard          | Forbidden: `* ? [ ] { } $ < >`.                                                                                                                                    |
| `--creds`         | `gcr`, `gh` or `static`. The default is `gcr` for a GCR host (`gcr.io`, `<region>.gcr.io`, `<region>-docker.pkg.dev`), otherwise anonymous access.                 |
| Modules and hosts | `gcr`: GCR hosts only. `gh`: `ghcr.io` only. `static`: the hosts declared with `--creds static`. A module that does not accept the host is refused.                |
| `--creds static`  | Reads the token from stdin the first time for this host. A terminal is refused. An empty token is refused (`empty token, nothing written`) and nothing is written. |
| Duplicate         | A prefix already present or covered by a shorter prefix of the same host writes nothing.                                                                           |

After a write, the command writes `buildkitd.toml`, then the zot files, then `config.json`, then sends `Refresh(TARGET_REGISTRY)` to the supervisor if it is running. The supervisor recreates `registry` and `buildkit` when the sessions close, if there are any. Without a supervisor, the change is picked up at the next `up`.

`registry refresh`: with no argument, all the hosts with a token; with a host or a prefix, only the host counts. An undeclared host is refused (`host not declared: <host>`). A failure keeps the previous token and gives code 1. The command writes `credentials.json` and updates the date of `zot/config.json` (zot then rereads its tokens). It does not go through the supervisor.

Nothing refreshes the tokens periodically. Only these commands write `credentials.json`: `registry refresh`, `registry add --creds static`, `registry token`, `registry remove` (which rewrites the zot files) and `up` when a zot file is missing.

Tokens are never printed. `gcloud` and `gh` are looked up in `/opt/homebrew/bin`, `/usr/local/bin`, `/usr/bin` and `/bin` (`PATH` is not read). `GCLOUD_BIN` and `GH_BIN` give another path.

## wake

`la-boiste wake`

No options. Starts the supervisor (detached) if it does not answer, then queries it. The call restarts the inactivity clock. Does not start the agent-sandbox and does not relay anything. Sheet: [ux/wake.md](ux/wake.md).

## ssh

`la-boiste ssh [<host>] [<port>]`

| Argument | Default                                      | Effect                               |
| -------- | -------------------------------------------- | ------------------------------------ |
| `<host>` | `127.0.0.1`                                  | Address of the agent-sandbox's sshd. |
| `<port>` | `BOISTE_SSH_PORT` variable, otherwise `2222` | sshd port.                           |

This is the `ProxyCommand` of the ssh block (`<repository>/bin/la-boiste ssh %h %p`). Steps:

1. Checks the `<state>/ssh/boiste-cert.pub` certificate. The command never signs. A certificate that is missing, expired or valid for less than 30 days gives code 1 and the message `mise run ssh:certificate:renew`.
2. Starts the supervisor if it does not answer (5 seconds of waiting at most).
3. Opens a session on the supervisor for the whole connection. If sshd does not answer, the supervisor starts the agent-sandbox and waits for sshd for up to 180 seconds.
4. Relays stdin and stdout to sshd.

Only sshd's bytes go to stdout. Sheet: [ux/ssh.md](ux/ssh.md).

## supervisor

`la-boiste supervisor run`

Hidden command. `ssh`, `wake` and `up` start it detached, with output in `<state>/supervisor.log`. It is not meant for direct use. Component: [../explanation/composants/superviseur.md](../explanation/composants/superviseur.md). Sheet: [ux/supervisor.md](ux/supervisor.md).

| Item               | Value                                                                                                                                       |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------- |
| Socket             | `<state>/supervisor.sock`, mode 0600, connections from another user closed, no TLS.                                                         |
| Lock               | `flock` on `<state>/supervisor.sock.lock`. A second supervisor exits with `supervisor already running`.                                     |
| Cycle              | Every 15 seconds.                                                                                                                           |
| Port relay         | Synchronized every 5 seconds.                                                                                                               |
| Inactivity timeout | `BOISTE_IDLE_MINUTES`, default 30, `0`: never stops. Any other value (non-integer or negative) stops the startup.                           |
| gRPC link CA       | Read from `<state>/run/pki`. Without it: ``gRPC CA missing: <path>: run `mise run install` (or `mise run grpc:ca`) before the supervisor``. |

Exit codes: 0 after a signal or when the agent-sandbox container is stopped; 10 after a stop for inactivity; 1 on a startup error.

The supervisor's gRPC API is described further down, in the "Supervisor gRPC API" section.

## Supervisor gRPC API

The supervisor serves four calls on its Unix socket. The contract is `internal/rpc/rpc.proto`, package `boiste.rpc.v1`, service `Supervisor`. `la-boiste` is its only caller.

| Call      | Request                      | Effect                                                                                                                                                                                                                       | Client timeout |
| --------- | ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------- |
| `Status`  | empty                        | Returns the list of checks. Restarts the inactivity clock.                                                                                                                                                                   | 10 s           |
| `Stop`    | `graceful`                   | Closes the relay, stops the whole stack (`agent-sandbox`, `vmcp`, `guard`, `registry`, `buildkit`), then ends the supervisor (code 0). With `graceful`, refuses if a session is open. `la-boiste down` does not use `graceful`. | 10 s           |
| `Refresh` | `target`, `upgrade`, `force` | Applies a change (table below).                                                                                                                                                                                              | 20 min         |
| `Session` | empty                        | Stream held open for a whole ssh connection. Counts as a session. Sends an empty event when sshd answers.                                                                                                                    | no timeout     |

`Refresh` targets:

| Target            | Effect                                                                                                                                                                      |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TARGET_VMCP`     | Rereads the backends in `mcp.json`. Recreates `vmcp`, even with no backend (it keeps its built-in backend). Waits for the sessions to end.                                               |
| `TARGET_REGISTRY` | Recreates `registry` and `buildkit`. Waits for the sessions to end.                                                                                                         |
| `TARGET_SANDBOX`  | Recreates the project's services right away (`up`). Refuses if sessions are open, unless `force`. Builds the images on every call; with `upgrade`, the build adds `--pull`. |

An unknown target gives the error `unknown target`.

## Agent gRPC API

The `la-boiste-agent` server serves one call, `Status.Get`, on port 4484, over mTLS (TLS 1.3, client certificate required).

| Caller (certificate name) | Right                        |
| ------------------------- | ---------------------------- |
| `boiste-supervisor`       | `Status.Get`                 |
| `boiste-agent-cli`        | `Status.Get`                 |
| any other name            | refused (`PermissionDenied`) |

A method that is not in the list is refused.

## Environment variables

The full list is in [variables-d-environnement.md](variables-d-environnement.md).

## Platforms

| Item      | Finding                                                                                                                |
| --------- | ---------------------------------------------------------------------------------------------------------------------- |
| SSH agent | The ssh block names no agent: ssh uses `$SSH_AUTH_SOCK`. Not verified on Linux.                                        |
| zot image | `ghcr.io/project-zot/zot:v2.1.23`, for linux/amd64 and linux/arm64. Not verified on Linux.                             |
| Guard     | The REJECT rule targets the address of `host.docker.internal` resolved in the container. Not verified on a real Linux. |
