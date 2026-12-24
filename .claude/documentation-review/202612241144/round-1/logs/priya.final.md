The report is written to `$TMPDIR/tmp.YOpCt2aXY8/priya.md`. The full text follows, as the brief asks.

# Persona report: Priya, power user who versions her whole setup

Run 202612241144, round 1.

## 0. Context check

1. Before I read the clean copy, did my context contain notes about la boiste? **No.** It contained general user instructions, with nothing about the project.
2. Did I read a file outside `<WS>`? **No.** I listed the folder of the report, and read no file in it.

Reliability notes:

- `<WS>/replays/` is **empty**. Every step of stage B is a replay gap.
- I opened more text than Priya reads (whole files instead of sections). The log below counts only what she reads. The contradiction audit (question 1) is extra work after the timed scenario. Each finding found only there says "audit".
- I did not read the Go code.

## 1. Verdict

"I got a valid daily-driver file in about 34 minutes, and the library composes very well. But my chezmoi repo is not supported, my issue tracker's hosted MCP server has no documented place, and the pages contradict each other often enough that I now trust `check` more than the docs."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Reason |
|---|---:|---|
| Goal | 7 | Stage A done at minute 37.6 of 40. The chezmoi step is a guess. |
| Ease | 6 | Facts for one file are spread over 8 pages. The two main reference pages have more than 5 000 words each. |
| Clarity | 5 | An example in the Secrets reference fails `check`. Comments of the full reference are false. Old names remain. |
| Time | 6 | Stage A uses 94 % of the budget. Stage B goes over it (46.6 minutes). |

**Product confidence: 4/10.** Steps that limit it:

- The two-agent example (`daily-driver`) is "Not known: `la-boiste check` only".
- VS Code Remote-SSH, the sign-in of Codex, several agents in one sandbox, and a tool call by an agent through the aggregator: all "Not known".
- No replay for any step.
- My chezmoi step, and tmux and neovim installed by mise, are not covered by any page.

## 3. Reading log

Minutes are calculated with the persona parameters, not measured.

| # | Page | Words | Words read | Mode | Min |
|---|---|---:|---:|---|---:|
| 1 | `README.md` | 1496 | 600 + 900 | careful + skim | 3.2 |
| 2 | `examples/README.md` | 695 | 350 + 345 | careful + skim | 1.6 |
| 3 | `examples/daily-driver/` (README, Boistefile) | 883 | 883 | careful | 3.1 |
| 4 | `examples/mcp-servers/` (README, Boistefile) | 1200 | 1200 | careful | 4.3 |
| 5 | `internal/config/schema.cue` | 2482 | 2482 | skim | 3.1 |
| 6 | `docs/boiste-library.md` | 6137 | 700 + 1500 | careful + skim | 4.4 |
| 7 | `docs/sandbox/reference.md` | 5306 | 500 + 1200 | careful + skim | 3.3 |
| 8 | `docs/sandbox/how-to-work-on-a-project.md` | 1798 | 450 | careful | 1.6 |
| R1 | `docs/boiste-library.md` | | | return | 1.2 |
| R2 | `docs/sandbox/reference.md` | | | return | 1.1 |
| 9 | `docs/sandbox/how-to-connect-an-ade.md` | 1321 | 500 | careful | 1.8 |
| 10 | `docs/sandbox/how-to-run-parallel-agents.md` | 613 | 613 | skim | 0.8 |
| 11 | `docs/sandbox/secrets.md` (agent sign-in) | 3134 | 330 | careful | 1.2 |
| R3 | `examples/mcp-servers/README.md` | | | return | 1.1 |
| 12 | `docs/cli/how-to-change-an-environment.md` (add a tool) | 1568 | 220 | careful | 0.8 |

| Total | Stage A | Stage B | Sum |
|---|---:|---:|---:|
| Reading | 24.6 | 4.6 | 29.2 |
| Page changes | 3.5 | 2.0 | 5.5 |
| Searches | 1.2 (4) | 0.3 (1) | 1.5 |
| Returns | 2.3 (2) | 1.1 (1) | 3.4 |
| Actions | 6.0 | 1.0 | 7.0 |
| **Total** | **37.6** | **9.0** | **46.6 / 40** |

