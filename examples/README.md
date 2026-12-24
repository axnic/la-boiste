# Examples

Each directory is one environment: a `Boistefile.cue` file, a README and the companion files.

> [!NOTE]
> Each example shows one use of la boiste. Its README gives the steps. Replace each credential source and each repository with your own values. The verification status of each example is in [Verification status](../docs/verification.md).
> The commands that run: `check`, `plan`, `start`, `stop`, `status`, `list`, `ssh`, `logs`, `build`, `rebuild`, `remove`, `volume`, `image` and `lock`. `connect` and `daemon` are internal.
> To write a Boistefile, read the [agent guide](../docs/agent-guide.md) first: it lists the fields, the helpers and the traps.
> The schema is in [`internal/config/schema.cue`](../internal/config/schema.cue).

## Install

Install the CLI and msb as [Install in the README](../README.md#install) says. To build the CLI from source, see [CONTRIBUTING](../CONTRIBUTING.md#development-environment).

## The examples

| Example | Scenario | What you learn |
|---|---|---|
| [quickstart](quickstart) | Claude Code, driven from an ADE | The smallest file, clone and sign-in |
| [daily-driver](daily-driver) | A Node project you use every day | Products (`agentic`, `lang`, `scm`), dotfiles, shell, signed commits |
| [custom-dockerfile](custom-dockerfile) | A Python API with its own image | Dockerfile, build network, build secret |
| [containers-and-registries](containers-and-registries) | An app and a database with Compose | Container engine, registries, push, a rule set to `false` |
| [rootless-podman](rootless-podman) | Podman as the container engine | Podman as `agent`, the registry proxy, `acceptance.sh` |
| [node-private-registry](node-private-registry) | A private npm registry | `#registries`, a token that the agent never sees |
| [ssh-forge](ssh-forge) | Git over SSH to GitHub and a self-hosted forge | `#ssh`, `knownHosts`, strict mode |
| [observability](observability) | A plain image for a CI job | OpenTelemetry `env`, sandbox `files` and `provision`, no harness |
| [mcp-servers](mcp-servers) | GitHub, Grafana and memory MCP servers | MCP isolation, the aggregator, sessions, secrets, network levels |
| [secrets](secrets) | Tokens for the agent, the registries and the MCP servers | `env`, msb secrets, file mounts |
| [private-network](private-network) | A cluster on your local network | Private addresses, credential files |
| [Python with uv](../docs/agent-guide.md#preset-3-python-with-uv-postgresql-over-tcp) (a preset, not a folder) | A Python project with PostgreSQL | Python and uv in the managed image |
| [full-reference](full-reference) | Not a scenario | Every option in one file |
| [host-engine](host-engine) | Test fixture | The registry proxy, the relays and the stop sequence on a real MicroVM, with `acceptance.sh` |
| [smoke](smoke) | Test fixture | A plain image, one volume and one open domain, for the tests of the CLI (`mise run test`, `mise run test:e2e`) |

`host-engine` and `smoke` are fixtures of the tests, not scenarios. They have no README.

## Check an example

```sh
cd quickstart
la-boiste check     # the CLI: the schema and the Host files
cue vet -c ../../internal/config/schema.cue Boistefile.cue
```

No output means that the shape of the file is correct. It does not check that a file exists or that a domain resolves.

## Approval of commands

`from: command:` runs a command in a shell on your machine. `plan` shows each command and does not run it. `start` asks you to validate each one, and runs each identical command once for each process (the CLI and the Daemon are two processes). With no terminal, `start` prints an ID for each thing to validate and exits with code 3: you validate with `--allow-<id>`. There is no `--yes`. See [Validation of changes](../docs/cli/commands.md#validation-of-changes). Your approval is recorded on your machine, never next to the configuration. `stop` does not end it: `start` asks again only for a command that is new or changed. Read a file that you did not write before you start it.

## Run an example

`la-boiste` finds the file `Boistefile.cue` of the current folder. The paths of mounts, Dockerfiles and `file` sources are relative to the folder of the file (see [Value sources](../docs/cli/host-integration.md#value-sources)).

```sh
la-boiste check    # find errors
la-boiste plan     # show what start will do, with no secret value
la-boiste start
la-boiste ssh
la-boiste stop
la-boiste lock --update   # renew the values recorded in Boistefile.lock
```

## Lock file and rebuild

A value set to `"auto"` is resolved once and recorded in `Boistefile.lock`, next to the configuration. Commit this file. The file is JSON: `{"knownHosts": {"<domain>": [{"type", "key", "fingerprint"}]}}`.

When an input of the image changes (Dockerfile text, target, arguments, build rules, context tree), `status` and `start` report a stale image. After a change of the mounts, the resources, the network or the environment variables, `start` recreates the sandbox (`status` reports `! Sandbox ... its configuration changed: start recreates it`). What is not in a volume is lost.

## Helpers

The library `la-boiste.dev/boiste` (packages `agentic`, `scm`, `lang` and `mise`) is in [`internal/config/boiste`](../internal/config/boiste). See the [reference of the library](../docs/boiste-library.md).

The code is never mounted from your machine. Clone it inside the sandbox, in a volume. See [How to work on one of your projects](../docs/sandbox/how-to-work-on-a-project.md).
