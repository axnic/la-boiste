# Reference of the boiste library

This document lists every name of the CUE packages `la-boiste.dev/boiste`, `la-boiste.dev/boiste/mise`, `la-boiste.dev/boiste/mise/agentic`, `la-boiste.dev/boiste/mise/scm`, `la-boiste.dev/boiste/mise/lang`, `la-boiste.dev/boiste/mise/preset`, `la-boiste.dev/boiste/mise/ade` and `la-boiste.dev/boiste/mise/ide`. The terms are in the [Glossary](glossary.md). The sources are in [`internal/config/boiste`](../internal/config/boiste). Each forge and each harness has one file: `scm/<forge>.cue`, `agentic/<harness>.cue`. `boiste.cue` holds `#OnPort`, `#OnPorts`, `#IsPublic` and the type `#Registries`. `mise/` holds the managed image.

The hosts, the ports and the paths of the forges and the harnesses come from the documentation of each product. The source files keep the URL of each one.

> **In short.** Eight packages, one import each. A product (`agentic.<harness>`, `scm.<forge>`, `lang.<language>`, `preset.<category>.<name>`, `ade.<ade>`, `ide.<ide>`) has a `#use`: a value that you unify into `sandbox` with `&`. It opens the hosts of the product, keeps state in volumes, and adds its part to the managed image. `mise.#Sandbox` is the other part: you unify it into `sandbox` too, and it writes the Dockerfile, the closed build network and the sandbox fields that the image needs, from everything that was merged. You set the image options in `#mise`. A parameter is a field of the product: `(agentic.claude & {#state: volumes.claude}).#use`. The CLI does not know what an image holds: the library does. `"host:port": false` in `allowOutbound` closes a host that a product opened. `boiste` has `#OnPort`, `#OnPorts` and `#IsPublic`. Read `la-boiste plan` for the final rules.

## Import

Import the packages that the file uses. Do not import a package that no field uses: `check` reports `imported and not used`.

