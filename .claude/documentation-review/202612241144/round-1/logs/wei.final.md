The report is written to `$TMPDIR/tmp.YOpCt2aXY8/wei.md`. One departure from the brief isn't in it: I read Go code for two points, findings 1 and 9, and the brief allows one. Full text:

# Report: Wei, SRE who uses la boiste every day (run 202612241144, round 1)

## 0. Context check

1. Notes about la boiste in the context before reading the clean copy: **No.** The context held general user instructions, a list of tools and skills, and the paths of this review. None describes the project.
2. File read outside `<WS>`: **No.** Only the report file was written outside it.

Two reservations on the method:

- `<WS>/replays/` is **empty**. No step of stage B could be compared with a real run. Every stage B step is a replay gap.
- I opened more text than Wei reads (whole sections of `commands.md`, `reference.md`, `boiste-library.md`). Findings that come from this extra reading are marked "extra reading". They do not count in the time.

## 1. Verdict

"The troubleshooting page works like a runbook: I paste the message, I get the cause and the fix. But nobody wrote the way back: no rollback of a change, no return to the previous CLI, and the fix for a Daemon that does not stop is one that the Daemon can ignore."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 6 | Stage A is done in about 20 min, with a first `check` that passes. Both stages together take about 44 min for a budget of 40, so the brief caps this score at 6. |
| Ease | 8 | Exact messages are found with one Ctrl-F. Snapshot, rollback and disk facts are spread over several pages. |
| Clarity | 7 | Entries are precise and honest about what is not known. The `kill` action is doubtful, and the crash page contradicts two other pages. |
| Time | 7 | Incidents 1, 2 and 6 are fast. Incidents 3, 4, 5, 7 and 8 need 2 or 3 pages each. |

**Product confidence: 6/10.** What limits it:

- No replay exists for any step.
- The action for a Daemon that does not stop is "from the code, not known".
- No snapshot. The copy and the restore of a volume are manual.
- The keychain prompt after a new binary is "not known".
- msb 0.8.x other than 0.8.5 is "Targeted, not known".
- A build with `lang.go` and `golangci-lint` was not run by me, and I found no replay of it.

## 3. Reading log, path and hidden information

Minutes are estimates: 240 words/min careful, 700 words/min skim, 0.5 min for a page change, 0.3 min for a search. Words read are approximate.

| # | Page (words) | Words read | Mode | Min |
|---|---|---|---|---|
| 1 | `README.md` (1496) | 1496 | skim | 2.1 |
| 2 | `docs/cli/how-to-change-an-environment.md` (1568) | 700 + 868 | careful + skim | 4.6 |
| 3 | `docs/README.md` (827) | 420 | skim | 1.1 |
| 4 | `docs/boiste-library.md` (6137) | 450 + 700 | 2 searches, careful + skim | 4.0 |
| 5 | `docs/sandbox/reference.md` (5306) | 250 | search | 1.8 |
| 6 | `docs/cli/commands.md` (9997), `ssh` | 120 | search | 1.3 |
| - | Write the file (4), `check` and `plan` (1.5) | - | action | 5.5 |
| | **Stage A** | | | **20.4** |
| 7 | `docs/cli/troubleshooting.md` (4510), incident 1 | 130 | search | 1.4 |
| 8 | Same page, incident 2 | 100 | search | 0.7 |
| 9 | Same page, incident 3, then `docs/sandbox/how-to-work-on-a-project.md` (1798) | 720 | search, careful | 3.8 |
| 10 | Change guide, then `commands.md` (validation), incident 4 | 450 | return | 3.3 |
| 11 | Change guide, then `commands.md` (files, Deferred), incident 5 | 400 | return, plus 1 min to design a rollback | 4.0 |
| 12 | Troubleshooting, then `docs/sandbox/how-to-recover-after-a-crash.md` (638), incident 6 | 750 | search, skim | 2.2 |
| 13 | Troubleshooting, `commands.md` (`volume`, `image`), `docs/cli/host-integration.md` (2018), incident 7 | 800 | search, careful, skim | 4.3 |
| 14 | README, `docs/cli/how-to-install.md` (1064), change guide, incident 8 | 600 | return, careful | 4.1 |
| | **Stage B** | | | **23.8** |

