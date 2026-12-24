# Persona review: Yann (DevOps, versions everything), round 2, run 202612231728

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy: yes.** The project instructions held maintainer notes. Their first heading is `# Tech Documentation Analysis`. My context also held memory notes and background notes from the coordinator session (first line: "Quand orca_session_id:ba114683-9fbc-47e1-8d41-4bb8695c6096 aura fini, lance une review de la documentation"). I did not use them as facts. One effect: a note named a retry delay. When I read the mcp-servers example I searched the Daemon reference for it. I found no contradiction and report none.
2. **Files read outside `<WS>`: no.** I wrote only in `<WS>/work/yann/` and in this report.

Code check (the one that the brief allows): the claim "A new commit in the dotfiles repository is not seen: run `la-boiste rebuild`" (examples/daily-driver/README.md:47), set against "A step whose text did not change can come from the cache" (docs/sandbox/reference.md:48). `internal/image/gen.go` fetches the dotfiles with `ADD <url>.git#<ref>`, which is a BuildKit git source. So a rebuild can get a new commit while a cached `RUN` step stays old. The claim is consistent. In the same function I saw where the image writes the shell activation. I do not use that fact in the scores or the findings, because a reader does not see it.

## 1. Verdict

"The examples, the schema and the reference fit together well enough: I merged three examples into a file that passed `check` on the second run. But the docs do not tell me how to get a new Claude Code or Codex, because the README says `rebuild` and the reference says `rebuild` can keep the cached one. And I cannot rebuild this image identically."

## 2. Scores

**Doc score: 7/10**

