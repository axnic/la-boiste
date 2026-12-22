---
titre: Reference of the boiste library
statut: draft
date: 2026-12-22
auteur: Alexandre
---

# Reference of the boiste library

This document lists every name of the CUE package `la-boiste.dev/boiste`. The terms are in the [Glossary](glossary.md). The sources are in [`internal/config/boiste`](../internal/config/boiste). Each product has one file: `<product>.cue`. `boiste.cue` holds `#OnPort` and `#OnPorts`.

The hosts, the ports and the paths come from the documentation of each product. The source files keep the URL of each one. No helper is tested in a sandbox.

## Import

```cue
import "la-boiste.dev/boiste"
```

- The package is plain CUE. It makes no network access and no access to the Host.
- The CLI embeds the package. No file to copy.
- A `cue.mod` folder above the Boistefile does not change the import. The module name is a placeholder.
- `examples/boiste` is a link to the folder of the package.

## Patterns

The package has one field for each product: `boiste.<product>`. A product is a Git forge, a harness, or the build of a `mise` image. A product holds some of these names:

| Name | Kind | Use |
|---|---|---|
| `boiste.<product>.outbounds` | List of `host:port` rules | Join lists with `list.Concat` in `allowOutbound`. |
| `boiste.<forge>.knownHosts` | Map of one domain to `"auto"` | Unify maps with `&` in `image.from.mise.knownHosts`. |
| `boiste.<harness>.#use` | Function | Keeps the state of the harness in a volume. |

### Functions

A function is a definition. Its parameters start with `#`. Its result is the field `out`.

```cue
(boiste.<product>.#use & {#state: volumes.<name>}).out
```

Rules:

- Call the function in parentheses, with the parameters, and read `.out`.
- Embed the result in a struct, for example `sandbox`.
- Each call is independent. One `sandbox` can embed several calls. The `env` and `mounts` of the calls merge.
- Without `.out`, the struct holds the parameters: CUE reports `out: field not allowed`.

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "patterns"
volumes: claude: {kind: "dir"}
sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	image: from: mise: {
		harness: ["claude"]
		knownHosts: boiste.github.knownHosts & boiste.gitlab.knownHosts
	}
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.github.outbounds])
}
```

A helper opens network access: read `la-boiste plan` to see the final list of rules. Many hosts of the helpers let any third party keep data with an account of its own. See [Hosts of the helpers that any third party can use](security-model.md#hosts-of-the-helpers-that-any-third-party-can-use).

## Forges

Each forge has `outbounds`. A forge with a source of host keys also has `knownHosts`. Port 22 is for git over SSH. The egress filter works on HTTP and TLS, so it can block SSH.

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
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "forges"
sandbox: {
	image: from: mise: knownHosts: boiste.github.knownHosts & boiste.codeberg.knownHosts
	allowOutbound: list.Concat([
		boiste.github.outbounds,
		boiste.codeberg.outbounds,
		boiste.azuredevops.outbounds,
	])
}
```

## Harnesses

Each harness of `#Harness` has one product with the same name, except `auggie`. The name is also the value in `image.from.mise.harness`. The product does not install the harness.

`auggie` has no product. Its helper only added one mount. To keep its state, add the mount yourself: `mounts: "/home/agent/.augment": volumes.auggie`.

- `outbounds` holds the hosts of the service of the harness. Add it to `allowOutbound`.
- `#use` keeps the sign-in, the settings and the history of the harness in volumes, after a rebuild.

Parameters of `#use`:

| Parameter | Type | Required | Meaning |
|---|---|---|---|
| `#state` | A volume of `volumes` | Yes | Keeps what the harness writes: sign-in, history, data |
| `#config` | A volume of `volumes` | Yes, for `opencode` and `goose` only | Keeps the settings folder, which is apart from the data folder |

Result: `out` holds `mounts`, and `env` where the product gives a variable. The fields are open: other fields can be added in the future.

