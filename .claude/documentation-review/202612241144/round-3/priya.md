# Report: Priya (run 202612241144, round 3)

## 0. Context check

1. Notes about la boiste in my context before I read the clean copy: **no**. (My context had generic user instructions and tool lists. None is about la boiste.)
2. File read outside `<WS>`: **no**. (I read no `.remember/` file of the workspace either.)

Limits of this simulation:

- I opened several files in full or in large parts with `cat`, so I saw more than Priya reads. The log below counts only what she would read. Its minutes are estimates from word counts and the persona parameters, not measures.
- `<WS>/replays/` exists but is **empty**. No stage B step could be compared with a real run.

## 1. Verdict

"I got a file that passes `check` with my tools, both agents, the memory server and a token, and the schema is a pleasure to read. But my chezmoi dotfiles are one sentence ending in 'no run did this', the documented hand-written `harness` example fails `check`, and half of my daily setup is 'not known'."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Reason |
|---|---:|---|
| Goal | 6 | Stage A done at about minute 39 of 40, but with 11 different pages before the first result (maximum 10), so the brief caps this at 6. The chezmoi step is a guess. |
| Ease | 6 | The examples and the schema are easy to find. The build hosts of a tool, chezmoi and the git credential are spread over many pages. |
| Clarity | 6 | Limits are stated honestly. Some pages contradict each other, and one documented value fails `check`. |
| Time | 5 | About 49 minutes with the stage B reading, against 40. |

**Product confidence: 4/10.** Steps that limit it:

- chezmoi in a `provision` step: "no run did this".
- VS Code Remote-SSH: not known.
- Two agents at once in one sandbox: not known.
- Codex sign-in: not known.
- Hosted MCP server declared in the agent CLI: not known.
- `GH_TOKEN` in a `la-boiste ssh` session: the reference says not known.
- Build of neovim, tmux and chezmoi through mise on the closed build network: no page names them.
- No replay for any step.

## 3. Reading log

| # | Page | Words | Read (approx.) | Mode | Min |
|---:|---|---:|---:|---|---:|
| 1 | `README.md` | 1500 | 1500 | skim | 1.9 |
| 2 | `examples/README.md` | 695 | 695 | skim | 0.9 |
| 3 | `examples/daily-driver/Boistefile.cue` | 282 | 282 | careful | 1.0 |
| 4 | `examples/daily-driver/README.md` | 630 | 630 | careful | 2.3 |
| 5 | `examples/mcp-servers/README.md` | 852 | 610 | careful | 2.2 |
| 6 | `examples/mcp-servers/Boistefile.cue` | 390 | 390 | careful | 1.4 |
| 7 | `examples/full-reference/Boistefile.cue` | 1540 | 1540 | skim | 1.9 |
| 8 | `internal/config/schema.cue` | 2482 | 2482 | skim | 3.1 |
| 9 | `docs/boiste-library.md` | 6150 | 800 + 1000 | careful + skim | 4.2 |
| 10 | `docs/sandbox/reference.md` | 5465 | 700 + 700 | careful + skim | 3.4 |
| 11 | `docs/sandbox/how-to-work-on-a-project.md` | 2064 | 500 | careful (token section) | 1.8 |
| | **First result: `check` passes** | | | | **~39** |
| 12 | `docs/sandbox/secrets.md` | 3217 | 500 | careful (sign-in, OAuth) | 1.8 |
| 13 | `docs/sandbox/how-to-connect-an-ade.md` | 1337 | 600 | careful | 2.1 |
| 14 | `docs/sandbox/how-to-run-parallel-agents.md` | 677 | 350 | careful | 1.3 |
| 15 | `docs/cli/how-to-change-an-environment.md` | 1874 | 400 | careful | 1.4 |
| 16 | `docs/cli/commands.md` | 10000 | 230 | section `ssh` only | 0.8 |

| Total | Minutes |
|---|---:|
| Reading, before the first result / after | 24.1 / 7.4 |
| Changes of page (0.5 each) | 5.5 / 2.5 |
| Searches (chezmoi, neovim and tmux, build hosts, OAuth) | 1.2 |
| Returns (2) | 1.8 |
| Actions (write 5, `check` and `plan` 1.5) | 6.5 |
| **Total** | **about 49, budget 40** |
| Wait time | Not measured: no replay. The reference gives 67 s for a `claude`-only build. It gives no time for an image with tools and a second build. |

