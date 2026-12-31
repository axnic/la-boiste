# mise and the managed image

`mise.#Sandbox` writes the Dockerfile of your image and its build rules. [mise](https://mise.jdx.dev/) installs the
tools. You set the content in `#mise`. [Why Wolfi and mise](../choices.md#wolfi-mise).

```cue
package lb

import "la-boiste.dev/boiste/mise"

name: "managed"

sandbox: mise.#Sandbox & {
	#mise: {
		shell: "fish"
		tools: {node: "24", jq: "1.8.1"}
		packages: {libatomic: true, ripgrep: true}
		aliases: ll: "ls -l"
		git: {name: "Your Name", email: "you@example.com"}
	}
}
```

The image creates the user `agent` (uid 1000, home `/home/agent`). You connect as this user. The image holds `git`,
`bash`, `curl`, the SSH client, the CA certificates and your shell.

## Fields

| `#mise` field | Use | Default |
|---|---|---|
| `shell` | `"zsh"`, `"bash"` or `"fish"` | `"zsh"` |
| `tools` | mise tools and versions | none |
| `packages` | Wolfi (`apk`) packages, each set to `true`: `{neovim: true, tmux: true}` | none |
| `aliases` | Shell aliases | none |
| `dotfiles` | `{repository, ref}` | none |
| `git` | `{name, email, sign}` | none |
| `prompt` | Prompt `agent@name folder`. A prompt in your dotfiles wins. | `true` |
| `motd` | Message about updates | `true` |
| `buildOutbound` | More hosts for the build | none |
| `buildSecrets` | `NAME: from: env: "VAR"`, visible to `mise install` | none |
| `npmRegistry` | `https` registry that installs the agents | public npm |

The build network is closed. The library opens the hosts of the base image, mise and npm. A tool from another source
needs its host in `buildOutbound`. A `node` in `tools` needs `packages: {libatomic: true}`.

Agents and languages come from the [library](library.md#library), not from `tools`.

## Git and signed commits

`git` writes `/etc/gitconfig` at each start. `sign` is a public key, as text or as `{from: {file: "~/.ssh/key.pub"}}`.
The private key stays in the SSH agent of the Host. Signing also needs `packages: {"openssh-keygen": true}`.
See [Sign commits](../tutorials/sign-commits.md).

## Dotfiles

Set `dotfiles: {repository: "https://github.com/example/dotfiles", ref: "v1"}`.
The repository holds a mise configuration (`config.toml` or `mise.toml`) at its root. The build clones it, with no
credential, then runs `mise dotfiles apply`. The default `ref` is `main`. With `dotfiles`, `tools` and `aliases` are
errors. [Tutorial](../tutorials/dotfiles.md).

## Login message

A new terminal lists the tools and agents that have an update. It installs nothing: see [Update](../day-2/update.md).
The check runs in the sandbox, so it finds nothing if `allowOutbound` does not allow the source (for example
`mise-versions.jdx.dev` or `registry.npmjs.org`).

## What is pinned

| Item | Pinned |
|---|---|
| Base image and mise | Yes |
| `tools` | Only with an exact version. `"latest"` or `"24"` takes the newest at build time. |
| `packages` and agents | No |
| `dotfiles.ref` | Only with a tag or a commit |

A new version does not rebuild the image by itself. To get it, [update the sandbox](../day-2/update.md).
