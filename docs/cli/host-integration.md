# CLI and the Host

This document lists what the CLI uses on the Host and what it writes there. It is a reference. For the commands, see [CLI commands](commands.md).

## External programs

| Program | Use | Required |
|---|---|---|
| `msb` (microsandbox) | Makes the MicroVMs. It also opens the SSH stream to the sandbox. The CLI must find `msb` in `PATH`. `doctor` runs `msb --version`. | Yes |
| SSH client | The ADE and `la-boiste ssh` use it. | Yes |
| `git` | `init` reads the author of the commits with `git config`. Code goes in and out of the sandbox with `git`. | No |
| `xcode-select`, `sysctl` | `doctor` on macOS: the developer tools and the memory. | No |
| Host SSH agent | Holds the private keys. The SSH agent filter asks it for signatures. | If the configuration declares a signing key (`sshAgent`) |
| `/bin/sh` and the commands of the configuration, for example `gh` or `fnox` | Give a value. See [Value sources](#value-sources). | If a value uses a `command` source |

The CLI does not need a container engine on the Host. The Host needs no root access and no system service.

The versions and the tested platforms are in [Compatibility](../../README.md#compatibility).

## Files that the CLI writes

The CLI writes the state of an environment in its [state directory](../glossary.md#state-directory). The directory is private to the user. Outside it, the CLI writes only these files (it never writes the configuration):

| File | Written by | Role |
|---|---|---|
| `Boistefile.lock`, next to the configuration | `start`, `lock` | The host keys that the CLI resolved for `knownHosts: "auto"`, with their fingerprints. The user commits it. |
| One entry in the `authorized_keys` file of msb | `start` | The login key. See [ADE login key](#ade-login-key). |

The state directory holds these files. Their names and their location are in [Daemon reference](../daemon/reference.md#state-directory).

| Content | Role |
|---|---|
| `ssh_config` | The SSH configuration of the sandbox. It sets the `ProxyCommand` to `la-boiste -c <file> connect`, with the absolute path of the configuration file, so it works from any folder. It names the login key. The ADE uses it. Its other options are `UserKnownHostsFile` (the `known_hosts` below), `StrictHostKeyChecking accept-new`, `LogLevel ERROR` and `IdentitiesOnly yes`. It sets no `ForwardAgent`, `RemoteForward` or `ForwardX11`: with `ssh -F`, which `la-boiste ssh` runs, ssh reads no other configuration file, so the defaults of OpenSSH apply and nothing is forwarded. An option that you add, for example `-A`, changes this: `-A` gives the sandbox the whole SSH agent of the Host, past the SSH agent filter. |
| Login key | The private key that the SSH client uses to log in to the sandbox. One key for each environment. See [ADE login key](#ade-login-key). |
| `guest_known_hosts` | The content of `/etc/ssh/ssh_known_hosts` of the sandbox, from `knownHosts`. See [Daemon reference](../daemon/reference.md#state-directory). |
| `host_key` | The SSH host key of the environment. `start` makes it. The Daemon copies it to each new sandbox. See [Daemon reference](../daemon/reference.md#state-directory). |
| `known_hosts` | The host keys of the sandbox. The Daemon deletes it at each new sandbox, and the client writes it again. See [Daemon reference](../daemon/reference.md#state-directory). |
| Lock file | `daemon.lock`. Shows that the Daemon is alive. It holds the process number for information only. |
| Ready marker | The Daemon writes it when the sandbox and the services are up. `start` waits for it. |
| Frozen copy | The resolved configuration of the last `start`, with no secret value. The Daemon takes its configuration from this copy only. It also reads the sources of `env` and `secrets` on the Host and gives the values to msb. `connect` compares its hash with the hash of the file. |
| Approved commands | `approved.json`: the exact command strings that the user approved. Never next to the configuration. |
| `config_file` | The path of the configuration file of the last `start`. `list` reads it. |
| Sockets | The Host sockets that the Daemon serves. They are private to the user. |
| CA and token of the registry proxy | Kept in files that only the user can read. |
| Daemon log | Output of the Daemon. `logs` shows it. |

## Files that the CLI does not write

- The CLI never edits `~/.ssh`. This includes `~/.ssh/config`. To use the sandbox, the user points the SSH client to the `ssh_config` of the state directory. For example, the user gives it with the `-F` option of `ssh`.
- The CLI writes no `launchd` or `systemd` file.

## Files of msb

msb keeps its own state on the Host, in `~/.microsandbox`. This state holds the images, the volumes (sparse files), the snapshots, the disks of the builder and the sandboxes. The CLI does not write there, but its commands drive msb, which does.

- msb does not write the value of an MCP secret in this state.
- msb keeps the snapshots and the two disks of the builder (see [Builder](../sandbox/reference.md#builder)).
- The SSH access of msb uses the file `~/.microsandbox/ssh/authorized_keys`. The CLI adds one entry for each environment, and removes it with `remove`. See [ADE login key](#ade-login-key).
- La boiste publishes no SSH port: the `ssh` client reaches the sandbox through a stream of msb (`msb ssh serve --stdio`). The authentication is by key. The loopback ports of an environment are in [No route to the Host](../security-model.md#no-route-to-the-host).
- `la-boiste remove` does not clean this state, except the login key entry. To see and remove the volumes and the images that la-boiste created there, use `la-boiste volume ls|rm|prune` and `la-boiste image ls|rm|prune` (see [CLI commands](commands.md#volume)). A full cleanup of the Host also needs msb. The product defines no purge command yet.

## ADE login key

The ADE needs no key from the user. The CLI manages one login key for each environment.

1. At `start`, the CLI generates a login key in the state directory.
2. The CLI registers the public key in `~/.microsandbox/ssh/authorized_keys`, the file of msb.
3. The `ssh_config` of the state directory names this key. The ADE only needs this `ssh_config`.
4. `la-boiste remove` removes the key and its registration.

The entry in the `authorized_keys` file of msb is the one write of the CLI in the files of msb. The CLI does not touch `~/.ssh`. For the steps for the ADE, see [How to connect an ADE to a sandbox](../sandbox/how-to-connect-an-ade.md).

## Environment variables

The CLI defines no variable of its own. The user names a variable in the configuration, with `from: env:`. The CLI and the Daemon also read the standard `OTEL_*` variables: see [Telemetry](#telemetry).

Rules:

- The Daemon reads the variable when it starts.
- A Daemon that `la-boiste connect` restarts has the environment of the SSH client. This environment has no secret in general. Thus a restart after a reboot of the Host does not get the variable.
- If a registry password has no value, the Daemon skips that registry and starts. A pull or push to that registry fails. No secret leaks. The Daemon writes a warning in its log.

For a durable value, use a `command` source or a `file` source.

## Telemetry

OpenTelemetry export. This page owns the names of the spans, the attributes, the metrics and the variables. For the steps, see [How to observe la boiste with OpenTelemetry](how-to-observe-with-opentelemetry.md). For what leaves the Host, see [Telemetry in the security model](../security-model.md#telemetry).

### Switch and variables

| Item | Value |
|---|---|
| Default | Off. |
| On | One of `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` or `OTEL_EXPORTER_OTLP_METRICS_ENDPOINT` is set. |
| Off | `OTEL_SDK_DISABLED=true`, or no endpoint. |
| Protocol | OTLP over HTTP/protobuf. gRPC is not supported. |
| Other variables | The OpenTelemetry SDK reads them: `OTEL_EXPORTER_OTLP_HEADERS`, `OTEL_SERVICE_NAME` (default `la-boiste`), `OTEL_RESOURCE_ATTRIBUTES`, `OTEL_TRACES_SAMPLER`. |
| Boistefile | No field. |
| Source of the export | The Host process: the CLI and the Daemon (the same binary). Never a MicroVM. |
| Collector that is down | No command waits for it. The flush at exit lasts 5 s at most. The first export error shows one line on stderr. The next errors are not shown. |

### Spans

| Span | Attributes |
|---|---|
| `la_boiste.<command>` | One for each CLI command. The name has the name of the command only. On failure: `error.type`, the Go type of the error, not its text. |
| `la_boiste.build` | `image.name`, `builder.wait_seconds` (the wait for the builder lock and for free memory of the Host). |
| `la_boiste.builder.ensure` | `builder.action` (`reuse`, `start` or `recreate`). |
| `la_boiste.build.step` | `buildkit.step.kind` (`FROM`, `RUN`, `COPY`, ...), `buildkit.step.cached`, `buildkit.step.image` (`FROM` only). The start and end times are those of the step. Never the arguments of a step. |
| `la_boiste.msb.create`, `la_boiste.msb.start`, `la_boiste.msb.stop` | `vm.name`. |
| `la_boiste.registry.request` | `registry.host`, `registry.repository`, `registry.kind`, `http.request.method`, `http.response.status_code`, `http.response.body.size`. |
| `<mcp.method.name> <tool or prompt name>` | One for each MCP request of a client, of any kind (tools, prompts, resources, completion). Attributes: `mcp.method.name`, `mcp.session.id`, `gen_ai.tool.name` or `gen_ai.prompt.name`, `la_boiste.mcp.server`, `error.type` (`tool_error` when a tool answers with an error). |

The MCP names follow the OpenTelemetry conventions for MCP (semconv 1.39). When a client sends a trace context (`traceparent` in `_meta`), the MCP span is its child. The aggregator passes the context on to the backend server in `_meta`. The gRPC client spans of BuildKit, for example `moby.buildkit.v1.Control/Solve`, join the builder spans.

### Metrics

| Metric | Type | Unit | Attributes |
|---|---|---|---|
| `la_boiste.build.duration` | Histogram | s | `failed` |
| `la_boiste.registry.requests` | Counter | | The attributes of the registry span |
| `la_boiste.registry.bytes` | Counter | By | The attributes of the registry span, and `direction`: `request` (body of the request of the sandbox, a push) or `response` (answer sent to the sandbox) |
| `mcp.server.operation.duration` | Histogram | s | The attributes of the MCP span, except `mcp.session.id` |

### Never exported

Secrets, headers, credentials, the arguments and results of MCP tools, resource URIs, the text of an error, the arguments of a build step. There is no option to export the content.

## Value sources

A value from the Host always uses `from`, with one source. The configuration names the source. It never holds the value. The plan shows the name and the source of each value. It never shows a secret value.

| Source | How the CLI reads it | Renewal |
|---|---|---|
| `env` | A variable of the Host, read when the Daemon starts. | None. The value is gone after a reboot of the Host. |
| `command` | The output of a string that `/bin/sh -c` runs on the Host. The user approves each new or changed command. See [When a command runs](commands.md#when-a-command-runs). | The registry proxy runs the command again after a 401 answer. It runs it at most once each second. |
| `file` | The content of a file of the Host. | Not defined. |

Notes:

- The CLI removes the last newline of a file or of a command output.
- The path of a `file` source starts with `~/`, `/` or `./`. A path with `../`, or with no prefix, is a schema error. A `./` path starts at the folder of the configuration file, like the paths of mounts and Dockerfiles. The current folder has no effect: `check --config` from another folder and the Daemon read the same file. The plan shows the absolute path.
- The CLI runs identical command strings once and gives the output to each place that uses it.
- The Daemon runs only the approved commands. See [Validation of changes](commands.md#validation-of-changes).
- A source that gives no value: for a registry, the Daemon skips the registry and writes a warning. For all other values, `start` fails and names the source, for example `environment variable X is not set`.
- The registry proxy never prints the output of a failed command in an error or in the log. It logs the exit code.
- A value of the environment is never read again. Only a 401 answer starts a renewal.
- The image build supports the `env` source only.
- The approved commands run once for each process. The CLI and the Daemon are two processes, so each can run the same command once.
- The `command` of an MCP server is a different field. The CLI splits it into arguments, with quotes and no shell. No variable expands.

For the secrets that msb replaces in the sandbox, see [Secrets reference](../sandbox/secrets.md).

## Exit codes

The exit codes are in [CLI commands](commands.md#exit-codes).

## Limits

See [Known limits](../security-model.md#known-limits).
