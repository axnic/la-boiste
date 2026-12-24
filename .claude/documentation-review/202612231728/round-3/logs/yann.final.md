# Report: Yann, round 3, run 202612231728

This is the full report, also saved in `out/yann.md`.

## 0. Context check

1. Before I read the clean copy, did my context contain notes about la boiste? **No.** My context held general user instructions and a list of tools and skills, with nothing on la boiste. The path of the memory folder contains the words "lb-documentation-review", with no content.
2. Did I read a file outside `<WS>`? **No.** The general user instructions (`CLAUDE.md`, `RTK.md`, `NONO.md`) were loaded automatically.

Limits of this run, which affect the data:

- I listed the files of `<WS>`, so I saw the names of the files in `out/logs/`. I did not open them.
- I opened several pages in one batch before I wrote the file. The path in section 3 is therefore a model of Yann's order, not the exact order of my tool calls.
- I read more text than the log counts. Facts that Yann would skip are marked in section 3.
- I opened `internal/image` with one `grep`, for one claim: does `rebuild` take a new dotfiles commit in spite of the layer cache? The result shows that the dotfiles step is an `ADD` of the Git URL. It does not settle the cache question alone.
- `<WS>/replays/` is **empty**. Each step of stage B is a replay gap.

## 1. Verdict

"My daily driver passes `check` on the first try, and the schema is good. But the dotfiles tutorial describes a `plan` output that does not exist, the 'full reference' example disagrees with the MCP example, and I cannot rebuild identically: the base image and the agent CLIs float. The docs admit most of that."

## 2. Scores

**Doc score: 7/10**

| Sub-score | Value | Reason |
|---|---:|---|
| Goal | 8 | Stage A done in about 40 of 50 minutes, and `check` passed on the first try. |
| Ease | 7 | Examples copy well. The update and pinning facts are spread over four or five pages. |
| Clarity | 6 | One false statement about `plan`, a tutorial with an incomplete build list, and several contradictions. |
| Time | 6 | Stage A fits. The full scenario needs about 64 minutes, over the budget. |

**Product confidence: 5/10.** The steps that limit it:

- VS Code Remote-SSH: stated as not verified.
- Codex sign-in: stated as not verified.
- A tool call by an agent through the MCP aggregator, and Codex on the aggregator: not verified.
- A public HTTPS dotfiles repository that holds a mise configuration: not verified (only a repository with no mise configuration).
- An update of la boiste from one release to the next: no replay.
- All of stage B: no replay.
- Pre-1.0, one Mac, each run done once.

## 3. Reading log, path, hidden information

`c` = careful (280 words/min), `s` = skim (800 words/min). Each page adds 0.5 min.

### Stage A

| # | Page | Words | Read | Min |
|---:|---|---:|---|---:|
| 1 | `README.md` | 1 474 | 500 c, 974 s | 3.5 |
| 2 | `examples/README.md` | 779 | s | 1.5 |
| 3 | `examples/daily-driver/` (README, cue) | 755 | c | 3.2 |
| 4 | `examples/mcp-servers/` (cue 372 c, README 1 023 s, Dockerfile) | 1 411 | c, s | 3.6 |
| 5 | `examples/fish-shell/` | 342 | s | 0.9 |
| 6 | `internal/config/schema.cue` | 2 435 | 1 000 c, 1 435 s | 5.9 |
| 7 | `docs/sandbox/reference.md` | 3 748 | 900 c, 2 848 s | 7.3 |
| 8 | `docs/boiste-library.md` | 2 528 | 600 c, 1 928 s | 5.0 |
| 9 | `docs/sandbox/how-to-work-on-a-project.md` | 1 757 | 300 c, 1 457 s | 3.4 |
| | Reading, stage A | | | **34.3** |
| | Actions: write the file (4), `check` / `plan` / mermaid (1.5), test of `dotfiles` + `tools` (0.5) | | | **6.0** |
| | **First concrete result** (file passes `check`) | | | **about 40** |

### Stage B and the questions

