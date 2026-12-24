# Reference of the boiste library

This document lists every name of the CUE package `la-boiste.dev/boiste`. The terms are in the [Glossary](glossary.md). The sources are in [`internal/config/boiste`](../internal/config/boiste). Each product has one file: `<product>.cue`. `boiste.cue` holds `#OnPort` and `#OnPorts`.

The hosts, the ports and the paths of the forges and the harnesses come from the documentation of each product. The source files keep the URL of each one.

> **In short.** `import "la-boiste.dev/boiste"` gives ready lists and functions. `boiste.<product>.outbounds` is a list of `host:port` rules for `allowOutbound`. `boiste.<harness>.#use` installs an agent CLI and keeps its state in a volume: read `.out`. `boiste.mise.base`, `.tools` and `.npm` are build hosts for `image.build.allowOutbound`. `#OnPort` and `#OnPorts` put hosts on ports. Each helper opens network access: read `la-boiste plan`.

## Import

```cue
import "la-boiste.dev/boiste"
```

- The package is plain CUE. It makes no network access and no access to the Host.
- The CLI embeds the package. No file to copy.
- A `cue.mod` folder above the Boistefile does not change the import. The module name `la-boiste.dev` is only an import name. The CLI contacts no domain to get the package.
- `examples/boiste` is a link to the folder of the package.

## Patterns

The package has one field for each product: `boiste.<product>`. A product is a Git forge, a harness, or the build of a managed image. A product holds some of these names:

| Name | Kind | Use |
|---|---|---|
| `boiste.<product>.outbounds` | List of `host:port` rules | Join lists with `list.Concat` in `allowOutbound`. |
| `boiste.<forge>.knownHosts` | Map of one domain to `"auto"` | Unify maps with `&` in `image.from.mise.knownHosts`. |
| `boiste.<harness>.#use` | Function | Installs the harness in the managed image and keeps its state in volumes. |
| `boiste.mise.<list>` | List of `host:port` rules | Join lists with `list.Concat` in `image.build.allowOutbound`. |

### Functions

A function is a definition. Its parameters start with `#`. Its result is the field `out`.

```cue
(boiste.<product>.#use & {#state: volumes.<name>}).out
```

Rules:

- Call the function in parentheses, with the parameters, and read `.out`.
- Embed the result in a struct, for example `sandbox`.
- Each call is independent. One `sandbox` can embed several calls. The `env`, the `mounts` and the `image.from.mise.harness` set of the calls merge.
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
	image: from: mise: knownHosts: boiste.github.knownHosts & boiste.gitlab.knownHosts
	allowOutbound: list.Concat([boiste.claude.outbounds, ["github.com:443", "api.github.com:443"]])
}
```

A helper opens network access: read `la-boiste plan` to see the final list of rules. Many hosts of the helpers let any third party keep data with an account of its own. See [Hosts of the helpers that any third party can use](security-model.md#hosts-of-the-helpers-that-any-third-party-can-use).

## Forges

Each forge has `outbounds`. A forge with a source of host keys also has `knownHosts`. The port 22 rule of a forge is for git over SSH. A domain rule on port 22 turns the strict mode of the filter off, and `check` says so (see [Strict mode](sandbox/network-reference.md#strict-mode)). For a push over SSH, see [Push the commit](sandbox/how-to-sign-commits.md#push-the-commit). `boiste.github.outbounds` holds `github.com:22`, so a list with it turns strict mode off. To keep strict mode on, use HTTPS only: write `["github.com:443", "api.github.com:443"]`. To open port 443 only for another forge, write the hosts with `#OnPort`, for example `(boiste.#OnPort & {#port: 443, #hosts: ["gitlab.com"]}).out`.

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

Each harness of `#Harness` has one product with the same name, except `auggie`. The name is also a key of the set `image.from.mise.harness`.

