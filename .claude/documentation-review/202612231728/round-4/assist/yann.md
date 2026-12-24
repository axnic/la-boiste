# daily-driver Boistefile: result

The file is `assist/yann/Boistefile.cue` (with `memory/Dockerfile` next to it). `la-boiste check` gives 7 passed, 1 failed, 1 skipped; `la-boiste plan` runs and shows `Plan: 4 to add, 0 to change, 0 to remove, 2 to build`. Nothing was started.

## What the file does

- **Shell and tools:** `shell: "fish"`. Claude Code and Codex are installed in the managed image (`harness: {claude: true, codex: true}`).
- **Dotfiles:** `dotfiles` points at a public HTTPS repository, `ref: "main"`.
- **Git identity:** `git` with placeholder name and email. No signing key.
- **Volumes (two):** `work` (mounted at `/home/agent/work`) and `memory` (2G disk, the memory server's state).
- **Sandbox:** 4 CPUs, 8G. Network on port 443 only (GitHub, npm, PyPI, plus the Claude and Codex hosts), so strict mode stays on.
- **Secret:** `GH_TOKEN` read from `~/.config/la-boiste/github-token`, sent to `api.github.com` and `github.com` only.
- **MCP:** `memory` server (stdio, shared sessions), built from the Dockerfile in `memory/`.
- **Editor SSH:** nothing to declare. The CLI writes an `ssh_config` in its state directory; the editor uses that file.

## Decisions you need to check

1. **Tools must move into your dotfiles.** The schema refuses `tools` together with `dotfiles`. Put `node`, `ripgrep`, `gh` and `uv` in the `[tools]` table of your dotfiles' `config.toml` or `mise.toml`. `plan` does not show them, because the image build reads them. If you would rather declare the tools in the Boistefile, drop `dotfiles` and add `tools: {node: "<exact>", ripgrep: "...", gh: "...", uv: "..."}`.
2. **Only two volumes, so the Claude and Codex sign-in is not kept.** Each harness helper needs its own volume. Keeping the sign-in would take two more volumes, so I used the two you asked for: `work` and `memory`. After a recreated sandbox, sign in again. If you prefer the sign-in to survive, swap `memory` for a `claude` volume and use `(boiste.claude.#use & {#state: volumes.claude}).out` (same for Codex).
3. **Placeholders you must replace:** the dotfiles URL (`https://github.com/me/dotfiles`), the git name and the git email. I did not guess them.
4. **Token file not created.** `check` fails on `~/.config/la-boiste/github-token` because it does not exist. Create it on the Host, then run `check` again. I did not create it, since it holds a secret.
5. **SSH for the editor.** There is no Boistefile field for it. After `start`, point the editor at the `ssh_config` in the state directory (`~/.local/state/la-boiste/daily-driver/ssh_config` on macOS), host name `daily-driver`, user `agent`. VS Code is not verified; see the docs for `localServerDownload`.

## Next steps

1. Replace the dotfiles URL, the git identity and the token file path (create the token file).
2. Add the four tools to your dotfiles' mise configuration.
3. `cd assist/yann && la-boiste check`, then `la-boiste plan`.
4. `la-boiste start`, answer `y`. Then `la-boiste ssh` and sign in to Claude Code or Codex.

--- LOG ---

Files read:
- repo/examples/daily-driver/Boistefile.cue
- repo/examples/daily-driver/README.md
- repo/docs/configuration.md
- repo/docs/agent-guide.md
- repo/docs/boiste-library.md (harness and helper sections, grep and partial reads)
- repo/examples/mcp-servers/Boistefile.cue
- repo/examples/mcp-servers/memory/Dockerfile
- repo/examples/mcp-servers/.env.example
- repo/examples/fish-shell/Boistefile.cue
- repo/examples/secrets/Boistefile.cue
- repo/internal/config/schema.cue (grep only: shell, dotfiles, tools, aliases, ssh)
- repo/docs/cli/commands.md (ssh section and plan/check, partial)
- repo/docs/cli/host-integration.md, repo/docs/cli/design.md (grep only: ssh_config, state directory)
- repo/docs/sandbox/how-to-connect-an-ade.md (editor SSH)
- repo/docs/sandbox/how-to-sign-commits.md (grep only)

Hesitations, guesses and corrections:
- Tools and dotfiles cannot be combined (schema error); I put the tools in the dotfiles plan and told the user to add them there. Hesitation.
- Two volumes requested but the harnesses and the memory server need state: I kept `work` and `memory`, so harness sign-in is not persisted. Guess.
- Dotfiles URL `https://github.com/me/dotfiles` is a placeholder copied from the example. Guess.
- Git name and email are placeholders (`Your Name`, `you@example.com`). Guess, per the agent guide's "never guess".
- `harness` placed under `image.from.mise` came from the agent guide, not the schema; `plan` confirms the field works. Hesitation.
- `ripgrep` moved from the example's `packages` into the dotfiles mise tools, because the user asked for mise tools. Guess.
- `GH_TOKEN` sent to both `api.github.com` and `github.com`, following the secrets example's note about git over HTTPS. Guess.
- The memory Dockerfile is copied from the example as is. Correction: I first looked for the server definition in the example, then took the Dockerfile from it.
- `check` fails on the missing token file; I did not create it because it is a secret on the Host. Stated, not fixed.
- The editor SSH setup has no Boistefile field; I relied on the `ssh_config` documented in the state directory and did not verify VS Code. Hesitation.
- No `start` was run and no VM was touched, as instructed.
