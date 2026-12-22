---
titre: CLI commands
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# CLI commands

This document lists the commands of the `la-boiste` CLI. It is a reference.

The command set comes from the [design spec](../specs/2026-12-20-configuration-and-cli-design.md#cli). The CLI implements it and was validated on real MicroVMs. Items marked "proposal" are not implemented or not tested.

For the terms, see the [Glossary](../glossary.md). For the way the commands work together, see [About the design of the CLI](design.md).

## Synopsis

```text
la-boiste [-c <file>] [--color <when>] <command> [arguments]
```

## Global options

| Option | Meaning |
|---|---|
| `-c <file>`, `--config <file>` | Selects the configuration file of the environment. The file can have any name, and the path can be relative or absolute. |
| `--color auto\|always\|never` | Colours of the output. `auto` (default) colours a terminal. There is no colour when the output is not a terminal or when `NO_COLOR` is set. `always` and `never` decide otherwise. |
| `-h`, `--help` | Prints the help. |

Without `--config`, the CLI looks in the current folder for `Boistefile`, then for `Boistefile.cue`. The first file that exists wins. The CLI does not look in the parent folders. If it finds neither file, it fails with `error: no Boistefile or Boistefile.cue in this folder` and a tip: go to the folder of the environment, use `--config <FILE>`, or run `la-boiste list`. With the option, the CLI does not search. It reads a file with no `.cue` extension as CUE.

The lock file is `Boistefile.lock`, next to the configuration file, whatever the name of this file.

## Environment name

`start`, `stop`, `remove`, `status`, `build`, `rebuild`, `plan`, `logs` and `ssh` take an optional `<name>`: the first argument, not a flag. With a name, you can run the command from any folder, for example `la-boiste stop quickstart` or `la-boiste ssh quickstart -- ls`. `la-boiste list` shows the names of the environments of this Host.

- `stop`, `remove`, `logs` and `ssh` use the frozen copy of the last `start`. They work when the Boistefile moved or is gone.
- `start`, `build`, `rebuild`, `status` and `plan` read the path of the Boistefile that the last `start` recorded (the file `config_file` of the [state directory](../glossary.md#state-directory)). So the environment must have been started once. If the file is gone, the command fails: use `--config` with the new file, or `remove`.
- A name together with `--config` is a usage error.
- An unknown name fails with `error: no environment named '<name>'` and a `tip:` that names a similar environment, or says that `la-boiste list` shows the ones of this Host.

Relative paths in the configuration start at the folder of the file. The format is in [About the configuration](../configuration.md).

## Help and usage errors

`la-boiste` with no command, `la-boiste help` and `la-boiste --help` print the commands in four groups. Aliases: `rm` for `remove`, `ls` for `list`, `vol` for `volume`. `la-boiste <command> --help` prints the description, the usage line, the aliases, an example and the flags of the command.

```text
la-boiste: run AI coding agents in a MicroVM sandbox.

The commands on one environment take its <NAME>: la-boiste stop quickstart.
Without a name, they use --config, or the Boistefile of the folder.

Usage:
  la-boiste [OPTIONS] <COMMAND>
  la-boiste [command]

Environment:
  start       Start the environment (builds, validates, creates the sandbox)
  stop        Stop the environment
  rebuild     Create a new sandbox from rebuilt images
  build       Build the missing and stale images, without starting
  remove      Remove the sandbox, its images and the state

Inspect:
  list        List the environments of the Host
  status      Show the daemon, the sandbox and what is stale
  plan        Show what start would change
  check       Check the configuration and the Host
  logs        Show the log of the daemon

Use:
  ssh         Open a shell, or run one command, in the sandbox
  lock        Resolve the "auto" host keys of Boistefile.lock

Host:
  volume      List or remove the volumes (ls, rm, prune)
  image       List or remove the images built by la-boiste (ls, rm, prune)

Additional Commands:
  help        Help about any command

Flags:
      --color WHEN          When to use colours: auto, always or never (default auto)
  -c, --config FILE         Configuration FILE (default: Boistefile, then Boistefile.cue)
  -h, --help[=true|false]   help for la-boiste

Use "la-boiste [command] --help" for more information about a command.
```

An unknown command, flag, subcommand, value of `--format` or environment name is a usage error, in the style of `clap` and `msb`. The error, a tip with the similar names (Jaro similarity above 0.7, three at most), the usage line and the pointer to the help:

```text
error: unrecognized subcommand 'satus'

  tip: a similar subcommand exists: 'status'

Usage: la-boiste [OPTIONS] <COMMAND>

For more information, try '--help'.
```

Colours: the error in bold red, the wrong word in bold red, the tip in bold green, `Usage:` in bold yellow and the command in bold blue.

## Commands for the user

| Command | Purpose |
|---|---|
| `check` | Checks the configuration, as a checklist. |
| `plan [<name>] [--format human\|mermaid\|svg] [--all] [--dark\|--light]` | Shows what `start` will do, as text or a diagram, on the standard output. |
| `start [<name>] [--allow-<id>...]` | Starts the environment. |
| `stop [<name>]` | Stops the environment. |
| `status [<name>] [--format human\|json]` | Shows the state of the environment. |
| `list [-q] [--format human\|json]` | Lists the environments of the Host. |
| `ssh [<name>] [-- <cmd>]` | Opens a shell, or runs one command, in the sandbox. |
| `build [<name>] [--all] [--allow-<id>...]` | Builds the missing and stale images, with no start. |
| `rebuild [<name>] [--allow-<id>...]` | Creates a new sandbox from rebuilt images. |
| `remove [<name>]` (alias `rm`) | Removes the environment. |
| `logs [<name>] [<tail options>]` | Shows the log of the Daemon. |
| `volume ls\|rm\|prune` (alias `vol`) | Lists and removes the volumes of the Host. |
| `image ls\|rm\|prune` | Lists and removes the images that la-boiste built. |
| `lock [--update]` | Resolves the `"auto"` values of the lock file. |

There is no `init` command. Start from an [example](../../examples/README.md), or write a Boistefile (see [About the configuration](../configuration.md)).

### check

Checks the configuration as a checklist. `check` starts nothing, runs no command and uses no network. It needs `msb` on the Host (an error when it is missing). A missing `ssh` or `git` is a warning. It never prints a secret value.

One line for each check, with a symbol: `✓` passed, `✗` failed, `!` warning, `–` skipped. The checks are Configuration, Volumes, Network, Secrets, Commands, Image, MCP servers, Host keys and Host. `check` reports all the errors at once, not only the first. For a failing check, it shows the faulty object in the style of `plan` (`sandbox {`, `allow_outbound = [`), with the invalid line in red, a `✗` in the margin and the reason after `#`. For a parse error, it shows the lines around the error, with the line number. It ends with a recap.

```text
Checking quickstart  Boistefile.cue

  ✓ Configuration  valid against the schema
  ✓ Volumes        valid against the schema
  ✗ Network        1 error
      sandbox {
          allowOutbound = [
  ✗           "github.com:99999",   # invalid rule: expected a domain, an IP or a CIDR, with an optional port (1-65535) and /udp
          ]
      }

  ✓ Secrets        valid against the schema
  ✓ Image          valid against the schema
  ✓ MCP servers    valid against the schema
  – Commands       needs a valid configuration
  – Host keys      needs a valid configuration
  ✓ Host           msb 0.8.5, ssh, git

Result: 6 passed, 1 failed, 2 skipped (1 error). Nothing was started.
Fix the lines marked ✗ and run la-boiste check again.
```

When nothing fails, the last line is `Result: 8 passed, 1 skipped. <name> is ready: la-boiste start`.

Exit code 1 when a check fails, 0 otherwise: a warning does not fail. The warnings are: a command that asks approval at the first start, an environment variable that is not set, a secret sent to a host with no HTTPS rule (port 443, TCP), and an `"auto"` host key that is not resolved yet.

`check` also verifies that the Host files, the Dockerfiles and the build contexts exist. Each MCP server has a `transport`: `stdio` or `streamable-http`. A `stdio` server has no `port` and no `path`. A `streamable-http` server has a `port`: with no `port`, it is an error.

### plan

Shows what `start` will do. `plan` runs no command and shows no secret value (the value of a literal never shows). The CLI compares the configuration with the one that the last `start` froze (`frozen.json` in the [state directory](../glossary.md#state-directory)), and shows only the changes since then. With no previous `start`, everything is new (`+`). With no change, the output is one line: `No changes: <name> is as at the last start.`

The output is plain ASCII, in the style of `terraform plan`. It has these parts:

- The first line, `la-boiste will make these changes to <name>:`, and the legend `Legend: + add  ~ change  - remove`.
- One block for each resource, in this order: volumes, registries, known hosts, the sandbox, then the MCP servers (by name). Each block starts with a comment: `# <address> will be created`, `will be updated in-place` or `will be destroyed`. The address is `sandbox`, `mcp.<server>`, `volume.<name>`, `registry.<host>` or `known_host.<domain>`.
- Then the resource, for example `+ mcp "grafana" {`, with its attributes aligned on `=`: `image`, `kind` and `size` (volume), `env`, `secrets` (`"NAME" = { from = ...  send_to = [...] }`), `mounts` (`"/path" = volume.claude   # writable` or `host file ...`, with `# readonly` or `# writable` as the remark), `allow_outbound`, `build_allow_outbound`, `build_secrets`, `git_sign`, `username` and `password_from` (registry), `key` (known host). A new resource shows all its attributes with `+`. An updated resource shows only the changed attributes and a dim `# (N unchanged attribute(s) hidden)`. A list or a map shows only the changed elements and `# (N unchanged element(s) hidden)`.
- `allow_outbound` is the effective list of that MicroVM (the common lists are merged in). It is a list of quoted rules, sorted by domain, with a comma at the end of each rule. Literal values never show (`literal`). A Dockerfile path is relative to the folder of the Boistefile.
- A change is `~ from = env "OLD" -> command "pass show x"`: the old value in red bold, the new value in green bold.
- An image that is an existing reference shows as it is: `image = "ghcr.io/x/y:1.2"`. It has no hash and nothing is built.
- A Dockerfile image or a managed image is an `image = { ... }` block with its structure. It starts with `source` (`"dockerfile"` or `"managed"`). For a Dockerfile: `dockerfile` (the path relative to the folder of the Boistefile, or `"inline"`), `context` (only when it is not the folder of the Dockerfile), `target` and `args`. For a managed image: `harness`, `shell`, `container_engine`, `tools`, `packages`, `aliases`, `dotfiles`, `known_hosts`, `git_name`, `git_email` and `git_sign` (a `from = command` source carries `# needs approval` while the command is not approved). The last attribute is always `hash`.
- `hash` is the first 12 hex digits of the hash of the inputs of the image. It is the same hash that decides whether the image is stale. Not built yet: `+ hash = "<new>"   # to build`. Built and unchanged: not shown (`plan --all` shows it). Inputs changed since the build: `~ hash = "<built>" -> "<new>"   # start rebuilds it`. On a first start with an image already built: `# already built` (same hash) or `# to build: its inputs changed since the last build`. `plan` never runs a command and reads no missing input. So when a command gives an input (`git.sign` from a command) or an input is missing (a host key `"auto"` not resolved yet), the hash is `(known after start)`.
- A stale image is not a separate remark: it is the change of its `hash`. It counts as a build, not as a change.
- A remark in bold yellow at the right of a line: `# needs approval` on a `from = command "..."` line while the command is not approved (nothing once it is approved, and nothing on a removed line), and `# opens the local network` on a rule that opens the local network. There is no block for a command.
- The last line: `Plan: N to add, N to change, N to remove, N to build.` N counts resources. Each image to build counts in `to build`.

```text
la-boiste will make these changes to ops:
Legend: + add  ~ change  - remove

  # sandbox will be updated in-place
  ~ sandbox {
      ~ allow_outbound = [
          + "example.org:443",
          + "example.org:80",
          - "github.com:22",
            # (3 unchanged element(s) hidden)
        ]
        # (2 unchanged attribute(s) hidden)
    }

  # mcp.grafana will be updated in-place
  ~ mcp "grafana" {
      ~ secrets = {
          ~ "GRAFANA_SERVICE_ACCOUNT_TOKEN" = {
              ~ from = command "pass show grafana/token" -> command "pass show grafana/token-v2"   # needs approval
                # (1 unchanged attribute(s) hidden)
            }
        }
        # (3 unchanged attribute(s) hidden)
    }

Plan: 0 to add, 2 to change, 0 to remove, 0 to build.
```

(The example is illustrative, shaped by the format above.)

An image of the sandbox, built from a Dockerfile, after an edit of the Dockerfile:

```text
  # sandbox will be updated in-place
  ~ sandbox {
      ~ image = {
            source     = "dockerfile"
            dockerfile = "image/Dockerfile"
          ~ hash       = "7bb0882dfedf" -> "41aa21b698a5"   # start rebuilds it
        }
        # (4 unchanged attribute(s) hidden)
    }
```

On a first start, a managed image shows `+ hash = "9aab8b856538"   # to build` as its last attribute.

Colours use the 16 ANSI colours, so the terminal theme applies: green `+`, yellow `~`, red `-`, bold titles, dim comments and legends. There is no colour when the output is not a terminal or when `NO_COLOR` is set (the global option `--color` decides otherwise). There is no tree glyph and no emoji. The CLI does not wrap or truncate long lines.

Tested: the `mcp-servers` example on a first start (7 resources), a simulated change of a secret source (`env` to `command`) against a frozen last start, and unit tests. Not tested: `plan --all` on a really started environment, `--color always` into a file, a narrow terminal.

| Option | Meaning |
|---|---|
| `--format human\|mermaid\|svg` | The form of the plan. `human` (default) is the text above. `mermaid` is the text of a diagram. `svg` is the picture, drawn by Pele. The result is always on the standard output: to keep it, redirect it, for example `la-boiste plan --format svg > plan.svg`. |
| `--all` | Shows everything, the unchanged entries too, not only the changes since the last start. |
| `--dark`, `--light` | Colours for a dark or a light terminal or page, with no background. They need `--format mermaid` or `--format svg`, and exclude each other. With `human`, the command fails and gives a tip. |

`--format svg` needs Node and Pele (`npm install -g pele`), or the variable `LB_PELE_ROOT` set to a `node_modules` folder. Without them, the command fails and gives a tip. There is no other output form.

See [See a change before start](how-to-change-an-environment.md#see-a-change-before-start). The diagram is a [Mermaid](https://mermaid.js.org/) flowchart (left to right). It shows:

- On the left, the Host: the ADE or ssh client and the image builder (run by the CLI). Inside it, the Daemon with its processes: the supervisor, the registry proxy, the SSH agent filter and the MCP aggregator. Arrows with two heads are flows in both directions.
- In the middle, the sandbox and the MCP servers (one MicroVM each, linked to the aggregator with their transport, in bold for the MCP protocol), by name only: no image, harness or size.
- On the right, what they use: the volumes and Host file mounts, the secrets (by name only, never a value, with the one destination that receives it), the registries and the network targets.
- Shapes: ADE (stadium), Daemon process (shaded rectangle), sandbox (framed rectangle), MCP server (horizontal cylinder), folder volume (stack of documents), disk volume (disk cylinder), Host file mount (document), registry (database cylinder, with its push rules in a node next to it, shaped like a network target), secret (parallelogram), network target (curved trapezoid, small font; one node by domain (it holds its subdomains and ports), and one node "local network" for every address, range or local domain that opens the local network; a node lists its rules, and an edge names its rules when the source uses only a part of them), the whole public Internet of an open build (cloud). The labels are Mermaid markdown strings (bold type word, italic note). A mount shows its mode in bold before its path, "(RW)" or "(RO)", and the sandbox name is not bold. An edge of the image builder says which image it downloads for. The syntax needs Mermaid 11.3 or later.
- Each network opening ("Network out"), with the items that use it. A rule that opens the local network has a mark.

Green is added. Orange is changed (the node or what it holds differs: a stale image turns its node orange). Red with a dashed line is removed. Edges follow the same colours. The line shows what an edge carries: a thick line for a volume, a dotted line for a secret, a plain line for the rest. With no previous `start`, everything is new, so everything is green. `plan --format` runs no command, like `plan`.



### Feedback

`start`, `stop`, `build`, `rebuild`, `remove`, `volume rm`, `volume prune`, `image rm` and `image prune` print one line for each thing, in the style of `msb` and `docker compose`:

```text
  ✓ Image    sandbox   Built    1m16s   9aab8b856538 · 307.8 MiB
```

The symbol is `✓` done, `✗` failed, `!` warning or `–` nothing to do. The kind (`Image`, `Volume`, `Sandbox`, `Daemon`, `State`) is in bold, the verb is in the past tense, and the time is in grey. While an image builds, a terminal shows a spinner with the step and the time. The log is the file `build-<image>.log` in the [state directory](../glossary.md#state-directory).

### start

Starts the environment. `start` does these actions:

1. It asks the user to validate what changes: the new or changed commands, the images to build and the changes of the plan. Nothing is stopped, built or started before the validation. See [Validation of changes](#validation-of-changes).
2. It resolves a missing `"auto"` host key and shows its fingerprint.
3. It builds a missing or stale image, once validated. See [Change of the configuration](#change-of-the-configuration) for an image that changed.
4. It saves a frozen copy of the resolved configuration, with no secret value, in the [state directory](../glossary.md#state-directory). The Daemon reads this copy only. It also records the path of the file in the state directory (file `config_file`), for `list`.
5. It generates the login key of the environment, and registers its public key in msb. See [ADE login key](host-integration.md#ade-login-key). It writes the SSH configuration in the state directory.
6. It starts the [Daemon](../glossary.md#daemon) in its own session, with no terminal. The Daemon keeps the environment variables of the CLI.
7. The Daemon creates the sandbox, or takes back a sandbox that already runs.

While it works, `start` prints one line for each thing, in the style of `docker compose` (see [Feedback](#feedback)). A header ` [+] Starting <name>` comes first (`Updating` when the configuration changed). Then come the lines `Image`, `Volume`, `Sandbox` and `Daemon`:

```text
 [+] Starting quickstart
  ✓ Image    sandbox   Built     1m16s   9aab8b856538 · 307.8 MiB
  ✓ Volume   claude    Created
  ✓ Volume   work      Created
  ✓ Sandbox  quickstart  Created
  ✓ Daemon   quickstart  Ready     0.9s

quickstart is running (1m17s).
  la-boiste ssh     open a shell in the sandbox
  la-boiste stop    stop it
  ssh config: ~/.local/state/la-boiste/quickstart/ssh_config
```

(The example is illustrative, shaped by the format above.) The `Sandbox` line says `Started` when the sandbox existed already. A start that changes things also prints `Sandbox` and `Daemon` `Stopped`, `Sandbox` `Removed` with the reason, and `Image` `Removed` for an image that a rebuild replaced. At the end, `start` removes from msb the old images that the rebuild replaced.

`start` is idempotent. If the environment runs and the configuration did not change, `start` prints `– Sandbox <name> Running already, up N minutes` and does nothing more. It does not start a second Daemon and does not create a second sandbox. The Daemon holds a lock for as long as it lives. `start` reads the lock to know if the Daemon is alive.

`start` and `rebuild` refuse a second file with the same `name` as an environment that another file owns. The error names the file that owns the environment (the file `config_file` of the state directory). Run `la-boiste remove` with that file, or rename the environment in the new file.

`start` and `rebuild` refuse a declared volume that exists on the Host with a different kind or size. They refuse it before the validation, and change nothing. The error names each volume, what the Host has and what the file declares, for example `'quickstart_cache' is disk 1024 MiB on the Host, the file declares disk 2048 MiB`. The tip is to copy the data, then run `la-boiste stop`, `la-boiste volume rm <env>_<volume>` and `la-boiste start`. See [Volume lifetime](../sandbox/reference.md#volume-lifetime).

`start` returns when the Daemon is ready. The wait is 180 seconds. If the Daemon is not ready in time, `start` fails.

#### Change of the configuration

`start` follows a changed configuration. It compares the file with the last start, then it does the first action of this table that applies:

| What changed | What `start` does |
|---|---|
| An input of the sandbox image | The header says `Updating`. It stops the environment, removes the sandbox (with the reason), rebuilds only the stale images and starts. |
| An input of the image of an MCP server only (a Dockerfile or its context included) | It stops the environment, rebuilds only that image and starts. The sandbox is not removed: the MicroVM of a server is made again at each start. |
| The sandbox: the resources, the network, the mounts or the environment variables | The same, but it does not rebuild the images. |
| Only a value that the Daemon reads (for example the MCP servers or the registry proxy) | It stops the environment and starts it again. The sandbox is not removed. |
| Nothing, and the Daemon runs | Prints `Running already`. |

The declared volumes stay. A file outside a volume is lost in a recreated sandbox. `start` asks the [validation of the changes](#validation-of-changes) first, before it stops, builds or starts anything. See [How to change an environment](how-to-change-an-environment.md).

| Option | Meaning |
|---|---|
| `--allow-<id>` | Validates the thing that has this ID. One flag for each ID. See [Validation of changes](#validation-of-changes). |

### Validation of changes

**Design decision: there is no `--yes`, no `--trust-commands` and no flag that validates everything.** A script or an AI agent cannot start the sandbox with changes that nobody validated. It must name each ID, and each ID comes from a thing that the command showed in the diff. The reason is in [About the security model](../security-model.md#validation-of-changes).

`start`, `build` and `rebuild` change the Host, the images or the sandbox. Before they stop, build or start anything, they ask the user to validate what changes. They never do it half way: if the validation fails or is refused, nothing was stopped, built or started.

The validation has two steps, because the ID of a build comes from the hash of the inputs of the image, and an input can be the output of a command (for example the git signing key, `git.sign: from: command`). So no command can run, and no hash can be computed, before every command is validated. Step 1 validates the commands and the changes of the plan. Step 2, once the commands are validated, saved and allowed to run, validates the builds. A plan never runs a command, so the changes of the plan need no approval before step 1.

#### What the user validates

| Kind | What it is | `start` | `build` | `rebuild` |
|---|---|---|---|---|
| `command` | A new or changed `from: command:` value. The exact string is validated. | yes | yes | yes |
| `build` | An image to build: it is missing, or its inputs changed. `build --all` includes the up-to-date images. | yes | yes | yes |
| `change` | A change of the plan since the last start, one for each section: images, volumes, network, values. The first start validates everything as new. | yes | no | yes |

The commands and the host keys are not "changes": a command is validated as a `command`, and a host key follows `Boistefile.lock`. A command that was validated once is saved in the approved set and is not asked again, unless its string changes. A build or a change is not saved: if the same thing is still pending at the next run, the command asks again.

#### The ID

The ID is the first 8 bytes of a SHA-256 of the thing, written as 16 hexadecimal digits, for example `3fa91c0b5d7e2a84`. The same thing always has the same ID. A changed thing has a new ID. So an ID validates exactly what the diff showed.

#### In a terminal

`start` asks. It asks each command first:

```text
2 command(s) run on the Host (sh -c): approve?
  [1/2] pass show registry/token   [y/N]
  [2/2] gpg --export-secret-keys signing   [y/N]
```

Then, with the commands validated, it shows the changes of the plan (the same blocks as `plan`) and the builds, and asks once:

```text
Validate 4 change(s) and 1 build(s)? [y/N]
```

Only `y` (or `yes`) validates. Any other answer cancels: `N`, Enter and the end of the input. The command prints `cancelled: nothing was started`. There is no `q`.

#### With no terminal

With no terminal (a script, a CI job, an AI agent), the command prints on `stderr` the changes (the same blocks as `plan`), then `Give each id to start with --allow-<id>:` and one line for each thing, then the line to run. It exits with code 3. It stops, builds and starts nothing. The two steps are two runs: if a command is not validated, the first run lists the commands and the changes of the plan, not the builds (see [the two rounds](#two-rounds-when-a-command-feeds-an-image)).

```text
Validation needed (no terminal): the user must validate these changes.

la-boiste will make these changes to ops:
<the blocks of the plan, as in plan>

Plan: 1 to add, 0 to change, 0 to remove, 1 to build.

Give each id to start with --allow-<id>:
  3fa91c0b5d7e2a84  command pass show registry/token
  a81d09e4c2b7f65d  build   sandbox (not built yet)
  0c5e7b21d9a4f386  change  network (+1 -0)
la-boiste start --allow-3fa91c0b5d7e2a84 --allow-a81d09e4c2b7f65d --allow-0c5e7b21d9a4f386
```

Each line has `<id>  <kind> <what>`, with the kind `command`, `build` or `change`. The change item gives the counts of `+`, `~` and `-` of its section, for example `values (~1)`, `network (+2 -1)` or `images (~1)`. The colours follow the rules of `plan` (on `stderr`). The user (or the agent, after the user said yes) runs the last line. The line names the command that was run: `start`, `build` or `rebuild`.

A partial validation works. If the user passes only some IDs, the command prints the IDs that remain, with the same blocks, and exits with code 3 again.

#### Two rounds when a command feeds an image

If a command is not validated, the first run lists the commands and the changes of the plan with their IDs, exits with code 3, and ends with this note. The builds are not listed yet:

```text
  3fa91c0b5d7e2a84  command gpg --export-secret-keys signing
  0c5e7b21d9a4f386  change  network (+1 -0)

la-boiste start --allow-3fa91c0b5d7e2a84 --allow-0c5e7b21d9a4f386
Images to build are listed in the next run, once these commands are validated (a build can depend on a command).
```

The second run, with only the ID of the command, saves the command in the approved set, runs it, and lists what remains, now with the builds:

```text
  0c5e7b21d9a4f386  change  network (+1 -0)
  a81d09e4c2b7f65d  build   sandbox (not built yet)

la-boiste start --allow-0c5e7b21d9a4f386 --allow-a81d09e4c2b7f65d
```

So a start with a command that feeds an image takes two rounds with no terminal: first `--allow-<command id>`, then the build ID. A start with no such command, or with its commands already approved, takes one. Tested: a copy of the quickstart with `git.sign` from a command, round 1 and round 2 as above, and the command was saved in `approved.json`. Not tested: a terminal run with a command that feeds an image.

#### Agent mode

The CLI detects an AI agent when one of these variables is set in the environment: `LB_AGENT`, `CLAUDECODE`, `AI_AGENT`, `GEMINI_CLI`, `CURSOR_AGENT` or `CODEX_SANDBOX`. The title is then `ASK THE USER, do not continue on your own (no terminal): these changes need the validation of the user.`, and the last line says to show the changes to the user and to run the command only after the user validated them. It adds that no flag validates everything.

#### The limit of the mechanism

An ID is derived from the thing and printed by the tool. It proves that the thing was named, not that a human read it. Whoever runs the command with the IDs takes the responsibility. The mechanism stops the blanket bypass and the silent change: an agent that edits the Boistefile to open the network and runs `start` gets a diff and an ID that it must be given. It does not stop a hostile process that runs with the rights of the user. See [About the security model](../security-model.md#validation-of-changes).

#### When a command runs

- A command runs only after the user validated its exact string, in a terminal or with its ID.
- `check` and `plan` never run a command.
- The CLI runs the commands for the build inputs at `start`: the signing key and the build secrets.
- The Daemon runs the commands for the environment variables, the secrets, the signing key of the SSH filter and the passwords of the registries at its start. It runs a registry command again at each renewal of a registry token. The Daemon runs no command that is not in the approved set.
- The CLI runs identical command strings once per process and gives the output to each place that uses it. The CLI and the Daemon are two processes, so each can run the command once. The output stays in memory.
- A command runs with `/bin/sh -c`, in the working directory of the process. This is the directory where you ran `la-boiste`, not the folder of the configuration file. The Daemon keeps the directory of the CLI that started it. Write a path in an absolute form, or start from the same folder.

The approved set holds the exact command strings. The CLI keeps it in the state directory (file `approved.json`), never next to the configuration. `stop` does not end the approval.

Tested for real on a MicroVM, with a throwaway copy of the quickstart: no terminal on the first start (a build and 4 change IDs, exit 3), partial IDs (the remaining IDs are listed), all the IDs (the sandbox starts), a later network change (one change ID with the diff of one line), the terminal with `n` (cancelled) and with `y` (the sandbox is recreated). Not tested: the IDs of commands on a real start (unit tests only), `rebuild` with IDs, and the agent variables other than `CLAUDECODE` and `AI_AGENT`.

### stop

Stops the environment. `stop` is the only supported way to stop. If a sandbox stops another way, the Daemon starts it again. `stop` keeps the approval of the commands.

`stop` asks the Daemon to stop the sandbox, and the Daemon runs the whole sequence. If a process survives, `stop` exits with a non-zero code and names the processes. A process of the agent user that ignores `TERM` is killed after 30 seconds. `stop` prints it on `stderr` and does not fail. The MicroVM is stopped in all cases. If the Daemon is dead, the CLI starts it first, then the Daemon runs the sequence. For the sequence and the failure case, see [Daemon reference](../daemon/reference.md#stop-sequence).

`stop` prints `✓ Sandbox <name> Stopped 0.4s` and `✓ Daemon <name> Stopped`. If the environment does not run, it prints `– Sandbox <name> Stopped it was not running`.

### status

The first line is the verdict: `<name>  running, up 12 minutes, up to date`, or `stopped`, `starting`, `running, N change(s) to apply`. Then come one line for each part, with a symbol (`✓` fine, `!` to look at):

```text
quickstart  running, up 12 minutes, up to date
  ✓ Daemon   running  pid 4242
  ✓ Sandbox  running
  ✓ Image    sandbox  up to date  9aab8b856538
```

(The example is illustrative, shaped by the format above.) A line says what is stale: `! Sandbox ... its configuration changed: start recreates it`, an `Image` that is `stale`, `not built` or `existing`, and `! Config  the file changed since the start`. A line `! Volume <env>_<volume> changed` tells that the kind or the size of a volume on the Host is not the declared one. `start` refuses this change: remove the volume first (see [start](#start)). The last lines are the next commands to run. `start` applies each of these changes, so `start` is enough. `rebuild` also works.

| Option | Meaning |
|---|---|
| `--format human\|json` | `json` gives the same data as JSON. |

The fields of the JSON are fixed:

| Field | Content |
|---|---|
| `name` | The name of the environment. |
| `file` | The absolute path of the configuration file. |
| `daemon` | `{running, pid}`. |
| `ready` | `true` when the Daemon wrote its ready file. |
| `sandbox` | The state of the MicroVM in msb (`running`, `stopped`, `absent`, `unknown`). |
| `images` | The state of each image, by name: a reference (an existing image), `missing`, `stale` or `current`. |
| `stale` | A list of `{item, reason}`. `item` is `configuration`, `sandbox`, `image <name>` or `volume <env>_<volume>`. The list is empty when nothing is stale. |

`status` does not list the MCP servers.

### list

Lists the environments of the Host as a table. `list` hides the builder environment `_builder`. The file path comes from the state file `config_file`, written by `start`.

```text
NAME        STATUS         CHANGES     FILE
quickstart  Up 12 minutes  up to date  ~/work/quickstart/Boistefile.cue
ops         Stopped        2 to apply  ~/work/ops/Boistefile
demo        Never started  -
```

(The example is illustrative, shaped by the format above.) `STATUS` is `Up 12 minutes`, `Starting`, `Stopped` or `Never started`. `CHANGES` is `up to date`, `N to apply`, `file gone` or `-`.

| Option | Meaning |
|---|---|
| `-q`, `--quiet` | Prints only the names. |
| `--format human\|json` | `json` gives the same data as JSON: `name`, `file`, `running`, `ready`, `sandbox`, `status` (`running`, `starting`, `stopped` or `never-started`) and `changes` (a number, `-1` when the file is gone). |

### ssh

Opens an SSH session in the sandbox. The command uses the SSH configuration of the state directory. It is the same path that the ADE uses.

`la-boiste ssh <name>` works from any folder. `ssh -- <cmd>` runs one command in the sandbox. It returns the exit code of the remote command, because `ssh` replaces the CLI process. The command runs as `sh -c` with a non-login shell: there is no `SSH_AUTH_SOCK`, no alias and no `PATH` entry of the mise shims. To get them, run `la-boiste ssh -- zsh -lic '<cmd>'`.

### build

Builds the missing and the stale images and starts nothing: the next `start` uses them. `build` asks the [validation of the changes](#validation-of-changes) first, for the commands and the builds only (not the changes of the plan). The plan that it shows is limited to the image blocks (`# sandbox image` and the `image` of the sandbox, with its `hash` and `# to build`). Its last line is `Plan: N to build.` With no image to build it prints `No image changes: the images of <name> are up to date.` `start` and `rebuild` show the whole plan. It prints one line by image, then a recap. The diff of `build` covers the images only, not the whole sandbox. On a terminal, one line is redrawn every 100 ms while an image builds: a spinner, the builder step and the time elapsed, for example `[dev 3/5] RUN ...`. The line is cut to the terminal width with an ellipsis. When the image is done, the line is replaced by the result. Off a terminal (a pipe, CI), there is no spinner: only the result lines. The build of `build` is the same as the build of `start`.

```text
  ✓ Image  sandbox  Built       1m16s   9aab8b856538 · 307.8 MiB
  – Image  mcp-fs   Up to date  3f2a91c0d4e7
  – Image  tools    Existing    nothing to build: ghcr.io/x/y:1.2

1 image(s) built, 1 up to date. la-boiste start uses them.
```

(The example is illustrative, shaped by the format above.) A step served from the cache can pass too fast to be seen. The log of each build is the file `build-<image>.log` in the [state directory](../glossary.md#state-directory). If a build fails, the command prints `✗ Image sandbox Failed 12s`, the last 10 lines of the log, `full log: <path>`, then `error: the image 'sandbox' did not build (...). Nothing was started.`

| Option | Meaning |
|---|---|
| `--all` | Rebuilds every image, even an up-to-date one. It validates the up-to-date images as builds too. |
| `--allow-<id>` | Validates the thing that has this ID. See [Validation of changes](#validation-of-changes). |

`rebuild` is different: it builds all the images again, creates a new sandbox and starts. Tested on a MicroVM: a build, a skip, the rebuild of a stale image, and a failure with the tail of the log. The spinner, the time and the steps were seen through a pseudo-terminal. The cut to the width was not seen: the pseudo-terminal had no width.

### rebuild

The explicit forced rebuild. It asks the [validation of the changes](#validation-of-changes) (the commands, the builds and the changes of the plan), stops the environment, removes the sandbox, builds all the images again, then starts with a new sandbox. `start` does the same when an input of an image changed. Use `rebuild` to force it, for example to take a new commit of the dotfiles branch, which `start` does not see. You do not need `stop` before `rebuild`. The root file system is new. Only the declared volumes stay. They keep their kind and size: `rebuild` refuses a volume whose declared kind or size changed (see [start](#start)). A rebuild gives the sandbox a new SSH host key. See [How to change an environment](how-to-change-an-environment.md).

`rebuild` applies the network, the resources, the mounts and the environment variables. msb applies these values when it creates the sandbox. `rebuild` prints the header ` [+] Rebuilding <name>` and ends as `start` does. It accepts `--allow-<id>`. It asks the validation first, so that a refusal does not leave the environment stopped.

### remove

Removes the sandbox, the images that la-boiste built for it (the sandbox and the MCP servers) and the state directory of the environment. An existing image reference (`image = "ref"`) is not removed. It also removes the login key and its registration in msb. It uses the frozen copy of the last `start`, so it works when the Boistefile is gone.

```text
  ✓ Sandbox  quickstart  Removed
  ✓ Image    lb-quickstart-sandbox:9aab8b856538  Removed  307.8 MiB
  ✓ State    quickstart  Removed
  ! Volume   claude, work  Kept  la-boiste volume ls
```

(The example is illustrative, shaped by the format above.) `remove` refuses if the environment runs:

```text
error: quickstart is running

  tip: run 'la-boiste stop quickstart' first
```

`remove` keeps the volumes. It does not remove `Boistefile.lock`, which is next to the configuration. Use [`volume ls`](#volume) and `volume rm` to see and remove them, and [`image ls`](#image) for the images.

msb keeps its own state on the Host (the pulled images, volumes, the builder disk). `remove` does not clean all of it. See [CLI and the Host](host-integration.md#files-of-msb).

### logs

Shows the log of the Daemon (the file `daemon.log` of the [state directory](../glossary.md#state-directory)). `logs` runs `tail` on this file, so the options after the name go to `tail`: `la-boiste logs quickstart -f` follows the log. With a name, it uses the frozen copy of the last `start`. The other log sources are not defined yet.

There is no option to list the denied network requests. msb keeps no Host record of them. See [How to allow a domain](../sandbox/how-to-allow-a-domain.md).

### volume

Works on the Host, not on one environment: it needs no Boistefile and no name. Alias `vol`. `remove` keeps the volumes, and these commands manage them. msb names a volume `<environment>_<volume>` (an environment name has no `_`).

| Subcommand | Purpose |
|---|---|
| `volume ls [-q] [--format human\|json]` (alias `list`) | Lists every la-boiste volume of msb. `-q` (`--quiet`) prints the names only. |
| `volume rm <NAME>... [-y]` (alias `remove`) | Removes volumes and the data in them. `-y` (`--yes`) does not ask. |
| `volume prune [-y]` | Removes every volume that is not `in use`. `-y` (`--yes`) does not ask. |

`volume ls` prints the columns VOLUME, ENVIRONMENT, KIND and STATUS. The JSON items have the fields `name`, `environment`, `volume`, `kind` and `status`. STATUS is:

| Status | Meaning |
|---|---|
| `in use` | The frozen copy of the last `start` of an existing environment declares the volume. |
| `undeclared` | The environment exists, but its last `start` no longer declares the volume. |
| `orphan` | The environment was removed. |

`volume rm` takes `<env>_<volume>` or `<env>/<volume>`. An unknown name is an error with a tip that names a similar volume. It refuses a volume of an environment that runs (tip: stop it first). It asks `Remove <name> and the data in it? [y/N]` in a terminal. With no terminal it fails with a tip to confirm in a terminal or to add `-y`: the data is the user's. It prints one line for each volume with the space that it took (dim), then the total:

```text
✓ Volume lbtest-vr_data  Removed  12.4 MiB

Total reclaimed space: 12.4 MiB
```

A volume that is a folder is measured as the sum of its files. A disk volume uses the usage that msb reports.

`volume prune` removes the `undeclared` and `orphan` volumes, with the same confirmation and the same lines (one for each volume, then `Total reclaimed space`). When there is none, it prints `– Volume Clean nothing to prune: every volume is declared by an environment`.

### image

Works on the Host, like `volume`. It manages the images that la-boiste built in msb: `lb-<environment>-<sandbox|mcp-<server>>:<hash>`. An image reference (`image = "ref"`) is not one of them.

| Subcommand | Purpose |
|---|---|
| `image ls [-q] [--format human\|json]` (alias `list`) | Lists the built images. `-q` (`--quiet`) prints the references only. |
| `image rm <IMAGE\|NAME>...` (alias `remove`) | Removes images by reference, or all the images of an environment by its name. |
| `image prune` | Removes every image that is not `current`. |

`image ls` prints the columns IMAGE, ENVIRONMENT, KIND, SIZE and STATUS. The JSON items have the fields `image`, `environment`, `kind`, `hash`, `size` and `status`. STATUS is:

| Status | Meaning |
|---|---|
| `current` | Recorded as the image of an existing environment. |
| `replaced` | The environment exists, but a newer build is recorded. |
| `orphan` | The environment was removed. |

`image rm` and `image prune` do not ask: an image can be built again. Removing a `current` image prints a note that the next `start` builds it again. A failure (for example an image that a sandbox still uses) prints `✗ Image <ref> Failed <message>` and exits 1. Messages: `✓ Image <ref> Removed <size>` (size in dim) and `– Image Clean nothing to prune: ...`. After the lines, a line gives the total:

```text
✓ Image  lb-x-sandbox:9aab8b856538  Removed  307.8 MiB

Total reclaimed space: 307.8 MiB
```

### lock

Resolves the `"auto"` values of `knownHosts` that `Boistefile.lock` does not record. With `--update`, it resolves all of them again. Only `lock --update` changes a recorded value.

- For some forges, the CLI reads the keys from a source of the forge, over HTTPS. Thus the keys are not trust on first use:

  | Domain | Source |
  |---|---|
  | `github.com` | `https://api.github.com/meta` (field `ssh_keys`) |
  | `gitlab.com` | The `known_hosts` lines of `https://docs.gitlab.com/user/gitlab_com/` |
  | `bitbucket.org` | `https://bitbucket.org/site/ssh` |
  | `git.sr.ht` | The `known_hosts` lines of `https://man.sr.ht/git.sr.ht/` |
  | `codeberg.org` | A scan of the SSH server. The CLI keeps only the keys whose fingerprint is on `https://docs.codeberg.org/security/ssh-fingerprint/` |

- If the source of a forge fails, or its page has changed its format, the CLI scans the SSH server of the forge. This is trust on first use. The CLI tells it on stderr:

  ```text
  warning: could not read the keys of gitlab.com from https://docs.gitlab.com/user/gitlab_com/ (<error>); used a scan of the server (trust on first use)
  ```

  Compare the fingerprints with the documentation of the forge.
- For `codeberg.org`, if the page shows fingerprints and no key of the SSH server has one of them, `lock` fails. It does not scan.
- For another domain, the CLI reads the keys from the SSH server (one handshake per key type, with no authentication). This is trust on first use. Check the fingerprint.
- The CLI keeps only the key types `ssh-ed25519`, `ecdsa-sha2-nistp256` and `ssh-rsa`.
- The format of the lock file is JSON: `{"knownHosts": {"<domain>": [{"type", "key", "fingerprint"}]}}`.

## Deferred

`snapshot` is not in the first version. It is not known if a snapshot holds the volumes. See [How to use snapshots](../sandbox/how-to-use-snapshots.md).

## Internal commands

Two commands exist, but the user does not type them.

| Command | Purpose |
|---|---|
| `connect` | The SSH `ProxyCommand`. It restarts a dead Daemon only while the hash of the file equals the hash of the frozen copy of the last `start`. Then it opens the msb SSH stream to the sandbox. If the file differs, the connection fails and the message tells the user to run `start`. |
| `daemon` | The Daemon process. `start` runs it. |

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success. |
| 1 | The command failed. The error is on `stderr`. |
| 2 | Usage error (unknown command, flag, value or name). |
| 3 | Validation needed, and there is no terminal. The command printed the IDs to validate and did nothing. See [With no terminal](#with-no-terminal). |

A warning does not change the exit code. `ssh -- <cmd>` returns the exit code of the remote command. See [CLI and the Host](host-integration.md#exit-codes).

## See also

- [How to change an environment](how-to-change-an-environment.md)
- [How to troubleshoot la boiste](troubleshooting.md)
- [CLI and the Host](host-integration.md)
