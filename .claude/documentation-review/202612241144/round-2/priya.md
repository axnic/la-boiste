# Priya, round 2, run 202612241144

## 0. Context check

1. Notes about la boiste in my context before the clean copy: **no**. The context held the user's general instructions and tool lists, nothing about this project.
2. Files read outside `<WS>`: **no**. I listed the names in the report folder, and opened none of its files.

Two facts for the orchestrator:

- `<WS>/work/priya/` already held files dated 12:10, before this run (`Boistefile.cue`, `plan.txt`, `plan.mmd`, `chez/`, `memory/`, `pin/`, `gh-token`). I did not open or change them. My files are in `<WS>/work/priya/run-1220/`. I also did not open `assist/` or `grade/`.
- `<WS>/replays/` is **empty**. Every step of stage B is a replay gap, and no wait time could be measured.

## 1. Verdict

"The examples, the schema and the library fit together: my file passed `check` the first time. But the prose pages disagree on what is proven, and one of them tells me to do with my SSH config what it forbids ten lines earlier."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 7 | Stage A passes, at minute 39 of 40. |
| Ease | 7 | Good examples. The facts on Node, secrets and pinning are spread over 3 to 5 pages. |
| Clarity | 5 | Contradictions on SSH, `GH_TOKEN`, the sign-in after a rebuild and `libatomic`. |
| Time | 6 | Stage A uses the budget. Stage B goes about 13 minutes over it. |

**Product confidence: 4/10.** Limited by:

- The two-agent example never started on a MicroVM (`check` only).
- Not known: the sign-in of Codex, two agents in one sandbox, VS Code Remote-SSH, a hosted MCP server declared in the CLI, an MCP tool call by an agent.
- My own guess, chezmoi in `provision`, is not described anywhere.
- No replay at all in this round.

## 3. Reading log

The minutes are estimates from the persona parameters, not measures. An example folder (README and `.cue`) counts as one page. The review tool printed longer extracts than Priya reads: "words read" is what she uses.

| # | Page | Words | Read | Mode | Min (with page change) |
|---|---|---:|---:|---|---:|
| 1 | `README.md` | 1491 | 1200 | careful, then skim | 3.6 |
| 2 | `examples/README.md` | 695 | 695 | skim | 1.4 |
| 3 | `examples/daily-driver` | 883 | 883 | careful | 3.6 |
| 4 | `examples/mcp-servers` | 1264 | 990 | careful | 4.0 |
| 5 | `examples/full-reference` | 1641 | 800 | careful | 3.4 |
| 6 | `internal/config/schema.cue` | 2482 | 2482 | skim | 3.6 |
| 7 | `boiste/mise/image.cue` | 1972 | 500 | careful (inputs only) | 2.3 |
| 8 | `docs/boiste-library.md` | 6151 | 900 | careful (4 sections), over the page patience | 3.7 |
| 9 | `docs/sandbox/reference.md` | 5422 | 900 | careful (Image, Storage), over the page patience | 3.7 |
| 10 | `docs/sandbox/how-to-work-on-a-project.md` | 1872 | 500 | careful (token) | 2.3 |
| | *Searches (chezmoi, OAuth, GH_TOKEN)* | | | search | 0.9 |
| | *Write the file, `check`, `plan`, mermaid* | | | action | 6.5 |
| | **Stage A** | | | | **39.0** |
| 11 | `docs/sandbox/how-to-connect-an-ade.md` | 1321 | 500 | careful | 2.3 |
| 12 | `docs/sandbox/how-to-run-parallel-agents.md` | 613 | 613 | careful | 2.7 |
| 13 | `docs/cli/how-to-change-an-environment.md` | 1753 | 500 | careful | 2.3 |
| 14 | `docs/sandbox/secrets.md` | 3186 | 600 | careful (sign-in, OAuth) | 2.6 |
| 15 | `docs/verification.md` | 8117 | a few rows | search | 1.7 |
| | *Returns: `reference.md`, `mcp-servers`* | | | return | 1.5 |
| | **Stage B** | | | | **13.1** |