- Time to the first concrete result (`check` passes): about 33.8 minutes, after 8 different pages (limit: 10).
- Different pages: 12. Returns: 3.
- The budget ends during stage B, on the ADE page.
- Wait time: not measured, because there is no replay. The docs prepare the reader with "Image build, `claude` only | 67 s" and "The first build takes some minutes".

**Path**: README → examples index → daily-driver → mcp-servers → schema → library → sandbox reference → how to work on a project → [first valid file] → library (return: volumes per harness, `libatomic`) → reference (return: what survives a rebuild) → connect an ADE → parallel agents → secrets → mcp-servers (return: the `claude mcp add` line) → change an environment.

**Hidden critical information**

- `libatomic`: Node.js installed by mise needs this apk package. It is in the library page, but neither `daily-driver` nor `full-reference` sets it, and `check` says nothing. My first file passed `check` without it.
- "Give each harness its own volume": in the example README and in the library. `check` and `plan` accept one shared volume with no warning.

**Found too late**: no page says that `toolset.mcp` cannot declare a hosted server. I inferred it from the required `image`.

## 4. Assistant moments

One moment. Minute 40, page `docs/sandbox/how-to-connect-an-ade.md`. Reason: budget used, with VS Code, parallel worktrees and the hosted MCP server still open. The request is the one of the persona file:

```text
Set up a "daily-driver" Boistefile with "la boiste" (current folder): zsh, tools through mise (neovim, tmux, node, go, ripgrep, gh), my dotfiles from my public chezmoi repository over HTTPS, Claude Code and Codex, the MCP server `memory` and the hosted MCP server of my issue tracker (it signs in with OAuth), two volumes, a GitHub token as a secret, and SSH access for neovim and VS Code. Validate it with `check` and `plan`.
```

What can trap an assistant:

- `docs/agent-guide.md:93` gives `sendTo: [hosts]`, a list. The schema wants a set.
- `docs/agent-guide.md:97` says of `files` and `provision`: "do not write them for a managed image". The full reference writes both for a managed image.
- An assistant can put a chezmoi URL in `dotfiles`: `check` passes, because it does not read the repository.

## 5. Stage A: success, with two needs dropped or worked around

Files in `<WS>/work/priya/`: `Boistefile.cue`, `memory/Dockerfile` (copied from the example), `gh-token` (dummy value), `plan.txt`, `plan.mmd`.

- `check`: "Result: 8 passed, 1 skipped. daily-driver is ready: la-boiste start", exit 0. It passed the first time.
- `plan`: "Plan: 6 to add, 0 to change, 0 to remove, 2 to build.", exit 0. It shows 4 volumes, `GH_TOKEN` with its two `send_to` hosts, 11 outbound rules, the closed build list and the `memory` server with no network.
- `plan --format mermaid`: exit 0. The diagram shows the same volumes, secret, hosts and server.
- `plan` does not show the tools, only a hash. The daily-driver README says so, so this is not a finding.

Changes from the scenario:

- One volume for each agent, not one for both.
- The hosted OAuth MCP server is not in the file.
- chezmoi is a tool plus a `provision` step, not `dotfiles`.

What I guessed:

1. `chezmoi` as a mise tool, and `provision` with `su agent -c '... chezmoi init --apply ...'`. No page describes it.
2. That mise can install `neovim` and `tmux` with only the default build hosts. The docs say that a wrong name fails at the build only.
3. The version numbers of the tools. I did not look them up.
4. That one `GH_TOKEN` serves `git` and `gh` with two `sendTo` hosts. The project guide supports this for `api.github.com`.

## 6. Stage B

No replay exists, so the column "Replay" is "gap" for every step.

