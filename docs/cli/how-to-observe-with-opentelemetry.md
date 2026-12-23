# How to observe la boiste with OpenTelemetry

> **In short.** Set `OTEL_EXPORTER_OTLP_ENDPOINT` and run `la-boiste build`. The CLI and the Daemon then send traces and metrics to your collector over OTLP/HTTP. Nothing is sent without this variable. The names of the spans and metrics are in the [reference](host-integration.md#telemetry).

This guide shows how to see the traces of a build in a local collector.

## Before you start

- You have la-boiste 0.1.0 or later, and msb. See [Install in the README](../../README.md#install).
- You have a Boistefile with an image to build. See [Your first sandbox with Claude Code](../getting-started.md).
- You have a container engine on the Host to run the collector, or a collector of your own that accepts OTLP over HTTP. La boiste does not supply one.
- The protocol is OTLP over HTTP/protobuf. gRPC is not supported.

## Steps

1. Start a local collector. This command was not run for this guide (not known). It uses the image `grafana/otel-lgtm`, which has a collector and a viewer. Port 4318 takes OTLP over HTTP. Port 3000 is the viewer. The same variables worked with a local SigNoz collector (OTLP over HTTP on port 4318).

   ```text
   docker run --rm -p 3000:3000 -p 4318:4318 grafana/otel-lgtm
   ```

2. In another terminal, set the endpoint.

   ```text
   export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
   ```

3. Build the image.

   ```text
   la-boiste build
   ```

   If the collector is not reachable, the build still runs. The CLI shows one line on stderr for the first export error.

4. Open the viewer (`http://localhost:3000` for `grafana/otel-lgtm`) and search the traces of the service `la-boiste`. To use another service name, set `OTEL_SERVICE_NAME`.

## Check the result

You find one trace for the command. Its spans are:

| Span | What it shows |
|---|---|
| `la_boiste.build` | The build of one image (`image.name`, `image.kind`). |
| `la_boiste.builder.ensure` | Whether the builder was reused, started or recreated. |
| `la_boiste.build.step` | One step of the build, with its own start and end times and whether it came from the cache. |

The tested export of a build had these three spans, with the gRPC client spans of BuildKit. The tested export of a command, of the MicroVM spans, of the registry proxy and of the MCP aggregator also worked. See [Verification status](../verification.md#build-and-image).

To turn the export off, unset the variable or set `OTEL_SDK_DISABLED=true`.

## Related

- [Telemetry reference](host-integration.md#telemetry): all the spans, attributes, metrics and variables.
- [Telemetry in the security model](../security-model.md#telemetry): what leaves the Host and what never does.
- [CLI commands](commands.md): the `build` command.
