# daily-driver Boistefile: done, one check error left

The file is at `assist/priya/Boistefile.cue`. `check` passes except for one error, the GitHub token file, which you have to create. `plan` runs and shows 4 to add, 2 to build. I did not run `start`.

## Result of `check`

```
✓ Configuration  parsed, valid against the schema
✓ Volumes        2 declared, 2 mounted
✓ Network        11 rules, none opens the local network
✗ Secrets        1 error: GH_TOKEN, file ~/.config/la-boiste/github-token does not exist
✓ Image          sandbox: Dockerfile, mcp memory: Dockerfile
✓ MCP servers    1 declared
Result: 7 passed, 1 failed, 1 skipped (1 error). Nothing was started.
```

Create the token file and run `check` again. I did not create it, because it holds a credential that you must make.

## What the file does

- **zsh**: `#mise.shell: "zsh"`.
- **Tools through mise**: `neovim`, `tmux`, `node`, `go`, `ripgrep`, `gh`, plus `chezmoi` for your dotfiles. All are `"latest"`. `node` gets `packages: {libatomic: true}`, which it needs.
- **Node and Go registries at run time**: `(lang.node & {#install: false}).#use` and `(lang.go & {#install: false}).#use` open `registry.npmjs.org`, `proxy.golang.org` and `sum.golang.org`. The tools are declared once, in `tools`. `buildOutbound` adds `dl.google.com:443` for the Go archive at build time.
- **Claude Code and Codex**: `agentic.claude` and `agentic.codex`, each with its own volume.
- **GitHub over HTTPS**: `scm.github.#use`, opens `github.com:443` and `api.github.com:443` only.
- **GitHub token**: secret `GH_TOKEN` from `~/.config/la-boiste/github-token`, sent only to `github.com` and `api.github.com`.
- **Dotfiles**: a `provision` step runs `chezmoi init` then `chezmoi update` over HTTPS at each start. It is optional, so a failure is a warning.
- **MCP `memory`**: stdio server, `sessions: "shared"`, built from the Dockerfile in `assist/priya/memory/`, copied from the repo example.
- **Resources**: 4 CPUs, 8G. The guide sizes compilers and build tools this way.
- **SSH for neovim and VS Code**: no change to the file. `start` writes an `ssh_config` in the state directory. Neovim works through `la-boiste ssh`. VS Code points `remote.SSH.configFile` at that file. See the caveats below.

## Not done, and why

1. **Hosted issue-tracker MCP with OAuth: not in the file.** `toolset.mcp` runs local servers only. The docs say a hosted server "is not part of it" and that its use is "not known". I also do not know which tracker or domain you mean. Once you tell me the domain, I can add the `allowOutbound` rule. Then in the sandbox run `claude mcp add --transport http <name> <url>`. Whether the OAuth callback works there is not verified.
2. **Two volumes means the two sign-in volumes.** A harness requires its own volume (`#state` is mandatory for Claude and Codex), so `claude` and `codex` are the two. The code folder `work` is not persisted: clone from GitHub after each rebuild. If you want `work` persisted too, that is a third volume.
3. **The memory server has no state volume.** A volume would be a third one, so its data lives only in its MicroVM. A recreated MCP VM loses the memory file.
4. **Chezmoi is not a supported dotfiles format here.** The `dotfiles` key is a mise-configuration repository. For chezmoi, the docs say to use a `provision` step, which I did. It is untested: no run has done it.

## Placeholders to replace before `start`

- `git: {name: "Your Name", email: "you@example.com"}`
- `YOUR-USER/YOUR-DOTFILES` in the `provision` step.
- The token file `~/.config/la-boiste/github-token`.

## Caveats

- **Tool versions are not pinned.** You did not give versions, and I cannot check current releases from here. The docs say a prefix or `latest` does not pin. Tell me the versions and I will set them exactly.
- **Tool names are not validated.** `check` does not check mise tool names. `tmux` in particular may not exist under that name in the mise registry. A wrong name fails at build time, not at check time.
- **`GH_TOKEN` may not reach a login shell.** The verification table says a placeholder env variable was lost in `su -l`. The credential helper that `git` uses reads `$GH_TOKEN`, so check it in a `la-boiste ssh` session.
- **VS Code over SSH is not verified.** The docs say it is "not known". Set `remote.SSH.localServerDownload: always` so the sandbox needs no extra host.
- **Strict mode stays on.** Everything is on port 443. Neither SSH on port 22 nor any other port is open.

## Next steps for you

1. Replace the three placeholders above and create the token file.
2. `cd assist/priya && la-boiste check`, then `la-boiste plan`.
3. `la-boiste start`, then `la-boiste ssh`, `claude auth login`, and the Codex sign-in.

--- LOG ---

Files read:
- repo/docs/agent-guide.md
- repo/docs/configuration.md
- repo/examples/daily-driver/Boistefile.cue and README.md
- repo/examples/mcp-servers/Boistefile.cue and memory/Dockerfile
- repo/docs/sandbox/secrets.md (OAuth section, grep)
- repo/docs/sandbox/how-to-connect-an-ade.md
- repo/docs/sandbox/reference.md (grep: provision, tools, dotfiles)
- repo/docs/verification.md, repo/docs/security-model.md (grep)
- repo/internal/config/boiste/mise/hosts/hosts.cue
- repo/internal/config/boiste/mise/catalog.cue (buildHosts)
- repo/internal/config/boiste/mise/image.cue (grep)
- repo/internal/config/boiste/mise/agentic/codex.cue (grep `#state` on all harnesses)
- repo/internal/config/boiste/mise/lang/go.cue, node.cue (head), use.cue (grep)
- `bin/lb --help` and `bin/lb --version` (command output only)
- Also ran `bin/lb check` and `bin/lb plan` in assist/priya.

Hesitations, guesses and corrections:
- "Two volumes": read as the two sign-in volumes, since each harness needs its own. Code is not persisted.
- Chezmoi: the docs support mise config repos, not chezmoi. I used a `provision` step. Untested; URL is a placeholder.
- Hosted OAuth MCP: not supported by `toolset.mcp`. Left out; tracker domain unknown, not guessed.
- Memory server: copied the example Dockerfile. No state volume, to stay at two volumes.
- Tool versions: chose `"latest"` (no pin) because none were given and I cannot verify current releases.
- Tool names (`tmux`, `neovim`, `ripgrep`, `gh`): not checked; `check` does not validate them.
- Correction 1: the first plan had no run-time registries for node or go. Added `lang.node` and `lang.go` with `#install: false`.
- Correction 2: the first plan's build list had no `dl.google.com`. Added via `#mise.buildOutbound`.
- Git name and email: placeholders, per the agent guide, not guessed.
- Resources 4 CPUs / 8G: chosen from the agent guide's sizing rule for compilers, not from your request.
- Token file missing makes `check` fail. Expected; left for you.
- `GH_TOKEN` in a login shell: the verification table says it may be lost. Flagged, not fixed.
- Auto-mode check rejected one Write without a verdict. Reissued it alone.