| # | Page | Words | Read | Min |
|---:|---|---:|---|---:|
| 10 | `docs/configuration.md` | 1 511 | 700 c, 811 s | 4.0 |
| 11 | `docs/sandbox/tutorial-import-dotfiles.md` | 920 | s | 1.7 |
| 12 | `docs/sandbox/how-to-connect-an-ade.md` | 1 159 | 350 c, 809 s | 2.8 |
| 13 | `docs/cli/how-to-change-an-environment.md` | 1 289 | 400 c, 889 s | 3.0 |
| 14 | `docs/cli/how-to-install.md` | 1 057 | 250 c, 807 s | 2.4 |
| 15 | `examples/full-reference/` | 1 171 | s | 1.9 |
| 16 | `docs/sandbox/secrets.md` | 2 824 | section "Sign-in of an agent CLI" | 2.1 |
| 17 | `docs/verification.md` | 6 317 | search only (over the patience, but it has a summary for each section) | 1.4 |
| | Other searches (4) | | | 1.2 |
| | Returns (3) | | | 3.5 |

| Total | Minutes |
|---|---:|
| Reading | 53.6 |
| Searches (outside page 17) | 1.2 |
| Returns | 3.5 |
| Actions | 6.0 |
| **Total** | **about 64, against 50** |
| Wait time | 0 measured. The docs announce "some minutes" for the first build and 67 s for an image with `claude` only. |

The budget ends during stage B, at about page 14. The scenario file is done before that. Pages before the first result: 9 (limit 12). Different pages in total: 17.

### Returns

1. `examples/daily-driver/README.md`: to check that `dotfiles` excludes `tools`. My scenario wants both.
2. `docs/sandbox/reference.md`, section Image: to list what is pinned. The facts are in several rows of a long table.
3. `docs/cli/how-to-change-an-environment.md`: to see if a Git identity change needs `rebuild` or `start`, because `configuration.md` says something else.

### Hidden or late information

- "It is not your usual dotfiles repository, for example one for stow or chezmoi" is clear in the daily-driver README. The schema comment for `dotfiles` does not say it, and Yann reads the schema.
- The volume path for Orca worktrees (`/home/agent/orca`) appears only in the ADE guide, after the file is written. The daily-driver example has no such volume.
- The order "stop, msb, CLI, then `check`, `plan` and `rebuild`" is in the install guide. The README links to it.

## 4. Assistant moments

None before the first result: `check` passed on the first try.

A possible moment is minute 50, on `docs/cli/how-to-install.md`, when the budget ends during the update question. Yann continues alone. If they asked, the request would be the one of the persona file:

```text
Set up a "daily-driver" Boistefile with "la boiste" (current folder): fish shell, tools through mise (node, ripgrep, gh, uv), my dotfiles from a public HTTPS repository, Claude Code and Codex, an MCP server `memory`, two volumes, a GitHub token as a secret, and SSH access for my editor. Validate it with `check` and `plan`.
```

Risks for an assistant:

- The request asks for `tools` and `dotfiles` together, which the schema refuses. The agent guide lists the error, but it does not say what to do: put `[tools]` in the dotfiles repository, which the assistant does not control. It can drop one of the two silently.
- "Two volumes" conflicts with "one volume for each harness".

## 5. Stage A: success

Files in `<WS>/work/yann/`: `Boistefile.cue`, `memory/Dockerfile` (copy of the example), `gh-token` (dummy value).

Choices:

- `shell: "fish"`, `dotfiles` pinned to `ref: "v1.0.0"`, Git identity.
- `node`, `ripgrep`, `gh` and `uv` go in `[tools]` of the dotfiles repository, not in the Boistefile.
- Claude Code and Codex, each with its own volume. The scenario says one volume for the state of the agents. The docs say to use one for each harness, so there are four volumes: `work`, `claude`, `codex`, `memory`.
- `GH_TOKEN` from a file, `sendTo: ["github.com", "api.github.com"]`.
- MCP server `memory`, stdio, `sessions: "shared"`.
- One closed build list for both images. 4 CPUs and 4G for the editor server.

`check`:

```text
Result: 8 passed, 1 skipped. yann is ready: la-boiste start
```

`plan`: `Plan: 6 to add, 0 to change, 0 to remove, 2 to build.` It shows the 9 outbound rules, the 12 build rules, the secret with its source and `send_to`, the mounts, the shell, the harnesses and the dotfiles URL with its ref. It does not show the tools that come from the dotfiles; the daily-driver README says so.

