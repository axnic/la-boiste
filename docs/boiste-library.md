---
titre: Reference of the boiste library
statut: draft
date: 2026-12-22
auteur: Alexandre
---

# Reference of the boiste library

This document lists every name of the CUE package `la-boiste.dev/boiste`. The terms are in the [Glossary](glossary.md). The sources are in [`internal/config/boiste`](../internal/config/boiste): `boiste.cue`, `harness.cue` and `forges.cue`.

The hosts, the ports and the paths come from the documentation of each product. The source files keep the URL of each one. No helper is tested in a sandbox, except where this document says so.

## Import

```cue
import "la-boiste.dev/boiste"
```

- The package is plain CUE. It makes no network access and no access to the Host.
- The CLI embeds the package. No file to copy.
- A `cue.mod` folder above the Boistefile does not change the import. The module name is a placeholder.
- `examples/boiste` is a link to the folder of the package.

## Patterns

### Values

A value is a list or a map. Use it where the schema expects that list or map.

| Pattern | Use |
|---|---|
| `boiste.outbounds.<Name>` | A list of `host:port` rules. Join lists with `list.Concat` in `allowOutbound`. |
| `boiste.knownHosts.<Name>` | A map of one domain to `"auto"`. Unify maps with `&` in `knownHosts`. |

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "values"
sandbox: {
	image: from: mise: knownHosts: boiste.knownHosts.GitHub & boiste.knownHosts.GitLab
	allowOutbound: list.Concat([boiste.outbounds.Anthropic, boiste.outbounds.GitHub])
}
```

### Functions

A function is a definition. Its parameters start with `#`. Its result is the field `out`.

```cue
(boiste.#Helper & {#param: value}).out
```

Rules:

- Call the function in parentheses, with the parameters, and read `.out`.
- Embed the result in a struct, for example `sandbox`.
- Each call is independent. One `sandbox` can embed several calls. The `env` and `mounts` of the calls merge.
- Without `.out`, the struct holds the parameters: CUE reports `out: field not allowed`.
- The form `boiste.#ClaudeCode & {#state: …}` without `.out` is no longer valid. Write `(boiste.#ClaudeCode & {#state: …}).out`.

## Outbounds

`outbounds` holds lists for `allowOutbound`. Each entry is a `host:port` rule. A helper opens network access: read `la-boiste plan` to see the final list.

### Services of the harnesses

Source file: `harness.cue`. Not tested in a sandbox.

| Name | Hosts | For | Source |
|---|---|---|---|
| `Anthropic` | `api.anthropic.com:443`, `claude.ai:443`, `platform.claude.com:443` | Claude Code | None in the source |
| `OpenAI` | `api.openai.com:443`, `auth.openai.com:443`, `chatgpt.com:443` | Codex | `help.openai.com/en/articles/9247338` |
| `Google` | `generativelanguage.googleapis.com:443`, `cloudcode-pa.googleapis.com:443`, `oauth2.googleapis.com:443` | Gemini CLI | `aistudio.google.com/api-reference`, `developers.google.com/gemini-code-assist/docs/network-access` |
| `GitHubCopilot` | `*.githubcopilot.com:443`, `github.com:443`, `api.github.com:443` | GitHub Copilot CLI | `docs.github.com/en/copilot/reference/allowlist-reference` |
| `Qwen` | `chat.qwen.ai:443`, `dashscope.aliyuncs.com:443` | Qwen Code | `qwenlm.github.io/qwen-code-docs/en/users/configuration/auth/` |
| `OpenCode` | `opencode.ai:443` | OpenCode Console | `opencode.ai/docs/zen/` |

Notes:

- `OpenAI` covers the API, the sign-in with ChatGPT and the model stream of a ChatGPT plan.
- `Google` covers the Gemini API (API key), Gemini Code Assist (sign-in with Google) and the token endpoint. The sign-in page opens in the browser of the Host.
- `Qwen` does not list the API host of the Qwen OAuth plan. The documentation does not give it.
- `OpenCode` does not cover a provider of your own. Add the hosts of that provider.
- Auggie and goose have no entry. The Augment host is not in its documentation (one host for each tenant). goose uses the provider that you select: add the entry of that provider.

### Git forges

Source file: `boiste.cue` for `GitHub`, `forges.cue` for the others. Port 22 is for git over SSH. The egress filter works on HTTP and TLS, so it can block SSH. Not tested in a sandbox, except where a column says otherwise.

