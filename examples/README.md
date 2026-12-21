# Examples

Each directory is one environment: a `la-boiste.cue` file, a README and the companion files.

> [!IMPORTANT]
> La boiste is not built yet. The `la-boiste` commands show the intended use and do not run today.
> The only thing you can run now is the schema check with [CUE](https://cuelang.org) 0.18.
> The schema is in [`internal/config/schema.cue`](../internal/config/schema.cue). It differs from [`docs/`](../docs/README.md) on some points.

| Example | Scenario | What you learn |
|---|---|---|
| [quickstart](quickstart) | Claude Code, driven from an ADE | The smallest file, clone and sign-in |
| [daily-driver](daily-driver) | A Node project you use every day | Tools, packages, dotfiles, signed commits |
| [custom-dockerfile](custom-dockerfile) | A Python API with its own image | Dockerfile, build network, build secret |
| [containers-and-registries](containers-and-registries) | An app and a database with Compose | Container engine, registries, push |
| [mcp-servers](mcp-servers) | GitHub, Grafana and memory MCP servers | MCP isolation, the aggregator, sessions, secrets, network levels |
| [secrets](secrets) | Tokens for the agent, the registries and the MCP servers | `env`, msb secrets, file mounts |
| [private-network](private-network) | A cluster on your local network | Private addresses, credential files |
| [full-reference](full-reference) | Not a scenario | Every option in one file |

## Check an example

```sh
cd quickstart
cue vet -c ../../internal/config/schema.cue la-boiste.cue
```

No output means that the shape of the file is correct. It does not check that a file exists, that a domain resolves, or that an HTTP MCP server has its `port`.

## Approval of commands

`from: command:` runs a command in a shell on your machine. `plan` shows each command and does not run it. `start` asks you to approve each one, and runs each identical command once. `--trust-commands` skips the question. Your approval is recorded on your machine, never next to the configuration. `stop` does not end it: `start` asks again only for a command that is new or changed. Read a file that you did not write before you start it.

## Run an example

`la-boiste` reads `./la-boiste.cue` by default. Paths in the file are relative to the folder of the file.

```sh
la-boiste check    # find errors
la-boiste plan     # show what start will do, with no secret value
la-boiste start
la-boiste ssh
la-boiste stop
la-boiste lock --update   # renew the values recorded in la-boiste.lock
```

## Lock file and rebuild

A value set to `"auto"` is resolved once and recorded in `la-boiste.lock`, next to the configuration. Commit this file.

When an input of the image changes (configuration, lock file, Dockerfile or context), `status` and `start` report a stale image. Run `la-boiste rebuild`. The CLI does not rebuild alone, because a rebuild removes all that is not in a volume.

## Helpers

[`boiste/`](boiste) holds CUE helpers that a file can import.

The code is never mounted from your machine. Clone it inside the sandbox, in a volume.
