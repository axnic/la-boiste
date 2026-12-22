---
titre: About the security model
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# About the security model

This document explains what la boiste protects, against which threat, and where the protection stops. The parts and their communication are in [About the components and how they communicate](architecture.md). The terms are in the [Glossary](glossary.md).

## The threat

An AI coding agent runs commands that nobody reads before they run. The agent can make a mistake. A file, a web page or a dependency can also give it hostile instructions. So la boiste treats the code in the sandbox as untrusted.

La boiste does not try to make the agent safe. It limits what the agent can reach. The agent does its work with all the rights of the sandbox. The damage that it can do stays in the sandbox, and in the access that the user declared.

The assets on the Host are these:

- The files of the user.
- The services that listen on the Host or on the local network.
- The secrets: API tokens, registry credentials and SSH private keys.

## Three boundaries

### The MicroVM

The sandbox runs in a MicroVM with its own kernel. A container shares the kernel of the Host. A MicroVM does not. A process that is root in the sandbox is root in the MicroVM only.

This choice is important because the agent can be root. The agent user is in the group `docker`, and in the sandbox this group gives root access. La boiste accepts this. The agent needs a container engine for real work. The MicroVM is the boundary, not the user rights in the sandbox. The rights are in [Sandbox reference](sandbox/reference.md).

### The network filter outside the sandbox

A filter in the sandbox has no value against a root user. So msb filters the network outside the sandbox. The network is deny by default. The sandbox reaches only the rules in the egress allow list. A rule is a domain or an IP address, with an optional port.

msb checks the name of the domain in the TLS connection and in the HTTP request. Its DNS proxy answers only for the declared names. For this check, msb decrypts the HTTPS traffic of the sandbox. A CA of msb is in the sandbox. This is a cost: msb sees the HTTPS traffic in clear text.

The tests tried the usual ways around a domain filter. These attempts all failed: a direct IP address, a changed resolver, a changed `/etc/hosts`, a forged `Host` header, domain fronting, UDP outside DNS, and QUIC. The list of each test and its result is in [Network reference](sandbox/network-reference.md). The mechanism is in [About the network of a sandbox](sandbox/network.md).

### No route to the Host

The sandbox has no network route to the Host. It has one vsock channel to the Daemon. The Daemon decides which services are at the other end. Each service is an explicit choice. A service on the Host that the Daemon does not relay does not exist for the sandbox.

The tests tried to reach the gateway, the Host name of msb, private addresses and the cloud metadata address. No attempt reached a peer. The sandbox also did not reach the MicroVM of an MCP Toolset.

In the other direction, no port is open outside the Host. But one loopback port exists: msb binds the SSH port of each sandbox on `127.0.0.1` of the Host. Each local process can reach this port. msb accepts only the keys in its file `~/.microsandbox/ssh/authorized_keys`.

## Secrets stay on the Host

A secret that enters the sandbox can leak. So la boiste keeps each credential out of the sandbox, in one of three ways.

| Secret | Where the real value stays | What the sandbox gets |
|---|---|---|
| API token in `secrets` | Host, in msb | A secret placeholder. msb puts the real value in the HTTP headers to the hosts in `sendTo` only. |
| Registry credentials | Host, in the registry proxy | A token of the registry proxy, for this sandbox only. |
| SSH private key | Host SSH agent | Signatures, through the SSH agent filter, for the declared keys only. |

With these ways, an attacker in the sandbox can use a secret while the environment runs. The attacker can ask for a signature, or send a request with the token to the declared host. But the attacker cannot take the secret away. When the environment stops, the access stops.

A test on 2026-12-20 checked the placeholders for a simulated agent in the sandbox. The real value reached the allowed host in `Authorization: Bearer`, in a custom header and in `Authorization: Basic`, where msb replaced the placeholder inside the base64 text. Root found no real value in the MicroVM. An `msb ssh` session held the same placeholder. Another host got no request: msb alone answers HTTP 403 `secret_policy_denied`, and the sandbox gets a connection reset with the network configuration of la boiste. A real agent session is not tested.

The placeholder works in HTTP headers only. A use of the secret that is not HTTP, for example `git` over SSH or a signature, gets the placeholder and fails. The placeholder hides the value. It does not limit the requests: the agent can use the secret at the allowed host.

### Values that enter a MicroVM on purpose

The user can also put a value in a MicroVM. These values are not protected:

- A value in `env` enters the MicroVM. Each process in it can read the value, the agent included. A value in `env` can be a secret or not. The user decides.
- A Host file that a mount gives to a MicroVM is in that MicroVM. With `rw`, the MicroVM can change the file on the Mac.

Give each token the fewest rights that the task needs. The detail of each source is in [Secrets reference](sandbox/secrets.md).

## The configuration file

The configuration file is an input that la boiste does not trust fully. A file from a repository, or from another person, can ask for these actions:

