# Review of the documentation: persona Yann (round 1, run 202612231728)

Workspace: `$TMPDIR/lb-documentation-review/202612231728/round-1`.
Work folder: `<WS>/work/yann/`.

## 0. Context check

1. **Did my context contain notes about la boiste before I read the clean copy?** Yes. My context had a project instruction file (first heading: `# Tech Documentation Analysis`). It has a map of where each fact is in the docs. It also had auto-memory notes with the first line `- [Assisted-by trailer](feedback-assisted-by-trailer.md) — commits use "Assisted-by:", never "Co-Authored-By:"`. I did not use them. I found every fact below by following links from `<WS>/repo/README.md` or with a grep, as a reader does. The notes can still have shaped which checks I thought of first. So the findability data is approximately reliable, not perfect.
2. **Did I read a file outside `<WS>`?** No repository or documentation file. I ran `mise dotfiles --help`, `msb --version` and `msb update --help` on the Host. They confirm that a command exists, as the brief allows. I wrote only the report file outside `<WS>`.

Note: `<WS>/replays/` is **empty** in this round. Every stage B step is a replay gap.

## 1. Verdict

"The schema, the helpers and the examples got me to a `Boistefile.cue` that passed `check` on the first try, and the pin policy is honest. But I used my whole budget and 12 pages to get there, and I found real contradictions in the reference: 'no port = all ports', SSH key advice. A whole stage B with VS Code, Codex and an msb update has no test and no replay."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 7 | Stage A done, `check` passed on the first try, `plan` shows everything that I want. But I finished at about 50 min (the full budget) and at exactly 12 pages (the limit). |
| Ease | 7 | The examples and the schema are excellent entry points. The facts for my scenario are on 12 pages: harness volumes, build hosts for `gh`/`uv`/`ripgrep`, `sendTo` hosts, ADE memory, Orca volume, common build list. |
| Clarity | 6 | Several contradictions between the schema, the examples and the reference (see §8, Q1). One of them is about security (the signing key). |
| Time | 6 | About 50 min to stage A. Stage B and my questions took about 43 more minutes. |

**Product confidence: 5/10.** "Do I use it this week as my daily driver?" Maybe, but only for Claude Code over Orca, not as my full setup. These steps limit it:

- No replay exists for any stage B step (`start`, `ssh`, `rebuild`, update).
- VS Code Remote-SSH: "Not verified".
- Orca desktop application adding the host: "Not verified". Only the Orca server through the `orca` CLI is verified.
- Codex sign-in (device code, `-L 1455` or API key): "Not verified".
- A public HTTPS dotfiles repository **with a mise configuration** is not verified. The verified run used `octocat/Hello-World`, with no mise configuration. The mise path was verified only with a local throwaway repository.
- Dotfiles that replace the fish configuration: "Not verified".
- An agent calling an MCP tool, and the `claude mcp add` declaration after a rebuild: "Not verified".
- msb versions other than 0.8.5: "not verified".
- The Claude sign-in after a new `la-boiste ssh`: "Not verified".

## 3. Reading log

Speeds: careful 280 wpm, skim 800 wpm, +0.5 min for each change of page, 0.3 min for each search, 0.5 min + about 20 % reread for each return.

### Before the first concrete result (stage A)

| # | Page | Words | Words read | Mode | Min |
|---|---|---:|---|---|---:|
| 1 | `README.md` | 1600 | 900 careful (In short, Compatibility, Requirements, Update, Status), 700 skim | careful + skim | 4.1 |
| 2 | `examples/README.md` | 736 | 736 | careful | 3.1 |
| 3 | `examples/daily-driver/` README + Boistefile | 742 | 742 | careful | 3.2 |
| 4 | `examples/fish-shell/` README + Boistefile | 342 | 342 | careful | 1.7 |
| 5 | `examples/mcp-servers/` README + Boistefile + Dockerfile | 1420 | 1100 careful, 300 skim | careful | 4.8 |
| 6 | `internal/config/schema.cue` | 2417 | 1000 careful (`#Config`, `_workload`, `#Mise`, `#Secrets`, `#Outbound`), rest skim | careful + skim | 5.9 |
| 7 | `internal/config/boiste/*.cue` + README (boiste, claude, codex, mise, github) | ~800 | ~750 | careful | 3.2 |
| 8 | `docs/README.md` | 754 | 754 | skim | 1.5 |
| 9 | `docs/sandbox/tutorial-import-dotfiles.md` | 920 | 500 careful (steps 1, 2, 5), 420 skim | careful + skim | 2.8 |
| 10 | `docs/boiste-library.md` | 2519 | ~700 (In short, Harnesses intro, Build hosts) | careful | 3.0 |
| 11 | `docs/sandbox/secrets.md` | 2791 | ~750 careful (In short, The `secrets` field, Constraints), 200 skim | careful + skim | 3.5 |
| 12 | `docs/sandbox/how-to-connect-an-ade.md` | 1159 | ~1000 | careful | 4.1 |
| R1 | Return to `examples/daily-driver/Boistefile.cue` (copy `#OnPort` block) | 255 | ~50 | return | 0.7 |
| R2 | Return to `examples/mcp-servers/Boistefile.cue` (copy `_build` and the memory server) | 372 | ~80 | return | 0.8 |
| S | Searches: `gh` and `sendTo` in boiste-library and secrets | | | search ×2 | 0.6 |
| A | Write `Boistefile.cue`, `memory/Dockerfile`, `dotfiles/mise.toml` | | | action | 5.0 |
| A | `check` (passed on the first try) | | | action | 0.5 |
| A | `plan`, `plan --format mermaid`, read them | | | action | 1.5 |