Time to the first concrete result: about 39 minutes. Different pages: 16 (11 before the first result). Returns: 2.

**Path.** README > examples/README > daily-driver (cue, README) > mcp-servers (README, cue) > full-reference > schema > library > sandbox reference > *return* library (which build hosts a tool needs: the reference sends back to it) > *return* daily-driver README (the chezmoi sentence, because the reference row sends back to it) > how-to-work-on-a-project > `check`, `plan` > secrets > connect an ADE > parallel agents > change an environment > commands.

**Hidden critical information**

- `git config --global` for the token must be run again after each recreated sandbox (`how-to-work-on-a-project.md:117`). With chezmoi this file is also a dotfile. The daily-driver README does not say it.
- The library writes `~/.config/mise/config.lb.toml`. Only the source `image.cue` shows it. The docs give `MISE_ENV=lb` and never name the file. A chezmoi repository that manages `~/.config/mise` writes in the same folder.
- `cmds` is required in a hand-written `harness` entry. I learned it from the error.

**Found too late**

- VS Code Remote-SSH: the README does say "not known" in Status, but a skimming reader sees it only in the ADE guide, after the file is written.

## 4. Assistant moments

One. Minute ~33, `examples/daily-driver/README.md`. Reason: "or in a `provision` step" has no example, and `provision` runs as `root` while the dotfiles belong to `agent`. She is not blocked for 3 minutes, she guesses, but she is tempted. She types the request of her persona file:

```text
Set up a "daily-driver" Boistefile with "la boiste" (current folder): zsh, tools through mise (neovim, tmux, node, go, ripgrep, gh), my dotfiles from my public chezmoi repository over HTTPS, Claude Code and Codex, the MCP server `memory` and the hosted MCP server of my issue tracker (it signs in with OAuth), two volumes, a GitHub token as a secret, and SSH access for neovim and VS Code. Validate it with `check` and `plan`.
```

Risks for an assistant:

- It can put the chezmoi URL in `#mise.dotfiles`. The field accepts any repository URL, and `check` cannot see that it is a chezmoi repository.
- It can copy the `#mise.harness` value of the agent guide, which fails.
- It can put the hosted server in `toolset.mcp`.

## 5. Stage A: success, with guesses

Files: `work/priya/Boistefile.cue`, `work/priya/memory/Dockerfile` (copied from the example). Variants for the tests are in `work/priya/t/`.

| Command | Result |
|---|---|
| `check` | Exit 0. "7 passed, 1 warning, 1 skipped. daily-driver can start." The warning is the approval of `gh auth token`. |
| `plan` | Exit 0. "Plan: 6 to add, 0 to change, 0 to remove, 2 to build." |
| `plan --format mermaid` | Exit 0. It shows the sandbox, the memory server, the aggregator, 4 volumes, the secret and its destination, and the run and build networks. |

The plan shows what she wants: 14 run rules, `GH_TOKEN` with `send_to = ["api.github.com", "github.com"]`, volumes `work`, `claude`, `codex`, `memory`, and the step `50-chezmoi` as a hash. It does not show the tools or the shell, as the docs say.

She wanted one volume for the state of the agents. The docs say one for each harness, clearly and in time, so she has two.

**Guesses**

1. The whole chezmoi step: `su agent -c 'HOME=... chezmoi init --apply <url>'`, the path of the shim, and `optional: true`.
2. The mise names `neovim`, `tmux`, `chezmoi`, and that they need no more build hosts. The docs name `gh`, `uv` and `ripgrep` only.
3. The exact versions of the tools. `check` does not test them, and the docs say so.
4. The host of the hosted MCP server (`mcp.linear.app`, an example), and that one host is enough for its OAuth.
5. `gh auth token` as a source. The how-to recommends a file with a fine-grained token.

**Tests of documented statements**

