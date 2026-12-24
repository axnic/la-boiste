The report is saved at `/tmp/lb-dr-runner/out-202612231728-4/yann.md`. Full text:

# Report: Yann, run 202612231728, round 4

## 0. Context check

1. Did my context contain notes about la boiste before I read the clean copy? **No.** It held the general instructions of the user (agents, RTK, nono sandbox) and nothing about la boiste.
2. Did I read a file outside `<WS>`? **No.** I listed the report folder. `check` itself tested if Host files exist, for example `~/.ssh/lb_signing.pub`.

Limits of the simulation:

- I opened pages in batches, so I saw more text than Yann reads (for example the dotfiles tutorial, which he skips). The log counts only what Yann reads. The minutes are estimates.
- `<WS>/replays/` is **empty**. Stage B has no replay at all.

## 1. Verdict

"The daily-driver example is almost my file, and `check` passed on my first version. But I cannot rebuild it identically, no page gives me one list of what is not pinned, and the exact combination I want (a real mise dotfiles repository, VS Code, Codex) is not verified."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 8 | Stage A done at about minute 40 of 50. No error on the main file. |
| Ease | 7 | Good examples. Pins, updates and Git credentials are spread over 5 pages. |
| Clarity | 7 | Schema, library and examples agree on the fields. Some pages contradict each other on behavior and on test status. |
| Time | 6 | About 68 minutes with stage B and the comparison, against a budget of 50. |

**Product confidence: 5/10.** Steps that limit it:

- Not verified: a real public dotfiles repository with a mise configuration, VS Code Remote-SSH, the Orca desktop application, the Codex sign-in, more than 2 CPUs, dotfiles that replace the fish configuration, a tool call by an agent through the MCP aggregator.
- Agent CLIs, base image and packages cannot be pinned in the managed image.
- The Git credential helper must be typed again after each recreated sandbox.
- No replay of any step.

## 3. Reading log

| # | Page | Words | Words read | Mode | Min |
|---|---|---:|---:|---|---:|
| 1 | README.md | 1466 | 700 + 766 | careful + skim | 3.5 |
| 2 | examples/README.md | 779 | 779 | skim | 1.0 |
| 3 | examples/daily-driver (both files) | 755 | 755 | careful | 2.7 |
| 4 | examples/fish-shell (both files) | 342 | 342 | careful | 1.2 |
| 5 | examples/agents (both files) | 328 | 328 | skim | 0.4 |
| 6 | examples/mcp-servers (both files) | 1404 | 650 + 754 | careful + skim | 3.2 |
| 7 | internal/config/schema.cue | 2433 | 1500 + 933 | careful + skim | 6.6 |
| 8 | docs/boiste-library.md | 2528 | 900 + 1628 | careful + skim | 5.2 |
| 9 | docs/sandbox/how-to-work-on-a-project.md | 1757 | 500 | careful, then stopped | 2.0 |
| | **First result: `check` passes** | | | | |
| 10 | docs/sandbox/reference.md | 3788 | 900 + 1500 | careful + skim | 5.1 |
| 11 | docs/sandbox/how-to-connect-an-ade.md | 1271 | 800 | careful | 2.9 |
| 12 | docs/cli/how-to-change-an-environment.md | 1450 | 500 + 900 | careful + skim | 2.9 |
| 13 | docs/configuration.md | 1531 | 350 + 500 | careful + skim | 1.9 |
| 14 | docs/cli/how-to-install.md | 1068 | 330 | careful ("Update msb") | 1.2 |
| 15 | docs/verification.md | 6374 | 170 + 3 searches | search (over patience) | 1.5 |
| 16 | docs/sandbox/secrets.md | 2859 | 350 | careful ("Sign-in") | 1.3 |
| 17 | docs/cli/commands.md | 9657 | 350 + 2 searches | search (over patience) | 1.9 |
| 18 | examples/full-reference | 1188 | 1188 | skim | 1.4 |
| 19 | docs/sandbox/network-reference.md | 3671 | 700 + 1 search | skim | 1.2 |
| 20 | docs/agent-guide.md | 2743 | 600 | skim ("Catalog fields") | 0.8 |

| Total | Value |
|---|---:|
| Reading | 46.1 min |
| Searches (7) | 2.1 min |
| Page changes (19) | 9.5 min |
| Returns (2) | 1.3 min |
| Actions (write 6, `check` and `plan` 2, one variant 1) | 9.0 min |
| **Total against the budget** | **68 / 50 min** |
| Time to the first concrete result | about 38 min |
| Different pages before the first result | 9 (maximum 12) |
| Different pages in total | 20 |
| Wait time | Unknown, no replay |