**Totals**

| Item | Value |
|---|---|
| Total against the budget | about 44 min / 40: **over by about 4 min**, during incident 8 |
| Of which: actions | about 6.5 min |
| Of which: searches | about 3.5 min |
| Of which: returns | about 5 min |
| Of which: first readings and page changes | about 29 min |
| Wait time | Not measurable: no replay. The docs say "some minutes" for the first build. |
| Time to the first concrete result | about 20 min |
| Different pages before the first result | 6 (limit: 10) |
| Different pages in total | 11 |
| Returns | 6 |

**Path:** README → change guide → docs index → library → sandbox reference → commands → troubleshooting → project guide → *change guide* → *commands* → *change guide* → *commands* → *troubleshooting* → crash guide → *troubleshooting / commands* → host integration → *README* → install guide → *change guide*.

Reasons for the returns:

- Change guide, incident 4: the steps for a file from another person are there.
- `commands.md`, incident 4: only that page says what one `y` covers.
- Change guide, then `commands.md`, incident 5: the guide says "copy the data", and the commands are on the other page.
- `commands.md`, incident 7: only that page defines `in use`, `undeclared` and `orphan`.
- README, incident 8: the update starts there and sends the reader to two pages.
- Change guide, incident 8: the end of the CLI update is there.

**Hidden critical information, or information found too late**

- One `y` validates all changes of the plan. The guide for a file from another person does not say it (finding 5).
- The HTTPS token of incident 3 is a `secrets` entry, so it brings the keychain prompt of incident 1. The token procedure does not say it (finding 3).
- `~/.gitconfig` is lost at each recreation, so the credential helper must be set again. `how-to-work-on-a-project.md:117` says it. The section "After a rebuild" of the change guide does not name this case.

## 4. Assistant moments

None before the budget ends. At about minute 40, in incident 8 and with no rollback found for incident 5, Wei would hand the rest to an assistant. He types the request of his persona file as it is:

```text
My la boiste sandbox (repository in the current folder) has problems: `la-boiste status` shows registry, ssh-agent and mcp with "no answer", and macOS asks for my keychain password at each start. Also, add Go and golangci-lint, a volume of 10 GB for the Go module cache, and a way to open port 8080 of the sandbox in the browser of my Mac, to my Boistefile (it is examples/quickstart/Boistefile.cue). Before I apply the change, tell me how to take a snapshot so that I can go back, and how to apply the change with no data loss.
```

What can mislead an assistant:

- It can invent a snapshot with `msb`. `commands.md:719` says that it is not known if a snapshot holds the volumes.
- It can add `proxy.golang.org` by hand, although `lang.go.#use` opens it.
- It must guess the mount path of the Go cache.

## 5. Stage A: success

File: `<WS>/work/wei/Boistefile.cue`. Changes from the quick start file:

- `lang.go.#use`, and `#mise: tools: "golangci-lint": "latest"`.
- Volume `gomod: {kind: "disk", size: "10G"}`, mounted on `/home/agent/go`.
- Port 8080 needs no configuration: `la-boiste ssh quickstart -L 8080:localhost:8080`.

**`check`:** exit 0 at the first try. `Result: 8 passed, 1 skipped. quickstart is ready: la-boiste start`. It counts 3 volumes, 3 mounted, and 7 network rules.

**`plan`:** exit 0.

- `allow_outbound` holds `proxy.golang.org:443` and `sum.golang.org:443`, added by `lang.go`, with the Claude and GitHub hosts.
- `build_allow_outbound` holds `dl.google.com:443`.
- The three mounts are shown, and `gomod` has `size = "10G"`.
- It ends with `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.` `plan` found no last start, so everything is "add". On Wei's Mac only the differences would show.
- `plan` does not show the tools. Go and `golangci-lint` are visible only as a new image hash.