| Test | Result |
|---|---|
| `dotfiles` with `tools` | Refused, as documented. The message is clear, but it is printed twice, on the internal fields `_image` and `out`. |
| `harness: claude: {npm: [...]}`, as in the agent guide | **Refused**: `cmds   # field not allowed` |
| The same with `cmds: []` | Passes |
| The same with `@anthropic-ai/claude-code@2.0.0` | Passes `check`. The build is not known. |
| Example `mcp-servers` | Can start, with warnings (variable not set, approval) |
| Example `daily-driver` | Fails only for the missing `~/.ssh/lb_signing.pub`. "Prepare" tells how to make it. |
| Example `full-reference` | Fails only for the three missing Host files that its README announces |

## 6. Stage B: commands in their order

No replay exists for any of them.

| # | Command | What the documentation says | Status in the docs |
|---:|---|---|---|
| 1 | `la-boiste start`, then `y` | Shows the changes, asks for approval, builds 2 images, prints the `ssh_config` path. macOS can ask for the keychain password because of the secret. | Parts verified. The exact moment of the keychain prompt is not known. |
| 2 | `la-boiste ssh`, then `tmux`, `nvim` | Login shell zsh as `agent`, mise activated | Nothing on tmux or neovim |
| 3 | `echo $GH_TOKEN`, then `git config --global credential...`, then `git clone https://github.com/<owner>/<project> ~/work/<project>` | Must print `LB_PH_GH_TOKEN`; repeat the `git config` after each recreated sandbox | Clone and push verified with a broad token; the variable in the session "not known" (finding 5) |
| 4 | `claude`, open the URL on the Host, paste the code | Clear | Seen, no command recorded |
| 5 | `codex login --device-auth`, or `la-boiste ssh daily-driver -L 1455:localhost:1455` then `codex login` | Clear | Not known |
| 6 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`; the TOML block in `~/.codex/config.toml` | Clear, ready to copy | The exact line is not known; `claude mcp list` connected is verified |
| 7 | Hosted server: `claude mcp add ...` with its URL, then OAuth | "not known" | Not known, OAuth out of scope |
| 8 | VS Code: `remote.SSH.configFile` = `~/.local/state/la-boiste/daily-driver/ssh_config`, `remote.SSH.localServerDownload` = `always`, connect to `daily-driver` | Clear, with the reason not to use `Include` | Not known |
| 9 | `git worktree add ../feat-a -b feat-a`, the same for `feat-b`; two terminals with `la-boiste ssh`; `claude` in one, `codex` in the other | Clear and short | Not known |
| 10 | Add a tool in `#mise.tools`, then `check`, `plan`, `start` | `start` rebuilds the image and keeps the volumes. `rebuild` is only for a forced build. | `rebuild` verified by a VM test |
| 11 | `la-boiste stop` | Up to 30 s for a process that ignores TERM | Verified |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `start` | Managed image with neovim, tmux, node, go, ripgrep, gh, chezmoi, two harnesses, plus the memory image | Build passes on the closed network, duration, prompts, keychain dialog |
| `start` with a chezmoi `provision` step | Public repository over HTTPS | Files owned by `agent`, behavior at the second `start`, message when it fails |
| `la-boiste ssh`, then `tmux`, `nvim` | macOS terminal | Terminal type, colours, plugins that download |
| `echo $GH_TOKEN` | Normal `la-boiste ssh` session, and inside tmux | The placeholder is there |
| VS Code Remote-SSH | `localServerDownload: always` | Connection, memory, extensions |
| `codex login --device-auth` | Codex volume | Sign-in works and survives a rebuild |
| Two agents | Two worktrees, Claude Code and Codex | Both work, memory used, both call `memory` |
| Hosted MCP server with OAuth | Declared in Claude Code | Callback of the browser, hosts needed |
| `start` after a new tool | Volumes with data | Sign-ins and clones still there, duration |

## 8. Answers to the questions

### 8.1 Contradictions between the reference, the examples and the schema

