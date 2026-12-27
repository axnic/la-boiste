# Agent guide: configure a sandbox

For an AI agent. Read it once. Terms: [Glossary](glossary.md).

## Protocol

1. Run `la-boiste doctor`. It checks the Host only. Show the user each `✗` and `!` with its `Fix:` line. Install and change nothing yourself.
2. Run the [interview](#interview): one message with what you understood, the open questions only, and a pre-filled proposal. `ok` accepts it.
3. Write `Boistefile.cue` in the folder that the user names. Do not run `la-boiste init`: it reads the git identity of the Host (hard rule 3). Start from a [preset](#presets). Use [infer](#infer) and [emit](#emit). Spell names as in the [catalog](#catalog-fields).
4. Run `la-boiste check` in that folder. Fix each `✗`. Report each `!`.
5. Run `la-boiste plan`. Show it in the chat as in the [output contract](#output), before you say that the work is done.
6. Give the user the `start` line. The user runs it in a separate terminal.
7. Tell the user the [steps after `start`](#after-start).

Do steps 4 and 5 each time `Boistefile.cue` changes: a new file, or a change of an existing environment. The user builds the sandbox with you, and sees each change before it applies:

1. A request such as "do it for me" asks for the change. It does not validate the plan. Say that the user validated only when the user said yes after the plan.
2. For an existing environment, show first the lines that were added or changed since the last plan that you showed. Name each choice that the user did not make (a plugin, an MCP server, a host). List them as questions or as "assumed", in the same message as the plan, not after the work. With many choices, propose a list and let the user remove items.

## After start

The sandbox is empty after `start`. Tell the user these steps, in this order. Each page owns its facts:

1. Enter the sandbox: `la-boiste ssh`.
2. Sign in to the agent CLI: [Sign-in of an agent CLI](sandbox/secrets.md#sign-in-of-an-agent-cli).
3. Get the code: [clone a public repository](sandbox/how-to-work-on-a-project.md#clone-a-public-repository), [clone a private repository with a token](sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push), or [with no forge](cli/commands.md#files-and-code-in-and-out-with-no-forge).
4. With an MCP server, declare each server in each agent CLI: [Connect the agent](../examples/mcp-servers/README.md#connect-the-agent).

With an ADE or IDE (VS Code Remote-SSH, Orca, JetBrains Gateway, Zed), do this before the first `start` and before each `rebuild`. Read the documentation of that tool: how it keeps the connection to an SSH machine (record of the host key, SSH config file, remote id, reconnection after the machine changes). Tell the user in one or two lines what survives a rebuild and what the user must redo. If the documentation says nothing, say "not known" and give the steps of [After a rebuild](sandbox/how-to-connect-an-ade.md#after-a-rebuild). Do not guess.

Hard rules:

1. Never run `rebuild`, `remove`, `volume rm`, `volume prune`, `image prune`, `system prune`. Run `start` only as [Output](#output) says. Never pass an `--allow-<id>` that the user did not validate. Run no `start`, and no command that reads a credential (`gh auth token`, `fnox get`), before the user said yes to the plan. `doctor`, `check` and `plan` run no command of the configuration and read no secret: they need no approval ([check](cli/commands.md#check), [plan](cli/commands.md#plan)).
2. Never print or ask for a secret value. Use `secrets` with a source. Ask for a variable name or a file path. If the user pastes a token, tell them to revoke it.
3. Read nothing on the Host to guess habits: no `~/.gitconfig`, mise file, `~/.claude`, shell history. You may use what your own context or memory holds: say so and ask to confirm.
4. Write only in the folder that the user names (and `plan.html`, see [Output](#output)). Open the fewest hosts.
5. List each default that you used.

No shell on the Host: give the file; the user runs `doctor` and `check` and pastes the output. CLI missing: [Install](../README.md#install), or [How to install](cli/how-to-install.md) for Linux.

## Interview

One message, in the language of the user, in this order:

1. One line of what you understood ("Understood: Claude Code, GitHub, HTTPS, Python and uv.").
2. The open questions, usually 0 to 3. A topic with a default goes in the proposal, not in the questions: the user changes it by answering the proposal. Ask only when there is no default (name and email, a token file path, a version to pick) or when the request hints at another value.
3. The proposal with each default filled in, so that the user can answer `ok` or change one item.

`ok` or "defaults": ask nothing more, except the name and email (below), in the same message as the proposal.

Ask the name and email only when the file needs a commit identity or signing. Never guess. No answer: write `Your Name` and `you@example.com`, and tell the user to replace them before `start`.

| # | Topic | Default | Maps to |
|---|---|---|---|
| 1 | Agent CLI: Claude Code, Codex, Gemini, Copilot, Qwen, OpenCode, goose | Claude Code | `(agentic.<name> & {#state: v}).#use` (opens its hosts), one volume each |
| 2 | Forge (GitHub, GitLab, Codeberg, Bitbucket, Azure DevOps, SourceHut, own host, none), HTTPS or SSH, signed commits | GitHub, HTTPS, no signature | `scm.<forge>.#use`, `secrets`, `#mise.git`, `knownHosts` |
| 3 | Languages, tools (exact version or `latest`), system packages, shell | none, `zsh` | `#mise.tools`, `#mise.packages`, `#mise.shell` |
| 4 | Other hosts (database, registry, API). Tokens: variable name or file path, never the value. | nothing | `allowOutbound`, `secrets` |
| 5 | What to keep | sign-in volume of the agent CLI, one `work` volume | `volumes`, `mounts` |
| 6 | Size | 2 CPUs, 2G. Compiler, build tool, container engine: 4 CPUs, 8G ([Budget of the Host](sandbox/reference.md#budget-of-the-host)). | `sandbox.resources` |

Put the name (default: short project name) and the folder (default: `~/<name>`) in the proposal.

## Guided mode

Use it to build the file with the user, step by step, instead of one proposal. Start it when the user asks for it, or when the user has an agent configuration (plugins, MCP servers, rules) to carry over. The [interview](#interview) still gives the first message and the defaults. The rules to [show the plan and to name each choice](#protocol) apply at each step.

1. Start from what your own context holds: the plugins, MCP servers and rules of the agent configuration. Say that you took them from your own context (hard rule 3: read no Host file). Give them as a proposal, and ask the user to keep, drop or change each item.
2. Build one theme at a time, in this order:
   1. Image and tools.
   2. Network and hosts.
   3. Secrets.
   4. Agent configuration: plugins, MCP servers, rules.
   5. Volumes and resources.
3. At each step, in one message: show the few lines that change, say in one sentence what the step opens or protects, run `check` and `plan`, show the delta of the plan, and ask one question: keep, change, or next.
4. "Skip" or "go fast": group the remaining steps in one message.
5. At the end: show the full plan once, offer the graphical plan, and give the `start` line ([Output](#output)). The user runs `start` in a separate terminal.

Example of one step, in the language of the user:

```text
Step 2 of 5: network and hosts.
I added the hosts of Claude Code and of GitHub (HTTPS):
    scm.github.#use
    (agentic.claude & {#state: volumes.claude}).#use
This opens N hosts (list them). Each one accepts data from the sandbox. Nothing else is open.
check: OK. Plan delta: +N allow_outbound, strict mode stays on.
Keep, change, or next?
```

## Infer

| The user says | Add without asking | Tell the user |
|---|---|---|
| GitLab, Codeberg, Bitbucket, SourceHut, Azure DevOps | `scm.<forge>.#use` for HTTPS only, `(scm.<forge> & {#ssh: true}).#use` for SSH | `#ssh: true` adds port 22 and turns strict mode off. HTTPS-only keeps it on. |
| GitHub, HTTPS | `scm.github.#use`, `git` name and email in `#mise` | |
| Token, any forge | HTTPS: token in `secrets` with `sendTo` the forge host (it is in `allowOutbound` already). SSH: no token secret: the placeholder works in HTTP headers only, so the key pushes. | HTTPS: the user makes the token: [Make a token](sandbox/how-to-work-on-a-project.md#make-a-token-for-one-repository). `check` fails until the file exists. |
| SSH, signing | `(scm.<forge> & {#ssh: true}).#use` (adds the host key), `#mise.packages: {"openssh-keygen": true}`, `#mise.git.sign` | Key for signatures only. Strict mode is off. Push over SSH is verified for GitHub only. |
| Python, uv | `lang.python.uv.#use`: it adds the tools, the build hosts and the run hosts `pypi.org` and `files.pythonhosted.org`. `uv` with no `--python` needs more hosts at run time: add `env: UV_PYTHON_DOWNLOADS: "never"`, or see [Languages](boiste-library.md#languages) | Ask: pin `uv` and `python` to an exact version, or accept `latest`? |
| Own forge host (`git.corp.example`) | No helper. Write the rules by hand: `(boiste.#OnPort & {#port: 443, #hosts: ["git.corp.example"]}).out` for HTTPS (strict stays on). SSH: `(boiste.#OnPorts & {#ports: [22, 443], #hosts: ["git.corp.example"]}).out` and `knownHosts: {"git.corp.example": "auto"}` | Port 22 turns strict mode off, with no field to set: keep the name, do not write its IP address. Both checked with `check`. Token: `sendTo: {"git.corp.example": true}`. A forge on the local network cannot receive a `sendTo` secret ([Known limits](security-model.md#known-limits)). |
| A language that `lang` does not have | Look for a package of the image first, then for a tool of mise. `#mise: {packages: {"erlang-28": true}, tools: {elixir: "1.18"}, buildOutbound: {"builds.hex.pm:443": true}}`, the hosts of its package registry in `allowOutbound`, and `env: HEX_CACERTS_PATH: "/etc/ssl/certs/ca-certificates.crt"` for a package manager with its own list of CAs | Each host, and why. La boiste does not test it. Then look for an issue in `axnic/la-boiste`, and propose one if there is none: it is public, so open it only after a yes |
| A database on port N | rule `host:N` | Use the name when there is one. Strict mode goes off by itself, and `check` warns: this is expected. An IP rule is for a server with no name, or for a user who wants strict mode on: it breaks when the address changes. A private IP opens the local network, and `check` warns. |
| Docker, containers | `#mise.containerEngine`, `disk` volume | [Sandbox reference](sandbox/reference.md#engine-storage) |
| No forge | no forge host, and `#mise: git: {name, email}` for the commits of the sandbox | [Files and code in and out with no forge](cli/commands.md#files-and-code-in-and-out-with-no-forge) |

## Emit

| The user says | Emit |
|---|---|
| An agent CLI | see [helpers](#catalog-helpers). Several agents: one `#use` and one volume each, unified with `&`. |
| OpenCode, goose | `(agentic.opencode & {#state: volumes.a, #config: volumes.b}).#use`. goose opens no host: add its provider hosts. |
| Auggie | `agentic.auggie`: no host is opened, add the hosts that you use |
| An API key, a token | `secrets: NAME: {from: file: "~/f", sendTo: {"host": true}}` |
| An MCP server | `toolset.mcp.servers.<name>`: see [mcp-servers](../examples/mcp-servers/Boistefile.cue) |
| A private registry | `toolset.registries: "ghcr.io": {username: "me", password: from: file: "~/f", push: {"me/app": true}}`. The credential stays on the Host. |
| A web page of the sandbox | `la-boiste ssh -L <port>:localhost:<port>` |

## Catalog fields

[`schema.cue`](../internal/config/schema.cue) is the source. Start the file with `package lb`, then import one package for each family of helpers that the file uses: `la-boiste.dev/boiste` (`#OnPort`, `#OnPorts`), `la-boiste.dev/boiste/mise` (`mise.#Sandbox`: the managed image), `la-boiste.dev/boiste/mise/agentic` (agent CLIs), `la-boiste.dev/boiste/mise/scm` (Git forges) and `la-boiste.dev/boiste/mise/lang` (programming languages). An import that no field uses makes `check` fail, so import only what the file names. Lists of rules are sets: write `{"a.org:443": true}` and join with `&`. See [Sets](configuration.md#sets).

| Field | Type | Default | Use when | Trap |
|---|---|---|---|---|
| `name` | `[a-z0-9-]` | required | always | identifies the environment |
| `volumes.<n>` | `{kind: "dir"}` or `{kind: "disk", size: "4G"}` | none | files must survive a rebuild | `dir` as container storage fails: use `disk` |
| `sandbox.image.from` | `dockerfile: {path\|inline}`, or string. For a managed image, write `sandbox: mise.#Sandbox & ...`: it sets `dockerfile.inline`. | required | always | string must be a real image reference |
| `#mise.harness` | `{claude: {npm: ["@anthropic-ai/claude-code"], cmds: []}}` | none | agent CLI without `#use` | `npm` and `cmds` are both required: npm packages, then shell commands run after npm (`cmds: []` for none) |
| `#mise.tools` | `{node: "22"}` | none | language or tool | `"22"`, `"latest"` do not pin; only an exact version pins |
| `#mise.packages`, `#mise.shell` | Wolfi names; `"zsh"\|"bash"\|"fish"` | none; `"zsh"` | package; shell | |
| `#mise.aliases` | name: command | none | aliases | error with `dotfiles` |
| `#mise.dotfiles` | `{repository: "https://…", ref}` | `ref: "main"` | the user has a mise configuration repository ([`dotfiles` row](sandbox/reference.md#image)) | use `https://`; error with `tools`, `aliases` |
| `#mise.prompt` | bool | `true` | the user wants the prompt of the shell that the dotfiles or the image give ([Prompt](sandbox/reference.md#prompt)) | |
| `#mise.motd` | bool | `true` | the user does not want the update message in a new terminal ([Login message](sandbox/reference.md#login-message)) | no message does not mean up to date: the check opens no host |
| `#mise.containerEngine` | `"docker"` or `"podman"` | none | containers | one engine; podman rootless |
| `#mise.git` | `{name, email, sign?}` | none | commit identity or signing | `sign`: public key string or `from: file: "~/.ssh/k.pub"` |
| `#mise.knownHosts` (or `sandbox.knownHosts`) | `{"host": "auto"\|key}` | none | Git over SSH | `start` resolves a missing `"auto"` after approval and records it in `Boistefile.lock`; `check` warns until then. Optional: the user runs `la-boiste lock` first |
| `sandbox.image.build.allowOutbound` | rules | managed image: closed, set by the library. Own Dockerfile: open Internet | own Dockerfile | for a managed image, add hosts in `#mise.buildOutbound`; the final list is `sandbox.image.build.allowOutbound`. Unset with your own Dockerfile means the build reaches everything. For a dev container on a Debian or `node` image, see [custom-dockerfile](../examples/custom-dockerfile/README.md#from-a-debian-or-node-image) |
| `…build.resources`, `…build.secrets` | caps; source `env` only | 2 CPUs, 4G, disk 32G (the build cache) | big build | change recreates the builder |
| `sandbox.mounts` | path: volume or `{kind: "file", path, mode: "ro"\|"rw"}` | none | volume or Host file | folder of the Host is refused |
| `sandbox.allowOutbound` | `host[:port][/udp]`, IPv4, CIDR, `*.domain`; `false` denies a rule, `null` removes one; `"@public": true` opens every public address | the hosts that the products open | other hosts | each host accepts data |
| `sandbox.secrets` | `NAME: {from: <source>, sendTo: {"host": true}}` | none | token for a host | `sendTo` host must be in `allowOutbound` (any port; `check` warns with no 443 rule); placeholder works in HTTP headers only |
| `sandbox.env` | value or `from: <source>` | none | plain variable | not the same name as a secret; the agent reads it |
| `sandbox.resources` | `{cpus, memory, disk?}` | 2 CPUs, `"2G"` | size | cpus 1 to 8 |
| `sandbox.strict` | bool | unset | the file has only HTTPS or IP rules, and a later rule must not turn strict mode off (untrusted code, client work) | a domain rule on another port then does not work, and `check` still exits with 0 |
| `sandbox.allowPrivateDomains` | bool | `false` | a declared name has a private address (local network, VPN) | without it, the name does not resolve. Prefer it to an IP rule, which opens every name behind the address: [Choose a rule](sandbox/network-reference.md#choose-a-rule) |
| `sandbox.files`, `sandbox.sshAgent`, `sandbox.provision`, `sandbox.containerEngine` | see [Sandbox fields written at each start](sandbox/reference.md#sandbox-fields-written-at-each-start) | none | `mise.#Sandbox` sets them | do not write them for an entry that the library writes already, for example `/etc/gitconfig` |
| `allowOutbound` (root) | rules | none | host for sandbox and every MCP server | lists add up |
| `toolset.mcp.servers.<n>` | `transport: "stdio"\|"streamable-http"` (default `"stdio"`; HTTP needs `port`, `path` default `/mcp`, no shared port). With `image` (MicroVM): `command`, `env`, `secrets`, `mounts`, `allowOutbound`, `resources`. With no `image` (Host, unfiltered, rights of the user): `command` (required) and `env` only | 1 CPU, 512M (with `image`) | MCP server or Host | see [mcp-servers](../examples/mcp-servers/Boistefile.cue) |

Value source: `{env: "NAME"}`, `{file: "~/p"}` or `{command: "..."}`. A file path starts with `~/`, `/` or `./` (`./` is the Boistefile folder). A `command` runs on the Host: the user approves it at `start`. Prefer `file` or `env`. [Value sources](cli/host-integration.md#value-sources).

## Catalog helpers

Write `sandbox: mise.#Sandbox & P1.#use & P2.#use & {...}`: no `.out`, no hidden field. Parameters go on the product, then `.#use` selects the result. Each `#use` opens the hosts of its product (port 443 only) and adds to `#mise`. Remove a host with `"host:443": null` in `allowOutbound` (`false` denies it). Join sets with `&` (see [Sets](configuration.md#sets)). The prefix of a helper is its package: `agentic.` for agent CLIs, `scm.` for forges, `lang.` for programming languages, `mise.` for the managed image, `boiste.` for the rest. Each prefix needs its import.

| Helper (paste as written) | Use when | Trap |
|---|---|---|
| `(agentic.claude & {#state: volumes.claude}).#use` | agent CLI. Also `codex`, `gemini`, `copilot`, `qwen`. | one volume per harness. Image not managed: no `mise.#Sandbox`, or `#install: false` in the parameters. |
| `(agentic.opencode & {#state: volumes.a, #config: volumes.b}).#use` | OpenCode. Same for `goose`. | needs two volumes. `goose` opens no host. |
| `scm.github.#use` | forge, HTTPS. Also `gitlab`, `bitbucket`, `codeberg`, `azuredevops`, `sourcehut`. | opens `host:443` only. It satisfies `sendTo`. |
| `(scm.github & {#ssh: true}).#use` | Git over SSH. Also the forges above. | adds `host:22` and the host key: strict mode off. `azuredevops` has no host key. |
| `(lang.node & {#version: "22"}).#use` | Language and tools with mise. Also `lang.node.pnpm`, `.yarn`, `.bun`, `lang.python` (`.uv`, `.poetry`), `lang.go`, `lang.rust`, `lang.java` (`.maven`, `.gradle`). Use it only for what the user asks. It adds `libatomic`. With `#mise.tools: node` of your own, write `packages: {libatomic: true}`. | `dotfiles`: add `#install: false`. It opens the registry hosts and adds the build hosts. `#registries: name: {url: "...", host: "...", default: true}` for a registry of the user (several entries are possible, `scope: "@x"` for a scoped one in npm, Yarn and Bun): the public registry then stays closed. `token: env: "NAME"` in an entry authenticates npm, pnpm, Yarn, Bun and cargo with the token kept on the Host: pip, uv, Go, Poetry, Maven and Gradle get an error. Hosts were tested on a closed network: see [Languages](boiste-library.md#languages). |
| `(boiste.#OnPort & {#port: 443, #hosts: ["a.org"]}).out` | other hosts, strict mode on | |
| `(boiste.#OnPorts & {#ports: [22, 443], #hosts: ["a.org"]}).out` | several ports on same hosts | |
| `mise.#Sandbox & {#mise: {tools: {node: "22"}}}` | the managed image | the library sets the closed build list. Other tool sources: `#mise.buildOutbound: {"host:443": true}`. Node.js: `packages: {libatomic: true}` |

Full reference: [boiste library](boiste-library.md).

## Presets

Each file passes `la-boiste check`. Change `name`, `git` and paths.

### Preset 1: Claude Code, GitHub over HTTPS

Needs `~/.config/la-boiste/github-token`. After `start`, the user runs one command so that `git` sends the token ([step 4](sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push)). Run it again after each `start` that rebuilds or recreates the sandbox. Result: `Result: 7 passed, 1 skipped. claude-github is ready: la-boiste start`.

```cue
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "claude-github"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use &
{
	#mise: git: {name: "Your Name", email: "you@example.com"}
	mounts: "/home/agent/work": volumes.work
	secrets: GH_TOKEN: {from: file: "~/.config/la-boiste/github-token", sendTo: {"github.com": true}}
}
```

### Preset 2: Codex, GitLab over SSH, signed commits

Needs `~/.ssh/id_ed25519_signing.pub` (signatures only). The private key stays in the SSH agent of the Host. Result: `Result: 6 passed, 2 warnings. codex-gitlab can start.` [How to sign commits](sandbox/how-to-sign-commits.md).

```cue
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "codex-gitlab"

volumes: {
	work:  {kind: "dir"}
	codex: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.codex & {#state: volumes.codex}).#use &
	(scm.gitlab & {#ssh: true}).#use & // SSH: port 22 and the host key
{
	#mise: {
		packages: {"openssh-keygen": true}
		git: {
			name:  "Your Name"
			email: "you@example.com"
			sign: from: file: "~/.ssh/id_ed25519_signing.pub"
		}
	}
	mounts: "/home/agent/work": volumes.work
}
```

### Preset 3: Python with uv, PostgreSQL over TCP

Result: `Result: 6 passed, 1 warning, 1 skipped. python-db can start.` Warning: strict mode is off (`db.example.com:5432`).

Not known: a closed build with `python` ([mise](boiste-library.md#the-products)), and a full SQL login ([Test results](sandbox/network-reference.md#test-results)).

```cue
package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "python-db"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	mounts: "/home/agent/work": volumes.work
	allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["github.com", "release-assets.githubusercontent.com"]}).out & {"db.example.com:5432": true}
	// A database password cannot be a placeholder: the agent can read it.
	// Use an account with few rights, and make this file before "check".
	env: PGPASSWORD: from: file: "~/.config/la-boiste/db-password"
	// uv uses the Python of mise and downloads none.
	env: UV_PYTHON_DOWNLOADS: "never"
}
```

Not known: `uv sync` in the sandbox. `uv pip install` works. Not known: that a `la-boiste ssh` session has `PGPASSWORD` (see the [table of variables](sandbox/reference.md#environment-variables)).

### Merge presets

- One `name`. One `volumes` block: union of keys.
- One `sandbox`: one `mise.#Sandbox`, every `#use` joined with `&`, one `#mise` block. CUE merges the `#mise` of the products: `packages` and `tools` one map each, `knownHosts` joined, one `git`. Two versions of one tool are a conflict.
- Join every `allowOutbound` with `&`.
- Run `check` after the merge.

## Traps

| Symptom or condition | Consequence | Action |
|---|---|---|
| Domain rule with port other than 443, or `/udp` | strict mode off for the whole machine; another name on the same address passes, on ports other than 80 and 443 only | tell the user, and keep the name: an IP rule opens the same address. If the service has HTTPS, prefer 443 with `#OnPort`. `scm.github.#use` opens HTTPS only: `#ssh: true` adds port 22. [Strict mode](sandbox/network-reference.md#strict-mode) |
| Folder of the Host in a file mount | `check` refuses | mount one file. Code goes in with Git. [Volumes and Host files](security-model.md#volumes-and-host-files) |
| `image.from` with a placeholder like `app:<version>` | refused | write a real reference: `ghcr.io/org/app:1` |
| `#mise.tools` with `"22"` or `"latest"` | not pinned (the build takes the newest match, and `start` does not update it); agent CLIs never pinned | exact version pins: ask which the user wants. To upgrade: [Update the tools](cli/how-to-change-an-environment.md#update-the-tools-and-the-agent-clis) |
| Different `build.allowOutbound` or `build.resources` per image | builder recreated (about 5 s), the cache stays | one list for all images. [Builder](sandbox/reference.md#builder) |
| Signing key | signing fails | `openssh-keygen` in `#mise.packages`; key for signatures only; `#mise.git` only |
| Daemon keeps `SSH_AUTH_SOCK` of its start; `ssh -R` | wrong SSH agent; `-R` does not work | after an agent change: `la-boiste stop`, then `start` from the right shell. Use `-L`. |
| Own forge host with `scm.<forge>` helper | the product holds the public hosts only | write the host rules by hand ([infer](#infer)) |
| `"@public": true` | every public address and name open; no protection against exfiltration; `check` warns | never propose it. Offer it only when the user asks for an open network. Show the `check` warning, and say what it gives up. [Rules](sandbox/network-reference.md#rules) |
| File of a source missing | `check` fails | the user makes the file |
| Folder of a volume opened on the Host | agent can plant code | the user must not open it with editor, `git` or Finder |

## Output

The review message, after each edit, in one message:

1. The diff of `Boistefile.cue`, in a `diff` block.
2. The complete changed blocks of `la-boiste plan`, as printed, in a `diff` block. A summary does not replace them.
3. The diagram: `la-boiste plan --format mermaid` in a `mermaid` block if your chat draws it. If not, run `la-boiste plan --format html > plan.html` in the folder of the file, and open it (`open plan.html` on a Mac). The page needs no network ([plan](cli/commands.md#plan)). Say that `plan.html` is generated and the user can delete it. When the diagram is the same as the last one that you showed (only `env`, `resources`), one sentence can replace it. Always show it the first time and at the end of the work. When neither way is possible, say so, and describe the links in a short list.
4. The plan in plain words, after the diff, at most 8 lines:
   - Hosts the agent can reach (`allow_outbound`), grouped by harness or forge when more than 8 (`Claude: 3 hosts`). Each accepts data. Hosts of the build only (`build_allow_outbound`).
   - Secrets: variable, source, `send_to` hosts. The sandbox holds a placeholder.
   - Mounts: what the agent can write, and where.
   - Builds, and the line `Plan: N to add, … N to build.` For a rebuild, what the changed lines of the Dockerfile do.
   - `# needs approval`: each Host command string.
   - Warnings (`# opens the local network`, `strict_hostnames = false`): what each means.
   - Defaults that you assumed.
5. One question. Then stop.

Use plain words. Never name this guide, the skill, a preset or a section. Say the advice itself ("use a key for signatures only") or leave it out.

The `Result` line of a preset is a reference: another count is fine when each warning is explained. No preset matches: merge the two closest.

Hand over, after the yes: `cd <folder> && la-boiste start`. The user reads the changes, answers `y`.

Then give the [steps after `start`](#after-start) in 2 to 4 lines. For a token over HTTPS, add the credential helper of step 4 of [Give a token](sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push): again after each `start` that rebuilds or recreates the sandbox. Use the variable name of your `secrets`.

With no terminal, `start`, `build` and `rebuild` print one `--allow-<id>` for each change, no line with all of them, and exit with code 3. Ask the user to run the command in a terminal. If the user wants you to run it, show each block with no summary, ask one question for each ID, and pass only the IDs that got a yes. A general "ok" validates nothing ([Validation of changes](cli/commands.md#validation-of-changes)). A change of an existing environment: the same steps, then the user runs `start`: [How to change an environment](cli/how-to-change-an-environment.md).

## Verified

Pre-1.0. Tested: Apple Silicon, msb 0.8.7 (many test records used 0.8.5). Not known: Linux, 8 GB Mac, SSH push outside GitHub, API key mode. Intel Mac and Windows: unsupported. [Verification status](verification.md).
