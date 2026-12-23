# Reference of the boiste library

This document lists every name of the CUE packages `la-boiste.dev/boiste`, `la-boiste.dev/boiste/mise`, `la-boiste.dev/boiste/agentic`, `la-boiste.dev/boiste/scm` and `la-boiste.dev/boiste/lang`. The terms are in the [Glossary](glossary.md). The sources are in [`internal/config/boiste`](../internal/config/boiste). Each forge and each harness has one file: `scm/<forge>.cue`, `agentic/<harness>.cue`. `boiste.cue` holds `#OnPort` and `#OnPorts`. `mise/` holds the managed image.

The hosts, the ports and the paths of the forges and the harnesses come from the documentation of each product. The source files keep the URL of each one.

> **In short.** Five packages, one import each. `mise` has `mise.#Image`: the managed image. You write `(mise.#Image & {...}).out` in `sandbox`, and `.out` holds the Dockerfile, the closed build network and the sandbox fields that the image needs. The CLI does not know what an image holds: the library does. `scm` has the Git forges: `scm.<forge>.outbounds` and `scm.<forge>.knownHosts`. `agentic` has the harnesses: `agentic.<harness>.outbounds`, and `agentic.<harness>.#use` keeps the state of an agent CLI in a volume (read `.out`) and gives `#mise`: the inputs of `mise.#Image` that install it. `lang` has the programming languages: `lang.<language>.outbounds`, `lang.<language>.buildOutbounds`, and `lang.<language>.#use` can set a registry of your own (read `.out`) and gives `#mise`: the tools to install with mise and their build hosts. `boiste` has `#OnPort` and `#OnPorts`. `outbounds` is a set of `host:port` rules for `allowOutbound`. Each helper opens network access: read `la-boiste plan`.

## Import

Import the packages that the file uses. Do not import a package that no field uses: `check` reports `imported and not used`.