- **Totals.** Reading 41.7, searches 2.4 (0.9, and 1.5 of the 1.7 for page 15), returns 1.5, actions 6.5: about **52 minutes against 40**. Wait time: none measured.
- **First concrete result** (`check` passes): about minute 37, after 10 different pages (the maximum is 10).
- **Pages:** 15 different, 2 returns.

**Path.** README → examples → daily-driver → mcp-servers → full-reference → schema → image.cue → boiste-library → reference → how-to-work → *(file)* → connect-an-ade → run-parallel-agents → how-to-change → secrets → **reference** (return: is `$GH_TOKEN` in my session?) → verification → **mcp-servers** (return: the `claude mcp add` line).

**Hidden critical information**

- "Several agents at the same time in one sandbox: Not known" is only in `docs/verification.md:186`. The guide does not say it.
- "The example with two agent CLIs starts on a MicroVM: Not known" is only in `docs/verification.md:203`. The README of the example does not say it.
- The advice on repeatable images is in the last lines of the upgrade section of `docs/configuration.md` (line 218). Priya did not open that page; I found it by a search for question 4.

## 4. Assistant moments

None before the file passed. At minute 39 the budget is almost used, with `how-to-connect-an-ade.md` and `how-to-run-parallel-agents.md` still to read. A less stubborn reader of this profile asks here, with this exact request:

> Set up a "daily-driver" Boistefile with "la boiste" (current folder): zsh, tools through mise (neovim, tmux, node, go, ripgrep, gh), my dotfiles from my public chezmoi repository over HTTPS, Claude Code and Codex, the MCP server `memory` and the hosted MCP server of my issue tracker (it signs in with OAuth), two volumes, a GitHub token as a secret, and SSH access for neovim and VS Code. Validate it with `check` and `plan`.

Traps for an assistant:

- It can put the chezmoi URL in `dotfiles`. The field takes any Git URL, and nothing in the schema says "mise repository only".
- It can copy `tools: node: "22"` from the library page, without `libatomic`.
- It can put both agents on one volume, because the request says "two volumes". `check` accepts it.

## 5. Stage A: success

Files in `<WS>/work/priya/run-1220/`: `Boistefile.cue`, `memory/Dockerfile` (copy of the example), `gh-token` (dummy), `plan.txt`, `plan.mmd`. The folders `t-dot`, `t-node` and `t-nov` are small tests.

- `check`: `Result: 8 passed, 1 skipped. daily-driver is ready: la-boiste start`, on the first run, and again after I added `files` and `provision`.
- `plan`: `Plan: 6 to add, 0 to change, 0 to remove, 2 to build.` It shows 4 volumes, 12 allowed hosts, `GH_TOKEN` with `send_to = ["api.github.com", "github.com"]`, a closed build list and the `memory` server with no network. It does not show the tools, the shell or the agents: the documentation says so.
- `plan --format mermaid`: exit code 0, readable text. I did not render it.
- Error test, `dotfiles` with `tools`: refused, with a clear message that the documentation announces.

**Guessed**

| Guess | Why |
|---|---|
| chezmoi as a tool, then `chezmoi init --apply` in a `provision` step as `agent` | The pages say that chezmoi is not supported by `dotfiles`. None gives another way. |
| `tmux` and `neovim` as mise tool names, and that their sources need no extra build host | The reference says that `check` does not check names. No list or test covers these two. |
| The exact version numbers | From memory. A wrong one fails only at the build. |
| The Git credential helper in `files`, at `~/.config/git/config` | The guide gives only a command to repeat by hand. |
| `mcp.tracker.example.com:443`, and that OAuth needs no other host | A hosted server is "not known". |
| 6 CPUs and 8G for two agents and VS Code | No measure for an agent at work. |

## 6. Stage B

No replay exists, so every row is a gap. "Doc" is what the documentation prepares me for.