**What I guessed**

1. The path of the Go cache (`/home/agent/go`). No page gives it (finding 4).
2. The mise name `golangci-lint`. The reference says that `check` does not check the names, so an error would show only at the build.
3. That the build hosts are enough for `golangci-lint`. The library page says this for tools from GitHub releases, but does not name this one.
4. `disk` instead of `dir`. `reference.md:202` says "Use `dir` for files and datasets". I took `disk` because the need gives a size. A `dir` volume has no size limit, and the size of a `disk` volume cannot change later without removing its data.

## 6. Stage B: commands in their order

No replay exists, so the column "Replay" is always "gap". The status comes from a search in `docs/verification.md`.

| Step | Command | What the documentation says | Status in `verification.md` |
|---|---|---|---|
| Copy a volume out | `ssh -F ~/.local/state/la-boiste/quickstart/ssh_config quickstart 'tar -c -C ~/work .' \| tar -x -C <empty folder>` | The environment must run; the same free space is needed | Not searched for this form; `commands.md` says "Verified: manual run on 2026-12-23" for these flows |
| Keep the old file | `cp Boistefile.cue Boistefile.cue.bak` | Given only for a file from another person | - |
| Apply stage A | `la-boiste check`, `la-boiste plan`, `la-boiste start`, then `y` | Rebuilds the image, creates a new sandbox, keeps the declared volumes | No row found for this exact case |
| Check | `la-boiste status` | "shows no stale item" | - |
| Open port 8080 | `la-boiste ssh quickstart -L 8080:localhost:8080` | Works while the session is open | Verified for `-L` (line 132) |
| Incident 1 | Click **Always Allow** | Once for each version | Prompt after a new binary: "Not known" (line 163) |
| Incident 2 | `la-boiste logs`, `la-boiste stop`, `la-boiste start` | Direct entry | No row found |
| Incident 3 | Add the `GH_TOKEN` secret, `start`, credential helper, `git remote set-url origin https://github.com/<owner>/<project>.git` | Direct entry, then a procedure | Fine-grained token: not known, says the guide |
| Incident 4 | `cp`, replace the file, `check`, `plan`, `start` | Direct section | - |
| Incident 6 | `la-boiste logs`, `la-boiste status`, `kill <pid>`, `la-boiste stop` | "from the code, not known" | No row found |
| Incident 7 | `la-boiste volume ls`, `la-boiste image prune`, `msb remove --force lb-builder`, `du -sh ~/.microsandbox` | Direct entry | Builder removal: `reference.md` says "Verified" |
| Incident 8 | See section 8 | Order given | msb 0.8.5 to 0.8.7 and back: verified once (line 192) |

## 7. Replay gaps

1. `start` on an existing quick start environment after stage A: the diff, the question, the duration, and the clones still there.
2. The build with `lang.go` and `golangci-lint`: success on the closed build network, and duration.
3. `go mod download` with a volume on `/home/agent/go`: owner of the folder, and cache still there after `rebuild`.
4. `la-boiste ssh quickstart -L 8080:localhost:8080` with a Go server.
5. The keychain dialog at `start` with a secret: **Allow**, **Always Allow**, then a new binary.
6. `status` with `no answer`, then `stop` and `start`.
7. `stop` that fails after 3 minutes, then `kill <pid>`, then `stop` again.
8. Copy a volume out, then restore it into a new volume.
9. `git push` over SSH refused, then the change to HTTPS with a token.
10. `start` with a file from another person that adds one domain.
11. `volume ls`, `volume prune`, `image prune`, and the space they give back.
12. Update of the CLI with an environment that runs, then the return to the previous version.

## 8. Answers to the questions of the persona file

### 1. Each incident

