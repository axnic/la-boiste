# Observability

A plain image for a CI job, with OpenTelemetry. No agent.

## What it shows

- `mise.#Sandbox` with a `lang` product and no harness: the image holds Go, `jq` and nothing else.
- `env`: the standard OpenTelemetry variables.
- `secrets`: the token goes to `otel.example.com` only.
- `files`: a file that the CLI writes at each start. `{{team}}` is replaced by a value that the CLI reads on the Host.
- `provision`: a command that runs as root at each start, in the order of the names.
- `allowOutbound`: the collector, on port 443.

## Run

```sh
export OTEL_TOKEN=... CI_TEAM=platform
la-boiste check
la-boiste plan
la-boiste start
la-boiste ssh -- cat /home/agent/.config/ci/otel.env
```

## Status

Not known: a real collector, and that the application reads the token (an exporter must send it in an HTTP header). With `optional: true`, a failed `provision` step is a warning, not an error. This example was checked with `check` and `plan` only: no MicroVM run. See [Verification](../../docs/verification.md).
