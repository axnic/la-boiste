# Daemon reference

This document lists the facts about the Daemon: its processes, files, channels, states, timings and limits. > **In short.** One Daemon runs for each running environment. `start` starts it, detached. It holds a lock in the state directory, starts the sandbox, runs only the approved commands, and serves up to three services over the vsock channel: the registry proxy, the SSH agent filter and the MCP aggregator, each one only when the configuration needs it. If it dies, the next SSH connection starts it again, but only while the file equals the frozen copy. `stop` runs the stop sequence. This page owns the state directory files, the restart rule and the stop sequence.

For the reasons, see [About the Daemon](about.md). The steps are in [How to check and restart the Daemon](how-to-operate.md). The terms are in the [Glossary](../glossary.md).

The times are approximate. They come from an Apple Silicon Host and msb 0.8.5.

## Process

| Item | Value |
|---|---|
| Count | One Daemon for each running environment. |
| Start | `la-boiste start`. The CLI starts the Daemon as a detached process in its own session (`setsid`). It has no terminal. |
| Restart | The `ProxyCommand` of the SSH client runs the internal command `la-boiste connect`. If the Daemon is dead, this command starts it again. It does this only while the hash of the file equals the hash of the frozen copy of the last `start`. Then it waits until the Daemon is ready. If the file differs, the connection fails and the message tells the user to run `start`. This page owns this rule. |
| Input | The frozen copy of the resolved configuration, with no secret value. `start` saves it in the state directory. |
| Commands | The Daemon runs only the approved commands, after its restart or to renew a credential. |
| Stop | `la-boiste stop`. See [Stop sequence](#stop-sequence). |
| System service | None. No `launchd`, no `systemd`, no root access. |
| Command of the process | `la-boiste daemon`. It is internal. Users do not type it. |

## Locks

The Daemon takes an exclusive `flock` on a lock file in the state directory. A held lock means that the process is alive. A second Daemon for the same environment cannot start. The lock file holds the process ID for information only. The CLI removes the lock file after the process stops.

## State directory

The Daemon writes only in the state directory of the environment.

| Location | Value |
|---|---|
| Default | `$XDG_RUNTIME_DIR/la-boiste/<name>/`, or `~/.local/state/la-boiste/<name>/` if the variable is not set. macOS does not set `XDG_RUNTIME_DIR` by default, so the path is then `~/.local/state/la-boiste/<name>/`. `start` prints the path of the `ssh_config` file in it. |
| Mode | 0700 |

On Linux, `XDG_RUNTIME_DIR` is often a `tmpfs` folder that the system removes at the last logout and at a reboot. Then the state directory is lost: the frozen copy, the approved commands, the login key and the `ssh_config`. Not known: Linux is not known to work. Run `la-boiste start` again after such a loss.

The directory holds these files.

| File | Content |
|---|---|
| `daemon.lock` | The lock of the Daemon, and its process ID. |
| `rebuild.lock` | Held by `rebuild`, and by a `start` that builds or creates again, from the end of the image builds until the command ends. While it is held, `connect` refuses the connection, so an SSH client cannot start the old sandbox again. |
| `ready` | Written when the provisioning succeeds. Removed when the sandbox does not run, and when the Daemon stops. |
| Host sockets, `*.sock` | One Unix socket for each service. Mode 0600. |
| `daemon.sock` | The control socket. `status` asks the setup of the sandbox and the state of the services on it. Mode 0600. See [Control socket](#control-socket). |
| Proxy state | The proxy token, the CA certificate and the CA key of the registry proxy. Mode 0600. The Daemon keeps them between restarts, so the sandbox keeps trusting the CA. |
| `daemon.log` | The log of the Daemon. |
| `ssh_config`, `login_key` | The SSH settings and the login key for the environment. Written by the CLI. |
| `frozen.json` | The resolved configuration of the last `start`, with no secret value. Written by the CLI. |
| `approved.json` | The exact command strings that the user approved. Written by the CLI. |
| `config_file` | The path of the configuration file of the last `start`. Used by `list`. |
| `built-<image>.dockerfile`, `built-<image>.context` | The Dockerfile of the last build of an image, and the hash of its build context. `<image>` is `sandbox` or `mcp-<server>`. Written by the CLI at each build. [`plan`](../cli/commands.md#plan) compares them with the current inputs. |
| `stop-error` | Why the last stop sequence failed. The Daemon writes it before it exits, and `stop` reads it. |
| `stop-report` | The names of the processes that the stop sequence killed after the TERM grace. The Daemon writes it, and `stop` prints it on `stderr` and removes it. |
| `guest_known_hosts` | The content of `/etc/ssh/ssh_known_hosts` of the sandbox, from `knownHosts` (the key of each `"auto"` domain comes from `Boistefile.lock`). The CLI writes it when it prepares the start. The provisioner of the Daemon reads it and writes the file in the sandbox. See [Sandbox fields written at each start](../sandbox/reference.md#sandbox-fields-written-at-each-start). |
| `host_key` | The SSH host key of the environment (ed25519, no passphrase, mode 600). `start` makes it once with `ssh-keygen`. Each time the Daemon creates a sandbox, it copies the key to `<MSB_HOME or ~/.microsandbox>/sandboxes/<name>/ssh/host_ed25519` (folder 700, file 600), after `msb create` and before the first `ssh serve`. If msb has a key already, the Daemon keeps it. If the copy fails, the Daemon logs a warning and the sandbox works with a new msb key. A sandbox that was created before this change keeps its msb key until it is created again. `remove` deletes the state directory, and the key with it. The key stays on the Host: the agent cannot read it. This page owns this rule. |
| `known_hosts` | The SSH host keys of the sandbox. The Daemon removes this file when it provisions a new sandbox. The sandbox has the key of `host_key`, so the SSH client accepts it again at the first connection (`accept-new`) with no alarm. This page owns this rule. |

The CLI and the Daemon never edit `~/.ssh`. See [CLI and the Host](../cli/host-integration.md) for all files that the product writes.

## Services

Each service is a host socket in the state directory. A route links the host socket to a vsock port. A guest relay in the sandbox links the vsock port to a local address.

| Service | Daemon side | Sandbox side |
|---|---|---|
| Registry proxy | Runs in the Daemon. HTTPS proxy with its own CA and one token for each sandbox. It exists only when the image has a container engine or `toolset.registries` is not empty. | A guest relay on a local TCP port. The container engine uses it as its HTTP and HTTPS proxy. |
| SSH agent filter | Lists and signs with the declared keys only. It exists only when the file declares a signing key (`sshAgent`). | A guest relay on a Unix socket. The agent user gets `SSH_AUTH_SOCK` for it. |
| MCP aggregator | One MCP server for all the MCP servers. It reaches a stdio server through the msb SDK, and an HTTP server on the port of its MicroVM. It exists only when `toolset.mcp.servers` is not empty. | A guest relay on one local URL: `http://127.0.0.1:4483/mcp`. |

The sandbox has no network route to the Host. The vsock channel is the only path to the services of the Daemon.

### Registry proxy

- It serves every public registry by default. See [Network reference](../sandbox/network-reference.md#registry-proxy).
- It adds registry credentials on the Host.
- It allows a push only to the repositories that match the declared globs.
- It renews credentials that come from a command or a store after a 401 answer.
- It installs its CA in the sandbox so that the container engine trusts it.
- The relay of the proxy listens on the guest loopback port 5000. A `registry:2` that listens on `localhost:5000` in the sandbox collides with it: the sandbox gets `407` (proxy token required). This is an expected constraint, not a defect. Pick another port for your registry.
- A bad registry token breaks every pull through the proxy, public images included.
- The message "upstream registry did not answer" can hide a refusal of the upstream registry (`DENIED`).
- If a credential source has no value at start, the Daemon skips that registry and writes a warning in its log.

See [Value sources](../cli/host-integration.md#value-sources) for the sources.

### MCP aggregator

| Item | Value |
|---|---|
| URL in the sandbox | `http://127.0.0.1:4483/mcp`. It does not change when the user adds a server. The service does not exist when the file declares no server. |
| Features | Tools, prompts, resources, resource templates, completions, logging, progress, cancellation, and `list_changed`. `resources/subscribe` works. A request of a server (sampling, roots, elicitation) goes to the client that owns the call. |
| Prefix | Tools `<server>_<tool>`, prompts `<server>_<name>`, resources with the URI `boiste://<server>/...`. |
| Prefix scope | The aggregator prefixes names and URIs only. It does not change a tool name in the text of a prompt or a resource. |
| Capabilities of a backend session | `perClient`: the capabilities of its client (sampling, elicitation, roots) and only those, so a server sends no request that its client cannot answer. `shared`: all the capabilities that the aggregator can route. |
| Request of a `shared` server | It goes to the client of the call in progress. It fails with an error that names the server when no call is in progress, when calls of more than one client are in progress, or when that client lacks the capability. `roots/list` follows the same rule. |
| Subscriptions | `perClient`: `resources/subscribe` goes to the backend session of the client. `shared`: the aggregator counts the subscribed sessions of each URI. `resources/updated` goes to the subscribed sessions only. |
| Logging | The logger name is `<server>/<logger>`, or `<server>` when the server gives none. `logging/setLevel` goes to the backend sessions of that client, and only to a server that declares `logging`. |
| Completions | The aggregator finds the server from the prompt name or the resource URI of the reference, removes the prefix and sends the request to that server. |
| Progress | A server progress goes only to the session that made the call. |
| Cancellation | A cancellation of the client cancels the call to the server. |
| `stdio` server (`transport: "stdio"`) | The aggregator runs the command in the MicroVM and uses its input and output through the msb SDK. Without `command`, the server runs the command of its image. |
| `streamable-http` server (`transport: "streamable-http"`) | The aggregator connects to `port` (required) and `path` (optional, default `/mcp`) of the MicroVM. |
| Sessions | `sessions` in the configuration: `perClient` (one backend session and, for stdio, one process for each client) or `shared` (one for all clients). A `perClient` server starts at the first session, so the first `tools/list` right after `initialize` can be empty. |
| Dead server | Its tools leave the list. A call gives a tool error that names the server. The other servers keep working. |
| Restart of a server | The Daemon starts it again after 1 s, with a delay that doubles up to 30 s. The tools come back in the same session. The aggregator sends `list_changed`. |
| Server that does not start | A warning. `start` succeeds. The Daemon tries again with the same growing delay, and the log shows each try. |
| Limits | 2 minutes for each call and 1 MiB for each answer. A call over a limit gives a tool error that names the server. The values are not configurable. |
| Daemon restart | The MicroVMs of the servers do not survive a restart of the Daemon. Their volumes do. |
| HTTP server | It must listen on `0.0.0.0` in its MicroVM. A server on `127.0.0.1` is not reachable, and the aggregator shows no tool. |
| Protocol | The aggregator speaks `2025-11-25` to the servers. The stateful HTTP handler of the Go SDK does not serve `2026-07-28`. |

### SSH agent filter

| Request | Answer |
|---|---|
| List keys | Only the declared keys. |
| Sign | Allowed with a declared key, for any data. Refused with any other key. The filter does not check what it signs, so a declared key can also authenticate an SSH connection. |
| Add, remove, lock, unlock | Refused. |
| Extension | Not supported. |

The filter connects to the Host SSH agent for each request. So it works after the Host agent restarts. Signing uses SSH keys only. GPG and X.509 signing are not supported. The Daemon log has one line for each list request, and one line with the fingerprint of the key for each sign request.

### Control socket

The Daemon opens the control socket `daemon.sock` in the state directory after the services start. It closes it when it exits. Only `la-boiste status` uses it.

| Item | Value |
|---|---|
| Request | Open a connection. No request text. |
| Answer | One JSON object, then the Daemon closes the connection. `setup` is `{state, error}`: the outcome of the [provisioning](#provisioning) steps that prepare the sandbox. `services` is a list with one item for each service, in the order of start: `name`, `state`, `detail`, `error`, `servers` for the MCP aggregator, and `requests` and `bytes` for the registry proxy. |
| Time bound | 2 seconds for the connection and the answer. After 2 seconds, `status` shows `no answer` for each service. `status` never waits longer. |
| Unreadable answer | The Daemon answered, but `status` cannot read the answer: the Daemon is of another version of la boiste. `status` shows `✗ Daemon running pid <pid> unreadable answer` on the Daemon line, and no line for the services. It counts as one problem. `status` also reads the answer of an older Daemon: a JSON list of the services, where the service `provision` is the setup. |
| `state` of `setup` | `done`: the last setup succeeded. `pending`: the sandbox is not set up in the current MicroVM yet. `failed`: the last setup failed, and `error` tells why. When the MicroVM stops, it goes back to `pending`. |
| `state` of a service | `running`: its last provisioning succeeded. `starting`: it is not provisioned in the current MicroVM yet. `failed`: its last provisioning failed, and `error` tells why. When the MicroVM stops, each service goes back to `starting`. |
| `detail` | Registry proxy: the address in the sandbox, and the number of registries skipped because their password has no value. SSH agent filter: the socket in the sandbox, or `SSH_AUTH_SOCK is not set in the daemon: signing fails`. MCP aggregator: its URL in the sandbox and the number of connected clients. |
| `servers` | For each MCP server: `name`, `state` and `tools`. `state` is `up` (a session or the HTTP process of the server is up), `starting`, `dead` (the aggregator waits before it starts the server again), or `idle` (a `perClient` server with no client: it starts at the first client). `tools` is the number of tools of the server, or 0 when no client has listed them. `calls` and `errors` are the `tools/call` requests on the server and those that failed. |
| `requests`, `bytes` | Registry proxy: the requests of the sandbox, and the bytes in both directions (bodies of requests and answers). |
| Counters | `calls`, `errors`, `requests` and `bytes` live in memory. They count from the start of the Daemon and are 0 after a restart. |

### Limits of the channel

| Limit | Value |
|---|---|
| Connections for each route | 256 for all the clients of the route. A client can get fewer when other clients hold connections. |
| Transport | One vsock connection for each connection of the sandbox. No multiplexing. |

## Provisioning

After the MicroVM runs, the Daemon makes sure that the services work in the sandbox, then it sets up the sandbox: owner of the volumes, container engine, known hosts, files and commands. The Daemon does not know what the image holds: it writes and runs what the sandbox declares (see [Sandbox fields written at each start](../sandbox/reference.md#sandbox-fields-written-at-each-start)). Provisioning is a step of the sandbox, not a service. Each step checks first, so the Daemon can repair a sandbox that it takes back.

| Step | Check |
|---|---|
| Guest relay program | The size of the file in the sandbox equals the size of the file on the Host. The Daemon writes a new file, runs `sync`, then renames it. The check is the size only, not the content. This has no effect on security: the sandbox is not trusted, and a changed relay gets no more than the routes above. |
| Guest relays | A PID file and the command line of the process in `/proc`. |
| Container engine | Only when `containerEngine` is set. The Daemon installs the proxy CA and the proxy settings of the engine. The engine itself starts in a `provision` step that the library `mise` declares (`docker-start`, or `podman-prepare` for the user `agent`). |
| Known hosts | The Daemon writes `/etc/ssh/ssh_known_hosts` from the state file `guest_known_hosts`, when the file is not empty. |
| Files | The Daemon writes each entry of `files` as `root`, after it reads its values on the Host. |
| Commands | The Daemon runs each `provision` step in the order of the names. A failure of an optional step is a warning in the log. |
| SSH agent socket | The socket belongs to the agent user. |
| Volumes under `/home/agent` | Dir volumes belong to the agent user for every image, not only the managed one: msb sets the owner when it mounts them. The Daemon gives the disk volumes to the agent user. |

When the Daemon takes a sandbox back after a restart, it first kills the guest relays of the previous Daemon and starts new ones. This closes the connections that were open when the previous Daemon died.

## Supervision loop

![Supervision loop of the Daemon: lock, sockets, check, provision, ready. A failure tries again after a delay; a stopped MicroVM returns to check; a stop signal ends it.](../assets/diagrams/supervision-loop.svg)

1. The Daemon takes its lock and removes the `ready` file.
2. It opens the host sockets, the registry proxy and the filter.
3. Every second, it checks the MicroVM. It takes back a running MicroVM, starts a stopped one, or creates a new one.
4. It provisions the sandbox. After a failure of step 3 or 4, it tries again after 1 second. The delay doubles after each failure, up to 1 minute. This page owns this delay.
5. It writes `ready` after the first success.

The Daemon creates the MicroVM detached. If the Daemon dies, the MicroVM keeps running. The next Daemon takes it back.

A new sandbox gets its network policy from the frozen copy: the union of the root `allowOutbound` and `sandbox.allowOutbound`. The policy denies by default, uses TLS interception, and has a DNS proxy that answers only the declared names (unless `"@public"` is set). See [Network reference](../sandbox/network-reference.md).

## Stop sequence

This page owns the stop sequence. `la-boiste stop` and `la-boiste rebuild` use it. `stop` sends `SIGUSR1` to the Daemon. The Daemon runs the whole sequence in this order. One script runs steps 1 to 4 in the sandbox.

1. It sends TERM to `dockerd` and to every process of the agent user (the ADE server, the agent CLIs).
2. It waits up to 30 seconds for them and for `containerd` to exit.
3. It sends KILL only to the agent-user processes that remain. It never kills `dockerd` or `containerd`. It prints the names of the processes that it killed.
4. It runs `sync`.
5. It stops the MicroVM.
6. The Daemon exits.

The engines get TERM and a stop in the same wait, so there is no separate step that stops them. If an engine ignores TERM, the Daemon waits up to 30 seconds. It never sends KILL to an engine. If an engine or a killed process survives, the Daemon stops the MicroVM anyway. `stop` then reports the failure: a non-zero exit code and the names of the processes. An agent-user process that starts after the KILL is not a failure: the stop of the MicroVM ends it.

An agent-user process that ignores TERM is killed after the grace. `stop` prints its name on `stderr`. This is a report, not a failure: `stop` exits with 0. A process that ignores TERM makes `stop` last about 34 s. An ADE server can ignore TERM. The next start can find a stale lock in a volume. See [How to recover after a crash](../sandbox/how-to-recover-after-a-crash.md). See [Sandbox reference](../sandbox/reference.md) for what survives a stop.

If the Daemon is dead when you run `stop`, the CLI runs the stop sequence itself, in its own process.

On `rebuild` of a running environment, the CLI builds the images, then runs `stop`, which runs this sequence. Then the CLI removes the sandbox and creates the new one. The user does not need `stop` before `rebuild`.

During the sequence, the supervision loop does not start the MicroVM again.

A signal to the Daemon alone closes the host sockets and leaves the MicroVM running. Only the stop sequence stops the MicroVM. If a MicroVM stops in another way, the Daemon starts it again.

## Measured times

With msb 0.8.5 and the default resources.

| Event | Time |
|---|---:|
| Start with `docker` (the Daemon starts the engine) | 1.6 s |
| Start with no engine | 0.4 s to 0.6 s |
| `ready` again after a manual `msb stop`, with `docker` | 3.8 s |
| `ready` again after a manual `msb stop`, with no engine | 0.6 s |
| Stop, no engine | 0.4 s |
| Stop with `docker`, no agent process running | 1.4 s |
| Stop with a process that ignores TERM | about 34 s |

## Exit and error behavior

| Situation | Behavior |
|---|---|
| Lock held by another process | The Daemon exits with an error. |
| Missing configuration value | The Daemon exits with an error. |
| Command that is not in the approved set | The Daemon does not run it. |
| Registry secret not set | The Daemon skips that registry and starts. |
| Provisioning fails | The Daemon does not write `ready`. It tries again. |
| The CLI waits too long for `ready` | The CLI reports an error and points to the log. |

For the exit codes of the CLI, see [Exit codes](../cli/commands.md#exit-codes).

## Known limits

- A connection from the sandbox stays blocked between the death of the Daemon and the start of the new one.
- The sandbox has no services while no Daemon runs. This does not leak anything.
- A process in the sandbox, for example root, can open a vsock port directly, not through a guest relay. On a port with a route, it reaches the same service as the relay, with no more rights. On a port with no route, it reaches nothing.
- The SSH agent filter signs any data, so the declared key also authenticates over SSH. See [Known limits](../security-model.md#known-limits).
- The other limits are in [Known limits](../security-model.md#known-limits).