| # | Solved | Min | Pages | Fix | Cause explained |
|---|---|---|---|---|---|
| 1. Keychain | Yes | 1.4 | Troubleshooting | Click **Always Allow**, not **Allow**, once for each version | Yes. It also says that this happens only with `secrets`; the quick start file has none. |
| 2. `no answer` | Yes | 0.7 | Troubleshooting | `logs`, `stop`, `start` | Yes: stuck Daemon, or Daemon of an older version |
| 3. `git push` | Yes | 3.8 | Troubleshooting, project guide | HTTPS with a token, change the remote | Yes: only port 443 is open |
| 4. File of a friend | Partial | 3.3 | Change guide, commands | Back up, replace, keep `name`, `volumes` and `mounts`, `plan`, `start` | Yes for the diff. To approve only one change, he must edit the file. |
| 5. Snapshot, then change | Partial | 4.0 | Change guide, commands | No snapshot. Copy the volumes with `tar`, then `start`. | The limit is clear. The way back is not described. |
| 6. Daemon does not stop | Partial | 2.2 | Troubleshooting, crash guide | `kill <pid>`, then `stop` | Partly. The action is marked not known, and the code makes it doubtful. |
| 7. Disk | Yes | 4.3 | Troubleshooting, commands, host integration | `image prune`, builder removal, `volume prune` after `volume ls` | Yes |
| 8. Update | Yes | 4.1 | README, install guide, change guide | Install a new msb only if the Compatibility table of the new release lists it as tested. Then: `stop`, msb, CLI, `check`, `plan`, `rebuild`. | Yes |

### 2. Operations expected and not found

| Operation | Did the documentation say it before he needed it? |
|---|---|
| Snapshot | Yes. The change guide says it at step 4, before the step that applies the change. |
| Restore a volume from a copy | No. Only the copy out is described for a volume. |
| Undo a change | No. |
| Go back to the previous CLI | No. |
| Approve only some changes of a plan | Late: only in `commands.md`, under "With no terminal". |
| Force the stop of a Daemon that ignores the first signal | No. |

### 3. The incident that makes him stop

**Incident 6.** A tool that does not stop, with an untested fix that can have no effect, is what he does not accept at 23:00. Incident 5 comes second: he can live with no snapshot, but he wants a written way back.

## 9. Journal