| # | Page A | Page B | Who is right |
|---:|---|---|---|
| 1 | `docs/agent-guide.md:81`: `{claude: {npm: ["@anthropic-ai/claude-code"]}}` | The library requires `cmds` too | The CLI refuses the guide's value |
| 2 | `docs/sandbox/reference.md:73`: "one product for each harness, except `auggie`" | `docs/boiste-library.md:137`: "`auggie` has a product"; `docs/agent-guide.md:66` | `auggie.cue` exists: the reference is wrong |
| 3 | `docs/boiste-library.md:16`: the import table lists 7 harnesses, without `auggie`, on a page that "lists every name" | The same page, line 137 | The table is incomplete |
| 4 | `examples/full-reference/Boistefile.cue:273-274`: "Same \"image\" forms as the sandbox, except \"mise\"" | `schema.cue:280`: `#SandboxImage: #ServerImage` | The schema: there is no `mise` image form any more |
| 5 | `examples/daily-driver/Boistefile.cue:50`: "Pin \"ref\" ... to make the image repeatable" | `reference.md:51`, `security-model.md:173`: agent CLIs not pinned, "Two builds of one file can differ" | The reference |
| 6 | `how-to-work-on-a-project.md:119`: not known that a session has `GH_TOKEN` | `verification.md:120`: clone and push with this credential helper verified | Unclear to a reader |
| 7 | `boiste-library.md:3` and its import table: `boiste` holds `#OnPort`, `#OnPorts` | Line 650 of the same page and `internal/config/boiste/README.md:17` add `#Registries` | The second |
| 8 | `examples/daily-driver/README.md:47`: `fish -ic`, `bash -ic` | `docs/cli/commands.md:545`: `bash -lic`, `fish -lic` | Not known |

The rest agrees: volumes, mounts, secrets with `sendTo`, MCP fields, resource defaults and sets are the same in the schema, the examples and the reference.

### 8.2 What she must change

| Part | Change | Where | Minute |
|---|---|---|---:|
| Dotfiles | chezmoi does not work with `dotfiles`. Install it as a tool and run it at each start, by hand or in `provision`. | `examples/daily-driver/README.md:5` | ~6 |
| Tools | They stay in `#mise.tools`, because `dotfiles` excludes `tools`. Exact versions to pin. Node needs `libatomic`, which `lang.node` adds. | daily-driver, library, reference | ~6 to 25 |
| Agent settings | `~/.claude` and `~/.codex` are volumes, so dotfiles in the image are hidden there | `examples/mcp-servers/README.md:69` | ~9 |
| MCP servers | Local servers go in `toolset.mcp`; each agent gets one URL, declared by hand. The hosted server stays in the agent CLI (not known). | `examples/mcp-servers/README.md` | ~10 |
| Git | HTTPS with a placeholder token, and a credential helper to set again after each recreated sandbox | `how-to-work-on-a-project.md` | ~31 |
| SSH | Use the generated `ssh_config`, not `~/.ssh/config`. No `Include`. | `how-to-connect-an-ade.md` | ~43 |

### 8.3 Two agents in parallel

By the docs, yes for files, if she does this: one worktree and one branch for each agent, one volume for each harness, `sessions: "shared"` for `memory`, and a `docker compose -p` name for each worktree if she uses compose. The guide says plainly that no run used two agents at once. The agents share the files, the network rules and the secrets, so nothing stops one from writing in the worktree of the other.

### 8.4 Identical rebuild

No. The docs say so, on several pages, but the daily-driver example suggests the opposite.

| Pinned | Not pinned |
|---|---|
| Wolfi base (digest), mise (SHA-256), tools with an exact version, `ref` of `dotfiles` if it is a tag or a commit, host keys (`Boistefile.lock`) | Claude Code and Codex (latest npm), system packages, builder image `alpine:3.21` (tag), `node:24-alpine` and `server-memory` in the example Dockerfile, the chezmoi repository (branch head at each start) |

`rebuild` can also keep an old agent CLI from the layer cache. The way to force a new one is `msb remove --force lb-builder`, and the docs say that its effect is not known.

## 9. Journal

