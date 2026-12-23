# Agent guide: configure a sandbox

For an AI agent. Read it once. Terms: [Glossary](glossary.md).

## Protocol

1. Run the [interview](#interview): one message with what you understood, the open questions only, and a pre-filled proposal. `ok` accepts it.
2. Write `Boistefile.cue` in the folder that the user names. Start from a [preset](#presets). Use [infer](#infer) and [emit](#emit). Spell names as in the [catalog](#catalog-fields).
3. Run `la-boiste check` in that folder. Fix each `✗`. Report each `!`.
4. Run `la-boiste plan`. Show it as in the [output contract](#output).
5. Give the user the `start` line. The user runs it in a separate terminal.

Hard rules:

1. Never run `rebuild`, `remove`, `volume rm`, `volume prune`, `image prune`. Run `start` only as [Output](#output) says. Never pass an `--allow-<id>` that the user did not validate.
2. Never print or ask for a secret value. Use `secrets` with a source. Ask for a variable name or a file path. If the user pastes a token, tell them to revoke it.
3. Read nothing on the Host to guess habits: no `~/.gitconfig`, mise file, `~/.claude`, shell history. You may use what your own context or memory holds: say so and ask to confirm.
4. Write only in the folder that the user names. Open the fewest hosts.
5. List each default that you used.

No shell on the Host: give the file; the user runs `check` and pastes the output. CLI missing: [Install](../README.md#install), or [How to install](cli/how-to-install.md) for Linux.

## Interview

One message, in the language of the user, in this order:

1. One line of what you understood ("Understood: Claude Code, GitHub, HTTPS, Python and uv.").
2. The open questions, usually 0 to 3. A topic with a default goes in the proposal, not in the questions: the user changes it by answering the proposal. Ask only when there is no default (name and email, a token file path, a version to pick) or when the request hints at another value.
3. The proposal with each default filled in, so that the user can answer `ok` or change one item.

`ok` or "defaults": ask nothing more, except the name and email (below), in the same message as the proposal.

Ask the name and email only when the file needs a commit identity or signing. Never guess. No answer: write `Your Name` and `you@example.com`, and tell the user to replace them before `start`.

| # | Topic | Default | Maps to |
|---|---|---|---|
| 1 | Agent CLI: Claude Code, Codex, Gemini, Copilot, Qwen, OpenCode, goose | Claude Code | `#use`, `outbounds`, one volume each |
| 2 | Forge (GitHub, GitLab, Codeberg, Bitbucket, Azure DevOps, SourceHut, own host, none), HTTPS or SSH, signed commits | GitHub, HTTPS, no signature | `allowOutbound`, `secrets`, `git`, `knownHosts` |
| 3 | Languages, tools (exact version or `latest`), system packages, shell | none, `zsh` | `mise.tools`, `packages`, `shell` |
| 4 | Other hosts (database, registry, API). Tokens: variable name or file path, never the value. | nothing | `allowOutbound`, `secrets` |
| 5 | What to keep | sign-in volume of the agent CLI, one `work` volume | `volumes`, `mounts` |
| 6 | Size | 2 CPUs, 2G. Compiler, build tool, container engine: 4 CPUs, 8G ([Budget of the Host](sandbox/reference.md#budget-of-the-host)). | `sandbox.resources` |

Put the name (default: short project name) and the folder (default: `~/<name>`) in the proposal.

## Infer

| The user says | Add without asking | Tell the user |
|---|---|---|
| GitLab, Codeberg, Bitbucket, SourceHut, Azure DevOps | `scm.<forge>.outbounds` for SSH, or `(boiste.#OnPort & {#port: 443, #hosts: [...]}).out` for HTTPS only | Port 22 in the helper turns strict mode off. HTTPS-only keeps it on. |
| GitHub, HTTPS | `{"github.com:443": true, "api.github.com:443": true}` via `#OnPort`, `git` name and email in `mise.#Image` | |
| Token, any forge | HTTPS: token in `secrets` with `sendTo` the forge host (it is in `allowOutbound` already). SSH: no token secret: the placeholder works in HTTP headers only, so the key pushes. | HTTPS: the user makes the token: [Make a token](sandbox/how-to-work-on-a-project.md#make-a-token-for-one-repository). `check` fails until the file exists. |
| SSH, signing | `scm.<forge>.knownHosts`, `packages: {"openssh-keygen": true}`, `git.sign` | Key for signatures only. Strict mode is off. Push over SSH is verified for GitHub only. |
| Python, uv | `tools: {python: "3.13", uv: "latest"}` in `mise.#Image` (the library adds the build hosts). `sandbox.allowOutbound` on 443: `pypi.org`, `files.pythonhosted.org` (`pip` and `uv` need both, verified), `github.com`, `release-assets.githubusercontent.com` (`uv python install`) | Ask: pin `uv` and `python` to an exact version, or accept `latest`? |
| Own forge host (`git.corp.example`) | No helper. Write the rules by hand: `(boiste.#OnPort & {#port: 443, #hosts: ["git.corp.example"]}).out` for HTTPS (strict stays on). SSH: `(boiste.#OnPorts & {#ports: [22, 443], #hosts: ["git.corp.example"]}).out` and `knownHosts: {"git.corp.example": "auto"}` | Port 22 turns strict mode off. Both checked with `check`. Token: `sendTo: ["git.corp.example"]`. A forge on the local network cannot receive a `sendTo` secret ([Known limits](security-model.md#known-limits)). |
| A database on port N | rule `host:N` | A domain rule on a port other than 443 turns strict mode off. An IP rule `10.0.0.5:N` keeps it on, opens the local network, and `check` warns. |
| Docker, containers | `containerEngine` in `mise.#Image`, `disk` volume | [example](../examples/containers-and-registries/Boistefile.cue) |
| No forge | no forge host | [Code in and out with no forge](cli/commands.md#code-in-and-out-with-no-forge) |

## Emit

| The user says | Emit |
|---|---|
| An agent CLI | see [helpers](#catalog-helpers). Several agents: one `#use` and one volume each. |
| OpenCode, goose | `#use & {#state: volumes.a, #config: volumes.b}`. goose has no `outbounds`: add its provider hosts. |
| Auggie | no helper: `harness: auggie: true` in `mise.#Image` |
| An API key, a token | `secrets: NAME: {from: file: "~/f", sendTo: {"host": true}}` |
| An MCP server | `toolset.mcp.servers.<name>`: see [mcp-servers](../examples/mcp-servers/Boistefile.cue) |
| A private registry | `toolset.registries: "ghcr.io": {username: "me", password: from: file: "~/f", push: {"me/app": true}}`. The credential stays on the Host. |
| A web page of the sandbox | `la-boiste ssh -L <port>:localhost:<port>` |

## Catalog fields

[`schema.cue`](../internal/config/schema.cue) is the source. Start the file with `package lb`, then import one package for each family of helpers that the file uses: `la-boiste.dev/boiste` (`#OnPort`, `#OnPorts`), `la-boiste.dev/boiste/mise` (`mise.#Image`: the managed image), `la-boiste.dev/boiste/agentic` (agent CLIs), `la-boiste.dev/boiste/scm` (Git forges) and `la-boiste.dev/boiste/lang` (programming languages). An import that no field uses makes `check` fail, so import only what the file names. Lists of rules are sets: write `{"a.org:443": true}` and join with `&`. See [Sets](configuration.md#sets).

| Field | Type | Default | Use when | Trap |
|---|---|---|---|---|
| `name` | `[a-z0-9-]` | required | always | identifies the environment |
| `volumes.<n>` | `{kind: "dir"}` or `{kind: "disk", size: "4G"}` | none | files must survive a rebuild | `dir` as container storage fails: use `disk` |
| `sandbox.image.from` | `dockerfile: {path\|inline}`, or string. For a managed image, embed `(mise.#Image & {...}).out`: it sets `dockerfile.inline`. | required | always | string must be a real image reference |
| `mise.#Image` `harness` | `{claude: true}` | none | agent CLI without `#use` | names: claude, codex, gemini, opencode, copilot, qwen, auggie, goose |
| `mise.#Image` `tools` | `{node: "22"}` | none | language or tool | `"22"`, `"latest"` do not pin; only an exact version pins |
| `packages`, `shell` | Wolfi names; `"zsh"\|"bash"\|"fish"` | none; `"zsh"` | package; shell | |
| `aliases` | name: command | none | aliases | error with `dotfiles` |
| `dotfiles` | `{repository: "https://…", ref}` | `ref: "main"` | the user has dotfiles | use `https://`; error with `tools`, `aliases` |
| `containerEngine` | `"docker"` or `"podman"` | none | containers | one engine; podman rootless |
| `git` | `{name, email, sign?}` | none | commit identity or signing | `sign`: public key string or `from: file: "~/.ssh/k.pub"` |
| `knownHosts` (`mise.#Image` input, or `sandbox.knownHosts`) | `{"host": "auto"\|key}` | none | Git over SSH | `start` resolves a missing `"auto"` after approval and records it in `Boistefile.lock`; `check` warns until then. Optional: the user runs `la-boiste lock` first |
| `sandbox.image.build.allowOutbound` | rules | managed image: closed, set by the library. Own Dockerfile: open Internet | own Dockerfile | for a managed image, add hosts in `buildOutbound`. Unset with your own Dockerfile means the build reaches everything |
| `…build.resources`, `…build.secrets` | caps; source `env` only | 2 CPUs, 4G | big build | change recreates the builder |
| `sandbox.mounts` | path: volume or `{kind: "file", path, mode: "ro"\|"rw"}` | none | volume or Host file | folder of the Host is refused |
| `sandbox.allowOutbound` | `host[:port][/udp]`, IPv4, CIDR, `*.domain` | nothing leaves | always | each host accepts data |
| `sandbox.secrets` | `NAME: {from: <source>, sendTo: [hosts]}` | none | token for a host | `sendTo` host must be in `allowOutbound` (any port; `check` warns with no 443 rule); placeholder works in HTTP headers only |
| `sandbox.env` | value or `from: <source>` | none | plain variable | not the same name as a secret; the agent reads it |
| `sandbox.resources` | `{cpus, memory, disk?}` | 2 CPUs, `"2G"` | size | cpus 1 to 8 |
| `sandbox.strict` | bool | unset | never | leave unset |
| `sandbox.files`, `sandbox.sshAgent`, `sandbox.provision`, `sandbox.containerEngine` | see [Sandbox fields written at each start](sandbox/reference.md#sandbox-fields-written-at-each-start) | none | the library `mise` sets them | do not write them for a managed image |
| `allowOutbound` (root) | rules | none | host for sandbox and every MCP server | lists add up |
| `toolset.mcp.servers.<n>` | `transport: "stdio"\|"streamable-http"` (+ `port`, `path` default `/mcp`), `image`, `command`, `sessions` (`"perClient"` default, `"shared"`), `env`, `secrets`, `mounts`, `allowOutbound`, `resources` | 1 CPU, 512M | MCP server | see [mcp-servers](../examples/mcp-servers/Boistefile.cue) |

Value source: `{env: "NAME"}`, `{file: "~/p"}` or `{command: "..."}`. A file path starts with `~/`, `/` or `./` (`./` is the Boistefile folder). A `command` runs on the Host: the user approves it at `start`. Prefer `file` or `env`. [Value sources](cli/host-integration.md#value-sources).

## Catalog helpers

Join sets and `knownHosts` maps with `&` (see [Sets](configuration.md#sets)). Every helper opens network access. The prefix of a helper is its package: `agentic.` for agent CLIs, `scm.` for forges, `lang.` for programming languages, `mise.` for the managed image, `boiste.` for the rest. Each prefix needs its import.

| Helper (paste as written) | Use when | Trap |
|---|---|---|
| `_claude: agentic.claude.#use & {#state: volumes.claude}`, then `_claude.out` in `sandbox` and `_claude.#mise` in `mise.#Image & _claude.#mise` | agent CLI. Also `codex`, `gemini`, `copilot`, `qwen`. | one volume per harness. Image not managed: do not join `#mise`. |
| `_oc: agentic.opencode.#use & {#state: volumes.a, #config: volumes.b}` | OpenCode. Same for `goose`. | needs two volumes |
| `agentic.claude.outbounds` | hosts of the agent CLI. Also `codex`, `gemini`, `copilot`, `qwen`, `opencode`. | `goose` has none |
| `scm.github.outbounds` | forge hosts. Also `gitlab`, `bitbucket`, `codeberg`, `azuredevops`, `sourcehut`. | holds `host:443` and `host:22`: it satisfies `sendTo`; port 22 turns strict mode off |
| `_node: lang.node.#use & {#version: "22"}`, then `_node.out` and `_node.#mise` | Language and tools with mise. Also `lang.node.pnpm`, `.yarn`, `.bun`, `lang.python` (`.uv`, `.poetry`), `lang.go`, `lang.rust`, `lang.java` (`.maven`, `.gradle`). Use it only for what the user asks. | `dotfiles`: add `#install: false`. It adds no host to `allowOutbound`: add `lang.node.outbounds`. Its `#mise` carries the build hosts. `#registry: {url: "...", host: "..."}` for a registry of the user. `token: env: "NAME"` in it authenticates Bun and Yarn only, with the token kept on the Host: other tools get an error. Hosts were tested on a closed network: see [Languages](boiste-library.md#languages). |
| `scm.github.knownHosts` | Git over SSH. Also the forges above. | `azuredevops` has none |
| `(boiste.#OnPort & {#port: 443, #hosts: ["a.org"]}).out` | keep strict mode on | |
| `(boiste.#OnPorts & {#ports: [22, 443], #hosts: ["a.org"]}).out` | several ports on same hosts | |
| `(mise.#Image & _claude.#mise & {tools: {node: "22"}}).out` | the managed image, in `sandbox` | the library sets the closed build list. Other tool sources: `buildOutbound: {"host:443": true}`. Node.js: `packages: {libatomic: true}` |

Full reference: [boiste library](boiste-library.md).

## Presets

Each file passes `la-boiste check`. Change `name`, `git` and paths.

### Preset 1: Claude Code, GitHub over HTTPS

Needs `~/.config/la-boiste/github-token`. After `start`, the user runs one command so that `git` sends the token ([step 4](sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push)). A rebuild loses it. Result: `Result: 8 passed, 1 skipped. claude-github is ready: la-boiste start`.

```cue
package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "claude-github"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: {
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_claude.out
	mounts: "/home/agent/work": volumes.work
	(mise.#Image & _claude.#mise & {git: {name: "Your Name", email: "you@example.com"}}).out
	allowOutbound: agentic.claude.outbounds & (boiste.#OnPort & {#port: 443, #hosts: ["github.com", "api.github.com"]}).out
	secrets: GH_TOKEN: {from: file: "~/.config/la-boiste/github-token", sendTo: {"github.com": true}}
}
```

### Preset 2: Codex, GitLab over SSH, signed commits

Needs `~/.ssh/id_ed25519_signing.pub` (signatures only). The private key stays in the SSH agent of the Host. Result: `Result: 7 passed, 2 warnings. codex-gitlab can start.` [How to sign commits](sandbox/how-to-sign-commits.md).

```cue
package lb

import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/scm"
)

name: "codex-gitlab"

volumes: {
	work:  {kind: "dir"}
	codex: {kind: "dir"}
}

sandbox: {
	_codex: agentic.codex.#use & {#state: volumes.codex}
	_codex.out
	mounts: "/home/agent/work": volumes.work
	(mise.#Image & _codex.#mise & {
		packages:   {"openssh-keygen": true}
		knownHosts: scm.gitlab.knownHosts
		git: {
			name:  "Your Name"
			email: "you@example.com"
			sign: from: file: "~/.ssh/id_ed25519_signing.pub"
		}
	}).out
	allowOutbound: agentic.codex.outbounds & scm.gitlab.outbounds
}
```

### Preset 3: Python with uv, PostgreSQL over TCP

Result: `Result: 7 passed, 1 warning, 1 skipped. python-db can start.` Warning: strict mode is off (`db.example.com:5432`).

```cue
package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "python-db"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: {
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_claude.out
	mounts: "/home/agent/work": volumes.work
	(mise.#Image & _claude.#mise & {tools: {python: "3.13", uv: "latest"}}).out
	allowOutbound: agentic.claude.outbounds & (boiste.#OnPort & {#port: 443, #hosts: ["pypi.org", "files.pythonhosted.org", "github.com", "release-assets.githubusercontent.com"]}).out & {"db.example.com:5432": true}
}
```

### Merge presets

- One `name`. One `volumes` block: union of keys.
- Join every `allowOutbound` with `&`.
- One `mise.#Image`: join the `#mise` of each product with `&`, and merge the inputs: `packages` and `tools` one map each, `knownHosts` joined with `&`, one `git`.
- Run `check` after the merge.

## Traps

| Symptom or condition | Consequence | Action |
|---|---|---|
| Domain rule with port other than 443, or `/udp` | strict mode off for the whole machine; another name on the same address passes | prefer 443 with `#OnPort`. `scm.github.outbounds` holds `github.com:22`: for HTTPS write `{"github.com:443": true, "api.github.com:443": true}`. [Strict mode](sandbox/network-reference.md#strict-mode) |
| Folder of the Host in a file mount | `check` refuses | mount one file. Code goes in with Git. [Volumes and Host files](security-model.md#volumes-and-host-files) |
| `image.from` with a placeholder like `app:<version>` | refused | write a real reference: `ghcr.io/org/app:1` |
| `tools` with `"22"` or `"latest"` | not pinned (the build takes the newest match); agent CLIs never pinned | exact version pins: ask which the user wants. [Image](sandbox/reference.md#image) |
| Different `build.allowOutbound` or `build.resources` per image | builder recreated, cache lost (about 1 minute) | one list for all images. [Builder](sandbox/reference.md#builder) |
| Signing key | signing fails | `openssh-keygen` in `packages`; key for signatures only; `git` of `mise.#Image` only |
| Daemon keeps `SSH_AUTH_SOCK` of its start; `ssh -R` | wrong SSH agent; `-R` does not work | after an agent change: `la-boiste stop`, then `start` from the right shell. Use `-L`. |
| Own forge host with `scm.<forge>` helper | helper holds the public hosts only | write the host rules by hand ([infer](#infer)) |
| File of a source missing | `check` fails | the user makes the file |
| Folder of a volume opened on the Host | agent can plant code | the user must not open it with editor, `git` or Finder |

## Output

After `plan`, show at most 8 lines:

1. Hosts the agent can reach (`allow_outbound`): list them, grouped by harness or forge when more than 8 (`Claude: 3 hosts`). Each accepts data. Hosts of the build only (`build_allow_outbound`).
2. Secrets: variable, source, `send_to` hosts. The sandbox holds a placeholder.
3. Mounts: what the agent can write, and where.
4. Builds and the last line `Plan: N to add, … N to build.`
5. `# needs approval`: show each Host command string.
6. Warnings (`# opens the local network`, `strict_hostnames = false`): say what each means.
7. Defaults that you assumed.

Use plain words. Never name this guide, the skill, a preset or a section. Say the advice itself ("use a key for signatures only") or leave it out.

The `Result` line of a preset is a reference: another count is fine when each warning is explained. No preset matches: merge the two closest.

Hand over: `cd <folder> && la-boiste start`. The user reads the changes, answers `y`.

Then the steps after `start`, in 2 to 3 lines:

1. HTTPS token: in the sandbox, once (rebuild loses it): `git config --global credential.https://<forge-host>.helper '!f() { echo username=<user>; echo "password=$GH_TOKEN"; }; f'`. Use the variable name of your `secrets`. [Step 4](sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push).
2. Enter the sandbox: `la-boiste ssh`.
3. Sign in to the agent CLI, for example `claude auth login` ([Sign-in of an agent CLI](sandbox/secrets.md#sign-in-of-an-agent-cli)).

With no terminal, `start` prints one ID for each change and exits with code 3: the user gives `--allow-<id>`. You pass an ID only after the user validated, in the chat, the block of that ID. Show each block first, with no summary. Never pass all IDs on a general "ok" ([Validation of changes](cli/commands.md#validation-of-changes)). A change of an existing environment: edit, `check`, `plan`, then the user runs `start`: [How to change an environment](cli/how-to-change-an-environment.md).

## Verified

Pre-1.0. Tested: Apple Silicon, msb 0.8.5. Not tested: Linux, 8 GB Mac, SSH push outside GitHub, API key mode. Intel Mac and Windows: unsupported. [Verification status](verification.md).
