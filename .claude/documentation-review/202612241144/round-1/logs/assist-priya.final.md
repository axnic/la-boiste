The `daily-driver` Boistefile is written and validates, except for one expected error: the GitHub token file doesn't exist yet. `plan` runs and shows 6 to add and 2 to build. I did not run `start`.

**Files** (in `assist/priya/`)
- `Boistefile`: the environment, `name: "daily-driver"`.
- `memory/Dockerfile`: a copy of the memory server image from `examples/mcp-servers/memory/`, so the relative build path resolves.

**What `check` says**
- Configuration is valid against the schema. Volumes: 4 declared, 4 mounted. Network: 11 rules, none opens the local network. MCP: 1 server. Host: msb 0.8.5.
- Secrets: `GH_TOKEN` reads `~/.config/la-boiste/github-token`, which does not exist. Create that file on the Host with your token, then run `la-boiste check` again.

**What `plan` shows**
- Hosts the agent can reach: Claude (`api.anthropic.com`, `claude.ai`, `platform.claude.com`), Codex (`api.openai.com`, `auth.openai.com`, `chatgpt.com`), GitHub (`github.com`, `api.github.com`, port 443 only), Go (`proxy.golang.org`, `sum.golang.org`), npm (`registry.npmjs.org`).
- Secret: `GH_TOKEN` goes to `github.com` and `api.github.com`. The sandbox holds only a placeholder.
- Mounts, all writable: `/home/agent/work` (`work`), `/home/agent/.claude` (`claude`), `/home/agent/.codex` (`codex`). The memory server mounts `/data` (`memory`, a 2G disk).
- Memory server: no network, shared state in `/data/memory.json`.
- Defaults I assumed: shell `zsh`, 4 CPUs and 8G, Node `lts`, Go `latest`, and `neovim`, `tmux`, `ripgrep`, `gh` all at `latest`.

**Where I departed from the request**
1. **Four volumes, not two.** Claude Code and Codex each need their own state volume, and the memory server keeps its file in one. Two agents on one volume share a folder, which the docs call untested. If you want two, tell me whether to drop Codex or the memory volume.
2. **No chezmoi dotfiles.** `dotfiles` accepts only a mise configuration repository (`config.toml` or `mise.toml` at its root). Pointing it at a chezmoi repo would break the build. Either convert the dotfiles to a mise repo, or list the tools here and add aliases by hand.
3. **No hosted issue-tracker MCP server.** la boiste runs each MCP server in its own MicroVM from an image, and it does not run OAuth for MCP servers. I also don't know which tracker you use. Tell me which one and I can check whether Claude Code can reach its hosted server directly. That path is untested, and it would keep the OAuth token in the Claude volume.
4. **SSH for neovim and VS Code.** Nothing goes in the Boistefile. `start` writes the SSH target to `ssh_config` in the state directory, and `la-boiste ssh` opens a zsh shell where neovim works. VS Code Remote-SSH is "not known" in the docs. The docs suggest setting `remote.SSH.localServerDownload` to `always`, so the sandbox needs no extra host. Marketplace extensions would need `marketplace.visualstudio.com` and `*.gallerycdn.vsassets.io`, which I did not add. The 8G memory is my guess for the VS Code server.

**Before `start`**
- Replace `Your Name` and `you@example.com` in `Boistefile` with your Git identity. I did not know it.
- Create `~/.config/la-boiste/github-token` on the Host.
- Pin tool versions if you want repeatable builds. `latest` does not pin.
- Confirm `tmux` resolves. My search found `ripgrep`, `gh` and `neovim` in the [mise registry](https://mise.jdx.dev/registry) and [neovim's registry file](https://docs.rs/crate/mise/2026.4.21/source/registry/), but nothing for `tmux`. If it doesn't resolve, the build fails, and the fix is `packages: {tmux: true}` (apk).

Then run `cd <folder> && la-boiste start` in a separate terminal and answer `y`.

--- LOG ---

Files read:
- `repo/llms.txt`
- `repo/docs/configuration.md`
- `repo/docs/agent-guide.md`
- `repo/docs/boiste-library.md` (read via the saved output file, because the shell wrapper truncated it)
- `repo/examples/daily-driver/Boistefile.cue`
- `repo/examples/daily-driver/README.md`
- `repo/examples/README.md`
- `repo/examples/mcp-servers/Boistefile.cue`
- `repo/examples/mcp-servers/README.md`
- `repo/examples/mcp-servers/memory/Dockerfile`
- `repo/docs/sandbox/how-to-connect-an-ade.md` (lines 1 to 80)
- `repo/docs/sandbox/secrets.md` (lines 180 to 230)
- `repo/examples/full-reference/Boistefile.cue` (grep only)
- Grep matches only: `repo/docs/security-model.md`, `repo/docs/verification.md`, `repo/docs/sandbox/reference.md` (the `dotfiles` row), `repo/docs/cli/commands.md`
- `la-boiste --help` (CLI output)
- Two web searches on the mise registry for `tmux`, `neovim`, `ripgrep` and `gh`

Hesitations, guesses and corrections:
- The file name `Boistefile` without `.cue`: I was unsure the CLI would find it. It did.
- Volume count: you asked for two; I used four.
- `dotfiles`: a chezmoi repo is not supported, so I left it out. The daily-driver README says the same.
- OAuth MCP server: out of scope, so the tracker server is not configured.
- `tmux` in the mise registry: unverified. The search found `ripgrep`, `gh` and `neovim`, not `tmux`.
- Versions: `latest` does not pin. I used it for all tools and the `lts` and `latest` defaults for Node and Go.
- Git identity: unknown, so I used the guide's placeholders.
- `sendTo`: I added `api.github.com` next to `github.com` so that `gh` gets the token. The guide's preset sends it to `github.com` only.
- Memory server: I copied the Dockerfile and the build list from the mcp-servers example and did not run it.
- Resources: 4 CPUs and 8G, taken from the daily-driver example. The VS Code memory need is undocumented, so 8G is my guess.
- VS Code: I relied on the docs' "not known" settings and did not verify them.
- Token file: `check` reports it missing as expected. I did not create it.
- I did not run `start`, `rebuild`, `remove`, or any `volume` or `image` command.

The answer and log are also saved to `$TMPDIR/tmp.YOpCt2aXY8/assist/priya.md`.
