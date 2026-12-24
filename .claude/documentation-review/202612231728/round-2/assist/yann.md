# Daily driver: Boistefile, check and plan

The Boistefile is at `$TMPDIR/lb-documentation-review/202612231728/round-2/assist/yann/Boistefile.cue`, with the MCP memory server's Dockerfile in `.../assist/yann/memory/Dockerfile`. Nothing in `repo/` changed.

`check`: the schema is valid, the 2 volumes are mounted, and the network has 9 rules. It fails on 2 host files that do not exist on this machine: `~/.ssh/lb_signing.pub` (commit signing key) and `~/.config/la-boiste/github-token` (GitHub token). Create them, then run `check` again. I did not run `start`.

`plan`: 4 to add, 2 to build. The sandbox gets fish, `openssh-keygen`, the dotfiles at `https://github.com/me/dotfiles@main`, Claude Code and Codex, the `GH_TOKEN` secret sent to `github.com` and `api.github.com`, and 9 outbound rules. The MCP server `memory` is built from its Dockerfile, with `sessions: "shared"`.

Three things differ from your request:

1. **Tools are not in the Boistefile.** The schema refuses `tools` together with `dotfiles`. The tools (node, ripgrep, gh, uv) go in the `[tools]` table of the mise configuration in your dotfiles repository. `plan` does not show them, and I could not check them. I dropped `ripgrep` from `packages`.
2. **Two volumes, not three.** `work` holds the code. `agent` holds the state of both Claude Code and Codex. Each is mounted at its own path (`/home/agent/.claude`, `/home/agent/.codex`). The docs advise one volume per harness, and sharing one is untested. If you need separate volumes, the count becomes three.
3. **The memory server has no volume.** Its file (`MEMORY_FILE_PATH=/data/memory.json`) is lost when its MicroVM is recreated. Keeping it needs a fourth volume, a `disk` in the example.

Editor SSH: the Boistefile has no field for it. The CLI writes `ssh_config` in the state directory. Point the editor at that file, with the host name of the environment (`daily-driver`). `start` prints the path. Nothing goes in `~/.ssh`.

Git push: port 443 only, so push over HTTPS. The SSH agent route needs a port 22 rule, which this file does not add.

--- LOG ---

Files read:
- repo/examples/daily-driver/Boistefile.cue, README.md
- repo/internal/config/schema.cue
- repo/docs/cli/host-integration.md (SSH config and state directory)
- repo/docs/sandbox/how-to-connect-an-ade.md (grep only: host name, `ssh -F`)
- repo/docs/sandbox/secrets.md (first 80 lines)
- repo/docs/sandbox/how-to-work-on-a-project.md (token section, lines 78-115, and grep)
- repo/docs/sandbox/reference.md (grep only: builder and memory lines)
- repo/examples/mcp-servers/Boistefile.cue, README.md, memory/Dockerfile
- repo/examples/full-reference/Boistefile.cue (lines 28-60, 185-245)
- repo/examples/fish-shell/Boistefile.cue
- repo/internal/config/boiste/mise.cue, claude.cue, codex.cue (grep), boiste.cue (header)
- repo/docs/cli/commands.md (grep for `check`: no match)

Hesitations and corrections:
- Tools and dotfiles conflict: I moved the tools to the dotfiles mise config instead of the Boistefile. Ripgrep left `packages`.
- Volumes: I used two, shared by the two harnesses, against the docs' advice. Plan accepts it; the outcome is unverified.
- Memory server: no volume, since the request allows two. Its state is lost on recreation.
- Editor SSH: no Boistefile field exists. I used the `ssh_config` from the state directory and the environment name as host name. I took the host name from how-to-connect-an-ade.md, which I read only partly.
- Secret file path: I used `~/.config/la-boiste/github-token` from the token how-to, not a path of my own.
- `check`: it fails on two missing host files. I could not create them (outside the assist folder), so `check` is not fully green. Schema and plan are verified; host-file existence is not.
- Command reference: `commands.md` grep for `check` returned no match, so I did not verify the `check` output against that page.