| Import | Prefix | Content | Section |
|---|---|---|---|
| `la-boiste.dev/boiste/mise/scm` | `scm` | Git forges: `github`, `gitlab`, `bitbucket`, `codeberg`, `azuredevops`, `sourcehut` | [Forges](#forges) |
| `la-boiste.dev/boiste/mise/agentic` | `agentic` | Harnesses: `claude`, `codex`, `gemini`, `copilot`, `qwen`, `opencode`, `goose`, `auggie`, and [the other agents of Orca](#the-other-agents-of-orca) | [Harnesses](#harnesses) |
| `la-boiste.dev/boiste/mise/lang` | `lang` | Languages: `node` (`pnpm`, `yarn`, `bun`, `deno`, `aube`), `python` (`uv`, `poetry`), `go`, `rust`, `java` (`maven`, `gradle`), `dotnet`, `php`, `ruby`, `kotlin`, `scala`, `clojure` (`lein`), `groovy`, `perl`, `dart`, `elixir`, `erlang`, `haskell`, `julia`, `ocaml`, `r`, `lua`, `crystal`, `zig`, `swift`, `nim`, `cpp` (`conan`), `bash`, `typescript`, `racket` | [Languages](#languages) |
| `la-boiste.dev/boiste/mise/preset` | `preset` | Bundles of tools in two categories: `devops`, `dev` | [Presets](#presets) |
| `la-boiste.dev/boiste/mise/ade` | `ade` | The ADEs: `orca`, `cursor`, `devin`, `codex`, `warp` | [ADE](#ade) |
| `la-boiste.dev/boiste/mise/ide` | `ide` | The IDEs: `vscode`, `jetbrains`, `zed`, `neovim`, `emacs` | [IDE](#ide) |
| `la-boiste.dev/boiste/mise/hosts` | `hosts` | The outbound hosts of all products (data; no product needs your import) | [The package hosts](#the-package-hosts) |
| `la-boiste.dev/boiste/mise` | `mise` | The managed image: `#Sandbox` (and `#Image`, its function) | [The package mise](#the-package-mise) |
| `la-boiste.dev/boiste` | `boiste` | `#OnPort`, `#OnPorts`, `#IsPublic` | [Functions](#functions-of-the-package-boiste) |

```cue
import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)
```

- Each package is plain CUE. It makes no network access and no access to the Host.
- The CLI embeds the packages. No file to copy.
- A `cue.mod` folder above the Boistefile does not change the import. The module name `la-boiste.dev` is only an import name. The CLI contacts no domain to get a package.
- The old names `boiste.claude` and `boiste.github` do not exist any more: see [Upgrade from lists to sets](configuration.md#upgrade-from-lists-to-sets).

## Patterns

A product is a field of its package: `scm.<forge>`, `agentic.<harness>`, `lang.<language>`. `mise.#Sandbox` is the managed image. A product holds some of these names:

| Name | Kind | Use |
|---|---|---|
| `#use` | Value | Unify it into `sandbox`. It holds the fields of the product for the sandbox (`env`, `mounts`, `secrets`, `provision`, `allowOutbound`) and `#mise`, the part of the managed image. It has no parameter. |
| `#state`, `#version`, `#ssh`, `#registries`, `#install`... | Parameter | A field of the product, set with `&` before `.#use`. |
| `outbounds` | Set of `host:port` rules | The hosts that `#use` opens. Read it to join it in a place that `#use` does not reach, for example an MCP server. |
| `knownHosts` (forges) | Map of one domain to `"auto"` | The host key that `#use` adds with `#ssh: true`. |

### Compose a sandbox

The names of all the products are in the [library list](agent-guide.md#library-list) of the agent guide.

One way only: unify `mise.#Sandbox`, the `#use` of each product and your own fields.

```cue
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	scm.github.#use &
{
	#mise: {shell: "zsh", packages: {jq: true}}
	mounts: "/home/agent/work": volumes.work
}
```

Rules:

- A parameter goes on the product, in parentheses: `(lang.node.pnpm & {#version: "22"}).#use`. A product with no parameter to set needs no parentheses: `scm.github.#use`.
- `mise.#Sandbox` reads `#mise`. Every `#use` and your own `#mise` add to it, and CUE merges them. A harness set joins with the other sets. The same tool with two versions is a conflict that CUE reports.
- The `env`, the `mounts`, the `secrets` and the rules of the products merge with your own. A name that two products set to two values is a conflict.
- A sandbox that has an image of your own (`image: from: ...`) does not need `mise.#Sandbox`. Without it, nothing reads `#mise`, so the harness is not installed: install it in your image. `#install: false` also leaves `#mise` out of a product.
- `#mise` and `#use` are definitions: a typo in a field of `sandbox` is still an error of the schema.

Every product opens its own hosts. Remove one with `null` (`false` denies it):

```cue
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
	allowOutbound: "claude.ai:443": null
}
```

With `"@public": true` in the `allowOutbound` of the sandbox, a product opens none of its `:443` hosts: the profile opens them already, and `plan` stays short. A rule that you write stays, a deny rule too, and so does the SSH rule of a forge (`#ssh: true`: port 22 changes the strict mode). The `#registries` hosts stay too: they can be on a private address. A product opens `:443` rules only: a rule on another port turns the strict mode of the filter off (see [Strict mode](sandbox/network-reference.md#strict-mode)). The SSH of a forge is a parameter (`#ssh: true`). Many hosts let any third party keep data with an account of its own. See [Hosts of the helpers that any third party can use](security-model.md#hosts-of-the-helpers-that-any-third-party-can-use).

A complete file:

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "patterns"
volumes: claude: {kind: "dir"}
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use
```

## Forges

Package `la-boiste.dev/boiste/mise/scm`, prefix `scm`. The source file of a forge is `scm/<forge>.cue`. A forge has:

- `outbounds`: the HTTPS hosts (port 443). `#use` opens them.
- `sshOutbounds`: the host of git over SSH (port 22). `#use` opens it only with `#ssh: true`.
- `knownHosts`: the host key, `"auto"`. A forge with a source of host keys has it. `#use` adds it with `#ssh: true`.
- `#ssh`: `bool`, default `false`.

A domain rule on port 22 turns the strict mode of the filter off, and `check` says so (see [Strict mode](sandbox/network-reference.md#strict-mode)). So `scm.github.#use` opens HTTPS only. For a push over SSH, set `#ssh: true` and read [Push the commit](sandbox/how-to-sign-commits.md#push-the-commit).

With `"auto"` in `knownHosts`, the CLI reads the host keys from a source that the forge gives over HTTPS. It records them in `Boistefile.lock`. `azuredevops` has no `knownHosts`: its keys come from a scan of its SSH server (trust on first use).

| Product | `outbounds` (HTTPS) | `sshOutbounds` | `knownHosts` | Source |
|---|---|---|---|---|
| `github` | `github.com:443`, `api.github.com:443` | `github.com:22` | `{"github.com": "auto"}` | None in the source |
| `gitlab` | `gitlab.com:443` | `gitlab.com:22` | `{"gitlab.com": "auto"}` | `docs.gitlab.com/user/gitlab_com/` |
| `bitbucket` | `bitbucket.org:443`, `api.bitbucket.org:443` | `bitbucket.org:22` | `{"bitbucket.org": "auto"}` | `support.atlassian.com/bitbucket-cloud/docs/what-are-the-bitbucket-cloud-ip-addresses-i-should-use-to-configure-my-corporate-firewall/` |
| `codeberg` | `codeberg.org:443` | `codeberg.org:22` | `{"codeberg.org": "auto"}` | `docs.codeberg.org/security/ssh-fingerprint/` |
| `azuredevops` | `dev.azure.com:443` | `ssh.dev.azure.com:22` | None | `learn.microsoft.com/en-us/azure/devops/organizations/security/allow-list-ip-url` |
| `sourcehut` | `git.sr.ht:443` | `git.sr.ht:22` | `{"git.sr.ht": "auto"}` | `man.sr.ht/git.sr.ht/` |

```cue
import "la-boiste.dev/boiste/mise/scm"

name: "forges"
sandbox: (scm.github & {#ssh: true}).#use &
	scm.codeberg.#use &
{
	image: from: "ghcr.io/example/agent:1"
}
```

## Harnesses

Package `la-boiste.dev/boiste/mise/agentic`, prefix `agentic`. Each harness has one product with the same name. The name is also a key of the map `harness` of `#mise`.

- `outbounds` holds the hosts of the service of the harness. `#use` opens them. goose has none.
- `buildOutbounds` holds the hosts that the install needs in the build of the managed image. `#use` opens them there. It is empty for the harnesses that this section describes one by one.
- `#use` configures the harness in the sandbox. It keeps the state of the harness in volumes. Expected, not known: the sign-in, the settings and the history stay after a rebuild. Its `#mise` adds the name to the set `harness` of the managed image: that installs the harness.
- Give each harness its own volume. Two harnesses on one volume share one folder: `check` accepts it, but nothing is tested.
- The sign-in of a harness opens a URL in the browser of the Host. The commands for Claude Code and Codex, and the API key mode, are in [Sign-in of an agent CLI](sandbox/secrets.md#sign-in-of-an-agent-cli).

`auggie` has a product that mounts its state in `/home/agent/.augment` (no host is opened: the hosts of Auggie are not known). A harness that installs from npm takes `#registries`: one default entry, with no scope and no token. The build of the image then reaches its host and not `registry.npmjs.org`, and `npm install` gets `--registry`. `goose` is not an npm package: `#registries` is an error.

Parameters of the product:

| Parameter | Type | Required | Meaning |
|---|---|---|---|
| `#state` | A volume of `volumes` | Yes | Keeps what the harness writes: sign-in, history, data |
| `#config` | A volume of `volumes` | Yes, for `opencode` and `goose` only | Keeps the settings folder, which is apart from the data folder |
| `#install` | `bool`. Default: `true` | No | `true`: `#use` adds the harness to `#mise`. `false`: `#use` adds nothing to `#mise`. |

Result: `#use` holds `mounts` and `env` where the product gives a variable, the rules of `outbounds` (open, each one can be removed with `null` or denied with `false`) and `#mise: harness: {<name>: {npm, cmds}}` (the install data of the harness: `#npm` and `#cmds` of the product) when `#install` is `true`. The fields are open: you can add other fields.

A sandbox with a Dockerfile image or a reference image does not need `mise.#Sandbox`: without it, nothing reads `#mise`, and you install the harness in that image yourself. `#install: false` leaves `#mise` out of the product, for an image of your own that uses `mise.#Sandbox` for the other content.

```cue
import "la-boiste.dev/boiste/mise/agentic"

name: "own-image"
volumes: claude: {kind: "dir"}
sandbox: (agentic.claude & {#state: volumes.claude, #install: false}).#use & {
	image: from: "ghcr.io/example/agent:1"
}
```

See also the [harness table of the sandbox reference](sandbox/reference.md#harness-catalog). Each example below is a complete Boistefile.

### `claude`

Claude Code. Source file: `agentic/claude.cue`.

| Field | Value |
|---|---|
| `outbounds` (opened by `#use`) | `api.anthropic.com:443`, `claude.ai:443`, `platform.claude.com:443` |
| Parameters of the product | `#state` |
| `#use` `env` | `CLAUDE_CONFIG_DIR=/home/agent/.claude` |
| `#use` `mounts` | `/home/agent/.claude`: `#state` |
| `#use` `#mise` | `harness: claude: {npm: ["@anthropic-ai/claude-code"]}` |
| Files in the volumes | Sign-in, settings, history. |
| Sources | None in the source |

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "claude"
volumes: claude: {kind: "dir"}
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use
```

### `codex`

Codex. Source file: `agentic/codex.cue`.

| Field | Value |
|---|---|
| `outbounds` (opened by `#use`) | `api.openai.com:443`, `auth.openai.com:443`, `chatgpt.com:443` |
| Parameters of the product | `#state` |
| `#use` `env` | `CODEX_HOME=/home/agent/.codex` |
| `#use` `mounts` | `/home/agent/.codex`: `#state` |
| `#use` `#mise` | `harness: codex: {npm: ["@openai/codex"]}` |
| Files in the volumes | `auth.json`, `config.toml`, `history.jsonl`. |
| Sources | `help.openai.com/en/articles/9247338`, `learn.chatgpt.com/docs/config-file/config-advanced` |

- `outbounds` covers the API, the sign-in with ChatGPT and the model stream of a ChatGPT plan (`wss://chatgpt.com`).
- Sign-in with no browser in the sandbox: `codex login --device-auth`, or a forwarded callback port, or an API key. Not known. See [Sign-in of an agent CLI](sandbox/secrets.md#sign-in-of-an-agent-cli).

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "codex"
volumes: codex: {kind: "dir"}
sandbox: mise.#Sandbox & (agentic.codex & {#state: volumes.codex}).#use
```

### `gemini`

Gemini CLI. Source file: `agentic/gemini.cue`.

| Field | Value |
|---|---|
| `outbounds` (opened by `#use`) | `generativelanguage.googleapis.com:443`, `cloudcode-pa.googleapis.com:443`, `oauth2.googleapis.com:443` |
| Parameters of the product | `#state` |
| `#use` `env` | None |
| `#use` `mounts` | `/home/agent/.gemini`: `#state` |
| `#use` `#mise` | `harness: gemini: {npm: ["@google/gemini-cli"]}` |
| Files in the volumes | `settings.json`, the Google sign-in, history. |
| Sources | `aistudio.google.com/api-reference`, `developers.google.com/gemini-code-assist/docs/network-access`, `geminicli.com/docs/reference/configuration` |

- `outbounds` covers the Gemini API (API key), Gemini Code Assist (sign-in with Google) and the token endpoint. The sign-in page opens in the browser of the Host.

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "gemini"
volumes: gemini: {kind: "dir"}
sandbox: mise.#Sandbox & (agentic.gemini & {#state: volumes.gemini}).#use
```

### `copilot`

GitHub Copilot CLI. Source file: `agentic/copilot.cue`.

| Field | Value |
|---|---|
| `outbounds` (opened by `#use`) | `*.githubcopilot.com:443`, `github.com:443`, `api.github.com:443` |
| Parameters of the product | `#state` |
| `#use` `env` | `COPILOT_HOME=/home/agent/.copilot` |
| `#use` `mounts` | `/home/agent/.copilot`: `#state` |
| `#use` `#mise` | `harness: copilot: {npm: ["@github/copilot"]}` |
| Files in the volumes | `config.json` (sign-in), `session-state`, `command-history-state`. |
| Sources | `docs.github.com/en/copilot/reference/allowlist-reference`, `docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference` |

- `outbounds` covers the Copilot API and the GitHub sign-in.

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "copilot"
volumes: copilot: {kind: "dir"}
sandbox: mise.#Sandbox & (agentic.copilot & {#state: volumes.copilot}).#use
```

### `qwen`

Qwen Code. Source file: `agentic/qwen.cue`.

| Field | Value |
|---|---|
| `outbounds` (opened by `#use`) | `chat.qwen.ai:443`, `dashscope.aliyuncs.com:443` |
| Parameters of the product | `#state` |
| `#use` `env` | None |
| `#use` `mounts` | `/home/agent/.qwen`: `#state` |
| `#use` `#mise` | `harness: qwen: {npm: ["@qwen-code/qwen-code"]}` |
| Files in the volumes | `settings.json`, session backups. |
| Sources | `qwenlm.github.io/qwen-code-docs/en/users/configuration/auth/`, `qwenlm.github.io/qwen-code-docs/en/users/configuration/settings/` |

- `outbounds` does not list the API host of the Qwen OAuth plan. The documentation does not give it.
- The documentation does not give the file of the sign-in.

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "qwen"
volumes: qwen: {kind: "dir"}
sandbox: mise.#Sandbox & (agentic.qwen & {#state: volumes.qwen}).#use
```

### `opencode`

OpenCode. Source file: `agentic/opencode.cue`.

| Field | Value |
|---|---|
| `outbounds` (opened by `#use`) | `opencode.ai:443` |
| Parameters of the product | `#state`, `#config` |
| `#use` `env` | None |
| `#use` `mounts` | `/home/agent/.local/share/opencode`: `#state`; `/home/agent/.config/opencode`: `#config` |
| `#use` `#mise` | `harness: opencode: {npm: ["opencode-ai"]}` |
| Files in the volumes | Data: database, logs. Settings: `opencode.json`. |
| Sources | `opencode.ai/docs/zen/`, `opencode.ai/docs/troubleshooting/`, `opencode.ai/docs/config/` |

- `outbounds` covers the OpenCode Console endpoints. It does not cover a provider of your own. Add the rules of that provider in `allowOutbound`, or unify the `#use` of another product (for example `agentic.claude`).
- The documentation does not give the file of the sign-in.

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "opencode"
volumes: {
	opencode:        {kind: "dir"}
	"opencode-conf": {kind: "dir"}
}
sandbox: mise.#Sandbox & (agentic.opencode & {#state: volumes.opencode, #config: volumes["opencode-conf"]}).#use
```

### `goose`

goose. Source file: `agentic/goose.cue`.

| Field | Value |
|---|---|
| `outbounds` (opened by `#use`) | None |
| Parameters of the product | `#state`, `#config` |
| `#use` `env` | None |
| `#use` `mounts` | `/home/agent/.local/share/goose`: `#state`; `/home/agent/.config/goose`: `#config` |
| `#use` `#mise` | `harness: goose: {cmds: [...]}` (the release binary from GitHub, in `~/.local/bin`) |
| Files in the volumes | Data: `sessions.db`, logs. Settings: `config.yaml`, `secrets.yaml`. |
| Sources | `goose-docs.ai/docs/guides/config-files`, `goose-docs.ai/docs/guides/sessions/session-management` |

- `outbounds` is empty: `#use` opens no host. goose uses the provider that you select. Add the hosts of that provider in `allowOutbound`.

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "goose"
volumes: {
	goose:        {kind: "dir"}
	"goose-conf": {kind: "dir"}
}
sandbox: mise.#Sandbox & (agentic.goose & {#state: volumes.goose, #config: volumes["goose-conf"]}).#use
```

### Several harnesses

The map `harness` of the managed image of this sandbox has the entries `claude` and `codex`, and the hosts of both are open.

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "two"
volumes: {
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use
```

### The other agents of Orca

These products cover other agents that the ADE Orca can start. Source file: `agentic/<harness>.cue`. They have the parameters and the `#use` of the harnesses above.

What is tested: the install command of each one, in a container from the base image of the managed image (arm64, 2026-12-27), up to the version of the command; and one build of the image with all of them together with Docker, where `cline` crashed once (truncated binary; the same npm command alone then worked). **Not known**: the install on amd64, the build and the start on a MicroVM, the sign-in, the hosts of `outbounds` and the content of the volumes. `buildOutbounds` holds the hosts that the install contacted; `#use` opens them in the build.

| Harness | Agent | Install | Volumes | `env` | `outbounds` |
|---|---|---|---|---|---|
| `aider` | Aider | `#cmds` | `#state`: `~/.aider` | - | none (not known) |
| `amp` | Amp | npm `@ampcode/cli` | `#state`: `~/.local/share/amp`, `#config`: `~/.config/amp` | - | `ampcode.com:443` |
| `ante` | Ante | `#cmds` | `#state`: `~/.ante` | - | none (not known) |
| `antigravity` | Antigravity | `#cmds` | `#state`: `~/.gemini/antigravity-cli` | - | none (not known) |
| `autohand` | Autohand Code | npm `autohand-cli` | `#state`: `~/.autohand` | - | none (not known) |
| `cline` | Cline | npm `cline` | `#state`: `~/.cline` | - | none (not known) |
| `codebuddy` | CodeBuddy | npm `@tencent-ai/codebuddy-code` | `#state`: `~/.codebuddy` | `CODEBUDDY_CONFIG_DIR=/home/agent/.codebuddy` | none (not known) |
| `commandcode` | Command Code | npm `command-code` | `#state`: `~/.commandcode` | - | none (not known) |
| `continue` | Continue | npm `@continuedev/cli` | `#state`: `~/.continue` | - | none (not known) |
| `crush` | Crush | npm `@charmland/crush` | `#state`: `~/.local/share/crush`, `#config`: `~/.config/crush` | - | none (not known) |
| `cursor` | Cursor CLI | `#cmds` | `#state`: `~/.cursor`, `#config`: `~/.config/cursor` | - | `*.cursor.sh:443`, `cursor.com:443`, `*.cursor.com:443` |
| `devin` | Devin CLI | `#cmds` | `#state`: `~/.local/share/devin`, `#config`: `~/.config/devin` | - | none (not known) |
| `droid` | Droid (Factory) | npm `droid` | `#state`: `~/.factory` | - | `api.factory.ai:443`, `api.workos.com:443` |
| `freebuff` | Freebuff | npm `freebuff` | `#state`: `~/.config/manicode` | - | `codebuff.com:443` |
| `grok` | Grok Build | npm `@xai-official/grok` | `#state`: `~/.grok` | `GROK_HOME=/home/agent/.grok` | `cli-chat-proxy.grok.com:443`, `auth.x.ai:443`, `api.x.ai:443` |
| `hermes` | Hermes Agent | `#cmds` | `#state`: `~/.hermes` | `HERMES_HOME=/home/agent/.hermes` | none (not known) |
| `jcode` | Jcode | `#cmds` | `#state`: `~/.jcode` | `JCODE_HOME=/home/agent/.jcode` | none (not known) |
| `kilo` | Kilo Code | npm `@kilocode/cli` | `#state`: `~/.local/share/kilo`, `#config`: `~/.config/kilo` | - | none (not known) |
| `kimi` | Kimi Code | npm `@moonshot-ai/kimi-code` | `#state`: `~/.kimi-code` | `KIMI_CODE_HOME=/home/agent/.kimi-code` | none (not known) |
| `kiro` | Kiro CLI | `#cmds` | `#state`: `~/.local/share/kiro-cli`, `#config`: `~/.kiro` | - | `app.kiro.dev:443`, `cli.kiro.dev:443`, `prod.us-east-1.auth.desktop.kiro.dev:443`, `q.us-east-1.amazonaws.com:443`, `q.eu-central-1.amazonaws.com:443`, `runtime.us-east-1.kiro.dev:443`, `runtime.eu-central-1.kiro.dev:443`, `management.us-east-1.kiro.dev:443`, `management.eu-central-1.kiro.dev:443` |
| `mimocode` | MiMo Code | `#cmds` | `#state`: `~/.local/share/mimocode`, `#config`: `~/.config/mimocode` | - | none (not known) |
| `minimax` | MiniMax Code | `#cmds` | `#state`: `~/.minimax` | - | none (not known) |
| `mistralvibe` | Mistral Vibe | `#cmds` | `#state`: `~/.vibe` | `VIBE_HOME=/home/agent/.vibe` | none (not known) |
| `muse` | Muse Code | `#cmds` | `#state`: `~/.config/muse` | `MUSE_NO_AUTO_UPDATE=1` | none (not known) |
| `omp` | OMP | `#cmds` | `#state`: `~/.omp` | - | none (not known) |
| `openclaude` | OpenClaude | npm `@gitlawb/openclaude` | `#state`: `~/.openclaude` | `OPENCLAUDE_CONFIG_DIR=/home/agent/.openclaude` | none (not known) |
| `openclaw` | OpenClaw | npm `openclaw` | `#state`: `~/.openclaw` | - | none (not known) |
| `opencode2` | OpenCode 2 (beta) | npm `@opencode-ai/cli` | `#state`: `~/.local/share/opencode`, `#config`: `~/.config/opencode` | - | none (not known) |
| `pi` | Pi | npm `@earendil-works/pi-coding-agent` | `#state`: `~/.pi` | - | none (not known) |
| `primeagent` | Prime Agent | `#cmds` | `#state`: `~/.prime/agent` | - | none (not known) |
| `qoder` | Qoder CLI | npm `@qoder-ai/qodercli` | `#state`: `~/.qoder` | - | none (not known) |
| `qodercn` | Qoder CLI China | npm `@qodercn-ai/qoderclicn` | `#state`: `~/.qoder-cn` | - | none (not known) |
| `reasonix` | Reasonix | npm `reasonix` | `#state`: `~/.reasonix` | - | `api.deepseek.com:443` |
| `trae` | Trae CLI | `#cmds` | `#state`: `~/.trae` | - | none (not known) |

- `aider`: Aider reads the API key of your provider from the environment. Its settings file ~/.aider.conf.yml is not in the volume.
- `crush`: Crush uses the provider that you select. Add the outbounds of that provider.
- `devin`: The installer also starts `devin setup`, which fails in a build (no sign-in): the command tests the binary instead.
- `freebuff`: The npm package is a launcher: the first run downloads the binary from codebuff.com.
- `hermes`: Hermes uses the provider that you select. Add the outbounds of that provider.
- `minimax`: The package needs the install script of its dependency better-sqlite3, so it is not in `#npm`.
- `omp`: OMP uses the provider that you select. Add the outbounds of that provider.
- `openclaude`: OpenClaude uses the provider that you select. Add the outbounds of that provider.
- `openclaw`: OpenClaw uses the provider that you select. Add the outbounds of that provider. With the Node.js of the image (24.22.3, 2026-12-27), it shows a security warning.
- `opencode2`: It uses the folders of OpenCode: do not select `opencode` and `opencode2` with different volumes.
- `pi`: Pi uses the provider that you select. Add the outbounds of that provider.
- `trae`: The installer is the distribution for China (trae.cn). The download is slow from Europe.

Orca agents with no product here:

| Orca agent | Reason |
|---|---|
| `claude-agent-teams` | It is not a program of its own: it is `orca claude-teams`, with `claude` and the ADE. |
| `aug`, `qwen-code` | The products `auggie` and `qwen`. |
| `zcode` | No official command line package for Linux is known. The npm package `zcode-app-cli` is not from the vendor. |
| `codebuff` | The service has stopped: its npm package says to use `freebuff`. |

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "cursor"
volumes: {
	cursor: {kind: "dir"}
	"cursor-config": {kind: "dir"}
}
sandbox: mise.#Sandbox & (agentic.cursor & {#state: volumes.cursor, #config: volumes["cursor-config"]}).#use
```

## Languages

Package `la-boiste.dev/boiste/mise/lang`, prefix `lang`. Each language is a product. A tool of a language (`pnpm`, `uv`, `maven`...) is a field of the product, with the same names as the product. Source files: `lang/<language>.cue`; `lang/use.cue` holds the function that all products share.

The lists of `outbounds` and `buildOutbounds` come from tests with a closed network: the text after the table of the hosts says what each test covers. Use a product only for what you need, and read `la-boiste check` and `la-boiste plan`.

| Product | `#use` adds the tools (`tools` of `#mise`) | Extra parameter | `#version` default | How `#registries` reaches the tool |
|---|---|---|---|---|
| `lang.node` | `node` | | `"lts"` | `.npmrc` |
| `lang.node.pnpm` | `node`, `pnpm` | `#pnpm` | `"lts"` | `.npmrc` |
| `lang.node.yarn` | `node`, `yarn` | `#yarn` | `"lts"` | `.yarnrc.yml` |
| `lang.node.bun` | `bun` | | `"latest"` | `.bunfig.toml` |
| `lang.node.deno` | `deno` | | `"latest"` | Not supported yet |
| `lang.node.aube` | `node`, `aube` | `#aube` | `"lts"` | `.npmrc` |
| `lang.python` | `python` | | `"3.13"` | `PIP_INDEX_URL`, `PIP_EXTRA_INDEX_URL` |
| `lang.python.uv` | `python`, `uv` | `#uv` | `"3.13"` | `UV_DEFAULT_INDEX`, `UV_INDEX` |
| `lang.python.poetry` | `python`, `poetry` | `#poetry` | `"3.13"` | Not supported yet |
| `lang.go` | `go` | | `"latest"` | `GOPROXY` |
| `lang.rust` | `rust` | | `"stable"` | `config.toml` of cargo |
| `lang.java.maven` | `java`, `maven` | `#maven` | `"21"` | Not supported yet |
| `lang.java.gradle` | `java`, `gradle` | `#gradle` | `"21"` | Not supported yet |
| `lang.dotnet` (C# and F#) | `dotnet` | | `"10"` | Not supported yet |
| `lang.php` | None: apk packages `php-<version>`, its extensions and `composer` | | `"8.4"` | Not supported yet |
| `lang.ruby` | `ruby` | | `"3.4"` | Not supported yet |
| `lang.kotlin` | `java`, `kotlin` | `#java` | `"latest"` | Not supported yet |
| `lang.scala` | `java`, `scala`, `sbt` | `#java`, `#sbt` | `"latest"` | Not supported yet |
| `lang.clojure` | `java`, `clojure` | `#java` | `"latest"` | Not supported yet |
| `lang.clojure.lein` | `java` (a `provision` step installs Leiningen) | `#java` | `"2.12.0"` | Not supported yet |
| `lang.groovy` | `java`, `groovy` | `#java` | `"latest"` | Not supported yet |
| `lang.perl` | `perl` | | `"latest"` | Not supported yet |
| `lang.dart` | `dart` | | `"latest"` | Not supported yet |
| `lang.elixir` | `elixir`, and the apk packages of Erlang/OTP | `#otp` | `"latest"` | Not supported yet |
| `lang.erlang` | None: apk packages `erlang-<version>` and rebar3 | | `"29"` | Not supported yet |
| `lang.haskell` | `ghc`, `cabal`, `stack` | `#cabal`, `#stack` | `"latest"` | Not supported yet |
| `lang.julia` | `julia` | | `"latest"` | Not supported yet |
| `lang.ocaml` | None: apk packages `ocaml`, `opam` | | No `#version` | Not supported yet |
| `lang.r` | None: apk package `R` | | No `#version` | Not supported yet |
| `lang.lua` | None: apk packages `luajit`, `luarocks` | | No `#version` | Not supported yet |
| `lang.crystal` | `crystal` | | `"latest"` | Not supported yet |
| `lang.zig` | `zig` | | `"latest"` | Not supported yet |
| `lang.swift` | `swift` | | `"latest"` | Not supported yet |
| `lang.nim` | `nim` | | `"latest"` | Not supported yet |
| `lang.cpp` | `cmake`, `ninja` | `#cmake`, `#ninja` (no `#version`) | | Not supported yet |
| `lang.cpp.conan` | `cmake`, `ninja`, `python`, `uv`, `conan` | `#cmake`, `#ninja`, `#conan` (no `#version`) | | Not supported yet |
| `lang.bash` | `shellcheck`, `shfmt` | `#shellcheck`, `#shfmt` (no `#version`) | | Not supported yet |
| `lang.typescript` | `node`, `npm:typescript`, `npm:tsx` | `#typescript`, `#tsx` | `"lts"` | `.npmrc` |
| `lang.racket` | `racket` | | `"latest"` | Not supported yet |

The extra parameter defaults to `"latest"`, except `#java`: `"21"` and `#otp`: `"29"`. For a product marked "Not supported yet", `#registries` is an error: it reads its repositories from the files of the project (Poetry, Maven, Gradle...), and the helper writes none for them. `lang.racket` is the Lisp of the library: mise has no tool for Common Lisp.

### Parameters

The parameters are fields of the product: `(lang.node.pnpm & {#version: "22"}).#use`.

| Parameter | Type | Default | Use |
|---|---|---|---|
| `#version` | `string` | See the table | Version of the language. |
| `#pnpm`, `#yarn`, `#aube`, `#uv`, `#poetry`, `#maven`, `#gradle`, `#sbt`, `#cabal`, `#stack`, `#cmake`, `#ninja`, `#conan`, `#shellcheck`, `#shfmt`, `#typescript`, `#tsx` | `string` | `"latest"` | Version of the extra tool. |
| `#java` | `string` | `"21"` | Version of the JDK of `kotlin`, `scala`, `clojure`, `clojure.lein` and `groovy`. |
| `#otp` | `string` | `"29"` | Major version of Erlang/OTP for `elixir`. The Elixir build must be for this version. |
| `#install` | `bool` | `true` | `false`: `#use` adds no `#mise` (no `tools`, no `buildOutbound`). Use it for an image that has `dotfiles` (`dotfiles` and `tools` cannot be set together). |
| `#registries` | `boiste.#Registries` | `{}` | The registries of your own, by name. See [The registries](#the-registries). |
| `#runtime` | A volume of `volumes`, or `null` | `null` | Keeps the downloaded packages. See [Packages in the runtime volume](#packages-in-the-runtime-volume). |

### Result

`#use` is a value to unify into `sandbox`. It holds:

- `#mise.tools` (the tools) and `#mise.buildOutbound` (the build hosts of the tools, the table below). Two products merge. The same tool with two versions is an error that CUE reports.
- With a language that has a `provision` step, `provision` holds it. `lang.java.maven`, `lang.java.gradle`, `lang.kotlin`, `lang.scala`, `lang.clojure`, `lang.clojure.lein` and `lang.groovy` declare the step `java-ca` (optional): it makes the JDKs of mise trust the CA of msb at each start.
- `allowOutbound` holds the rules of `outbounds` (the public registry and the other hosts of the tool). Each one can be removed with `null` or denied with `false`.
- With `#registries`, `allowOutbound` holds `<host>:443` of each entry (a rule set to `null` removes it), and `files` or `env` hold what the tool reads (the table in [The registries](#the-registries)). With an entry that has `default: true`, the public hosts of the product stay closed. With none, they stay open.
- With the `token` of an entry, `secrets` holds a variable with `from` set to the token and `sendTo` set to the `host` of that entry only. The MicroVM holds a placeholder. msb puts the token in the headers of the requests to that `host` only.

### The registries

`#registries` is a map by name. A name matches `^[a-z][a-z0-9_-]{0,31}$`: write a name with `-` between quotes in CUE (`"my-reg": {...}`). The name goes into files and variable names. Two names that differ only by `-` and `_` are an error.

| Field | Type | Use |
|---|---|---|
| `url` | `string` | What the tool reads. `https://` (cargo: `sparse+https://` too), with no credential in it and no character outside letters, digits and `._~:/?&=%+-`. |
| `host` | `string` | The domain of the `url`, in lower case, with no port. A `host` that is not the domain of the `url` is an error. |
| `default` | `bool`, `false` | `true`: this registry replaces the public one. One entry at most. |
| `scope` | `string` | `"@name"`: the packages of this scope come from this registry. npm, pnpm, aube, Yarn and Bun only. |
| `token` | source | A source on the Host: `env: "NAME"`, `command: "..."` or `file: "..."` (as `from` of a secret). The token stays on the Host. |

Each product writes what its tool reads. A product that cannot say it with a token refuses it with an error.

| Product | Default entry | Other entries | `scope` | `token` |
|---|---|---|---|---|
| `node`, `node.pnpm`, `node.aube` | `registry=` in `/home/agent/.npmrc` | `@scope:registry=` | Yes (the other entry needs one) | `//<url>:_authToken=${REGISTRY_<NAME>_TOKEN}` in the `.npmrc` |
| `node.yarn` | `npmRegistryServer` in `/home/agent/.yarnrc.yml` | `npmScopes` | Yes (the other entry needs one) | `npmAuthToken: "${REGISTRY_<NAME>_TOKEN}"` and `npmAlwaysAuth: true` |
| `node.bun` | `[install] registry` in `/home/agent/.bunfig.toml` | `[install.scopes]` | Yes (the other entry needs one) | `token = "$REGISTRY_<NAME>_TOKEN"` |
| `python` | `PIP_INDEX_URL` | `PIP_EXTRA_INDEX_URL` (space between URLs) | Error | Error |
| `python.uv` | `UV_DEFAULT_INDEX` | `UV_INDEX` (space between URLs) | Error | Error |
| `go` | `GOPROXY`, first | `GOPROXY`, after it, with `,` | Error | Error |
| `rust` | `[registries.<name>]`, `[registry] default` and `[source.crates-io] replace-with` in `/home/agent/.cargo/config.toml` | `[registries.<name>]` | Error | `CARGO_REGISTRIES_<NAME>_TOKEN` |
| `typescript` | As `node` | As `node` | As `node` | As `node` |
| `python.poetry`, `java.maven`, `java.gradle`, `dotnet`, `php`, `ruby`, `kotlin`, `scala`, `clojure`, `clojure.lein`, `groovy`, `perl`, `dart`, `elixir`, `erlang`, `haskell`, `julia`, `ocaml`, `r`, `lua`, `crystal`, `zig`, `node.deno`, `swift`, `nim`, `cpp`, `cpp.conan`, `bash`, `racket` | Error: not supported yet | | | |

- `<NAME>` is the name in capitals, with `_` for `-`. The variable holds the placeholder of the secret.
- npm, pnpm, aube, Yarn and Bun: an entry has `default: true` or a `scope`, one of the two. With scoped entries only, the public registry stays the default.
- pip and uv: with no default entry, the public index stays and the entries are added to it.
- Go: with no default entry, `GOPROXY` is the entries, then `https://proxy.golang.org,direct`. The `,` makes Go try the next proxy after a `404` or a `410` only. Go has no scope for a proxy: `scope` is an error. `GONOSUMDB` and the checksum database are not set.
- A token of pip, uv or Go is an error: the credentials go in the URL as basic auth. msb replaces a placeholder in a Basic header (verified with `git`), but a placeholder in the URL of pip, uv or Go is not known.
- The name of an entry is one host in the whole sandbox. Two products with the same name and two hosts are refused (the error names `REGISTRY_<NAME>_TOKEN`). A placeholder `${REGISTRY_<NAME>_TOKEN}` in `~/.npmrc` is read from the environment of the process. A login shell as `agent` (`su - agent`) does not have the variable: this did not work in the test. See [Environment variables](sandbox/reference.md#environment-variables).
- Two products that write one file (`node`, `node.pnpm` and `node.aube`: the `.npmrc`) need the same entries. The same name with two hosts in two products is an error: they would share one token variable.
- `#registry` (the old parameter) is an error that names `#registries`.

`outbounds` is a set of `host:port` rules of the tool at run time: `#use` opens them. `buildOutbounds` is the set of hosts of the image build that installs the tool with mise. `#use` puts it in `#mise.buildOutbound`: do not add it yourself, and close one with `#mise: buildOutbound: "host:443": false`. The library adds the hosts of the base image, and the hosts of mise when the image installs tools (see [The package mise](#the-package-mise)). Each tool has its own sets (`lang.node.pnpm.outbounds`, `lang.python.uv.buildOutbounds`, `lang.java.maven.buildOutbounds`...); the table below lists them.

| Product | `outbounds` (run time) | `buildOutbounds` (besides the hosts that the library adds) |
|---|---|---|
| `node` | `registry.npmjs.org` | `nodejs.org` |
| `node.pnpm` | `registry.npmjs.org` | `nodejs.org`, `mise-versions.jdx.dev`, `tuf-repo-cdn.sigstore.dev` |
| `node.yarn` | `registry.npmjs.org`, `registry.yarnpkg.com` (the default registry of Yarn) | `nodejs.org`, `repo.yarnpkg.com` |
| `node.bun` | `registry.npmjs.org` | `mise-versions.jdx.dev` |
| `node.deno` | `jsr.io`, `registry.npmjs.org`, `deno.land` | `dl.deno.land`, `mise-versions.jdx.dev` |
| `node.aube` | `registry.npmjs.org`, `api.osv.dev`, `api.npmjs.org` | `nodejs.org`, `mise-versions.jdx.dev`, `tuf-repo-cdn.sigstore.dev`, `raw.githubusercontent.com` |
| `python`, `python.uv` | `pypi.org`, `files.pythonhosted.org` | `mise-versions.jdx.dev`, `tuf-repo-cdn.sigstore.dev` |
| `python.poetry` | The same as `python` | The same as `python`, and `install.python-poetry.org` |
| `go` | `proxy.golang.org`, `sum.golang.org` | `dl.google.com` |
| `rust` | `index.crates.io`, `static.crates.io` | `static.rust-lang.org`, `sh.rustup.rs`, `mise-versions.jdx.dev` |
| `java.maven` | `repo.maven.apache.org` | `mise-versions.jdx.dev`, `mise-java.jdx.dev`, `archive.apache.org` |
| `java.gradle` | `repo.maven.apache.org`, `plugins.gradle.org`, `plugins-artifacts.gradle.org`, `services.gradle.org` | `mise-versions.jdx.dev`, `mise-java.jdx.dev` |
| `dotnet` | `api.nuget.org` | `builds.dotnet.microsoft.com`, `dot.net`, `mise-versions.jdx.dev` |
| `php` | `repo.packagist.org`, `api.github.com`, `codeload.github.com` | None |
| `ruby` | `rubygems.org`, `index.rubygems.org` | `mise-versions.jdx.dev`, `tuf-repo-cdn.sigstore.dev` |
| `kotlin` | None | `mise-versions.jdx.dev`, `mise-java.jdx.dev` |
| `scala` | `repo1.maven.org` | `mise-versions.jdx.dev`, `mise-java.jdx.dev` |
| `clojure` | `repo1.maven.org`, `repo.clojars.org` | `mise-versions.jdx.dev`, `mise-java.jdx.dev`, `download.clojure.org` |
| `clojure.lein` | `repo1.maven.org`, `repo.clojars.org`, `codeberg.org`, `github.com`, `release-assets.githubusercontent.com` | `mise-versions.jdx.dev`, `mise-java.jdx.dev` |
| `groovy` | `repo1.maven.org` | `mise-versions.jdx.dev`, `mise-java.jdx.dev`, `archive.apache.org` |
| `perl` | `cpanmetadb.plackperl.org`, `www.cpan.org`, `cpan.org` | `mise-versions.jdx.dev` |
| `dart` | `pub.dev` | `storage.googleapis.com`, `mise-versions.jdx.dev` |
| `elixir` | `repo.hex.pm`, `builds.hex.pm` | `builds.hex.pm`, `mise-versions.jdx.dev` |
| `erlang` | `repo.hex.pm` | None |
| `haskell` | `hackage.haskell.org` | `conda.anaconda.org`, `downloads.haskell.org`, `mise-versions.jdx.dev` |
| `julia` | `pkg.julialang.org`, `*.pkg.julialang.org`, `storage.julialang.net` | `julialang-s3.julialang.org`, `mise-versions.jdx.dev` |
| `ocaml` | `opam.ocaml.org` | None |
| `r` | `cloud.r-project.org` | None |
| `lua` | `luarocks.org`, `github.com`, `codeload.github.com` | None |
| `crystal` | `github.com` | None |
| `zig` | None | `ziglang.org`, `mise-versions.jdx.dev` |
| `swift` | None | `download.swift.org`, `www.swift.org`, `mise-versions.jdx.dev` |
| `nim` | `github.com`, `raw.githubusercontent.com` | `nim-lang.org`, `mise-versions.jdx.dev` |
| `cpp` | None | `mise-versions.jdx.dev`, `tuf-repo-cdn.sigstore.dev` |
| `cpp.conan` | `center2.conan.io` | The same as `cpp`, and `pypi.org`, `files.pythonhosted.org` |
| `bash` | None | `mise-versions.jdx.dev`, `tuf-repo-cdn.sigstore.dev` |
| `typescript` | `registry.npmjs.org` | `nodejs.org`, `registry.npmjs.org`, `mise-versions.jdx.dev` |
| `racket` | `pkgs.racket-lang.org`, `download.racket-lang.org`, `github.com`, `codeload.github.com` | `download.racket-lang.org`, `mirror.racket-lang.org`, `mise-versions.jdx.dev` |

All hosts are on port 443. For the products from `node` to `java.gradle` (msb 0.8.5, 2026-12-23), each host of the table was needed in the test, except `services.gradle.org` (the wrapper): not known. For the products from `dotnet` to `perl`, the test (msb 0.8.7, 2026-12-27, arm64) shows that the sets are enough; only `dot.net`, `download.clojure.org`, `archive.apache.org` and `github.com` of `clojure.lein` were shown to be necessary. Without `registry.yarnpkg.com`, Yarn did not work in the test. Without `plugins-artifacts.gradle.org`, the plugins of the Gradle plugin portal did not work in the test. For the products from `dart` to `crystal` (except `haskell`, see below), the test (msb 0.8.7, 2026-12-27, arm64) shows that the sets are enough; it does not show that each host is necessary.

The lines from `zig` to `racket`, and `node.deno`, were tested differently (msb 0.8.7, 2026-12-27): `msb` MicroVMs with TLS interception and a closed network, not `la-boiste start`. The steps of the image were run by hand (apk, mise, `mise install`), then one first use of each tool as `agent`. The build lists were enough. It is not known which of their hosts are necessary. Not known at run time: the hosts of a dependency for `zig` and `swift`, `deno.land` alone, and the host `codeload.github.com` for `raco`.

Notes from the tests:

- Zig and Swift: a dependency is a URL, with no central registry. Open the host of each dependency yourself (for a forge, use `scm`).
- aube (msb 0.8.7, 2026-12-27, arm64, `msb` MicroVMs with TLS interception and a closed network, not `la-boiste start`): mise installed `node` and `aube` with the build hosts of the table, and not without `raw.githubusercontent.com`. `aube add` and `aube install` worked with `registry.npmjs.org` only, and with no CA variable. Without `api.osv.dev`, `aube add` warned and went on: the check for malicious packages did not run. aube read the `registry` of the `.npmrc`. The `token` of an entry with aube is not known.
- Nim: `nimble` has its own list of root certificates and refuses the CA of msb. The optional step `nimble-packages` of `provision` downloads the package list with `curl`. Do not run `nimble refresh`.
- C and C++: `gcc` and `clang` come from apk. The product installs no `vcpkg`.
- Conan: a package with no binary for this compiler builds from source. Its source hosts stay closed: add them. `zlib/1.3.1` did this in the test.
- Racket: run `raco pkg install --catalog https://pkgs.racket-lang.org <package>`. Without `--catalog`, raco asks a default catalog that redirects to plain HTTP, which stays closed: the install did not work in the test.
- Bash: `bats` comes from apk. The mise tool downloads from `api.github.com`.
- Go: `github.com` is for the `direct` fallback only. A module from another forge needs the host of that forge.
- Python: `pip` with the path of the interpreter needs only `outbounds`. `python` from the `PATH` is a mise shim, and `uv` with no `--python`, and Poetry, need `github.com`, `mise-versions.jdx.dev`, `release-assets.githubusercontent.com` and `tuf-repo-cdn.sigstore.dev` at run time too. Add them only if you need them: it did not work in the test without them. `UV_PYTHON_DOWNLOADS=never` or `--python <interpreter>` avoids it.
- Node.js: the Node.js products (`node` and its variants) add the apk package `libatomic` themselves. A `node` in `#mise.tools` does not: add `packages: {libatomic: true}`. Node.js did not work in the test without it.
- CA of the msb filter: `#use` sets `NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem` in `env` for `node`, `node.pnpm`, `node.yarn`, `node.bun`, `node.deno`, `node.aube` and `typescript`, `DENO_CERT=/.msb/tls/ca.pem` too for `node.deno`, and `SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt` for `python.uv`. `pip`, Go and `cargo` use the system store and need no variable, so `python`, `python.poetry`, `go` and `rust` set none. Only `node` and `python.uv` were tested; `node.pnpm`, `node.yarn`, `node.bun` and `python.poetry` are not known (`node.aube`: see above; `node.deno` with `libatomic` and `NODE_EXTRA_CA_CERTS` was not tested on a MicroVM). An `env` variable does not reach a login shell as `agent`: this did not work in the test (see [Environment variables](sandbox/reference.md#environment-variables), [Verification](verification.md)).
- Rust: `cargo` is in `/home/agent/.cargo/bin`, not in the `PATH` without the mise activation. Git dependencies (`github.com`): not known.
- .NET: the product adds the apk package `icu`. C# and F# were tested with `dotnet run`.
- PHP: `#extensions` is the set of extensions by name (default: `phar`, `openssl`, `mbstring`, `curl`, `iconv`, `ctype`). `intl: true` installs the apk package `php-<version>-intl`; `false` or `null` removes one: `(lang.php & {#extensions: {intl: true, iconv: false}}).#use`. The comment in [`php.cue`](../internal/config/boiste/mise/lang/php.cue) lists the names that Wolfi has. A name that Wolfi does not have fails at the build of the image.
- Ruby and Perl: the products add the apk package `build-base`, for the packages with native code. A library that such a package needs (`libffi-dev`...) is your own `packages` entry.
- Kotlin has no registry. Use it with `lang.java.gradle` or `lang.java.maven` for the dependencies (the two together: not known).
- Clojure: a git dependency needs the host of its forge (`github.com`...): add it.
- Leiningen: it is not in mise. The `provision` step `lein` downloads its script at the first start, and the script downloads its jar at the first run. No checksum is verified.
- Perl: `#use` sets `PERL_CPANM_OPT` to use HTTPS, with or without `#runtime`. `cpan` also worked, but it installs into the folder of Perl, not into the volume.
- Elixir: `#use` sets `HEX_CACERTS_PATH`: without it, Hex did not trust the CA of msb. The VM warns that the locale is latin1: set `ELIXIR_ERL_OPTIONS="+fnu"` in `env` if you need UTF-8 names. Tested with `mix deps.get` and `mix compile`.
- Erlang and Elixir: the version of Erlang/OTP is the apk package of Wolfi.
- Haskell: a build with `cabal` or Stack that has a dependency failed at the link step in the test (the GHC of mise expects its own `clang`, and `cabal` gives it `gcc`). What worked: the build of the image, `ghc` on one file, and `cabal update` with the HTTPS URL of Hackage. The step `cabal-config` writes that URL: it is not known to work. The other hosts of a Haskell build are not known.
- Julia: the package server redirects to a server of a region and to a storage host.
- OCaml: run `opam init --disable-sandboxing` one time: it downloads and builds a compiler. A package whose sources are on another host needs that host.
- R: give the repository in the call: `install.packages("x", repos="https://cloud.r-project.org")`. R has no default repository.
- Lua: the Lua is LuaJIT (Lua 5.1), not Lua 5.4: the `luarocks` of Wolfi cannot load the list of rocks of 5.4. Use `luarocks install --local`, then `eval $(luarocks path)`. The step `luarocks-config` corrects the configuration of Wolfi. A rock with sources on another host needs that host.
- Crystal: a shard from another forge needs the host of that forge.
- Java: a `provision` step (`java-ca`) makes the JDK trust the CA of the msb network filter. See [Java tools and the CA of msb](sandbox/reference.md#java-tools-and-the-ca-of-msb).

```cue
import (
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "node-app"
sandbox: mise.#Sandbox &
	(lang.node & {#version: "22"}).#use
```

Two registries for npm. The `corp` registry is the default, with a token. The scope `@tools` comes from another registry. The public registry stays closed, and each token goes to its own host only:

```cue
import (
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "private-registry"
sandbox: mise.#Sandbox &
	(lang.node & {#registries: {
		corp: {
			url:     "https://artifactory.example.com/api/npm/npm/"
			host:    "artifactory.example.com"
			default: true
			token:   env: "ART_TOKEN"
		}
		tools: {
			url:   "https://npm.tools.example.com/"
			host:  "npm.tools.example.com"
			scope: "@tools"
		}
	}}).#use
```

Several tools: give each product its own entries. A python registry has no `token`:

```cue
import (
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "private-python-go"
sandbox: mise.#Sandbox &
	(lang.python.uv & {#registries: {
		pypi: {url: "https://artifactory.example.com/api/pypi/pypi/simple", host: "artifactory.example.com", default: true}
		extra: {url: "https://pypi.extra.example.com/simple", host: "pypi.extra.example.com"}
	}}).#use &
	(lang.go & {#registries: goproxy: {url: "https://artifactory.example.com/api/go/go/", host: "artifactory.example.com", default: true}}).#use
```

`pnpm` installs Node.js and pnpm and writes the `.npmrc`. It does not block `npm`: there is no enforcement.

Verified by unit tests: the tools merge, a version conflict is refused, `#install: false` leaves `#mise` out, `#registries` writes the files and the variables of the table, a hostile name, URL, host or scope is refused, a rule set to `null` removes a host, a rule set to `false` denies it, and every product opens `:443` rules only. The tests of the hosts are described above.

Tested for `#registries` on a MicroVM (msb 0.8.5, 2026-12-23, the CLI code that writes the files, npm 11, Yarn 4.19, pnpm 12, cargo): see [How to use a private registry](sandbox/how-to-use-a-private-registry.md#what-was-tested). Not known:

- `token` with pnpm, Bun and cargo run inside a MicroVM. Bun and its `.bunfig.toml` were not installed in the test.
- The variables of pip, uv and Go inside a MicroVM, and several entries with them.
- A real private registry, and the hosts of a build with a private registry.
- Two real processes that build at the same time.

### Packages in the runtime volume

`#runtime` is a volume for the downloaded packages. They stay after a rebuild, and all the languages share them.

```cue
volumes: runtime: {kind: "disk", size: "20G"}
sandbox: mise.#Sandbox &
	(lang.node.pnpm & {#runtime: volumes.runtime}).#use &
	(lang.go & {#runtime: volumes.runtime}).#use
```

With `#runtime`, `#use` mounts the volume at `/home/agent/.runtime` and sets the variables of the product. Without it, `#use` adds no mount and no variable. Set `#runtime` on each product that must use the volume, with the same volume: two volumes at one path are an error.

| Product | What moves into `/home/agent/.runtime` |
|---|---|
| `node` | `npm_config_cache` → `npm` |
| `node.pnpm` | `pnpm_config_store_dir`, `npm_config_store_dir` → `pnpm` |
| `node.yarn` | `YARN_GLOBAL_FOLDER` → `yarn` |
| `node.bun` | `BUN_INSTALL_CACHE_DIR` → `bun` |
| `node.deno` | `DENO_DIR` → `deno` |
| `node.aube` | `AUBE_STORE_DIR` → `aube/store`, `AUBE_CACHE_DIR` → `aube/cache` |
| `python` | `PIP_CACHE_DIR` → `pip` |
| `python.uv` | `UV_CACHE_DIR` → `uv` |
| `python.poetry` | `POETRY_CACHE_DIR` → `poetry`. `POETRY_VIRTUALENVS_PATH` keeps the virtualenvs out of the volume, in `/home/agent/.cache/pypoetry/virtualenvs`. |
| `go` | `GOPATH` → `go`, `GOMODCACHE` → `go/pkg/mod`, `GOCACHE` → `go-build` |
| `rust` | No variable. The optional step `cargo-cache` of `provision` links `~/.cargo/registry` and `~/.cargo/git` into `cargo`. |
| `java.maven` | `MAVEN_OPTS` = `-Dmaven.repo.local=` → `maven` |
| `java.gradle` | `GRADLE_USER_HOME` → `gradle` |
| `dotnet` | `NUGET_PACKAGES` → `nuget` |
| `php` | `COMPOSER_CACHE_DIR` → `composer` |
| `ruby` | `BUNDLE_PATH` → `bundle`. `gem install` writes into the folder of Ruby. |
| `scala` | `COURSIER_CACHE` → `coursier`. `SBT_OPTS` → `sbt`, `ivy2` |
| `clojure` | `GITLIBS` → `gitlibs`. The step `m2-cache` links `~/.m2/repository` into `maven`. |
| `clojure.lein` | The step `m2-cache` links `~/.m2/repository` into `maven`. |
| `groovy` | `JAVA_OPTS` = `-Dgrape.root=` → `grape` |
| `perl` | `PERL_CPANM_HOME` → `cpanm`, the modules of `cpanm` → `perl5` (`PERL5LIB`) |
| `kotlin` | Nothing: it has no packages of its own. |
| `dart` | `PUB_CACHE` → `pub` |
| `elixir` | `MIX_HOME` → `mix`, `HEX_HOME` → `hex` |
| `erlang` | `REBAR_CACHE_DIR` → `rebar3` |
| `haskell` | `CABAL_DIR` → `cabal`, `STACK_ROOT` → `stack` |
| `julia` | `JULIA_DEPOT_PATH` → `julia` |
| `ocaml` | `OPAMROOT` → `opam` |
| `r` | `R_LIBS_USER` → `r`. The optional step `r-library` creates the folder. |
| `lua` | No variable. The optional step `luarocks-cache` links `~/.luarocks` and `~/.cache/luarocks` into `lua`. |
| `crystal` | `SHARDS_CACHE_PATH` → `shards`, `CRYSTAL_CACHE_DIR` → `crystal` |
| `zig` | `ZIG_GLOBAL_CACHE_DIR` → `zig` |
| `swift` | No variable. The optional step `swiftpm-cache` of `provision` links `~/.cache/org.swift.swiftpm` into `swiftpm`. |
| `nim` | `NIMBLE_DIR` → `nimble` |
| `cpp` | `VCPKG_DOWNLOADS`, `VCPKG_DEFAULT_BINARY_CACHE` → `vcpkg` |
| `cpp.conan` | `CONAN_HOME` → `conan` (the profiles too) |
| `typescript` | As `node` |
| `racket` | `PLTADDONDIR` → `racket` |
| `bash` | Nothing: the tools keep no packages |

- Use a disk volume. A disk can be mounted one time only: do not give this volume to another mount (an MCP server, or `#runtime` of `ade.orca`, which is a different volume).
- The variables are in `env` of the sandbox, with the limit of [Environment variables](sandbox/reference.md#environment-variables).
- `CARGO_HOME` is not set: the `cargo` of mise is in `CARGO_HOME`.
- Tested on a MicroVM for `dotnet`, `ruby`, `scala`, `clojure`, `clojure.lein`, `groovy`, `perl`, `dart`, `elixir`, `erlang`, `julia`, `ocaml`, `r`, `lua` and `crystal` (the packages were in the volume). For the other products: not known.

A new language product follows the same convention. It puts its variables in `#pkgEnv` (name: a value with `\(#pkgMount)/<folder>`); `#use` does the rest. If a tool has no variable for its cache, or if its variable also moves the tool itself, link the folders with a `provision` step, as `lang/rust.cue` does.

## ADE

Package `la-boiste.dev/boiste/mise/ade`, prefix `ade`. An ADE of the Host drives agents in the sandbox over SSH. An ADE has one file, `ade/<ade>.cue`. It has the [fields of a preset](#presets): unify its `#use` into `sandbox`, with `mise.#Sandbox`. It mounts volumes for the data that must survive a rebuild, and opens hosts. Give one volume to each parameter.

For the SSH target, see [How to connect an ADE](sandbox/how-to-connect-an-ade.md). To reach a port of the sandbox, use `la-boiste ssh -L` (see [`ssh`](cli/commands.md#ssh)): an ADE or an IDE opens no port.

Not known, for each ADE and IDE: the connection, the list of hosts and the paths. None was run on a MicroVM. Only Orca was run with a sandbox (see [Connect Orca](sandbox/how-to-connect-an-ade.md#connect-orca)).

| ADE | Volume parameters and mounts (under `/home/agent`) | Hosts at run time (port 443) |
|---|---|---|
| `ade.orca` | `#workspaces`, `#data`, `#runtime` (see below) | None |
| `ade.cursor` | `#server`: `.cursor-server`; `#data`: `.cursor` | `downloads.cursor.com`, `marketplace.cursorapi.com` |
| `ade.devin` (ex Windsurf) | `#server`: `.windsurf-server`; `#data`: `.codeium` | `windsurf-stable.codeiumdata.com` |
| `ade.codex` (the Codex app) | `#state`: as `agentic.codex` | As `agentic.codex`, which this ADE installs |
| `ade.warp` | `#data`: `.warp` | None: the host of the Warp server is not documented |

A server that needs a host that is not in the list fails to install or to work: add the host to `allowOutbound`. To remove a host, set its rule to `null`. The choice of the five ADEs is in the comment of `mise/ade/orca.cue`.

### ade.orca

`ade.orca` mounts the three volumes that Orca needs in the sandbox. It adds the apk package `procps` to the image: Orca reads the list of processes with options that the `ps` of BusyBox does not have. It opens no host: the Host uploads the server over SSH.

| Parameter | Kind of volume | Mount | Content |
|---|---|---|---|
| `#workspaces` | any | `/home/agent/orca` | The worktrees of the workspaces |
| `#data` | `disk` | `/home/agent/.orca` | The data of the server (SQLite) |
| `#runtime` | `disk` | `/home/agent/.orca-remote` | The deployed server. A disk has ext4: Orca treats virtiofs as remote and refuses to restart on it. |

A `dir` volume as `#data` or `#runtime` is an error.

```cue
volumes: {
	orca:        {kind: "dir"}
	orcadata:    {kind: "disk", size: "2G"}
	orcaruntime: {kind: "disk", size: "2G"}
}
sandbox: mise.#Sandbox &
	(ade.orca & {#workspaces: volumes.orca, #data: volumes.orcadata, #runtime: volumes.orcaruntime}).#use & {}
```

## IDE

Package `la-boiste.dev/boiste/mise/ide`, prefix `ide`. An IDE of the Host works in the sandbox over SSH, or an editor runs in the sandbox. An IDE has one file, `ide/<ide>.cue`. It is used like an [ADE](#ade).

| IDE | Volume parameters and mounts (under `/home/agent`) | Hosts at run time (port 443) |
|---|---|---|
| `ide.vscode` | `#server`: `.vscode-server` | `update.code.visualstudio.com`, `vscode.download.prss.microsoft.com`, `marketplace.visualstudio.com`, `*.gallerycdn.vsassets.io` |
| `ide.jetbrains` | `#cache`: `.cache/JetBrains`; `#config`: `.config/JetBrains`; `#plugins`: `.local/share/JetBrains` | `download.jetbrains.com`, `download-cdn.jetbrains.com`, `download-cf.jetbrains.com`, `cache-redirector.jetbrains.com`, `plugins.jetbrains.com` |
| `ide.zed` | `#server`: `.zed_server`; `#data`: `.local/share/zed` | `zed.dev`, `cloud.zed.dev`, `github.com`, `release-assets.githubusercontent.com` |
| `ide.neovim` (apk `neovim`) | `#config`: `.config/nvim`; `#data`: `.local/share/nvim` | `github.com`, `codeload.github.com`, `release-assets.githubusercontent.com` |
| `ide.emacs` (apk `emacs`) | `#config`: `.emacs.d` | `elpa.gnu.org`, `elpa.nongnu.org`, `melpa.org`, `github.com` |

```cue
volumes: vscode: {kind: "disk", size: "2G"}
sandbox: mise.#Sandbox & (ide.vscode & {#server: volumes.vscode}).#use
```

The choice of the five IDEs is in the comment of `mise/ide/ide.cue`.

## Presets

Package `la-boiste.dev/boiste/mise/preset`, prefix `preset`. A preset is a named bundle of tools. You use it like a language: unify its `#use` into `sandbox`, with `mise.#Sandbox`. There are two sets: the development presets (`preset.dev.<name>`) and the operations presets (`preset.devops.<name>`).

```cue
import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/preset"
)

name: "presets"
sandbox: mise.#Sandbox & preset.devops.argocd.#use
```

A preset has the fields of a language product (`outbounds`, `buildOutbounds`, `#tools`, `#packages`, `#install`, `#use`), and these:

| Parameter | Default | Meaning |
|---|---|---|
| `#free` | `false` | `true` selects the open-source tool in place of the common one: `devops.terraform`, `devops.vault` and `redis` of `dev.database` have one. |
| `#requires` | `[]` | Set by the preset, not by you: the presets that it needs. |

**Versions of tools.** Each tool that mise installs for a preset is in `#tools`, at `latest`. This is the one way to pin a version: set it on the preset that holds the tool.

```cue
sandbox: mise.#Sandbox & (preset.devops.kubernetes & {#tools: {kubectl: "1.33", helm: "3"}}).#use
```

- The key is the name in the "Tools" column of the tables below, for example `argocd`, `flux2`, `terraform` or `opentofu`.
- A pin also applies when another preset requires the preset.
- A key that is not a tool of the preset adds a tool with that name.
- An apk package has the version of Wolfi. `dev.database` has a `version` field for its packages.
- `#use` holds the `#use` of each required preset, and of the presets that those require. `#free` and `#install` go to them.
- Two presets that require the same preset merge. A preset that you also use by itself merges too.
- `#free` changes only the preset that you set it on and the presets that it requires. If you use a preset with `#free: true` and another one without, and both require the same preset with two tools, the image gets the two tools.

A preset opens no forge (but see `devops.terraform`): use the [forges](#forges). Your clusters, your chart repositories, your servers, your databases and your cloud region are yours: add them to `allowOutbound`.

### Operations presets

| Preset | Category | Tools (`#free: true`) | Requires | `outbounds` (run time) | `buildOutbounds` (besides the hosts that the library adds) |
|---|---|---|---|---|---|
| `devops.terraform` | Infrastructure as code | `terraform` (`opentofu`), `terragrunt` | | The hosts of `scm.github`, `release-assets.githubusercontent.com`, `registry.terraform.io`, `releases.hashicorp.com` (`registry.opentofu.org`) | `releases.hashicorp.com` (none) |
| `devops.pulumi` | Infrastructure as code | `pulumi` | | `api.pulumi.com`, `get.pulumi.com` | |
| `devops.ansible` | Infrastructure as code | ansible-core, `pypi:ansible-lint`, `pypi:molecule`; apk `yamllint` | Python | `galaxy.ansible.com` | |
| `devops.packer` | Infrastructure as code | `packer` | | | `releases.hashicorp.com` |
| `devops.kubernetes` | Kubernetes | `kubectl`, `kustomize`, `helm`, `k9s` | | | `dl.k8s.io`, `get.helm.sh` |
| `devops.argocd` | Kubernetes | `argocd` | `devops.kubernetes` | | |
| `devops.flux` | Kubernetes | `flux2` (the `flux` command) | `devops.kubernetes` | | |
| `devops.kind` | Kubernetes | `kind` | `devops.kubernetes` | | |
| `devops.minikube` | Kubernetes | `minikube` | `devops.kubernetes` | | |
| `devops.aws` | Cloud | `aws-cli`, `aws-sam-cli`, `s5cmd`, `rclone`, `aws-vault` | | `*.amazonaws.com` | `awscli.amazonaws.com` |
| `devops.gcp` | Cloud | `gcloud` | Python | `accounts.google.com`, `oauth2.googleapis.com` | `storage.googleapis.com`, `dl.google.com` |
| `devops.azure` | Cloud | `azure-cli` | Python | `login.microsoftonline.com`, `management.azure.com` | |
| `devops.vault` | Secrets | `vault` (`openbao`) | | | `releases.hashicorp.com` (none) |
| `devops.docker` | Containers | `docker-cli`, `docker-compose`, `lazydocker` | | | `download.docker.com` |
| `devops."github-actions"` | CI | `act`, `actionlint` | | | |

All hosts are on port 443. "Python" is `python` and `uv`, with the build hosts of [`lang.python`](#languages) and `pypi.org`, `files.pythonhosted.org`. It opens no host at run time: for that, add `lang.python.#use`.

- `devops.terraform` opens GitHub at run time, because providers come from there. GitHub accepts data from any account: see [Security model](security-model.md#known-limits).
- `devops.aws`: `*.amazonaws.com` is a wide rule. It opens every AWS API in every region, and also each bucket, load balancer and API gateway of other AWS customers under `amazonaws.com`. `aws sso login` also needs `*.awsapps.com`, which is not open. To narrow it, set the rule to `null` and add your endpoints.
- `devops.ansible`: the key of ansible-core in `#tools` is `pypi:ansible-core[uvx_args=--with jmespath --with passlib]`: it puts `jmespath` and `passlib` in the environment of ansible-core. The preset writes `/etc/ansible/ansible.cfg` (pipelining, connection reuse) and `/etc/ssh/ssh_config.d/50-ansible.conf` (connection reuse for all SSH of the sandbox). An `ansible.cfg` of your project replaces the first one. Pipelining needs a target with no `requiretty` in sudo. Molecule needs a driver, for example a container engine.
- `devops.docker`, `devops.kind` and `devops.minikube` install no container engine: set `#mise: containerEngine`. `docker-compose` is the command, not `docker compose`. That `kind` or `minikube` starts a cluster in a MicroVM is not known.
- Not available, because mise and Wolfi do not have them: Docker Buildx, Grafana Alloy, Mitogen and `awscurl`. `ansible-navigator` is not in the preset: it runs playbooks in containers.

**Test status.** On a linux/arm64 MicroVM (msb 0.8.7), mise installed the tools of these presets, with the two `#free` tools, when only the build hosts were open. Each command gave its version. `devops.ansible` was installed with the PyPI hosts, and `jmespath` and `passlib` loaded from the environment of ansible-core. With the run hosts of `devops.terraform` only, `tofu init` and `terraform init` downloaded providers from `hashicorp/random` and `gavinbunney/kubectl`. With the rule `*.amazonaws.com` in msb, HTTPS to AWS hosts of several depths and to `amazonaws.com` itself worked, and `example.com` did not. That la boiste gives msb a rule with the same effect is not known. The other run hosts were not tested. The two `ansible` files were not tested with a target. A `la-boiste build` with these presets, and linux/amd64, are not known.

### Development presets

```cue
sandbox: mise.#Sandbox & preset.dev.web.#use
```

A name with `-` needs quotes: `preset.dev."rust-native"`.

| Preset | Tools (mise) | apk packages | Language products | Hosts of its own: run | Hosts of its own: build |
|---|---|---|---|---|---|
| `dev.web` | | `chromium`, `font-liberation` | `lang.node.pnpm` | `cdn.playwright.dev`, `storage.googleapis.com` | None |
| `dev."rust-native"` | `cargo-nextest` | `build-base`, `clang`, `cmake`, `pkgconf`, `openssl-dev` | `lang.rust` | None | None |
| `dev.database` | `usql` | By database (see below) | | None | By database |
| `dev.api` | `jq`, `yq`, `grpcurl`, `evans`, `buf`, `protoc`, `hurl`, `k6`, `oha`, `spectral`, `mkcert`, `step`, `websocat`, `cloudflared` | `httpie`, `libxml2-2.13-2` (for `hurl`) | | None | None |

- A preset with a language product holds the `#use` of the product: its tools, hosts and variables. `#install` goes to it. `#requires` of another preset does not bring the language product.
- To pin the version of a language, set it on the preset: `(preset.dev.web & {#tools: node: "22"}).#use`.
- `dev.api` also has `curl`, which is in every managed image. It sets `NODE_EXTRA_CA_CERTS` to the CA of msb, for `spectral`. `bru`, `newman`, `redocly`, `openapi-generator` and `grpcui` are not in mise or Wolfi.
- `dev.api` and gRPC: the TLS filter of msb answers HTTP/1.1 on port 443, so gRPC on port 443 did not work (msb 0.8.7). gRPC on another port is not known.

#### Databases

`dev.database` installs `usql` only. Each database is a field that you set to `true` or to its options:

```cue
sandbox: mise.#Sandbox & (preset.dev.database & {
	postgresql: {version: "18"}
	mysql: {version: "9.7", server: true}
	sqlite: true
	redis: {free: true}
}).#use
```

| Field | Client that it installs | Options | Build host of its own |
|---|---|---|---|
| `postgresql` | apk `postgresql-client` (`psql`) | `version`, `server` | |
| `mysql` | apk `mysql-client` (`mysql`) | `version`, `server` | |
| `mariadb` | apk `mariadb-client` (`mariadb`) | `version`, `server` | |
| `redis` | mise `redis` (`redis-cli`, with the server); with `free: true` or `#free: true`, apk `valkey-cli` | `free`, `version`, `server` (Valkey only) | `conda.anaconda.org` (not with `free`) |
| `sqlite` | apk `sqlite` (`sqlite3`) | | |
| `mongodb` | mise `mongosh` | `version` (of `mongosh`, not of the server) | |
| `duckdb` | mise `duckdb` | `version` | |
| `cockroachdb` | mise `cockroach` (`cockroach sql`; the binary holds the server) | `version` | `binaries.cockroachdb.com` |
| `clickhouse` | apk `clickhouse` (`clickhouse client`; the binary holds the server) | `version` | |
| `cassandra` | apk `cassandra-5.0` (`cqlsh`; holds the server) | `version` | |
| `neo4j` | apk `neo4j-2026.07` (`cypher-shell`; holds the server and a JDK) | `version` | |

- Without `version`, you get the newest version of Wolfi or mise. `cassandra` and `neo4j` have no such package: the preset holds their version. A `version` is the suffix of the Wolfi package (`"18"` is `postgresql-18-client`), or the version of the mise tool.
- `server: true` also installs the server. Nothing starts it, and the preset runs no daemon. The MySQL and MariaDB servers together are not known.
- Elasticsearch and OpenSearch have no field: their API is HTTP, and `curl` is in every managed image.
- Not available: SQL Server (`sqlcmd`) and InfluxDB (no CLI in mise or Wolfi), and Oracle (`sqlplus`: its licence does not allow a free install).
- The preset opens no database server. Add yours to `allowOutbound`: see [Network reference](sandbox/network-reference.md#strict-mode).

**Test status.** On a MicroVM with a closed network (msb 0.8.7, arm64), the packages and the tools of `dev.database` and `dev.api` were installed with their build hosts only. The clients without `version` gave their version. Of the packages with a `version`, only `cassandra-5.0` and `neo4j-2026.07` were installed in this way. No client connected to a server. Without the CA variables of msb, `curl`, `httpie`, `hurl`, `k6`, `oha`, `step` and `websocat` made an HTTPS request through the TLS filter, and `spectral` needed `NODE_EXTRA_CA_CERTS`. The other tools of `dev.api` made no HTTPS request that proves it. `dev.web`: with the run hosts, `playwright install chromium` and a page in it worked (firefox and WebKit are not known). A build of the image with la boiste was not run. amd64 is not known.

### Add a preset

To add a preset, add a field to the `dev` struct (`dev.cue`), or to the `devops` struct in the file of its category (`devops_<category>.cue`):

```cue
devops: example: #Preset & {
	#free: _
	#tools: {
		if #free {opentofu: *"latest" | string}
		if !#free {terraform: *"latest" | string}
	}
	buildOutbounds: {"releases.hashicorp.com:443": true}
}
```

`#requires: [kubernetes]` names the presets that it needs. `#caEnv` holds the variables that make a tool trust the CA of msb (see `lang.#msbCA`). The package `hosts` reads `outbounds` and `buildOutbounds` of each preset.

## The package mise

Package `la-boiste.dev/boiste/mise`, prefix `mise`. Source files: `mise/image.cue` (the function) and `mise/catalog.cue` (the data: the pinned mise release, the container engines and the build hosts). The install data of a harness is in its product (`agentic`), and the hosts of the products are in the package `hosts`.

La boiste (the CLI) does not know what an image contains. `mise.#Sandbox` is a definition that writes the Dockerfile of the managed image, the closed network of its build, and the sandbox fields that the image needs. You unify it into `sandbox` with the `#use` of the products, and you set the image options in `#mise`:

```cue
sandbox: mise.#Sandbox & P1.#use & P2.#use & {
	#mise: {shell: "zsh", packages: {jq: true}}
}
```

CUE has no dynamic scope: a function that you call inside `sandbox` cannot see what the other values of `sandbox` hold. So the library does not give a function to call. `mise.#Sandbox` is a value that holds `#mise` and reads it: every `#use` and your own `#mise` add to the same field, CUE merges them, and the image is written from the whole. `mise.#Image` is the function that `mise.#Sandbox` calls (`mise.#Image & #mise`, and its `out` is the result). Use it in a test or to read the result of an input alone.

The Dockerfile is written to be read: a title for each part, comments, and one package or one command on each line. To read it, run `la-boiste plan --all`.

### Inputs

The inputs are the fields of `#mise`. Every input has a value. A set is empty and an optional value is `null` when you give nothing.

| Input | Type | Default | Meaning |
|---|---|---|---|
| `harness` | Map of a name to `{npm, cmds}`: `npm` is a list of npm packages, `cmds` a list of shell commands (run after npm) | Empty | The agent CLIs to install. The `#use` of an `agentic` product adds its entry: write it by hand only for a CLI that has no product. |
| `shell` | `"zsh"`, `"bash"` or `"fish"` | `"zsh"` | The login shell of `agent`. |
| `containerEngine` | `null`, `"docker"` or `"podman"` | `null` | The container engine in the image. |
| `tools` | Map of a tool to a version | Empty | The tools that mise installs. |
| `packages` | Set of apk package names | Empty | The system packages. A `node` in `tools` needs `libatomic: true`. The Node.js products add it. |
| `aliases` | Map of an alias to a command | Empty | The shell aliases. |
| `dotfiles` | `null`, or `{repository, ref}` | `null` | A repository of dotfiles. `ref` is `"main"` by default. `dotfiles` excludes `tools` and `aliases`: the repository brings them. |
| `prompt` | `bool` | `true` | A prompt `user@host folder $` in the shell of the sandbox. See [Prompt](sandbox/reference.md#prompt). |
| `motd` | `bool` | `true` | A message in a new terminal when a tool or an agent CLI has an update. See [Login message](sandbox/reference.md#login-message). |
| `git` | `null`, or `{name, email, sign}` | `null` | The Git identity. `sign` is a public key as text, or a source of the Host (`from: {env \| command \| file}`). |
| `knownHosts` | Map of a domain to `"auto"` or `"type key"` | Empty | The SSH host keys to trust. Joins with the `knownHosts` that a forge adds with `#ssh: true`. |
| `buildOutbound` | Set of `host:port` rules | Empty | More hosts for the build, for a tool that mise installs from another source. The products add the hosts of their tools here. A rule set to `false` is not a deny rule in a build: it only leaves the host out of the list. To remove a host of the library, set it to `null` in `image.build.allowOutbound`. |
| `buildSecrets` | Map of a name to `{from: env: "NAME"}` | Empty | The secrets of the build. Same field as `image.build.secrets`. They are mounted as environment variables in the `mise install` step. |

The library refuses a value with another shape than the one the Dockerfile text needs (for example a control character in a package name).

### Result of the image

`mise.#Sandbox` writes these fields of `sandbox`:

| Field of `sandbox` | Content |
|---|---|
| `image.from.dockerfile.inline` | The Dockerfile. |
| `image.build.allowOutbound` | The closed build network. It holds the hosts of the base image, the hosts of mise when `tools` or `dotfiles` is set, the hosts of npm when a harness needs them, the hosts of `buildOutbound` and the host of an `https` dotfiles repository. The builder adds the Alpine mirrors itself. |
| `image.build.secrets` | `buildSecrets`, when it is not empty. |
| `containerEngine`, `provision` | The engine that the CLI wires to the registry proxy, and the step that starts it (`docker-start` or `podman-prepare`). |
| `knownHosts` | The `knownHosts` input, when it is not empty. |
| `files."/etc/gitconfig"` | The Git identity, when `git` is set. The key of `sign` goes in as `{{key}}`. |
| `sshAgent.key` | The key of `git.sign`, when it is set. |

The image does not hold the Git identity and the known hosts: the CLI writes them at each start, so a change does not rebuild the image. See [Sandbox fields written at each start](sandbox/reference.md#sandbox-fields-written-at-each-start).

Your own `image.build.allowOutbound` merges with the one of the library (`&`). To use the final list in another place, for example the build of an MCP server, write `sandbox.image.build.allowOutbound`.

### The products

A product adds its part of the image to `#mise` in its `#use`: a harness, tools, build hosts. You write nothing for it:

```cue
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(lang.node & {#version: "22"}).#use
```

`#install: false` on a product leaves its part out.

The build hosts are data of the library (`mise.#buildHosts`: `base`, `tools`, `npm`). You do not join them: the build network of `sandbox` holds the ones that the content needs. Use `plan` to read the result. A tool from GitHub releases, for example `gh`, `uv` or `ripgrep`, needs the `base` and `tools` hosts only (verified). mise installs `python` from the precompiled builds of `astral-sh/python-build-standalone` on GitHub ([mise documentation](https://mise.jdx.dev/lang/python.html)), so it needs the same hosts: a closed build with `python` is not known. A tool from a different source needs its own hosts: `plan` does not add them for a tool in `tools`. To find the source of a tool, read its entry in the [mise registry](https://mise.jdx.dev/registry.html) (for example `neovim` or `tmux`). The builder adds the Alpine mirrors `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org` itself, on all ports. They are not in the list, and `la-boiste plan` does not show them. Before that, msb pulls the image of the builder, `alpine:3.21`, on the Host, outside the build list. The registry hosts of this pull are not known. See [Builder](sandbox/reference.md#builder).

A harness that installs from npm already brings Node.js 24 and `npm`. Add `node` to `tools` only for another version. See [Image](sandbox/reference.md#image).

### Tested

Tested on a real MicroVM (msb 0.8.5, 2026-12-23): a managed image built with BuildKit on a closed build network (Node.js with mise, the `claude` harness, a Git identity, Podman) from this library. In the started sandbox, these worked: the tools and the shell activation (the mise shim for `node`, `claude`, the Podman wrapper, `NODE_EXTRA_CA_CERTS`), `/etc/gitconfig` with the signing key, `/etc/ssh/ssh_known_hosts`, the step `podman-prepare` (tmpfs on the storage of containers) and `podman --version`. A Java image with Maven: `mvn dependency:get` failed before the step `java-ca` and worked after it, and the step is idempotent (run twice). 24 golden Dockerfiles check the output of the library (`internal/config/testdata/mise-golden`).

Not run: the Docker variant on a real build, the signing test `TestVMSigning` (it needs the `lbguest` binary), and the registry proxy wiring end to end after this change.

The Dockerfile of the library is the same for `mise.#Sandbox` and for `mise.#Image`: the 24 golden files did not change when `mise.#Sandbox` was added. The build and the start of a sandbox through `mise.#Sandbox` and the `#use` of products: see [Verification](verification.md).

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "build"
volumes: claude: {kind: "dir"}
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
{
	#mise: tools: node: "22"
	#mise: packages: libatomic: true
}
```

## The package hosts

Package `la-boiste.dev/boiste/mise/hosts`, source file `mise/hosts/hosts.cue`. It lists the outbound hosts of all products in one place. It reads them from the products: each product keeps its hosts in its own file, and `#use` opens them (see `outbounds` in [Patterns](#patterns)). Do not import it in a Boistefile: read `outbounds` of the product.

| Field | Content |
|---|---|
| `agentic.<harness>` | The hosts of the service of a harness. |
| `agenticBuild.<harness>` | The hosts of the install of a harness in the build. |
| `lang.<tool>.run`, `lang.<tool>.build` | The hosts of a package manager at run time, and of the build of an image that installs the tool with mise. |
| `preset.<category>.<name>.run`, `.build` | The hosts of a preset, without the ones of the presets that it requires. |
| `scm.<forge>.https`, `scm.<forge>.ssh` | The hosts of git over HTTPS, and of git over SSH. |

## Functions of the package boiste

Package `la-boiste.dev/boiste`, prefix `boiste`. It holds two functions and the type of the registries (`#Registries`, see [Languages](#languages)).

### `#IsPublic`

`(boiste.#IsPublic & {#rules: allowOutbound}).out` is `true` when the rules hold `"@public": true`.

### `#OnPort`

Source file: `boiste.cue`. Limits each host to one port.

| Parameter | Type | Required |
|---|---|---|
| `#port` | `int`, from 1 to 65535 | Yes |
| `#hosts` | list of `string` | Yes |

Result: `out` is the set of `"<host>:<port>"`.

```cue
import "la-boiste.dev/boiste"

name: "onport"
sandbox: {
	image: from: "ghcr.io/example/agent:1"
	allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["files.pythonhosted.org", "pypi.org"]}).out
}
```

### `#OnPorts`

Source file: `boiste.cue`. Opens each port of a list on each host.

| Parameter | Type | Required |
|---|---|---|
| `#ports` | list of `int`, each from 1 to 65535. The list must not be empty. | Yes |
| `#hosts` | list of `string` | Yes |

Result: `out` is the set of `"<host>:<port>"`. The order is the order of the hosts, then, for each host, the order of the ports.

```cue
import "la-boiste.dev/boiste"

name: "onports"
sandbox: {
	image: from: "ghcr.io/example/agent:1"
	allowOutbound: (boiste.#OnPorts & {#ports: [22, 443], #hosts: ["git.example.com"]}).out
}
```

`out` is `{"git.example.com:22": true, "git.example.com:443": true}`.

## Schema rules that affect helpers

- A rule of `allowOutbound` has the form `domain[:port][/udp]`. A domain can start with `*.`. What a rule without a port opens is in [Rules](sandbox/network-reference.md#rules).
- A volume that `#use` mounts must exist in `volumes`.
- A rule of `allowOutbound` is `true`, `false` or `null`. `null` removes a rule that a product opened. `false` denies it, and a deny rule wins over every allow rule. A `sendTo` host must be open: a rule set to `false` or `null` does not open it.
- A mount path must not be one of the paths that the schema reserves.
- `harness` of `#mise` is a map. Each key is the name of a harness, and each value is its install data (`npm`, `cmds`). Use the `#use` of the `agentic` product: it writes the entry.

See [About the configuration](configuration.md) and [Sandbox reference](sandbox/reference.md#storage).