| Name | Hosts | Source |
|---|---|---|
| `GitHub` | `github.com:443`, `api.github.com:443`, `github.com:22` | None in the source |
| `GitLab` | `gitlab.com:443`, `gitlab.com:22` | `docs.gitlab.com/user/gitlab_com/` |
| `Bitbucket` | `bitbucket.org:443`, `api.bitbucket.org:443`, `bitbucket.org:22` | `support.atlassian.com/bitbucket-cloud/docs/what-are-the-bitbucket-cloud-ip-addresses-i-should-use-to-configure-my-corporate-firewall/` |
| `Codeberg` | `codeberg.org:443`, `codeberg.org:22` | `docs.codeberg.org/security/ssh-fingerprint/` |
| `AzureDevOps` | `dev.azure.com:443`, `ssh.dev.azure.com:22` | `learn.microsoft.com/en-us/azure/devops/organizations/security/allow-list-ip-url` |
| `SourceHut` | `git.sr.ht:443`, `git.sr.ht:22` | `man.sr.ht/git.sr.ht/` |

### Build of a managed image

Use these lists in `image.build.allowOutbound` of a `mise` image. They come from one test of the first build. Not all hosts are proved necessary. A wildcard is not tested. Use only the sources that your image needs.

| Name | Hosts | For |
|---|---|---|
| `mise.base` | `cgr.dev:443`, `apk.cgr.dev:443`, `*.r2.cloudflarestorage.com:443`, `mise.jdx.dev:443`, `mise-versions.jdx.dev:443`, `nodejs.org:443`, `cdn.alpinelinux.org:443`, `dl-cdn.alpinelinux.org:443`, `cdn.alpinelinux.org:80`, `dl-cdn.alpinelinux.org:80` | Wolfi packages, mise, Node and the builder. apk reads the Alpine mirrors over plain HTTP by default: hence port 80. |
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
		boiste.outbounds.mise.base,
		boiste.outbounds.mise.github,
		boiste.outbounds.mise.npm,
	])
}
```

## Known hosts

Source file: `forges.cue`. Use `knownHosts` in `image.from.mise.knownHosts`. With `"auto"`, the CLI reads the host keys from a source that the forge gives over HTTPS. It records them in `Boistefile.lock`.

| Name | Value |
|---|---|
| `knownHosts.GitHub` | `{"github.com": "auto"}` |
| `knownHosts.GitLab` | `{"gitlab.com": "auto"}` |
| `knownHosts.Bitbucket` | `{"bitbucket.org": "auto"}` |
| `knownHosts.Codeberg` | `{"codeberg.org": "auto"}` |
| `knownHosts.SourceHut` | `{"git.sr.ht": "auto"}` |

Azure DevOps has no entry. Its keys come from a scan of its SSH server (trust on first use).

## Functions

### `#OnPort`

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

### Harness functions

Source file: `harness.cue`. Each function keeps the sign-in, the settings and the history of one harness in a volume, after a rebuild.

| Parameter | Type | Required | Meaning |
|---|---|---|---|
| `#state` | A volume of `volumes` | Yes | Keeps what the harness writes: sign-in, history, data |
| `#config` | A volume of `volumes` | Yes, for `#OpenCode` and `#Goose` only | Keeps the settings folder, which is apart from the data folder |

Result: `out` holds `mounts`, and `env` where the table gives a variable. The fields are open: other fields can be added in the future.

| Function | `harness:` name | `env` | `mounts` (path in the sandbox: parameter) | Files that the path holds | Pair with `outbounds` |
|---|---|---|---|---|---|
| `#ClaudeCode` | `claude` | `CLAUDE_CONFIG_DIR=/home/agent/.claude` | `/home/agent/.claude`: `#state` | Sign-in, settings, history | `Anthropic` |
| `#Codex` | `codex` | `CODEX_HOME=/home/agent/.codex` | `/home/agent/.codex`: `#state` | `auth.json`, `config.toml`, `history.jsonl` | `OpenAI` |
| `#GeminiCLI` | `gemini` | None | `/home/agent/.gemini`: `#state` | `settings.json`, Google sign-in, history | `Google` |
| `#CopilotCLI` | `copilot` | `COPILOT_HOME=/home/agent/.copilot` | `/home/agent/.copilot`: `#state` | `config.json` (sign-in), `session-state`, `command-history-state` | `GitHubCopilot` |
| `#QwenCode` | `qwen` | None | `/home/agent/.qwen`: `#state` | `settings.json`, session backups | `Qwen` |
| `#Auggie` | `auggie` | None | `/home/agent/.augment`: `#state` | `settings.json`, user rules | None |
| `#OpenCode` | `opencode` | None | `/home/agent/.local/share/opencode`: `#state`; `/home/agent/.config/opencode`: `#config` | Data: database, logs. Settings: `opencode.json` | `OpenCode` |
| `#Goose` | `goose` | None | `/home/agent/.local/share/goose`: `#state`; `/home/agent/.config/goose`: `#config` | Data: `sessions.db`, logs. Settings: `config.yaml`, `secrets.yaml` | None |

