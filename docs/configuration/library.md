# The library

## Library

The library is a set of CUE packages that come with the CLI. Each product has a `#use`: join it to `sandbox` with `&`.
It installs the product in the [managed image](mise.md), opens its hosts and mounts its volumes. Set the parameters
before you select `#use`.

```cue
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
)

name: "two-agents"

volumes: {
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use
```

With several agents, give each one its own volume.

| Names | Parameters |
|---|---|
| `agentic.` | `#state`: volume for sign-in and history. Some also take `#config`, a second volume. |
| `lang.` | `#version`: the version of the language. [`#registries`](#package-registries). `#runtime`: a volume that keeps downloaded packages. |
| `scm.` | `#ssh: true`: Git over SSH. It weakens the [network filter](network.md). |
| `preset.` | `#free: true`: the open-source tool, where there is one. [Container engines](#container-engine): `#state`. |
| `ade.`, `ide.` | Volumes for the data of the editor |

- A language installs itself and its package tool, and opens its public registry. For a tool, the parameter has the name
  of the tool: `(lang.python.uv & {#version: "3.13", #uv: "latest"}).#use`, or
  `(lang.java.maven & {#version: "21"}).#use`.
- `#install: false` on an agent, a language or a preset: your own [Dockerfile](image.md#image) installs it.
- To close a host that a product opens, set its rule to `false`: `allowOutbound: "claude.ai:443": false`.
- Some agents, like `goose`, open no host. Allow the hosts of your model provider.
- A forge opens HTTPS only. A private repository needs a [token](../tutorials/private-repository.md).

An editor needs its volumes: `(ade.orca & {#workspaces: v1, #data: v2, #runtime: v3}).#use`, where `v2` and `v3` are
`disk` volumes. The parameters of each editor are in its file under
[`internal/config/boiste/mise/`](../../internal/config/boiste/mise). See [Connect an editor](../tutorials/connect-an-editor.md)
and the [examples](README.md#examples).

### Sign-in

The volume of `#state` keeps the sign-in. The sandbox has no browser: open the URL on your computer.

| Agent | In the sandbox |
|---|---|
| Claude Code | `claude`, then paste the code back if the page gives one |
| Codex | `codex login --device-auth`. Turn on device codes first in the security settings of ChatGPT. |

The Codex command comes from [its documentation](https://learn.chatgpt.com/docs/auth):
[nobody tried it here](../security/to-validate.md#secrets). For another agent, see its documentation.

### Names

<!-- library:begin (generated: mise run docs:library) -->

- languages (`lang.`): bash, clojure, clojure.lein, cpp, cpp.conan, crystal, dart, dotnet, elixir, erlang, go, groovy, haskell, java.gradle, java.maven, julia, kotlin, lua, nim, node, node.aube, node.bun, node.deno, node.pnpm, node.yarn, ocaml, perl, php, python, python.poetry, python.uv, r, racket, ruby, rust, scala, swift, typescript, zig
- agents (`agentic.`): aider, amp, ante, antigravity, auggie, autohand, claude, cline, codebuddy, codex, commandcode, continue, copilot, crush, cursor, devin, droid, freebuff, gemini, goose, grok, hermes, jcode, kilo, kimi, kiro, mimocode, minimax, mistralvibe, muse, omp, openclaude, openclaw, opencode, opencode2, pi, primeagent, qoder, qodercn, qwen, reasonix, trae
- forges (`scm.`): azuredevops, bitbucket, codeberg, github, gitlab, sourcehut
- presets (`preset.`): container.docker, container.podman, dev.api, dev.database, dev.rust-native, dev.web, devops.ansible, devops.argocd, devops.aws, devops.azure, devops.flux, devops.gcp, devops.github-actions, devops.kind, devops.kubernetes, devops.minikube, devops.packer, devops.pulumi, devops.terraform, devops.vault
- ADEs (`ade.`): codex, cursor, devin, orca, warp
- IDEs (`ide.`): emacs, jetbrains, neovim, vscode, zed

<!-- library:end -->

## Package registries

`#registries` makes a language tool use your registry. It writes the settings of the tool and allows the host. There is
no proxy. For container images, use [`toolset.registries`](toolsets.md#registries) instead: it is for OCI registries
only and has no effect on these tools.

```cue
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/lang"
)

name: "private-registry"

sandbox: mise.#Sandbox &
	(lang.node & {#registries: {
		corp: {
			url:     "https://registry.example.com/npm/"
			host:    "registry.example.com"
			default: true
			token: env: "NPM_TOKEN"
		}
		tools: {url: "https://npm.example.org/", host: "npm.example.org", scope: "@tools"}
	}}).#use
```

| Tool | Settings written | `token` |
|---|---|---|
| npm, pnpm, aube (`lang.node`, `typescript`) | `~/.npmrc` | Yes |
| Yarn | `~/.yarnrc.yml` | Yes |
| Bun | `~/.bunfig.toml` | Yes |
| cargo (`lang.rust`) | `~/.cargo/config.toml` | Yes |
| pip (`lang.python`) | `PIP_INDEX_URL`, `PIP_EXTRA_INDEX_URL` | No |
| uv (`lang.python.uv`) | `UV_DEFAULT_INDEX`, `UV_INDEX` | No |
| Go | `GOPROXY` | No |

The other tools (Maven, Gradle, Poetry and others) give an error: configure the tool yourself and allow its host.

A `token` on pip, uv or Go is an error too: `#registries` works only with an index that needs no sign-in.

- `default: true` replaces the public registry, which then stays closed. One entry at most.
- For npm, pnpm, aube, Yarn and Bun, each entry has `default: true` or a `scope`, not both.
- `host` is the domain of `url`, with no port.
- A `token` is a [secret](../security/secrets.md#secrets): `env`, `command` or `file` on the Host. The sandbox holds a
  placeholder, sent to `host` only. A `su - agent` session does not have the variable.
- The image build installs the language itself from public hosts, not from your registry.

## Container engine

A preset installs Docker or Podman. Give it a `disk` volume to keep images and containers.

```cue
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/preset"
)

name: "containers"

volumes: docker: {kind: "disk", size: "10G"}

sandbox: mise.#Sandbox & (preset.container.docker & {#state: volumes.docker}).#use
```

For Podman, replace `docker` with `podman`. You can use one engine only.

| | `preset.container.docker` | `preset.container.podman` |
|---|---|---|
| Containers run as | `root`; `agent` is in the group `docker` | `agent`, rootless |
| Compose | `docker-compose` | none |

> [!WARNING]
> With Docker, the agent can become `root` in the sandbox. See [the limits](../security/limits.md).

- Without `#state`, the storage is in [memory](resources-and-storage.md#storage), and a stop deletes it.
- The engine pulls through the [registry proxy](../architecture/connections.md#registry-proxy), which reaches any public
  registry. The containers follow `allowOutbound`.
- With your own image, set `sandbox.containerEngine` and start the engine yourself, as in
  [host-engine](../../examples/host-engine/Boistefile.cue).

[Tutorial](../tutorials/containers.md).