`plan --format mermaid`: exit 0, a readable graph. One oddity is in finding 14.

Test with `dotfiles` and `tools` together: `check` fails with `dotfiles and tools cannot be set together: the tools come from the mise configuration of the dotfiles`. The docs announce it, and the message says where the tools go.

Other checks, on copies of the examples in my work folder:

| Example | Result of `check` |
|---|---|
| `quickstart`, `fish-shell`, `agents` | Pass |
| `mcp-servers` | Passes with 3 warnings |
| `daily-driver` | Fails: `~/.ssh/lb_signing.pub` does not exist. Its README announces the key. |
| `full-reference`, `secrets` | Fail: files of the Host are missing |

The `Plan:` line of the README quick start matches the real output.

**What I guessed:**

1. That `[shell_alias]` of the dotfiles works in fish. The tutorial shows zsh output only.
2. That 4G is enough for VS Code. The docs say it is not verified.
3. That a tag is accepted for `dotfiles.ref` at build. The schema says so; `check` does not contact the repository.

## 6. Stage B: commands in order

No replay exists, so "what the replay showed" is "gap" for each step.

| # | Command | What the documentation said | Replay |
|---:|---|---|---|
| 1 | `la-boiste start`, then `y` | Validation, build of two images, a possible keychain prompt (click **Always Allow**), then the path of `ssh_config` | Gap |
| 2 | `la-boiste ssh`, then `claude auth login` | URL on the Host, paste the code. Verified by the maintainer. | Gap |
| 3 | `codex login --device-auth` | Turn on the device code in ChatGPT first. Not verified. | Gap |
| 4 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, and `[mcp_servers.boiste]` in `~/.codex/config.toml` | Manual, once for each CLI. The exact line is not verified. | Gap |
| 5 | `git config --global credential.https://github.com.helper '...'`, then `git clone` in `~/work` | Repeat after each rebuild or recreated sandbox | Gap |
| 6 | `ssh -F ~/.local/state/la-boiste/yann/ssh_config yann true` | Exit code 0 | Gap |
| 7 | VS Code: `remote.SSH.configFile`, `remote.SSH.localServerDownload: always`, connect to `yann` | Not verified | Gap |
| 8 | Orca: add a volume on `/home/agent/orca`, `la-boiste start`, then Settings > Hosts | Verified through its server and CLI. The interface steps come from the Orca settings. | Gap |
| 9 | Add a tool: edit `mise.toml`, push a new tag, change `ref`, then `la-boiste plan` and `la-boiste start` (with a branch: `la-boiste rebuild`) | Volumes are kept, the root file system is new | Gap |
| 10 | Update: `la-boiste stop yann`, `msb stop lb-builder`, install msb if the Compatibility table lists the version, install the CLI, `la-boiste check`, `la-boiste plan`, `la-boiste rebuild` | The order is explicit | Gap |

## 7. Replay gaps

| # | Command and situation | What I need to see |
|---:|---|---|
| R1 | `start` with a managed image (fish, two harnesses, dotfiles) and a Dockerfile MCP server | The prompts, the total duration, the keychain prompt |
| R2 | A closed build with a public HTTPS dotfiles repository that has `[tools]`, with and without `boiste.mise.tools` | Success, and the exact error without the list |
| R3 | VS Code Remote-SSH on a sandbox with fish as the login shell | Server install, memory, a terminal, one extension |
| R4 | Orca, interface steps, with a volume on `/home/agent/orca` | The fields of the interface, worktrees after a rebuild |
| R5 | `codex login --device-auth` | The full flow, and the sign-in after a rebuild |
| R6 | A tool call to `memory` from Claude Code and from Codex | The declaration and the call, also after a rebuild |
| R7 | A new dotfiles tag, then `start`; a new commit on a branch, then `rebuild` | The plan, the steps from the cache, the volumes kept |
| R8 | Update of the CLI from one release to the next, then `check`, `plan`, `rebuild` | What `plan` shows after an update, and the state of the Daemon |

## 8. Answers to the questions

### 1. Contradictions between the reference, the examples and the schema