| # | Command | What the documentation said | Status in the docs | Replay |
|---|---|---|---|---|
| 1 | `la-boiste start`, then `y` | Changes, one question, build lines, the `ssh_config` path. A keychain prompt is possible with `secrets`. | Two-agent example: not known | gap |
| 2 | `la-boiste ssh`, then `tmux new -s main`, `nvim` | The login shell opens. Nothing on tmux, neovim, `TERM` or plugin data. | No statement found | gap |
| 3 | `git config --global credential.https://github.com.helper '...'`, then `git clone https://github.com/<owner>/<project> ~/work/<project>` | Clear. The helper is lost at each new sandbox. | Clone and push: verified | gap |
| 4 | `claude auth login` | Open the URL on the Host, paste the code. | See finding 9 | gap |
| 5 | `codex login --device-auth` | Turn on device codes in ChatGPT first. | Not known | gap |
| 6 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, and the `[mcp_servers.boiste]` block in `~/.codex/config.toml` | Clear, in the mcp-servers README. | Connection verified. The exact line, a tool call and Codex: not known | gap |
| 7 | VS Code: `remote.SSH.configFile` = `~/.local/state/la-boiste/daily-driver/ssh_config`, `remote.SSH.localServerDownload` = `always`, connect to `daily-driver` | Clear, and honestly marked "Not known". | Not known | gap |
| 8 | `git worktree add ../<project>-b -b feature-b`, then `claude` and `codex` in two tmux windows | The guide tells to use the ADE. The `git` command is my own knowledge. | Several agents: not known | gap |
| 9 | Add `jq` to `packages`, then `check`, `plan`, `start` | Clear. `start` rebuilds the image and keeps the volumes. | Rebuild tests: verified | gap |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `start` | Two harnesses, node, go, neovim, tmux, gh, one MCP server from a Dockerfile, one secret | The questions, the keychain prompt, the build time, whether tmux and neovim install with the closed list |
| `start` with the `provision` step | chezmoi run as `agent` | Whether the step has the network and the `PATH` of mise, and its message on failure |
| `ssh`, then `tmux` and `nvim` | A modern terminal on the Host | `TERM`, colours, `echo $GH_TOKEN` inside tmux |
| `codex login --device-auth` | First sign-in | The prompts and the end of the sign-in |
| `claude mcp add ...`, then a call of a `memory` tool | Claude Code and Codex | A tool call that returns a result |
| VS Code Remote-SSH | `ssh_config` of the state directory, server copied from the Host | The connection, the memory used, an extension install |
| Two agents in two worktrees | One sandbox of 8G | Memory, conflicts, `git worktree list` |
| `start` after a new tool | Volumes kept | The diff, the time, the sign-in of both agents still valid |

## 8. Answers to the questions

### Question 1: contradictions

I tested the rows marked "check" with small files in my work folder.

| # | Place A | Place B | Which is right |
|---|---|---|---|
| a | `docs/sandbox/secrets.md:113`: `allowOutbound: ["api.example.com:443"]` and `sendTo: ["api.example.com"]` | Schema: both are sets | Schema (check: "this field is a set") |
| b | `docs/agent-guide.md:93` and `:55`: `sendTo` as a list | Schema: a set | Schema |
| c | `examples/full-reference/Boistefile.cue:118` and its README line 16: a sandbox with `git` refuses its own `files` | `check` and `plan` accept `git` with another file | The CLI (check, plan) |
| d | `examples/full-reference/Boistefile.cue:148` and its README line 17: `lang` accepts text values only in `env` | `lang.node.#use` with `env: FOO: from: env: "HOME"` passes | The CLI, for `lang.node` (check) |
| e | `docs/sandbox/reference.md:53`: "add `boiste.mise.tools`" | `docs/configuration.md:174`: this name does not exist any more | `configuration.md` (check: "undefined field: mise") |
| f | `docs/sandbox/how-to-describe-the-access-of-an-environment.md:61`: `boiste.claude`, `boiste.codex` | `docs/boiste-library.md:33`: old names do not exist | Library page |
| g | `docs/security-model.md:165`: `scm.github.outbounds` has a port 22 rule, "write the HTTPS hosts by hand" | Library page and `github.cue`: `outbounds` is HTTPS only | Library |
| h | `docs/sandbox/reference.md:73`: no product for `auggie`; the import table of the library page omits it | `docs/boiste-library.md:137` and `agentic/auggie.cue`: the product exists | Library source |
| i | `docs/sandbox/reference.md:92`: `"auto"` is resolved "with `ssh-keyscan`" | `docs/cli/commands.md:695` and the library page: over HTTPS for most forges | Not checked in the code |
| j | `docs/sandbox/reference.md:157`: whether `la-boiste ssh` has the variables "is not known" | `secrets.md:136` and the project guide, line 119: the placeholder is in the session | Not known to me |
| k | `docs/agent-guide.md:97`: do not write `files` and `provision` for a managed image | Full reference writes both; `reference.md:88`: "You can also set them" | The CLI accepts them |
| l | `daily-driver` and `full-reference`: Node.js of mise with no `libatomic` | `docs/boiste-library.md:477`: it did not work without it | Not known; perhaps the apk Node.js of the harness brings it |
| m | `docs/verification.md:3`: sign-in of Claude Code "Verified" | `docs/verification.md:201`: "Not known: no command was recorded" | A question of wording |
| n | `examples/full-reference/Boistefile.cue:74`: "see node-private-registry" | No such example | Stale reference |