The documentation gives some durations: 67 s for an image with `claude`, 14 s for a cached rebuild, about 34 s for a stop with Orca.

**Path:** 1 → 2 → 3 → 4 → 5 → 6 → 7 → 8 → **return to 3** (`boiste.mise.tools`, the list, has almost the same name as `mise.tools`, the field) → 9 → write, `check`, `plan` → 10 → 11 → 12 → 13 → 14 → **return to 1** (msb version rule: "Update msb" sends the reader back to Compatibility) → 15 → 16 → 17 → 18 → 19 → 20.

**Hidden critical information, or found too late:**

- The credential helper is lost after each recreated sandbox. This is one line under step 4 of how-to-work-on-a-project.md. The daily-driver example says "clone and push over HTTPS" and does not mention it.
- A real dotfiles repository with a mise configuration was never built. This is only in the "To verify" column of verification.md:70.
- `rebuild` can keep an old agent CLI from the cache. This is in a long table cell of the sandbox reference. The README links to it, which helps.

## 4. Assistant moments

None before the first result: Yann was not blocked. At about minute 50, on `how-to-install.md`, he is over budget and could delegate the rest. He would type:

```text
Set up a "daily-driver" Boistefile with "la boiste" (current folder): fish shell, tools through mise (node, ripgrep, gh, uv), my dotfiles from a public HTTPS repository, Claude Code and Codex, an MCP server `memory`, two volumes, a GitHub token as a secret, and SSH access for my editor. Validate it with `check` and `plan`.
```

Traps for an assistant in this request:

- "Tools through mise" and "my dotfiles" cannot both be in the Boistefile. The tools must go in the dotfiles repository, which the assistant does not control.
- "Two volumes" conflicts with the rule of one volume for each harness, plus one for the memory server.
- `gh` needs `api.github.com` in `sendTo`, and `git` needs `github.com`. The `secrets` example shows only the first.

## 5. Stage A: success

Files in `<WS>/work/yann/`: `Boistefile.cue`, `memory/Dockerfile` (copy of the example), `gh-token` (fake value).

Content: fish, dotfiles at a tag, Git identity, Claude Code and Codex, `memory` MCP server, `GH_TOKEN` for `github.com` and `api.github.com`, 4 CPUs and 4G, one closed build list for both images. There are 6 volumes, not 2: `work`, `claude`, `codex`, `orca`, `orcad`, `memory`.

| Command | Result |
|---|---|
| `check` | Exit 0. `Result: 8 passed, 1 skipped. yann-daily is ready: la-boiste start` |
| `plan` | Exit 0. `Plan: 8 to add, 0 to change, 0 to remove, 2 to build.` Shows the shell, the harnesses, `dotfiles = ".../dotfiles-mise@v1.0.0"`, the secret by source and `send_to`, the mounts, 9 outbound rules and 12 build rules. |
| `plan --format mermaid` | Exit 0. A complete diagram. |
| Variant with `dotfiles` and `tools` | Exit 1: `dotfiles and tools cannot be set together: the tools come from the mise configuration of the dotfiles`. The documentation warns about it in several places. The message is excellent. |
| Variant with `tools` and no `dotfiles` | Exit 0. `Image` lists `tools: gh, node, ripgrep, uv`. |

I also ran `check` on a copy of all 13 examples. No example has a schema error. The failures come from Host files that the user must create.

**What I guessed:**

- That GitHub tools in the `[tools]` of a dotfiles repository build with the same hosts as `tools`. The library says so; no test covers this exact path.
- That 4G is enough for Orca, two agents and VS Code.
- The exact tool versions in my variant.
- That my own dotfiles (fish, neovim, tmux) can be written as `[dotfiles]` entries of mise. The example says that a stow or chezmoi repository does not fit.

## 6. Stage B: commands in order

No replay exists, so the column "replay" is a gap for every line.