- `outbounds` holds the hosts of the service of the harness. Add it to `allowOutbound`.
- `#use` configures the harness in the sandbox. It installs the harness in the managed image: it adds the name to the set `image.from.mise.harness`. It puts the state of the harness in volumes. Expected, not verified: the sign-in, the settings and the history stay after a rebuild.
- `#use` adds no host. Add the `outbounds` to `allowOutbound` yourself.
- Give each harness its own volume. Two harnesses on one volume share one folder: `check` accepts it, but nothing is tested.
- The sign-in of a harness opens a URL in the browser of the Host. The commands for Claude Code and Codex, and the API key mode, are in [Sign-in of an agent CLI](sandbox/secrets.md#sign-in-of-an-agent-cli).

`auggie` has no product. Add it to the set yourself: `image: from: mise: harness: {auggie: true}`. To keep its state, add the mount yourself: `mounts: "/home/agent/.augment": volumes.auggie`.

Parameters of `#use`:

| Parameter | Type | Required | Meaning |
|---|---|---|---|
| `#state` | A volume of `volumes` | Yes | Keeps what the harness writes: sign-in, history, data |
| `#config` | A volume of `volumes` | Yes, for `opencode` and `goose` only | Keeps the settings folder, which is apart from the data folder |
| `#install` | `bool`. Default: `true` | No | `true`: `out` adds the harness to `image.from.mise.harness`. `false`: `out` has no `image` field. |

Result: `out` holds `mounts`, `env` where the product gives a variable, and `image` when `#install` is `true`. The fields are open: other fields can be added in the future.

With `#install: true`, the sandbox image is a managed image. A sandbox with a Dockerfile image or a reference image needs `#install: false`. Install the harness in that image yourself. Without `#install: false`, CUE reports a conflict on `image.from`. Then `la-boiste check` shows a tip under the `Image` line.

```cue
import "la-boiste.dev/boiste"

name: "own-image"
volumes: claude: {kind: "dir"}
sandbox: {
	(boiste.claude.#use & {#state: volumes.claude, #install: false}).out
	image: from: "ghcr.io/example/agent:1"
}
```

See also the [harness table of the sandbox reference](sandbox/reference.md#harness-catalog). Each example below is a complete Boistefile.

### `claude`

Claude Code. Source file: `claude.cue`.

| Field | Value |
|---|---|
| `outbounds` | `api.anthropic.com:443`, `claude.ai:443`, `platform.claude.com:443` |
| `#use` parameters | `#state` |
| `out.env` | `CLAUDE_CONFIG_DIR=/home/agent/.claude` |
| `out.mounts` | `/home/agent/.claude`: `#state` |
| `out.image` | `from: mise: harness: claude: true` |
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
| `out.image` | `from: mise: harness: codex: true` |
| Files in the volumes | `auth.json`, `config.toml`, `history.jsonl`. |
| Sources | `help.openai.com/en/articles/9247338`, `learn.chatgpt.com/docs/config-file/config-advanced` |

- `outbounds` covers the API, the sign-in with ChatGPT and the model stream of a ChatGPT plan (`wss://chatgpt.com`).
- Sign-in with no browser in the sandbox: `codex login --device-auth`, or a forwarded callback port, or an API key. Not verified. See [Sign-in of an agent CLI](sandbox/secrets.md#sign-in-of-an-agent-cli).

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "codex"
volumes: codex: {kind: "dir"}
sandbox: {
	(boiste.codex.#use & {#state: volumes.codex}).out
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
| `out.image` | `from: mise: harness: gemini: true` |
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
| `out.image` | `from: mise: harness: copilot: true` |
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
| `out.image` | `from: mise: harness: qwen: true` |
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
| `out.image` | `from: mise: harness: opencode: true` |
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
| `out.image` | `from: mise: harness: goose: true` |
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
}
```

### Several harnesses

The set `image.from.mise.harness` of this sandbox is `{claude: true, codex: true}`.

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
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.codex.outbounds])
}
```

## Build hosts (`mise`)

Source file: `mise.cue`. These lists are build hosts: use them in `image.build.allowOutbound` of a managed image. Do not confuse `boiste.mise.tools`, a list of hosts, with `image.from.mise.tools`, the field that names the tools and their versions, for example `tools: {python: "3.13", uv: "latest"}`. Join the lists that the image needs. A harness-only image needs `mise.base` and `mise.npm`.

| Name | Hosts | For |
|---|---|---|
| `mise.base` | `cgr.dev:443`, `apk.cgr.dev:443`, `9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com:443`, `github.com:443`, `release-assets.githubusercontent.com:443` | Each managed image: the Wolfi base image, the `apk` packages and the mise release from GitHub. This list is sufficient for `packages`, and for `dotfiles` from a public `https` repository. Chainguard sends its image layers and apk files to one Cloudflare R2 host. The first label of the host is the Cloudflare account of Chainguard. |
| `mise.tools` | `mise-versions.jdx.dev:443`, `nodejs.org:443`, `tuf-repo-cdn.sigstore.dev:443` | The tools that mise installs: `tools`, or a mise configuration in the `dotfiles`. mise reads the version lists from `mise-versions.jdx.dev`, Node from `nodejs.org`, and the trust root of the GitHub attestations from `tuf-repo-cdn.sigstore.dev`. A tool from GitHub releases, for example `gh`, `uv` or `ripgrep`, needs `mise.base` and `mise.tools` only (verified). mise installs Python from the precompiled builds of `astral-sh/python-build-standalone` on GitHub ([mise documentation](https://mise.jdx.dev/lang/python.html)), so `python` needs the same two lists: a closed build with `python` is not verified. A tool from a different source needs its own hosts. |
| `mise.npm` | `registry.npmjs.org:443` | The harnesses from npm. The native binaries of Claude Code and OpenCode are npm packages too. |

The builder adds the Alpine mirrors `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org` itself, on all ports. They are not in a list, and `la-boiste plan` does not show them. Before that, msb pulls the image of the builder, `alpine:3.21`, on the Host, outside the build list. The registry hosts of this pull are not verified. See [Builder](sandbox/reference.md#builder).

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

name: "build"
sandbox: image: {
	from: mise: {
		harness: {claude: true}
		tools: {node: "22"}
	}
	build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
	])
}
```

A harness that installs from npm already brings Node.js 24 and `npm`. Add `node` to `tools` only for another version, and then add `boiste.mise.tools` to the build list. See [Image](sandbox/reference.md#image).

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
	image: from: mise: harness: {claude: true}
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
	image: from: mise: harness: {claude: true}
	allowOutbound: (boiste.#OnPorts & {#ports: [22, 443], #hosts: ["git.example.com"]}).out
}
```

`out` is `["git.example.com:22", "git.example.com:443"]`.

## Schema rules that affect helpers

- A rule of `allowOutbound` has the form `domain[:port][/udp]`. A domain can start with `*.`. What a rule without a port opens is in [Rules](sandbox/network-reference.md#rules).
- A volume that `#use` mounts must exist in `volumes`.
- A mount path must not be one of the paths that the schema reserves.
- `harness` is a set. Each key is a name of `#Harness`, and each value is `true`.

See [About the configuration](configuration.md) and [Sandbox reference](sandbox/reference.md#storage).
