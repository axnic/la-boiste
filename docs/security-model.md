# About the security model

This document explains what la boiste protects, against which threat, and where the protection stops. The parts and their communication are in [About the components and how they communicate](architecture.md). The terms are in the [Glossary](glossary.md).

## The threat

An AI coding agent runs commands that nobody reads before they run. The agent can make a mistake. A file, a web page or a dependency can also give it hostile instructions. So la boiste treats the code in the sandbox as untrusted.

The attacker of this model is the code in the sandbox: a prompt injection, a hostile dependency, an untrusted repository or a hostile MCP server. It is not a person or a process on the Host.

La boiste does not try to make the agent safe. It limits what the agent can reach. The agent does its work with all the rights of the sandbox. The damage that it can do stays in the sandbox, and in the access that the user declared.

The assets on the Host are these:

- The files of the user.
- The services that listen on the Host or on the local network.
- The secrets: API tokens, registry credentials and SSH private keys.

## Out of scope and assumptions

La boiste assumes these facts. It gives no protection when one of them is false.

- **The Host is trusted.** The user account, its processes and its files are trusted. A process of the same user can read the state directory, use the sockets of the Daemon, read the volumes and change the configuration file.
- **msb is trusted.** msb runs the MicroVMs, filters the network, decrypts HTTPS and holds the real values of the secrets. A defect or a compromise of msb is out of scope. Report it to msb.
- **The hypervisor holds.** An escape from the MicroVM through a defect of the hypervisor or of msb is out of scope. See [The MicroVM boundary](#the-microvm-boundary).
- **A local attacker is out of scope.** La boiste does not protect against a person or a malware that already runs on the Host.
- **The allowed hosts are trusted** for what the sandbox sends to them. See [What la boiste does not do](#what-la-boiste-does-not-do).

## Three boundaries

### The MicroVM

The sandbox runs in a MicroVM with its own kernel. A container shares the kernel of the Host. A MicroVM does not. A process that is root in the sandbox is root in the MicroVM only.

This choice is important because the agent can be root. The agent user is in the group `docker`, and in the sandbox this group gives root access. La boiste accepts this. The agent needs a container engine for real work. The MicroVM is the boundary, not the user rights in the sandbox. The rights are in [Sandbox reference](sandbox/reference.md).

#### The MicroVM boundary

msb runs each MicroVM as a process on the Host, with the rights of the user: the Host needs no root access. The MicroVM reaches the Host through virtual devices and channels of msb: virtiofs for the volumes and the Host files, vsock for the channel of the Daemon, the network path of msb, and the SSH stream and the control path of msb. A defect in msb, in the hypervisor or in one of these devices can give code in the sandbox the rights of the user on the Host.

Not verified: la boiste did not audit the code of msb or of the hypervisor, and no test tries an escape. The [security advisories of msb](https://github.com/superradcompany/microsandbox/security) are the source for its defects.

### The network filter outside the sandbox

A filter in the sandbox has no value against a root user. So msb filters the network outside the sandbox. The network is deny by default. The sandbox reaches only the rules in the egress allow list. A rule is a domain or an IP address, with an optional port. Only domain rules are verified. The behavior of IP, CIDR, UDP and SSH rules is not known.

msb checks the name of the domain in the TLS connection and in the HTTP request. Its DNS proxy answers only for the declared names. For this check, msb decrypts the HTTPS traffic of the sandbox. A CA of msb is in the sandbox. This is a cost: msb sees the HTTPS traffic in clear text.

The filter blocks the usual ways around a domain filter: a direct IP address, a changed resolver, a changed `/etc/hosts`, a forged `Host` header, domain fronting, UDP outside DNS, and QUIC. Each path and its result is in [Network reference](sandbox/network-reference.md). The mechanism is in [About the network of a sandbox](sandbox/network.md).

### No route to the Host

The sandbox has no network route to the Host. It has one vsock channel to the Daemon. The Daemon decides which services are at the other end. Each service is an explicit choice. A service on the Host that the Daemon does not relay does not exist for the sandbox.

The sandbox does not reach the gateway, the Host name of msb, private addresses, the cloud metadata address or the MicroVM of an MCP Toolset.

In the other direction, no port is open outside the Host. But one loopback port exists: msb binds the SSH port of each sandbox on `127.0.0.1` of the Host. Each local process can reach this port. msb accepts only the keys in its file `~/.microsandbox/ssh/authorized_keys`.

## Secrets stay on the Host

A secret that enters the sandbox can leak. So la boiste keeps each credential out of the sandbox, in one of three ways.

| Secret | Where the real value stays | What the sandbox gets |
|---|---|---|
| API token in `secrets` | Host, in msb | A secret placeholder. msb puts the real value in the HTTP headers to the hosts in `sendTo` only. |
| Registry credentials | Host, in the registry proxy | A token of the registry proxy, for this sandbox only. |
| SSH private key | Host SSH agent | Signatures of any data, through the SSH agent filter, for the declared keys only. |

With these ways, an attacker in the sandbox can use a secret while the environment runs. The attacker can ask for a signature, or send a request with the token to the declared host. But the attacker cannot take the secret away. When the environment stops, the access stops.

The SSH agent filter signs any data with a declared key. It does not check that the data is a commit. So the key can also authenticate an SSH connection, for example to a forge where the key is registered. Use a key that signs only: do not register it as an access key on a forge. See [How to sign commits from the sandbox](sandbox/how-to-sign-commits.md).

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

A file that the agent wrote can run code on the Host when a tool of the Host opens it. Examples: `.git/hooks` and `.git/config` for `git`, `.envrc` for direnv, `.vscode/tasks.json` for an editor, a task or a configuration of mise. Do not run `git`, an editor or another tool of the Host in the folder of a volume. Get the work out through a forge, and read it before you run it. See [How to work on one of your projects](sandbox/how-to-work-on-a-project.md).

## The configuration file

The configuration file is an input that la boiste does not trust fully. A file from a repository, or from another person, can ask for these actions:

- **Run commands on the Host.** A `from: command:` value runs on the Host with the rights of the user. So `plan` shows each command and runs none. `start` asks the user to validate each new or changed command, and no flag validates them all: see [Validation of changes](#validation-of-changes). The CLI records the approved commands in the state directory, never next to the file. The Daemon runs no command that is not in the approved set.
- **Open the local network.** A private IP address or a CIDR block in an allow list opens the local network to a MicroVM. `plan` marks each such rule. A domain that resolves to a private address is not marked.
- **Give a Host file to a MicroVM.** `plan` shows each Host file with its mode.

The Daemon reads a frozen copy of the configuration that `start` saved. A later edit of the file has no effect until the next `start`. A dead Daemon restarts from an SSH connection only while the file equals this copy (see [Daemon reference](daemon/reference.md#process)). So an edit cannot reach the Daemon without a new `start` and its approval.

Read a file that you did not write before you start it. The rules are in [About the design of the CLI](cli/design.md#start-asks-before-it-runs-a-command).

## Validation of changes

**Design decision: there is no `--yes`, no `--trust-commands` and no flag that validates everything.**

Before `start`, `build` or `rebuild` changes anything, the user validates what changes: a new or changed command, an image to build, a change of the plan (images, volumes, network, values). In a terminal, the user answers a question. With no terminal (a script, CI, an AI agent), the command prints the changes and one ID for each thing, and exits with code 3. The user validates with `start --allow-<id> --allow-<id>`.

A flag that validates everything would let a script, or an agent, start the sandbox with changes that nobody read. Here, the script or the agent must name each ID, and each ID comes from a thing that the command showed in the diff. An ID is the first 8 bytes of a SHA-256 of the thing: the same thing has the same ID, and a changed thing has a new one. So an ID validates exactly what was shown.

The limit, stated plainly: the tool derives the ID from the thing and prints it. An ID proves that the thing was named, not that a human read it. Whoever runs the command with the IDs takes the responsibility. The mechanism stops the blanket bypass and the silent change. For example, an agent that edits the Boistefile to open the network and runs `start` gets a diff and an ID that it must be given. It does not stop a hostile process that runs with the rights of the user.

The validation has two steps: the commands first, then the builds, because the ID of a build comes from the hash of the inputs of the image, and an input can be the output of a command. With no terminal, this can take two runs.

The rules, the output and the exit codes are in [CLI commands](cli/commands.md#validation-of-changes).

## The MCP aggregator

The MCP aggregator runs in the Daemon. It parses the output of MCP servers that nobody trusts. The Daemon also holds the registry credentials. A defect in the parser can thus expose the Daemon and these credentials. This is a known limit. A move of the aggregator to a separate process is not decided.

The aggregator carries all MCP features, not only tools. It does not judge the content of tool descriptions, results, prompts, resources or log messages. A hostile MCP server can put instructions for the agent in them. During a call, it can also ask the model for text through sampling, or ask the user for data through elicitation.

By default, the aggregator opens one session to each server for each agent session. So a server keeps the state of each agent apart, and an agent cannot read through the server what another agent wrote. This is not true for a server that keeps its state in a file: its processes share that file. La boiste does not isolate the storage of a server. The user configures it. A server with `sessions: "shared"` has one session for all agents, and the agents share its state.

The URL of the aggregator has no authentication. Each process in the sandbox can use each feature of each server. For tools, this is accepted, because the agent can be root in the sandbox. Authentication of the URL is an open point. The port of an HTTP MCP server on `127.0.0.1` of the Host is another open point: each local process can call that server with no authentication.

## The open registry proxy

By default, the registry proxy serves every public registry. This is a product choice, not a defect.

A container engine pulls images from many registries. A closed proxy makes the user declare each registry before each new image. This friction is high, and the risk of a pull is low.

The cost is a second channel out of the sandbox, outside the egress allow list. This channel accepts only the registry API paths. Push goes only to the declared repositories, but each process that can use the container engine can push to them. But an attacker in the sandbox can pull from a public registry that the attacker controls, and the requests can carry data. The rules of the proxy are in [Network reference](sandbox/network-reference.md#registry-proxy).

## Accepted choices and limits

Each limit below is a choice or a known gap. None is a defect that la boiste hides.

- **Root in the sandbox.** The agent can be root through the group `docker`. It can read the token of the registry proxy. The MicroVM is the boundary.
- **TLS interception.** msb decrypts the HTTPS of the sandbox. A client that pins a certificate can fail.
- **Secret placeholders.** An allowed host that sends the header back gives the real value to the MicroVM. On a refused secret, la boiste keeps the default of msb, which is not guaranteed. HTTP/2 is not known. See [Secrets reference](sandbox/secrets.md#limits).
- **Sign-in of an agent CLI.** The token is in the volume of the agent, readable by the agent.
- **Values in `env` and Host files.** They are readable in their MicroVM.
- **Signatures while the environment runs.** A compromised sandbox can ask the SSH agent filter to sign any data with a declared key, also to authenticate an SSH connection. It cannot get the private key.
- **Git over SSH.** Not verified. The egress filter is for HTTP and TLS, so it can block SSH to the forge.
- **Open build network.** With no `build.allowOutbound`, the build reaches the whole public Internet. It is not known if it can reach the Host and the local network. Set the list.
- **No audit log.** No record of the network requests exists, allowed or denied. The Daemon log has one line for each signature request.
- **Volumes are Host folders.** See [Volumes and Host files](#volumes-and-host-files).
- **MCP aggregator in the Daemon.** See [The MCP aggregator](#the-mcp-aggregator).
- **New host key at each sandbox.** Each new sandbox has a new SSH host key. The detail is in [Daemon reference](daemon/reference.md).
- **OAuth of MCP servers.** This is out of the scope of la boiste. See [Secrets reference](sandbox/secrets.md#oauth-of-mcp-servers).
- **State of msb on the Host.** The CLI writes only in the state directory. msb keeps its own state in `~/.microsandbox`: images, volumes, snapshots and the disk of the builder. A full clean-up of the Host also needs msb.
- **Other limits.** See [Known limits](#known-limits).

## Known limits

This is the full list of the known limits. Other pages give only the limits of their topic. The verification status of each item is in [Verification status](verification.md).

| Item | Limit |
|---|---|
| Git over SSH | Not verified. The egress filter works on HTTP and TLS. It can block SSH to a forge. |
| Agent sign-in | Not verified. The Claude domains come from the documentation of Claude Code. The sign-in token is in the volume of the agent: see [Secrets reference](sandbox/secrets.md#sign-in-of-an-agent-cli). |
| Linux state directory | `XDG_RUNTIME_DIR` is often a `tmpfs` that the system clears at logout. See [Daemon reference](daemon/reference.md#state-directory). |
| Versions of the agent CLIs and of the base image | Not pinned. See [Sandbox reference](sandbox/reference.md#image). |
| Secret placeholders | A placeholder works in HTTP headers only. A use that is not HTTP, for example `git` over SSH or a signature, cannot work with a placeholder. |
| TLS interception | On port 443 only. The behavior of a domain rule with another TLS port is not known. |
| Rules that are not domain names | The behavior of wildcard, CIDR, private address, UDP and SSH rules is not known. |
| A domain that resolves to a private address | The behavior is not known. `plan` cannot mark it. |
| A `sendTo` host that is a local HTTPS endpoint | Not possible. msb needs port 443 and the CLI has no option for an upstream CA. |
| Change of the egress allow list | msb applies the list only when it creates the sandbox. `la-boiste start` creates a new sandbox, with no image build (see [Change of the configuration](cli/commands.md#change-of-the-configuration)). Verified by unit tests only, not on a MicroVM. |
| Snapshots | La boiste has no snapshot command. |
| A client that pins a certificate | The TLS interception of msb can break it. |
| Two sandboxes on one `disk` volume | Not supported. This can corrupt the volume. |

## What la boiste does not do

La boiste does not check what the agent writes in the project. It does not read the content of the requests to a declared domain. A declared domain is trusted for everything that the sandbox sends to it.

So the allow list is the main decision of the user. Each rule in the list is a place where the agent can send data. A domain with no port opens all ports. A short list is a small risk.

## Hosts of the helpers that any third party can use

This table classifies each host of the helpers of `la-boiste.dev/boiste`. Classes:

- **A**: any third party can keep data on the host, with an account of its own. An attacker in the sandbox can send data to the account of the attacker.
- **B**: only the vendor keeps data on the host, or the host is read only.

A rule of `allowOutbound` has a host and a port only. It cannot select a path or an account. So a class A host cannot be narrowed by a rule. The filter does not read the requests, so it does not see whose key a request uses.

| Hosts | Helpers | Class | Evidence |
|---|---|---|---|
| `github.com:443`, `github.com:22`, `api.github.com:443` | `github`, `copilot`, `mise.base` | A | Git push, gists, issues and releases to any account. |
| `gitlab.com`, `bitbucket.org`, `api.bitbucket.org`, `codeberg.org`, `git.sr.ht`, `dev.azure.com`, `ssh.dev.azure.com` | Forges | A | Git push and the API of the forge, to any account. |
| `registry.npmjs.org:443` | `mise.npm` | A | `npm publish` with the token of any account. |
| `api.anthropic.com`, `claude.ai`, `platform.claude.com` | `claude` | A | Any account: Files API (`/v1/files`), conversations. |
| `api.openai.com`, `chatgpt.com` | `codex` | A | Any account: Files API (`/v1/files`), conversations. |
| `generativelanguage.googleapis.com`, `cloudcode-pa.googleapis.com` | `gemini` | A | Any account: Files API (`/upload/v1beta/files`), prompts. |
| `*.githubcopilot.com:443` | `copilot` | A | Any account with Copilot. The wildcard is for the hosts of all the plans. What a wildcard matches is not verified: see [Network reference](sandbox/network-reference.md#rules). |
| `chat.qwen.ai`, `dashscope.aliyuncs.com` | `qwen` | A | Any account: file upload of DashScope, conversations. |
| `opencode.ai:443` | `opencode` | A | Any key of OpenCode Zen. |
| `auth.openai.com`, `oauth2.googleapis.com` | `codex`, `gemini` | B | Sign-in and tokens only. |
| `cgr.dev`, `apk.cgr.dev`, `9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com` | `mise.base` | B | Read only for users: a user pushes to `cgruser.dev`, a different host. The R2 host is the bucket of Chainguard. |
| `release-assets.githubusercontent.com` | `mise.base` | B | Downloads only. Uploads go to `uploads.github.com`, which is not in a list. |
| `mise-versions.jdx.dev`, `nodejs.org`, `tuf-repo-cdn.sigstore.dev` | `mise.tools` | B | Vendor downloads. |

The builder adds `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org`, on all ports, to each closed build network. It installs BuildKit from these Alpine mirrors when it starts. They are not in a helper. A harness-only image needs `mise.base` and `mise.npm`. `mise.tools` is necessary only when mise installs tools.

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