| # | Command | Doc | Status in the documentation |
|---|---|---|---|
| 1 | `la-boiste start`, then `y` | Good: output, validation, keychain question. 67 s for a `claude` image, 129 s for 8 CLIs. No time for an image with tools. | Two agents: not known |
| 2 | `la-boiste ssh`, then `tmux new -s main`, `nvim` | `ssh` is clear. Nothing on `TERM`, or on a `tmux` session after a disconnect. | Not mentioned |
| 3 | `claude auth login`, paste the code | Good | Seen, no command recorded |
| 4 | `codex login --device-auth` | Good, with the setting to turn on first | Not known |
| 5 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, and the block in `~/.codex/config.toml` | Good, ready to copy | This line: not known. `claude mcp list` connected: verified |
| 6 | `claude mcp add --transport http --scope user tracker https://mcp.tracker.example.com/mcp`, then the sign-in | None: I extend the line of step 5 | Not known |
| 7 | VS Code: `remote.SSH.localServerDownload: always`, then `Include ~/.local/state/la-boiste/daily-driver/ssh_config` in `~/.ssh/config` | Contradictory (finding 1) | Not known |
| 8 | `git clone https://github.com/priya/app.git ~/work/app`, `git -C ~/work/app worktree add ../app-a -b a`, the same for `b`, then `claude` and `codex` in two `tmux` panes | The guide only says what to click in an ADE. I know these commands from Git. | Not known |
| 9 | Add `jq` to `tools`, then `check`, `plan`, `start` | Very good: `start` rebuilds, the volumes stay. 14 s with the layers in cache. | Measured |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | First build with Claude Code, Codex, `node`, `go`, `neovim`, `tmux`, `gh` | Duration, image size, and that the closed build list is enough |
| `la-boiste ssh`, then `echo $GH_TOKEN; echo $NODE_EXTRA_CA_CERTS; gh auth status` | Interactive zsh, managed image | The placeholder and the CA variable are there, and `gh` works |
| `tmux`, `nvim`, close the terminal, connect again, `tmux attach` | Same sandbox | Colours, keys, and that the session is still there |
| `codex login --device-auth` | First sign-in | The code, the URL, the end of the sign-in |
| Sign-in of a hosted MCP server from `claude` | Domain in `allowOutbound` | The callback of the browser, and if it needs `-L` |
| VS Code Remote-SSH | `localServerDownload: always`, with `Include` and with `remote.SSH.configFile` | The connection, the memory, and `ForwardAgent` with a `Host *` entry |
| `claude` and `codex` at once | Two worktrees, one `memory` server | No conflict, memory in use |
| `la-boiste start` after a new tool | Signed in to both agents | The sign-ins, the MCP declarations and the clones are still there |
| `provision` with `chezmoi init --apply` | Each start | It has the network, and the files belong to `agent` |

## 8. Answers to the questions

**1. Contradictions**

| Subject | One page | Another page |
|---|---|---|
| `~/.ssh/config` | `how-to-connect-an-ade.md:48`: "Do not copy the entry into `~/.ssh/config`" | Same page, line 58: "put the line `Include <state directory>/ssh_config` at the top of `~/.ssh/config`" |
| `$GH_TOKEN` in a session | `reference.md:157`, `secrets.md:136`: not known | `how-to-work-on-a-project.md:119`: "prints `LB_PH_GH_TOKEN`"; `verification.md:154`: verified |
| Sign-in after a rebuild | `secrets.md:186` "so that it survives a rebuild", and the comments of three examples | `boiste-library.md:133`: "Expected, not known" |
| MCP declaration after a rebuild | `mcp-servers/README.md:69`: "So the declaration stays after a rebuild" | Same page, line 71: "Not known: [...] that the declaration stays after a rebuild" |
| `libatomic` with your own `node` | `reference.md:50`: needed, "it did not work in the test without it" | `boiste-library.md:642`: a complete example without it |
| `libatomic` with `lang.node` | `reference.md:50`: the products add it themselves | `boiste-library.md:613` adds it by hand; `configuration.md:180` says "still needs" |
| Build hosts of `gh`, `ripgrep` | `boiste-library.md:619`: "(verified)" | `verification.md:70`: "Seen, no command recorded" |
| SSH agent socket after a restart | `how-to-sign-commits.md:80`: "The cause is not known" | `verification.md:124`: "Cause known", and the code is fixed |