| # | Command | What the documentation says | Status in the documentation |
|---|---|---|---|
| 1 | `la-boiste start`, then `y` | Shows the plan, asks `Validate N change(s) and N build(s)? [y/N]`, builds, prints the `ssh_config` path. macOS can ask for the keychain password: **Always Allow**. | Start is verified. My combination is not. |
| 2 | `la-boiste ssh` | Opens fish as a login shell | fish example documented |
| 3 | `claude auth login` | Open the URL on the Host, paste the code | Verified |
| 4 | `codex login --device-auth` | Turn on device code first in ChatGPT | Not verified |
| 5 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, and the TOML block for Codex | Stays after a rebuild, because the state is on a volume | Exact line and Codex not verified |
| 6 | `git config --global credential.https://github.com.helper '...'` | Type again after each recreated sandbox | Clone and push verified with a broad token |
| 7 | `git clone https://github.com/<owner>/<project> ~/work/<project>` | Clone in the volume | Verified |
| 8 | `ssh -F ~/.local/state/la-boiste/yann-daily/ssh_config yann-daily true` | Exits with 0 | `ssh_config` path verified by experiment 09 |
| 9 | VS Code: `remote.SSH.configFile` and `remote.SSH.localServerDownload: always` | Settings from the VS Code FAQ | Not verified, stated clearly |
| 10 | Orca: Settings > Hosts > add an SSH machine | Host name, config file, user `agent` | Server and CLI verified. Desktop application not verified. |
| 11 | Add a tool: edit `[tools]`, push a tag, set `ref`, then `check`, `plan`, `start` | `start` rebuilds, volumes stay | Clear steps |
| 12 | Update: `la-boiste list`, `la-boiste stop yann-daily`, `msb stop lb-builder`, msb script with `--version 0.8.<n>`, new CLI, `check`, `plan`, `rebuild` | Only an msb version that Compatibility lists as tested | 0.8.5 to 0.8.7 and back verified once |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `start` | fish, public dotfiles with `[tools]` (node, ripgrep, gh, uv), Claude Code, Codex, `memory`, closed build | Build passes, duration, the prompts, the keychain window |
| `la-boiste ssh` | Same environment | fish starts, the four tools and the dotfiles are there |
| `codex login --device-auth` | Closed network with `boiste.codex.outbounds` | Sign-in works and survives `rebuild` |
| `claude mcp add ...` and a tool call | Claude Code, then Codex | `memory_*` tools listed and called, declaration kept after `rebuild` |
| VS Code Remote-SSH | `remote.SSH.configFile`, `localServerDownload: always`, login shell fish | Server installs, terminal opens, memory used, reconnection after `rebuild` |
| Orca desktop application | Added in the interface | Data path of the server, worktrees kept after `rebuild` |
| Change `ref`, then `start` | One tool added | `plan` output, duration, volumes kept |
| Update of the CLI, then `check`, `plan`, `rebuild` | From one release to the next | What `plan` shows, the new keychain prompt, the Daemon version |
| `msb remove --force lb-builder`, then `rebuild` | Old agent CLI in the cache | The agent CLIs are really newer |

## 8. Answers to the questions

### 8.1 Contradictions between the reference, the examples and the schema

Fields, types and defaults agree between the schema, the library reference, the catalog and the examples. `examples/boiste` is identical to `internal/config/boiste`. The contradictions are about behavior, output and status:

| # | One side | Other side |
|---|---|---|
| 1 | fish-shell README: "To get the tools of `mise`, call the shell" | Sandbox reference, `commands.md` and the daily-driver README: the mise shims are in the `PATH` of `sh -c` |
| 2 | `commands.md` shows `+ "example.org:80",` with no remark | The rule on the same page, and the real CLI: `# needs strict off` and `strict_hostnames = false` |
| 3 | Network reference: with strict on, a rule with a port other than 443 "does not work" | Same page: with strict on, msb checks the name on port 80 as it does with strict off |
| 4 | Full reference: "Every option of the draft schema" | The field `strict` is absent. The comment on secret values omits the source `file`. |
| 5 | Verification, line 51: the server of an ADE is "Not verified", to do: "Start Orca with two agents and measure the memory" | Line 172: "With 4G, 604 MB with two agents", verified |
| 6 | Verification, line 74: the `from: "<image>"` form is "Not verified" | The `smoke` example uses this form and the examples README says that `mise run test:e2e` uses it |
| 7 | README: "Each MicroVM run used one Mac with msb 0.8.5" | Verification: the update test also used 0.8.7 |
| 8 | Examples README: "No output means that the shape of the file is correct", under a block that starts with `la-boiste check` | `check` always prints a checklist |

### 8.2 What is stable and what is not

- **Nothing is promised as stable.** La boiste is 0.x. The file format and the CLI can change between two releases.
- **File format.** The CLI embeds a strict schema and refuses unknown fields. The Boistefile has no format version. Read the release notes, then run `check`.
- **msb.** Only 0.8.5 is tested. Other 0.8.x versions are targeted, 0.9 is unknown. `check` shows the msb version and does not compare it.
- **At an update.** Stop, msb, CLI, `check`, `plan`, `rebuild`. This order is clear and in one place. Do not use `msb update`.

### 8.3 Can he rebuild identically?

**No.** The documentation says so honestly, but in pieces.