See also the [harness table of the sandbox reference](sandbox/reference.md#harness-catalog). Each example below is a complete Boistefile.

### `claude`

Claude Code. Source file: `claude.cue`.

| Field | Value |
|---|---|
| `outbounds` | `api.anthropic.com:443`, `claude.ai:443`, `platform.claude.com:443` |
| `#use` parameters | `#state` |
| `out.env` | `CLAUDE_CONFIG_DIR=/home/agent/.claude` |
| `out.mounts` | `/home/agent/.claude`: `#state` |
| Files in the volumes | Sign-in, settings, history. |
| Sources | None in the source |

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "claude"
volumes: claude: {kind: "dir"}
sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	image: from: mise: harness: ["claude"]
	allowOutbound: list.Concat([boiste.claude.outbounds])
}
```

### `codex`

Codex. Source file: `codex.cue`.

| Field | Value |
|---|---|
| `outbounds` | `api.openai.com:443`, `auth.openai.com:443`, `chatgpt.com:443` |
| `#use` parameters | `#state` |
| `out.env` | `CODEX_HOME=/home/agent/.codex` |
| `out.mounts` | `/home/agent/.codex`: `#state` |
| Files in the volumes | `auth.json`, `config.toml`, `history.jsonl`. |
| Sources | `help.openai.com/en/articles/9247338`, `learn.chatgpt.com/docs/config-file/config-advanced` |

