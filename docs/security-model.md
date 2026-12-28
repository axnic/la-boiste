# About the security model

This document explains what la boiste protects, against which threat, and where the protection stops. The parts and their communication are in [About the components and how they communicate](architecture.md). The terms are in the [Glossary](glossary.md).

> **In short.** The code in the sandbox is the attacker. Three boundaries hold it: the MicroVM (its own kernel), the network filter of msb outside the MicroVM (deny by default, domain names checked), and one vsock channel to the Daemon instead of a network route to the Host. A [Host MCP server](#host-mcp-servers), when you declare one, is a way through them. Secrets stay on the Host: the sandbox gets a placeholder, a proxy token or signatures. The limits are plain: an allowed host gets everything that the sandbox sends to it, the sign-in token of an agent CLI is readable in the sandbox, and some channels are not in `allowOutbound` (see [Channels that are not in `allowOutbound`](#channels-that-are-not-in-allowoutbound)). The full list is in [Known limits](#known-limits). To list what the agent can reach with your file, see [How to describe the access of a sandbox](sandbox/how-to-describe-the-access-of-a-sandbox.md).

Sections: [The threat](#the-threat) · [Out of scope and assumptions](#out-of-scope-and-assumptions) · [Three boundaries](#three-boundaries) · [Secrets stay on the Host](#secrets-stay-on-the-host) · [The configuration file](#the-configuration-file) · [Validation of changes](#validation-of-changes) · [Host MCP servers](#host-mcp-servers) · [The open registry proxy](#the-open-registry-proxy) · [Known limits](#known-limits) · [What la boiste does not do](#what-la-boiste-does-not-do) · [Hosts that any third party can use](#hosts-of-the-helpers-that-any-third-party-can-use)

## The threat

An AI coding agent runs commands that nobody reads before they run. The agent can make a mistake. A file, a web page or a dependency can also give it hostile instructions. So la boiste treats the code in the sandbox as untrusted.

The attacker of this model is the code in the sandbox: a prompt injection, a hostile dependency, an untrusted repository or a hostile MCP server. It is not a person or a process on the Host.

La boiste does not try to make the agent safe. It limits what the agent can reach. The agent does its work with all the rights of the sandbox. The damage that it can do stays in the sandbox, in the access that the user declared, and in the [channels that are not in `allowOutbound`](#channels-that-are-not-in-allowoutbound).

The assets on the Host are these:

- The files of the user.
- The services that listen on the Host or on the local network.
- The secrets: API tokens, registry credentials and SSH private keys.

## Out of scope and assumptions

La boiste assumes these facts. It gives no protection when one of them is false.

- **The Host is trusted.** The user account, its processes and its files are trusted. A process of the same user can read the state directory, use the sockets of the Daemon, read the volumes and change the configuration file. The defense in depth of the Host, for example a separate user account or what the programs of the Host read in `~/.microsandbox/volumes/`, is the choice of the user. For example, each process of the user can read the [CA key of msb](sandbox/network-reference.md#rules).
- **msb is trusted.** msb runs the MicroVMs, filters the network, decrypts HTTPS and holds the real values of the secrets. A defect or a compromise of msb is out of scope. Report it to msb. For example, la boiste relies on msb for its [keychain item](sandbox/secrets.md#keychain-item-of-msb) and for the [trust store that it uses upstream](sandbox/network.md#the-cost-of-tls-interception).
- **The hypervisor holds.** An escape from the MicroVM through a defect of the hypervisor or of msb is out of scope. See [The MicroVM boundary](#the-microvm-boundary).
- **A local attacker is out of scope.** La boiste does not protect against a person or a malware that already runs on the Host.
- **The allowed hosts are trusted** for what the sandbox sends to them. See [What la boiste does not do](#what-la-boiste-does-not-do).

## Three boundaries

### The MicroVM

The agents run in a MicroVM with its own kernel. A container shares the kernel of the Host. A MicroVM does not. A process that is root in the sandbox is root in the MicroVM only.

This choice is important because the agent can be root. When the image has `docker`, the agent user is in the group `docker`, and in the sandbox this group gives root access. With `podman` or with no container engine, the agent user is not in this group. La boiste accepts this. The agent often needs a container engine for real work. The MicroVM is the boundary, not the user rights in the sandbox. The rights are in [Sandbox reference](sandbox/reference.md).

#### The MicroVM boundary

msb runs each MicroVM as a process on the Host, with the rights of the user: the Host needs no root access. The MicroVM reaches the Host through virtual devices and channels of msb: virtiofs for the volumes and the Host files, vsock for the channel of the Daemon, the network path of msb, and the SSH stream and the control path of msb. A defect in msb, in the hypervisor or in one of these devices can give code in the sandbox the rights of the user on the Host.

Not known: la boiste did not audit the code of msb or of the hypervisor, and no test tries an escape. The [security advisories of msb](https://github.com/superradcompany/microsandbox/security) are the source for its defects.

### The network filter outside the sandbox

A filter in the sandbox has no value against a root user. So msb filters the network outside the sandbox. The network is deny by default. The sandbox reaches only the rules in the egress allow list. A rule is a domain or an IP address, with an optional port. **A domain rule on a port other than 443, or on UDP, turns the strict mode of the filter off for that machine, and this weakens the check of the name: see [Strict mode](sandbox/network-reference.md#strict-mode).** The other results are in [Network reference](sandbox/network-reference.md#rules).

msb checks the name of the domain in the TLS connection and in the HTTP request. Its DNS proxy answers only for the declared names, unless `"@public"` is set. la boiste sets the DNS rebind protection of msb to true for every closed network (the default of msb is also true: the explicit value protects against a change of this default). The DNS proxy does not forward an undeclared name to the upstream resolver (verified in an MCP server MicroVM and in the image of a sandbox: see [Rules](sandbox/network-reference.md#rules)). For this check, msb decrypts the HTTPS traffic of the sandbox. A CA of msb is in the sandbox. This is a cost: msb sees the HTTPS traffic in clear text.

The filter blocks the usual ways around a domain filter: a direct IP address, a changed resolver, a changed `/etc/hosts`, a forged `Host` header, domain fronting, UDP outside DNS, and QUIC. (Tested once with a prototype, not with `la-boiste`: see [Verification status](verification.md#network).) Each path and its result is in [Network reference](sandbox/network-reference.md). The mechanism is in [About the network of a sandbox](sandbox/network.md).

### No route to the Host

The sandbox has no network route to the Host. It has one vsock channel to the Daemon. The Daemon decides which services are at the other end. Each service is an explicit choice. A service on the Host that the Daemon does not relay does not exist for the sandbox. The Daemon itself is code of la boiste that the sandbox reaches: see [Known limits](#known-limits).

The sandbox does not reach the gateway, the Host name of msb, private addresses, the cloud metadata address or the MicroVM of an MCP Toolset. A Host MCP server is an exception that the user declares: see [Host MCP servers](#host-mcp-servers). (Tested once with a prototype, not with `la-boiste`: see [Verification status](verification.md#network).)

In the other direction, no port is open outside the Host. But loopback ports exist, and each local process of the Host can reach them:

- The port of each HTTP MCP server, on `127.0.0.1`: a free port for a server in a MicroVM, the port that the server opens itself for a Host server.
- Each port that you open with `la-boiste port-forward` or `ssh -L`, while the command runs.
- The BuildKit port of the builder, during a build, while `lb-builder` runs. It has no TLS and no authentication. The code of la boiste binds the port to `127.0.0.1` with `LoopbackPorts`, as for the MCP servers (from the code, not checked with `lsof` on a Host).

For SSH, la boiste publishes no port: the SSH client reaches the sandbox through a stream of msb (`msb ssh serve --stdio`). Not known: that msb opens no port of its own for it.

## Secrets stay on the Host

A secret that enters the sandbox can leak. So la boiste keeps each credential out of the sandbox, in one of three ways.

| Secret | Where the real value stays | What the sandbox gets |
|---|---|---|
| API token in `secrets` | Host, in msb | A secret placeholder. msb puts the real value in the HTTP headers to the hosts in `sendTo` only. |
| Registry credentials | Host, in the registry proxy | A token of the registry proxy, for this sandbox only. |
| SSH private key | Host SSH agent | Signatures of any data, through the SSH agent filter, for the declared keys only. |

With these ways, an attacker in the sandbox can use a secret while the sandbox runs. The attacker can ask for a signature, or send a request with the token to the declared host. The attacker cannot copy the private key or the registry credentials. The attacker cannot copy the value of a secret either, unless the declared host sends the value back in its answer (see [Limits of secret placeholders](sandbox/secrets.md#limits)). When the sandbox stops, the access stops, except for a value that a host sent back: revoke that key at its provider.

The SSH agent filter signs any data with a declared key. It does not check that the data is a commit. So the key can also authenticate an SSH connection, for example to a forge where the key is registered. The filter exists only when the file declares a signing key (`sshAgent`, which `git.sign` of the managed image sets). With no signing key, the Daemon starts no SSH agent filter, and the sandbox has no access to an SSH agent of the Host. Register this key on a forge only where the agent must push over SSH. HTTPS with a token is the recommended push. See [Push the commit](sandbox/how-to-sign-commits.md#push-the-commit).

msb puts the real value in `Authorization: Bearer`, in a custom header and in `Authorization: Basic`, where it replaces the placeholder inside the base64 text. Root finds no real value in the MicroVM. An `msb ssh` session holds the same placeholder. Another host gets no request: msb alone answers HTTP 403 `secret_policy_denied`, and the sandbox gets a connection reset with the network configuration of la boiste.

The placeholder works in HTTP headers only. A use of the secret that is not HTTP, for example `git` over SSH or a signature, gets the placeholder and fails. The placeholder hides the value. It does not limit the requests: the agent can use the secret at the allowed host.

### Values that enter a MicroVM on purpose

The user can also put a value in a MicroVM. These values are not protected:

- A value in `env` enters the MicroVM. Each process in it can read the value, the agent included. A value in `env` can be a secret or not. The user decides.
- A Host file that a mount gives to a MicroVM is in that MicroVM. With `rw`, the MicroVM can change the file on the Host.
- The sign-in of an agent CLI, for example the OAuth token of Claude Code or of Codex, is in the files of its volume. The agent can read it, and send it to an allowed host. See [Secrets reference](sandbox/secrets.md#sign-in-of-an-agent-cli).

Give each token the fewest rights that the task needs. The detail of each source is in [Secrets reference](sandbox/secrets.md).

### Volumes and Host files

La boiste does not mount a folder of the Host. A mount of kind `file` gives one file of the Host to a MicroVM, and `check` refuses a folder with the message `<path> is a directory; only a file of the Host can be mounted`. A mounted folder would look safe, but the agent could write in it files that the Host runs later. This page owns this rule.

But a `dir` volume is a folder that msb keeps on the Host, at `~/.microsandbox/volumes/<name>_<volume>/`. A Host file with `rw` is a file of the Host. The agent can write any content in them.

A file that the agent wrote can run code on the Host when a tool of the Host opens it. Examples: `.git/hooks` and `.git/config` for `git`, `.envrc` for direnv, `.vscode/tasks.json` for an editor, a task or a configuration of mise. Do not run `git`, an editor or another tool of the Host in the folder of a volume. Get the work out through a forge, or with no forge by `git fetch` (see [Files and code in and out with no forge](cli/commands.md#files-and-code-in-and-out-with-no-forge)), and read it before you run it. See [How to work on one of your projects](sandbox/how-to-work-on-a-project.md).

## The configuration file

The configuration file is an input that la boiste does not trust fully. A file from a repository, or from another person, can ask for these actions:

- **Run commands on the Host.** A `from: command:` value and the `command` of a [Host MCP server](#host-mcp-servers) run on the Host with the rights of the user. So `plan` shows each command and runs none. `start` asks the user to validate each new or changed command, and no flag validates them all: see [Validation of changes](#validation-of-changes). The CLI records the approved commands in the state directory, never next to the file. The Daemon runs no command that is not in the approved set.
- **Open the local network.** A private IP address, a CIDR block or `"@private": true` in an allow list opens the local network to a MicroVM. `plan` marks each such rule, and `check` gives a warning for it (see [check](cli/commands.md#check)). A declared name with a private address resolves only with `allowPrivateDomains: true`: `plan` shows this field, and `check` gives a warning (see [Private domains](sandbox/network-reference.md#private-domains)).
- **Give a Host file to a MicroVM.** `plan` shows each Host file with its mode.

The Daemon reads a frozen copy of the configuration that `start` saved. A later edit of the file has no effect until the next `start`. An SSH connection can restart a dead Daemon, also after an edit of the file. The Daemon then reads this copy only (see [Daemon reference](daemon/reference.md#process)). So an edit cannot reach the Daemon without a new `start` and its approval.

Read a file that you did not write before you start it. The rules are in [About the design of the CLI](cli/design.md#start-asks-before-it-runs-a-command).

## Validation of changes

**Design decision: there is no `--yes`, no `--trust-commands` and no flag that validates everything.**

Before `start`, `build` or `rebuild` changes anything, the user validates what changes: a new or changed command, an image to build, a change of the plan (images, volumes, network, values). In a terminal, the user answers a question. With no terminal (a script, CI, an AI agent), the command prints the changes and one ID for each thing, and exits with code 3. The user validates with `start --allow-<id> --allow-<id>`.

A flag that validates everything would let a script, or an agent, start the sandbox with changes that nobody read. Here, the script or the agent must name each ID, and each ID comes from a thing that the command showed in the diff. An ID is the first 8 bytes of a SHA-256 of the thing: the same thing has the same ID, and a changed thing has a new one. So an ID validates exactly what was shown.

The limit, stated plainly: the tool derives the ID from the thing and prints it. An ID proves that the thing was named, not that a human read it. Whoever runs the command with the IDs takes the responsibility. The mechanism stops the blanket bypass and the silent change. For example, an agent that edits the Boistefile to open the network and runs `start` gets a diff and an ID that it must be given. It does not stop a hostile process that runs with the rights of the user.

The validation has two steps: the commands first, then the builds, because the ID of a build comes from the hash of the inputs of the image, and an input can be the output of a command. With no terminal, this can take two runs.

The rules, the output and the exit codes are in [CLI commands](cli/commands.md#validation-of-changes).

## Host MCP servers

A Host MCP server (a `command` with no `image`) runs on the Host with the rights of the user. It is a way from the sandbox to the Host. Each process in the sandbox can call its tools, with no authentication. A prompt injection can thus use these tools with the rights of the user. For example, a server that reads files gives the agent the files of the Host.

La boiste puts no limit on such a server: no MicroVM, no network filter, no secret placeholder, no mount rule. The user approves its command at the first use and at each change of its text (see [Validation of changes](cli/commands.md#validation-of-changes)). The approval is for the text of the command, not for what the program does, or for a later version of it.

To limit a Host server, run its command in a sandbox tool, for example nono, or give the server an `image` so that it runs in a MicroVM. La boiste does not judge how strict the sandbox of the tool is.

A server in a MicroVM also has no authentication. But it reaches only its mounts and its allow list. In each case, la boiste does not read the bytes, so it does not judge what a server sends to the agent. A hostile server can put instructions for the agent in its answers.

The Daemon gives one process to each connection of a stdio server. It does not isolate the storage: two processes that write one file share one state.

## Telemetry

Telemetry is off by default. It turns on when you set an OTLP endpoint in the standard `OTEL_*` variables. The Boistefile cannot turn it on.

- **What leaves the Host.** Spans and metrics about the commands, the builds, the MicroVM actions and the requests of the registry proxy: names, durations, status codes, sizes and the identifiers that [the reference](cli/host-integration.md#telemetry) lists. MCP traffic gives no span.
- **To where.** To the endpoint that you choose. La boiste sends nothing to another address.
- **From where.** From the Host process (the CLI and the Daemon), never from a MicroVM.
- **What never leaves.** Secrets, headers, credentials, the content of MCP traffic, the text of an error and the arguments of a build step.

The names of the registry repositories and of the images do leave. Use a collector that you trust. Not known: the export of the registry spans and of the metrics to a real collector from a running sandbox. See [Verification status](verification.md#build-and-image).

## The open registry proxy

By default, the registry proxy serves every public registry. This is a product choice, not a defect.

A container engine pulls images from many registries. A closed proxy makes the user declare each registry before each new image. This friction is high, and the risk of a pull is low.

The proxy runs when the image has a container engine, or when the file declares a registry in `toolset.registries`. The cost is a second channel out of the sandbox, outside the egress allow list. This channel accepts only the registry API paths. Push goes only to the declared repositories, but each process that can use the container engine can push to them. But an attacker in the sandbox can pull from a public registry that the attacker controls, and the requests can carry data. The rules of the proxy are in [Network reference](sandbox/network-reference.md#registry-proxy).

## Known limits

This is the full list of the known limits. The risks that follow from the assumptions (the Host and msb are trusted) are in [Out of scope and assumptions](#out-of-scope-and-assumptions). Each limit is a choice or a known gap. The column "Applies to" says which files have the limit: every file, or the files with the field or the rule that it names. Other pages give only the limits of their topic. The verification status of each item is in [Verification status](verification.md).

| Item | Applies to | Limit | What it means for you |
|---|---|---|---|
| Git over SSH | `git.sign` | The declared key authenticates through the SSH agent filter on every server where it is registered (verified 2026-12-23, msb 0.8.5). Only `#ssh: true` of a forge helper adds the rule on port 22 and the host key, and it turns strict mode off. The helper without it opens HTTPS (port 443) only. | Clone and push over HTTPS, the recommended way. The rule for the key and the tests are in [Push the commit](sandbox/how-to-sign-commits.md#push-the-commit). |
| Signatures while the sandbox runs | `git.sign` | A compromised sandbox can ask the SSH agent filter to sign any data with a declared key. It cannot get the private key. | Declare a key that you made for la boiste. |
| Root in the sandbox | `containerEngine` | When the image has `docker`, the agent can be root through the group `docker`. It can read the token of the registry proxy. | The MicroVM is the boundary. |
| Corporate HTTP proxy | The CLI and the build | A corporate HTTP proxy is not supported. | The first build needs a direct Internet connection. |
| Strict mode off | A domain rule on a port other than 443, or on UDP | A domain rule on a port other than 443, or on UDP, turns strict mode off for that machine, and weakens the check of the name. A protocol that is not HTTP or TLS needs this, or an IP rule. See [Strict mode](sandbox/network-reference.md#strict-mode) and its [test results](sandbox/network-reference.md#test-results). | For SSH or a database, a domain rule is the expected way: HTTP and HTTPS still check the name. To keep strict mode on, set `strict: true`: these rules then do not work. `check` names the rules that cause it. |
| IPv6 | Every file | No IPv6 egress seen in the one test: the sandbox has a link-local address only, and `curl -6` failed. The schema refuses IPv6 rules. Not known on Linux, or on a Host with an IPv6 network. | IPv6 is not a path around the filter on the tested Host. |
| Agent sign-in | An agent CLI | The sign-in token of an agent CLI is in the volume of the agent: see [Secrets reference](sandbox/secrets.md#sign-in-of-an-agent-cli). The sign-in of Claude Code with the pasted code was seen, with no command recorded. The API key mode (a key in `secrets`) is not known. The Claude domains come from the documentation of Claude Code. | The agent can read and send its own sign-in token. |
| Values in `env` and Host files | `env`, a file mount | They are readable in their MicroVM. | Give a MicroVM only what it needs. |
| Linux state directory | Every file, on Linux | `XDG_RUNTIME_DIR` is often a `tmpfs` that the system clears at logout. See [Daemon reference](daemon/reference.md#state-directory). | Run `start` again after a logout. |
| Versions of the agent CLIs | A managed image | Not pinned. The base image has a digest. See [Sandbox reference](sandbox/reference.md#image). | Two builds of one file can differ. |
| Secret placeholders | `secrets` | A placeholder works in HTTP headers only. A use that is not HTTP, for example `git` over SSH or a signature, cannot work with a placeholder. A declared host that sends a header back gives the real value to the MicroVM. On a refused secret, la boiste sets block and log explicitly. HTTP/2 is not known. See [Secrets reference](sandbox/secrets.md#limits). | Give each token the fewest rights. |
| TLS interception | Every file | msb decrypts the HTTPS of the sandbox, on port 443 only. TLS on another port is not intercepted and not inspected (verified 2026-12-23, msb 0.8.5). | Use port 443 for HTTPS. |
| Rules that are not domain names | IP, CIDR, UDP, wildcard or private address rules | IP, CIDR and UDP rules worked (seen 2026-12-23, msb 0.8.5, no command recorded). The behavior of wildcard rules is not known. A private address on port 443 worked (2026-12-27, msb 0.8.7). | Prefer domain rules on port 443. |
| A domain that resolves to a private address | `allowPrivateDomains: true` | Each declared name can be a server of the local network, and the owner of its DNS chooses the address. Without the field, the name does not resolve. | Read the domains of a file that you did not write. |
| A `sendTo` host that is a local endpoint (HTTP or HTTPS) | `secrets` | Not possible. msb needs port 443 and the CLI has no option for an upstream CA. | |
| Change of the egress allow list | Every file | msb applies the list only when it creates the main MicroVM. `la-boiste start` creates a new main MicroVM, with no image build (see [Change of the configuration](cli/commands.md#change-of-the-configuration)). Verified by unit tests only, not on a MicroVM. | |
| Output of the control path | Every file | The output of the commands that the Daemon runs in the sandbox is not cleaned (see [Channels](#channels-that-are-not-in-allowoutbound)). | Output that root in the sandbox chooses reaches the Daemon and your terminal. |
| Push to some branches | A token of a forge | La boiste cannot limit a push to some branches. The token limits the repository, not the branch (decision of the maintainer: out of scope). | Add a rule on the forge for `main`: see [Protect the main branch](sandbox/how-to-work-on-a-project.md#protect-the-main-branch). |
| Snapshots | Every file | La boiste has no snapshot command. | |
| A client that pins a certificate | Every file | The TLS interception of msb can break it. | |
| Open build network | A Dockerfile image with no `build.allowOutbound` | With no `build.allowOutbound`, the build reaches the whole public Internet. It is not known if it can reach the Host and the local network. | Set `build.allowOutbound`. |
| Shared layer cache | Every file that builds an image | One layer cache serves all sandboxes. An image with a closed build network can take a step from the cache that another sandbox built with an open network, if this step and all the steps before it are identical. | To run every step again on the build network of the image, use `rebuild --no-cache`. |
| No audit log | Every file | No record of the network requests exists, allowed or denied, except a placeholder sent to a wrong host (see [Violation action](sandbox/secrets.md#limits)). The Daemon log has one line for each signature request, and one line for each `CONNECT` host and each refusal of the registry proxy. | |
| Volumes are Host folders | `volumes` | See [Volumes and Host files](#volumes-and-host-files). | Do not run a tool of the Host in the folder of a volume. |
| One SSH host key for each sandbox | Every file | The key is a file in the state directory on the Host. The Daemon copies it to each new main MicroVM. The SSH server of msb runs on the Host, so the agent cannot read the key. The first connection accepts the key without a check (`accept-new`). See [Daemon reference](daemon/reference.md#state-directory). | |
| OAuth of MCP servers | `toolset.mcp` | Out of the scope of la boiste. See [Secrets reference](sandbox/secrets.md#oauth-of-mcp-servers). | |
| State of msb on the Host | Every file | The CLI writes only in the state directory. msb keeps its own state in `~/.microsandbox`: images, volumes, snapshots and the disks of the builder. | A full clean-up of the Host also needs msb. |
| Two sandboxes on one `disk` volume | A `disk` volume | Not supported. This can corrupt the volume. | |
| The Daemon | Every file | A process of the Host, with the rights of the user. Over the vsock channel, it gets the requests of the sandbox to the registry proxy, the SSH agent filter and the MCP service. Not all of its code is reviewed (see [Status](../README.md#status)). | A defect in the Daemon that the sandbox can use would run with the rights of the user on the Host. |
| Host MCP servers | A server with no `image` | Its tools run on the Host with the rights of the user. The sandbox can call them. See [Host MCP servers](#host-mcp-servers). | A prompt injection can act on the Host through these tools. |
| Two sandboxes at the same time | Two sandboxes that run | Verified for two sandboxes that ran at once with the same volume names (`work`, `claude`) (verified 2026-12-23, msb 0.8.5): the files and the networks were isolated, the host names differed, each had its own Daemon, and a stop of the first left the second running. Not known: the memory pressure of two machines of 2G (the default), the same Boistefile name in two folders, and an agent that tries to reach the other sandbox (the MicroVMs share the Host). See [How to run parallel agents](sandbox/how-to-run-parallel-agents.md#keep-two-projects-apart). | Only what was tested is known. For two clients, the separation against a hostile agent is not known. One agent account signed in in two sandboxes: a token read in one sandbox acts as that account. What the account shows of the other sandbox is not known. |
| Persistence between sessions | Every file | `stop` keeps the sandbox and all its files. A rebuild keeps the volumes: `work`, and the volume of each agent, for example `claude` (sign-in, settings, hooks, MCP configuration). `remove` keeps the volumes too (see [remove](cli/commands.md#remove)). | A hijacked session can leave a hook or a file that acts in the next sessions. For a repository that you do not trust, use one sandbox for it only. After the work, run `la-boiste remove <name>`, then `la-boiste volume rm` for its volumes. |
| Group `@public` | A set with `"@public": true` | The allow list protects nothing against exfiltration: the agent can send data to any public server, with any name. It is the least secure setting of the network. The local network and the Host stay closed. The secret `sendTo` protection stays by design (a placeholder goes only to the `sendTo` hosts): verified with this group on 2026-12-27 (msb 0.8.7). The sign-in of the agent CLI is a file in a volume, not a placeholder: the agent can send it. A deny rule (`false`) still closes a host. See [Groups `@public` and `@private`](sandbox/network-reference.md#profile). | Use it only when you accept this. Give the agent no data that it must not send out. |
| Channels outside `allowOutbound` | Every file | See below. `plan` does not list them. | `allowOutbound` is not the full list of the paths out of the sandbox. `plan` shows this field as `allow_outbound`. |

### Channels that are not in `allowOutbound`

The egress allow list is not the only path between the sandbox and the outside. This table lists the other channels. This page owns this list.

| Channel | Exists when | What it reaches | What it means for you |
|---|---|---|---|
| Registry proxy | The sandbox declares `containerEngine` (`#mise: containerEngine` of `mise.#Sandbox` sets it), or the file declares a registry in `toolset.registries`. The managed image has no container engine unless you add one. | A tunnel to any public host on port 443, for the registry API paths only. Push to the declared repositories only. See [Network reference](sandbox/network-reference.md#registry-proxy). | An attacker can pull from a registry that the attacker controls, and the requests can carry data. |
| MCP service | `toolset.mcp.servers` is not empty | Each MCP server, with no authentication. A server in a MicroVM reaches the hosts of its own allow list. A Host server reaches what the user can reach. | The agent reaches these through the tools of the servers. `plan` shows them under `mcp`, not under `sandbox`. |
| SSH agent filter | The file declares a signing key (`git.sign`) | Signatures of any data with the declared key | No signing key: no filter, and no SSH agent in the sandbox. |
| Builder | A build runs | `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org` on all ports, added to each closed build list. msb pulls `alpine:3.21` on the Host. See [Builder](sandbox/reference.md#builder). | The sandbox does not use this path. The build does. |
| Control path of msb | Always | The Daemon runs commands and writes files in the sandbox. | Commands go in. Their output, which root in the sandbox controls, comes back to the Daemon and to the CLI. |
| SSH client options | Only if you add them: `-A`, `RemoteForward`, or `ForwardAgent yes` in a copied entry | `-A` and `ForwardAgent` give the sandbox the whole SSH agent of the Host, past the SSH agent filter. `RemoteForward` gives the sandbox a port that leads to an address that the Host can reach. See [Files that the CLI writes](cli/host-integration.md#files-that-the-cli-writes). | The `ssh_config` of the state directory forwards nothing. Do not add these options. |
| Builder port on the loopback | A build runs (the CLI stops the builder at its end) | BuildKit of `lb-builder`, with no TLS and no authentication. The code binds the port to `127.0.0.1` with `LoopbackPorts` (from the code, not checked with `lsof`). | A local process of the Host can use the builder. |

The text output of `plan` and the Network line of `check` do not show and do not count these channels. The diagram of `plan --format mermaid` shows the services of the Daemon, with no destination.

## What la boiste does not do

La boiste does not check what the agent writes in the project. It does not read the content of the requests to a declared domain. A declared domain is trusted for everything that the sandbox sends to it.

So the allow list is the main decision of the user. Each rule in the list is a place where the agent can send data. The list is not the only path out: see [Channels that are not in `allowOutbound`](#channels-that-are-not-in-allowoutbound). What a rule with no port opens is in [Rules](sandbox/network-reference.md#rules). A short list is a small risk.

## Hosts of the helpers that any third party can use

This table classifies each host of the helpers of `la-boiste.dev/boiste`. Classes:

- **A**: any third party can keep data on the host, with an account of its own. An attacker in the sandbox can send data to the account of the attacker.
- **B**: only the vendor keeps data on the host, or the host is read only.

A product of the library opens its own hosts in `allowOutbound` when you use its `#use`. A rule that is set to `null` removes one, and a rule that is set to `false` denies it (see [Values of a rule](sandbox/network-reference.md#values-of-a-rule)). A rule that comes from the library is a rule of the allow list like any other. A rule of `allowOutbound` has a host and a port only. It cannot select a path or an account. So a class A host cannot be narrowed by a rule. The filter does not read the requests, so it does not see whose key a request uses.

| Hosts | Helpers | Class | Evidence |
|---|---|---|---|
| `github.com:443`, `api.github.com:443` | `github`, `copilot`, `preset.devops.terraform`, `mise` (base hosts) | A | Git push, gists, issues and releases to any account. |
| `gitlab.com`, `bitbucket.org`, `api.bitbucket.org`, `codeberg.org`, `git.sr.ht`, `dev.azure.com`, `ssh.dev.azure.com` | Forges | A | Git push and the API of the forge, to any account. |
| `registry.npmjs.org:443` | `mise` (npm hosts) | A | `npm publish` with the token of any account. |
| `api.anthropic.com`, `claude.ai`, `platform.claude.com` | `claude` | A | Any account: Files API (`/v1/files`), conversations. |
| `api.openai.com`, `chatgpt.com` | `codex` | A | Any account: Files API (`/v1/files`), conversations. |
| `generativelanguage.googleapis.com`, `cloudcode-pa.googleapis.com` | `gemini` | A | Any account: Files API (`/upload/v1beta/files`), prompts. |
| `*.githubcopilot.com:443` | `copilot` | A | Any account with Copilot. The wildcard is for the hosts of all the plans. What a wildcard matches is not known: see [Network reference](sandbox/network-reference.md#rules). |
| `*.amazonaws.com:443` | `preset.devops.aws` | A | Any AWS account: its buckets, API gateways and load balancers are under this domain. |
| `chat.qwen.ai`, `dashscope.aliyuncs.com` | `qwen` | A | Any account: file upload of DashScope, conversations. |
| `opencode.ai:443` | `opencode` | A | Any key of OpenCode Zen. |
| `auth.openai.com`, `oauth2.googleapis.com` | `codex`, `gemini` | B | Sign-in and tokens only. |
| `cgr.dev`, `apk.cgr.dev`, `9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com` | `mise` (base hosts) | B | Read only for users: a user pushes to `cgruser.dev`, a different host. The R2 host is the bucket of Chainguard. |
| `release-assets.githubusercontent.com` | `mise` (base hosts), `preset.devops.terraform` | B | Downloads only. Uploads go to `uploads.github.com`, which is not in a list. |
| `mise-versions.jdx.dev`, `nodejs.org`, `tuf-repo-cdn.sigstore.dev` | `mise` (tools hosts) | B | Vendor downloads. |
| `pypi.org`, `files.pythonhosted.org` | `lang.python`, `lang.python.uv`, `lang.python.poetry` (run time) | B (not tested) | Package index and files. The upload of a package uses `upload.pypi.org`, which is not in a list. |
| `proxy.golang.org`, `sum.golang.org` | `lang.go` (run time) | B (not tested) | Read only proxy and checksum database. |
| `index.crates.io`, `static.crates.io` | `lang.rust` (run time) | B (not tested) | Package index and files. A publish uses the API of `crates.io`, which is not in a list. |
| `repo.maven.apache.org` | `lang.java.maven`, `lang.java.gradle` (run time) | B (not tested) | Maven Central download host. |
| `registry.yarnpkg.com:443` | `lang.node.yarn` (run time) | A (not tested) | A mirror of the npm registry. Treat it as class A. |
| `api.osv.dev`, `api.npmjs.org` | `lang.node.aube` (run time) | B (not tested) | Vulnerability database and download counts. aube sends the names of the packages. |
| `plugins.gradle.org`, `plugins-artifacts.gradle.org`, `services.gradle.org` | `lang.java.gradle` (run time) | Not known | Plugin portal and wrapper downloads. Whether an account can keep data there was not tested. |
| `repo.yarnpkg.com`, `dl.google.com`, `static.rust-lang.org`, `sh.rustup.rs`, `install.python-poetry.org`, `mise-java.jdx.dev`, `archive.apache.org` | `lang` products (build) | B (not tested) | Vendor downloads for the build of an image. |
| `jsr.io:443`, `pkgs.racket-lang.org:443` | `lang.node.deno`, `lang.racket` (run time) | A (not tested) | Package registries that accept a publish from any account. Treat them as class A. |
| `center2.conan.io`, `download.racket-lang.org` | `lang.cpp.conan`, `lang.racket` (run time) | B (not tested) | Vendor downloads. |
| `raw.githubusercontent.com`, `codeload.github.com` | `lang.nim`, `lang.racket` (run time) | B (not tested) | Downloads only. |
| `deno.land` | `lang.node.deno` (run time) | Not known | URL imports. Whether an account can keep data there was not tested. |
| `ziglang.org`, `dl.deno.land`, `download.swift.org`, `www.swift.org`, `nim-lang.org`, `mirror.racket-lang.org` | `lang` products (build) | B (not tested) | Vendor downloads for the build of an image. |

The builder adds `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org`, on all ports, to each closed build network. It installs BuildKit from these Alpine mirrors when it starts. They are not in the list of the library. The library adds the tools hosts only when mise installs tools.

What the user can do:

- Do not add a class A host to the list of the sandbox if the agent does not need it. For example, keep a forge in the build list only.
- Give the build only the hosts that the image needs. The library `mise` sets a closed list for a managed image, with the hosts that its content needs. Read it with `la-boiste plan`.
- Send the requests through a proxy on the private network that refuses the accounts of other users, for example an npm mirror that refuses `publish` or a model gateway that keeps the key. La boiste does not supply this proxy.
- Read `la-boiste plan` before each approval.

## See also

- [About the network of a sandbox](sandbox/network.md)
- [Secrets reference](sandbox/secrets.md)
- [How to allow a domain](sandbox/how-to-allow-a-domain.md)
- [How to describe the access of a sandbox](sandbox/how-to-describe-the-access-of-a-sandbox.md): what the agent can reach with your file
- [How to sign commits from the sandbox](sandbox/how-to-sign-commits.md)
- [About the technical choices](technical-choices.md)