**Totals for stage A:** reading 40.9 min, searches 0.6, returns 1.5, actions 7.0. **Total ≈ 50 min against a budget of 50.** First concrete result (`check` passes) at ≈ 48.5 min. Different pages before the first result: **12** (the limit). Returns: 2. Wait time: none (no MicroVM).

### After stage A (stage B and my questions, over budget)

| # | Page | Words | Words read | Mode | Min |
|---|---|---:|---|---|---:|
| 13 | `docs/cli/commands.md#plan` (9578 words, In short + section table) | 9578 | 500 careful, 900 skim | search + careful | 3.7 |
| 14 | `docs/cli/design.md` (legend of the diagram) | — | ~150 | search | 1.3 |
| 15 | `docs/sandbox/reference.md` (In short, Builder, Image, What survives) | 3496 | ~1320 | careful | 5.2 |
| 16 | `docs/cli/how-to-change-an-environment.md` | 1168 | ~1100 | careful | 4.4 |
| 17 | `docs/configuration.md#how-the-configuration-changes-with-the-cli` | 1493 | ~350 | careful | 1.8 |
| 18 | `docs/cli/how-to-install.md` (msb, mise, removal) | 686 | ~300 | search + careful | 1.9 |
| 19 | `docs/sandbox/network-reference.md` (#rules, #strict-mode) | 3565 | ~1400 | careful | 5.5 |
| 20 | `docs/verification.md` (6186 words, In short + section list) | 6186 | ~1200 | search ×3 + careful | 5.7 |
| 21 | `docs/sandbox/how-to-sign-commits.md` | — | ~200 | search | 1.5 |
| 22 | `docs/cli/troubleshooting.md` (Daemon version) | — | ~150 | search | 1.3 |
| 23 | `docs/daemon/reference.md` (retry delay, to check a contradiction) | — | ~100 | search | 1.1 |
| 24 | `examples/full-reference/` README + Boistefile | 1154 | 1154 | careful | 4.6 |
| 25 | `SECURITY.md` (supported versions) | — | ~100 | search | 0.8 |
| A | Four variant files and `check`/`plan` (dotfiles+tools, shared volume, library example, rule with no port) and a copy of full-reference | | | action | 4.0 |

**Totals after stage A:** ≈ 42.8 min. **Grand total ≈ 93 min** (budget 50). Different pages: 25. Returns: 2.

### Path

README → examples/README → daily-driver → fish-shell → mcp-servers → schema.cue → boiste helpers → docs/README (to find the reference pages) → tutorial-import-dotfiles (from the daily-driver link: what the dotfiles repo must contain) → boiste-library (build hosts of `gh`, `uv`, `ripgrep`) → secrets.md (shape of a token secret) → how-to-connect-an-ade (what the editor needs in the file) → **return** daily-driver Boistefile (copy the `#OnPort` block) → **return** mcp-servers Boistefile (copy `_build` and the server) → check → plan → commands#plan → design → sandbox/reference → how-to-change-an-environment → configuration → how-to-install → network-reference → verification → how-to-sign-commits → troubleshooting → daemon/reference → full-reference → SECURITY.md.

The returns were for copying, not because I lost the thread.

### Hidden critical information and information found too late

- **The signing-key rule.** `how-to-sign-commits.md:10` says "Make a new key for it. Do not register it as an access key". The example that I read first (daily-driver) uses `~/.ssh/id_ed25519.pub` and says an SSH push "works with the key of `git.sign`". A reader who copies the example never sees the rule.
- **Daemon after an update.** After an update of the CLI, the old Daemon answers "unreadable answer", and the fix is `stop` then `start`. Only `troubleshooting.md:199` says it. The update procedure (`how-to-change-an-environment.md#apply-a-change-after-an-update-of-the-cli`) does not. I found it late, with a search.
- **Build hosts of the GitHub tools.** "A tool from GitHub releases, for example `gh`, `uv` or `ripgrep`, needs `mise.base` and `mise.tools` only (verified)" is inside a table cell of `boiste-library.md#build-hosts-mise`. I found it, but only because I searched `gh`.
- **The `(allow)` / `(build)` labels.** The meaning of these parentheses in the Mermaid diagram is only implied in `design.md:111`.

## 4. Assistant moments

- **Minute ≈ 74, `README.md#update` then `docs/cli/how-to-install.md`.** Reason: I found no procedure to update msb inside 0.8.x. `msb update --help` shows no version option, and the README says only "`msb update` can go out of them". Exact request:

  ```text
  I run la boiste with msb 0.8.5 (installed with the install script). msb 0.8.6 is out. Give me the exact steps to update msb without losing my volumes: do I stop my environments first, do I reinstall with `--version 0.8.6`, what happens to lb-builder, and how do I check that la boiste still works?
  ```

- I did not need the assistant for stage A. The persona request (daily-driver setup) stays for the separate Haiku test. Traps that I expect for a weak model with this documentation:
  - The request says "two volumes". The docs require one volume for each harness, plus Orca and memory. If the model shares one volume between Claude and Codex, `check` accepts it with no warning (verified, see finding 14).
  - "tools through mise" + "dotfiles" in the same image gives a schema error. The message is clear, so the model can recover.
  - Copying the secrets example `sendTo: ["github.com"]` breaks `gh`, which calls `api.github.com`.
  - "SSH access for my editor" has no field. A model can invent one, for example `ssh:` or `ports:`. In fact the file only needs `memory: "3G"` or more and an Orca volume.
  - "Rule with no port: All ports open" leads a model to write `"github.com"` to get SSH. With strict mode on (the default for this rule), SSH does not work.

## 5. Stage A: success

Files in `<WS>/work/yann/`:

- `Boistefile.cue`:
  - Managed image: `shell: "fish"`, Claude Code and Codex through `boiste.<harness>.#use`.
  - `dotfiles` pinned to a commit SHA.
  - One common `_build` list (`mise.base` + `mise.tools` + `mise.npm` + Docker Hub) for the sandbox and the memory server.
  - Volumes: `work`, `claude`, `codex`, `orca`, and `memory` (disk 1G).
  - 4 CPUs, 4G. `GH_TOKEN` secret from `command: "gh auth token"`, `sendTo` `github.com` and `api.github.com`.
  - Runtime rules on 443 only (strict stays on).
  - MCP `memory` server (stdio, `shared`, Dockerfile).
- `memory/Dockerfile`: copied from `examples/mcp-servers/memory`.
- `dotfiles/mise.toml` and `dotfiles/fish/config.fish`: the root of my public dotfiles repository. `[tools]` holds node, ripgrep, gh and uv, each with an exact version. `[shell_alias]` and `[dotfiles]` put the fish config in place.
- `plan.mmd`: the output of `plan --format mermaid`.
- Variants: `v-tools/`, `v-shared/`, `v-lib/`, `v-noport/`, and `ex/full-reference/` (a copy).

`check`: `Result: 7 passed, 1 warning, 1 skipped. yann can start.` The only warning is `! Commands 1 will ask for your approval at the first start: gh auth token`. That is expected and documented.

`plan`: `Plan: 7 to add, 0 to change, 0 to remove, 2 to build.` It shows:

- the 5 volumes;
- `harness = ["claude", "codex"]`, `shell = "fish"`, `dotfiles = "https://github.com/yann/dotfiles@3f2a…"`;
- `GH_TOKEN` with `from = command "gh auth token"   # needs approval` and `send_to = ["github.com", "api.github.com"]`;
- 4 mounts and 9 `allow_outbound` rules, all on `:443`;
- the 12 build hosts on both images;
- `mcp "memory"` with no outbound rule.

The sort order matches the documented rule (last two labels, then the rule). No `strict_hostnames` line, so strict is on, as documented. `plan --format mermaid` gives a valid flowchart. `--all` is identical on a first plan.

What I guessed:

1. **Orca volume.** The ADE guide says "a volume for the data of the Orca server and a volume for the worktrees" but gives one path. I used one volume on `/home/agent/orca`.
2. **`api.github.com` in `sendTo`.** I added it for `gh`. The secrets example has `github.com` only.
3. **`gh` and the placeholder.** I guessed that `gh` with `GH_TOKEN` (a placeholder) works, because the substitution is in HTTP headers. It is not verified for `gh`, only for `git` with a credential helper.
4. **Fish config through mise dotfiles.** I guessed that `mise [dotfiles]` can write `~/.config/fish/config.fish` and that `[shell_alias]` works in fish when it comes from the dotfiles. The fish example uses Boistefile `aliases`, and dotfiles + fish config is "Not verified".
5. **Docker Hub hosts in the sandbox build list.** I guessed that they are harmless there. They are needed because the list must be identical for both images.
6. **The format of `ref`.** I guessed that a full commit SHA is accepted. The schema says "a branch, a tag or a commit". `plan` showed it.
7. **The `.git` suffix.** I wrote the URL without `.git`, because "An `https` URL gets `.git` appended" does not say what happens to a URL that already ends in `.git`.

Variant checks (data):

- **`dotfiles` + `tools`:** `✗ tools # dotfiles and tools cannot be set together: the tools come from the mise configuration of the dotfiles`. The message is clear and agrees with the docs.
- **Claude and Codex on one volume:** `8 passed, 1 skipped … ready`, with no warning. This agrees with `boiste-library.md:102`.
- **The "Several harnesses" library example as printed** (no `package lb`, no build list): it passes. `plan` shows no `build_allow_outbound` and no remark that the build is open.
- **`allowOutbound: ["github.com", "api.anthropic.com:443"]`:** no strict warning in `check`, and no `strict_hostnames = false` in `plan`. So a domain rule with no port keeps strict mode on.

## 6. Stage B: the commands in their order

There are no replays: every step is a gap (§7). The status comes from `docs/verification.md`.

| # | Command (from the docs) | Doc source | Replay | Status / what the docs prepared |
|---|---|---|---|---|
| 0 | Push `mise.toml` and `fish/config.fish` to my public repository, put the commit SHA in `ref` | tutorial-import-dotfiles steps 1–2, configuration.md (pin `ref`) | none | Public HTTPS dotfiles with a mise config: not verified (only Hello-World with no mise config, and a local repo). |
| 1 | `la-boiste start`: read the changes, approve `gh auth token`, answer `y` | README Quick start 4, commands.md#validation-of-changes | none | "The first build takes some minutes". Image sizes are in the reference (≈ 420 MiB for claude+node). The docs say an identical command is approved once for each process (CLI and Daemon), so I expect two prompts for `gh auth token`. Not clear. |
| 2 | `la-boiste ssh`, then `node -v; rg --version; gh --version; uv --version; alias` | fish-shell README, daily-driver README | none | `ssh -- cmd` runs `sh -c` with no aliases. Use `la-boiste ssh -- fish -ic '…'`. Well prepared. |
| 3 | `claude auth login` (open the URL on the Host, paste the code) | secrets.md#sign-in-of-an-agent-cli | none | Verified (manual run). |
| 4 | `la-boiste ssh yann -L 1455:localhost:1455`, then `codex login` (or `codex login --device-auth`) | secrets.md, boiste-library#codex | none | Not verified. |
| 5 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, `claude mcp list`. For Codex: `[mcp_servers.boiste] url = …` in `~/.codex/config.toml` | mcp-servers README "Connect the agent" | none | `claude mcp list` connected: verified. The exact `add` line, the declaration after a rebuild, an agent tool call and Codex: not verified. |
| 6 | `gh auth status`, `gh auth setup-git`, `git clone https://github.com/<me>/<repo> ~/work/<repo>` | how-to-work-on-a-project (credential helper) | none | Git over HTTPS with a placeholder: verified. `gh` with a placeholder: not stated. |
| 7 | VS Code: `"remote.SSH.configFile": "~/.local/state/la-boiste/yann/ssh_config"`, `"remote.SSH.localServerDownload": "always"`, connect to host `yann` | how-to-connect-an-ade#vs-code-remote-ssh | none | Not verified. `remote.SSH.configFile` takes one file, and every environment has its own `ssh_config`. The docs do not say how to reach two environments from VS Code. |
| 8 | Orca: Settings → Hosts → host `yann`, ssh config file `<state dir>/ssh_config`, user `agent` | how-to-connect-an-ade#connect-orca | none | Orca server over `ssh -F`: verified with the `orca` CLI. The desktop add-host flow: not verified. A stop takes ≈ 34 s with Orca. |
| 9 | Add a tool: add `jq = "1.8.1"` to `mise.toml`, push, change `ref`. Then `la-boiste check`, `la-boiste plan` (expect `~ dotfiles` and `~ hash … # start rebuilds it`), `la-boiste start` | how-to-change-an-environment (table), tutorial step 5 | none | With a branch `ref`, a new commit is not seen, so `rebuild` is needed. With a pinned SHA, the change of `ref` makes the image stale, so `start` rebuilds. Volumes are kept ("What survives"). The SSH host key changes, and the ADE accepts it through `ssh_config`. The rebuild mechanism is verified (TestRebuild, e2e). Dotfiles: "one or two minutes". |
| 10 | Update la boiste: `mise use -g github:axnic/la-boiste@<tag>` (or README Install), then `la-boiste check`, `la-boiste plan`, `la-boiste rebuild`. If `status` shows `unreadable answer`: `la-boiste stop`, `la-boiste start` | README#update, how-to-change#apply-a-change-after-an-update-of-the-cli, troubleshooting:199 | none | The stop/start step is only in troubleshooting. |
| 11 | Update msb: (guessed) `curl -fsSL https://install.microsandbox.dev \| sh -s -- --version 0.8.6`, `msb --version`, `la-boiste check` | README#compatibility, how-to-install#install-msb | none | No documented procedure. Other 0.8.x: "Targeted, not tested". `check` shows the version but does not compare it. |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | First start of a managed image with fish + public dotfiles with `[tools]` (node, ripgrep, gh, uv) + claude + codex, plus a Dockerfile MCP server with the same build list | The approval prompts (how many for one `command` source), the build output and its duration, the final lines (ssh config path), the success of the `mise dotfiles apply` step |
| `la-boiste ssh` + tool checks | The image above | `fish` as login shell, the versions of the four tools, the aliases from `[shell_alias]` in fish, `~/.config/fish/config.fish` from the dotfiles |
| `codex login` through `-L 1455` and `--device-auth` | Sandbox with `boiste.codex.outbounds` | The URL, the callback, `auth.json` in the volume |
| `gh auth status` with `GH_TOKEN` as a placeholder | `sendTo: github.com, api.github.com` | That `gh` authenticates, and what it prints for the token |
| VS Code Remote-SSH connect | `remote.SSH.configFile` + `localServerDownload: always`, 4G sandbox | The connection, the server copy, the memory use, the reconnect after a rebuild |
| Orca desktop "add host" | Same | The add-host flow in the UI, the deploy, the worktrees in `/home/agent/orca` after a rebuild |
| Rebuild after a new tool | `ref` changed to a new commit | The output of `plan` and `start`, that the volumes and the Claude/Codex sign-ins are kept, the time |
| Update of la boiste with an environment running | Old Daemon running, new binary installed | What `status` shows, whether `rebuild` alone replaces the Daemon |
| Update of msb 0.8.5 → 0.8.x | Environments stopped and running, `lb-builder` on | That the volumes and the builder survive, and `check`/`start` after the update |

## 8. Answers to the questions of my persona file

### Q1. Contradictions between the reference, the examples and the schema

1. **Rule with no port.** These say "all ports":
   - `schema.cue:404-405`: "Without a port, all ports are open."
   - `network-reference.md:32`: "Rule with no port | All ports open"
   - `full-reference/Boistefile.cue:144,149`: "Without a port, all ports are open." and `"api.anthropic.com", // domain, all ports`

   But `network-reference.md#strict-mode` says that with strict on, a domain rule applies only to TLS and HTTP. A domain rule with no port does **not** turn strict off: `check` gave no warning and `plan` no `strict_hostnames = false` (variant `v-noport`). So for a domain, "all ports" is false in the default mode. (It stays true for IP and CIDR rules.)
2. **`examples/mcp-servers/README.md:29`.** It says: "The behavior of a domain rule with another port is not known." But `network-reference.md#strict-mode` has a verified test table, and the same example's `Boistefile.cue` says "A domain rule on port 4318 turns strict mode off for all of them".
3. **The signing key.** The examples use the default user key:
   - `examples/daily-driver/README.md:22-23` and `:50`, `daily-driver/Boistefile.cue:39`, `full-reference/Boistefile.cue:89` use `~/.ssh/id_ed25519(.pub)`.
   - `daily-driver/README.md:50` says "A push over SSH to `github.com` works with the key of `git.sign`".

   But `how-to-sign-commits.md:10` says "The signing key is a key for signatures only. Make a new key for it. Do not register it as an access key". The verified push used a throwaway **deploy** key. "With a key of a user account" is listed as not verified.
4. **`examples/full-reference`.** It says "Every option of the draft schema". It lacks `strict`, the `file` source of a secret, and `#install: false`. "Draft" also conflicts with `schema.cue:1-2` "this file is the single source of truth".
5. **`schema.cue:298-300`.** It says: "Only "https://" is verified: SSH to a host is not verified (docs/verification.md)". But `verification.md` In short says "`git` clone and push over SSH with a deploy key" is verified. The item that is not verified is an `ssh://`/`git@` **dotfiles** URL in a build (`verification.md:71`).
6. **`internal/config/boiste/boiste.cue:24-25`.** It says: "the egress filter works on HTTP and TLS, so it can block SSH". But `github.cue` and `network-reference#strict-mode` say exactly what happens: a `:22` domain rule turns strict off, and SSH works (verified).
7. **`examples/README.md`.** It says "The verification status of each example is in Verification status". The `fish-shell` example has no row of its own. Its only row is about dotfiles (line 178), and that row is under "Daemon, storage and ADE".
8. **`how-to-connect-an-ade.md:63`.** It says "a volume for the data of the Orca server and a volume for the worktrees", then gives one mount path.

Points that I checked and that **agree**:

- The `dotfiles` ⟂ `tools`/`aliases` rule: the schema, daily-driver, the tutorial and the `check` message agree.
- One volume for each harness: daily-driver, boiste-library and the behavior of `check` agree.
- `boiste.mise.*` lists: `mise.cue`, boiste-library and the `plan` output agree.
- The rebuild of the builder when the build lists differ: mcp-servers README and reference#builder agree.
- The MCP restart delay "1 s, doubling up to 30 s": mcp-servers README and `daemon/reference.md:102` agree.
- The `plan` sort order: `commands.md#plan` and the real output agree.

### Q2. What is stable and what is not

- **La boiste.** Pre-1.0 (v0.0.x). "The configuration and the CLI can change between versions." The CLI embeds a strict schema and refuses unknown fields. Breaking commits are marked `+!`/`~!`/`-!`. The release notes are on GitHub, and there is no CHANGELOG. After an update: `check` → `plan` → `rebuild`. This is clear, in `configuration.md#how-the-configuration-changes-with-the-cli`. **Missing:** what happens to the running Daemon of the old version. Only troubleshooting says to run `stop`/`start` on "unreadable answer".
- **msb.** 0.8.5 "Built and tested". Other 0.8.x: "Targeted, not tested". 0.9+: "not known". `check` shows the version but does not compare it. `msb update` has no version flag (I checked `msb update --help`), so it moves to the latest version. Homebrew also installs the latest. **Missing:** an update procedure inside 0.8.x (stop first? the builder? the volumes?).
- **Boistefile format.** Validated by the embedded schema and helpers. The `#use` output is "open: other fields can be added in the future". Lists cannot be shared across files with the helpers: `configuration.md` says "copy the lists into each file". That is an honest limit, but it hurts my homelab-style reuse.
- **Install with mise.** `how-to-install.md:69` shows `@latest`. It does not suggest pinning a tag.

### Q3. Can I rebuild identically? What is not pinned?

**No**, and the docs say so clearly (`sandbox/reference.md#image`, `configuration.md`). That is honest, not a doc defect.

Not pinned:

- the Wolfi base `cgr.dev/chainguard/wolfi-base:latest` and all `apk` packages (fish, git, `nodejs-24` for the harnesses);
- the agent CLIs: latest from npm, with no version field. The docs say "use a Dockerfile image";
- the builder `alpine:3.21` (a tag) and BuildKit from the Alpine mirrors;
- the layer cache: it "can keep an older version of an agent CLI", and there is no no-cache option;
- the tag `node:24-alpine` and the npm package of the memory server. I can pin both in my own Dockerfile;
- the mise version and the guest relay: they follow the CLI version;
- the VS Code and Orca servers: from the ADE.

Pinned:

- exact tool versions in my dotfiles `mise.toml`;
- `dotfiles.ref` as a commit SHA;
- `Boistefile.lock`, but it holds host keys only.

## 9. Journal

- **0–4:** README. The compatibility table and the honest "Status" reassure me. Pre-1.0 is fine.
- **4–10:** examples/README, then daily-driver. A blow: with `dotfiles`, `tools` is a schema error, and "dotfiles" means a mise config repository, not my stow repository. I must restructure my repository as `mise.toml` + `[dotfiles]`. I cannot keep my tool versions in the Boistefile. This is stated clearly, but I do not like it.
- **10–17:** fish-shell, mcp-servers. The common `_build` list is well explained. The README says the behavior of a domain rule on another port is "not known", but its own Boistefile comment says what happens. I note it.
- **17–26:** schema.cue and the helpers. Excellent: commented, closed, readable. This is the page I trust.
- **26–30:** docs index, then the dotfiles tutorial. `mise dotfiles --help` exists on my machine: reassured.
- **30–33:** boiste-library. "gh, uv or ripgrep needs mise.base and mise.tools only (verified)" is exactly my answer.
- **33–41:** secrets, then the ADE guide. I add `api.github.com` to `sendTo` (my guess), 4G of memory and an Orca volume. "VS Code: Not verified" lowers my confidence.
- **41–48:** I write the files and copy from two examples.
- **48.5:** `check` passes on the first try. Good.
- **50:** `plan` and the mermaid diagram are fine. My budget is used. The parentheses in `(allow)` are not obvious.
- **50–70:** plan reference, design, sandbox reference, configuration. The pin policy is clear. Identical rebuilds are not possible with a managed image.
- **70–76:** how-to-change, how-to-install, README#update. The msb update procedure is missing, so I turn to the assistant (§4).
- **76–82:** network-reference. "Rule with no port: All ports open" against strict mode. I test it: a domain rule with no port keeps strict on. Contradiction confirmed.
- **82–90:** verification.md. Most of my stage B path is "Not verified".
- **90–93:** how-to-sign-commits. The rule "make a new key" contradicts the daily-driver example.

## 10. Findings

1. `[severity: important]` `[type: doc]` **A rule with no port does not open all ports for a domain.**
   - Where: `internal/config/schema.cue:404-405`, `docs/sandbox/network-reference.md:32`, `examples/full-reference/Boistefile.cue:144` and `:149`.
   - What happened: they say "Without a port, all ports are open.", "Rule with no port | All ports open" and `"api.anthropic.com",       // domain, all ports`. But a domain rule with no port keeps strict mode on (no `check` warning, no `strict_hostnames = false` in `plan`). With strict on, a domain rule works only for TLS and HTTP (`network-reference.md#strict-mode`).
   - Expected: "IP or CIDR with no port: all ports. Domain with no port: HTTPS and HTTP only while strict is on."
   - Fix: qualify the three statements for domain rules and link `#strict-mode`.
2. `[severity: important]` `[type: doc]` **The mcp-servers README says "not known" about facts that are verified.**
   - Where: `examples/mcp-servers/README.md:29`.
   - What happened: it says "The behavior of a domain rule with another port is not known." But `network-reference.md#strict-mode` has verified results, and the same example's `Boistefile.cue` says "A domain rule on port 4318 turns strict mode off for all of them".
   - Expected: one consistent fact.
   - Fix: replace the sentence with a link to Strict mode.
3. `[severity: important]` `[type: doc]` **The examples use the user key for signing, against the signing guide.**
   - Where: `examples/daily-driver/README.md:22-23` and `:50`, `examples/daily-driver/Boistefile.cue:39`, `examples/full-reference/Boistefile.cue:89`.
   - What happened: they use `~/.ssh/id_ed25519.pub`, `ssh-add ~/.ssh/id_ed25519`, and "A push over SSH to `github.com` works with the key of `git.sign`". But `docs/sandbox/how-to-sign-commits.md:10` says "Make a new key for it. Do not register it as an access key".
   - Expected: the examples follow the security rule.
   - Fix: use a dedicated path (for example `~/.ssh/lb_signing.pub`), link the rule, and reword the push line (verified with a deploy key).
4. `[severity: important]` `[type: doc]` **There is no msb update procedure.**
   - Where: `README.md:199`.
   - What happened: "`msb update` can go out of them." is the only guidance. `msb update` has no version option.
   - Expected: steps to move inside 0.8.x: stop the environments, run the install script with `--version 0.8.x`, run `msb --version` and `la-boiste check`, and what happens to `lb-builder` and the volumes.
   - Fix: add an "Update msb" section in `docs/cli/how-to-install.md` and link it from README#update.
5. `[severity: minor]` `[type: doc]` **The update procedure of the CLI does not cover the running Daemon.**
   - Where: `docs/cli/how-to-change-an-environment.md:93-99`.
   - What happened: the steps are `check`, `plan`, `rebuild`. They say nothing about the old Daemon. `docs/cli/troubleshooting.md:199` says "it is of another version of la boiste than the CLI, for example after an update of la boiste … run `la-boiste stop`, then `la-boiste start`".
   - Expected: the update steps include it.
   - Fix: add a step: "If the environment runs, run `la-boiste stop` and `la-boiste start` (or `rebuild`) so that the Daemon has the new version."
6. `[severity: minor]` `[type: doc]` **full-reference does not show every option.**
   - Where: `examples/full-reference/README.md:3` and `Boistefile.cue:3`.
   - What happened: "Every option of the draft schema". `strict`, the `file` source of a secret and `#install: false` are missing, and the word "draft" contradicts `schema.cue:1-2`.
   - Expected: every option, or "most options".
   - Fix: add `strict` (with its comment) and remove "draft".
7. `[severity: minor]` `[type: doc]` **The schema comment on dotfiles names the wrong unverified item.**
   - Where: `internal/config/schema.cue:298-300`.
   - What happened: "Only "https://" is verified: SSH to a host is not verified (docs/verification.md)". But SSH clone and push are verified. The item that is not verified is an `ssh://`/`git@` dotfiles URL in a build.
   - Fix: "An `ssh://` or `git@` dotfiles URL is not verified in a build: use `https://`."
8. `[severity: minor]` `[type: doc]` **The boiste.cue comment on SSH is vague.**
   - Where: `internal/config/boiste/boiste.cue:24-25`.
   - What happened: "the egress filter works on HTTP and TLS, so it can block SSH". This is vague and older than the strict-mode facts.
   - Fix: say what `github.cue` says: a `:22` domain rule turns strict mode off. Link `#strict-mode`.
9. `[severity: minor]` `[type: doc]` **The Orca step asks for two volumes and gives one path.**
   - Where: `docs/sandbox/how-to-connect-an-ade.md:63`.
   - What happened: "Declare a volume for the data of the Orca server and a volume for the worktrees." Then only `/home/agent/orca` is given.
   - Expected: the path of each volume.
   - Fix: give the path of the Orca server data, or say that one volume on `/home/agent/orca` holds both.
10. `[severity: minor]` `[type: doc]` **The secrets example breaks the `gh` CLI.**
    - Where: `docs/sandbox/secrets.md:87-90`.
    - What happened: the example `secrets: GH_TOKEN` has `sendTo: ["github.com"]`. The `gh` CLI calls `api.github.com`, so a reader who copies the example gets a `gh` that fails.
    - Fix: use `sendTo: ["github.com", "api.github.com"]` and say which host `git` and `gh` use.
11. `[severity: minor]` `[type: doc]` **The mise install command shows `@latest`.**
    - Where: `docs/cli/how-to-install.md:69`.
    - What happened: `mise use -g github:axnic/la-boiste@latest`. For a pre-1.0 tool whose format can change, a versioned setup pins a tag.
    - Fix: show `@<tag>` and one sentence on `latest`.
12. `[severity: minor]` `[type: doc]` **The fish-shell example has no verification row.**
    - Where: `docs/verification.md:178` and `examples/README.md` ("The verification status of each example is in Verification status").
    - What happened: the example itself (`shell: "fish"`, `aliases`, `tools`) has no row. The one fish row is filed under "Daemon, storage and ADE".
    - Fix: add a row for the example under "Build and image" and move the dotfiles row there.
13. `[severity: minor]` `[type: product]` **The text plan does not mark an open build.**
    - What happened: the boiste-library "Several harnesses" example has no `build.allowOutbound`. `plan` shows no `build_allow_outbound` line and no remark, and `check` is silent. Only the Mermaid output shows the "cloud".
    - Fix: show a line such as `build_allow_outbound = public Internet   # open build` in the text plan, or add a `check` warning.
14. `[severity: minor]` `[type: maintainer-decision]` **Two harnesses on one volume pass `check` with no warning.**
    - What happened: `check` accepts it with no warning (variant `v-shared`). `boiste-library.md:102` says "`check` accepts it, but nothing is tested".
    - Fix: decide whether `check` warns. A weak model that follows "two volumes" literally falls into it.
15. `[severity: minor]` `[type: doc]` **The Mermaid legend is incomplete.**
    - What happened: the `github.com` network node lists `api.github.com` and `github.com` with no port (they come from the secret `sendTo`) next to the `:443` rules. It reads as all-port rules. The meaning of the parentheses in `(allow)`/`(build)` is only implied in `docs/cli/design.md:111` ("an edge names its rules when the source uses only a part of them").
    - Fix: explain the parentheses, and label the `sendTo` hosts as secret destinations, not as rules.
16. `[severity: minor]` `[type: doc]` **`cue vet` works only inside `examples/`.**
    - Where: `examples/README.md:36-42`.
    - What happened: `cue vet -c ../../internal/config/schema.cue Boistefile.cue` with "No output means that the shape of the file is correct." It works only inside `examples/` (with `cue.mod` and the `boiste` link). For my own folder with `import "la-boiste.dev/boiste"`, no `cue vet` or editor LSP setup is given. I did not run it: `cue` is not installed.
    - Fix: say that outside `examples/` the validator is `la-boiste check`, or give the module setup for an editor.
17. `[severity: minor]` `[type: doc]` **VS Code takes one SSH config file.**
    - Where: `docs/sandbox/how-to-connect-an-ade.md:54`.
    - What happened: "Set `remote.SSH.configFile` to `<state directory>/ssh_config`". VS Code takes one config file, and each environment has its own. The guide forbids copying the entry into `~/.ssh/config`.
    - Expected: a way for two environments.
    - Fix: say how to reach several environments, for example with a file that has an `Include` for each `ssh_config` and no `Host *`.
18. `[severity: minor]` `[type: maintainer-decision]` **`dotfiles` excludes `tools` and `aliases`.**
    - What happened: a versioned setup cannot keep its tool versions in the Boistefile and its dotfiles in its usual repository. The docs state this clearly.
    - Fix: decide whether `tools` can merge with the dotfiles mise configuration.
19. `[severity: minor]` `[type: maintainer-decision]` **A managed image cannot be rebuilt identically.**
    - What happened: the Wolfi base is `latest`, the agent CLIs have no version field, and there is no no-cache build. The docs state this clearly.
    - Fix: decide on a harness version field, a base digest, or a lock of the image inputs.
20. `[severity: important]` `[type: replay-gap]` **Stage B has no replay.** No replay exists for `start`, `ssh`, the Codex sign-in, VS Code, Orca, a rebuild after a new tool, a la boiste update or an msb update (§7). VS Code, Codex and the public dotfiles with a mise config are also "Not verified", and these block my decision.

## 11. What works well (do not break it)

- **`schema.cue`.** Closed definitions, a comment on every field, and cross-field rules with readable messages. Reading it is the fastest way to configure.
- **`check` messages.** Precise and located, for example `✗ tools # dotfiles and tools cannot be set together: …`. `check` passed on the first try with a file put together from three examples.
- **`plan`.** Terraform-like, and the documented sort order matches the output. Secrets show by source and `send_to`, never by value. The `# needs approval` remark is useful. `--format mermaid` works.
- **The helpers.** `boiste.<harness>.#use` and `boiste.mise.{base,tools,npm}` with "verified" notes, especially "gh, uv or ripgrep needs mise.base and mise.tools only (verified)".
- **The pin policy in one place** (`sandbox/reference.md#image`), with the "How the configuration changes with the CLI" section. Honest and actionable: pin tool versions and `dotfiles.ref`, and use a Dockerfile to pin an agent CLI.
- **The common `_build` list explanation** in mcp-servers and reference#builder. It saves the layer cache.
- **`network-reference.md#strict-mode`.** It has a real test table and owns the facts. It only needs the other pages to agree with it.
- **`verification.md`.** One row for each statement, with a "To verify" column. It lets me decide what to trust.