| # | One side | Other side |
|---:|---|---|
| a | Dotfiles tutorial: `plan` "also shows the steps of the image build" | `plan` shows no build step |
| b | Dotfiles tutorial: starts from the getting-started file, whose build list has `base` and `npm`, and adds `[tools]` | Library: tools from a mise configuration in the `dotfiles` need `mise.tools` |
| c | `full-reference`: Grafana command with no `-address` | `mcp-servers` README: the server "must listen on all interfaces" |
| d | `full-reference`: secret `GRAFANA_TOKEN` | `mcp-servers`: `GRAFANA_SERVICE_ACCOUNT_TOKEN`, same image and tag |
| e | `full-reference`: "Every option" | The schema has `strict`, absent from the file |
| f | `full-reference`: a registry secret comes from `env` or `command` | The schema also accepts `file`, and the agent guide uses it for a registry |
| g | `configuration.md`: a change of the Git identity "needs `rebuild`" | How-to-change table: `start` rebuilds the image |
| h | How-to-change: "add the tool to `tools`" | Schema: an error when `dotfiles` is set |
| i | Schema comment: `_sandboxSendToError`, `_mcpSendToError` | The schema has only `_sendToError` |
| j | Verification, port forwarding row: "a real ADE" is not tested | The ADE guide and another row: Orca is verified |

No contradiction found between the schema and the field catalog of the agent guide for the fields that I used.

### 2. What is stable

| Item | Status, from the docs |
|---|---|
| Format of the Boistefile | Not stable: "The format of the file can change between two releases" |
| CLI | Pre-1.0, can change between versions |
| msb | 0.8.5 is the only tested version. Other 0.8.x are targeted, 0.9 is not known. `check` shows the version and does not compare it. |
| Notice of a break | Release notes, and commit types `+!`, `~!`, `-!`. No `CHANGELOG.md`. |
| At a CLI update | Read the notes, install, `check`, `plan`, `rebuild` |
| At an msb update | Only a version listed as tested. Stop all, msb, CLI, `check`, `plan`, `rebuild`. Never `msb update`. |

This is clear once found. What I did not find is how to go back to an earlier CLI after a bad update: a search for "downgrade", "rollback" and "previous version" gives nothing for the CLI. For msb, the return from 0.8.7 to 0.8.5 is recorded.

### 3. Can I rebuild identically? No.

| Item | Pinned? |
|---|---|
| mise | Yes, by the CLI, with SHA-256 |
| SSH host keys | Yes, in `Boistefile.lock` |
| Dotfiles | Yes, with a tag or a commit in `ref` (a tag can move) |
| Tools | Only with an exact version |
| Wolfi base (`latest`) and `apk` packages | No |
| Agent CLIs | No, and the managed image has no version field |
| Builder: `alpine:3.21`, and BuildKit from the mirrors | Tag only; no pin given for BuildKit |
| `memory` example: `node:24-alpine`, npm package | No, but I own the Dockerfile and can pin it |

The way to pin more is a Dockerfile image. It loses the managed Git identity, dotfiles and harness install. The docs say all this honestly, on two pages. `Boistefile.lock` sounds like a full lock file and is not one.

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | README. Honest about pre-1.0 and one Mac. I look for `examples/`. |
| 4 | The examples table has a `daily-driver`. That is my case. |
| 6 | "with `dotfiles`, they are a schema error". My tools must move to the dotfiles repository. My stow repository does not fit: I need a second one. Annoying, but told early. |
| 9 | `mcp-servers`: the `_build` trick is good, with the reason next to it. |
| 13 | The schema is excellent: comments, defaults, rules. |
| 19 | Sandbox reference. The Image table answers the pinning question, in dense cells. |
| 27 | Library: the exact lists for my build. |
| 32 | Token: which hosts in `sendTo`, with the reason for `gh`. |
| 35 | I write the file. |
| 40 | `check`: 8 passed. `plan` shows what I want. Reassured. |
| 44 | `configuration.md`: Git identity "needs `rebuild`". The how-to says `start`. I go back to check. |
| 46 | Dotfiles tutorial: "Notice the step that fetches your repository". There is no such step in my `plan`. I stop trusting this page. |
| 49 | VS Code: "Not verified", with the exact settings. Fair. |
| 50 | Budget over, during the update question. |
| 57 | The update order is good. No way back for the CLI. |
| 64 | `full-reference` against `mcp-servers`: two Grafana servers, two different configurations. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `docs/sandbox/tutorial-import-dotfiles.md:77`
   - What happened: "It also shows the steps of the image build. Notice the step that fetches your repository." I ran `plan` on a file built from this tutorial. It shows `dotfiles = "https://github.com/yann/my-dotfiles@main"` and no build step.
   - Expected: a description of the real output.
   - Fix: say that `plan` shows the URL and the `ref` in the `image` block, and remove the sentence on the steps.

