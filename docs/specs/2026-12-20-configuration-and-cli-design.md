---
titre: Design of the configuration format and the CLI
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# Design of the configuration format and the CLI

This spec tells a builder what to build: the configuration file, the `la-boiste` CLI and the MCP aggregator. The product is not built yet. The terms are in the [Glossary](../glossary.md).

Where this spec and another page of `docs/` disagree, this spec applies. See [Updates of the existing pages](#updates-of-the-existing-pages). Where this spec and the schema disagree about the file format, the schema applies.

The mark **(proposal)** shows a choice that the author did not make. A builder can use it. The author can change it. All other choices are decisions of the author.

| Source | Content |
|---|---|
| [`internal/config/schema.cue`](../../internal/config/schema.cue) | The definitive schema: fields, types, defaults, rules across fields |
| [`internal/config/config.go`](../../internal/config/config.go) | Loads and checks the file. Its tests pass. |
| [`examples/`](../../examples/README.md) | Eight environments that pass the schema |
| [`examples/boiste/`](../../examples/boiste/README.md) | The CUE helper package |

This spec does not copy the fields of the schema. It gives their meaning and the behavior of the CLI.

## Intent

La boiste runs AI coding agents in a sandbox on a Mac. The sandbox is a MicroVM that msb makes. Each MCP server runs in its own MicroVM. One Daemon on the Mac serves each environment.

The user wants agents that work with no question at each step, and no access that the user did not declare. So one file declares all the access, and the CLI shows it before a start. The reasons for the isolation are in [About the security model](../security-model.md).

## Goals, non-goals and anti-goals

Goals:

- One file describes one environment. A reader of that file and of `plan` knows what the environment can reach.
- The CLI finds errors before it starts anything.
- One command starts an environment. One command stops it.
- The agent gets all the MCP features of all the MCP servers through one URL.
- A file from another person cannot run a command on the Mac before the user approves it.

Non-goals for the first version:

- A group system, or merge rules between files.
- Snapshots. It is not known if a snapshot holds the volumes.
- OAuth of MCP servers, and control of the branches that a push can change.
- A Linux Host or an Intel Mac.

Anti-goals. The product must not do these things, also later, unless the author changes the decision:

- Mount the code from the Mac. The user clones the code in the sandbox.
- Write in the configuration of an agent CLI, or in `~/.ssh`.
- Run a command from a configuration with no approval and no explicit flag.
- Remove volumes or rebuild a sandbox on its own.

## Constraints

- The Host is a Mac with Apple Silicon. The tests used msb 0.8.5.
- The CLI is in Go. It uses the CUE library and embeds the schema.
- CUE fields are in camelCase.
- The CLI is strict. An unknown field is an error.
- The file holds no secret value.
- The Daemon has no terminal. It cannot ask a question.
- The other Host rules are in [CLI and the Host](../cli/host-integration.md). The exceptions are in this spec.

## Approaches considered

| Question | Choice | Rejected, and why |
|---|---|---|
| Where the configuration lives | One CUE file for each environment | Three merged levels (user, project, environment). They need merge rules. A file of a repository could then widen the network or run a command on the Mac. |
| Reuse of lists | CUE: `list.Concat` and variables that start with `_` or `#` | A group system. CUE already does this work. The cost: a user who shares lists between files must write a CUE package. |
| Access to the code | A clone in the sandbox | A mount from the Mac. The agent could change files that the Mac later runs. The cost: the sandbox needs access to the forge. |
| MCP access of the agent | One aggregator with one URL | `thv vmcp` of ToolHive, which the `v0` branch used. It takes URL backends only, so each stdio server needs an HTTP bridge. |
| MCP declaration in the agent CLI | The user declares the URL once, in the dotfiles | One adapter for each harness in the CLI. It conflicts with the dotfiles of the user. |

The cost of the aggregator: it is code to write and to keep, and it reads the output of servers that nobody trusts.

## Configuration semantics

### The file

Without `-c <file>` (or `--config <file>`), the CLI looks in the current folder for `Boistefile`, then for `Boistefile.cue`. The first file that exists wins. The CLI does not look in the parent folders. If it finds neither, it fails: `no Boistefile or Boistefile.cue in this folder: go to the folder of the environment, or use --config <file>`. With the option, the file can have any name, with a relative or absolute path, and the CLI does not search. A file with no `.cue` extension is read as CUE. `Boistefile.lock` is next to the configuration file, whatever its name. Relative paths start at the folder of the file.

The top level holds `name`, `allowOutbound`, `volumes`, `sandbox` and `toolset`. [`examples/full-reference/`](../../examples/full-reference/Boistefile.cue) shows each option.

`name` identifies the environment on the Host: the state directory, the MicroVMs and the volumes. Two files with the same `name` are the same environment. The state directory records the path of the file. `start` and `rebuild` refuse a second file with the same `name`, and name the file that owns the environment.

### Volumes

The user declares a volume in `volumes`, then mounts it by reference. Only volumes stay after a rebuild.

- msb gets the volume as `<name>_<volume>` **(proposal)**. The schema does not permit `_` in a name, so the prefix is not ambiguous.
- `volume list` and `volume prune` see the volumes of this environment only **(proposal)**.
- `start` fails if the kind or the size of an existing volume differs from the declaration **(proposal)**.
- Engine storage needs a `disk` volume. See [Engine storage](../sandbox/reference.md#engine-storage).

### Host files

A mount of kind `file` gives one file of the Mac to one MicroVM. It is read-only by default. `rw` lets the MicroVM change the file on the Mac. A test on 2026-12-20 showed that both modes work on msb 0.8.5. The CLI has no special rule for any path, `.ssh` included.

The owner of the file in the MicroVM has limits. See [Host files](../sandbox/secrets.md#host-files).

### Images

`image.from` takes one of three forms.

| Form | Meaning | Where |
|---|---|---|
| A string | An existing image. There is no build. | Sandbox and MCP server |
| `dockerfile` | The CLI builds the Dockerfile. | Sandbox and MCP server |
| `mise` | The CLI writes the Dockerfile of the [managed image](../technical-choices.md#the-managed-image-wolfi-and-mise). | Sandbox only |

The Git identity (`git`) is system configuration. It is a field of `mise` only, not of `sandbox`. `git.sign` is the public key that signs the commits: `from` with a source, as in `env`, for example `sign: from: file: "~/.ssh/id_ed25519.pub"`, or a string. The CLI reads a `from` source when it builds the image. `git` is part of the image: a change to `git` or to the value of `git.sign` needs a rebuild, and `start` does not apply it. The private key stays on the Host. At runtime, the SSH agent filter shows only this key. A sandbox from a string or a `dockerfile` has no Git identity and no signing key.

A sandbox image of your own must obey the rules of [the custom image tutorial](../sandbox/tutorial-custom-image.md).

### Build network

`build.allowOutbound` closes the build network. Without it, the build reaches the whole public Internet. The Mac and the local network stay refused **(proposal, to test)**. The root `allowOutbound` does not apply to a build.

A closed list is the whole list, for a `dockerfile` image and for a `mise` image. The CLI adds no domain, and no helper adds one without the user: the file shows each rule. So a closed build of a `mise` image needs the build domains of the managed image in the list. The test list is in [Platforms](../platforms.md#internet-access-of-the-host-for-the-first-build). The tests did not prove that each domain is necessary.

### Network

The default is to refuse. Each rule is `target[:port][/udp]`. A domain with no port opens all ports. This is an explicit choice. A domain does not cover its subdomains.

| MicroVM | Its allow list is the union of |
|---|---|
| Sandbox | Root, `sandbox.allowOutbound` |
| MCP server | Root, `toolset.mcp.allowOutbound`, the list of the server |
| Builder | `build.allowOutbound` only |

A level adds rules. No level can remove a rule of another level.

A private IP address or CIDR block opens the local network. `plan` must mark each such rule. The private ranges are RFC 1918, link-local, loopback and `100.64.0.0/10` **(proposal)**.

Only domain names are tested. Wildcards, CIDR blocks, UDP and SSH are not.

The registry proxy does not use these lists. It serves each public registry. This is a product choice. See [The open registry proxy](../security-model.md#the-open-registry-proxy).

The helpers `boiste.outbounds.Anthropic`, `boiste.outbounds.GitHub`, `boiste.#ClaudeCode` and `boiste.#OnPort` cover the frequent cases. The file imports `la-boiste.dev/boiste`. The module name is a placeholder. The CLI embeds the package and supplies it at load time, so the user needs no `cue.mod`.

### Values from the Host

A value from the Host always uses `from`, with one of these sources:

| Source | How the CLI reads it |
|---|---|
| `env` | A variable of the Host |
| `command` | The output of a string that a shell runs on the Mac |
| `file` | The content of a file of the Host |

A registry password uses the same form. A build secret accepts `env` only. `git.sign` is not a build secret: it is a public key, so it accepts all three sources and goes in the image. The CLI removes the last newline of a file or of a command output. A command runs with `/bin/sh -c` in the working directory of the process (where you ran `la-boiste`), not in the folder of the configuration.

The `command` of an MCP server is a different field. It is a string that the CLI splits into arguments, with quotes and no shell. No variable expands.

A source that gives no value has this effect:

- For a registry, the Daemon skips the registry and writes a warning.
- For all other values, `start` fails and names the source **(proposal)**.

### `env` and `secrets`

| Field | What the MicroVM holds | Who gets the real value |
|---|---|---|
| `env` | The value | Each process in the MicroVM, the agent included |
| `secrets` | An msb placeholder | The hosts in `sendTo`, in HTTP headers only |

A value in `env` can be a secret or not. The user decides. `sendTo` does not open the network: the host must also be in an allow list. The limits of placeholders are in [Secrets reference](../sandbox/secrets.md#secret-placeholders). The [first experiment](#experiment-1-secret-placeholders-for-an-agent) tested placeholders for a simulated agent in the sandbox. A real agent session is not tested.

Give each token the fewest rights that the task needs.

### Known host keys

A `knownHosts` value is a public key or `"auto"`. The CLI resolves `"auto"` once and records the key and its fingerprint in `Boistefile.lock`, next to the configuration. The user commits this file. Only `lock --update` changes a recorded value.

- The CLI can read the GitHub keys from `https://api.github.com/meta`.
- For another forge, the CLI reads the key from the SSH server **(proposal)**. The user must check the fingerprint.
- `start` resolves a missing entry and shows the fingerprint.
- The format of the lock file is JSON **(proposal)**.

### Stale images

The CLI computes a hash of all inputs of each image: the image and build configuration, the lock file, the Dockerfile and the context. It keeps the hash with the image **(proposal)**. When the inputs change, `status` and `start` report a stale image. The CLI does not rebuild on its own.

A change upstream does not change the hash, for example a new commit on the dotfiles branch.

A change of the network, the resources or the mounts does not make the image stale. But msb applies these values when it creates the sandbox. So `status` also reports a stale sandbox, and `start` creates a new sandbox. Until then, the old rules stay. A rule that the user removed stays active.

### Resources

| MicroVM | CPUs | Memory |
|---|---:|---:|
| Sandbox | 2 | 2G |
| MCP server | 1 | 512M |
| Builder | 2 | 4G |

Only 2 CPUs and 3G are tested. The default memory is 2G. The tests did not use 2G. Heavy uses, such as the server of an ADE (for example Orca) or an agent CLI in a build, are not tested with 2G. The root disk size is optional.

## CLI

```text
la-boiste [-c <file>] <command>
```

| Command | Behavior |
|---|---|
| `init` | Writes a small configuration in `Boistefile`, or in the file that `--config` names, like [quickstart](../../examples/quickstart/Boistefile.cue). Never overwrites a file. |
| `check` | Finds errors. Starts nothing, runs no command, uses no network. |
| `plan` | Shows what `start` will do. Runs no command and shows no secret value. |
| `start [--allow-<id>...]` | Takes the frozen copy of the configuration, asks to validate the new or changed commands, the builds and the changes of the plan, builds a missing image, starts the Daemon. Does nothing more if the environment runs. |
| `stop` | Runs the [stop sequence](../daemon/reference.md#stop-sequence) and keeps the approval. |
| `status [--json]` | Shows the Daemon, the sandbox, each MCP server and each stale item. |
| `list [--json]` | Lists the environments of the Host. |
| `ssh [-- <cmd>]` | Opens a shell, or runs one command in the sandbox. |
| `rebuild` | Stops, builds, then starts with a new sandbox **(proposal)**. Accepts `--allow-<id>` **(proposal)**. |
| `remove` | Removes the environment. Refuses if it runs. Keeps the volumes. |
| `logs [-f]` | Shows the logs. `-f` follows them. |
| `volume list` | Lists the volumes of the environment. |
| `volume prune [-y]` | Removes the volumes that the file does not declare. Asks first. `-y` does not ask. |
| `lock [--update]` | Resolves the missing `"auto"` values. With `--update`, resolves all of them again **(proposal for the form with no option)**. |

`connect` and `daemon` are internal commands.

Exit codes: 0 for success, 1 for a failure, 2 for a usage error. `ssh -- <cmd>` returns the exit code of the remote command **(proposal)**. A warning does not change the exit code **(proposal)**.

### What `check` does

CUE checks the shape of the file. `check` does the remaining work:

- It turns each hidden `_…Error` field of the schema into a readable message. The message names the value and the rule.
- It makes sure that the Host files, the Dockerfiles and the build contexts exist.
- It reports an MCP server with no `transport`, a `stdio` server with a `port` or a `path`, and a `streamable-http` server with no `port`. CUE finds these errors, and `check` names the server.
- It warns when the only rule for a `sendTo` host does not open HTTPS **(proposal)**.

### What `plan` shows

The images and their sources. The volumes and Host files with their modes. The effective allow list of each MicroVM and of each build, with the private network marks. The name and source of each value. Each command, as written. The host keys that are recorded or not yet resolved.

### Approval of commands

A `from: command:` value runs on the Mac with the rights of the user. A file from a repository is enough to add one. So the CLI asks before it runs one.

The CLI records the approved set on the Host: the exact command strings. It keeps them in the state directory, never next to the configuration. `stop` does not end the approval. The set depends on the configuration only.

1. `start`, `build` and `rebuild` ask the user to validate what changes: a new or changed command, an image to build and a change of the plan (`build` asks for the commands and the builds only). A command that is in the approved set is not asked again.
2. If nothing is to validate, `start` asks nothing. It needs no terminal and no flag.
3. The CLI runs identical command strings once and gives the output to each place that uses it.
4. `--allow-<id>` validates one thing. The ID is the first 8 bytes of a SHA-256 of the thing, as 16 hexadecimal digits. There is no `--yes` and no flag that validates everything, on purpose.
5. With something to validate and no terminal, `start` prints the changes and one ID for each thing, and exits with code 3. It runs nothing. For an AI agent (`LB_AGENT`, `CLAUDECODE`, `AI_AGENT`, `GEMINI_CLI`, `CURSOR_AGENT` or `CODEX_SANDBOX` set), the title asks the user to validate. See [CLI commands](../cli/commands.md#validation-of-changes).
6. If the user refuses, `start` stops and runs nothing.

The Daemon has no terminal. It runs an approved command again after its restart, or to renew a credential.

These rules protect the approval:

- `start` saves a frozen copy of the resolved configuration, with no secret value, in the state directory. The Daemon reads this copy only. A later edit of the file has no effect until the next `start`.
- The Daemon runs no command that is not in the approved set.
- `connect` restarts a dead Daemon only while the hash of the file equals the hash of the frozen copy of the last `start`. This covers the ADE and `la-boiste ssh`. If the file differs, the SSH connection fails, and the message tells the user to run `start`.

Resolved values stay in memory only.

## MCP aggregator

The aggregator is a vMCP server: one MCP server that shows all the MCP servers of the environment. It carries all MCP features, not only tools. It is in Go, with the official [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk). It runs in the Daemon.

```mermaid
flowchart LR
    A["Agent in the sandbox"] -->|"one URL"| R["Guest relay"]
    R -->|"vsock"| V["Aggregator (in the Daemon)"]
    V -->|"stdio"| S["MCP server (MicroVM)"]
    V -->|"HTTP"| H["MCP server (MicroVM)"]
```

The Daemon holds the registry credentials, and the aggregator parses the output of untrusted servers. So the aggregator can later move to a separate process. Keep it in a package that gets no credential, to permit that move **(proposal)**.

### The URL of the agent

The agent uses one URL in the sandbox: `http://127.0.0.1:4483/mcp` (port and path are a **proposal**). The URL does not change when the user adds a server. It also answers, with empty lists, when there is no server **(proposal)**.

The user declares this URL once for each agent CLI, in the dotfiles. The first version writes nothing in the configuration of an agent CLI.

### Servers

Each server must state its transport in the field `transport`. The CLI does not find the transport from the other fields.

| `transport` | Fields | How the aggregator reaches it |
|---|---|---|
| `"stdio"` | No `port` and no `path` | It runs the command in the MicroVM and uses its input and output, through the msb SDK. [Experiment 2](#experiment-2-the-aggregator) showed this path with `ExecStream` and no `socat`. |
| `"streamable-http"` | `port` (required) and `path` (optional, default `/mcp`) | It connects to the port of the MicroVM. |

Without `command`, the server runs the command of its image.

### Sessions

The aggregator opens one backend session for each client session **(proposal)**. [Experiment 3](#experiment-3-the-full-aggregator) tested these rules, and they held with clients and servers in the protocol `2025-11-25` ([results](../../experimentations/12-mcp-aggregator-full/RESULT.md)):

- When a client session starts, the aggregator opens its own session to each server. It initializes that session with the capabilities of that client.
- Thus a server sees only the capabilities of its client.
- A request of a server goes to the client session that owns the backend session.
- Subscriptions, the log level and the state of a server are for each client. A client does not see the state of another client.

The setting `sessions` of a server selects the mode **(proposal)**:

| Value | Behavior |
|---|---|
| `"perClient"` (default) | One backend session for each client session, as above. |
| `"shared"` | One backend session for all client sessions. The clients share the state of the server. Use it for a server with no state, to start fewer processes. |

The costs of `perClient`:

- For a stdio server, each client session starts one process in the MicroVM of the server. Each process uses memory and needs time to start.
- An HTTP server already accepts many sessions. It starts no new process.
- When a client session ends, the aggregator ends its backend sessions and their stdio processes.
- The aggregator lists the tools of a server for each session. The list can differ from one session to another.
- When a server dies, the restart applies to each of its sessions.
- The memory of the aggregator grows with the number of sessions.
- A limit on the number of sessions for each server is open.

[Experiment 2](#experiment-2-the-aggregator) used one backend session for all clients. So its results stay valid for `shared`.

Two limits of `perClient` came from [Experiment 3](#experiment-3-the-full-aggregator):

- `perClient` isolates the processes, not the storage of a server. Two processes of the memory server with the default file shared one graph. The experiment gave each process its own file with a test hook. La boiste does not solve this: the user configures the storage of the server. See [Open and untested points](#open-and-untested-points).
- The protocol `2026-07-28` has no sessions. A stateful HTTP handler of the Go SDK serves only the older versions. How `perClient` works with a client in `2026-07-28` is open.

### Features of the servers

A server name has no `_`, so the first `_` of a prefixed name separates the server and the original name. A resource URI uses another prefix, because a URI can contain `_`.

[Experiment 2](#experiment-2-the-aggregator) tested the rules for tools, resources, resource templates and subscriptions ([results](../../experimentations/11-mcp-aggregator/RESULT.md)). It tested subscriptions from a client in the protocol `2025-11-25` to a server in `2026-07-28`. The other rules in this table are a **proposal**. [Experiment 3](#experiment-3-the-full-aggregator) tested them with clients and servers in `2025-11-25`, and they held ([results](../../experimentations/12-mcp-aggregator-full/RESULT.md)). A server that does not declare `logging` answers `logging/setLevel` with an error, so the aggregator must send the level only to a server that declares `logging`.

| Feature | Rule |
|---|---|
| Tools | A tool gets the name `<server>_<tool>`. |
| Prompts | A prompt gets the name `<server>_<prompt>`. Its arguments do not change. |
| Resources | A resource gets the URI `boiste://<server>/` followed by its original URI. The aggregator does not change or encode the original URI. `resources/read` removes the prefix before it sends the request to the server. |
| Resource templates | The rule of resources applies. `file:///{path}` becomes `boiste://memory/file:///{path}`. |
| Subscriptions | The aggregator sends `resources/subscribe` to the server. With `perClient`, it sends it in the backend session of the client. With `shared`, it counts the subscribed sessions of each URI. It sends `resources/updated` only to the subscribed sessions. From the protocol version `2026-07-28`, a `subscriptions/listen` stream replaces `resources/subscribe`. The aggregator supports both, on the side of the clients and on the side of the servers. |
| Completions | The aggregator finds the server from the reference, a prompt name or a resource URI. It removes the prefix and sends the request to that server. |
| Logging | The aggregator sends the log messages of a server to the client sessions. The logger name gets the server name as a prefix. With `perClient`, the messages of a backend session go to its client only, and `logging/setLevel` goes to the backend sessions of that client. With `shared`, `logging/setLevel` goes to all servers. |
| `list_changed` | The aggregator sends it for tools, prompts and resources. |
| Progress | The aggregator keeps a map of progress tokens for each call. It sends the progress of a server only to the session that made the call. |
| Cancellation | The aggregator sends the cancellation of a client to the server of the call. |
| Ping | The aggregator answers a ping. |

### Requests of a server

A server can send requests to the client: sampling, roots and elicitation. These rules are a **proposal**. [Experiment 3](#experiment-3-the-full-aggregator) tested them, and they held ([results](../../experimentations/12-mcp-aggregator-full/RESULT.md)). In `shared`, it tested one client with a call in progress at a time. A request of a `shared` server outside a call fails, as the rules say.

- With `perClient`, a request of a server goes to the client session that owns the backend session. The aggregator does not need the call to find that session.
- The backend session has the capabilities of its client. So a server does not send a request that its client cannot answer.
- The newest MCP specification deprecates sampling. A server gets the sampling capability only if its client declares it.
- The aggregator answers `roots/list` with the roots of the client session. It sends the `roots/list_changed` of a client to the backend sessions of that client.

With `shared`, a server initializes once, so it cannot get the capabilities of each client. For this mode:

- The aggregator initializes the server with all the client capabilities that it can route.
- A request of the server goes to the client session that made the call in progress. The aggregator finds that session from the call.
- If no call is in progress, the request fails with an error that names the server.
- The aggregator refuses a request if the client of the call does not declare the capability.

### Failure of a server

These rules are a **proposal**. [Experiment 2](#experiment-2-the-aggregator) showed that the proposal holds in the tested parts. These parts are the removal of the tools at the death and the tool error that names the server. They also include the restart after a delay, with the tools back in the same session, and the time limit. The tests also covered the resources: their removal at the death, the error of a read that names the server, and their return. The growth of the delay, a stop of the MicroVM, the warning of `start` and the size limit are not tested. The features other than tools and resources are not tested.

- A dead server does not stop the aggregator or the other servers.
- Its tools, prompts, resources and resource templates go from their lists. The aggregator sends `list_changed` for each list. A request to the server returns an error that names the server.
- The Daemon restarts the server with a growing delay. `status` shows its state. With `perClient`, the restart applies to each backend session of the server. Each stdio process starts again.
- A server that does not start gives a warning, and `start` succeeds.
- The aggregator limits the time and the size of each answer.

The aggregator does not judge the content of tool descriptions, results, prompts, resources or log messages. A hostile server can put instructions in them. It can also ask the model for text through sampling, or ask the user for data through elicitation.

## Experiments before the code

Each experiment goes in `experimentations/`, like the others.

### Experiment 1: secret placeholders for an agent

**Done** on 2026-12-20, except step 2: [results](../../experimentations/10-sandbox-secrets/RESULT.md). Steps 1, 3 and 4 passed with a simulated agent, in one run on one Mac with msb 0.8.5. The real value reached the allowed host in `Authorization: Bearer`, in a custom header and in `Authorization: Basic`, where msb replaced the placeholder inside the base64 text. `git` itself did not run. Root found no real value in the environment, the command lines or the files of the MicroVM. An `msb ssh` session held the same placeholder, and the secret worked from it. Another host got the HTTP 403 `secret_policy_denied` and no request. So `secrets` keeps its meaning for the sandbox. A use that is not HTTP, for example `git` over SSH, cannot work with a placeholder. Step 2, a real agent session, is a manual step and is not done.

Do this first. Put a token in `sandbox.secrets`. Then, in the sandbox:

1. Run an HTTP tool that sends the token in a header, for example `gh api user`. The declared host must get the real value.
2. Run a real agent session that uses the token through such a tool.
3. Read the environment and the files as root. The real value must not be there.
4. Try `git` over HTTPS. Record if `Authorization: Basic` works.

If step 1 or 3 fails, the author must decide what `secrets` means for the sandbox.

### Experiment 2: the aggregator

**Done** on 2026-12-20, except the step with a real agent: [results](../../experimentations/11-mcp-aggregator/RESULT.md). A prototype of the aggregator in Go, with the MCP Go SDK, ran on the Mac as a separate program, not in the Daemon. A test client, not a real agent, listed 32 tools of a stdio server and an HTTP server on one URL, each with its prefix. It called one tool of each server. The stdio path used `ExecStream` of the msb SDK, and the image had no `socat`. When a server died, its tools left the list, the client got `list_changed`, and a call gave a tool error that named the server. The other tools still worked. The tools came back in the same session after the restart, for both kinds of server. A call over the time limit gave a tool error. The stdio process got the placeholder of its secret. A second run added resources: the client listed the resources and templates of both servers with the prefix `boiste://<server>/`, and read them. Only the subscribed session got `resources/updated`. The resources left at the death of the server and came back. The sessions on the URL used the protocol `2025-11-25`, and the server sessions used `2026-07-28`. So the aggregator joined `resources/subscribe` on the side of the clients with the `subscriptions/listen` stream of the SDK on the side of the servers. A finding before the series: an allowed domain over HTTPS needs TLS interception on port 443 in msb 0.8.5, or msb resets the TLS connection. See [Open and untested points](#open-and-untested-points). The connection of a real agent CLI is a manual step and is not done.

Do this before the code of the aggregator.

Setup: one stdio server and one HTTP server, each in its own MicroVM. The [memory server](../../examples/mcp-servers/memory/Dockerfile) can be the stdio server. A prototype of the aggregator serves both on one URL.

| Step | Pass criterion |
|---|---|
| One real agent connects to the URL. | It lists the tools of both servers, with their prefixes. |
| The agent calls one tool of each server. | Both calls return the correct result. |
| Kill the stdio server. | Record what the agent sees. The other tools still work. |
| Restart it. | Record if the agent gets the tools back with no new session. |
| Repeat the two last steps with the HTTP server. | Same records. |
| Give a secret to the stdio server. | The process that msb starts gets the placeholder, and the declared host gets the value. |

[An earlier test](../../experimentations/04-host-channel/RESULT.md) carried stdio through `socat` in the MCP image. An image of another person can have no `socat`. So step 1 must also prove the path through the msb SDK.

### Experiment 3: the full aggregator

**Done** on 2026-12-21, except the step with a real agent: [results](../../experimentations/12-mcp-aggregator-full/RESULT.md). The experiment extended the prototype of Experiment 2 and ran it on the Mac, not in the Daemon. It gave 19 PASS and 1 PARTIAL. Two test clients, one with sampling, roots and elicitation and one with none, used the URL at the same time. Each client session got its own backend sessions, with the capabilities of its client. The client with no capability did not get the tools that make requests, so its server could not send them. Prompts, completions, log messages and progress went to the correct server and to the correct client. A cancel stopped the server. Each request of a server reached the client that owned the backend session. In `shared`, the aggregator refused the requests of a client with no capability. In `perClient`, a client did not see the memory entity of the other client, and in `shared` it saw it. The end of a session stopped its stdio processes. Each `perClient` session cost about 73 MiB in the MicroVM for two Node processes. A dead server lost its items in each session, with `list_changed`, and got them back. The clients and the backend sessions used the protocol `2025-11-25`. The PARTIAL: a client session in `2026-07-28` on the URL is not possible with the stateful HTTP handler of the Go SDK. The limits of `perClient` are in [Sessions](#sessions).

The experiment is in `experimentations/12-mcp-aggregator-full`. [Experiment 2](#experiment-2-the-aggregator) already tested the resources ([results](../../experimentations/11-mcp-aggregator/RESULT.md)). It tested the list, the templates and the read. It tested the subscription from a `2025-11-25` client to a `2026-07-28` server, and the death and the restart of a server. Experiment 3 kept a client in `2026-07-28` with its `subscriptions/listen` stream, and the prompts. It also kept the completions, the logging, the progress, the cancellation, the sampling, the roots and the elicitation. It also kept two clients at the same time and the backend sessions for each client. Experiment 2 used one backend session for all clients, so its results apply to `shared` only.

Do this before the code of the features other than tools.

Setup: the server `@modelcontextprotocol/server-everything` runs as one stdio server and as one HTTP server, each in its own MicroVM. This server gives prompts, resources, resource templates, subscriptions, logging and completions. It also sends sampling, roots and elicitation requests. Before the run, the author must check the exact list of features in the version of the package. Two clients connect: one declares sampling, roots and elicitation, and the other declares none of them.

| Step | Pass criterion |
|---|---|
| List the resources and the templates. Read one resource through its prefixed URI. | Each URI has the prefix `boiste://<server>/`. The read returns the content of the original resource. |
| Subscribe to a resource that changes. | The subscribed session gets `resources/updated`. The other session does not get it. |
| Get a prompt with arguments. | The name has the prefix. The server gets the arguments with no change. |
| Ask for the completion of a prompt argument and of a template argument. | The correct server answers. |
| Set the log level, then make the server write log messages. | The clients get the messages. The logger name has the server name as a prefix. |
| Call a long tool with a progress token, then cancel the call. | The client gets the progress with its own token. The server gets the cancellation. |
| From the client that declares the capabilities, make the server send a sampling, a roots and an elicitation request during a call. | Each request reaches that client. Each answer reaches the server. |
| Do the last step from the client that declares no capability. | In `perClient`, the server sends no request, because its backend session does not have the capabilities. In `shared`, the aggregator refuses each request with an error. |
| Connect the two clients at the same time. Each calls tools, reads resources and subscribes. | Each client gets only its answers, its progress and the requests of its calls. |
| With the memory server in `perClient`, client A creates an entity. Client B reads the graph. | Client B does not see the entity. |
| Do the last step with the memory server in `shared`. | Client B sees the entity. |
| In `perClient`, record the capabilities that each backend session gets at its initialization. | Each backend session has the capabilities of its client, and only those. |
| End the session of one client. | The aggregator ends its backend sessions. Its stdio process stops. The other client still works. |
| Open N client sessions, then end them. | Record the number of stdio processes in the MicroVM after each step. It is N with N open sessions, and 0 at the end. Record the memory of the aggregator. |
| Kill each server, then restart it. | The clients get `list_changed` for each list, at the death and at the restart. The other server still works. |

## What the builder decides

- The Go packages and the CLI library.
- The text of the messages, the text output and the fields of `--json`.
- The logs and the files of the state directory, except where this spec gives them.
- The protocol between the CLI and the Daemon.
- The generated Dockerfile, within the [existing choices](../technical-choices.md).
- The restart delays and the limits of the aggregator. The limit on the number of sessions for each server is not for the builder: it is an [open point](#open-and-untested-points).
- The form of the server prefix in a logger name.

## Open and untested points

The tests of the product are in [Platforms](../platforms.md#not-tested). These points are new:

| Point | State |
|---|---|
| Placeholders for an agent in the sandbox | Tested with a simulated agent: Bearer, custom header, Basic, `msb ssh`, root view, refusal of another host. A real agent session is not tested. [Experiment 1](#experiment-1-secret-placeholders-for-an-agent). |
| Aggregator, stdio through the msb SDK | Tested with `ExecStream` and no `socat`, with a prototype outside the Daemon. [Experiment 2](#experiment-2-the-aggregator). |
| Aggregator in the Daemon, with a real agent CLI | Not tested. Also not tested: a stop of a server MicroVM, a long outage and the size limit of an answer. [Experiment 3](#experiment-3-the-full-aggregator) tested two test clients at the same time. |
| An allowed domain over HTTPS with no TLS interception | msb 0.8.5 resets the TLS connection. Seen in a MicroVM with no secret in [experiment 2](#experiment-2-the-aggregator). TLS interception on port 443 corrects it. So each MicroVM with a domain rule needs TLS interception, the MCP servers included. The cause in msb is not known. A domain rule with a port other than 443 is not tested. |
| The port of an HTTP server on `127.0.0.1` of the Mac | Each local process can call the server with no authentication. A path with no Host port is not designed. |
| The aggregator URL | It has no authentication. Each process in the sandbox can use each feature of each server. The agent can be root, so the author accepted this for tools. Authentication of the URL stays open. |
| MCP resources | Tested with a prototype outside the Daemon: list, templates, read, subscription from a `2025-11-25` client to a `2026-07-28` server, death and restart of a server. A subscription does not survive a restart of the server. [Experiment 2](#experiment-2-the-aggregator), [results](../../experimentations/11-mcp-aggregator/RESULT.md). |
| Two eras of the MCP protocol | Open. Before `2026-07-28`, a client subscribes with `resources/subscribe`. From `2026-07-28`, it uses a `subscriptions/listen` stream. The aggregator must support both. Experiment 2 tested the join of the two eras: `2026-07-28` with the servers and `2025-11-25` with the clients, for the subscription and the update. [Experiment 3](#experiment-3-the-full-aggregator) showed that a stateful HTTP handler of the Go SDK cannot serve `2026-07-28`: a client that asks for it gets `2025-11-25`. A stateless handler has no session for `perClient`. How the aggregator serves a client in `2026-07-28` is open. |
| MCP features other than tools and resources | Tested with a prototype outside the Daemon, in `2025-11-25`: prompts, completions, logging, progress, cancellation, ping, `list_changed`, sampling, roots and elicitation. [Experiment 3](#experiment-3-the-full-aggregator), [results](../../experimentations/12-mcp-aggregator-full/RESULT.md). |
| Capabilities of each client | Proposal: with `perClient`, each backend session gets the capabilities of its client. With `shared`, the aggregator refuses a request at routing time. See [Requests of a server](#requests-of-a-server). Tested in `2025-11-25`, in [Experiment 3](#experiment-3-the-full-aggregator). In `2026-07-28`, the server offers the tool and refuses the request at the time of the call. |
| One backend session for each client session | Proposal: the default `perClient` isolates the state of a server for each client. `shared` keeps one session for all clients. Tested in [Experiment 3](#experiment-3-the-full-aggregator). `perClient` does not isolate a server that keeps its state in a file. See [Sessions](#sessions). |
| Limit on the number of sessions for each server | Open. With `perClient`, each client session of a stdio server starts one process in its MicroVM. In [Experiment 3](#experiment-3-the-full-aggregator), one session with two stdio servers used about 73 MiB in the MicroVM. |
| Tool names in the text of a prompt or a resource | The prefixes prevent name collisions. But the aggregator does not change a tool name in the text of a prompt or a resource. |
| Size and time limits for resources and prompts | Not decided. |
| Subscriptions after a restart of a server | Not designed. |
| Storage of a server for each client session | Decided on 2026-12-21: out of scope. With `perClient`, the processes of a server share the files of its MicroVM. The user configures the storage of the server. La boiste adds no setting and no isolation for it. The [example of MCP servers](../../examples/mcp-servers/README.md#state-of-a-server-for-each-session) shows the choices. |
| Aggregator in a separate process | Not decided. |
| Declaration of the URL in each of the eight agent CLIs | Not tested. |
| Limit on the length of a tool name in an agent CLI | Not tested. |
| Refusal of the Mac and the local network during an open build | To test. |
| Wildcard, CIDR, private address, UDP and SSH rules | Not tested. |
| A domain that resolves to a private address | Behavior not known. `plan` cannot mark it. |
| Name characters and length that msb accepts for a volume | Not tested. |
| Owner of a mounted file, for a user that is not `root` | The schema has no owner field. |
| Domains of a closed `mise` build | The list in Platforms comes from one test. Wildcard rules such as `*.r2.cloudflarestorage.com` are not tested. |
| Private base image for a build | No design. |
| Sign-in of an agent CLI in the sandbox | Not tested. |

## Updates of the existing pages

On 2026-12-20, the pages of `docs/` changed to match this spec and the results of the two experiments.

## Implementation notes

The product was built after this spec and validated on real MicroVMs on 2026-12-21. The spec above is not changed. These points differ from it, or fix what it left open.

| Subject | Implementation |
|---|---|
| HTTP MCP server with no `port` | A schema error, not a warning. `check` names the server. |
| HTTP MCP server address | The server must listen on `0.0.0.0` in its MicroVM. A server on `127.0.0.1` is not reachable and gives no tool. The Host port is a free port on `127.0.0.1` that the Daemon chooses. |
| Format of `Boistefile.lock` | JSON: `{"knownHosts": {"<domain>": [{"type", "key", "fingerprint"}]}}`. GitHub keys come from `https://api.github.com/meta`. Other forges: the keys that the SSH server shows in a handshake with no authentication. |
| Fields of `status --json` | `name`, `file`, `daemon` (`running`, `pid`), `ready`, `sandbox`, `stale` (a list of `item` and `reason`). `status` does not list the MCP servers. |
| `list` | Hides the builder environment `_builder`. It reads the path of the file from the state file `config_file`. |
| Secret placeholder | `LB_PH_<NAME>`, not the default `$MSB_<NAME>` of msb. A host outside `sendTo` gets a connection reset, not an HTTP 403. The placeholder stays in a query string. |
| Approval of commands | The approved commands are in `approved.json` in the state directory. A command string runs once for each process: the CLI and the Daemon can each run it once. |
| `rebuild` | Accepts `--allow-<id>`. It asks for the validation before it stops the environment. |
| Change of the configuration | `start` follows it. An image whose inputs changed is rebuilt (only the stale ones). A new image of the sandbox gives a new sandbox. A new image of an MCP server only keeps the sandbox. A stale sandbox (resources, network, mounts, environment variables) is recreated without a rebuild of the images. A change that only the Daemon reads restarts the Daemon. With no change and a running Daemon, `start` prints "already running". The volumes stay, and a file outside a volume is lost in a recreated sandbox. `rebuild` is the explicit forced rebuild. `status` prints the reason of each stale item. |
| Same name, other file | `start` and `rebuild` fail with an error that names the file that owns the environment (state file `config_file`). Run `la-boiste remove` with that file, or rename the environment. |
| `dotfiles` in a managed image | Exclusive with `tools` and `aliases` (schema error). The repository brings the `mise` configuration (`config.toml` or `mise.toml` at its root, cloned into `~/.config/mise`). A dotfiles package that ships its own `home/.config/mise/config.toml` conflicts with the clone (rare). |
| Run of a command | Only after the approval of the exact string. `check` and `plan` never run one. The CLI runs the commands for the build inputs at `start`. The Daemon runs the commands for the values, the SSH filter and the registries at its start, and a registry command again at each token renewal. The output stays in memory, once for each process. The command runs with `/bin/sh -c` in the working directory of the process (where the user ran `la-boiste`), not in the folder of the configuration. |
| `Boistefile.lock` | Next to the configuration. `knownHosts: "auto"` is trust on first use. `stop` and `remove` never delete it. Delete it, or run `lock --update`, to resolve again. |
| Stop sequence | One script in the MicroVM: TERM, a wait of up to 30 s, KILL of the agent-user processes only, `sync`. The engines are not a separate step. A killed agent-user process is printed on `stderr` and does not fail `stop`. A surviving engine or agent-user process fails `stop` and is named. |
| MCP aggregator | Serves tools, prompts, resources, templates, completions, logging, progress, cancellation, `list_changed` and `resources/subscribe`. Limits: 2 minutes for each call, 1 MiB for each answer, not configurable. Restart delay: 1 s, doubling up to 30 s. The service exists only when `toolset.mcp.servers` is not empty. |
| `perClient` servers | Start at the first session, so the first `tools/list` after `initialize` can be empty. The MicroVMs of the servers do not survive a restart of the Daemon. Their volumes do. |
| Helpers `la-boiste.dev/boiste` | Always embedded in the CLI. A `cue.mod` above the folder of the file does not change this. |
| Network rules | `target[:port][/udp]`. No `/udp` means TCP. `*.domain` is written `.domain` for msb. |
| Registry proxy relay | Uses the guest loopback port 5000. |
| `plan --output <file>` | Writes the plan as data or a diagram in place of the text plan (`internal/plan/visual.go`). The extension chooses the form: `.json` (nodes and edges with a status), `.html`, `.svg` (Pele, falls back to `mmdc`), `.png` and `.pdf` (`mmdc`), any other as Mermaid text, `-` for Mermaid on the standard output. `--dark` and `--light` choose the colours. It compares the configuration with the frozen copy of the last `start` (`frozen.json`): added, changed or removed, for nodes and edges. Secrets show the name only, never a value. Not tested: the `.html` page in a plain browser, `mmdc`, and Pele without `LB_PELE_ROOT`. See [`plan`](../cli/commands.md#plan). |
| `build` | Builds the missing and stale images with no start (`--all`: every image). See [`build`](../cli/commands.md#build). |