| Sub-score | Value | Why |
|---|---|---|
| Goal | 9 | Stage A was done at about 38 min, in the 50 min budget, after 7 pages. Few guesses. |
| Ease | 8 | The examples copy as they are. The schema is readable and has comments. One page owns the pin policy. Facts for stage B (gh and `api.github.com`, the credential helper after a rebuild, the update of the agent CLIs) are spread over how-tos. |
| Clarity | 7 | One important contradiction (README Update against reference#image on `rebuild`), and about 8 small inconsistencies between examples, the reference and schema comments. |
| Time | 5 | Stage A fit the budget. The full scenario (stage B preparation plus my cross-checks) took about 97 min, nearly 2 times the budget. |

**Product confidence: 5/10.** I would try it this week for Claude Code alone, over SSH from a terminal. I would not move my daily setup to it yet. These steps limit the score:

- There are no replays at all (`<WS>/replays/` is empty). No stage B step has a recorded output.
- A dotfiles repository that has a mise configuration is not verified. The test used `octocat/Hello-World`, "no mise configuration in it" (verification.md:70).
- "Dotfiles that replace the fish configuration": not verified (verification.md:181).
- VS Code Remote-SSH: not verified. Adding a host in the Orca desktop app: not verified (verification.md:47-48).
- The Codex sign-in, the Codex MCP declaration, and a tool call from an agent through the aggregator: not verified.
- `gh` with a `GH_TOKEN` placeholder: not stated as verified. The verified case is `git` over HTTPS.
- An update of msb with existing data and the builder: not tested (how-to-install.md:119).
- The build cache can keep old agent CLIs, and la boiste has no command that forces new ones.
- A sign-in that stays after a new `la-boiste ssh`: not verified.

## 3. Reading log

| # | Page | Words | Words read | Mode | Min |
|---|---|---:|---:|---|---:|
| 1 | README.md | 1494 | 550 + 944 | careful + skim | 3.14 |
| 2 | examples/README.md | 760 | 760 | careful | 2.71 |
| 3 | examples/daily-driver (README + cue) | 755 | 755 | careful | 2.70 |
| 4 | examples/fish-shell (README + cue) | 342 | 342 | careful | 1.22 |
| 5 | examples/mcp-servers (README + cue + Dockerfile) | 1425 | 1022 + 403 | careful + skim | 4.15 |
| 6 | internal/config/schema.cue | 2435 | 1300 + 1135 | careful + skim | 6.06 |
| R4 | schema.cue (return: `dotfiles`, `ref`, `#Secrets` while I wrote the file) | | 487 | return | 1.11 |
| 7 | internal/config/boiste/ (README, boiste, mise, claude, codex, github) | 816 | 816 | careful | 2.91 |
| — | **First concrete result: `check` passes** | | | | |
| 8 | docs/README.md | 754 | 754 | skim | 0.94 |
| 9 | docs/sandbox/reference.md | 3510 | 1700 + 400 | careful + skim | 6.57 |
| 10 | docs/boiste-library.md | 2528 | 1050 | careful | 3.75 |
| 11 | docs/sandbox/tutorial-import-dotfiles.md | 920 | 250 + 670 | careful + skim | 1.73 |
| 12 | docs/sandbox/how-to-connect-an-ade.md | 1159 | 800 + 359 | careful + skim | 3.31 |
| R3 | how-to-connect-an-ade.md (return: Orca volumes) | | 232 | return | 1.33 |
| 13 | docs/sandbox/secrets.md | 2821 | 600 + 600 | careful + skim | 2.89 |
| 14 | docs/sandbox/network-reference.md | 3630 | 800 | careful (In short, Rules, MCP) | 2.86 |
| 15 | docs/cli/commands.md | 9578 | 1150 | search + careful (#plan) | 4.11 |
| 16 | docs/verification.md | 6150 | 1000 + 1000 | careful + skim | 4.82 |
| R2 | sandbox/reference.md (return: `PATH` of `sh -c`) | | 702 | return, skim | 1.38 |
| 17 | docs/cli/how-to-change-an-environment.md | 1192 | 800 | careful | 2.86 |
| 18 | docs/cli/how-to-install.md | 963 | 450 | careful | 1.61 |
| 19 | docs/configuration.md | 1493 | 350 | careful (one section) | 1.25 |
| 20 | docs/sandbox/how-to-work-on-a-project.md | 1737 | 650 | careful (token section) | 2.32 |
| R1 | examples/mcp-servers (return: `claude mcp add`, Codex block) | | 285 | return | 1.52 |
| 21 | docs/daemon/reference.md | 3000+ | 150 | search | 0.54 |
| 22 | docs/sandbox/how-to-sign-commits.md | — | 350 | careful (Push the commit) | 1.25 |

**Totals**

| Item | Minutes |
|---|---:|
| Reading (22 pages) | 63.7 |
| Returns (4) | 5.3 |
| Searches (8 × 0.3) | 2.4 |
| Page changes (21 × 0.5) | 10.5 |
| Actions (write the file 6, `check` fail and fix 1.5, `check` 0.3, `plan` 1.5, `plan --format mermaid` 1.5, test of the tools+dotfiles rule 1, dotfiles draft 3) | 14.8 |
| **Total** | **≈ 97 min against a budget of 50** |
| Time to the first concrete result (`check` passes) | ≈ 35 min, 7 different pages |
| Stage A complete (`plan` and mermaid) | ≈ 38 min |
| Wait time (apart, estimated, no replay) | First `start` ≈ 4 to 6 min: builder about 1 min (reference#builder), image builds 67 s for `claude` only and 129 s for 8 CLIs (reference#measures), plus the memory image. A rebuild from cache is 14 s. The README says only "some minutes". |

Different pages: 22. Returns: 4. The budget ran out at about min 50, while I prepared stage B (connect the ADE). Stage A was already done.

**Path.** README → examples/README → daily-driver → fish-shell → mcp-servers → schema.cue → (return to schema.cue: the `#Secrets` and `dotfiles` fields, while I wrote the file) → boiste helpers → **check / plan** → docs/README → sandbox/reference → boiste-library → tutorial-import-dotfiles → how-to-connect-an-ade → (return: step 1 names two Orca volumes but gives one path) → secrets → network-reference → commands#plan (to read the mermaid output) → verification → (return to sandbox/reference#environment-variables: the fish-shell README and the reference disagree on the mise tools in `sh -c`) → how-to-change-an-environment → how-to-install → configuration#how-the-configuration-changes-with-the-cli → how-to-work-on-a-project → (return to mcp-servers: get the `claude mcp add` line and the Codex block again) → daemon/reference (search) → how-to-sign-commits (cross-check of daily-driver "Limits").

**Hidden critical information, and information found too late**

- Hidden from a reader of the README: "So a `rebuild` can keep an older version of an agent CLI. La boiste has no option to build with no cache." (sandbox/reference.md:48). The README Update section says the opposite in effect (README.md:183). A reader who updates from the README thinks he got new agent CLIs.
- Found late: `gh` needs `api.github.com` in `sendTo`. This is only in how-to-work-on-a-project.md, step 2. The secrets reference example (secrets.md:89) and the mcp-servers example do not say it. I first guessed it.
- Found late: the credential helper of `git` is lost at each rebuild (how-to-work-on-a-project.md:112). For a reproducible setup it belongs in the dotfiles. No page says so.
- Found late, in verification.md only: a dotfiles repository with a mise configuration and a dotfiles `config.fish` are not verified. That is the core of my scenario.

## 4. Assistant moments

None. Yann was not blocked, and `check` messages were clear each time.

Notes for the assistant test (where a weak model can go wrong with these docs):

- It can put `tools` next to `dotfiles`. The schema refuses it, and `check` gives a clear message: `tools   # dotfiles and tools cannot be set together: the tools come from the mise configuration of the dotfiles`.
- It can copy `shell: "zsh"` and `la-boiste ssh -- zsh -lic` from daily-driver for a fish user. No page gives the fish form of `-lic`.
- It can give the memory server its own build list. `check` accepts it with no warning (I tested it: `8 passed`). reference#builder says that this recreates the builder and loses its cache at each build.
- It can use `sendTo: ["github.com"]` only, as in the secrets reference. Then `gh` sends the placeholder to `api.github.com`, which is not declared.
- The request says "one volume for the state of the agents". The docs say one volume per harness (boiste-library#harnesses, daily-driver). An assistant that follows the request literally shares one volume, and `check` accepts it.
- It can use `boiste.github.outbounds`. This adds `github.com:22` and turns strict mode off. The docs warn about this in four places, so a careful model avoids it.

## 5. Stage A: success

Files in `<WS>/work/yann/`:

- `Boistefile.cue`: managed image with `shell: "fish"`, `packages: ["jq"]` and `dotfiles` (https, `ref` set to a tag). `boiste.claude.#use` and `boiste.codex.#use`, each with its own volume. Volumes `work`, `orca`, and a `memory` disk. Resources 4 CPU / 8G. Secret `GH_TOKEN`, `from: file`, `sendTo: ["github.com", "api.github.com"]`. Allow list: `claude.outbounds`, `codex.outbounds`, and `#OnPort` 443 for `github.com`, `api.github.com` and `registry.npmjs.org`. A stdio MCP server `memory` (the Dockerfile of the example, `sessions: "shared"`). One common closed build list `_build` (`mise.base`, `mise.tools`, `mise.npm` and the 3 Docker Hub hosts) for the sandbox and the server.
- `memory/Dockerfile`: a copy of the example.
- `github-token`: a dummy value, for `check` only. Real use: `~/.config/la-boiste/github-token`.
- `dotfiles-draft/mise.toml` and `dotfiles-draft/fish/config.fish`: the root of the dotfiles repository. `[tools]` has node, ripgrep, gh and uv at exact versions. There are `[shell_alias]` entries. `[dotfiles]` holds `config.fish` and the `.gitconfig` with the credential helper.

`check`:

- Run 1: `✗ Secrets 1 error … "GH_TOKEN" = { from = file "~/.config/la-boiste/github-token"   # the file does not exist`. The docs prepared me for this: examples/README says that `check` checks "the schema and the Host files".
- Run 2, with the token file present: `Result: 8 passed, 1 skipped. yann is ready: la-boiste start`.

`plan`: `Plan: 7 to add, 0 to change, 0 to remove, 2 to build.` It shows everything I want:

- The 5 volumes.
- `shell = "fish"`, `harness = ["claude", "codex"]`, `dotfiles = "https://github.com/yann/dotfiles@v2026.12.1"`.
- `GH_TOKEN` with `send_to`.
- 9 allow rules, all on 443, with no `strict_hostnames = false` line.
- The same 12-rule build list for the sandbox and `mcp.memory`.

The sort order matches commands.md#plan. The `mcp "memory"` block does not show `transport` or `sessions`.

`plan --format mermaid`: a valid flowchart with the aggregator `http 127.0.0.1:4483/mcp`, `stdio` to memory, 5 volumes, the secret and 15 network nodes. The `github.com` node lists `api.github.com`, `api.github.com:443`, `github.com`, `github.com:443`. The bare names are the `sendTo` hosts, but they look like extra rules.

What I guessed:

1. That `gh` needs `api.github.com` in `sendTo`. Confirmed later, in how-to-work-on-a-project.
2. The Orca volumes: I made one volume on `/home/agent/orca` for both "the data of the Orca server" and the worktrees.
3. That a `config.fish` from the mise `[dotfiles]` section does not break the shell setup of the image. The docs do not say where the image writes the shell startup, and verification says "not verified".
4. That `mise.tools` covers gh, uv and ripgrep installed from the dotfiles (not from `tools`). Confirmed later in boiste-library ("verified").
5. That a tag in `dotfiles.ref` is enough. A commit hash is safer, and the docs allow both.

## 6. Stage B: commands in order

No replay exists for any step. `<WS>/replays/` is empty, and `grep -H '^| Command' <WS>/replays/*.md` matches nothing.

| # | Command | What the docs said | Replay |
|---|---|---|---|
| 1 | Push `mise.toml`, `fish/config.fish` and `git/config` to the dotfiles repository, then `git tag v2026.12.1 && git push --tags` | tutorial-import-dotfiles: `mise.toml` at the root, `[tools]`, `[shell_alias]`, `[dotfiles]`. daily-driver: pin `ref` to a tag or a commit. | Gap. verification.md:70 (no repository with a mise configuration) and :181 (fish config): not verified. |
| 2 | `mkdir -p ~/.config/la-boiste && chmod 700 …; pbpaste > ~/.config/la-boiste/github-token && chmod 600 …` | how-to-work-on-a-project, step 1 | Gap (a Host action, low risk). |
| 3 | `la-boiste check && la-boiste plan` | Done in stage A. | Run in stage A (no replay needed). |
| 4 | `la-boiste start`, then `y` at `Validate N change(s) and N build(s)? [y/N]` | how-to-change-an-environment: the prompt text. ADE how-to: the last line `ssh config: ~/.local/state/la-boiste/yann/ssh_config`. Duration: README "some minutes", reference#measures gives the build times. | Gap. I need the full output, the prompts of macOS if any, and the duration with two builds and a new builder. |
| 5 | `la-boiste ssh`, then `node --version; rg --version; gh --version; uv --version`, and `la-boiste ssh -- gh --version` | reference#environment-variables: `sh -c` has the mise shims. The fish-shell README says "call the shell". | Gap. |
| 6 | `claude` (paste the code) | secrets#sign-in-of-an-agent-cli: verified | Gap (no replay file, even though verification.md says verified). |
| 7 | `codex login --device-auth`, or `la-boiste ssh yann -L 1455:localhost:1455` then `codex login` | secrets#sign-in-of-an-agent-cli: not verified | Gap. |
| 8 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp && claude mcp list`. Codex: `[mcp_servers.boiste] url = …` in `~/.codex/config.toml` | mcp-servers#connect-the-agent: `claude mcp list` connected is verified. The exact `add` line, Codex and a tool call are not verified. | Gap. |
| 9 | `git config --global credential.https://github.com.helper …` (or from the dotfiles), `gh auth status`, `git clone https://github.com/…` | how-to-work-on-a-project: steps 4 and 5 | Gap. `gh` with a placeholder is not stated as verified. |
| 10 | VS Code: `remote.SSH.configFile` = `~/.local/state/la-boiste/yann/ssh_config`, `remote.SSH.localServerDownload` = `always`, connect to `yann` | how-to-connect-an-ade#vs-code-remote-ssh: not verified | Gap. |
| 11 | Orca: Settings > Hosts, host `yann`, the `ssh_config` of the state directory, user `agent` | how-to-connect-an-ade#connect-orca. The server is verified. The desktop "add host" is not verified. | Gap. |
| 12 | Add a tool: edit `mise.toml` (`fd = "10.2.0"`), tag `v2026.12.2`, set `ref` in the Boistefile, then `la-boiste check && la-boiste plan` (expect `~ hash … # start rebuilds it`), then `la-boiste start` | how-to-change-an-environment#which-command-applies-the-change. Only the volumes stay. A new commit on the same `ref` needs `rebuild`. | Gap. I need to see the plan diff on `dotfiles` and `hash`, the rebuild time, that the 5 volumes keep their files, and that Claude is still signed in. |
| 13 | Update la boiste: download the new tag (README Install with `TAG=v0.0.x`, or `mise use -g github:axnic/la-boiste@<version>`), read the release notes, then `la-boiste check`, `la-boiste plan`, `la-boiste rebuild` | how-to-change-an-environment#apply-a-change-after-an-update-of-the-cli, configuration.md#how-the-configuration-changes-with-the-cli | Gap. The docs do not say if the agent CLIs change (build cache). |
| 14 | Update msb: `la-boiste list`, `la-boiste stop yann`, `msb stop lb-builder`, `curl -fsSL https://install.microsandbox.dev \| sh -s -- --version 0.8.<n>`, `msb --version`, `la-boiste check` | how-to-install#update-msb. "Not tested: an update of msb with existing data." | Gap. |

## 7. Replay gaps

1. `la-boiste start`, first start of a managed image with `claude` and `codex`, dotfiles with mise tools and fish, a Dockerfile MCP server and one shared closed build list. I need to see: the approval screen, both builds, the creation of the builder, the duration, and the last line (the `ssh_config` path).
2. `la-boiste ssh` into fish, then the four tools in the interactive shell and in `la-boiste ssh -- <tool> --version`. I need to see: the versions, `$SHELL`, the aliases from `[shell_alias]`, and that the `config.fish` from `[dotfiles]` is in place and mise is still active.
3. A real dotfiles repository with a mise configuration in a closed build (verification.md:70). I need to see: the `mise install` lines and no refused host.
4. `codex login --device-auth` and the `-L 1455` variant. I need to see: the URL, success, and `auth.json` in the `codex` volume.
5. `claude mcp add …`, then a tool call to `memory_*` by Claude Code, then the same from Codex. I need to see: the tool list with the `memory_` prefix, a write, and a read back after a `stop`/`start`.
6. `gh auth status` and `gh api user` with the `GH_TOKEN` placeholder. I need to see: success, and that `echo $GH_TOKEN` gives `LB_PH_GH_TOKEN`.
7. VS Code Remote-SSH with the `ssh_config` of the state directory and `localServerDownload: always`. I need to see: the connection, the memory use of the server, and a terminal as `agent`.
8. Orca desktop: add the host in Settings > Hosts. I need to see: the deploy over `scp`, and the worktrees under `/home/agent/orca/workspaces` after a rebuild.
9. Change of `dotfiles.ref`, then `plan`, then `start`. I need to see: the diff, the rebuild time, the volumes intact, and the sign-in of the agents still valid.
10. Update of the CLI (vN → vN+1) on a running environment, then `check`, `plan`, `rebuild`. I need to see: whether `claude --version` changes.
11. Update of msb 0.8.5 → 0.8.x with existing volumes and builder. I need to see: `check`, `start`, the volumes, and whether the builder must be removed.

## 8. Answers to the questions of the persona file

### Q1. Contradictions between the reference, the examples and the schema

1. **Update of the agent CLIs.** README.md:183 says "`la-boiste rebuild` builds the image again." sandbox/reference.md:48 says "So a `rebuild` can keep an older version of an agent CLI. La boiste has no option to build with no cache."
2. **mise tools in `sh -c`.** examples/fish-shell/README.md:29 says "To get the tools of `mise`, call the shell: `fish -ic 'jq --version'`." sandbox/reference.md:131 says "Its `PATH` has the mise shims, because the image sets `ENV PATH` (verified 2026-12-23, msb 0.8.5)", and examples/daily-driver/README.md:45 says "The mise shims are in `PATH`."
3. **`PATH` row.** sandbox/reference.md:121 says "`PATH` | Includes `/home/agent/.local/bin`". The text 10 lines lower says that the shims are in `PATH` too. The table is incomplete.
4. **`SSH_AUTH_SOCK` condition.** sandbox/reference.md:120 gives the condition "SSH login session of `agent`". how-to-connect-an-ade.md:101 says "With no signing key, the sandbox has no SSH agent, and the variable is empty."
5. **Schema comment.** schema.cue:352 says "(see "_sandboxSendToError" and "_mcpSendToError")". The schema defines `sandbox: _sendToError` and `toolset: mcp: servers: (n): _sendToError`.
6. **Schema comment.** schema.cue:299 says "SSH to a host is not verified (docs/verification.md)". verification.md (In short) lists "`git` clone and push over SSH with a deploy key" as verified. Only an SSH dotfiles URL is not verified.
7. **Orca volumes.** how-to-connect-an-ade.md:65 says "Declare a volume for the data of the Orca server and a volume for the worktrees", but it gives one path only (`/home/agent/orca`).
8. **Mermaid secret edge.** commands.md:261 says "with the one destination that receives it". The output edge says "value sent only on api.github.com, github.com", and the `github.com` network node lists the bare `sendTo` hosts next to the real rules.
9. **Not pinned list.** configuration.md:71 lists what is not pinned: "the base image, the system packages and the `latest` version of an agent CLI". sandbox/reference.md#builder adds the builder image (`alpine:3.21`, "a tag, not pinned by digest") and BuildKit from the Alpine mirrors. The list on configuration.md is incomplete, not wrong.

What agrees (checked):

- mise.cue and the boiste-library table (hosts and their purpose).
- The claude and codex helpers and their reference sections.
- The dotfiles/tools rule in the schema, daily-driver, the tutorial and the `check` message.
- The MCP restart delay: "1 s, doubling up to 30 s" in mcp-servers and daemon/reference.md:102.
- The `plan` sort order and attributes against commands.md#plan.
- The push over SSH: daily-driver "Limits" against how-to-sign-commits#push-the-commit.

### Q2. What is stable and what is not

- **Format and CLI.** Pre-1.0: "The format of the file can change between two releases" (configuration.md). A breaking commit has the type `+!`, `~!` or `-!`. There are release notes and no CHANGELOG. `check` names each refused field. No deprecation period is promised. This is clear.
- **la boiste and msb.** `v0.0.x` is "Built and tested" with msb 0.8.5. Other 0.8.x versions are "Targeted, not tested", and 0.9+ is "not known" (README#compatibility). `check` shows the msb version but does not compare it. This is clear and honest.
- **At an update of the CLI.** Read the notes, then `check`, `plan`, `rebuild`, then `stop`/`start` (how-to-change-an-environment). Step 4 "(or `rebuild` in step 3)" is ambiguous. Nothing says if the agent CLIs become new (cache).
- **At an update of msb.** Stop the environments and `lb-builder`, then use the install script with `--version`. Do not use `msb update`. "Not tested: an update of msb with existing data": copy the volumes first. This is clear.
- **Pin la boiste itself.** The docs show only `mise use -g github:axnic/la-boiste@latest`, or the release URL with `TAG`. I infer the pinned form; the docs do not show it.

### Q3. Can he rebuild identically? No

Not pinned:

- The Wolfi base (`latest`).
- The apk packages, including `nodejs-24` of a harness.
- The agent CLIs. They come from npm `latest`, and the schema has no version field for them.
- The builder image `alpine:3.21` (a tag) and BuildKit from the Alpine mirrors.
- The version of msb. `check` does not enforce it.
- The result also depends on the layer cache of the builder.
- In the example MCP Dockerfile: `node:24-alpine` and an unpinned `npm install -g`.

Pinned or pinnable:

- `mise` (SHA-256 in the CLI).
- The tools, with exact versions in the dotfiles `mise.toml`.
- `dotfiles.ref`, with a commit. A tag can move.
- An existing image by `@digest` (the schema accepts it).

`Boistefile.lock` records only the SSH host keys, not the resolved versions.

The docs state the way out: a Dockerfile image with digests and pinned versions, and `#install: false`. With it, Yann loses the git identity and signing key of the managed image.

## 9. Journal

| Min | What I do | What blocks or reassures me |
|---|---|---|
| 0–3 | README | Reassured: the Compatibility table, the Update section, and the Status section say plainly what is not verified. |
| 3–6 | examples/README | Good: commit `Boistefile.lock`. Its content is only host keys. |
| 6–9 | daily-driver | A good base. The dotfiles must be a mise repository, not a chezmoi one: I must add a `mise.toml` to my repository. This is stated, and I accept it. |
| 9–11 | fish-shell | `shell: "fish"`. "call the shell" for the mise tools: noted. |
| 11–16 | mcp-servers | The memory server, the common `_build`, `sessions: "shared"`: clear, and the "why" is given. |
| 16–24 | schema.cue, then a return | Readable, with comments. I note the stale comment names and the broad SSH wording. There is no version field for a harness. |
| 24–27 | boiste helpers | `github.outbounds` adds `:22`. The warning is clear. |
| 27–35 | Write the file, `check` | The first `check` fails on the missing token file (expected). The second passes. |
| 35–38 | `plan`, mermaid | Everything that I want is there. `sessions` is missing. The bare hosts in the mermaid output look odd. |
| 38–45 | docs/README, sandbox/reference | Good: one owner for the pin policy. Bad: "rebuild can keep an older version of an agent CLI". How do I update Claude Code? |
| 45–50 | boiste-library, dotfiles tutorial | Reassured: gh, uv and ripgrep need `base` + `tools` ("verified"). The mise `[dotfiles]` section is the route for `config.fish`. |
| ~50 | Budget reached | Stage A is done. I would continue stage B in a second session. |
| 50–56 | how-to-connect-an-ade, then a return | VS Code is not verified. Orca needs 3G or more. Two volumes but one path. |
| 56–62 | secrets, network-reference | `sendTo` and the strict rules: clear. |
| 62–72 | commands#plan, verification, then a return to the reference | My core path (mise dotfiles with fish) is not verified. The `sh -c` PATH statements disagree. |
| 72–80 | change-an-environment, install, configuration | The update procedures are clear, apart from step 4 and the cache. There is no `@version` example for mise. |
| 80–90 | work-on-a-project, a return to mcp-servers, daemon ref, sign-commits | gh needs `api.github.com`. The credential helper is lost at a rebuild. The retry delays agree. |
| 90–97 | Dotfiles draft | Ready to try, with low product confidence. |

## 10. Findings

1. `[severity: important]` `[type: doc]`
   - Where: README.md:183.
   - What happened: "**The image.** The agent CLIs are not pinned. `la-boiste rebuild` builds the image again." sandbox/reference.md:48 says: "So a `rebuild` can keep an older version of an agent CLI. La boiste has no option to build with no cache."
   - Expected: the Update section gives the real way to get new agent CLIs.
   - Fix: in README#update, say that `rebuild` can keep the cached agent CLIs, and give the action that gets new versions (or link to sandbox/reference.md#image).
2. `[severity: important]` `[type: product]`
   - Where: sandbox/reference.md:48.
   - What happened: "La boiste has no option to build with no cache." Nothing in la boiste refreshes Claude Code or Codex for sure.
   - Expected: one command that rebuilds with new agent CLIs.
   - Fix: add `rebuild --no-cache`, or break the cache of the harness install step at each `rebuild`.
3. `[severity: important]` `[type: doc]`
   - Where: verification.md:181 and sandbox/reference.md#image.
   - What happened: "Dotfiles that replace the fish configuration. | Not verified". No page says which startup files the managed image writes for each `shell` (mise activation, hand-over to the login shell). So a reader cannot tell whether a `config.fish` from the mise `[dotfiles]` section conflicts with them.
   - Expected: the reference lists the files that the image writes for each shell.
   - Fix: add a row "Shell startup" to sandbox/reference.md#image with these paths, and say whether a dotfile in `~/.config/fish` replaces them.
4. `[severity: minor]` `[type: doc]`
   - Where: examples/fish-shell/README.md:29.
   - What happened: "To get the tools of `mise`, call the shell: `fish -ic 'jq --version'`." This contradicts sandbox/reference.md:131, "Its `PATH` has the mise shims, because the image sets `ENV PATH` (verified 2026-12-23, msb 0.8.5)", and daily-driver:45.
   - Expected: one statement.
   - Fix: say that the mise tools work in `sh -c` through the shims, and that `fish -ic` is needed for the aliases only.
5. `[severity: minor]` `[type: doc]`
   - Where: sandbox/reference.md:121.
   - What happened: "| `PATH` | Includes `/home/agent/.local/bin` | Always |". The mise shims folder is missing from the row.
   - Fix: add the shims folder to the `PATH` row.
6. `[severity: minor]` `[type: doc]`
   - Where: sandbox/reference.md:120.
   - What happened: "| `SSH_AUTH_SOCK` | `/run/lb/ssh-agent.sock` | SSH login session of `agent` |". how-to-connect-an-ade.md:101 says "With no signing key, the sandbox has no SSH agent, and the variable is empty."
   - Fix: add "and the file declares `git.sign`" to the condition.
7. `[severity: minor]` `[type: doc]`
   - Where: internal/config/schema.cue:352.
   - What happened: `(see "_sandboxSendToError" and "_mcpSendToError")`. These fields do not exist. The rule is `sandbox: _sendToError` and `toolset: mcp: servers: (n): _sendToError`.
   - Fix: use the real field names in the comment.
8. `[severity: minor]` `[type: doc]`
   - Where: internal/config/schema.cue:299.
   - What happened: "SSH to a host is not verified (docs/verification.md)". verification.md lists the clone and push over SSH as verified.
   - Fix: write "A dotfiles URL over SSH is not verified".
9. `[severity: minor]` `[type: doc]`
   - Where: docs/sandbox/how-to-connect-an-ade.md:65.
   - What happened: "Declare a volume for the data of the Orca server and a volume for the worktrees." It gives only one path, `/home/agent/orca`.
   - Fix: give the path of the Orca server data, or say that the one volume on `/home/agent/orca` holds both.
10. `[severity: minor]` `[type: doc]`
    - Where: docs/configuration.md:71.
    - What happened: "The CLI does not pin the base image, the system packages and the `latest` version of an agent CLI." The list omits the builder image (`alpine:3.21`, a tag), BuildKit from the Alpine mirrors, the layer cache and the msb version.
    - Fix: complete the list, or link to sandbox/reference.md#builder and #image as the full list.
11. `[severity: minor]` `[type: doc]`
    - Where: docs/cli/how-to-install.md:87.
    - What happened: `mise use -g github:axnic/la-boiste@latest`. A user who pins versions has no example with a fixed version.
    - Fix: add the form with a version (`@v0.0.<n>`), and say that msb must still match README#compatibility.
12. `[severity: minor]` `[type: doc]`
    - Where: docs/cli/how-to-change-an-environment.md:100.
    - What happened: "4. If the environment runs, run `la-boiste stop` then `la-boiste start` (or `rebuild` in step 3), so that the Daemon has the new version." It is not clear whether the `rebuild` of step 3 already restarted the Daemon.
    - Fix: "If you ran `rebuild` in step 3, the Daemon has the new version. Else run `stop`, then `start`."
13. `[severity: minor]` `[type: doc]`
    - Where: examples/README.md:40.
    - What happened: `cue vet -c ../../internal/config/schema.cue Boistefile.cue`. This works in `examples/` (it has `cue.mod` and the `boiste` link). No page says how to vet a Boistefile in a personal folder that imports `la-boiste.dev/boiste`, or how to make an editor CUE LSP resolve the import. This is a guess: `cue` is not installed here.
    - Fix: one line that says `la-boiste check` is the validator outside the repository, or how to get the package.
14. `[severity: minor]` `[type: product]`
    - Where: sandbox/reference.md:32.
    - What happened: "Prefer one common list for the sandbox and the servers". `check` accepts different build lists with no warning (tested: `Result: 8 passed, 1 skipped`).
    - Fix: add a `check` warning when two build lists differ.
15. `[severity: minor]` `[type: product]`
    - Where: `plan` output (commands.md#plan lists the attributes).
    - What happened: the `mcp "memory"` block shows no `transport` and no `sessions`, so I cannot confirm `sessions: "shared"` from the plan.
    - Fix: add `transport` and `sessions` to the `mcp` block of `plan`.
16. `[severity: minor]` `[type: product]`
    - Where: docs/cli/commands.md:261.
    - What happened: "with the one destination that receives it". The mermaid output gives the edge "value sent only on api.github.com, github.com", and the `github.com` network node lists the bare `api.github.com` and `github.com` next to the rules `…:443`. They read as extra rules.
    - Fix: show the `sendTo` hosts only on the secret edge, and fix the words "one destination".
17. `[severity: minor]` `[type: doc]`
    - Where: docs/sandbox/secrets.md:89.
    - What happened: the example `sendTo: ["github.com"]` for `GH_TOKEN`. That `gh` needs `api.github.com` is only in how-to-work-on-a-project.md, step 2.
    - Fix: add one comment line in the example: "add `api.github.com` if the agent uses `gh`".
18. `[severity: minor]` `[type: doc]`
    - Where: examples/daily-driver/README.md:45 and sandbox/reference.md:131.
    - What happened: only `la-boiste ssh -- zsh -lic '<command line>'` is given. For `shell: "fish"`, the fish-shell README uses `fish -ic` (no `-l`), and no page says if that form has `SSH_AUTH_SOCK`.
    - Fix: write "`<login shell> -lic`", and give the fish form.
19. `[severity: minor]` `[type: doc]`
    - Where: docs/sandbox/how-to-work-on-a-project.md:112.
    - What happened: "The file `~/.gitconfig` is not in a volume, so run this command again after a rebuild."
    - Expected: a durable way.
    - Fix: say that the helper can go in the dotfiles (mise `[dotfiles]` with `~/.gitconfig`), so that it survives a rebuild.
20. `[severity: important]` `[type: replay-gap]`
    - Where: `<WS>/replays/`.
    - What happened: the folder is empty. Not one stage B step of this scenario has a recorded run: `start`, `ssh`, sign-ins, the MCP declaration, VS Code, Orca, the change of dotfiles, the update of the CLI, the update of msb.
    - Fix: record replays 1 to 11 of section 7.
21. `[severity: important]` `[type: replay-gap]`
    - Where: verification.md:70.
    - What happened: "manual closed build with `https://github.com/octocat/Hello-World` (no mise configuration in it)". The daily-driver core (tools from the dotfiles mise configuration) is not verified end to end.
    - Fix: build daily-driver with a real dotfiles repository that has `[tools]` and `[dotfiles]`.

## 11. What works well (keep it)

- The examples merge as they are. daily-driver, fish-shell and mcp-servers combined into a valid file at the first schema check. The comments in the files explain the "why", for example the strict-mode note on port 22.
- The `check` output points at the exact field, with the reason inline (`# the file does not exist`, `# dotfiles and tools cannot be set together…`).
- schema.cue reads well: a layout header, conventions, one comment per field, and clear rules across fields.
- One page owns the pin policy (sandbox/reference.md#image), and configuration.md#how-the-configuration-changes-with-the-cli states the 0.x policy honestly.
- The boiste-library `mise` table says which tools each host list covers, with "(verified)" for gh, uv and ripgrep.
- README#compatibility and how-to-install#update-msb (do not use `msb update`; use `--version`; data after an update not tested) are precise.
- The `plan` output matches commands.md#plan exactly: attributes, sort order, the last line.
- verification.md gives one statement per row, with the evidence and the action to verify it.
- The MCP restart delay is the same in the example and in the Daemon reference.
