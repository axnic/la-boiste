# Daily-driver Boistefile

The file is `assist/priya/Boistefile.cue`, with the memory server's Dockerfile in `assist/priya/memory/Dockerfile`. I ran `check` and `plan` from that folder. Nothing was started.

## Validation

- `check`: 7 passed, 1 failed, 1 skipped. The one failure is expected: the GitHub token file `~/.config/la-boiste/github-token` does not exist yet. Create it with your token, preferably a fine-grained, read-only one. Do not paste the token into the chat.
- `plan`: 6 to add, 2 to build, 0 to change, 0 to remove. No secret value is shown.

## What the file sets up

- Shell: zsh.
- Tools through mise: `neovim`, `ripgrep`, `gh`, `chezmoi` (all `latest`), plus `node` (`lang.node`, default `lts`) and `go` (`lang.go`, default `latest`). tmux comes from the system packages instead (see below).
- Claude Code and Codex, each with its own volume so its sign-in survives a rebuild.
- GitHub over HTTPS: `github.com` and `api.github.com` on port 443. The token `GH_TOKEN` is a secret, sent only to those two hosts.
- Memory MCP server: stdio, state in the `memory` volume (2G), one shared session.
- Volumes: `work` (mounted at `/home/agent/work`), `claude`, `codex`, `memory`.
- Resources: 4 CPUs and 8G of memory.

## What you need to supply before `start`

1. The GitHub token file, as above.
2. The URL of your public chezmoi repository. The file has `_dotfiles: "https://github.com/REPLACE-ME/dotfiles.git"`. Replace it.
3. Your commit name and email. `#mise.git` has `Your Name` and `you@example.com`. Replace them.
4. The hosted issue tracker. I did not add it. The host of its MCP endpoint is needed, and I did not guess it. Two more limits apply:
   - `toolset.mcp` runs local servers only, so a hosted server cannot go there.
   - OAuth sign-in for an MCP server is out of scope for la boiste. Declaring a hosted server in Claude Code, with its host in `allowOutbound`, is not verified. The commented block at the end of the file has the rule to add once you give me the host.

## Decisions to review

- **chezmoi:** the `dotfiles` field of the image refuses a chezmoi repository, and the docs say so. I used a `provision` step instead. It runs `chezmoi init --apply` as `agent` at each start. It is `optional`, so a failure is a warning and `start` still succeeds. The step is not verified on a MicroVM. Check the daemon log after the first `start` to confirm the dotfiles applied.
- **Volumes:** I read "two volumes" as `work` and `memory`. Claude Code and Codex each require their own volume, so the file has four. With only two, their sign-in would be lost at each rebuild.
- **tmux:** I did not use mise for tmux, because I could not confirm that mise's registry has it. It comes from the Wolfi package list instead. If the package name is wrong, the build fails.
- **Tool names:** `check` does not validate mise tool names, so a wrong name would only fail at build time. The names `neovim`, `gh`, `ripgrep` and `chezmoi` are assumed correct.
- **Versions:** nothing is pinned. For a repeatable image, give exact versions in `#mise.tools`, and set `lang.node` and `lang.go` to exact versions too.
- **Neovim and VS Code access:** the file needs no field for this. The CLI writes an `ssh_config` at each `start`. Neovim runs in the sandbox through `la-boiste ssh`. VS Code Remote-SSH is documented as "not known" in the repo. The ADE guide gives the settings: `remote.SSH.configFile` set to that `ssh_config`, and `remote.SSH.localServerDownload: always`.
- **Memory of the VS Code server:** unknown. I chose 8G, the daily-driver size.

## Next steps

```sh
cd <folder of the Boistefile> && la-boiste check && la-boiste plan
la-boiste start   # in your own terminal; answer y
```

After `start`: set up the git credential helper with `$GH_TOKEN` (repo docs, "give a token for a private repository"), then `la-boiste ssh`, then `claude auth login` and the `codex` sign-in. Add the MCP aggregator with `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`.

--- LOG ---

Files read (repo at `round-2/repo`):

- Directory listing of the repo, `docs/`, `examples/`, `skills/`
- `docs/configuration.md`
- `docs/agent-guide.md`
- `examples/daily-driver/Boistefile.cue`
- `examples/daily-driver/README.md`
- `examples/mcp-servers/Boistefile.cue`
- `examples/mcp-servers/README.md`
- `examples/mcp-servers/memory/Dockerfile`
- `examples/mcp-servers/.env.example`, `examples/mcp-servers/fnox.toml` (read, not used)
- `examples/full-reference/Boistefile.cue` (provision and files section)
- `docs/sandbox/how-to-connect-an-ade.md`
- `docs/sandbox/reference.md` (image, provision, and the sections on Java and the CA)
- `docs/sandbox/secrets.md` (summary and the sections on secrets)
- `docs/boiste-library.md` (products and tools table, registries)
- `docs/cli/commands.md` (check, plan, ssh)
- `docs/verification.md` (through grep: VS Code, OAuth, ssh)
- `internal/config/schema.cue` (provision and file types)
- `internal/config/boiste/mise/catalog.cue` (provision precedent for the `agent` user)
- `internal/config/boiste/mise/scm/github.cue` (hosts of `scm.github`)
- `internal/config/boiste/mise/image.cue` (tools and dotfiles rules, through grep)
- `skills/configure-sandbox/SKILL.md`
- The output of `la-boiste --help` (`bin/lb`), `check` and `plan`

Places where I hesitated, guessed or corrected:

- The `dotfiles` field refuses chezmoi, so I switched to a `provision` step (the file says `dotfiles` is "not a stow or chezmoi repository").
- The `provision` step itself is a guess from the precedent: `su -l agent` and `mise exec` are not verified, and I could not confirm `su` exists in the Wolfi image.
- "Two volumes" is interpreted as `work` plus `memory`, and the agent helpers add two state volumes.
- tmux is not in mise tools as requested: I could not confirm a mise registry entry, so I used a Wolfi package instead.
- Tool names `neovim`, `gh`, `ripgrep` and `chezmoi` are assumed correct because `check` does not validate them.
- I first wrote the memory server's build hosts as a second top-level `sandbox:` block, then moved them into the sandbox expression.
- I considered adding the hosted issue tracker as a `toolset.mcp` server, then corrected myself: `toolset.mcp` runs local servers only, and OAuth is out of scope.
- The hosted tracker's MCP host, the chezmoi URL, and the commit name and email are missing, so I left placeholders rather than guessing.
- VS Code Remote-SSH: I could not verify it, so I did not put any VS Code setting in the file. The setting names come from the ADE guide.
- Resources of 4 CPUs and 8G are my choice, copied from the daily-driver example.
- `check` fails on the missing GitHub token file, which is expected. I did not create that file.
- `start`, `rebuild`, `remove` and the volume commands were not run. The Host has no VM to start here.

The same text is saved at `$TMPDIR/tmp.NmZgDldkKH/assist/priya.md`.