2. `[severity: important]` `[type: doc]` `docs/sandbox/tutorial-import-dotfiles.md:9-10`
   - What happened: the tutorial starts from the environment of getting-started, whose build list is `list.Concat([boiste.mise.base, boiste.mise.npm])` (`docs/getting-started.md:69`). It then adds `jq` and `ripgrep` in `[tools]`, and never adds `boiste.mise.tools`. It says "The build can reach GitHub with no change." The library page says that a mise configuration in the `dotfiles` needs `mise.tools`. `check` passes with no warning, so step 3 probably fails at the build. I did not run the build.
   - Expected: the build list in step 2.
   - Fix: add `boiste.mise.tools` to `image.build.allowOutbound` in step 2, then confirm with replay R2.

3. `[severity: important]` `[type: doc]` `examples/full-reference/Boistefile.cue:201`
   - What happened: `command: "/app/mcp-grafana -t streamable-http"`. `examples/mcp-servers/Boistefile.cue:81` has the same image with `-address 0.0.0.0:8000`, and its README says that otherwise "the Daemon cannot reach it and the server gives no tool". The secret name differs too: `GRAFANA_TOKEN` (line 204) against `GRAFANA_SERVICE_ACCOUNT_TOKEN`.
   - Expected: one Grafana configuration.
   - Fix: copy the command and the secret name of `mcp-servers` into `full-reference`.

4. `[severity: important]` `[type: doc]` `docs/cli/how-to-change-an-environment.md:45`
   - What happened: "In `Boistefile.cue`, add the tool to `tools`." With `dotfiles`, as in the daily-driver example, this is a schema error. The section does not mention it.
   - Expected: the dotfiles case, which is the documented daily setup.
   - Fix: add one line: with `dotfiles`, add the tool to `[tools]` of the repository, then change `ref` and run `start`, or run `rebuild` for a branch.

5. `[severity: important]` `[type: doc]` `docs/configuration.md:27`
   - What happened: "The CLI writes them in the image at build, so a change needs `rebuild`." The table at `docs/cli/how-to-change-an-environment.md:74` lists "Git identity and signing key" among the changes that `start` applies. Only a new value behind the source of `git.sign` needs `rebuild`.
   - Expected: one rule.
   - Fix: write "a change in the file is applied by `start`; a new key in the same Host file needs `rebuild`".

6. `[severity: minor]` `[type: doc]` `docs/configuration.md:61`
   - What happened: "The user commits this file, so that builds stay reproducible". `Boistefile.lock` holds SSH host keys only, and line 79 and the sandbox reference say that builds are not reproducible.
   - Expected: no promise of reproducibility from this file.
   - Fix: write "so that each build trusts the same host keys", and say that it does not pin the image.

7. `[severity: minor]` `[type: maintainer-decision]` `docs/sandbox/reference.md`, table of [Image]
   - What happened: "Agent CLI versions | Not pinned." The base is `latest` too, and there is no option for a build with no cache. A user who versions everything cannot rebuild identically with a managed image.
   - Expected: a version field for a harness and a digest for the base, or a clear "not a goal".
   - Fix: decide, and group what is pinned and not pinned in one table that the README links to.

8. `[severity: minor]` `[type: doc]` `examples/full-reference/README.md:3`
   - What happened: "Every option of the draft schema, in one file." The field `strict` is in the schema and not in the file. The comment at `Boistefile.cue:9` also announces a section "SSH and Git" that does not exist as a section. "draft" makes the status of the schema unclear.
   - Expected: a complete list.
   - Fix: add a commented `strict` line, correct the list of sections, and remove "draft".

9. `[severity: minor]` `[type: doc]` `examples/full-reference/Boistefile.cue:164`
   - What happened: "A secret value comes from "env" (variable of the Host) or from "command"". The schema also accepts `file`.
   - Expected: the three sources.
   - Fix: add `file`.

