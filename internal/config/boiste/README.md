# boiste

Helpers that a `Boistefile.cue` file can import. The draft plan is that the CLI carries this package, so that the import works with no file to copy.

| Name | Value |
|---|---|
| `boiste.outbounds.Anthropic` | The hosts of Claude Code, on port 443 |
| `boiste.outbounds.OpenAI` | The hosts of Codex, on port 443 |
| `boiste.outbounds.Google` | The hosts of Gemini CLI, on port 443 |
| `boiste.outbounds.GitHubCopilot` | The hosts of GitHub Copilot CLI, on port 443 |
| `boiste.outbounds.Qwen` | The hosts of Qwen Code, on port 443 |
| `boiste.outbounds.OpenCode` | The hosts of the OpenCode Console, on port 443 |
| `boiste.outbounds.GitHub` | `github.com` (ports 443 and 22) and `api.github.com:443` |
| `boiste.outbounds.GitLab` | `gitlab.com`, on ports 443 and 22 |
| `boiste.outbounds.Bitbucket` | `bitbucket.org` (ports 443 and 22) and `api.bitbucket.org:443` |
| `boiste.outbounds.Codeberg` | `codeberg.org`, on ports 443 and 22 |
| `boiste.outbounds.AzureDevOps` | `dev.azure.com:443` and `ssh.dev.azure.com:22` |
| `boiste.outbounds.SourceHut` | `git.sr.ht`, on ports 443 and 22 |
| `boiste.knownHosts.GitHub`, `.GitLab`, `.Bitbucket`, `.Codeberg`, `.SourceHut` | The domain of the forge, with `"auto"`, for `knownHosts` |
| `boiste.outbounds.mise.base` | Build hosts (port 443, and 80 for the Alpine mirrors): Wolfi packages, mise, Node |
| `boiste.outbounds.mise.github` | Build hosts (port 443): tools that mise downloads from GitHub |
| `boiste.outbounds.mise.npm` | Build hosts (port 443): agent CLIs from npm |
| `boiste.#ClaudeCode` | `#volume`: the variable and the mount that keep the sign-in of Claude Code |
| `boiste.#Codex` | `#volume`: `CODEX_HOME` and its mount |
| `boiste.#GeminiCLI` | `#volume`: the mount of `~/.gemini` |
| `boiste.#CopilotCLI` | `#volume`: `COPILOT_HOME` and its mount |
| `boiste.#QwenCode` | `#volume`: the mount of `~/.qwen` |
| `boiste.#Auggie` | `#volume`: the mount of `~/.augment` |
| `boiste.#OpenCode` | `#volume` and `#configVolume`: the mounts of `~/.local/share/opencode` and `~/.config/opencode` |
| `boiste.#Goose` | `#volume` and `#configVolume`: the mounts of `~/.local/share/goose` and `~/.config/goose` |
| `boiste.#OnPort` | A list of hosts, each one limited to one port |

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

sandbox: allowOutbound: list.Concat([boiste.outbounds.Anthropic, boiste.outbounds.GitHub, ["registry.npmjs.org"]])
```

The `mise` helpers come from one test of a first build. Not all of their domains are proved necessary. A helper lists a source: take only the ones that your image needs.

An agent helper is a function, as `#OnPort`: give the volume in `#volume` and embed `out` in `sandbox`. `out` holds `env` and `mounts`. The outputs of several helpers merge, so one `sandbox` can embed several of them:

```cue
sandbox: {
	(boiste.#ClaudeCode & {#volume: volumes.claude}).out
	(boiste.#OpenCode & {#volume: volumes.opencode, #configVolume: volumes["opencode-conf"]}).out
}
```

OpenCode and goose take two volumes: `#volume` keeps the data and `#configVolume` keeps the settings, in different folders. The paths and the hosts of the agent helpers come from the documentation of each harness, with the source in `harness.cue`. They are not tested in a sandbox. Auggie and goose have no `outbounds` entry: the Augment host is not in its documentation, and goose uses the provider that you select.

The forge helpers are in `forges.cue`, with the source of each host. They are not tested in a sandbox. Port 22 is for git over SSH, and the egress filter can block SSH. The `knownHosts` helpers unify: `knownHosts: boiste.knownHosts.GitHub & boiste.knownHosts.GitLab`. For these forges, the CLI reads the host keys from a source of the forge over HTTPS. Azure DevOps has no `knownHosts` helper: its keys come from a scan of its SSH server (trust on first use).

A helper opens network access. Read `la-boiste plan` to see the final list.