| Item | Pinned? | How to pin it |
|---|---|---|
| mise | Yes, SHA-256 in the CLI | Keep the same CLI |
| Tools | Only with an exact version | In `tools` or in the dotfiles |
| Dotfiles | Only with a tag or a commit in `ref` | A commit is safer than a tag |
| SSH host keys | Yes, `Boistefile.lock` | Commit the file |
| Wolfi base image | **No**, `latest` | Dockerfile image |
| System packages | **No** | Dockerfile image |
| Agent CLIs | **No**, and the cache can keep an old one | Dockerfile image |
| Node.js of the harness | Major version only (`nodejs-24`) | `node` in the tools |
| Builder image | Tag `alpine:3.21`, no digest | None |
| `memory` server of the example | **No**: `node:24-alpine`, and npm package with no version | Edit the Dockerfile |

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | README. "Pre-1.0, tested on one Mac": honest. I skip the tutorial. |
| 4 | Examples table. `daily-driver` and `fish-shell`: exactly what I want. |
| 8 | "It is not your usual dotfiles repository". Annoying, but said at the top. My tools must move to the dotfiles. |
| 14 | `mcp-servers`: I take the `memory` block and the shared `_build` list. |
| 21 | The schema is very readable. The comments explain each rule. |
| 28 | Library. I confuse `mise.tools` (hosts) with `mise.tools` (field); the page warns me. |
| 31 | Token: `github.com` for `git`, `api.github.com` for `gh`. Clear. |
| 38 | `check` passes the first time. Very reassuring. |
| 40 | `plan` shows everything except the tools of the dotfiles. The example told me. |
| 46 | "Not pinned" three times in one table. I start my own list. |
| 50 | VS Code: "Not verified", but with precise settings. Budget used. |
| 55 | Update of msb: one clear procedure. |
| 60 | `verification.md` is too long. I only search in it. I find that nobody built real mise dotfiles. |
| 68 | End of the comparison. Eight contradictions, none on a field. |

## 10. Findings

1. `[important]` `[doc]` `docs/verification.md:70`, `examples/daily-driver/README.md`
   - What happened: the row says "manual closed build with `https://github.com/octocat/Hello-World` (no mise configuration in it)". The daily-driver README and the dotfiles tutorial describe the tools and aliases of the repository with no warning.
   - Expected: the example says that the remote repository with a mise configuration is not verified.
   - Fix: add one "Not verified" sentence to the Dotfiles section of the example and to the tutorial.

2. `[important]` `[doc]` `docs/configuration.md:61`, `:71`, `:79`
   - What happened: line 61 says "The user commits this file, so that builds stay reproducible". Line 71 says "The CLI does not pin the base image, the system packages and the `latest` version of an agent CLI". The lock holds host keys only.
   - Expected: one table of what is pinned, what is not, and how to pin it.
   - Fix: replace "so that builds stay reproducible" with "so that the host keys stay the same", and add the table in the Image section of the sandbox reference.

3. `[important]` `[maintainer-decision]` `docs/sandbox/reference.md`, rows "Agent CLI versions" and "Build cache"
   - What happened: "The schema has no version field for a harness", and "La boiste has no option to build with no cache".
   - Expected: a way to pin an agent CLI, or to force a new one, in a tool that describes a sandbox as code.
   - Fix: decide on a version for each harness and a no-cache option for `rebuild`, or state that they are out of scope.

4. `[important]` `[product]` `docs/sandbox/how-to-work-on-a-project.md:112`
   - What happened: "run this command again after each `start` that rebuilds or recreates the sandbox".
   - Expected: the credential helper is declared once, in the file.
   - Fix: let `mise.git` write the helper in `/etc/gitconfig`, or verify and document the version in the dotfiles.

5. `[important]` `[doc]` `examples/fish-shell/README.md:29`
   - What happened: "To get the tools of `mise`, call the shell: `fish -ic 'jq --version'`". `docs/cli/commands.md:541` says that the `PATH` of `sh -c` "has the mise shims".
   - Expected: the same statement on each page.
   - Fix: say that the mise tools work in `sh -c`, and that only the aliases and `SSH_AUTH_SOCK` need the login shell.

6. `[important]` `[doc]` `docs/sandbox/how-to-connect-an-ade.md:58`
   - What happened: "Set `remote.SSH.configFile` to `<state directory>/ssh_config`". From my own knowledge of VS Code, this setting replaces the default file, so my other SSH hosts disappear from the list. I did not test it.
   - Expected: a warning, and a way to keep the other hosts or a second environment.
   - Fix: check this effect, then add one sentence and a workspace or profile setting.