### Question 2: what she must change

| Part | Change | Where she learned it | Minute |
|---|---|---|---:|
| Dotfiles | chezmoi is not supported by `dotfiles`. Convert to a mise repository, or run chezmoi herself (guess). | `examples/daily-driver/README.md:5` | 6 |
| Tools | With `dotfiles`, the tools move to the repository. Without it, they go in `#mise.tools`. Exact versions only pin. | daily-driver README, then reference, Image | 6, 25 |
| Agent state | One volume for each agent | daily-driver README | 7 |
| MCP servers | Each local server gets an image and a MicroVM. Each agent CLI declares one URL. OAuth is out of scope. | mcp-servers README | 12 |
| Git | A placeholder token over HTTPS and a credential helper to run again after each new sandbox | How to work on a project | 28 |
| SSH | Use the generated `ssh_config`. Do not copy the entry into `~/.ssh/config`. | How to connect an ADE | 40 |
| Editor data | Plugin data outside a volume is lost at a rebuild. She must add volumes herself. | Reference, "What survives" | 37 |

### Question 3: two agents in parallel

Probably yes, but the docs mark several agents in one sandbox as "Not known". She gives each agent its own state volume, its own git worktree under `~/work` and its own branch, and a different compose project name if she uses compose. The `memory` server is `sessions: "shared"`, so both agents share one memory. Files, network rules and secrets are shared too. The guide assumes an ADE and gives no command for a terminal user.

### Question 4: identical rebuild

No, and the docs say so: "Two builds of one file can differ."

| Item | Pinned? |
|---|---|
| Wolfi base image | Yes, by digest, in the library |
| mise binary | Yes, by SHA-256 |
| Tools with an exact version | Yes. `"24"` and `"1.26"` in my file are prefixes, so not pinned |
| Agent CLIs | No, and there is no version field |
| apk packages | No version in the generated Dockerfile |
| Builder image `alpine:3.21` | A tag, not a digest |
| `memory` server | No: `node:24-alpine` and an npm install with no version |
| Dotfiles | Only if `ref` is a tag or a commit. My chezmoi step takes the default branch |
| `Boistefile.lock` | Records host keys only, not versions |