I found **no contradiction between the schema and the examples**: `daily-driver`, `mcp-servers` and `full-reference` all pass the Configuration line of `check`. Their only errors are Host files that I do not have.

**2. What she must change**

| Part of her setup | Change | Learned in | Minute |
|---|---|---|---:|
| Dotfiles | No chezmoi in `dotfiles`. Convert to a mise repository, or run chezmoi herself (guess). | `daily-driver/README.md` | 6 |
| Tools | In `tools` with exact versions, or in the dotfiles, never both | `daily-driver/README.md` | 6 |
| Volumes | One for each agent, not one for both | `daily-driver/README.md` | 7 |
| Local MCP servers | Each needs an image and gets its own MicroVM. One URL to declare in each agent. | `mcp-servers/README.md` | 11 |
| Hosted MCP server with OAuth | Not in `toolset.mcp`. Declare it in the agent CLI, not known. | `mcp-servers/README.md` | 11 |
| GitHub | HTTPS with a token. Add `api.github.com` to `sendTo` for `gh`. Set the Git helper again after each new sandbox. | `how-to-work-on-a-project.md` | 31 |
| SSH | Use the generated `ssh_config`. No key and no agent of the Host inside. | `how-to-connect-an-ade.md` | 41 |

**3. Two agents in parallel.** Probably, but nobody tested it. She makes one Git worktree and one branch for each agent under `~/work`, and one state volume for each. They still share the files, the network rules, the token and the `memory` server. The guide states the first three, not the last.

**4. Identical rebuild.** No. The volumes stay, the image can differ.

- Pinned: the Wolfi base (digest), mise (SHA-256), tools with an exact version, `dotfiles.ref` on a tag or a commit.
- Not pinned: Claude Code and Codex, the apk packages, the Node.js 24 of the harness, the builder (`alpine:3.21`), the defaults of `lang.*` (`"lts"`, `"latest"`), the `memory` image (`node:24-alpine` and an npm package with no version), and her chezmoi repository at its latest commit.
- The layer cache works the other way: a `rebuild` can keep an old agent CLI.

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | README. "Not known: [...] VS Code Remote-SSH, the sign-in of Codex". Honest, and early. |
| 4 | Examples. `daily-driver` is my scenario. |
| 6 | "not a stow or chezmoi repository". Annoying, but it is line 5. I continue without it. |
| 11 | OAuth and hosted servers are out. Clear. The Codex block is ready to copy. |
| 16 | Schema. Well commented, I trust it. |
| 22 | Library page: 6 000 words, good tables. I jump by section. |
| 26 | Reference, Image table. Dense cells, but the `node` and `libatomic` trap is there. I use `lang.node` instead. |
| 31 | Token guide. A Git command to repeat after each new sandbox? I put it in `files`. |
| 37 | `check`: all green, first try. |
| 39 | `plan` and mermaid. I see my hosts, my secret and my volumes. |
| 41 | SSH page: "Do not copy into `~/.ssh/config`", then "put `Include` in `~/.ssh/config`". Which one? |
| 44 | Parallel agents: "In the ADE, add the repository". I use tmux. This page is not for me. |
| 48 | Is `$GH_TOKEN` in my shell? Two pages say "not known", two say yes. |
| 52 | I would try it on a free evening. I would not move my daily work this week. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/sandbox/how-to-connect-an-ade.md:58`
   - **What happened:** line 48 says "Do not copy the entry into `~/.ssh/config`: there, it gets the options of your other entries, for example `ForwardAgent yes` in `Host *`." Line 58 then says "put the line `Include <state directory>/ssh_config` at the top of `~/.ssh/config`". An `Include` meets the same `Host *` entry. `docs/cli/host-integration.md:31` confirms that the file "sets no `ForwardAgent`", so the user's `yes` applies and gives the sandbox the SSH agent of the Host.
   - **Expected:** one rule, safe for a reader with `ForwardAgent yes`. (This is reasoning from the pages and the rules of OpenSSH, not a run.)
   - **Fix:** remove the `Include` option, or make the generated file set `ForwardAgent no` and say so in both places.

2. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-run-parallel-agents.md:13`
   - **What happened:** the steps are "In the ADE, add the repository.", "Create one worktree for each agent." There is no command for a reader with a terminal, and nothing says that a shared MCP server is common to both agents.
   - **Expected:** the `git worktree add` commands and two terminals.
   - **Fix:** add a short "Without an ADE" block with the commands, and add the `sessions: "shared"` servers to the limits.

3. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/sandbox/how-to-run-parallel-agents.md:3`
   - **What happened:** "This guide shows how to run several agents at the same time in one sandbox." The guide never says that it is untested. Only `docs/verification.md:186` does: "Not known: the runs used one worktree and one compose project".
   - **Expected:** the status on the page, as the VS Code section does.
   - **Fix:** add "Not known: no run used two agents at once" at the top.

4. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/sandbox/reference.md:157`
   - **What happened:** for the placeholder in a `la-boiste ssh` session, the table says "Not known: `su agent -c` stood in for it". `docs/sandbox/secrets.md:136` also says not known. But `docs/verification.md:154` says "Verified [...] `$GH_TOKEN` in the sandbox was the placeholder `LB_PH_GH_TOKEN`", and the token guide relies on it.
   - **Expected:** one answer: my whole GitHub access depends on it.
   - **Fix:** put the result of the verified run in the two reference pages, with the kind of session that it used.

5. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/boiste-library.md:642`
   - **What happened:** the complete example has `#mise: tools: node: "22"` and no `libatomic`. `docs/sandbox/reference.md:50` says that a `node` in `tools` "also needs `packages: {libatomic: true}` (it did not work in the test without it)". I ran `check` on the example: `8 passed, 1 skipped`, so nothing warns the reader.
   - **Expected:** an example that works when I copy it.
   - **Fix:** add `packages: libatomic: true` to the example, or use `lang.node`.

6. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/sandbox/secrets.md:186`
   - **What happened:** "so that it survives a rebuild" is stated as a fact, also in `examples/daily-driver/Boistefile.cue:28`, `examples/mcp-servers/Boistefile.cue:30` and `examples/custom-dockerfile/Boistefile.cue:21`. `docs/boiste-library.md:133` says "Expected, not known".
   - **Expected:** the same certainty everywhere.
   - **Fix:** test it once, or write "expected" in each place.

7. `[severity: minor]` `[type: doc]` `[goal: 3]` `examples/mcp-servers/README.md:69`
   - **What happened:** "So the declaration stays after a rebuild." Two lines below: "Not known: [...] that the declaration stays after a rebuild".
   - **Expected:** no claim that the next paragraph takes back.
   - **Fix:** write "So the declaration should stay after a rebuild (not known)".

8. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/boiste-library.md:613`
   - **What happened:** the example adds `#mise: packages: libatomic: true` next to `lang.node`, and `docs/configuration.md:180` says "A Node.js image still needs `packages: {libatomic: true}`". `docs/sandbox/reference.md:50` says "The `lang.node` products add `libatomic` themselves", and `lang/node.cue` does it.
   - **Expected:** one rule.
   - **Fix:** remove the line from the `lang.node` examples, and limit the sentence to a `node` in `tools`.

9. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-work-on-a-project.md:117`
   - **What happened:** "The file `~/.gitconfig` is not in a volume, so run this command again after each `start` that rebuilds or recreates the sandbox."
   - **Expected:** a way as code. The field `files` exists for this, and `check` accepts my entry (its effect is not tested).
   - **Fix:** give a `files` entry that writes the credential helper, once tested.

10. `[severity: minor]` `[type: doc]` `[goal: 2]` `examples/daily-driver/README.md:5`
    - **What happened:** "The dotfiles of this example are a mise configuration repository, not a stow or chezmoi repository". The limit is clear and early, but the page gives no next step.
    - **Expected:** one sentence for the many readers with chezmoi or stow.
    - **Fix:** say what to do instead, for example run chezmoi in the sandbox after each rebuild, with its status.

11. `[severity: minor]` `[type: doc]` `[goal: 3]` `examples/daily-driver/README.md:11`
    - **What happened:** the page presents "Two agent CLIs with `agentic.claude.#use` and `agentic.codex.#use`", and does not say that the example never started. `docs/verification.md:203` says "Not known: `la-boiste check` only".
    - **Expected:** the status in the README of the example.
    - **Fix:** add one line under "Limits".

12. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/configuration.md:218`
    - **What happened:** the only summary of repeatable builds ("To make an image more repeatable, give an exact version to each tool") ends the upgrade section. It omits the apk packages, the builder and the `lang.*` defaults, which are in other pages.
    - **Expected:** one list of what is pinned and what is not.
    - **Fix:** give it its own heading, "What is pinned", and link to it from `daily-driver` and from `rebuild`.

13. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/boiste-library.md:619`
    - **What happened:** "needs the `base` and `tools` hosts only (verified)". `docs/verification.md:70` says "Seen, no command recorded".
    - **Expected:** the words of the verification page.
    - **Fix:** replace "(verified)" with "(seen, no command recorded)".

14. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/sandbox/how-to-sign-commits.md:80`
    - **What happened:** "The cause is not known." `docs/verification.md:124` says "Cause known" and describes the fix.
    - **Expected:** the current state.
    - **Fix:** update or remove the line. (Found by a search, outside her path.)

15. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-connect-an-ade.md:93`
    - **What happened:** "Run `la-boiste ssh`. It uses the same `ssh_config` as the ADE." No page that I searched covers `tmux`, the `TERM` variable or what happens to processes when the connection ends.
    - **Expected:** two or three lines for a reader who works only in a terminal.
    - **Fix:** add them after one real session, with the status.

16. `[severity: minor]` `[type: product]` `[goal: 2]` `examples/daily-driver/Boistefile.cue:54`
    - **What happened:** one missing key file gives `Result: 7 passed, 1 failed, 1 skipped (2 errors).` `check` reports it under `sshAgent` and under `"/etc/gitconfig#key"`. In the same way, `dotfiles` with `tools` prints one message twice, under the internal name `_image`.
    - **Expected:** one error for one cause, on the field that I wrote (`#mise.git.sign`, `#mise.dotfiles`).
    - **Fix:** merge the errors that have the same source.

17. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `docs/verification.md:203`
    - **What happened:** "Not known: `la-boiste check` only", for the example that is my scenario.
    - **Expected:** one `start` of `daily-driver`, with the build time.
    - **Fix:** record the runs of section 7, this one first.

## 11. Out of scope

| Limit | What I wanted | Where it is stated | Minute | |
|---|---|---|---:|---|
| chezmoi | My dotfiles as they are | `examples/daily-driver/README.md:5`: "a mise configuration repository, not a stow or chezmoi repository" | 6 | in time |
| OAuth of MCP servers | The sign-in of my tracker | `examples/mcp-servers/README.md:86`: "OAuth sign-in of an MCP server is out of scope." | 11 | in time |
| Hosted MCP servers | My tracker behind the aggregator | `examples/mcp-servers/README.md:87`: "A hosted server has no place in it." | 11 | in time |
| Version of an agent CLI | To pin Claude Code and Codex | `docs/sandbox/reference.md:51`: "Not pinned. [...] The library has no version field for a harness." The README also says it. | 3 | in time |
| Build with no cache | A clean rebuild | `docs/sandbox/reference.md`, row "Build cache": "La boiste has no option to build with no cache." | 26 | in time |

My opinion: the scope is reasonable. Support for chezmoi would bring many readers like me, but the clear sentence is enough for now.

## 12. What works well

- The examples are real configuration files. I merged three of them and passed `check` on the first run.
- The comments in the examples and in the schema explain the reason, not the syntax.
- `la-boiste plan` shows each host, secret destination and mount. `mermaid` works with nothing to install.
- "Not known" is written in many places, with what to test next. Keep it, and make the pages agree on it.
- The limits on chezmoi and OAuth are in the README of the example, before I write anything.
- The table "Which command applies the change" answers the question of my last step at once.
- `mise.#Sandbox` with the `#use` of each product: two agents, two languages and a forge in five lines, with their hosts.
