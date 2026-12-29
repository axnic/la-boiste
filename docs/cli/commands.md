# CLI commands

This document lists the commands of the `la-boiste` CLI. It is a reference.

For the terms, see the [Glossary](../glossary.md). For the way the commands work together, see [About the design of the CLI](design.md).

> **In short.** `init` writes a first file, `doctor` checks the Host, `check` finds errors, `plan` shows what `start` will change, `start` builds and starts after your approval, `ssh` opens a shell, `stop` stops, `remove` deletes. A command on one sandbox takes its name, or reads the `Boistefile` of the current folder. With no terminal, `start` prints one ID for each change and exits with code 3: approve with `--allow-<id>`. The exit codes are in [Exit codes](#exit-codes).

| I want to… | Section |
|---|---|
| Write a first Boistefile | [`init`](#init) |
| Let an AI agent write it with you | [`onboarding`](#onboarding) |
| Know if the Host can run a sandbox | [`doctor`](#doctor) |
| Find the errors of a file | [`check`](#check) |
| See what `start` will change | [`plan`](#plan) |
| Start a sandbox, or apply a change of the file | [`start`](#start), [Change of the configuration](#change-of-the-configuration) |
| Approve a change from a script or an agent | [Validation of changes](#validation-of-changes), [With no terminal](#with-no-terminal) |
| Open a shell or run one command in the sandbox | [`ssh`](#ssh) |
| Open a server of the sandbox in the browser of the Host | [`ssh`](#ssh) |
| Copy files or code in or out with no forge | [Files and code in and out with no forge](#files-and-code-in-and-out-with-no-forge) |
| Know if the sandbox runs, and what is stale | [`status`](#status), [`list`](#list) |
| Stop, rebuild or remove | [`stop`](#stop), [`rebuild`](#rebuild), [`remove`](#remove) |
| Build the images with no start | [`build`](#build) |
| Read the log of the Daemon | [`logs`](#logs) |
| Clean the volumes and the images of the Host | [`volume`](#volume), [`image`](#image) |
| Resolve the host keys of the lock file | [`lock`](#lock) |
| Select a file with another name | [Global options](#global-options) |
| Run a command from any folder | [Sandbox name](#sandbox-name) |
| Read an exit code | [Exit codes](#exit-codes) |

## Synopsis

```text
la-boiste [-c <file>] [--color <when>] <command> [arguments]
```

## Global options

| Option | Meaning |
|---|---|
| `-c <file>`, `--config <file>` | Selects the configuration file of the sandbox. The file can have any name, and the path can be relative or absolute. |
| `--color auto\|always\|never` | Colours of the output. `auto` (default) colours a terminal. There is no colour when the output is not a terminal or when `NO_COLOR` is set. `always` and `never` decide otherwise. |
| `-h`, `--help` | Prints the help. |
| `-v`, `--version` | Prints `la-boiste version <tag>`. A release binary shows its release tag. A local build shows `dev`. |

Without `--config`, the CLI looks in the current folder for `Boistefile`, then for `Boistefile.cue`. The first file that exists wins. The CLI does not look in the parent folders. If it finds neither file, it fails with `error: no Boistefile or Boistefile.cue in this folder` and a tip: go to the folder of the sandbox, use `--config <FILE>`, or run `la-boiste list`. With the option, the CLI does not search. It reads a file with no `.cue` extension as CUE.

The lock file is `Boistefile.lock`, next to the configuration file, whatever the name of this file.

## Sandbox name

`start`, `stop`, `remove`, `status`, `build`, `rebuild`, `plan`, `logs`, `ssh` and `port-forward` take an optional `<name>`: the first argument, not a flag. With a name, you can run the command from any folder, for example `la-boiste stop quickstart` or `la-boiste ssh quickstart -- ls`. `la-boiste list` shows the names of the sandboxes of this Host.

- `stop`, `remove`, `logs`, `ssh` and `port-forward` use the frozen copy of the last `start`. They work when the Boistefile moved or is gone.
- `start`, `build`, `rebuild`, `status` and `plan` read the path of the Boistefile that the last `start` recorded (the file `config_file` of the [state directory](../glossary.md#state-directory)). So the sandbox must have been started once. If the file is gone, the command fails: use `--config` with the new file, or `remove`.
- A name together with `--config` is a usage error.
- An unknown name is a [usage error](#help-and-usage-errors) (exit code 2): `error: no sandbox named '<name>'`, a `tip:` that names a similar sandbox, or says that `la-boiste list` shows the ones of this Host, then the usage line of the command.

Relative paths of mounts, Dockerfiles and `file` sources in the configuration start at the folder of the file. See [Value sources](host-integration.md#value-sources). The format is in [About the configuration](../configuration.md).

## Help and usage errors

`la-boiste` with no command, `la-boiste help` and `la-boiste --help` print the commands in five groups. Aliases: `rm` for `remove`, `ls` for `list`, `vol` for `volume`. `la-boiste <command> --help` prints the description, the usage line, the aliases, an example and the flags of the command.

```text
la-boiste: run AI coding agents in a MicroVM sandbox.

The commands on one sandbox take its <NAME>: la-boiste stop quickstart.
Without a name, they use --config, or the Boistefile of the folder.

Usage:
  la-boiste [OPTIONS] <COMMAND>
  la-boiste [command]

Get started:
  init        Write a first Boistefile.cue
  doctor      Check that the Host can run a sandbox

Sandbox:
  start       Start the sandbox (validates, builds, creates the MicroVMs)
  stop        Stop the sandbox
  rebuild     Rebuild the images and replace the main MicroVM
  build       Build the missing and stale images, without starting
  remove      Remove the sandbox, its images and the state

Inspect:
  list        List the sandboxes of the Host
  status      Show the state of the sandbox and what is stale
  plan        Show what start would change
  check       Check the configuration
  logs        Show the log of the daemon

Use:
  ssh         Open a shell, or run one command, in the sandbox
  lock        Resolve the "auto" host keys of Boistefile.lock

Host:
  volume      List or remove the volumes (ls, rm, prune)
  image       List or remove the images built by la-boiste (ls, rm, prune)
  system      Measure or free the disk space (df, prune)

Additional Commands:
  help        Help about any command
  completion  Generate the autocompletion script for the specified shell

Flags:
      --color WHEN             When to use colours: auto, always or never (default auto)
  -c, --config FILE            Configuration FILE (default: Boistefile, then Boistefile.cue)
  -h, --help[=true|false]      help for la-boiste
  -v, --version[=true|false]   version for la-boiste

Use "la-boiste [command] --help" for more information about a command.
```

An unknown command, flag, subcommand, value of `--format` or sandbox name is a usage error (exit code 2). The CLI prints the error, a tip with the similar names (three at most), the usage line and the pointer to the help:

```text
error: unrecognized subcommand 'satus'

  tip: a similar subcommand exists: 'status'

Usage: la-boiste [OPTIONS] <COMMAND>

For more information, try '--help'.
```

## Commands for the user

| Command | Purpose |
|---|---|
| `init [<folder>] [--agent <a>] [--lang <l>] [--git-provider <p,...>] [--preset <p>] [--ade <a>] [--ide <i>] [--name <n>]` | Writes a first `Boistefile.cue`. |
| `doctor` | Checks that the Host can run a sandbox. |
| `check` | Checks the configuration, as a checklist. |
| `plan [<name>] [--format human\|mermaid\|html] [--all] [--dark\|--light]` | Shows what `start` will do, as text or a diagram, on the standard output. |
| `start [<name>] [--skip-build] [--allow-<id>...]` | Starts the sandbox. |
| `stop [<name>]` | Stops the sandbox. |
| `status [<name>] [--format human\|json]` | Shows the state of the sandbox. |
| `list [-q] [--format human\|json]` | Lists the sandboxes of the Host. |
| `ssh [<name>] [-- <cmd>]` | Opens a shell, or runs one command, in the sandbox. |
| `port-forward [<name>] [<host port>:]<port>...` | Opens ports of the sandbox on `localhost` of the Host. |
| `port-forward list [<name>]` | Lists the ports that are open now. |
| `port-forward find [<name>]` | Lists the processes that listen on `localhost` in the sandbox. |
| `build [<name>] [--all] [--no-cache] [--allow-<id>...]` | Builds the missing and stale images, with no start. |
| `rebuild [<name>] [--no-cache] [--allow-<id>...]` | Creates a new main MicroVM from rebuilt images. |
| `remove [<name>]` (alias `rm`) | Removes the sandbox. |
| `logs [<name>] [<tail options>]` | Shows the log of the Daemon. |
| `volume ls\|rm\|prune` (alias `vol`) | Lists and removes the volumes of the Host. |
| `image ls\|rm\|prune` | Lists and removes the images that la-boiste built. |
| `system df\|prune` | Measures or frees the disk space of the images and the volumes. |
| `lock [--update]` | Resolves the `"auto"` values of the lock file. |
| `completion bash\|zsh\|fish\|powershell` | Prints the completion script of the shell. |

### init

Writes a first `Boistefile.cue` in a folder, by default the current folder. It makes the folder when it is missing. It never replaces a file: with a `Boistefile` or a `Boistefile.cue` in the folder, it fails with exit code 1. It starts nothing. `--config` is a usage error.

| Argument | Values | Default |
|---|---|---|
| `<folder>` | a path | the current folder |
| `--agent` | agents (`agentic.`) of the [library list](../agent-guide.md#library-list), with commas | `claude` |
| `--lang` | languages (`lang.`) of the list, with commas | none |
| `--git-provider` | forges (`scm.`) of the list, with commas, or `none` alone | `github` |
| `--preset`, `--ade`, `--ide` | presets (`preset.`), ADEs (`ade.`), IDEs (`ide.`) of the list, with commas | none |
| `--name` | `a-z`, `0-9` and `-` | the name of the folder, in this form |

The author of the commits in the sandbox is `user.name` and `user.email` of the `git` configuration of the Host (`git config`). With no usable value, the file has a comment in its place. `init` and `onboarding` accept every product of the library: [Products in the first file](#products-in-the-first-file). For other fields, see [About the configuration](../configuration.md) and the [examples](../../examples/README.md).

```text
Wrote quickstart/Boistefile.cue
  name          quickstart
  agent         claude
  git provider  github
  author        Your Name <you@example.com>, from the git configuration of the Host

Next:
  cd 'quickstart'
  la-boiste start   # shows the changes and asks before it starts
  la-boiste ssh     # then run the agent: claude
```

#### Products in the first file

`init` and `onboarding` write each product that you name into the file: its import and its `#use`.

- Each volume that the product needs is declared and given to it. The volume of `#state` has the name of the product (`claude`). The other ones add the parameter (`opencode-config`). A parameter that needs a disk gets a disk of 2G. Two products that mount the same folder share one volume.
- The other parameters of a product keep their default: to change one, edit the file.
- The `#use` opens the hosts of the product: `la-boiste plan` shows them. For some agents, the library opens no host. The file then has a comment with their names: add the hosts of their service to `allowOutbound`.
- A name is exact. The short name of a variant also works (`deno` for `node.deno`), and so do some usual names (`claude-code`, `golang`). A group is not a product: `java` asks for `java.gradle` or `java.maven`.

### onboarding

`la-boiste onboarding [<key>=<value>...]` is for an AI agent that sets up a sandbox with its user. The help and the completion do not show this command. In a terminal, it only prints a message that gives the command for a person, and exits with code 2. A known agent ([Agent mode](#agent-mode)) can use a terminal. Each run prints one step on the standard output, with no colour: one question and the next command. The agent chooses how to ask: with its question tool, or in text. The MCP servers are always a conversation in text. The last question is text, after the complete file, its plan and a text tree of the sandbox. The output tells the agent to write in the usual language of the user, and gives the language of the Host (the settings of macOS, or `LC_ALL`, `LC_MESSAGES`, `LANG`). The output also tells the agent to write plain text to the user, with no Markdown and no HTML. The commands and the files are indented blocks. The first step gives the agent the pages of the documentation where it can look. After the last step, it writes `Boistefile.cue`, and tells the agent that it can edit this file to add what the questions do not take. It starts nothing. `--config` is a usage error.

Each question gives the agent the names of the library that its answer can take, and no other ([library list](../agent-guide.md#library-list)): `agent` the agents and the ADEs, `lang` the languages, the presets and the IDEs, `git-provider` the forges. A folder with a Boistefile already gets the whole list at once. `agent`, `lang` and `git-provider` accept every name of their part of the list, with no research and no issue: the questions show a few of them only. The answers `preset`, `ade` and `ide` accept the names of these parts, or `none`. They have no question: the agent adds them when the user wants one. See [Products in the first file](#products-in-the-first-file).

The answers are `key=value` arguments. The command keeps no state: each command has all the answers. The last value of a key wins, so the agent changes an answer with a new value at the end.

| Step | Key | Values | Recommended |
|---|---|---|---|
| 1 | `agent` | a list with commas of agents of the library (`agentic.`), and the names of agents that the library does not have. The question shows `claude`, `codex`, `gemini`, `copilot`, `qwen`, `opencode` | `claude` |
| 2 | `network` | `closed` (only the hosts of the answers), `open` (every public server) | `closed` |
| 3 | `lang` | `none`, or a list with commas of languages of the library (`lang.`), and the names of languages that the library does not have. The question shows `node`, `python.uv`, `go`, `rust`, `java.maven`, `java.gradle` | `none` |
| 4 | `install` | `apk:<package>`, `mise:<tool>@<version>`, `ca:<VARIABLE>` and `state:<folder of the home>`, with commas | what the agent finds |
| 5 | `build-hosts` | hosts with commas, `none`. Only with a `mise:` tool. | what the agent finds |
| 6 | `hosts` | hosts with commas, `none` | what the agent finds |
| 7 | `git-provider` | one or more forges of the library (`scm.`), with commas, `none` alone, or the name of another public service | `github` |
| 8 | `git-access` | `public` (public repositories, no push, no sign-in), `https` (private repositories and pushes, with a token), `ssh` (private repositories and pushes, with an SSH key for this sandbox). No question with no Git provider of the library. With `sourcehut`: `public` or `ssh`, because its HTTPS is read-only. The answer is for all the forges: a forge with no HTTPS token (`sourcehut`) uses SSH, and the others follow the answer. A new `git-provider` clears the answer. | `public` |
| 9 | `author` | `'Name <email>'`, `none` | `user.name` and `user.email` of git on the Host. Without them, `none`. |
| 10 | `mcp` | `none`, or the names of MCP servers with commas | `none` |
| | `mcp.<name>.where` | `remote` (a URL that the agents call), `isolated` (its own MicroVM), `host` | `remote` for a server that has a URL, or `isolated` |
| | `mcp.<name>.url` (`remote`) | an HTTP or HTTPS URL with a name, with no user and no query | what the agent finds |
| | `mcp.<name>.image` (isolated) | `image:<reference>:<version>`, `npm:<package>@<version>`, `pypi:<package>==<version>` | a Chainguard image, then a package built on Wolfi, then the official image |
| | `mcp.<name>.hosts` (isolated, or `remote` for the hosts of the sign-in) | hosts with commas, `none` | what the agent finds |
| | `mcp.<name>.command` (`host`) | a command | the command in `nono run`, with the smallest rights |
| | `mcp.<name>.secrets` | `<VARIABLE>@<host>` (isolated and `remote`; two times for two hosts) or `<VARIABLE>` (`host`) with commas, `none` | what the agent finds |
| 11 | `size` | `small` (2 CPUs, 2G), `large` (4 CPUs, 8G) | `small` |
| 12 | `folder` | a path, new or not. Its name becomes the name of the sandbox. | the current folder. In the home folder, `~/sandbox`. |
| 13 | `write` | `yes`, `no` | `yes` |
| | `preset`, `ade`, `ide` | names of the library with commas, `none`. No question: the agent adds them | none |

- `network=open` writes `"@public": true` in the `allowOutbound` of the sandbox. The agent can then send data to any public server: the risk is in the question, in the file and with the last question. See [Known limits](../security-model.md#known-limits). The local network and the Host stay closed, and each isolated MCP server keeps its own list. There is no question `hosts`. `closed` is not an air gap: the agent needs its own service.
- Steps 4 to 6 come only with an agent or a language that the library does not have, for example `lang=gleam`. An agent of the library is then not necessary. The agent looks for the packages and the hosts, and the user accepts them. The file installs the language with `#mise.packages` and `#mise.tools`, and opens the hosts in `#mise.buildOutbound` and `allowOutbound`, on port 443 only. A `ca:` variable gets the file with the CA of the [TLS interception](../technical-choices.md#tls-interception): a package manager with its own list of CAs needs it. A `state:` folder gets a volume: an agent keeps its sign-in there after a rebuild. La boiste does not test this installation.
- A Git provider that the library does not have is not in the file: the last question names it. An address of a server is refused, because it can be private.
- For each language, agent or Git provider that the library does not have, the last step gives the agent a title and a text for an issue in the repository of la boiste. The agent looks first for an issue that exists, and opens one only after a yes of the user. The text holds the name (for a language or an agent, also its packages and its hosts), and nothing about the user.
- The `mcp.<name>` answers are one conversation about all the servers of step 10. The agent proposes a complete setup, the user changes it, and one command takes all the answers. The agent first reads the documentation of the server: who publishes it, its image or its package, its hosts, its secrets and what it needs on the Host. The proposal gives the risks of a [server on the Host](../security-model.md#host-mcp-servers).
- With `npm:` or `pypi:`, the file has a Dockerfile that installs the package on the Wolfi base image. The registry of the package is then open in the build of all the images, also the image of the main MicroVM.
- A `remote` server is not in `toolset`: the file opens its hosts for the sandbox, and the agent CLI gets its URL. A token that does not change is a placeholder in the sandbox. With OAuth, the sign-in is a file in the sandbox: to keep it on the Host, the agent proposes a relay (`mcp-remote`) as a `host` server. The command resolves the names on the Host, and writes `allowPrivateDomains: true` when an address is private ([Private domains](../sandbox/network-reference.md#private-domains)).
- The agent can also add `mcp.<name>.port` (HTTP server), `mcp.<name>.env` (`NAME=value` with commas) and, for an isolated server, `mcp.<name>.command`. The user sees them in the complete file.
- With `git-access=https`, the file has, for each forge, one secret and one [credential helper of git](../sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push). The last step gives the command (`glab`, `az`) or the page that [makes a token](../sandbox/how-to-work-on-a-project.md#make-a-token-for-one-repository) with the smallest rights.
- With `git-access=ssh`, there is one key for all the forges (RSA if `azuredevops` is one of them). The last step gives the commands that [make the SSH key](../sandbox/how-to-work-on-a-project.md#use-an-ssh-key), and where to register it.
- With `https` or `ssh`, a last step clones the repository.
- After it writes the file, the agent always runs [`check`](#check). When the file needs secrets or an SSH key, it runs `check` again after the user saves them.
- At the end, the agent proposes to [build](#build) the images. After a yes, if a build fails, it corrects the file and builds again, three corrections at most. It asks first for a new host, a command on the Host, another base image or a secret. It starts nothing.
- For each secret, the last step gives the command that saves it in a file. The onboarding never asks for a value. The last step also gives the commands that declare the servers in Claude Code, Codex and Gemini CLI. For each other agent, the agent of the onboarding reads the documentation of this agent and writes its commands.
- With no answer, it runs the checks of [`doctor`](#doctor). If one fails, it prints them, tells the agent to stop, and exits with code 1.
- With no answer, in a folder that has a `Boistefile` or a `Boistefile.cue`, it prints the steps to change this file.
- Nothing is written before `write=yes`. An existing file is never replaced: `folder=` with a Boistefile is a usage error.
- It reads `user.name` and `user.email` from git on the Host, like [`init`](#init), and proposes them. The agent never makes up an identity.
- The complete file and its plan, before the last question, show every host that is open.
- An answer that is not possible is a usage error (exit code 2).

When the user says "do it all", the agent can take the recommended answers, but the last step needs the user. The command cannot see who answers: an agent can still answer in place of the user. [`start`](#start) still asks for the [validation of the changes](#validation-of-changes).

```sh
la-boiste onboarding                                          # first question
la-boiste onboarding agent=claude network=closed lang=node git-provider=github   # next question: git-access
```

### doctor

Checks the Host, not a configuration. It needs no Boistefile. The checks are:

| Check | Fails (`✗`) | Warns (`!`) |
|---|---|---|
| Platform | a platform that is not supported, or Linux with no `/dev/kvm` | Linux |
| msb | missing, not in the `PATH`, or `msb --version` does not work | a version other than the tested one ([Compatibility](../../README.md#compatibility)), or a runtime that is not in `~/.microsandbox`, in `MSB_PATH` or in a Homebrew install |
| ssh | | missing |
| git | | missing, or no developer tools of macOS |
| Memory (macOS only) | | 8 GB or less |
| Disk | | not enough free space for the first build ([Requirements](../../README.md#requirements)) |

Each problem has a `Fix:` line. A value that `doctor` cannot read shows `–`. Exit code 1 when a check fails, 0 otherwise, also with warnings.

```text
Checking the Host

  ✓ Platform       darwin arm64
  ! msb            0.8.5: targeted, but only 0.8.7 is tested
      Fix: if a sandbox fails, install msb 0.8.7: https://github.com/axnic/la-boiste/blob/main/docs/cli/how-to-install.md#update-msb
  ✓ ssh            installed
  ✓ git            installed
  ✓ Memory         24 GB
  ✓ Disk           86 GB free

Result: la-boiste can start a sandbox, with 1 warning.
```

### check

Checks the configuration as a checklist. `check` starts nothing, runs no command and no program, and uses no network. It does not check the Host: see [`doctor`](#doctor). It never prints a secret value.

One line for each check, with a symbol: `✓` passed, `✗` failed, `!` warning, `–` skipped. The checks are Configuration, Volumes, Network, Secrets, Commands, Image, MCP servers and Host keys. `check` reports all the errors at once, not only the first. For a failing check, it shows the faulty object in the style of `plan` (`sandbox {`, `allow_outbound = [`), with the invalid line in red, a `✗` in the margin and the reason after `#`. For a parse error, it shows the lines around the error, with the line number. It ends with a recap.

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

Result: 5 passed, 1 failed, 2 skipped (1 error). Nothing was started.
Fix the lines marked ✗ and run la-boiste check again.
```

When nothing fails, the last line is `Result: 7 passed, 1 skipped. <name> is ready: la-boiste start`. With warnings and no failure, the line ends with `<name> can start.`. With `strict: true` and rules that cannot work, it ends with `<name> can start, 1 rule does not work.` (or `2 rules do not work.`). The exit code stays 0.

With an AI agent (see [Agent mode](#agent-mode)), a `check` that passes also writes on `stderr` that a valid file is not a validated file: run `la-boiste plan` and show it to the user.

Exit code 1 when a check fails, 0 otherwise: a warning does not fail. The warnings are: a command that asks approval at the first start, an environment variable that is not set, a secret sent to a host with no HTTPS rule (port 443, TCP), a rule that needs strict mode off, a rule that opens the local network, a group `@public` or `@private`, and an `"auto"` host key that is not resolved yet. A Host MCP command with no known sandbox gives a warning on the MCP servers line (see [Host MCP commands](#host-mcp-commands)). The rule warnings are on the Network line:

- Strict mode: one warning for each machine (the sandbox, or `mcp <name>`) with rules that need strict mode off, that is a domain rule with `/udp` or with a port other than 443. With `strict` not set: `sandbox: strict is off, because of these rules: db.example.com:5432. A domain rule then applies to the addresses of the domain, and a name that shares an address with it passes too, on ports other than 80 and 443. HTTP and HTTPS still check the name. This is the expected way for SSH or a database (https://github.com/axnic/la-boiste/blob/main/docs/sandbox/network-reference.md#strict-mode)`. With `strict: true`: `sandbox: strict is true, so these rules do not work: db.example.com:5432 (a domain with a port other than 443, or UDP, needs strict off) (https://github.com/axnic/la-boiste/blob/main/docs/sandbox/network-reference.md#strict-mode)`. A rule with no port, an IP, a CIDR block and a rule on 443 give no such warning.
- A rule that opens the local network (the ranges and the suffixes are in [Rules](../sandbox/network-reference.md#rules)): `"192.168.1.20:6443": opens the local network. A name with a private address resolves only with allowPrivateDomains: true. An address opens every name behind it`.
- `allowPrivateDomains: true`: each declared name can be a server of the local network. The Network line then says `the local network is open by name`.
- A group (the key `"@public"` or `"@private"`): `profile public: opens every public address and name, so the agent can send data to any server`, and `profile private: opens the local network, and the behavior of such a rule is not known`. A `sendTo` host is open with `"@public": true`, unless a deny rule covers it. The groups are in [Profile](../sandbox/network-reference.md#profile).

In a release binary, the `main` in these URLs is the release tag. A local build keeps `main`.

This page owns these three warnings. The facts of strict mode are in [Strict mode](../sandbox/network-reference.md#strict-mode).

The Network line counts the rules of the sandbox and of the MCP servers, and the rules (and `"@private"`) that open the local network, for example `! Network        5 rules, 1 opens the local network`. Such a rule gives a warning, not an error: the line shows `!`, and the verb agrees with the count (`1 opens`, `2 open`). With no such rule, the line ends with `none opens the local network`. `plan` marks each of these rules.

`check` also verifies that the Host files, the Dockerfiles and the build contexts exist. A Host file that is a folder is an error (see [Volumes and Host files](../security-model.md#volumes-and-host-files)). The `transport` of an MCP server is `stdio` (the default) or `streamable-http`. A `stdio` server has no `port` and no `path`. A `streamable-http` server has a `port`: with no `port`, it is an error. Two servers cannot share a port. A server with no `image` needs a `command`, and accepts no `secrets`, `mounts`, `resources`, `allowOutbound` or `strict`.

### plan

Shows what `start` will do. `plan` runs no command and shows no secret value (a value that comes from the Host shows as its source, never as its value; a literal value of `env` is not a secret and shows as the file gives it). One exception: the text of a Dockerfile shows as it is (see below). `plan` does not read the Host: it does not check that the file of a `file` source exists, and it exits with 0 when the file is missing. `check` reports a missing file. The text output does not show the channels outside the allow lists: see [Channels that are not in `allowOutbound`](../security-model.md#channels-that-are-not-in-allowoutbound). The CLI compares the configuration with the one that the last `start` froze (`frozen.json` in the [state directory](../glossary.md#state-directory)), and shows only the changes since then. With no previous `start`, everything is new (`+`). With no change, the output is one line: `No changes: <name> is as at the last start.`

With an AI agent (see [Agent mode](#agent-mode)) and at least one change, the text `plan` also writes on `stderr` the steps for the agent: show the changes, complete, in a `diff` code block; show the diagram (`--format mermaid` in a `mermaid` block if the chat draws it, else `--format html` to `plan.html`, opened for the user); ask one question and stop. The standard output does not change.

The output is one cyan box (a Grouped box), with the blocks in the style of `terraform plan`. It has these parts:

- The title of the box, `Plan · <name>`, and the legend `+ add  ~ change  - remove`.
- One block for each resource, in this order: volumes, registries, known hosts, the sandbox, then the MCP servers (by name). Each block starts with a comment: `# <address> will be created`, `will be updated in-place` or `will be destroyed`. The address is `sandbox`, `mcp.<server>`, `volume.<name>`, `registry.<host>` or `known_host.<domain>`.
- Then the resource, for example `+ mcp "grafana" {`, with its attributes aligned on `=`: `image`, `resources`, `kind` and `size` (volume), `env`, `secrets` (`"NAME" = { from = ...  send_to = [...] }`), `mounts` (`"/path" = volume.claude   # writable` or `host file ...`, with `# readonly` or `# writable` as the remark), `allow_outbound`, `image.build.allow_outbound`, `image.build.secrets`, `container_engine`, `ssh_agent_key`, `files`, `provision`, `username` and `password_from` (registry), `key` (known host). `files` shows, for each file, `content = "..."`, the hash of the content (12 hex digits). When the content is new or changed, the line is `content = <<HASH`, then the lines that changed (marked `+` and `-`) with 3 lines around each change and `# (N unchanged line(s) hidden)` for the others, then `HASH` on a line of its own, the way Terraform writes a heredoc. The colours follow the name of the file. With `--all`, the heredoc has the whole text, for an unchanged file too. The text is the one written in the file: `{{name}}` stays, so a value from a secret is not in it. A binary content shows its size only. The validation of `start` shows the same lines. Never write a secret in a content: the plan shows it. `provision` shows, for each step, `run` the same way as `content`: its hash, then the lines that changed in a heredoc. `optional = "true"` shows for an optional step. Never write a secret in a `run`: the plan shows it. A new resource shows all its attributes with `+`. An updated resource shows only the changed attributes and a dim `# (N unchanged attribute(s) hidden)`. A list or a map shows only the changed elements and `# (N unchanged element(s) hidden)`.
- `allow_outbound` is the effective list of that MicroVM (the common lists are merged in). `deny_outbound` lists the rules set to `false`, and `outbound_profile` lists the groups that are on (`public`, `private`). The rules and the groups are in [Rules](../sandbox/network-reference.md#rules). `image.build.allow_outbound` does not show the two Alpine mirrors that the builder adds to a closed build list (see [Builder](../sandbox/reference.md#builder)). It is a list of quoted rules, with a comma at the end of each rule. A MicroVM with an empty list shows `allow_outbound = []   # no network`. A change between a list and an empty list shows both lines. The order is not the order of the file: it is a chosen order, as predictable as the order of Terraform. A rule that needs strict mode off has the remark `# needs strict off`, or `# does not work: strict is true` when `strict: true` forces strict mode on. A machine with strict mode off gets the line `strict_hostnames = false` after `allow_outbound`. Nothing shows when strict mode is on. `plan` sorts the rules by the last two labels of the host, then by the whole rule: `apk.cgr.dev` and `cgr.dev` both sort as `cgr.dev`, before `cloudflarestorage.com`. An IP address or a CIDR block sorts by the whole rule. The rules that open the local network sort under the one key `local network`. This page owns this order. A literal value of `env` shows as the file gives it. The content of a file of the sandbox and a literal SSH agent key show as `literal`. A Dockerfile path is relative to the folder of the Boistefile.
- `resources` is a block: `cpus` (a number), `memory` and, when the file sets it, `disk`. It shows for the sandbox and for each MCP server with an image, with the values after the defaults (see [Budget of the Host](../sandbox/reference.md#budget-of-the-host)). A change of it needs your validation, as any other change does, and recreates the MicroVM.
- A change is `~ from = env "OLD" -> command "pass show x"`: the old value in red bold, the new value in green bold.
- An image that is an existing reference shows as it is: `image = "ghcr.io/x/y:1.2"`. It has no hash and nothing is built.
- A Dockerfile image is an `image = { ... }` block with its structure. It starts with `source` (`"dockerfile"`). Then `dockerfile` (the path relative to the folder of the Boistefile, or `"inline"`), `context` (only when it is not the folder of the Dockerfile), `target` and `args`. Then comes `build`, as in the Boistefile: `allow_outbound` and `secrets`, the hosts and the secrets of the build only. Then comes `hash` (the Dockerfile follows when it changed, see below). A managed image is a Dockerfile image for the CLI: the plan does not show its harness, tools or shell (the library `mise` writes them in the Dockerfile). The fields that the library sets in the sandbox show with it: `image.build.allow_outbound` in the image, then `container_engine`, `ssh_agent_key`, `files` and `provision`.
- `hash` is the first 12 hex digits of the hash of the inputs of the image. It is the same hash that decides whether the image is stale. Not built yet: `+ hash = "<new>"   # to build`. Built and unchanged: not shown (`plan --all` shows it). Inputs changed since the build: `~ hash = "<built>" -> "<new>"   # start rebuilds it`. On a first start with an image already built: `# already built` (same hash) or `# to build: its inputs changed since the last build`. `plan` never runs a command and reads no missing input. So when an input is missing (for example a Dockerfile that cannot be read), the hash is `(known after start)`. A value of `files` or `sshAgent` that comes from a command is not an input of the image: it is read at each start, and the hash does not change with it.
- When the image changed, the line of `hash` is `hash = <<HASH` and the Dockerfile follows, then `HASH` on a line of its own, the way Terraform writes a heredoc. It is the same form as the `content` of a file (see `files` above): the lines that differ from the Dockerfile of the last build, with 3 lines around each change. `--all` shows the whole Dockerfile. The Dockerfile shows for an inline Dockerfile (also a managed image) and for a Dockerfile file. `start`, `build` and `rebuild` show the same lines before the validation. The Mermaid and HTML forms do not show them.
  - A new image, and an image with no record of its last build, show the line of `hash` only: `plan --all` shows the Dockerfile, with no mark on its lines.
  - When a file of the build context changed (a file other than the Dockerfile), the line `~ the build context changed` shows, with or without `--all`. It does not name the files.
  - In a terminal, the Dockerfile has syntax colours from its lexer (Chroma). A removed line is all red. When the lexer would change a character, the text has no colours at all.
  - Control characters and other characters that do not print show as `\u{1b}`, so a Dockerfile from another person cannot hide a line.
  - A secret that you write in a Dockerfile shows. Put it in [`build.secrets`](../sandbox/reference.md#image).
  - Each build records its Dockerfile and the hash of its context in the [state directory](../daemon/reference.md#state-directory). An image built by an older version has no record. The plan then uses the configuration of the last `start`, if it is the one of the build. If not, the lines have no mark.
- A Host server has the attributes `host_command` and `env`, and `plan` adds a box of warnings after the plan when it applies (see [Host MCP commands](#host-mcp-commands)).
- A literal value of `env` shows as the file gives it. A value that comes from the Host shows as its source: `env "NAME"`, `command "..."` or `file "..."`.
- A stale image is not a separate remark: it is the change of its `hash`. It counts as a build, not as a change.
- A remark in bold yellow at the right of a line: `# needs approval` on a `from = command "..."` line while the command is not [approved](#approval-of-commands) (when it is approved, the remark is `# approved`, not bold yellow; a removed line has no remark), `# opens the local network` on a rule that opens the local network, `# opens every public address and name, not the local network` on `outbound_profile` with `public`, and `# denied: wins over an allowed rule` on a rule of `deny_outbound`. The diagram of `plan` draws an allow rule as a plain line with the label `allow`, and a deny rule as a dotted line with the label `✕ deny` and its rules (red when unchanged, else the colour of the change). The key `"@public"` draws the node "public Internet" (a cloud), and `"@private"` draws the node "local network". There is no block for a command.
- The footer of the box: `Plan: N to add, N to change, N to remove, N to build.` N counts resources. Each image to build counts in `to build`.

```text
┌ Plan · ops · + add  ~ change  - remove
│   # sandbox will be updated in-place
│   ~ sandbox {
│       ~ allow_outbound = [
│           + "example.org:443",
│           + "example.org:80",
│           - "gitlab.com:22",
│             # (3 unchanged element(s) hidden)
│         ]
│         # (2 unchanged attribute(s) hidden)
│     }
│
│   # mcp.grafana will be updated in-place
│   ~ mcp "grafana" {
│       ~ secrets = {
│           ~ "GRAFANA_SERVICE_ACCOUNT_TOKEN" = {
│               ~ from = command "pass show grafana/token" -> command "pass show grafana/token-v2"   # needs approval
│                 # (1 unchanged attribute(s) hidden)
│             }
│         }
│         # (3 unchanged attribute(s) hidden)
│     }
└─ Plan: 0 to add, 2 to change, 0 to remove, 0 to build.
```

(The example is illustrative, shaped by the format above.)

An image of the main MicroVM, built from a Dockerfile, after an edit of the Dockerfile:

```text
  # sandbox will be updated in-place
  ~ sandbox {
      ~ image = {
          ~ hash = <<41aa21b698a5   # start rebuilds it
                # (36 unchanged line(s) hidden)
                RUN apk add \
                    zsh \
                    ripgrep \
              +     yq \
                    --no-cache
                # (88 unchanged line(s) hidden)
            41aa21b698a5
            # (2 unchanged attribute(s) hidden)
        }
        # (4 unchanged attribute(s) hidden)
    }
```

The package `yq` is the only new line: the other lines give its place. The two hidden attributes are `source` and `dockerfile`.

On a first start, an image that the CLI builds shows `+ hash = "9aab8b856538"   # to build` as its last attribute.

Colours: green `+`, yellow `~`, red `-`. There is no colour when the output is not a terminal or when `NO_COLOR` is set (the global option `--color` decides otherwise). The CLI does not wrap or truncate long lines. The reasons for the output style are in [About the design of the CLI](design.md#output-style).

| Option | Meaning |
|---|---|
| `--format human\|mermaid\|html` | The form of the plan. `human` (default) is the text above. `mermaid` is the text of a diagram. `html` is one web page that draws the diagram in the browser. The result is always on the standard output: to keep it, redirect it, for example `la-boiste plan --format html > plan.html`, then open the file in a browser. |
| `--all` | Shows everything, the unchanged entries too, not only the changes since the last start. |
| `--dark`, `--light` | Colours for a dark or a light terminal or page (default light). With `html`, they also set the background of the page. They need `--format mermaid` or `--format html`, and exclude each other. With `human`, the command fails and gives a tip. |

`--format html` holds the Pele script (Mermaid renderer, version 1.13.0) that is embedded in the CLI, and the text of the diagram. It needs no Node, no npm package and no network: nothing is loaded from a CDN. There is no other output form.

See [See a change before start](how-to-change-a-sandbox.md#see-a-change-before-start). The diagram is a [Mermaid](https://mermaid.js.org/) flowchart (left to right). Its syntax needs Mermaid 11.3 or later. It shows:

- On the left, the Host: the ADE or ssh client, the image builder (run by the CLI) and the Host MCP servers. Inside it, the Daemon with its services: the registry proxy, the SSH agent filter and the MCP service, each one only when the configuration needs it. Arrows with two heads are flows in both directions.
- In the middle, the main MicroVM and the MCP servers in MicroVMs, by name only: no image, harness or size. Each MCP server is linked to the MCP service with its transport, in bold.
- On the right, what they use: the volumes and Host file mounts, the secrets (by name only, never a value, with the one destination that receives it), the registries and the network targets.
- Each network opening ("Network out"), with the items that use it. A rule that opens the local network has a mark.

Green is added, orange is changed, and red with a dashed line is removed. `plan --format` runs no command, like `plan`. The shapes and the line styles of the diagram are in [About the design of the CLI](design.md#output-style).

### Feedback

`start`, `stop`, `build`, `rebuild`, `remove`, `volume rm`, `volume prune`, `image rm`, `image prune` and `system prune` print one line for each thing, in the style of `msb` and `docker compose`:

```text
  ✓ Image    sandbox   Built    1m16s   9aab8b856538 · 307.8 MiB
```

The symbol is `✓` done, `✗` failed, `!` warning or `–` nothing to do. The kind (`Image`, `Volume`, `Sandbox`, `Daemon`, `State`) is in bold, the verb is in the past tense, and the time is in grey. While an image builds, a terminal shows a spinner with the step and the time. The log is the file `build-<image>.log` in the [state directory](../glossary.md#state-directory).

### start

Starts the sandbox. `start` does these actions:

1. It asks the user to validate what changes: the new or changed commands, the images to build and the changes of the plan. Nothing is stopped, built or started before the validation. See [Validation of changes](#validation-of-changes).
2. It resolves a missing `"auto"` host key and shows its fingerprint.
3. It builds a missing or stale image, once validated (see [Start with no build](#start-with-no-build)). See [Change of the configuration](#change-of-the-configuration) for an image that changed.
4. It saves a frozen copy of the resolved configuration, with no secret value, in the [state directory](../glossary.md#state-directory). The Daemon reads this copy only. It also records the path of the file in the state directory (file `config_file`), for `list`.
5. It generates the login key of the sandbox, and registers its public key in msb. See [ADE login key](host-integration.md#ade-login-key). It writes the SSH configuration in the state directory.
6. It starts the [Daemon](../glossary.md#daemon) in its own session, with no terminal. The Daemon keeps the environment variables of the CLI.
7. The Daemon creates the main MicroVM, or takes back one that already runs.

While it works, `start` prints one line for each thing, in the style of `docker compose` (see [Feedback](#feedback)). A header `[+] Starting <name>`, after one space, comes first (`Updating` when the configuration changed). Then come the lines `Image`, `Volume`, `Sandbox` and `Daemon`:

```text
 [+] Starting quickstart
  ✔ Image    sandbox        Built      1m16s   9aab8b856538 · 307.8 MiB
  ✔ Volume   claude         Created
  ✔ Volume   work           Created
  ✔ Sandbox  quickstart     Created
  ✔ Daemon   quickstart     Ready      0.9s
┌ MCP servers · 1 on the Host · all idle
│   memory
└─ idle: one process starts for each connection.

quickstart is running (1m17s).
  la-boiste ssh     open a shell in the sandbox
  la-boiste stop    stop it
  ssh config: ~/.local/state/la-boiste/quickstart/ssh_config
```

In `start` and `rebuild`, each line has its mark in the same column: `✔` for a line that worked, `!`, `✗` or `–` for a line to look at. After the lines, the MCP servers have a box, as in [status](#status). (The example is illustrative, shaped by the format above.) The `Sandbox` line says `Started` when the sandbox existed already. A start that changes things also prints `Sandbox` and `Daemon` `Stopped`, `Sandbox` `Removed` with the reason, and `Image` `Removed` for an image that a rebuild replaced. At the end, `start` removes from msb the old images that the rebuild replaced.

After the lines, `start` and `rebuild` show the [reminders](../sandbox/reference.md#reminders) that are to do, before the lines that say that the sandbox runs:

```text
 [+] Reminders
  ✧ Connect the sandbox to your tailnet
        la-boiste ssh -- tailscale up --operator=agent
```

`start` is idempotent. If the sandbox runs and the configuration did not change, `start` prints `– Sandbox <name> Running already, up N minutes` and changes nothing. It still shows the reminders that are to do. `up N minutes` is the uptime of the sandbox, as `status` gives it. It does not start a second Daemon and does not create a second sandbox. The Daemon holds a lock for as long as it lives. `start` reads the lock to know if the Daemon is alive.

`start` and `rebuild` refuse a second file with the same `name` as a sandbox that another file owns. The error names the file that owns the sandbox (the file `config_file` of the state directory). Run `la-boiste remove` with that file, or rename the sandbox in the new file.

`start` and `rebuild` refuse a declared volume that exists on the Host with a different kind or size. They refuse it before the validation, and change nothing. The error names each volume, what the Host has and what the file declares, for example `'quickstart@cache' is disk 1024 MiB on the Host, the file declares disk 2048 MiB`. The tip is to copy the data, then run `la-boiste stop`, `la-boiste volume rm <name>@<volume>` and `la-boiste start`. See [Volume lifetime](../sandbox/reference.md#volume-lifetime).

`start` returns when the Daemon is ready. The wait is 180 seconds. If the Daemon is not ready in time, `start` fails. If three tries of the Daemon in a row get the same error, `start` fails at once with this error and ends the Daemon. It does not stop the MicroVM. Correct the cause, then run `start` again.

#### Change of the configuration

`start` follows a changed configuration. [`--skip-build`](#start-with-no-build) changes the rows of the images. `start` compares the file with the last start, then it does the first action of this table that applies. The sandbox runs until the images are built (see [The build comes before the stop](design.md#the-build-comes-before-the-stop)):

| What changed | What `start` does |
|---|---|
| An input of the image of the main MicroVM | The header says `Updating`. It rebuilds only the stale images, stops the sandbox, removes the main MicroVM (with the reason) and starts. |
| An input of the image of an MCP server only (a Dockerfile or its context included) | It rebuilds only that image, stops the sandbox and starts. The main MicroVM is not removed: the MicroVM of a server is made again at each start. |
| The main MicroVM: the resources, the network, the mounts or the environment variables | The same, but it does not rebuild the images. |
| Only a value that the Daemon reads (for example the MCP servers or the registry proxy) | It stops the sandbox and starts it again. The main MicroVM is not removed. |
| Nothing, and the Daemon runs | Prints `Running already`. |

The declared volumes stay. A file outside a volume is lost in a recreated main MicroVM. `start` asks the [validation of the changes](#validation-of-changes) first, before it stops, builds or starts anything. See [How to change a sandbox](how-to-change-a-sandbox.md).

| Option | Meaning |
|---|---|
| `--skip-build` | Builds nothing. See [Start with no build](#start-with-no-build). |
| `--allow-<id>` | Validates the thing that has this ID. One flag for each ID. See [Validation of changes](#validation-of-changes). |

#### Start with no build

`la-boiste start --skip-build` starts with the images that exist, also the stale ones. It applies the other changes: the network, the mounts, the resources, the MCP servers and the other values. You still validate these changes. Only the builds are not asked. In a terminal, you can also answer `s` to the last question (see [In a terminal](#in-a-terminal)).

- For each stale image, `start` warns: `the image sandbox is older than the file: la-boiste start builds it`. `status` still shows the image as stale, and the next `start` builds it.
- When only the image of the main MicroVM changed, the main MicroVM is not replaced, and a sandbox that runs keeps running.
- Another change of the main MicroVM still replaces it, with the old image. Files outside the volumes are lost.
- An image that was never built is an error, before the validation: `the image 'sandbox' is not built yet: nothing to start with`.

### Validation of changes

**Design decision: there is no `--yes`, no `--trust-commands` and no flag that validates everything.** A script or an AI agent cannot start the sandbox with changes that nobody validated. It must name each ID, and each ID comes from a thing that the command showed in the diff. The reason is in [About the security model](../security-model.md#validation-of-changes).

`start`, `build` and `rebuild` change the Host, the images or the sandbox. Before they stop, build or start anything, they ask the user to validate what changes. They never do it half way: if the validation fails or is refused, nothing was stopped, built or started.

The validation has two steps, because the ID of a build comes from the hash of the inputs of the image, and an input can be the output of a command. So no command can run, and no hash can be computed, before every command is validated. Step 1 validates the commands and the changes of the plan. Step 2, once the commands are validated, saved and allowed to run, validates the builds. A plan never runs a command, so the changes of the plan need no approval before step 1.

#### What the user validates

| Kind | What it is | `start` | `build` | `rebuild` |
|---|---|---|---|---|
| `command` | A new or changed command that runs on the Host: a `from: command:` value or the `command` of a [Host MCP server](#host-mcp-commands). The exact string is validated. | yes | yes | yes |
| `build` | An image to build: it is missing, or its inputs changed. `build --all` and `build --no-cache` include the up-to-date images. | yes | yes | yes |
| `change` | A change of the plan since the last start, one for each section: images, volumes, network, values. The first start validates everything as new. | yes | no | yes |

The commands and the host keys are not "changes": a command is validated as a `command`, and a host key follows `Boistefile.lock`. A command that was validated once is saved in the approved set and is not asked again, unless its string changes. A build or a change is not saved: if the same thing is still pending at the next run, the command asks again.

#### Host MCP commands

The command of a [Host server](../glossary.md#host-server) is a `command` item. The Daemon runs it only when it is approved, so the approval is asked at the first use and at each change of its text, not at each rebuild. In a terminal and with no terminal, the item is a box. The first box of a run says that la boiste does not filter the network of a Host server, and that its environment is the one of the terminal of `la-boiste start`, not the one of the shell of the agent.

When the command does not start with `nono`, `sandbox-exec`, `docker` or `podman`, its box has the word `unsandboxed` in its title and a warning: the server runs with your rights and sees the files of the Host, not the code of the sandbox. The warning suggests the same command inside nono: `nono run --silent --allow-cwd -- <command>` (with `sh -c '<command>'` for a shell line). `check` shows this warning too, at each run. `plan` shows one box for all the Host servers with no known sandbox: each server with its command, and the suggestion once. la boiste does not judge how strict the sandbox is.

The suggestion is only a start. The server can need more `--allow` or `--profile` options: test it. For example, on the Mac of the author, an `npx` that mise installed did not run under the suggested command without more options.

#### The ID

The ID is the first 8 bytes of a SHA-256 of the thing, written as 16 hexadecimal digits, for example `3fa91c0b5d7e2a84`. The same thing always has the same ID. A changed thing has a new ID. So an ID validates exactly what the diff showed.

#### In a terminal

`start` asks. It asks each command first. When some commands are [approved](#approval-of-commands) already, the line `✔ 2 command(s) already approved for this sandbox` comes before the questions:

```text
Need some approval (2 command(s) run on the Host, sh -c)

┌ 1/2
│   $ pass show registry/token
└─ Approve?  yes  [no]  ←/→ Enter

┌ 2/2 · MCP kubernetes · unsandboxed
│   $ mise exec github:containers/kubernetes-mcp-server@0.2.0 -- kubernetes-mcp-server --read-only
│
│   ⚠ Unsandboxed: your rights, sees Host files, not sandbox code
│   → With nono: nono run --silent --allow-cwd -- <command>
│     (add needed --allow / --profile, and test)
│   Not filtered: network · Env from: terminal of `la-boiste start`, not the agent shell
└─ Approve?  yes  [no]  ←/→ Enter
```

Then, with the commands validated, it shows the changes of the plan (the same blocks as `plan`) and the builds, and asks once:

```text
Validate 4 change(s) and 1 build(s)?  yes  [no]  ←/→ Enter
```

When `start` has a build and every image exists, the question offers a third answer, `skip build`, which is selected first:

```text
Validate 1 change(s) and 1 build(s)?  yes  no  [skip build]  ←/→ Enter
```

| Answer | Effect |
| --- | --- |
| `yes` | Validates the changes and builds. |
| `skip build` | Validates the changes and keeps the current images (see [Start with no build](#start-with-no-build)). |
| `no` | Cancels. The command prints `cancelled: nothing was started`. |

`build` and `rebuild` do not offer `skip build`.

##### The selector

Each yes/no question of the CLI shows its choices on its own line, with the hint `←/→ Enter`. The selected choice is on a colour: red for `no` and for each choice of a removal question, yellow for `skip build`, else cyan. With no colour (`NO_COLOR` or `--color=never`), it is between brackets. At the start, it is `no`, or `skip build` where the question offers it. So, at the question above, with no colour:

```text
Validate 1 change(s) and 1 build(s)?  yes  no  [skip build]  ←/→ Enter     Enter: skip the build
Validate 1 change(s) and 1 build(s)?  yes  [no]  skip build  ←/→ Enter     after Left
Validate 1 change(s) and 1 build(s)?  [yes]  no  skip build  ←/→ Enter     after Left again
```

| Key | Effect |
| --- | --- |
| Right, Tab, `l` | Selects the next choice. After the last one comes the first one. |
| Left, Shift-Tab, `h` | Selects the previous choice. |
| Enter | Confirms the selected choice. |
| `y`, `n`, `s` | Selects and confirms `yes`, `no` or `skip build`, with no Enter. An Enter in the half second that follows does nothing, so that `y` then Enter does not answer the next question. |
| Ctrl-C, Esc, Ctrl-D | Answers `no`. |

After the answer, the line shows the question and the answer only: `✔ yes` (green), `✖ no` (red) or `➜ skip build` (yellow). For example `Validate 1 change(s) and 1 build(s)?  ➜ skip build`. There is no `q`.

The CLI asks a question only when the standard input and the standard output are terminals. Else it acts as [with no terminal](#with-no-terminal): the user cannot see a question that goes to a file or to a pipe, for example with `la-boiste start > start.log`. The removal commands then fail without `-y`.

If the terminal cannot give each key at once, the CLI asks for a line, for example `Approve? [y/N]`. The answer is `y`, `n`, `s` or the whole word, then Enter. Enter alone gives the choice in capitals. The end of the input cancels. After an answer that is not a choice, the CLI asks again, for example `Type y or n. Approve? [y/N]`.

#### With no terminal

With no terminal (a script, a CI job, an AI agent), the command prints on `stderr` the changes (the same blocks as `plan`), then `Give each id to start with --allow-<id>:` and one box for each thing, then the line to run. It exits with code 3. It stops, builds and starts nothing. The two steps are two runs: if a command is not validated, the first run lists the commands and the changes of the plan, not the builds (see [the two rounds](#two-rounds-when-a-command-feeds-an-image)).

```text
Validation needed (no terminal): the user must validate these changes.

┌ Plan · ops · + add  ~ change  - remove
│   <the blocks of the plan, as in plan>
└─ Plan: 1 to add, 0 to change, 0 to remove, 1 to build.

Give each id to start with --allow-<id>:
┌ command
│   $ pass show registry/token
└─ 3fa91c0b5d7e2a84

┌ build · sandbox (not built yet)
└─ a81d09e4c2b7f65d

┌ change · network (+1 -0)
└─ 0c5e7b21d9a4f386

la-boiste start --allow-3fa91c0b5d7e2a84 --allow-a81d09e4c2b7f65d --allow-0c5e7b21d9a4f386
```

Each thing has a box with its kind and what it is in the title (`command`, `build` or `change`), and its ID in the footer. A command box shows the command, and the notes of a Host server. The change item gives the counts of `+`, `~` and `-` of its section, for example `values (~1)`, `network (+2 -1)` or `images (~1)`. The colours follow the rules of `plan` (on `stderr`). The user runs the last line. An AI agent gets other text, with no such line: see [Agent mode](#agent-mode). The line names the command that was run: `start`, `start --skip-build`, `build` or `rebuild`.

`start` applies nothing until each ID is given. If the user passes only some IDs, the command prints the IDs that remain, with the same blocks, and exits with code 3 again. The approval of the commands is kept when all the command IDs are given. To refuse a change, edit the file.

#### Two rounds when a command feeds an image

If a command is not validated, the first run lists the commands and the changes of the plan with their IDs, exits with code 3, and ends with this note. The builds are not listed yet:

```text
┌ command
│   $ gpg --export-secret-keys signing
└─ 3fa91c0b5d7e2a84

┌ change · network (+1 -0)
└─ 0c5e7b21d9a4f386

la-boiste start --allow-3fa91c0b5d7e2a84 --allow-0c5e7b21d9a4f386
Images to build are listed in the next run, once these commands are validated (a build can depend on a command).
```

The second run saves the validated command in the approved set, runs it, and lists the builds. It lists only the IDs that this run did not get. With only the ID of the command, it lists the change and the build:

```text
┌ change · network (+1 -0)
└─ 0c5e7b21d9a4f386

┌ build · sandbox (not built yet)
└─ a81d09e4c2b7f65d

la-boiste start --allow-0c5e7b21d9a4f386 --allow-a81d09e4c2b7f65d
```

With every ID of the first run (the command and the change), it lists only the build, and its box holds only the build ID:

```text
┌ build · sandbox (not built yet)
└─ a81d09e4c2b7f65d

la-boiste start --allow-a81d09e4c2b7f65d
```

The CLI keeps only the commands between two runs. It does not keep a validated change or build (see [What the user validates](#what-the-user-validates)). So the run after the second one must give the change IDs of the first run again, with the build IDs of the second run:

```text
la-boiste start --allow-0c5e7b21d9a4f386 --allow-a81d09e4c2b7f65d
```

If it gives only the line that the second run printed, the change is pending again: the command exits with code 3 and lists it. A script that runs the printed line as it is runs in a loop. It must keep the IDs of the changes of the first run, and add them to the line of the second run. An AI agent gets no line: it gives the change IDs of the first run again, with the build IDs.

So a start with a command that feeds an image takes two rounds with no terminal: first `--allow-<command id>` and the change IDs, then the change IDs again with the build IDs. A start with no such command, or with its commands already approved, takes one.

#### Agent mode

The CLI detects an AI agent when one of these variables is set in the environment: `LB_AGENT`, `CLAUDECODE`, `AI_AGENT`, `GEMINI_CLI`, `CURSOR_AGENT` or `CODEX_SANDBOX`. It then adds text for the agent to [check](#check) and [plan](#plan).

With no terminal, the message of `start`, `build` and `rebuild` changes too. The title is `ASK THE USER, do not continue on your own (no terminal): these changes need the validation of the user.` After the changes comes the box of each thing, as above, with `--allow-<id>` in its footer. There is no line with all the IDs. Then come the steps: show the changes in a `diff` code block and show the diagram (as for [plan](#plan)), ask the user to run the command in a terminal, and, if the user wants the agent to run it, ask one question for each box and pass only the IDs that got a yes.

#### The limit of the mechanism

An ID is derived from the thing and printed by the tool. It proves that the thing was named, not that a human read it. Whoever runs the command with the IDs takes the responsibility. The mechanism stops the blanket bypass and the silent change: an agent that edits the Boistefile to open the network and runs `start` gets a diff and an ID that it must be given. It does not stop a hostile process that runs with the rights of the user. See [About the security model](../security-model.md#validation-of-changes).

#### When a command runs

- A command runs only after the user validated its exact string, in a terminal or with its ID.
- `check` and `plan` never run a command.
- The CLI runs the commands for the build inputs at `start`: the signing key and the build secrets.
- The Daemon runs the commands for the environment variables, the secrets, the signing key of the SSH filter and the passwords of the registries at its start. It runs a registry command again at each renewal of a registry token. The Daemon runs no command that is not in the approved set.
- The CLI runs identical command strings once per process and gives the output to each place that uses it. The CLI and the Daemon are two processes, so each can run the command once. The output stays in memory.
- A `from: command:` value runs with `/bin/sh -c`, in the working directory of the process. This is the directory where you ran `la-boiste`, not the folder of the configuration file. The Daemon keeps the directory of the CLI that started it. Write a path in an absolute form, or start from the same folder. A Host MCP command runs in the folder of the configuration file.

#### Approval of commands

The approved set is the file `approved-commands.json` in the [state directory](../daemon/reference.md#state-directory) of the sandbox. It is a JSON list of exact command strings: the `from: command:` values and the commands of the Host servers.

- **Never next to the configuration, never in `Boistefile.lock`.** These files are shared. A pulled change could then approve its own command before you see it.
- **When it is written.** `start`, `build` and `rebuild` save the commands when every command of the run is validated, before the changes and the builds. So a `n` to a later question keeps them. A `n` to one command saves none of the run.
- **How an approval ends.** A changed string is not in the set, so the CLI asks again. The old string stays in the file: if the configuration goes back to it, it is approved. `stop` does not end an approval.
- **How to remove one.** No command removes an entry, and `--allow-<id>` only adds. Delete the string from the list in the file. [`remove`](#remove) deletes the state directory, and the whole set with it.

An older version named the file `approved.json`. The CLI renames it at the first read.

### stop

Stops the sandbox. `stop` is the only supported way to stop. If the main MicroVM stops another way, the Daemon starts it again. `stop` keeps the approval of the commands.

`stop` asks the Daemon to stop the sandbox, and the Daemon runs the whole sequence. If a process survives, `stop` exits with a non-zero code and names the processes. A process of the agent user that ignores `TERM` is killed after 30 seconds. `stop` prints it on `stderr` and does not fail. The MicroVM is stopped in all cases. If the Daemon is dead, the CLI runs the stop sequence itself. For the sequence and the failure case, see [Daemon reference](../daemon/reference.md#stop-sequence).

`stop` prints `✓ Sandbox <name> Stopped 0.4s` and `✓ Daemon <name> Stopped`. If the sandbox does not run, it prints `– Sandbox <name> Stopped it was not running`.

### status

`status` shows the state of the sandbox and of each part that it needs. The first line is the verdict: `<name>  running, up 12 minutes, up to date`, or `stopped`, `starting`, `running, up 12 minutes, N problem(s)`, `running, up 12 minutes, N change(s) to apply`. `up 12 minutes` is the uptime of the sandbox: the time since its main MicroVM booted. A restart of the Daemon does not change it. When msb does not give it, the verdict says `up a moment`. A problem is a Daemon with an unreadable answer, a sandbox setup that failed, a service that failed or that does not answer, or an MCP server that is down. Then come the lines that need a look and that have no box (`Sandbox`, `Volume`, `Config`), then the tree of the Daemon, then one box (a Grouped box) for each part: the images, the MCP servers and the registries. A part that works has no mark. A mark tells what needs a look: `✗` problem, `!` to look at, `–` does not apply or does not run.

```text
ops  running, up 12 minutes, up to date

  Daemon · 3 services running  pid 4242
  ├─ registry   running  127.0.0.1:5000, 1.2 MiB transferred, 87 requests
  ├─ ssh-agent  running  /run/lb/ssh-agent.sock
  └─ mcp        running  2 server(s), 1 stdio process(es)
┌ Images · 1
│   sandbox  up to date  9aab8b856538  307.8 MiB  8 hours ago
└─
┌ MCP servers · 2
│   github  running      MicroVM running  1 process
│   memory  idle         Host
└─ ⚠ 1 server on the Host runs unsandboxed
┌ Registries · 1 through the proxy
│   ghcr.io  user alexandre
│   └─ push  ghcr.io/acme/*
└─ 1.2 MiB transferred, 87 requests since the daemon started (all registries)
```

(The example is illustrative, shaped by the format above.) The lines are:

| Line | Content |
|---|---|
| `Sandbox` | Shows only when the main MicroVM is not `running` and `ready`, or is stale. It gives the state of the main MicroVM in msb. A MicroVM that runs shows as `running` only when the Daemon is ready: else it is `starting`, or `down` when the Daemon does not run. When it runs, the line also tells the setup of the sandbox by the Daemon (engine, git, volumes, see [Provisioning](../daemon/reference.md#provisioning)): `ready` (the setup is done), `! preparing` (the setup is not done yet), or `✗ setup failed` with the first line of the error. `! Sandbox ... its configuration changed: start recreates it` tells that the main MicroVM is stale. |
| `Daemon` tree | The first line gives the number of services that run and the process ID, or `not running`. Then one branch for each service, which runs inside the Daemon: `registry` (the registry proxy), `ssh-agent` (the SSH agent filter) and `mcp` (the MCP service). A service is listed only when the configuration needs it. For `registry`, a `running` line ends with the bytes that the proxy carried in both directions (bodies of requests and answers) and the number of requests of the sandbox. The state is `running`, `starting`, `failed` with the error, `not running` when the Daemon does not run, or `no answer` when the Daemon does not answer in 2 seconds. The [Daemon reference](../daemon/reference.md#control-socket) gives the details. `✗ unreadable answer` tells that the Daemon is of another version of la boiste (see [Control socket](../daemon/reference.md#control-socket)). |
| `Images` box | One line for each image: the image of the main MicroVM (`sandbox`), then the images of the MCP servers. `up to date` with the hash of a built image, or `pulled` with the reference of an existing image that msb holds; both give the size and the age of the image in msb. Else `not pulled` for an existing image that msb pulls at the first start, `not built`, or `stale`. |
| `MCP servers` box | One box for the declared MCP servers. Servers that share their state and their sandbox are in the title, once: `5 on the Host · all idle, all unsandboxed`, and the body lists the names. Else the body has one line for each server, with its state (`running` with its number of processes, `idle`, `starting`, `down`, or `not running` when the Daemon does not run) and where it runs (`Host`, or `MicroVM` and its state). A server that does not run because its image is not there shows this only: `not built  start builds it`, or `not pulled`. `! ... image stale` tells that the inputs of its image changed. An image that is up to date is not shown: see the `Images` box. A `✗` or a `!` marks a server that is down or that the Daemon does not answer for. A footer tells how many Host servers run unsandboxed (see [plan](#plan)). |
| `Registries` box | One box for the registries of the proxy: the host and the user, then one line under them for each repository that the agent may push to, or `no push` on the line of the host. The box does not show where the password is read: see [plan](#plan). The footer has the bytes and the requests of the proxy since the start of the Daemon. |
| `Volume <name>@<volume>` | `! Volume <name>@<volume> changed` tells that the kind or the size of the volume on the Host is not the declared one. `start` refuses this change: remove the volume first (see [start](#start)). |
| `Config` | `! Config  the file changed since the start`. |

The counters (requests, bytes) are in memory in the Daemon. They count from the start of the Daemon and go back to 0 at its restart. They do not need an OpenTelemetry endpoint, and they hold no name and no address.

The last lines are the next commands to run. `start` applies each change, so `start` is enough. `rebuild` also works. For a line with `✗`, see [How to troubleshoot la boiste](troubleshooting.md#status-shows-a-failed-setup-a-failed-service-or-an-mcp-server-that-is-down).

| Option | Meaning |
|---|---|
| `--format human\|json` | `json` gives the same data as JSON. |

The fields of the JSON are fixed:

| Field | Content |
|---|---|
| `name` | The name of the sandbox. |
| `file` | The absolute path of the configuration file. |
| `daemon` | `{running, pid, unreadable}`. `unreadable` is `true` when the Daemon answered in a form that the CLI cannot read. |
| `ready` | `true` when the Daemon wrote its ready file. |
| `sandbox` | The state of the main MicroVM in msb (`running`, `stopped`, `absent`, `unknown`). |
| `sandboxSetup` | The setup of the sandbox by the Daemon: `done`, `pending`, `failed`, or empty when no Daemon answers. |
| `sandboxError` | Why the last setup failed. Empty when it did not fail. |
| `images` | The state of each image, by name: a reference (an existing image), `missing`, `stale` or `current`. |
| `stale` | A list of `{item, reason}`. `item` is `configuration`, `sandbox`, `image <name>` or `volume <name>@<volume>`. The list is empty when nothing is stale. |
| `imageRefs` | The image of msb of each image, by name: `{ref, present, bytes, created}`. `ref` is the reference (empty for an image that is not built), `present` is `true` when msb holds it, `bytes` is its size (0 when msb does not give it) and `created` is when msb made it (absent when msb does not give it). |
| `services` | A list of `{name, state, detail, error, requests, bytes}`, one item for each service of the Daemon, in the order of start. `state` is `running`, `starting`, `failed`, `not-running` or `no-answer`. `requests` and `bytes` are the requests of the sandbox and the bytes in both directions (bodies of requests and answers) since the start of the Daemon; they are not 0 only for `registry`. |
| `registries` | A list of `{host, username, push, password}`, one item for each declared registry, by host. `push` lists the repositories that the agent may push to. `password` is the source on the Host (`env`, `command` or `file`), never the value. |
| `mcpServers` | A list of `{name, microVM, http, state, processes, unsandboxed}`, one item for each declared MCP server, by name. `unsandboxed` is `true` for a Host server whose command does not start a known sandbox. `microVM` is the state of its MicroVM in msb, as `sandbox`; a Host server has no `microVM` field. `http` is `true` for an HTTP server. `state` is `up`, `starting`, `dead`, `idle`, or empty when no Daemon answers. `processes` is the number of stdio processes. |

### list

Lists the sandboxes of the Host as a table. `list` hides the builder sandbox `_builder`. The file path comes from the state file `config_file`, written by `start`.

```text
NAME        STATUS         CHANGES     FILE
quickstart  Up 12 minutes  up to date  ~/work/quickstart/Boistefile.cue
ops         Stopped        2 to apply  ~/work/ops/Boistefile
demo        Never started  -
```

(The example is illustrative, shaped by the format above.) `STATUS` is `Up 12 minutes` (the uptime of the sandbox, as in `status`), `Starting`, `Stopped` or `Never started`. `CHANGES` is `up to date`, `N to apply`, `file gone` or `-`.

| Option | Meaning |
|---|---|
| `-q`, `--quiet` | Prints only the names. |
| `--format human\|json` | `json` gives the same data as JSON: `name`, `file`, `running`, `ready`, `sandbox`, `status` (`running`, `starting`, `stopped` or `never-started`) and `changes` (a number, `-1` when the file is gone). |

### ssh

Opens an SSH session in the sandbox. The command uses the SSH configuration of the state directory. It is the same path that the ADE uses. A connection to a stopped sandbox starts it as the last `start` left it, also when you changed the file, and says so (see [Daemon reference](../daemon/reference.md#process)).

`la-boiste ssh <name>` works from any folder. With nothing after `--`, `ssh` opens a shell. The arguments before `--` go to `ssh`. `ssh` reads only the `ssh_config` of the state directory: its options are in [Files that the CLI writes](host-integration.md#files-that-the-cli-writes).

To open a server of the sandbox in the browser of the Host, use [`port-forward`](#port-forward). `ssh` also takes `-L`. `-R` (remote forward) does not work: the msb SSH server answers "remote port forwarding failed"; only `-L` works. `-L` is verified on a MicroVM (see [Verification status](../verification.md#cli)).

`ssh -- <cmd> [<arg>...]` runs one command in the sandbox. Each argument after `--` reaches the remote command as one word: the CLI quotes each argument for the shell that runs the command in the sandbox. Thus `la-boiste ssh -- printf '%s\n' 'a b'` prints `a b` on one line. To run a command line (with `;`, `&&`, a pipe, a redirection or a variable of the sandbox), give it to a shell as one argument: `la-boiste ssh -- sh -c '<command line>'`.

`ssh -- <cmd>` returns the exit code of the remote command, because `ssh` replaces the CLI process. The command runs as `sh -c` with a non-login shell: there is no `SSH_AUTH_SOCK` and no alias. The `PATH` has the mise shims, because the image sets `ENV PATH` (verified 2026-12-23, msb 0.8.5). To get `SSH_AUTH_SOCK` and the aliases, run the command line in a login shell of the `shell` of the image: `la-boiste ssh -- zsh -lic '<command line>'` (or `bash -lic`, `fish -lic`).

#### Files and code in and out with no forge

These flows move code and files between the Host and the sandbox with no forge, so the sandbox needs no forge in its allow list. They use the `ssh_config` of the [state directory](../glossary.md#state-directory), for example `~/.local/state/la-boiste/<name>/ssh_config` on macOS. Its host name is the name of the sandbox. Seen, no command recorded: manual run on 2026-12-23 (see [Verification status](../verification.md#network)).

With `git`, on the Host. The sandbox holds a bare repository, the agent clones it and pushes a branch, and the Host fetches the branch:

```sh
la-boiste ssh <name> -- git init --bare /home/agent/work/proj.git
cd <project on the Host>
GIT_SSH_COMMAND="ssh -F <state directory>/ssh_config" git push ssh://<name>/home/agent/work/proj.git main
# in the sandbox: git clone ~/work/proj.git ~/work/proj, commit, git push origin agent-work
# (the commit needs a Git identity: `#mise: git: {name: ..., email: ...}` in the file)
GIT_SSH_COMMAND="ssh -F <state directory>/ssh_config" git fetch --no-tags ssh://<name>/home/agent/work/proj.git agent-work:agent-work
```

For the next changes of the Host, push again with the same `git push` command. In the clone of the sandbox, run `git pull origin main`.

For code that you do not trust, prefer `git fetch` to `tar -x`. The archive comes from the sandbox, so it can hold paths, links and file modes that the agent chose. `git fetch --no-tags` writes only the objects and the branch in your repository, and you read the changes before you check them out.

With `tar`, on the Host. Copy a folder in, then copy it out:

```sh
tar -c . | ssh -F <state directory>/ssh_config <name> 'mkdir -p ~/work/dir && tar -x -C ~/work/dir'
ssh -F <state directory>/ssh_config <name> 'tar -c -C ~/work/dir .' | tar -x -C <empty folder>
```

To copy the data of a volume out, give its mount path, for example `~/data`. The sandbox must run, and the copy needs the same free space on the Host:

```sh
ssh -F <state directory>/ssh_config <name> 'tar -c -C ~/data .' | tar -x -C <empty folder>
```

The image has no `rsync`. Read the code that comes out before you run it on the Host: see [Volumes and Host files](../security-model.md#volumes-and-host-files).

### port-forward

Opens ports of the sandbox on `localhost` of the Host, for example to see a web server of the sandbox in a browser.

```sh
la-boiste port-forward 5173            # localhost:5173 is port 5173 of the sandbox
la-boiste port-forward quickstart 8080:80 5432
```

Each argument is `<port>`, or `<host port>:<port>` when the port of the Host is different. The ports stay open until you stop the command (Ctrl-C). The command stops with an error if a port of the Host is in use. It becomes `ssh -N -L`: a connection to a stopped sandbox starts it, as with [`ssh`](#ssh). Each local process of the Host can reach the ports: see [No route to the Host](../security-model.md#no-route-to-the-host).

`port-forward find [<name>]` lists each port that `localhost` reaches in the sandbox, with its process. A process of another user than `agent` shows as `-`. The ports that la boiste itself relays are not in the list. The command runs `lbguest ports` through SSH, so it starts a stopped sandbox. A sandbox that started with a release before v0.8.3 needs `la-boiste stop`, then `la-boiste start`.

`port-forward list [<name>]` (alias `ls`) lists the ports that are open now, for all the sandboxes or for one. It reads the processes of the Host, so it also shows the ports of an `ssh -L` that uses the `ssh_config` of a sandbox. To close a port, stop the process whose `PID` it shows.

In the shell, `port-forward <Tab>` proposes the sandboxes and the ports that `find` lists, each with its process. The completion starts no sandbox: a stopped one gives no port. A sandbox can have the name `list`, `ls` or `find`: when a port follows, the word is the `<name>`, so `port-forward find 80` opens port 80 of the sandbox `find`.

### build

Builds the missing and the stale images and starts nothing: the next `start` uses them. `build` asks the [validation of the changes](#validation-of-changes) first, for the commands and the builds only (not the changes of the plan). The plan that it shows is limited to the image blocks (`# sandbox image` and the `image` of the main MicroVM, with its `hash` and `# to build`). Its last line is `Plan: N to build.` With no image to build it prints `No image changes: the images of <name> are up to date.` `start` and `rebuild` show the whole plan. It prints one line by image, then a recap. The diff of `build` covers the images only, not the whole sandbox. On a terminal, one line is redrawn every 100 ms while an image builds: a spinner, the builder step in progress and the time elapsed, for example `[dev 3/5] RUN ...`. With steps in parallel, it is the last one started that still runs. The final export (`exporting to docker image format`) shows too, with no number. The line is cut to the terminal width with an ellipsis. When the image is done, the line is replaced by the result. Off a terminal (a pipe, CI), there is no spinner: only the result lines. The build of `build` is the same as the build of `start`.

```text
  ✓ Image  sandbox  Built       1m16s   9aab8b856538 · 307.8 MiB
  – Image  mcp-fs   Up to date  3f2a91c0d4e7
  – Image  tools    Existing    nothing to build: ghcr.io/x/y:1.2

1 image(s) built, 1 up to date. la-boiste start uses them.
```

(The example is illustrative, shaped by the format above.) A step served from the cache can pass too fast to be seen. The log of each build is the file `build-<image>.log` in the [state directory](../glossary.md#state-directory). The log has `build: <step>` when a step starts (and again when it is once more the step in progress), and `build done: <step>` at the end of a numbered step, followed by `(cached)` for a step from the cache. If a build fails, the command prints `✗ Image sandbox Failed 12s`, the last 10 lines of the log, `full log: <path>`, then `error: the image 'sandbox' did not build (...). Nothing was stopped or started.`

| Option | Meaning |
|---|---|
| `--all` | Rebuilds every image, even an up-to-date one. It validates the up-to-date images as builds too. |
| `--no-cache` | Build every image, and run every step again. It includes the up-to-date images, as `--all` does. Nothing comes from the layer cache, and the result goes in the cache. It does not replace a main MicroVM that exists: the hash of the inputs is the same, so `start` sees no change. To update a sandbox, use `rebuild --no-cache`. |
| `--allow-<id>` | Validates the thing that has this ID. See [Validation of changes](#validation-of-changes). |

`rebuild` is different: it builds all the images again, creates a new main MicroVM and starts.

### rebuild

The explicit forced rebuild. It asks the [validation of the changes](#validation-of-changes) (the commands, the builds and the changes of the plan), builds all the images again, stops the sandbox, removes the main MicroVM, then starts with a new main MicroVM. The sandbox runs during the build. If the build fails, the sandbox stays as it was. `start` does the same when an input of an image changed. Use `rebuild` to force it, for example to take a new commit of the dotfiles branch, which `start` does not see. You do not need `stop` before `rebuild`. Close the ADE and the IDE that connect to the sandbox before `rebuild`: see [Before a rebuild](../sandbox/how-to-connect-an-ade.md#before-a-rebuild). The root file system is new. Only the declared volumes stay. They keep their kind and size: `rebuild` refuses a volume whose declared kind or size changed (see [start](#start)). A rebuild keeps the SSH host key of the sandbox (`remove` deletes it). See [How to change a sandbox](how-to-change-a-sandbox.md).

`rebuild` applies the network, the resources, the mounts and the environment variables. msb applies these values when it creates the main MicroVM. `rebuild` prints the header `[+] Rebuilding <name>`, after one space, and ends as `start` does. It accepts `--allow-<id>`. It asks the validation first, so that a refusal does not leave the sandbox stopped.

| Option | Meaning |
|---|---|
| `--no-cache` | Run every step of the builds again. See [Update the tools and the agent CLIs](how-to-change-a-sandbox.md#update-the-tools-and-the-agent-clis). |
| `--allow-<id>` | Validates the thing that has this ID. See [Validation of changes](#validation-of-changes). |

### remove

Removes the main MicroVM, the images that la-boiste built for the sandbox (main MicroVM and MCP servers) and the state directory. An existing image reference (`image = "ref"`) is not removed. It also removes the login key and its registration in msb. It uses the frozen copy of the last `start`, so it works when the Boistefile is gone.

```text
  ✓ Sandbox  quickstart  Removed
  ✓ Image    quickstart@sandbox:9aab8b856538  Removed  307.8 MiB
  ✓ Image    quickstart@mcp-fs:3f2a91c0d4e7   Removed  10.3 MiB
  ✓ State    quickstart  Removed
  ! Volume   claude, work  Kept  la-boiste volume ls
```

(The example is illustrative, shaped by the format above.) `remove` refuses if the sandbox runs:

```text
error: quickstart is running

  tip: run 'la-boiste stop quickstart' first
```

`remove` keeps the volumes. It does not remove `Boistefile.lock`, which is next to the configuration. Use [`volume ls`](#volume) and `volume rm` to see and remove them, and [`image ls`](#image) for the images.

msb keeps its own state on the Host (the pulled images, volumes, the builder disk, the build cache). `remove` does not clean all of it. See [CLI and the Host](host-integration.md#files-of-msb).

### logs

Shows the log of the Daemon (the file `daemon.log` of the [state directory](../glossary.md#state-directory)). `logs` runs `tail` on this file, so the options after the name go to `tail`: `la-boiste logs quickstart -f` follows the log. With a name, it uses the frozen copy of the last `start`. The other log sources are not defined yet.

There is no option to list the denied network requests. msb keeps no Host record of them. See [How to allow a domain](../sandbox/how-to-allow-a-domain.md).

### volume

Works on the Host, not on one sandbox: it needs no Boistefile and no name. Alias `vol`. `remove` keeps the volumes, and these commands manage them. msb names a volume `<name>_<volume>`, where `<name>` is the name of the sandbox. A name has no `_`.

| Subcommand | Purpose |
|---|---|
| `volume ls [-q] [--format human\|json] [--sort name\|size\|date]` (alias `list`) | Lists every la-boiste volume of msb. `-q` (`--quiet`) prints the names only (`<sandbox>@<volume>`). |
| `volume rm <[SANDBOX@]VOLUME>... [-y]` (alias `remove`) | Removes volumes and the data in them. `-y` (`--yes`) does not ask. |
| `volume prune [-y]` | Removes every volume that is not `in use`. `-y` (`--yes`) does not ask. |

`volume ls` prints the columns SANDBOX, VOLUME (the name in the configuration, with no sandbox prefix), KIND, SIZE, CREATED (`2 hours ago`) and STATUS. The JSON field `name` gives the name in msb. The JSON items have the fields `name`, `sandbox`, `volume`, `kind`, `size` (in words, `""` for a `dir`), `createdAt` (RFC 3339, UTC) and `status`. STATUS is:

| Status | Meaning |
|---|---|
| `in use` | The frozen copy of the last `start` of an existing sandbox declares the volume. |
| `undeclared` | The sandbox exists, but its last `start` no longer declares the volume. |
| `orphan` | The sandbox was removed. |

`volume rm` takes `<sandbox>@<volume>`, or the bare name of the column VOLUME when only one sandbox has it (else it is an error that asks for `<sandbox>@<volume>`). It also takes `<sandbox>/<volume>` and the name in msb, `<name>_<volume>`. An unknown name is an error with a tip that names a similar volume. It refuses a volume of a sandbox that runs (tip: stop it first). It asks `Remove <name> and the data in it?` in a terminal (see [The selector](#the-selector)). With no terminal it fails with a tip to confirm in a terminal or to add `-y`: the data is the user's. It prints one line for each volume:

```text
✓ Volume lbtest-vr@data  Removed
```

SIZE is the capacity of a `disk`, as msb gives it. msb gives no size for a `dir`: the column shows `-`. For the space that a volume uses, run [`system df`](#system).

`volume prune` removes the `undeclared` and `orphan` volumes, with the same confirmation and the same lines (one for each volume). When there is none, it prints `– Volume Clean nothing to prune: every volume is declared by a sandbox`.

`--sort name|size|date` gives the order of `volume ls` and `image ls`, also with `-q` and in the JSON:

| Value | Order |
|---|---|
| `name` (default) | By sandbox, then by name. |
| `size` | The largest first. A `dir` volume has no size: it comes last. |
| `date` | The newest first. |

Equal items keep the order of `name`.

### image

Works on the Host, like `volume`. It manages the images that la-boiste built. The name of an image is `<sandbox>@<image>:<hash>`, where `<image>` is `sandbox` or `mcp-<server>`, for example `quickstart@sandbox:9aab8b856538`. In msb, the reference of the same image is `lb-<name>-<sandbox|mcp-<server>>:<hash>`. An image reference (`image = "ref"`) is not one of them.

| Subcommand | Purpose |
|---|---|
| `image ls [-q] [--format human\|json] [--sort name\|size\|date]` (alias `list`) | Lists the built images. `-q` (`--quiet`) prints the names only. |
| `image rm <SANDBOX[@IMAGE]>...` (alias `remove`) | Removes images. See the accepted names below. |
| `image prune` | Removes every image that is not `current`. |

`image rm` takes these names:

| Name | What it removes |
|---|---|
| `demo@sandbox:9aab8b856538` | This image. |
| `demo@sandbox` | Every build of this image. |
| `demo` | All the images of the sandbox. |
| `lb-demo-sandbox:9aab8b856538` | The image that has this reference in msb. |

`image ls` prints the columns SANDBOX, IMAGE (`sandbox:9aab8b856538`), SIZE, CREATED (`2 hours ago`) and STATUS. SIZE is the size of the image that msb gives. `remove`, `image rm` and the `Built` line of a build give the same number. The JSON items have the fields `image` (the reference in msb), `sandbox`, `kind`, `hash`, `size`, `createdAt` (RFC 3339, UTC) and `status`. STATUS is:

| Status | Meaning |
|---|---|
| `current` | Recorded as the image of an existing sandbox. |
| `replaced` | The sandbox exists, but a newer build is recorded. |
| `orphan` | The sandbox was removed. |

`image rm` and `image prune` do not ask: an image can be built again. Removing a `current` image prints a note that the next `start` builds it again. A failure (for example an image that the MicroVM of its sandbox still uses) prints `✗ Image <image> Failed <message>` and exits 1. Messages: `✓ Image <image> Removed <size>` (size in dim) and `– Image Clean nothing to prune: ...`. After the lines, a line gives the total:

```text
✓ Image  x@sandbox:9aab8b856538  Removed  307.8 MiB

Total reclaimed space: 307.8 MiB
```

Two sandboxes with the same configuration can have images with identical content. `remove`, `image rm`, `image prune` and `system prune` then remove only the name that you give or that they select: the other sandbox keeps its image.

### system

Works on the Host, like `volume` and `image`, on what la-boiste made. It does not count the disks of the builder.

| Subcommand | Purpose |
|---|---|
| `system df [--format human\|json]` | Measures the space of the images and of each volume. It lists the volumes by sandbox, then by name. |
| `system prune [--volumes] [-y]` | Removes the images that are not `current`. With `--volumes`, also the volumes that are not `in use`, with their data. `-y` (`--yes`) does not ask. |

`system df` and `system prune --volumes` read each file of the volumes. A `dir` with many files can take some minutes: a spinner shows the volume that is measured. Ctrl-C stops it.

```text
TYPE     TOTAL  IN USE  SIZE      RECLAIMABLE
Images   2      1       3.0 MiB   2.0 MiB
Volumes  2      1       12.0 MiB  8.0 MiB

SANDBOX  VOLUME  KIND  USED     CAPACITY  STATUS
demo     work    dir   4.0 MiB  -         in use
old      data    disk  8.0 MiB  1.0 GiB   orphan
```

USED is the space on the disk of the Host, as `du` counts it. A disk volume is a sparse file: a disk of `1G` that holds little data uses a few MiB. The size of an image is the one that msb gives. RECLAIMABLE is what `system prune --volumes` removes.

`system prune` lists what it removes, with the sizes, and asks. With no terminal, it fails without `-y`. It keeps the volumes of a sandbox that runs. At the end, it prints `Total reclaimed space`.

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

### completion

Prints the completion script of a shell on the standard output. The script completes the commands, the options, the name of a sandbox (the first argument of `start`, `stop`, `rebuild`, `build`, `remove`, `status`, `plan`, `logs`, `ssh` and `port-forward`), the name of an image for `image rm` (`<sandbox>@<image>:<hash>`), the name of a volume for `volume rm` (`<sandbox>@<volume>`), the folder of `init`, and the values of `--format`, `--color`, `--sort`, `--agent`, `--lang`, `--git-provider`, `--preset`, `--ade` and `--ide`. The names come from the Host at each completion.

```sh
la-boiste completion zsh > "${fpath[1]}/_la-boiste"   # zsh
la-boiste completion bash > /etc/bash_completion.d/la-boiste   # bash
la-boiste completion fish > ~/.config/fish/completions/la-boiste.fish   # fish
```

## Deferred

There is no `snapshot` command. msb can make snapshots, but la boiste does not use them, and it is not known if a snapshot holds the volumes. Before a risky change, copy the data of your volumes that you cannot get back.

## Internal commands

Two commands exist, but the user does not type them.

| Command | Purpose |
|---|---|
| `connect` | The SSH `ProxyCommand`. It restarts a dead Daemon as the last `start` left it (see [Daemon reference](../daemon/reference.md#process)), then opens the msb SSH stream to the sandbox. |
| `daemon` | The Daemon process. `start` runs it. |

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success. |
| 1 | The command failed. The error is on `stderr`. |
| 2 | Usage error (unknown command, flag, value or name). |
| 3 | Validation needed, and there is no terminal. The command printed the IDs to validate and did nothing. See [With no terminal](#with-no-terminal). |

This page owns the exit codes. A warning does not change the exit code. `stop` returns 1 when it reports a failed stop. `status` returns 0 also when it shows a problem. `ssh -- <cmd>` returns the exit code of the remote command. There is no exit code for each failure type (for example "Daemon not ready"): the error text on `stderr` gives the cause.

## See also

- [How to change a sandbox](how-to-change-a-sandbox.md)
- [How to troubleshoot la boiste](troubleshooting.md)
- [CLI and the Host](host-integration.md)
