# daily-driver: Boistefile ready, one prerequisite before `start`

The file is in `assist/yann/`: `Boistefile.cue` and `memory/Dockerfile`. `check` passes except for the GitHub token file, which you have not created yet. `plan` runs: 4 to add, 2 to build, nothing started.

## What is set

- **Shell and tools:** `fish` is the login shell. node, ripgrep, gh and uv come from your dotfiles, through mise. The Boistefile cannot declare `tools` when `dotfiles` is set (schema error), so these four tools must be in your dotfiles repository (`config.toml` or `mise.toml`, section `[tools]`).
- **Dotfiles:** `https://github.com/me/dotfiles`, ref `main`. Replace the URL with yours. Pin `ref` to a tag or commit for a repeatable image.
- **Agents:** Claude Code and Codex, each with its own volume (`claude`, `codex`), so sign-in and history survive a rebuild.
- **Memory MCP server:** `toolset.mcp.servers.memory`, built from `memory/Dockerfile` (`@modelcontextprotocol/server-memory`), `sessions: "shared"` because its state is a single file.
- **GitHub token:** secret `GH_TOKEN`, read from `~/.config/la-boiste/github-token`, sent only to `github.com` and `api.github.com`. The sandbox sees the placeholder `LB_PH_GH_TOKEN`.
- **Network:** Claude and Codex hosts, plus HTTPS (443) only to GitHub, npm and PyPI (`pypi.org`, `files.pythonhosted.org`, `release-assets.githubusercontent.com` for uv). Strict mode stays on: no port-22 rule.
- **Editor SSH:** nothing in the Boistefile. `la-boiste start` writes an `ssh_config` in the state directory; your editor connects with it (see the next section).
- **Resources:** 4 CPUs, 8 GB (the example's size, not the 2 GB default).

## Before `start`

1. Put your GitHub fine-grained token (Contents read/write, only the repository you want) in a file, on the Mac:
   ```sh
   mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste
   pbpaste > ~/.config/la-boiste/github-token && chmod 600 ~/.config/la-boiste/github-token
   ```
   Do not paste the token in chat. If you do, revoke it.
2. In `Boistefile.cue`, replace `Your Name` and `you@example.com` (git identity for the commits). I did not guess your address.
3. Replace `https://github.com/me/dotfiles` with your dotfiles repository, and make sure it declares node, ripgrep, gh and uv.
4. Run `la-boiste check`, then `la-boiste plan`, then: `cd <folder> && la-boiste start`.

## After `start`

- In the sandbox, `git` needs the token once (lost on rebuild):
  ```sh
  git config --global credential.https://github.com.helper '!f() { echo username=<your GitHub user>; echo "password=$GH_TOKEN"; }; f'
  ```
- Sign in to the agents: `claude auth login`, and `codex login --device-auth` (not verified for Codex).
- Editor over SSH: in your editor, use the `ssh_config` that `start` prints (in `~/.local/state/la-boiste/daily-driver/ssh_config`), host `daily-driver`, user `agent`. Do not copy the entry into `~/.ssh/config`. For VS Code, set `remote.SSH.configFile` to that file and `remote.SSH.localServerDownload` to `always`: VS Code is not verified by the project.
- Connect the MCP aggregator (`http://127.0.0.1:4483/mcp`) from a sandbox session:
  ```sh
  claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp
  ```
  and for Codex, in `~/.codex/config.toml`: `[mcp_servers.boiste]` with `url = "http://127.0.0.1:4483/mcp"`. The project says these two lines are not fully verified.

## Trade-offs you should decide on

- **Two volumes, as you asked.** `claude` and `codex` are the volumes, so the work folder `~/work` is not persisted: a rebuild loses local clones. Re-clone from GitHub. Adding a `work` volume means a third volume (`volumes.work` plus `mounts: "/home/agent/work": volumes.work`).
- **Memory server has no volume.** Its memory file lives on the server's own disk, lost when that VM is recreated (rebuild, remove). A volume would be a third one.

## Not verified

- `start` was not run (it creates VMs). The sandbox, fish, and the memory server are unverified on this machine.
- The `check` error is the missing token file only. Nothing else failed.

--- LOG ---

Files read:
- `repo/examples/daily-driver/README.md`, `repo/examples/daily-driver/Boistefile.cue`
- `repo/docs/configuration.md`
- `repo/docs/agent-guide.md`
- `repo/examples/fish-shell/README.md`, `repo/examples/fish-shell/Boistefile.cue`
- `repo/examples/mcp-servers/README.md`, `repo/examples/mcp-servers/Boistefile.cue`, `repo/examples/mcp-servers/memory/Dockerfile`
- `repo/examples/secrets/README.md`, `repo/examples/secrets/Boistefile.cue`
- `repo/docs/sandbox/how-to-connect-an-ade.md`
- `repo/docs/sandbox/how-to-work-on-a-project.md`
- `repo/docs/boiste-library.md` (sections Harnesses and Build hosts)
- Grep only: `repo/docs/verification.md`, `repo/docs/security-model.md`, `repo/docs/cli/host-integration.md`, `repo/docs/glossary.md`, `repo/docs/sandbox/tutorial-import-dotfiles.md`, `repo/internal/config/schema.cue`
- `bin/lb --help`, `bin/lb --version`, `bin/lb check` and `bin/lb plan` (run in `assist/yann`)

Hesitations, guesses and corrections:
- The request says `lb`, the binary's help says `la-boiste`. `bin/lb` is a wrapper around `lb.real`; I used `bin/lb`, which works.
- Hesitation: the request says "two volumes" but names three things to keep (Claude, Codex, work). I chose `claude` and `codex` (one per harness, as the docs require) and left the work folder unpersisted. Reported as a trade-off.
- Correction: the example says `tools` is a schema error with `dotfiles`. So the four tools go in the dotfiles repository, not in the Boistefile. Reported.
- Guess avoided: git identity is a placeholder. The example's `me@example.org` is not used.
- Guess: the dotfiles URL is a placeholder (`github.com/me/dotfiles`); I cannot see your repository.
- Hesitation: "SSH access for my editor" has no Boistefile field. The SSH target comes from `ssh_config` written by `start`. I chose that and did not add a port or an sshd rule.
- Hesitation: I did not copy the example's `openssh-keygen`/`jq` packages or the signing key, since the request has no signing.
- Guess: `api.github.com` is in `sendTo` and `allowOutbound` because `gh` is a tool you want. I did not use `boiste.github.outbounds`, since it adds port 22 and turns strict mode off.
- Guess: the memory server has no volume, and I dropped the example's `MEMORY_FILE_PATH` env var. Its default file path inside the server's disk is unverified.
- Hesitation: I left the token file path at the documented default instead of creating it. Creating it would have meant a secret written outside the allowed folder, so `check` fails until you create the file. I did not create it.
- Guess: resources 4 CPUs and 8 GB from the example, not the 2 GB default. VS Code server memory is unverified.
- Not verified and labelled as such: `claude mcp add` and the Codex `config.toml` line (README says not fully verified), VS Code over SSH, `codex login --device-auth`, fish as login shell.