| Min | Event |
|---|---|
| 0 | Skims the README. "Update" and "What stays open" are easy to find. |
| 2 | Change guide. The table "Which command applies the change" is what he wants. He learns that there is no snapshot. |
| 7 | Looks for Go. The docs index leads him to the library page. |
| 9 | `lang.go` opens the two Go hosts by itself. Good surprise. |
| 12 | Looks for the path of the module cache. Nothing. He uses his own knowledge of Go. |
| 14 | Finds `-L` in `commands.md`. No configuration is needed. |
| 20 | `check` passes at the first try, `plan` is clear. |
| 22 | Incidents 1 and 2: solved with Ctrl-F. He trusts the page. |
| 26 | Incident 3: solved, but the fix is a longer procedure with a token. |
| 30 | Incident 4: "approve only that" is not possible in the terminal. |
| 34 | Incident 5: copies with `tar`. He writes his own rollback. |
| 36 | Incident 6: "from the code, not known". He does not like it. |
| 40 | Incident 7 is solved. The budget ends. |
| 44 | Incident 8 is solved, over budget. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` **The fix for a Daemon that does not stop can have no effect.**
   - Where: `docs/cli/troubleshooting.md`, section "`stop` fails: the Daemon does not stop" (line 259 and after).
   - Quote: "Action (from the code, not known): get the pid of the Daemon from `la-boiste status`, run `kill <pid>`, then run `la-boiste stop` again."
   - What happened: I checked this one claim in the code. `internal/runtime/daemon/daemon.go` sends SIGTERM, SIGINT and SIGUSR1 to the same Go channel, which holds one signal. `la-boiste stop` already sent SIGUSR1. A Daemon that is blocked and does not read this channel does not read the SIGTERM of `kill` either. I read the code; I did not run it.
   - Expected: an action for a Daemon that ignores the first signal, and its risk.
   - Fix: add the next step, `kill -9 <pid>` if the process is still there after some seconds, then `la-boiste stop`, and record a run of it.

2. `[severity: important]` `[type: doc]` `[goal: 2]` **No way back after a change.**
   - Where: `docs/cli/how-to-change-an-environment.md:35`; `docs/cli/commands.md:570`.
   - Quotes: "Optional. Copy the data of your volumes that you cannot get back. La boiste has no snapshot command." and "To copy the data of a volume out, give its mount path, for example `~/data`."
   - What happened: the limit is clear and in time. But no page that I opened tells how to undo a change: put the old file back, run `start`, and what happens to a volume that the old file does not declare. The restore of a volume is not described either, only the copy of a folder in.
   - Expected: a short section "Go back to the previous configuration".
   - Fix: add this section to the change guide, with the backup of the file as step 0, the return with `start`, the restore command, and the state `undeclared` of the new volume.

3. `[severity: important]` `[type: doc]` `[goal: 2]` **The fix of incident 3 causes incident 1, with no warning.**
   - Where: `docs/sandbox/how-to-work-on-a-project.md:101-109`.
   - Quote: "`start` creates a new sandbox for a new secret. The volumes stay."
   - What happened: this procedure adds a `secrets` entry. msb then writes a keychain item, and macOS can ask for the password. The page does not contain the word "keychain". The README does warn, at step 4 of the quick start.
   - Expected: the warning at the step that runs `start`.
   - Fix: add "macOS can ask for your keychain password: click **Always Allow**", with the link to the troubleshooting entry.

4. `[severity: minor]` `[type: doc]` `[goal: 2]` **No path for the module cache of Go.**
   - Where: `docs/boiste-library.md:394` and `:466`.
   - Quote: "| `go` | `proxy.golang.org`, `sum.golang.org` | `dl.google.com` |"
   - What happened: the page gives the hosts of Go, but not the folder to put in a volume. A search for `go/pkg`, `GOMODCACHE` and "module cache" in the user docs finds nothing. I guessed `/home/agent/go`.
   - Expected: one example of a cache volume, with the kind to choose.
   - Fix: add a cache example for one language, with its mount path, to the section "Languages" or to the change guide.

5. `[severity: minor]` `[type: doc]` `[goal: 2]` **The guide for a file from another person does not say that one `y` accepts everything.**
   - Where: `docs/cli/how-to-change-an-environment.md`, section "Apply a Boistefile from another person" (line 53 and after); the fact is in `docs/cli/commands.md:395`.
   - Quotes: "Read each change" and "To refuse a change, edit the file."
   - What happened: Wei wants to approve one domain only. The rule is in another page, under "With no terminal", which he would skip.
   - Expected: the rule in the guide, and a text diff of the two files.
   - Fix: add "One `y` accepts all the changes; to refuse one, remove it from the file", and `diff Boistefile.cue.bak Boistefile.cue`.

6. `[severity: minor]` `[type: doc]` `[goal: 2]` **No return to the previous CLI.**
   - Where: `README.md:183` and `docs/cli/how-to-change-an-environment.md`, section "Apply a change after an update of the CLI" (line 111 and after).
   - Quote: "Install the new release as in [Install](#install)".
   - What happened: the README command always takes the latest release. The return is described for msb (0.8.7 to 0.8.5), not for the CLI. The project says that the configuration can change between versions, so a return is a normal need.
   - Expected: how to install a given version, and if the state of a newer CLI is readable by an older one.
   - Fix: add "To go back, set `TAG` to the previous version, then `stop` and `rebuild`", or say that a return is not known.

7. `[severity: minor]` `[type: doc]` `[goal: 2]` **The crash guide contradicts two other pages** (extra reading).
   - Where: `docs/sandbox/how-to-recover-after-a-crash.md:34` and `:44`; `docs/cli/commands.md:649`; `docs/cli/how-to-change-an-environment.md`, table "Which command applies the change".
   - Quotes: "Remove the volumes that no environment declares." against "The frozen copy of the last `start` of an existing environment declares the volume." Also "`start` does not attach the new volume" against "a volume or a mount [...] Creates a new sandbox."
   - What happened: the guide removes the declaration from the file, then runs `volume prune` with no `start` between them. By the definition of `in use`, the volume is still in use, so `prune` keeps it. The reason given for `rebuild` also disagrees with the table of the change guide.
   - Expected: one procedure that agrees with the reference.
   - Fix: replace steps 2 to 5 with `la-boiste stop`, `la-boiste volume rm <env>_<volume>`, `la-boiste start`, as in "Volume lifetime".

8. `[severity: minor]` `[type: doc]` `[goal: 3]` **The disk entry does not say if a `disk` volume gives space back.**
   - Where: `docs/cli/troubleshooting.md:125-133`.
   - Quote: "The builder MicroVM has a sparse disk of 16 GiB that grows and does not shrink."
   - What happened: the fact is given for the builder only. A `disk` volume is a sparse file too. Wei does not know if `go clean -modcache` frees space on his Mac. For the other data of msb, the entry gives a total (`du -sh ~/.microsandbox`) and no action.
   - Expected: the same fact for `disk` volumes, or "not known".
   - Fix: add one sentence for `disk` volumes, and say what can be removed from the rest of `~/.microsandbox`.

9. `[severity: minor]` `[type: doc]` `[goal: 4]` **The `plan` reference does not list one text of the `hash` line.**
   - Where: `docs/cli/commands.md:197`; output of `plan` in my folder.
   - Quotes: "Not built yet: `+ hash = "<new>"   # to build`" against the output `+ hash       = "b3222f5a6a69"   # to build: its inputs changed since the last build`.
   - What happened: the longer text is for a first start when an image of the same environment name was built before (`internal/plan/plan.go:140`). The Host of this review probably has such a record for `quickstart`; I did not check it. The behavior is thus probably correct, but the reference does not announce the text.
   - Expected: the two texts in the reference.
   - Fix: add the longer text and its meaning to the `hash` item.

