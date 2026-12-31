# Observe

## Status and logs

```sh
la-boiste list
la-boiste status
la-boiste logs -f
```

| Command | Shows |
|---|---|
| `list` | The sandboxes of the Host. `-q` prints the names, `--format json` the data. |
| `status` | The sandbox, the [Daemon](../architecture/daemon.md#daemon), its services, and what is stale. `--format json`. |
| `logs` | The log of the Daemon. The options go to `tail`. |
| `stop` | Stops the sandbox. Its files [stay](../architecture/lifecycle.md#what-is-kept). |

`list` gives the state of each sandbox and its changes to apply. The other commands take a name, for example
`la-boiste stop my-project`. For the details of all the sandboxes:

```sh
la-boiste list -q | xargs -n1 la-boiste status
```

When `status` says that something is stale, run `la-boiste start`.

A build writes `build-<image>.log` in the [state folder](../architecture/daemon.md#host-files). A failed build prints
its path.

If the Daemon is dead, `la-boiste start` or a new SSH connection starts it again.

> [!WARNING]
> Stop a sandbox with `la-boiste stop`, never with `msb stop`: the Daemon starts the MicroVM again, and a stop without
> the clean sequence can corrupt the cache of the container engine.

## Telemetry

Telemetry is off. It is on when you set an OTLP endpoint, and goes only to that collector. The CLI and the
[Daemon](../architecture/daemon.md#daemon) then send traces and metrics to your collector, over OTLP/HTTP. gRPC is not
supported.

```sh
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
la-boiste build
```

| Variable | Use |
|---|---|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Turns telemetry on. `..._TRACES_ENDPOINT` and `..._METRICS_ENDPOINT` also do. |
| `OTEL_EXPORTER_OTLP_HEADERS` | Headers for your collector. |
| `OTEL_SERVICE_NAME` | Service name. The default is `la-boiste`. |
| `OTEL_SDK_DISABLED=true` | Turns telemetry off. |

These variables are not for the agents. To export the traces of an agent, set its own variables in
[`sandbox.env`](../configuration/values-and-secrets.md) and allow the host of the collector. `localhost` is then the
sandbox, not your computer.

A Daemon keeps the variables of the command that started it: to change them, `stop`, then `start`.

The export covers commands, builds, MicroVMs and the registry proxy. It names your sandboxes, images, registry hosts
and repositories. It never holds secrets, headers, credentials, MCP traffic, the text of an error or the arguments of a
build step.