Notes:

- The `harness:` name is a value of `#Harness` in `image.from.mise.harness`. The function does not install the harness.
- The documentation of Qwen Code, Auggie and OpenCode does not give the file of the sign-in. Auggie: a report of a third party gives `~/.augment/session.json`.
- Add the `outbounds` entry of the harness to `allowOutbound`.
- See also the [harness table of the sandbox reference](sandbox/reference.md#harness-catalog).

Each example below is a complete Boistefile.

`#ClaudeCode`:

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "claude"
volumes: claude: {kind: "dir"}
sandbox: {
	(boiste.#ClaudeCode & {#state: volumes.claude}).out
	image: from: mise: harness: ["claude"]
	allowOutbound: list.Concat([boiste.outbounds.Anthropic])
}
```

`#Codex`:

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "codex"
volumes: codex: {kind: "dir"}
sandbox: {
	(boiste.#Codex & {#state: volumes.codex}).out
	image: from: mise: harness: ["codex"]
	allowOutbound: list.Concat([boiste.outbounds.OpenAI])
}
```

`#GeminiCLI`:

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "gemini"
volumes: gemini: {kind: "dir"}
sandbox: {
	(boiste.#GeminiCLI & {#state: volumes.gemini}).out
	image: from: mise: harness: ["gemini"]
	allowOutbound: list.Concat([boiste.outbounds.Google])
}
```

`#CopilotCLI`:

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "copilot"
volumes: copilot: {kind: "dir"}
sandbox: {
	(boiste.#CopilotCLI & {#state: volumes.copilot}).out
	image: from: mise: harness: ["copilot"]
	allowOutbound: list.Concat([boiste.outbounds.GitHubCopilot])
}
```

`#QwenCode`:

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "qwen"
volumes: qwen: {kind: "dir"}
sandbox: {
	(boiste.#QwenCode & {#state: volumes.qwen}).out
	image: from: mise: harness: ["qwen"]
	allowOutbound: list.Concat([boiste.outbounds.Qwen])
}
```

`#Auggie` (no `outbounds` entry: add the host of your tenant):

```cue
import "la-boiste.dev/boiste"

name: "auggie"
volumes: auggie: {kind: "dir"}
sandbox: {
	(boiste.#Auggie & {#state: volumes.auggie}).out
	image: from: mise: harness: ["auggie"]
}
```

`#OpenCode`:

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
	(boiste.#OpenCode & {#state: volumes.opencode, #config: volumes["opencode-conf"]}).out
	image: from: mise: harness: ["opencode"]
	allowOutbound: list.Concat([boiste.outbounds.OpenCode])
}
```

`#Goose` (no `outbounds` entry: add the host of your provider):

```cue
import "la-boiste.dev/boiste"

name: "goose"
volumes: {
	goose:        {kind: "dir"}
	"goose-conf": {kind: "dir"}
}
sandbox: {
	(boiste.#Goose & {#state: volumes.goose, #config: volumes["goose-conf"]}).out
	image: from: mise: harness: ["goose"]
}
```

Several functions in one `sandbox`:

```cue
import "la-boiste.dev/boiste"

name: "two"
volumes: {
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}
sandbox: {
	(boiste.#ClaudeCode & {#state: volumes.claude}).out
	(boiste.#Codex & {#state: volumes.codex}).out
	image: from: mise: harness: ["claude", "codex"]
}
```

## Schema rules that affect helpers

- A rule of `allowOutbound` has the form `domain[:port][/udp]`. A domain can start with `*.`. Without a port, all ports are open.
- A volume that a function mounts must exist in `volumes`.
- A mount path must not be one of the paths that the schema reserves.
- `harness` lists each harness once.

See [About the configuration](configuration.md) and [Sandbox reference](sandbox/reference.md#storage).
