The `daily-driver` Boistefile is written and passes `check` except for one error: the GitHub token file does not exist yet. `plan` runs (6 to add, 2 to build). I did not run `start`. Four requested items differ from the request, and the reasons are below.

**Files** (in `assist/priya/`)
- `Boistefile`: the environment (`name: "daily-driver"`).
- `memory/Dockerfile`: a copy of the memory server image from `examples/mcp-servers/memory/`, so that the relative build path resolves.

**What `check` says**
- Configuration: valid against the schema. Volumes: 4 declared, 4 mounted. Network: 11 rules, none opens the local network. Image: 2 Dockerfiles. MCP: 1 server. Host: msb 0.8.5.
- Secrets: `GH_TOKEN` reads `~/.config/la-boiste/github-token`, which does not exist. Create that file on the Host (one line, the token), then run `la-boiste check` again.

**What `plan` shows** (`Plan: 6 to add, 0 to change, 0 to remove, 2 to build.`)
- Hosts the agent can reach: Claude (`api.anthropic.com`, `claude.ai`, `platform.claude.com`), Codex (`api.openai.com`, `auth.openai.com`, `chatgpt.com`), GitHub (`github.com`, `api.github.com`, both on 443 only), Go (`proxy.golang.org`, `sum.golang.org`), npm (`registry.npmjs.org`).
- Secret: `GH_TOKEN` from the token file, sent to `github.com` and `api.github.com`. The sandbox holds a placeholder only.
- Mounts (all writable): `/home/agent/work` (`work`), `/home/agent/.claude` (`claude`), `/home/agent/.codex` (`codex`), `/data` in the memory server (`memory`, a 2G disk).
- Memory server: no network, `sessions: "shared"`, state in `/data/memory.json`.
- Builds: the sandbox image and the memory image. The build hosts are in the plan.
- Defaults I assumed: shell `zsh`; 4 CPUs and 8G memory; Node.js `lts`; Go `latest`; tools `neovim`, `tmux`, `ripgrep`, `gh` all `latest`.

**Where I departed from the request**
1. **Four volumes, not two.** Claude Code and Codex each need their own state volume (the docs say to give each harness its own), and the memory server keeps its file in a volume. With the two volumes you asked for, the two agents would share one folder, which the docs say is untested. If you want two, tell me which to drop: Codex, or the memory server's persistence.
2. **No dotfiles from your chezmoi repository.** `dotfiles` accepts only a mise configuration repository (`config.toml` or `mise.toml` at its root), not chezmoi. Pointing it at your repo would fail the build. Your options: convert the dotfiles to a mise repo and set `dotfiles: {repository: "https://…", ref: "main"}` (this excludes `tools` and `aliases`), or keep the tools listed in this file and add the aliases by hand.
3. **No hosted issue-tracker MCP server.** la boiste runs each MCP server in its own MicroVM, from an image, over stdio or streamable-http. It does not run OAuth for an MCP server (`docs/sandbox/secrets.md#oauth-of-mcp-servers`). Also, I do not know which tracker you use. Once you tell me the tracker, I can check whether its hosted server can be reached directly by Claude Code. That path needs its host allowed and the token kept in the Claude volume, and I have not tested it.
4. **SSH for neovim and VS Code.** Nothing goes in the Boistefile: `la-boiste start` writes the SSH target to `ssh_config` in the state directory, and `la-boiste ssh` opens a zsh shell (neovim works there). VS Code Remote-SSH is marked "not known" in the docs. The docs suggest `remote.SSH.localServerDownload` set to `always` in VS Code, so the sandbox needs no extra host. Extensions from the Marketplace need `marketplace.visualstudio.com` and `*.gallerycdn.vsassets.io` (not added; wildcard matching is unknown). The 8G of memory is my guess for the VS Code server, which the docs do not size.

**Before `start`, you must do these**
- Replace `Your Name` and `you@example.com` in `Boistefile` with your real Git identity. I did not know them, and the guide says to use placeholders and tell you to replace them.
- Create `~/.config/la-boiste/github-token` on the Host with a token that can read your repositories.
- Pin the tool versions if you want repeatable builds. `latest` does not pin a version.
- Check `tmux` (see the log below): run `la-boiste start` and then `mise registry tmux` inside the sandbox.

Then run `cd <folder> && la-boiste start` in a separate terminal and answer `y` to the plan. The memory server's Dockerfile is in `memory/`.

**Remaining risks**
- I did not confirm that `tmux` resolves in the mise registry. The registry search found `ripgrep` and `gh`, and found a `neovim` entry, but nothing for `tmux` (see [the mise registry](https://mise.jdx.dev/registry) and the [neovim registry file](https://docs.rs/crate/mise/2026.4.21/source/registry/)). If it does not resolve, the build fails and the fix is an `apk` package (`packages: {tmux: true}`).
- Nothing was built or started, so the agent CLIs, the memory server, and the mise tools are unverified in a real sandbox.

--- LOG ---

Files read:
- `repo/llms.txt`
- `repo/docs/configuration.md`
- `repo/docs/agent-guide.md`
- `repo/docs/boiste-library.md` (read through the saved output file, since the shell wrapper truncated it)
- `repo/examples/daily-driver/Boistefile.cue`
- `repo/examples/daily-driver/README.md`
- `repo/examples/README.md`
- `repo/examples/mcp-servers/Boistefile.cue`
- `repo/examples/mcp-servers/README.md`
- `repo/examples/mcp-servers/memory/Dockerfile`
- `repo/docs/sandbox/how-to-connect-an-ade.md` (lines 1 to 80)
- `repo/docs/sandbox/secrets.md` (lines 180 to 230)
- `repo/examples/full-reference/Boistefile.cue` (grep only)
- Grep matches only, no full read: `repo/docs/security-model.md`, `repo/docs/verification.md`, `repo/docs/sandbox/reference.md` (the `dotfiles` row), `repo/docs/cli/commands.md`
- `la-boiste --help` (CLI output)
- Web search, two queries, on the mise registry for `tmux`, `neovim`, `ripgrep` and `gh`

Hesitations, guesses and corrections:
- The `Boistefile` file name without `.cue`: I was unsure the CLI would find it. It did (`Checking daily-driver  Boistefile`).
- Volume count: you asked for two; I used four (see departure 1).
- `dotfiles`: a chezmoi repository is not supported, so I left it out (departure 2). The example's README says the same.
- OAuth MCP server: out of scope, so the tracker server is not configured (departure 3).
- Tool `tmux`: unverified in the mise registry. Search found `ripgrep`, `gh` and `neovim`, not `tmux`.
- Versions: `latest` does not pin. I used it for all tools, plus the defaults `lts` (Node) and `latest` (Go). You need to choose exact versions.
- Git identity: unknown, so I used the guide's placeholders.
- `sendTo`: I added `api.github.com` next to `github.com` so that `gh` gets the token. The preset in the guide sends it to `github.com` only.
- Memory: I copied the Dockerfile and the build list from the `mcp-servers` example. I did not check the memory server against a real run.
- Resources: 4 CPUs and 8G, taken from the daily-driver example. The VS Code memory need is undocumented (my guess).
- VS Code: I relied on the docs' "not known" settings and did not verify them.
- The token file: `check` correctly reports it missing. I did not create it, since a secret does not belong in the work folder.
- I did not run `start`, `rebuild`, `remove` or any `volume` or `image` command.