7. `[minor]` `[doc]` `docs/cli/commands.md:208`
   - What happened: the example shows `+ "example.org:80",` with no remark. The real `plan` prints `"example.org:80",   # needs strict off` and `strict_hostnames = false`.
   - Expected: an example that follows the format of the page.
   - Fix: add the remark and the line to the example, or use a rule on port 443.

8. `[minor]` `[doc]` `docs/sandbox/network-reference.md:92`, `:113`
   - What happened: "A rule with a TCP port other than 443, or with `/udp`, does not work". Line 113 reports the same name check on port 80 with strict on and off. The CLI turns strict off for a rule on port 80.
   - Expected: a clear answer for HTTP on port 80.
   - Fix: add a row "HTTP, port 80" to the protocol table.

9. `[minor]` `[doc]` `docs/verification.md:51`, `:172`
   - What happened: "Heavy uses: the server of an ADE, an agent CLI in a build." is "Not verified", and line 172 gives "604 MB with two agents".
   - Fix: limit line 51 to the case that is still open.

10. `[minor]` `[doc]` `docs/verification.md:50`, `examples/daily-driver/Boistefile.cue:50`
    - What happened: the example sets `resources: {cpus: 4, memory: "8G"}`. The status of this exact value is "Not verified", and the example does not say so.
    - Fix: test this value, or say it in the example.

11. `[minor]` `[doc]` `docs/verification.md:74`, `examples/smoke/Boistefile.cue:8`
    - What happened: "The `from: "<image>"` form." is "Not verified", but `smoke` uses `image: from: "alpine:3.21"` for `mise run test:e2e`.
    - Fix: mark the form as verified by the end-to-end test, or say what is still open.

12. `[minor]` `[doc]` `examples/full-reference/Boistefile.cue:3`, `:164`, `docs/configuration.md:3`
    - What happened: "Every option of the draft schema", but the field `strict` is absent. Line 164 gives `env` and `command` as the sources of a secret, and omits `file`. The word "draft" makes me doubt the schema.
    - Fix: add a commented `strict` line and the `file` source, and remove "draft".

13. `[minor]` `[doc]` `docs/README.md:64`, `docs/agent-guide.md` (Catalog fields)
    - What happened: the index gives "Fields of a Boistefile: Catalog fields" as the reference. This table has no row for `toolset.registries` (it is only in the section Infer) or for `toolset.mcp.allowOutbound`.
    - Fix: add the two rows, and link the schema on the same line of the index.

14. `[minor]` `[doc]` `examples/README.md:44`
    - What happened: "No output means that the shape of the file is correct" follows a block with `la-boiste check` and `cue vet`. `check` always prints a checklist, and it does check that files exist.
    - Fix: write "No output of `cue vet` means...".

15. `[minor]` `[doc]` `README.md:198`
    - What happened: "Each MicroVM run used one Mac with msb 0.8.5." The update test also used 0.8.7.
    - Fix: add "except the msb update test".

16. `[minor]` `[doc]` `examples/mcp-servers/memory/Dockerfile:2`
    - What happened: `@modelcontextprotocol/server-memory` has no version, and no page says that this server is not pinned.
    - Fix: pin the package, or add a comment.

17. `[minor]` `[doc]` `examples/agents/README.md:20`
    - What happened: "Stop with `la-boiste stop`, run `la-boiste rebuild`, then start again". `commands.md` says that `rebuild` stops and starts by itself.
    - Fix: write only "Run `la-boiste rebuild`".

18. `[minor]` `[product]` `plan --format mermaid`
    - What happened: with a secret, the GitHub node lists `api.github.com`, `api.github.com:443`, `github.com` and `github.com:443`. It looks as if two rules have no port.
    - Fix: do not add the `sendTo` hosts to the list of rules in the node.

19. `[important]` `[replay-gap]` Stage B
    - What happened: `<WS>/replays/` is empty. The rows of section 7 have no run to compare with.
    - Fix: record first `start` with real mise dotfiles and fish, then VS Code, then an update of the CLI.

## 11. What works well

- The examples are real configuration files. I built mine from three of them, and `check` passed on the first version.
- The comments of `schema.cue` are the best reference of the project.
- The error for `dotfiles` with `tools` names the cause and the solution. The rule is announced before the error.
- `plan` is precise: sources of secrets, `send_to`, mounts, effective network, build network.
- `Boistefile.cue` of `mcp-servers` explains why one shared build list matters.
- "Not verified" is written clearly, with the source and the date, for VS Code and Codex.
- "Update msb" gives one order for msb and the CLI, and says not to use `msb update`.
- The library page gives each host list, with a complete example for each helper.