10. `[severity: minor]` `[type: doc]` `internal/config/schema.cue:352`
    - What happened: `outbound rules (see "_sandboxSendToError" and "_mcpSendToError")`. These names do not exist. The field is `_sendToError`.
    - Expected: a name that a search finds.
    - Fix: write `see "_sendToError"`.

11. `[severity: minor]` `[type: doc]` `docs/sandbox/how-to-connect-an-ade.md:65`
    - What happened: "Declare a volume for the data of the Orca server and a volume for the worktrees." The path of the worktrees is given (`/home/agent/orca`). The path of the server data is not, and there is no CUE to copy.
    - Expected: both mounts, ready to paste.
    - Fix: give a CUE block with the two volumes and their paths.

12. `[severity: minor]` `[type: doc]` `docs/verification.md:121`
    - What happened: "Not tested: VS Code Remote-SSH and a real ADE." The ADE guide says "Orca is the only ADE that is verified", and line 172 gives the Orca results.
    - Expected: the scope of this row only.
    - Fix: write "Not tested with this command: an ADE".

13. `[severity: minor]` `[type: doc]` `docs/sandbox/reference.md:132`
    - What happened: "Use `la-boiste ssh -- zsh -lic '<command line>'`". With `shell: "fish"`, the base packages list only "the shell of the user", so zsh is probably absent. The troubleshooting page adds "Use the `shell` of the image in place of `zsh`"; the reference does not.
    - Expected: the same note.
    - Fix: copy this note into the reference.

14. `[severity: minor]` `[type: product]` `plan --format mermaid`
    - What happened: the node `github.com` lists `api.github.com`, `api.github.com:443`, `github.com` and `github.com:443`. The lines with no port come from `sendTo`. They look like rules open on more ports than the file declares.
    - Expected: the two declared rules.
    - Fix: do not add `sendTo` hosts to a node that already has a rule for them.

15. `[severity: minor]` `[type: doc]` `docs/cli/how-to-install.md`, [Update msb], and `README.md`, [Update]
    - What happened: there is no way back to an earlier CLI after a bad update.
    - Expected: one sentence, also if the answer is "not tested".
    - Fix: say how to install an earlier tag and what is known about the state directory and the volumes.

16. `[severity: minor]` `[type: doc]` `docs/cli/how-to-install.md:87`
    - What happened: `mise use -g github:axnic/la-boiste@latest`. A user of mise wants a pinned version, above all when the format can change between releases.
    - Expected: an example with a tag.
    - Fix: show `@<tag>` and explain `@latest`.

17. `[severity: minor]` `[type: doc]` `docs/sandbox/reference.md:170`
    - What happened: "Owned volume | Private to one sandbox." The schema has no way to declare one, and the page does not say who creates it.
    - Expected: a statement that the user cannot declare it, or its removal.
    - Fix: say where owned volumes come from.

18. `[severity: minor]` `[type: maintainer-decision]` `docs/sandbox/how-to-work-on-a-project.md:112` and `examples/mcp-servers/README.md`, [Connect the agent]
    - What happened: the credential helper must be typed again after each rebuild, and the MCP URL must be declared by hand in each CLI. These two parts of a daily driver are not in the file.
    - Expected: a declared way, or a verified dotfiles recipe for the helper.
    - Fix: verify a `credential` block in the dotfiles, and document it.

19. `[severity: important]` `[type: replay-gap]` `<WS>/replays/`
    - What happened: the folder is empty. No step of stage B has a replay.
    - Expected: at least R1, R2, R3 and R8 of section 7.
    - Fix: record these runs.

## 11. What works well

- `schema.cue`: each field has its reason, its default and its limits. Best page of the project for this profile.
- The error for `dotfiles` with `tools` says what to do.
- `check` and `plan`: precise and readable, with sources and destinations of the secret.
- Comments in the examples explain why, for example one `_build` list to keep the builder cache.
- The `boiste.mise` lists say which tools need which hosts, and what is verified.
- "Not verified" is written where the reader needs it, for example for VS Code and Codex.
- The update order for msb and the CLI is explicit, with the warning about `msb update`.
- The `Plan:` line of the quick start matches the real output.