- **Run commands on the Mac.** A `from: command:` value runs on the Mac with the rights of the user. So `plan` shows each command and runs none. `start` asks the user to validate each new or changed command, and no flag validates them all: see [Validation of changes](#validation-of-changes). The CLI records the approved commands in the state directory, never next to the file. The Daemon runs no command that is not in the approved set.
- **Open the local network.** A private IP address or a CIDR block in an allow list opens the local network to a MicroVM. `plan` marks each such rule. A domain that resolves to a private address is not marked.
- **Give a Host file to a MicroVM.** `plan` shows each Host file with its mode.

The Daemon reads a frozen copy of the configuration that `start` saved. A later edit of the file has no effect until the next `start`. `connect` restarts a dead Daemon only while the file equals this copy. So an edit cannot reach the Daemon without a new `start` and its approval.

Read a file that you did not write before you start it. The rules are in [About the design of the CLI](cli/design.md#start-asks-before-it-runs-a-command).

## Validation of changes

**Design decision: there is no `--yes`, no `--trust-commands` and no flag that validates everything.**

Before `start`, `build` or `rebuild` changes anything, the user validates what changes: a new or changed command, an image to build, a change of the plan (images, volumes, network, values). In a terminal, the user answers a question. With no terminal (a script, CI, an AI agent), the command prints the changes and one ID for each thing, and exits with code 3. The user validates with `start --allow-<id> --allow-<id>`.

A flag that validates everything would let a script, or an agent, start the sandbox with changes that nobody read. Here, the script or the agent must name each ID, and each ID comes from a thing that the command showed in the diff. An ID is the first 8 bytes of a SHA-256 of the thing: the same thing has the same ID, and a changed thing has a new one. So an ID validates exactly what was shown.

The limit, stated plainly: the tool derives the ID from the thing and prints it. An ID proves that the thing was named, not that a human read it. Whoever runs the command with the IDs takes the responsibility. The mechanism stops the blanket bypass and the silent change. For example, an agent that edits the Boistefile to open the network and runs `start` gets a diff and an ID that it must be given. It does not stop a hostile process that runs with the rights of the user.

The validation has two steps: the commands first, then the builds, because the ID of a build comes from the hash of the inputs of the image, and an input can be the output of a command. With no terminal, this can take two runs.

The rules, the output and the exit codes are in [CLI commands](cli/commands.md#validation-of-changes).

## The MCP aggregator

The MCP aggregator runs in the Daemon. It parses the output of MCP servers that nobody trusts. The Daemon also holds the registry credentials. A defect in the parser can thus expose the Daemon. The aggregator can later move to a separate process. This is not decided.

The aggregator carries all MCP features, not only tools. It does not judge the content of tool descriptions, results, prompts, resources or log messages. A hostile MCP server can put instructions for the agent in them. During a call, it can also ask the model for text through sampling, or ask the user for data through elicitation.

By default, the aggregator opens one session to each server for each agent session. So a server keeps the state of each agent apart, and an agent cannot read through the server what another agent wrote. This is not true for a server that keeps its state in a file: its processes share that file. La boiste does not isolate the storage of a server. The user configures it. A server with `sessions: "shared"` has one session for all agents, and the agents share its state. These rules are not tested.

The URL of the aggregator has no authentication. Each process in the sandbox can use each feature of each server. For tools, this is accepted, because the agent can be root in the sandbox. Authentication of the URL is an open point. The port of an HTTP MCP server on `127.0.0.1` of the Mac is another open point: each local process can call that server with no authentication.

## The open registry proxy

By default, the registry proxy serves every public registry. This is a product choice, not a defect.

A container engine pulls images from many registries. A closed proxy makes the user declare each registry before each new image. This friction is high, and the risk of a pull is low.

The cost is a second channel out of the sandbox, outside the egress allow list. This channel accepts only the registry API paths. Push goes only to the declared repositories. But an attacker in the sandbox can pull from a public registry that the attacker controls, and the requests can carry data. The rules of the proxy are in [Network reference](sandbox/network-reference.md#registry-proxy).

## Accepted choices and limits

Each limit below is a choice or a known gap. None is a defect that la boiste hides.

- **Root in the sandbox.** The agent can be root through the group `docker`. It can read the token of the registry proxy. The MicroVM is the boundary.
- **TLS interception.** msb decrypts the HTTPS of the sandbox. The effect on a client that pins a certificate is not tested.
- **Secret placeholders.** A tool that URL-encodes the `$` of the default placeholder breaks the substitution. An allowed host that sends the header back gives the real value to the MicroVM.
- **Values in `env` and Host files.** They are readable in their MicroVM.
- **Signatures while the environment runs.** A compromised sandbox can ask the SSH agent filter for signatures with a declared key. It cannot get the private key.
- **Git push over SSH.** A push to a real forge over SSH is not tested. The egress filter is for HTTP and TLS, so it can block SSH to the forge.
- **New host key at each sandbox.** Each new sandbox has a new SSH host key. The detail is in [Daemon reference](daemon/reference.md).
- **OAuth of MCP servers.** This is out of the scope of la boiste. See [Secrets reference](sandbox/secrets.md#oauth-of-mcp-servers).
- **State of msb on the Host.** The CLI writes only in the state directory. msb keeps its own state in `~/.microsandbox`: images, volumes, snapshots and the disk of the builder. A full clean-up of the Host also needs msb.
- **Tests.** The tests ran once, on one Mac, with msb 0.8.5. The results have no statistics. The full list of the items that are not tested is in [Platforms](platforms.md#not-tested).

## What la boiste does not do

La boiste does not check what the agent writes in the project. It does not read the content of the requests to a declared domain. A declared domain is trusted for everything that the sandbox sends to it.

So the allow list is the main decision of the user. Each rule in the list is a place where the agent can send data. A domain with no port opens all ports. A short list is a small risk.

## Hosts of the helpers that any third party can use

This table classifies each host of the helpers of `la-boiste.dev/boiste` (review of 2026-12-22). Classes:

- **A**: any third party can keep data on the host, with an account of its own. An attacker in the sandbox can send data to the account of the attacker.
- **B**: only the vendor keeps data on the host, or the host is read only.
- **C**: the host is in a list, but no test proves that it is necessary.

A rule of `allowOutbound` has a host and a port only. It cannot select a path or an account. So a class A host cannot be narrowed by a rule. The filter does not read the requests, so it does not see whose key a request uses.

| Hosts | Helpers | Class | Evidence |
|---|---|---|---|
| `github.com:443`, `github.com:22`, `api.github.com:443` | `github`, `copilot`, `mise.github` | A | Git push, gists, issues and releases to any account. |
| `gitlab.com`, `bitbucket.org`, `api.bitbucket.org`, `codeberg.org`, `git.sr.ht`, `dev.azure.com`, `ssh.dev.azure.com` | Forges | A | Git push and the API of the forge, to any account. |
| `registry.npmjs.org:443` | `mise.npm` | A | `npm publish` with the token of any account. |
| `storage.googleapis.com:443` | `mise.npm` | A, C | Google Cloud Storage: upload to any bucket (`/upload/storage/v1`). A build of Claude Code 2.1.355 passed without this host: the native binary comes from an npm package. |
| `api.anthropic.com`, `claude.ai`, `platform.claude.com` | `claude` | A | Any account: Files API (`/v1/files`), conversations. |
| `api.openai.com`, `chatgpt.com` | `codex` | A | Any account: Files API (`/v1/files`), conversations. |
| `generativelanguage.googleapis.com`, `cloudcode-pa.googleapis.com` | `gemini` | A | Any account: Files API (`/upload/v1beta/files`), prompts. |
| `*.githubcopilot.com:443` | `copilot` | A | Any account with Copilot. The wildcard matches all the hosts of the plans. |
| `chat.qwen.ai`, `dashscope.aliyuncs.com` | `qwen` | A | Any account: file upload of DashScope, conversations. |
| `opencode.ai:443` | `opencode` | A | Any key of OpenCode Zen. |
| `auth.openai.com`, `oauth2.googleapis.com` | `codex`, `gemini` | B | Sign-in and tokens only. |
| `cgr.dev`, `apk.cgr.dev`, `9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com` | `mise.base` | B | Read only for users: a user pushes to `cgruser.dev`, a different host. The R2 host is the bucket of Chainguard. |
| `raw.githubusercontent.com`, `objects.githubusercontent.com`, `release-assets.githubusercontent.com` | `mise.github` | B | Downloads only. Uploads go to `uploads.github.com`, which is not in a list. |
| `mise.jdx.dev`, `mise-versions.jdx.dev`, `nodejs.org`, `tuf-repo-cdn.sigstore.dev` | `mise.base`, `mise.github` | B, C | Vendor downloads. |
| `cdn.alpinelinux.org`, `dl-cdn.alpinelinux.org` (80, 443) | `mise.base` | B, C | Alpine mirrors. The builder adds these two hosts itself, on all ports. |

A build of a `mise` image with `harness: ["claude"]` and one package passed with six hosts only: `cgr.dev`, `apk.cgr.dev`, the R2 host of Chainguard, `github.com`, `release-assets.githubusercontent.com` and `registry.npmjs.org`. The other hosts of `mise.base`, `mise.github` and `mise.npm` are for tools that mise installs. That build did not need them.

What the user can do:

- Do not add a class A host to the list of the sandbox if the agent does not need it. For example, keep a forge in the build list only.
- Give the build only the hosts that the image needs. Write the list, or use one helper of `boiste.mise`.
- Send the requests through a proxy on the private network that refuses the accounts of other users, for example an npm mirror that refuses `publish` or a model gateway that keeps the key. La boiste does not supply this proxy.
- Read `la-boiste plan` before each approval.

## See also

- [About the network of a sandbox](sandbox/network.md)
- [Secrets reference](sandbox/secrets.md)
- [How to allow a domain](sandbox/how-to-allow-a-domain.md)
- [How to sign commits from the sandbox](sandbox/how-to-sign-commits.md)
- [About the technical choices](technical-choices.md)
