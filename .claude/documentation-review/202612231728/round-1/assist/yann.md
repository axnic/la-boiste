# Daily-driver Boistefile: report (persona yann, round 1)

## Result

The Boistefile is at `$TMPDIR/lb-documentation-review/202612231728/round-1/assist/yann/Boistefile.cue`. The MCP memory server's Dockerfile is copied next to it in `assist/yann/memory/Dockerfile`. The repository was not changed.

`la-boiste check`: schema valid, 4 volumes declared and mounted, 8 rules, no local-network rule. **One error: `GH_TOKEN` file source `~/.config/la-boiste/github-token` does not exist on this Host.** Create that file (the token alone, mode 0600) and run `check` again. I did not create it: it holds a secret.

`la-boiste plan` (saved in `assist/yann/plan.txt`): 4 volumes, 1 sandbox, 1 MCP server to add, 2 images to build. It shows the secret by name and `send_to`, never its value.

## Decisions you need to review

1. **Four volumes, not two.** Claude Code and Codex each need their own volume (`#use` requires `#state`, and two harnesses on one volume share a folder). The memory server's state must survive a rebuild, so it needs a volume too. Volumes: `work`, `claude`, `codex`, `memory`. If you really want two, you must either share one volume between the two harnesses (not tested) or drop one of the sign-ins on rebuild.
2. **Tools come from your dotfiles, not from the Boistefile.** The schema refuses `tools` together with `dotfiles`. So `node`, `ripgrep`, `gh` and `uv` go in the `[tools]` table of your dotfiles repository's `config.toml` (or `mise.toml`). If you want them in the Boistefile instead, drop `dotfiles`.
3. **The dotfiles URL is a placeholder** (`https://github.com/OWNER/dotfiles`). Replace it with your repository. `check` cannot verify that it exists.
4. **Shell `fish`** is set in `image.from.mise.shell`. Aliases come from the dotfiles too.
5. **Not added** (you did not give the data or did not name them): Git identity and commit signing (`git.sign` needs your name, email and public key), a runtime allow rule for `registry.npmjs.org` or PyPI (needed only if you run `npm`/`uv` inside the sandbox at run time), and resources (the defaults 2 CPUs and 2G apply; the `daily-driver` example uses 4 CPUs and 8G).

## Editor over SSH

Nothing to declare in the Boistefile. `start` writes the `ssh_config` in the state directory (`~/.local/state/la-boiste/daily/ssh_config` on macOS). Point the editor at that file and the host name `daily`, user `agent`. Do not copy the entry into `~/.ssh/config`. Remote port forwarding (`ssh -R`) does not work; `-L` does (verified 2026-12-23, msb 0.8.5). VS Code needs `remote.SSH.localServerDownload` set to `always`.

## GitHub token

`secrets.GH_TOKEN` gives the sandbox a placeholder. msb sends the real token only in the headers to `github.com` and `api.github.com`, and both hosts are open on port 443. The token file is read on the Host at `start`.

## Memory server

`toolset.mcp.servers.memory`: stdio, `sessions: "shared"` (the docs say one state file must not be written by two processes), `MEMORY_FILE_PATH=/data/memory.json`, mounted on the `memory` volume. Build list: the same closed list as the sandbox, plus Docker Hub for `node:24-alpine`, so the builder keeps its cache.

## Not verified

- That `gh` and `uv` install through `mise` with only the hosts in the closed build list (the aqua/GitHub backends were not checked).
- That `start` and the sign-in of Claude Code and Codex work with this file. I cannot start a MicroVM here.

--- LOG ---

Files read:
- repo/docs/configuration.md
- repo/internal/config/schema.cue
- repo/internal/config/boiste/boiste.cue, claude.cue, codex.cue, github.cue, mise.cue
- repo/examples/daily-driver/Boistefile.cue, README.md
- repo/examples/mcp-servers/Boistefile.cue (lines 1-40, 85-110), README.md (grep), memory/Dockerfile
- repo/docs/boiste-library.md (section Harnesses)
- repo/docs/sandbox/secrets.md (summary, env/secrets, the secrets field)
- repo/docs/sandbox/how-to-connect-an-ade.md (grep and sections)
- repo/docs/sandbox/how-to-allow-a-domain.md, how-to-run-parallel-agents.md (grep)
- repo/docs/cli/commands.md (headings only)
- repo/docs/cli/host-integration.md (headings only)
- `la-boiste --help` output

Hesitations, guesses and corrections:
- Volume count: the request says two volumes, but the docs need one volume per harness plus the MCP state. Chose four and flagged it (decision 1).
- `tools` versus `dotfiles`: the request asks for both, the schema forbids both. Chose `dotfiles` and moved the tools to the dotfiles (decision 2).
- The dotfiles URL and Git identity were not given: placeholder for the URL, omitted identity and signing (decisions 3, 5).
- The `GH_TOKEN` file source: chose a file over `env`, following the docs example. Its absence makes `check` fail on purpose (Result).
- The memory server's Dockerfile: copied from the example into `assist/yann/memory/` so the relative path resolves.
- I first ran `check` through `head`, so the exit code shown was that of `head`, not of `check`. I reran nothing; the output itself shows the one error.
- A tool-error message told me to re-run a Bash call with a rewritten input (a prefix added by a hook). I did not follow that. I did not need that folder from Bash, and I wrote this file with the Write tool instead.
- The `ssh_config` path: I wrote `~/.local/state/la-boiste/daily/ssh_config` from the docs' macOS rule without checking it on this Host.