In the other direction, the layer cache can keep an old agent CLI at a `rebuild`.

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 to 3 | README. Clear pitch, honest limits. I skip the tutorial. |
| 4 to 8 | `daily-driver` is exactly my case. Line 5 says no chezmoi: annoying, but told at once. |
| 9 to 13 | mcp-servers. The `memory` server copies as it is. The last line says OAuth is out of scope. Can Claude Code call the hosted server directly? No answer. |
| 14 to 17 | The schema is excellent. `image!` is required, so no hosted server in `toolset`. |
| 17 to 26 | Library and reference: long, but `#use` composes well. |
| 27 to 34 | Token steps, then I write the file. `check` passes the first time. |
| 34 to 38 | I go back, split the agent volume and add `libatomic`. `check` did not warn me about either. `plan` is very readable. |
| 38 to 40 | VS Code has its own section, marked "Not known". Fair. |
| 40 | Budget used. I would ask the assistant now. |
| 40 to 47 | Parallel agents: written for an ADE, not for tmux. Adding a tool is simple. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/sandbox/secrets.md:113` and `:116` (audit)
   - What happened: the example for "an API of your own" uses `allowOutbound: ["api.example.com:443"]` and `sendTo: ["api.example.com"]`. `check` refuses both: "this field is a set: write {"value": true} instead of ["value"]".
   - Expected: an example of a reference page passes `check`.
   - Fix: write `allowOutbound: "api.example.com:443": true` and `sendTo: {"api.example.com": true}`.

2. `[severity: important]` `[type: doc]` `[goal: 3]` `examples/mcp-servers/README.md:86` and `docs/sandbox/secrets.md:206`
   - What happened: "OAuth sign-in of an MCP server is out of scope." and "The OAuth secrets of an MCP server live in the MCP Toolset MicroVM." Neither says that `toolset.mcp` cannot declare a hosted server, nor whether an agent CLI can connect to one directly. A server with a `url` fails `check` with "field not allowed" and a missing `image`.
   - Expected: one clear statement about hosted MCP servers, a common part of a daily setup.
   - Fix: say that `toolset.mcp` runs local servers only, and state the status of a hosted server declared in the agent CLI with its domain in `allowOutbound`.

3. `[severity: important]` `[type: doc]` `[goal: 2]` `examples/full-reference/Boistefile.cue:118` and `:148`, `examples/full-reference/README.md:16` and `:17` (audit)
   - What happened: "a sandbox with `git` refuses its own `files` in this version" and "a `lang` product accepts text values only in `env`". My test files with `git` plus a file, and with `lang.node` plus `env: FOO: from: env: "HOME"`, both pass `check`.
   - Expected: the file that shows "Every option of the schema" is true.
   - Fix: test the two claims with every product, then remove them and use the options in the example.

4. `[severity: important]` `[type: doc]` `[goal: 2]` `examples/daily-driver/Boistefile.cue:45` and `examples/full-reference/Boistefile.cue:96`
   - What happened: both have `packages: {"openssh-keygen": true, jq: true, ripgrep: true}` for a Node project, with no `libatomic`. `docs/boiste-library.md:477` says "Node.js: the image needs the apk package `libatomic` at run time" and "It did not work in the test without it."
   - Expected: the examples follow the rule, or the rule states its exception.
   - Fix: add `libatomic: true` to both examples, or say when the Node.js of a harness makes it unnecessary.

5. `[severity: minor]` `[type: maintainer-decision]` `[goal: 2]` `internal/config/boiste/mise/lang/node.cue`
   - What happened: the comment says "A Node.js image also needs the apk package "libatomic" at run time", but `lang.node.#use` does not add it, and `check` is silent.
   - Expected: the product adds what it needs.
   - Fix: let the Node.js products add `libatomic` to `#mise.packages`.

6. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/agent-guide.md:93` and `:97` (audit)
   - What happened: the type of `sandbox.secrets` is "`NAME: {from: <source>, sendTo: [hosts]}`", a list. Line 97 says "do not write them for a managed image" about `files` and `provision`, which the full reference writes for a managed image.
   - Expected: the page that is the field reference agrees with the schema.
   - Fix: write `sendTo: {"host": true}` here and on line 55, and limit line 97 to the entries that the library writes.

7. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/reference.md:53`, `docs/sandbox/how-to-describe-the-access-of-an-environment.md:61`, `examples/full-reference/Boistefile.cue:74` (audit)
   - What happened: old names remain: "add `boiste.mise.tools`", "A second file uses `boiste.claude` and `boiste.codex`", "see node-private-registry". The first gives "undefined field: mise". The example `node-private-registry` does not exist.
   - Expected: only current names outside the upgrade section.
   - Fix: replace them with `#mise.buildOutbound`, `agentic.claude` and `agentic.codex`, and a link to How to use a private registry.

8. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/security-model.md:165` (audit)
   - What happened: "The helpers of all forges, also `scm.github.outbounds`, have a port 22 rule, and it turns strict mode off." and "For GitHub, write the HTTPS hosts by hand." The library opens port 443 only, unless `#ssh: true`.
   - Expected: the list of known limits describes the current library.
   - Fix: say that `scm.<forge>.#use` is HTTPS only and that `#ssh: true` adds port 22.

9. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/verification.md:3` and `:201` (audit)
   - What happened: the summary lists "the sign-in of Claude Code and a session with a prompt" as verified. The table row says "Not known: no command was recorded".
   - Expected: one status for one statement.
   - Fix: use a third status, for example "Seen, no command recorded", in both places.

10. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/reference.md:157` (audit)
    - What happened: "Whether a session of `la-boiste ssh` has the variables is not known". `docs/sandbox/secrets.md:136` says "The secret works from the session."
    - Expected: I can know if `GH_TOKEN` is in my tmux session.
    - Fix: state the result for a `la-boiste ssh` session in one place, and link to it.

11. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-run-parallel-agents.md:3`
    - What happened: "The ADE creates the worktrees and the sessions." The steps start with "In the ADE". There is no path for a terminal user.
    - Expected: the `git worktree add` lines, and one line about two terminal sessions.
    - Fix: add a short section "Without an ADE", with a worktree under `~/work` for each agent.

12. `[severity: minor]` `[type: doc]` `[goal: 2]` `examples/daily-driver/README.md:5`
    - What happened: "not a stow or chezmoi repository" is clear and early, but it gives no way forward.
    - Expected: one sentence for the many readers who have such a repository.
    - Fix: say to convert the repository to mise `[dotfiles]`, or to run the dotfiles tool in the sandbox after each new sandbox, with its status.

13. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/sandbox/reference.md:73` and `:92` (audit)
    - What happened: "one product for each harness, except `auggie`", but the library has `agentic.auggie`. "It resolves `"auto"` on the Host with `ssh-keyscan`", but the `lock` section gives an HTTPS source for most forges.
    - Expected: the reference pages agree.
    - Fix: correct the two rows, and add `auggie` to the import table of the library page.

14. `[severity: minor]` `[type: maintainer-decision]` `[goal: 2]` `docs/boiste-library.md:134`
    - What happened: "Two harnesses on one volume share one folder: `check` accepts it, but nothing is tested." `check` gives no warning.
    - Expected: a warning, because the library knows both mounts.
    - Fix: decide if `check` warns when one `dir` volume is mounted at two paths of one machine.

15. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `<WS>/replays/`
    - What happened: the folder is empty, so no step of stage B could be compared with a real run.
    - Expected: at least `start`, `ssh`, the sign-in of both agents and a rebuild.
    - Fix: record the steps of section 7, first the start of a two-agent file.

## 11. Out of scope

| What I wanted | File and sentence | Minute | In time? | Finding |
|---|---|---:|---|---|
| Dotfiles from a chezmoi repository | `examples/daily-driver/README.md:5`: "The dotfiles of this example are a mise configuration repository, not a stow or chezmoi repository" | 6 | In time | 12 (missing next step, not the limit) |
| OAuth sign-in of an MCP server | `examples/mcp-servers/README.md:86`: "OAuth sign-in of an MCP server is out of scope." | 12 | In time | None |
| A hosted MCP server in `toolset.mcp` | Not stated | 16, inferred from the schema | Not stated | 2 |
| Pinned agent CLIs | `docs/sandbox/reference.md:51`: "The library has no version field for a harness." | 25 | In time | None |

Opinion: leaving out chezmoi and OAuth is reasonable for a pet project. Hosted MCP servers are now common, so the docs need a sentence about them even if the feature never comes.

## 12. What works well

- `sandbox: mise.#Sandbox & X.#use & Y.#use & {...}`: short, and my file passed `check` the first time.
- `check` messages: the line, the reason and the correction, for example for the old list form.
- `plan`: hosts, secrets with destinations, writable mounts, and "no network" for the `memory` server.
- `schema.cue`: its comments make it the best reference page of the project.
- The `memory` server and its Dockerfile copy with no change.
- "Not known" is written where it is true, above all in the VS Code section, which still gives usable settings.
- The table "What survives" and the table "Which command applies the change".
- The daily-driver README states the chezmoi limit in its second paragraph.
