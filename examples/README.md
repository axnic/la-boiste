# Examples

Each directory is one sandbox: a `Boistefile.cue` file, a README and the companion files.

> [!NOTE]
> Each example shows one use of la boiste. Its README gives the steps. Replace each credential source and each repository with your own values. The verification status of each example is in [Verification status](../docs/verification.md).
> The commands that run: `init`, `doctor`, `check`, `plan`, `start`, `stop`, `status`, `list`, `ssh`, `logs`, `build`, `rebuild`, `remove`, `volume`, `image`, `system` and `lock`. `connect` and `daemon` are internal.
> To write a Boistefile, read the [agent guide](../docs/agent-guide.md) first: it lists the fields, the helpers and the traps.
> The schema is in [`internal/config/schema.cue`](../internal/config/schema.cue).

## Install

Install the CLI and msb as [Install in the README](../README.md#install) says. To build the CLI from source, see [CONTRIBUTING](../CONTRIBUTING.md#development-environment).

## The examples

| Example | Scenario | What you learn |
|---|---|---|
| [quickstart](quickstart) | Claude Code, driven from an ADE | The smallest file, clone and sign-in |
| [custom-dockerfile](custom-dockerfile) | A Node.js monorepo with the Dockerfile of its dev container | Dockerfile, build network, `check` and `plan` |
| [python-client](python-client) | Work for a client: Python, two agents, a private repository, an API key | Secrets (`sendTo`), the narrowest network, a forge on the local network, one sandbox for each client |
| [mcp-servers](mcp-servers) | GitHub, Grafana and memory MCP servers | MCP isolation, stdio and HTTP servers, secrets, network levels |
| [daily-driver](daily-driver) | Your whole setup: dotfiles, shell, two agents, signed commits | Products (`agentic`, `lang`, `scm`), mise, SSH |
| [open-internet](open-internet) | Every public site except a few | `"@public"`, deny, `null`, the local network closed |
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

When an input of the image changes (Dockerfile text, target, arguments, build rules, context tree), `status` and `start` report a stale image. After a change of the mounts, the resources, the network or the environment variables, `start` recreates the main MicroVM (`status` reports `! Sandbox ... its configuration changed: start recreates it`). What is not in a volume is lost.

## Helpers

The library `la-boiste.dev/boiste` (packages `agentic`, `scm`, `lang` and `mise`) is in [`internal/config/boiste`](../internal/config/boiste). See the [reference of the library](../docs/boiste-library.md).

The code is never mounted from your machine. Clone it inside the sandbox, in a volume. See [How to work on one of your projects](../docs/sandbox/how-to-work-on-a-project.md).