- `outbounds` covers the API, the sign-in with ChatGPT and the model stream of a ChatGPT plan (`wss://chatgpt.com`).

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "codex"
volumes: codex: {kind: "dir"}
sandbox: {
	(boiste.codex.#use & {#state: volumes.codex}).out
	image: from: mise: harness: ["codex"]
	allowOutbound: list.Concat([boiste.codex.outbounds])
}
```

### `gemini`

Gemini CLI. Source file: `gemini.cue`.

| Field | Value |
|---|---|
| `outbounds` | `generativelanguage.googleapis.com:443`, `cloudcode-pa.googleapis.com:443`, `oauth2.googleapis.com:443` |
| `#use` parameters | `#state` |
| `out.env` | None |
| `out.mounts` | `/home/agent/.gemini`: `#state` |
| Files in the volumes | `settings.json`, the Google sign-in, history. |
| Sources | `aistudio.google.com/api-reference`, `developers.google.com/gemini-code-assist/docs/network-access`, `geminicli.com/docs/reference/configuration` |

- `outbounds` covers the Gemini API (API key), Gemini Code Assist (sign-in with Google) and the token endpoint. The sign-in page opens in the browser of the Host.

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "gemini"
volumes: gemini: {kind: "dir"}
sandbox: {
	(boiste.gemini.#use & {#state: volumes.gemini}).out
	image: from: mise: harness: ["gemini"]
	allowOutbound: list.Concat([boiste.gemini.outbounds])
}
```

### `copilot`

GitHub Copilot CLI. Source file: `copilot.cue`.

| Field | Value |
|---|---|
| `outbounds` | `*.githubcopilot.com:443`, `github.com:443`, `api.github.com:443` |
| `#use` parameters | `#state` |
| `out.env` | `COPILOT_HOME=/home/agent/.copilot` |
| `out.mounts` | `/home/agent/.copilot`: `#state` |
| Files in the volumes | `config.json` (sign-in), `session-state`, `command-history-state`. |
| Sources | `docs.github.com/en/copilot/reference/allowlist-reference`, `docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference` |

- `outbounds` covers the Copilot API and the GitHub sign-in.

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "copilot"
volumes: copilot: {kind: "dir"}
sandbox: {
	(boiste.copilot.#use & {#state: volumes.copilot}).out
	image: from: mise: harness: ["copilot"]
	allowOutbound: list.Concat([boiste.copilot.outbounds])
}
```

### `qwen`

Qwen Code. Source file: `qwen.cue`.

| Field | Value |
|---|---|
| `outbounds` | `chat.qwen.ai:443`, `dashscope.aliyuncs.com:443` |
| `#use` parameters | `#state` |
| `out.env` | None |
| `out.mounts` | `/home/agent/.qwen`: `#state` |
| Files in the volumes | `settings.json`, session backups. |
| Sources | `qwenlm.github.io/qwen-code-docs/en/users/configuration/auth/`, `qwenlm.github.io/qwen-code-docs/en/users/configuration/settings/` |

- `outbounds` does not list the API host of the Qwen OAuth plan. The documentation does not give it.
- The documentation does not give the file of the sign-in.

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "qwen"
volumes: qwen: {kind: "dir"}
sandbox: {
	(boiste.qwen.#use & {#state: volumes.qwen}).out
	image: from: mise: harness: ["qwen"]
	allowOutbound: list.Concat([boiste.qwen.outbounds])
}
```

### `opencode`

OpenCode. Source file: `opencode.cue`.

| Field | Value |
|---|---|
| `outbounds` | `opencode.ai:443` |
| `#use` parameters | `#state`, `#config` |
| `out.env` | None |
| `out.mounts` | `/home/agent/.local/share/opencode`: `#state`; `/home/agent/.config/opencode`: `#config` |
| Files in the volumes | Data: database, logs. Settings: `opencode.json`. |
| Sources | `opencode.ai/docs/zen/`, `opencode.ai/docs/troubleshooting/`, `opencode.ai/docs/config/` |

- `outbounds` covers the OpenCode Console endpoints. It does not cover a provider of your own. Add the `outbounds` of that provider, for example `boiste.claude.outbounds`.
- The documentation does not give the file of the sign-in.

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "opencode"
volumes: {
	opencode:        {kind: "dir"}
	"opencode-conf": {kind: "dir"}
}
sandbox: {
	(boiste.opencode.#use & {#state: volumes.opencode, #config: volumes["opencode-conf"]}).out
	image: from: mise: harness: ["opencode"]
	allowOutbound: list.Concat([boiste.opencode.outbounds])
}
```

### `goose`

goose. Source file: `goose.cue`.

| Field | Value |
|---|---|
| `outbounds` | None |
| `#use` parameters | `#state`, `#config` |
| `out.env` | None |
| `out.mounts` | `/home/agent/.local/share/goose`: `#state`; `/home/agent/.config/goose`: `#config` |
| Files in the volumes | Data: `sessions.db`, logs. Settings: `config.yaml`, `secrets.yaml`. |
| Sources | `goose-docs.ai/docs/guides/config-files`, `goose-docs.ai/docs/guides/sessions/session-management` |

- No `outbounds` field. goose uses the provider that you select. Add the `outbounds` of that provider.

```cue
import "la-boiste.dev/boiste"

name: "goose"
volumes: {
	goose:        {kind: "dir"}
	"goose-conf": {kind: "dir"}
}
sandbox: {
	(boiste.goose.#use & {#state: volumes.goose, #config: volumes["goose-conf"]}).out
	image: from: mise: harness: ["goose"]
}
```

### Several harnesses

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "two"
volumes: {
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}
sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out
	image: from: mise: harness: ["claude", "codex"]
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.codex.outbounds])
}
```

## Build hosts (`mise`)

Source file: `mise.cue`. Use these lists in `image.build.allowOutbound` of a `mise` image. They come from one test of the first build. Not all hosts are proved necessary. Use only the sources that your image needs.

| Name | Hosts | For |
|---|---|---|
| `mise.base` | `cgr.dev:443`, `apk.cgr.dev:443`, `9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com:443`, `mise.jdx.dev:443`, `mise-versions.jdx.dev:443`, `nodejs.org:443`, `cdn.alpinelinux.org:443`, `dl-cdn.alpinelinux.org:443`, `cdn.alpinelinux.org:80`, `dl-cdn.alpinelinux.org:80` | Wolfi packages, mise, Node and the builder. Chainguard sends its image layers and apk files to one Cloudflare R2 host. The first label of the host is the Cloudflare account of Chainguard. apk reads the Alpine mirrors over plain HTTP by default: hence port 80. |
| `mise.github` | `github.com:443`, `api.github.com:443`, `raw.githubusercontent.com:443`, `objects.githubusercontent.com:443`, `release-assets.githubusercontent.com:443`, `tuf-repo-cdn.sigstore.dev:443` | Tools that mise downloads from GitHub, and mise itself. The last host is for the attestations. |
| `mise.npm` | `registry.npmjs.org:443`, `storage.googleapis.com:443` | Agent CLIs from npm. Claude Code also loads a native binary. |

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "build"
sandbox: image: {
	from: mise: harness: ["claude"]
	build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.github,
		boiste.mise.npm,
	])
}
```

## `#OnPort`

Source file: `boiste.cue`. Limits each host to one port.

| Parameter | Type | Required |
|---|---|---|
| `#port` | `int`, from 1 to 65535 | Yes |
| `#hosts` | list of `string` | Yes |

Result: `out` is the list of `"<host>:<port>"`.

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "onport"
sandbox: {
	image: from: mise: harness: ["claude"]
	allowOutbound: list.Concat([
		(boiste.#OnPort & {#port: 443, #hosts: ["files.pythonhosted.org", "pypi.org"]}).out,
	])
}
```

## `#OnPorts`

Source file: `boiste.cue`. Opens each port of a list on each host.

| Parameter | Type | Required |
|---|---|---|
| `#ports` | list of `int`, each from 1 to 65535. The list must not be empty. | Yes |
| `#hosts` | list of `string` | Yes |

Result: `out` is the list of `"<host>:<port>"`. The order is the order of the hosts, then, for each host, the order of the ports.

```cue
import "la-boiste.dev/boiste"

name: "onports"
sandbox: {
	image: from: mise: harness: ["claude"]
	allowOutbound: (boiste.#OnPorts & {#ports: [22, 443], #hosts: ["git.example.com"]}).out
}
```

`out` is `["git.example.com:22", "git.example.com:443"]`.

## Old names

The old names are removed. CUE reports a reference to an old name as an error.

| Old name | New name |
|---|---|
| `boiste.outbounds.<Forge>`, for example `GitHub` | `boiste.<forge>.outbounds`, for example `boiste.github.outbounds` |
| `boiste.knownHosts.<Forge>` | `boiste.<forge>.knownHosts` |
| `boiste.outbounds.Anthropic`, `OpenAI`, `Google`, `GitHubCopilot`, `Qwen`, `OpenCode` | `boiste.claude.outbounds`, `codex`, `gemini`, `copilot`, `qwen`, `opencode` |
| `boiste.#ClaudeCode`, `#Codex`, `#GeminiCLI`, `#CopilotCLI` | `boiste.claude.#use`, `codex.#use`, `gemini.#use`, `copilot.#use` |
| `boiste.#QwenCode`, `#OpenCode`, `#Goose` | `boiste.qwen.#use`, `opencode.#use`, `goose.#use` |
| `boiste.#Auggie`, `boiste.auggie.#use` | None. Add `mounts: "/home/agent/.augment": volumes.<name>`. |
| `boiste.outbounds.mise.<source>` | `boiste.mise.<source>` |

## Schema rules that affect helpers

- A rule of `allowOutbound` has the form `domain[:port][/udp]`. A domain can start with `*.`. Without a port, all ports are open.
- A volume that `#use` mounts must exist in `volumes`.
- A mount path must not be one of the paths that the schema reserves.
- `harness` lists each harness once.

See [About the configuration](configuration.md) and [Sandbox reference](sandbox/reference.md#storage).