| Import | Prefix | Content | Section |
|---|---|---|---|
| `la-boiste.dev/boiste/scm` | `scm` | Git forges: `github`, `gitlab`, `bitbucket`, `codeberg`, `azuredevops`, `sourcehut` | [Forges](#forges) |
| `la-boiste.dev/boiste/agentic` | `agentic` | Harnesses: `claude`, `codex`, `gemini`, `copilot`, `qwen`, `opencode`, `goose` | [Harnesses](#harnesses) |
| `la-boiste.dev/boiste/lang` | `lang` | Languages: `node` (`pnpm`, `yarn`, `bun`), `python` (`uv`, `poetry`), `go`, `rust`, `java` (`maven`, `gradle`) | [Languages](#languages) |
| `la-boiste.dev/boiste/mise` | `mise` | The managed image: `#Image` | [The package mise](#the-package-mise) |
| `la-boiste.dev/boiste` | `boiste` | `#OnPort`, `#OnPorts` | [Functions](#functions-of-the-package-boiste) |

```cue
import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/scm"
)
```

- Each package is plain CUE. It makes no network access and no access to the Host.
- The CLI embeds the packages. No file to copy.
- A `cue.mod` folder above the Boistefile does not change the import. The module name `la-boiste.dev` is only an import name. The CLI contacts no domain to get a package.
- The old names `boiste.claude` and `boiste.github` do not exist any more: see [Upgrade to 0.1.0](configuration.md#upgrade-to-010).

## Patterns

A product is a field of its package: `scm.<forge>`, `agentic.<harness>`. `mise.#Image` is the managed image. A product holds some of these names:

| Name | Kind | Use |
|---|---|---|
| `scm.<forge>.outbounds`, `agentic.<harness>.outbounds` | Set of `host:port` rules | Join sets with `&` in `allowOutbound`. |
| `scm.<forge>.knownHosts` | Map of one domain to `"auto"` | Unify maps with `&` in `knownHosts` (of the sandbox, or an input of `mise.#Image`). |
| `agentic.<harness>.#use`, `lang.<language>.#use` | Function | `out` keeps the state in volumes and sets `env`. `#mise` holds the inputs of `mise.#Image` for the managed image. |

### Functions

A function is a definition. Its parameters start with `#`. Its result is the field `out`. A product that adds to the managed image also has `#mise`.

```cue
_x: agentic.<harness>.#use & {#state: volumes.<name>}   // hidden field: the product
_x.out                                                  // embed in sandbox
(mise.#Image & _x.#mise & {...}).out                    // the managed image
```

Rules:

- Keep the call in a hidden field (a name that starts with `_`), then embed `_x.out` in a struct, for example `sandbox`. `#mise` and `out` come from the same call.
- To get only `out`, you can also write the call in parentheses and read `.out`: `(agentic.<harness>.#use & {...}).out`. Do this only when you have no managed image.
- Each call is independent. One `sandbox` can embed several calls. The `env` and the `mounts` of the calls merge. Join the `#mise` of the calls with `&`: `mise.#Image & _a.#mise & _b.#mise`.
- Without `.out`, the struct holds the parameters: CUE reports `out: field not allowed`.

```cue
import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/scm"
)

name: "patterns"
volumes: claude: {kind: "dir"}
sandbox: {
	knownHosts: scm.github.knownHosts & scm.gitlab.knownHosts
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_claude.out
	(mise.#Image & _claude.#mise).out
	allowOutbound: agentic.claude.outbounds & {"github.com:443": true, "api.github.com:443": true}
}
```

A helper opens network access: read `la-boiste plan` to see the final list of rules. Many hosts of the helpers let any third party keep data with an account of its own. See [Hosts of the helpers that any third party can use](security-model.md#hosts-of-the-helpers-that-any-third-party-can-use).

## Forges

Package `la-boiste.dev/boiste/scm`, prefix `scm`. Each forge has `outbounds`. The source file of a forge is `scm/<forge>.cue`. A forge with a source of host keys also has `knownHosts`. The port 22 rule of a forge is for git over SSH. A domain rule on port 22 turns the strict mode of the filter off, and `check` says so (see [Strict mode](sandbox/network-reference.md#strict-mode)). For a push over SSH, see [Push the commit](sandbox/how-to-sign-commits.md#push-the-commit). `scm.github.outbounds` holds `github.com:22`, so a set with it turns strict mode off. To keep strict mode on, use HTTPS only: write `{"github.com:443": true, "api.github.com:443": true}`. To open port 443 only for another forge, write the hosts with `#OnPort`, for example `(boiste.#OnPort & {#port: 443, #hosts: ["gitlab.com"]}).out`.

With `"auto"` in `knownHosts`, the CLI reads the host keys from a source that the forge gives over HTTPS. It records them in `Boistefile.lock`. `azuredevops` has no `knownHosts`: its keys come from a scan of its SSH server (trust on first use).

| Product | `outbounds` | `knownHosts` | Source |
|---|---|---|---|
| `github` | `github.com:443`, `api.github.com:443`, `github.com:22` | `{"github.com": "auto"}` | None in the source |
| `gitlab` | `gitlab.com:443`, `gitlab.com:22` | `{"gitlab.com": "auto"}` | `docs.gitlab.com/user/gitlab_com/` |
| `bitbucket` | `bitbucket.org:443`, `api.bitbucket.org:443`, `bitbucket.org:22` | `{"bitbucket.org": "auto"}` | `support.atlassian.com/bitbucket-cloud/docs/what-are-the-bitbucket-cloud-ip-addresses-i-should-use-to-configure-my-corporate-firewall/` |
| `codeberg` | `codeberg.org:443`, `codeberg.org:22` | `{"codeberg.org": "auto"}` | `docs.codeberg.org/security/ssh-fingerprint/` |
| `azuredevops` | `dev.azure.com:443`, `ssh.dev.azure.com:22` | None | `learn.microsoft.com/en-us/azure/devops/organizations/security/allow-list-ip-url` |
| `sourcehut` | `git.sr.ht:443`, `git.sr.ht:22` | `{"git.sr.ht": "auto"}` | `man.sr.ht/git.sr.ht/` |

```cue
import "la-boiste.dev/boiste/scm"

name: "forges"
sandbox: {
	image: from: "ghcr.io/example/agent:1"
	knownHosts: scm.github.knownHosts & scm.codeberg.knownHosts
	allowOutbound: scm.github.outbounds & scm.codeberg.outbounds & scm.azuredevops.outbounds
}
```

## Harnesses

Package `la-boiste.dev/boiste/agentic`, prefix `agentic`. Each harness of the catalog has one product with the same name, except `auggie`. The name is also a key of the set `harness` of `mise.#Image`.

- `outbounds` holds the hosts of the service of the harness. Add it to `allowOutbound`.
- `#use` configures the harness in the sandbox. It keeps the sign-in, the settings and the history of the harness in volumes, after a rebuild. Its `#mise` adds the name to the set `harness` of `mise.#Image`: that installs the harness in the managed image.
- `#use` adds no host. Add the `outbounds` to `allowOutbound` yourself.
- Give each harness its own volume. Two harnesses on one volume share one folder: `check` accepts it, but nothing is tested.
- The sign-in of a harness opens a URL in the browser of the Host. The commands for Claude Code and Codex, and the API key mode, are in [Sign-in of an agent CLI](sandbox/secrets.md#sign-in-of-an-agent-cli).

`auggie` has no product. Add it to the set yourself: `mise.#Image & {harness: {auggie: true}}`. To keep its state, add the mount yourself: `mounts: "/home/agent/.augment": volumes.auggie`.

Parameters of `#use`:

| Parameter | Type | Required | Meaning |
|---|---|---|---|
| `#state` | A volume of `volumes` | Yes | Keeps what the harness writes: sign-in, history, data |
| `#config` | A volume of `volumes` | Yes, for `opencode` and `goose` only | Keeps the settings folder, which is apart from the data folder |
| `#install` | `bool`. Default: `true` | No | `true`: `#mise` adds the harness to `mise.#Image`. `false`: `#mise` is empty. |

Result: `out` holds `mounts` and `env` where the product gives a variable. `#mise` holds `harness: {<name>: true}` when `#install` is `true`. The fields are open: other fields can be added in the future.

A sandbox with a Dockerfile image or a reference image has no `mise.#Image`: do not join `#mise`, and install the harness in that image yourself. `#install: false` makes `#mise` empty, for an image of your own that you join with `mise.#Image` for the other content.

```cue
import "la-boiste.dev/boiste/agentic"

name: "own-image"
volumes: claude: {kind: "dir"}
sandbox: {
	(agentic.claude.#use & {#state: volumes.claude}).out
	image: from: "ghcr.io/example/agent:1"
}
```

See also the [harness table of the sandbox reference](sandbox/reference.md#harness-catalog). Each example below is a complete Boistefile.

### `claude`

Claude Code. Source file: `agentic/claude.cue`.

| Field | Value |
|---|---|
| `outbounds` | `api.anthropic.com:443`, `claude.ai:443`, `platform.claude.com:443` |
| `#use` parameters | `#state` |
| `out.env` | `CLAUDE_CONFIG_DIR=/home/agent/.claude` |
| `out.mounts` | `/home/agent/.claude`: `#state` |
| `#mise` | `harness: claude: true` |
| Files in the volumes | Sign-in, settings, history. |
| Sources | None in the source |

```cue
import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "claude"
volumes: claude: {kind: "dir"}
sandbox: {
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_claude.out
	(mise.#Image & _claude.#mise).out
	allowOutbound: agentic.claude.outbounds
}
```

### `codex`

Codex. Source file: `agentic/codex.cue`.

| Field | Value |
|---|---|
| `outbounds` | `api.openai.com:443`, `auth.openai.com:443`, `chatgpt.com:443` |
| `#use` parameters | `#state` |
| `out.env` | `CODEX_HOME=/home/agent/.codex` |
| `out.mounts` | `/home/agent/.codex`: `#state` |
| `#mise` | `harness: codex: true` |
| Files in the volumes | `auth.json`, `config.toml`, `history.jsonl`. |
| Sources | `help.openai.com/en/articles/9247338`, `learn.chatgpt.com/docs/config-file/config-advanced` |

- `outbounds` covers the API, the sign-in with ChatGPT and the model stream of a ChatGPT plan (`wss://chatgpt.com`).
- Sign-in with no browser in the sandbox: `codex login --device-auth`, or a forwarded callback port, or an API key. Not verified. See [Sign-in of an agent CLI](sandbox/secrets.md#sign-in-of-an-agent-cli).

```cue
import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "codex"
volumes: codex: {kind: "dir"}
sandbox: {
	_codex: agentic.codex.#use & {#state: volumes.codex}
	_codex.out
	(mise.#Image & _codex.#mise).out
	allowOutbound: agentic.codex.outbounds
}
```

### `gemini`

Gemini CLI. Source file: `agentic/gemini.cue`.

| Field | Value |
|---|---|
| `outbounds` | `generativelanguage.googleapis.com:443`, `cloudcode-pa.googleapis.com:443`, `oauth2.googleapis.com:443` |
| `#use` parameters | `#state` |
| `out.env` | None |
| `out.mounts` | `/home/agent/.gemini`: `#state` |
| `#mise` | `harness: gemini: true` |
| Files in the volumes | `settings.json`, the Google sign-in, history. |
| Sources | `aistudio.google.com/api-reference`, `developers.google.com/gemini-code-assist/docs/network-access`, `geminicli.com/docs/reference/configuration` |

- `outbounds` covers the Gemini API (API key), Gemini Code Assist (sign-in with Google) and the token endpoint. The sign-in page opens in the browser of the Host.

```cue
import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "gemini"
volumes: gemini: {kind: "dir"}
sandbox: {
	_gemini: agentic.gemini.#use & {#state: volumes.gemini}
	_gemini.out
	(mise.#Image & _gemini.#mise).out
	allowOutbound: agentic.gemini.outbounds
}
```

### `copilot`

GitHub Copilot CLI. Source file: `agentic/copilot.cue`.

| Field | Value |
|---|---|
| `outbounds` | `*.githubcopilot.com:443`, `github.com:443`, `api.github.com:443` |
| `#use` parameters | `#state` |
| `out.env` | `COPILOT_HOME=/home/agent/.copilot` |
| `out.mounts` | `/home/agent/.copilot`: `#state` |
| `#mise` | `harness: copilot: true` |
| Files in the volumes | `config.json` (sign-in), `session-state`, `command-history-state`. |
| Sources | `docs.github.com/en/copilot/reference/allowlist-reference`, `docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference` |

- `outbounds` covers the Copilot API and the GitHub sign-in.

```cue
import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "copilot"
volumes: copilot: {kind: "dir"}
sandbox: {
	_copilot: agentic.copilot.#use & {#state: volumes.copilot}
	_copilot.out
	(mise.#Image & _copilot.#mise).out
	allowOutbound: agentic.copilot.outbounds
}
```

### `qwen`

Qwen Code. Source file: `agentic/qwen.cue`.

| Field | Value |
|---|---|
| `outbounds` | `chat.qwen.ai:443`, `dashscope.aliyuncs.com:443` |
| `#use` parameters | `#state` |
| `out.env` | None |
| `out.mounts` | `/home/agent/.qwen`: `#state` |
| `#mise` | `harness: qwen: true` |
| Files in the volumes | `settings.json`, session backups. |
| Sources | `qwenlm.github.io/qwen-code-docs/en/users/configuration/auth/`, `qwenlm.github.io/qwen-code-docs/en/users/configuration/settings/` |

- `outbounds` does not list the API host of the Qwen OAuth plan. The documentation does not give it.
- The documentation does not give the file of the sign-in.

```cue
import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "qwen"
volumes: qwen: {kind: "dir"}
sandbox: {
	_qwen: agentic.qwen.#use & {#state: volumes.qwen}
	_qwen.out
	(mise.#Image & _qwen.#mise).out
	allowOutbound: agentic.qwen.outbounds
}
```

### `opencode`

OpenCode. Source file: `agentic/opencode.cue`.

| Field | Value |
|---|---|
| `outbounds` | `opencode.ai:443` |
| `#use` parameters | `#state`, `#config` |
| `out.env` | None |
| `out.mounts` | `/home/agent/.local/share/opencode`: `#state`; `/home/agent/.config/opencode`: `#config` |
| `#mise` | `harness: opencode: true` |
| Files in the volumes | Data: database, logs. Settings: `opencode.json`. |
| Sources | `opencode.ai/docs/zen/`, `opencode.ai/docs/troubleshooting/`, `opencode.ai/docs/config/` |

- `outbounds` covers the OpenCode Console endpoints. It does not cover a provider of your own. Add the `outbounds` of that provider, for example `agentic.claude.outbounds`.
- The documentation does not give the file of the sign-in.

```cue
import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "opencode"
volumes: {
	opencode:        {kind: "dir"}
	"opencode-conf": {kind: "dir"}
}
sandbox: {
	_opencode: agentic.opencode.#use & {#state: volumes.opencode, #config: volumes["opencode-conf"]}
	_opencode.out
	(mise.#Image & _opencode.#mise).out
	allowOutbound: agentic.opencode.outbounds
}
```

### `goose`

goose. Source file: `agentic/goose.cue`.

| Field | Value |
|---|---|
| `outbounds` | None |
| `#use` parameters | `#state`, `#config` |
| `out.env` | None |
| `out.mounts` | `/home/agent/.local/share/goose`: `#state`; `/home/agent/.config/goose`: `#config` |
| `#mise` | `harness: goose: true` |
| Files in the volumes | Data: `sessions.db`, logs. Settings: `config.yaml`, `secrets.yaml`. |
| Sources | `goose-docs.ai/docs/guides/config-files`, `goose-docs.ai/docs/guides/sessions/session-management` |

- No `outbounds` field. goose uses the provider that you select. Add the `outbounds` of that provider.

```cue
import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "goose"
volumes: {
	goose:        {kind: "dir"}
	"goose-conf": {kind: "dir"}
}
sandbox: {
	_goose: agentic.goose.#use & {#state: volumes.goose, #config: volumes["goose-conf"]}
	_goose.out
	(mise.#Image & _goose.#mise).out
}
```

### Several harnesses

The set `harness` of the managed image of this sandbox is `{claude: true, codex: true}`.

```cue
import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "two"
volumes: {
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}
sandbox: {
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_codex: agentic.codex.#use & {#state: volumes.codex}
	_claude.out
	_codex.out
	(mise.#Image & _claude.#mise & _codex.#mise).out
	allowOutbound: agentic.claude.outbounds & agentic.codex.outbounds
}
```

## Languages

Package `la-boiste.dev/boiste/lang`, prefix `lang`. Each language is a product. A tool of a language (`pnpm`, `uv`, `maven`...) is a field of the product, with the same names as the product. Source files: `lang/<language>.cue`; `lang/use.cue` holds the function that all products share.

The lists of `outbounds` and `buildOutbounds` come from tests on a MicroVM with a closed network (msb 0.8.5, 2026-12-23). Use a helper only for what you need, and read `la-boiste check` and `la-boiste plan`.

| Product | `#mise` holds the tools (`tools` of `mise.#Image`) | Extra parameter | `#version` default | Variable of `#registry` |
|---|---|---|---|---|
| `lang.node` | `node` | | `"lts"` | `NPM_CONFIG_REGISTRY` |
| `lang.node.pnpm` | `node`, `pnpm` | `#pnpm` | `"lts"` | `NPM_CONFIG_REGISTRY` |
| `lang.node.yarn` | `node`, `yarn` | `#yarn` | `"lts"` | `YARN_NPM_REGISTRY_SERVER` |
| `lang.node.bun` | `bun` | | `"latest"` | `BUN_CONFIG_REGISTRY` |
| `lang.python` | `python` | | `"3.13"` | `PIP_INDEX_URL` |
| `lang.python.uv` | `python`, `uv` | `#uv` | `"3.13"` | `UV_DEFAULT_INDEX` |
| `lang.python.poetry` | `python`, `poetry` | `#poetry` | `"3.13"` | None |
| `lang.go` | `go` | | `"latest"` | `GOPROXY` |
| `lang.rust` | `rust` | | `"stable"` | None |
| `lang.java.maven` | `java`, `maven` | `#maven` | `"21"` | None |
| `lang.java.gradle` | `java`, `gradle` | `#gradle` | `"21"` | None |

The extra parameter defaults to `"latest"`. Poetry, Rust, Maven and Gradle read their repositories from the files of the project: they have no `#registry`.

### Parameters

| Parameter | Type | Default | Use |
|---|---|---|---|
| `#version` | `string` | See the table | Version of the language. |
| `#pnpm`, `#yarn`, `#uv`, `#poetry`, `#maven`, `#gradle` | `string` | `"latest"` | Version of the extra tool. |
| `#install` | `bool` | `true` | `false`: `#mise` has no `tools` and no `buildOutbound`. Use it for an image that has `dotfiles` (`dotfiles` and `tools` cannot be set together). |
| `#registry` | `boiste.#Registry` or `null` | `null` | A registry of your own: `{url: "...", host: "...", token: ...}`. `url` is what the tool reads. `host` is the domain of that URL. `token` is optional: a source on the Host (`env: "NAME"`, `command: "..."` or `file: "..."`, as `from` of a secret). |

### Result

`out` is a struct to embed in `sandbox`. `#mise` is the part for `mise.#Image`:

- `#mise.tools` holds the tools, and `#mise.buildOutbound` holds the build hosts of the tools (the table below). Two calls merge. The same tool with two versions is an error that CUE reports.
- With a language that has a `provision` step, `out.provision` holds it. `lang.java.maven` and `lang.java.gradle` declare the step `java-ca` (optional): it makes the JDKs of mise trust the CA of msb at each start.
- With `#registry`, `env` holds the variable of the table with the `url`, and `allowOutbound` holds `<host>:443`.
- With `#registry.token`, `secrets` also holds the variable of the table "Variable of `token`", with `from` set to the token and `sendTo` set to the `host`. The MicroVM holds a placeholder. msb puts the token in the headers of the requests to the `host` only. Yarn gets `YARN_NPM_ALWAYS_AUTH: "true"` in `env` too: without it, Yarn sends no token on a read request.
- `token` is an error for `node`, `node.pnpm`, `python`, `python.uv` and `go`. npm reads its token from `npm_config_//<host>/:_authToken` (a name that a secret cannot have) or from a `.npmrc` file, which a helper cannot write. pip, uv and Go take credentials in the URL as basic auth, and msb does not replace a placeholder inside a base64 header.

| Product | Variable of `token` | Header that the tool sends |
|---|---|---|
| `node.bun` | `BUN_CONFIG_TOKEN` | `Authorization: Bearer <token>` |
| `node.yarn` | `YARN_NPM_AUTH_TOKEN` | `Authorization: Bearer <token>` |

The helper adds no host to `allowOutbound`. Add `outbounds` yourself. `outbounds` is a set of `host:port` rules of the tool at run time, for `allowOutbound`. `buildOutbounds` is the set of hosts of the image build that installs the tool with mise. `#mise` puts it in `buildOutbound` of `mise.#Image`: do not add it yourself. The library adds the hosts of the base image, and the hosts of mise when the image installs tools (see [The package mise](#the-package-mise)). Each tool has its own sets (`lang.node.pnpm.outbounds`, `lang.python.uv.buildOutbounds`, `lang.java.maven.buildOutbounds`...); the table below lists them.

| Product | `outbounds` (run time) | `buildOutbounds` (besides the hosts that the library adds) |
|---|---|---|
| `node` | `registry.npmjs.org` | `nodejs.org` |
| `node.pnpm` | `registry.npmjs.org` | `nodejs.org`, `mise-versions.jdx.dev`, `tuf-repo-cdn.sigstore.dev` |
| `node.yarn` | `registry.npmjs.org`, `registry.yarnpkg.com` (the default registry of Yarn) | `nodejs.org`, `repo.yarnpkg.com` |
| `node.bun` | `registry.npmjs.org` | `mise-versions.jdx.dev` |
| `python`, `python.uv` | `pypi.org`, `files.pythonhosted.org` | `mise-versions.jdx.dev`, `tuf-repo-cdn.sigstore.dev` |
| `python.poetry` | The same as `python` | The same as `python`, and `install.python-poetry.org` |
| `go` | `proxy.golang.org`, `sum.golang.org` | `dl.google.com` |
| `rust` | `index.crates.io`, `static.crates.io` | `static.rust-lang.org`, `sh.rustup.rs`, `mise-versions.jdx.dev` |
| `java.maven` | `repo.maven.apache.org` | `mise-versions.jdx.dev`, `mise-java.jdx.dev`, `archive.apache.org` |
| `java.gradle` | `repo.maven.apache.org`, `plugins.gradle.org`, `plugins-artifacts.gradle.org`, `services.gradle.org` | `mise-versions.jdx.dev`, `mise-java.jdx.dev` |

All hosts are on port 443. Each host of the table was needed in the test, except `services.gradle.org` (the wrapper): not known. Without `registry.yarnpkg.com`, Yarn did not work in the test. Without `plugins-artifacts.gradle.org`, the plugins of the Gradle plugin portal did not work in the test.

Notes from the tests:

- Go: `github.com` is for the `direct` fallback only. A module from another forge needs the host of that forge.
- Python: `pip` with the path of the interpreter needs only `outbounds`. `python` from the `PATH` is a mise shim, and `uv` with no `--python`, and Poetry, need `github.com`, `mise-versions.jdx.dev`, `release-assets.githubusercontent.com` and `tuf-repo-cdn.sigstore.dev` at run time too. Add them only if you need them: it did not work in the test without them. `UV_PYTHON_DOWNLOADS=never` or `--python <interpreter>` avoids it.
- Node.js: the image needs the apk package `libatomic` at run time (`packages: {libatomic: true}`). It did not work in the test without it.
- CA of the msb filter: `#use` sets `NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem` in `.out.env` for `node`, `node.pnpm`, `node.yarn` and `node.bun`, and `SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt` for `python.uv`. A session through `su - agent` does not keep the variables that msb sets, and Node.js and `uv` did not work in the test without them. `pip`, Go and `cargo` use the system store and need no variable, so `python`, `python.poetry`, `go` and `rust` set none. Only `node` and `python.uv` were tested; `node.pnpm`, `node.yarn`, `node.bun` and `python.poetry` are not known (see [Verification](verification.md)).
- Rust: `cargo` is in `/home/agent/.cargo/bin`, not in the `PATH` without the mise activation. Git dependencies (`github.com`): not known.
- Java: a `provision` step (`java-ca`) makes the JDK trust the CA of the msb network filter. See [Java tools and the CA of msb](sandbox/reference.md#java-tools-and-the-ca-of-msb).

```cue
import (
	"la-boiste.dev/boiste/lang"
	"la-boiste.dev/boiste/mise"
)

name: "node-app"
sandbox: {
	_node: lang.node.#use & {#version: "22"}
	_node.out
	(mise.#Image & _node.#mise & {packages: {libatomic: true}}).out
	allowOutbound: lang.node.outbounds
}
```

`pnpm` installs Node.js and pnpm and sets the registry variable. It does not block `npm`: there is no enforcement.

Verified by unit tests: the tools merge, a version conflict is refused, `#install: false` removes the tools from `#mise`, and `#registry` sets the variable and the host. Verified on a MicroVM with a closed network: the hosts of the table. Tested for `token`: see [How to use a private registry](sandbox/how-to-use-a-private-registry.md#authenticate-to-the-registry). Not verified:

- Authentication with a real private registry, and `token` with Bun or Yarn run inside a MicroVM.
- A tool in a MicroVM uses the registry variable. The variables come from the documentation of each tool.
- The hosts of a build with a private registry.
- Two real processes that build at the same time.

## The package mise

Package `la-boiste.dev/boiste/mise`, prefix `mise`. Source files: `mise/image.cue` (the function) and `mise/catalog.cue` (the data: the pinned mise release, the harnesses, the container engines and the build hosts).

La boiste (the CLI) does not know what an image contains. `mise.#Image` is a function that writes the Dockerfile of the managed image, the closed network of its build, and the sandbox fields that the image needs. You embed its `out` in `sandbox`:

```cue
sandbox: (mise.#Image & {...}).out
```

### Inputs

Every input has a value. A set is empty and an optional value is `null` when you give nothing.

| Input | Type | Default | Meaning |
|---|---|---|---|
| `harness` | Set of the names of the catalog: `auggie`, `claude`, `codex`, `copilot`, `gemini`, `goose`, `opencode`, `qwen` | Empty | The agent CLIs to install. A product gives its name in `#mise`. |
| `shell` | `"zsh"`, `"bash"` or `"fish"` | `"zsh"` | The login shell of `agent`. |
| `containerEngine` | `null`, `"docker"` or `"podman"` | `null` | The container engine in the image. |
| `tools` | Map of a tool to a version | Empty | The tools that mise installs. |
| `packages` | Set of apk package names | Empty | The system packages. A Node.js image needs `libatomic: true`. |
| `aliases` | Map of an alias to a command | Empty | The shell aliases. |
| `dotfiles` | `null`, or `{repository, ref}` | `null` | A repository of dotfiles. `ref` is `"main"` by default. `dotfiles` excludes `tools` and `aliases`: the repository brings them. |
| `git` | `null`, or `{name, email, sign}` | `null` | The Git identity. `sign` is a public key as text, or a source of the Host (`from: {env \| command \| file}`). |
| `knownHosts` | Map of a domain to `"auto"` or `"type key"` | Empty | The SSH host keys to trust. Joins with `scm.<forge>.knownHosts`. |
| `buildOutbound` | Set of `host:port` rules | Empty | More hosts for the build, for a tool that mise installs from another source. |
| `buildSecrets` | Map of a name to `{from: env: "NAME"}` | Empty | The secrets of the build. Same field as `image.build.secrets`. They are mounted as environment variables in the `mise install` step. |

The library refuses a value with another shape than the one the Dockerfile text needs (for example a control character in a package name).

### Result (`out`)

| Field of `out` | Content |
|---|---|
| `image.from.dockerfile.inline` | The Dockerfile. |
| `image.build.allowOutbound` | The closed build network. It holds the hosts of the base image, the hosts of mise when `tools` or `dotfiles` is set, the hosts of npm when a harness needs them, the hosts of `buildOutbound` and the host of an `https` dotfiles repository. The builder adds the Alpine mirrors itself. |
| `image.build.secrets` | `buildSecrets`, when it is not empty. |
| `containerEngine`, `provision` | The engine that the CLI wires to the registry proxy, and the step that starts it (`docker-start` or `podman-prepare`). |
| `knownHosts` | The `knownHosts` input, when it is not empty. |
| `files."/etc/gitconfig"` | The Git identity, when `git` is set. The key of `sign` goes in as `{{key}}`. |
| `sshAgent.key` | The key of `git.sign`, when it is set. |

The image does not hold the Git identity and the known hosts: the CLI writes them at each start, so a change does not rebuild the image. See [Sandbox fields written at each start](sandbox/reference.md#sandbox-fields-written-at-each-start).

Your own `image.build.allowOutbound` merges with the one of the library (`&`).

### The wiring of a product

A product gives its part of the image in `#mise` (a harness, tools, build hosts). Join it with the function:

```cue
sandbox: {
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_node: lang.node.#use & {#version: "22"}
	_claude.out
	_node.out
	(mise.#Image & _claude.#mise & _node.#mise & {packages: {libatomic: true}}).out
}
```

The product is a hidden field (`_claude`), so `out` and `#mise` come from the same call. `#install: false` in the product makes its `#mise` empty.

The build hosts are data of the library (`mise.#buildHosts`: `base`, `tools`, `npm`). You do not join them: `out.image.build.allowOutbound` holds the ones that the content needs. Use `plan` to read the result. The builder adds the Alpine mirrors `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org` itself, on all ports. They are not in the list, and `la-boiste plan` does not show them. Before that, msb pulls the image of the builder, `alpine:3.21`, on the Host, outside the build list. The registry hosts of this pull are not verified. See [Builder](sandbox/reference.md#builder).

A harness that installs from npm already brings Node.js 24 and `npm`. Add `node` to `tools` only for another version. See [Image](sandbox/reference.md#image).

### Tested

Tested on a real MicroVM (msb 0.8.5, 2026-12-23): a managed image built with BuildKit on a closed build network (Node.js with mise, the `claude` harness, a Git identity, Podman) from this library. In the started sandbox, these worked: the tools and the shell activation (the mise shim for `node`, `claude`, the Podman wrapper, `NODE_EXTRA_CA_CERTS`), `/etc/gitconfig` with the signing key, `/etc/ssh/ssh_known_hosts`, the step `podman-prepare` (tmpfs on the storage of containers) and `podman --version`. A Java image with Maven: `mvn dependency:get` failed before the step `java-ca` and worked after it, and the step is idempotent (run twice). 24 golden Dockerfiles check the output of the library (`internal/config/testdata/mise-golden`).

Not run: the Docker variant on a real build, the signing test `TestVMSigning` (it needs the `lbguest` binary), and the registry proxy wiring end to end after this change.

```cue
import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "build"
volumes: claude: {kind: "dir"}
sandbox: {
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_claude.out
	(mise.#Image & _claude.#mise & {tools: {node: "22"}}).out
}
```

## Functions of the package boiste

Package `la-boiste.dev/boiste`, prefix `boiste`. It holds two functions and the type of a registry.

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

- A rule of `allowOutbound` has the form `domain[:port][/udp]`. A domain can start with `*.`. Without a port, all ports are open.
- A volume that `#use` mounts must exist in `volumes`.
- A mount path must not be one of the paths that the schema reserves.
- `harness` of `mise.#Image` is a set. Each key is a name of the catalog, and each value is `true`.

See [About the configuration](configuration.md) and [Sandbox reference](sandbox/reference.md#storage).