10. `[severity: minor]` `[type: replay-gap]` `[goal: 2]` **No replay for the eight incidents.**
    - Where: `<WS>/replays/` (empty). Section 7 has the list.
    - Fix: record gaps 1, 7 and 8 first: they decide if Wei trusts the tool.

## 11. Out of scope

| Limit | What I wanted | Where it is stated | Minute | In time? | Finding |
|---|---|---|---|---|---|
| No snapshot | Snapshot of the sandbox and of the volumes | `docs/cli/how-to-change-an-environment.md:35`: "La boiste has no snapshot command." | 4 | In time | None for the limit. Finding 2 is about the way back. |
| No partial approval | Approve one change of the plan | `docs/cli/commands.md:395`: "To refuse a change, edit the file." | 30 | Late | 5 |
| Return to an older CLI | A way back after an update | Not stated in the pages that I opened | 44 | Late | 6 |
| Space of a `disk` volume | Free space by deleting files in it | Not stated in the disk entry | 38 | Late | 8 |
| Other msb 0.8.x | Install the new msb at once | `README.md`, Compatibility: "Targeted, not known", and `docs/cli/how-to-install.md:110`: "Install an msb version only when the Compatibility table of your release of la boiste lists it as tested." | 1 | In time | None |

Opinion on the scope: no snapshot is acceptable for a pet project, if the manual way back is written.

## 12. What works well

- The troubleshooting headings and symptoms hold the exact messages: `no answer`, `the daemon does not stop`, `Connection closed`, `dev.microsandbox.managed-secret`. One Ctrl-F finds each of them.
- Each entry gives the cause and the action, and says when a fact is not known.
- The table "Which command applies the change" answers "what will `start` do?" in one look.
- `lang.go.#use` adds the tool, the build host and the two Go hosts. The file passed `check` at the first try.
- `plan` lists each host, volume and mount, in a form that an SRE knows from Terraform.
- The update of msb has one clear rule, one order, and a tested return to 0.8.5.
- "La boiste has no snapshot command" comes before the step that applies the change, not after.
- The disk entry separates what holds data from what can be made again.
- The instruction "keep your `name`, your `volumes` and your `mounts`" prevents a real loss of data.