| Minute | Event |
|---:|---|
| 0 | README, skimmed. Clear in ten lines. She goes to the examples. |
| 3 | `daily-driver`: exactly her case. Good. |
| 6 | "not a stow or chezmoi repository". Bad news, but early. |
| 9 | `mcp-servers`: one URL for all servers, commands ready to copy. OAuth is out of scope, hosted servers have no place. She drops that part to "try in the CLI". |
| 13 | `full-reference`, then the schema. The comments are excellent. |
| 20 | Library: `#use` and `#mise` make sense. The page is long; she reads two sections. |
| 27 | Sandbox reference: the `tools` row is one dense paragraph. She goes back to the library for the build hosts. |
| 31 | Token section: clear, but the `git config` to repeat annoys her. |
| 33 | Back to the chezmoi sentence. No example. She guesses a `provision` step. |
| 39 | `check` passes the first time. `plan` is very good. |
| 43 | VS Code: precise settings, but "Not known". |
| 46 | Parallel agents: "no run used two agents at once". |
| 49 | Change an environment: the table answers at once. Over budget. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` `examples/daily-driver/README.md:5`
   - What happened: "With a chezmoi or stow repository, run the tool in the sandbox after each `start` that recreates it, or in a `provision` step. Not known: no run did this." There is no snippet. `provision` runs as `root`, the dotfiles belong to `agent`, and the tool must first be in `tools`. I guessed all of it.
   - Expected: a block to copy.
   - Fix: add a `provision` example that runs chezmoi as `agent`, with the tool in `#mise.tools`, still marked "not known".

2. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/agent-guide.md:81`
   - What happened: the value "`{claude: {npm: ["@anthropic-ai/claude-code"]}}`" fails `check` with `cmds   # field not allowed`. The message says the opposite of the cause: `cmds` is missing.
   - Expected: a value of the field table passes `check`.
   - Fix: write `{claude: {npm: ["@anthropic-ai/claude-code"], cmds: []}}` and say that both keys are required.

3. `[severity: minor]` `[type: product]` `[goal: 2]` `internal/config/boiste/mise/image.cue:55`
   - What happened: `cmds: *[] | [...=~#noControl]` has a default, but an entry without `cmds` is refused. `check` then adds a second error on an image that is correct (`from   # invalid value ... it does not satisfy the schema`).
   - Expected: the default applies, or the error says that `cmds` is required.
   - Fix: make `npm` and `cmds` optional in the input, or report the missing field.

4. `[severity: important]` `[type: doc]` `[goal: 3]` `examples/daily-driver/Boistefile.cue:50`
   - What happened: "Pin "ref" to a tag or a commit to make the image repeatable." This file installs two agent CLIs that are never pinned, and `docs/security-model.md:173` says "Two builds of one file can differ."
   - Expected: the example does not promise a repeatable image.
   - Fix: write "to pin the dotfiles; the agent CLIs and the system packages stay unpinned".

5. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-work-on-a-project.md:119`
   - What happened: "Not known: that a session of `la-boiste ssh` has this variable." But `docs/verification.md:120` says that a clone and a push with this credential helper are verified, and the helper reads `$GH_TOKEN`. I do not know if my token works.
   - Expected: one status.
   - Fix: say in which kind of session the verified run was done, and align the two pages.

6. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-work-on-a-project.md:117`
   - What happened: "The file `~/.gitconfig` is not in a volume, so run this command again after each `start` that rebuilds or recreates the sandbox." For a daily driver this is a repeated manual step, and the daily-driver example does not mention it.
   - Expected: a declarative way, or a link from the example.
   - Fix: show the helper in a `files` or `provision` entry, and link it from the daily-driver README.

7. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/boiste-library.md:610` and `docs/cli/how-to-change-an-environment.md:59`
   - What happened: "If the tool comes from a source other than GitHub releases, add its hosts to `#mise.buildOutbound`". Nothing says how to know the source of a mise tool. I did not know it for `tmux` and `neovim`.
   - Expected: a way to find out before a build fails.
   - Fix: name the mise command or page that gives the backend of a tool, and add a few common tools as examples.

8. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/sandbox/reference.md:73`
   - What happened: "has one product for each harness, except `auggie`". `docs/boiste-library.md:137` says "`auggie` has a product", and `auggie.cue` exists. The import table at `docs/boiste-library.md:16` also omits it.
   - Expected: the same list everywhere.
   - Fix: remove the exception, and add `auggie` to the import table.

9. `[severity: minor]` `[type: doc]` `[goal: 4]` `examples/full-reference/Boistefile.cue:274`
   - What happened: "as the sandbox, except "mise"". The schema has the same image forms for both (`#SandboxImage: #ServerImage`).
   - Expected: a comment that matches the schema.
   - Fix: delete `, except "mise"`.

10. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/boiste-library.md:3`
    - What happened: "`boiste.cue` holds `#OnPort` and `#OnPorts`." Line 650 of the same page adds "the type of the registries (`#Registries`...)".
    - Expected: one answer on a page that "lists every name".
    - Fix: add `#Registries` to the introduction and to the import table.

11. `[severity: minor]` `[type: doc]` `[goal: 2]` `examples/daily-driver/README.md:47`
    - What happened: "(or `fish -ic`, `bash -ic`, as `shell` says)". `docs/cli/commands.md:545` says "`bash -lic`, `fish -lic`".
    - Expected: one form.
    - Fix: use `-lic` on both pages, or explain the difference.

12. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/sandbox/reference.md:150`
    - What happened: "| `MISE_ENV` | `lb` | Always |". The docs never name the file that this selects, `~/.config/mise/config.lb.toml`. A dotfiles repository that manages `~/.config/mise` needs to know it.
    - Expected: the file and its priority over `config.toml`.
    - Fix: add one sentence to the `tools` row.

13. `[severity: minor]` `[type: maintainer-decision]` `[goal: 3]` `docs/sandbox/reference.md:51`
    - What happened: "The library has no version field for a harness. To pin a version, use a Dockerfile image." But `harness: claude: {npm: ["@anthropic-ai/claude-code@2.0.0"], cmds: []}` with no `#use` passes `check`. I did not build it.
    - Expected: to know if this is supported.
    - Fix: test the build, then document it or refuse it.

14. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `docs/sandbox/how-to-connect-an-ade.md:56`
    - What happened: VS Code Remote-SSH is "Not known."
    - Expected: one real connection.
    - Fix: record a run with `remote.SSH.localServerDownload: always`.

15. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `docs/sandbox/how-to-run-parallel-agents.md:3`
    - What happened: "Not known: no run used two agents at once."
    - Expected: one real run.
    - Fix: record Claude Code and Codex in two worktrees.

16. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `replays/`
    - What happened: the folder of this round is empty, so no command of stage B has a replay.
    - Expected: at least `start`, `ssh` and `rebuild` of a daily-driver environment.
    - Fix: record them (section 7), or check that the preparation of the workspace copied them.

## 11. Out of scope

| Wanted | Where the limit is stated | Minute | In time? | Finding |
|---|---|---:|---|---|
| Hosted MCP server in `toolset.mcp` | `examples/mcp-servers/README.md:87`: "`toolset.mcp` runs local servers only" | ~10 | In time | None |
| OAuth sign-in of an MCP server | `examples/mcp-servers/README.md:86`: "OAuth sign-in of an MCP server is out of scope." | ~10 | In time | None |
| chezmoi repository in `dotfiles` | `examples/daily-driver/README.md:5`: "not a stow or chezmoi repository" | ~6 | In time | 1 (the workaround, not the limit) |
| Identical rebuild with pinned agent CLIs | `docs/sandbox/reference.md:51`: "Not pinned." | ~26 | Late: the example suggested the opposite first | 4 |
| One volume for the state of both agents | `examples/daily-driver/README.md`: "Give each harness its own volume" | ~6 | In time | None |

Opinion: the scope is right for a personal sandbox. Pinned agent CLIs are the one thing that a person who versions her setup misses most, and the docs already plan a version field.

## 12. What works well

- `daily-driver` is a scenario that matches a real person, and its README says what is not tested.
- `schema.cue`: a layout, conventions and a comment for each field. It is the best reference of the project.
- `check` passed on the first complete file. `plan` shows each secret with its destination, each network rule and what needs approval.
- One URL for all MCP servers, with a block to copy for Claude Code and for Codex.
- The table "Which command applies the change" answers a daily question at once.
- The warning against `Include` in `~/.ssh/config`, with its reason (`ForwardAgent`).
- "Not known" is written where a reader takes the decision, not only in `verification.md`.
- Of the three examples that I ran, `mcp-servers` can start, and `daily-driver` and `full-reference` fail only for Host files that their READMEs announce.
