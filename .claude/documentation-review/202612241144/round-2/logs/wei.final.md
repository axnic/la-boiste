The report is written to the path you gave and its quoted lines are checked. Here is all of it, as the brief asks. **`<WS>/replays/` is empty, so nothing in stage B could be compared with a real run.**

# Report: Wei, round 2, run 202612241144

## 0. Context check

1. Before I read the clean copy, did my context contain notes about la boiste? **No.** It held general instructions of the user of this machine, with nothing about la boiste.
2. Did I read a file outside `<WS>`? **No.**

Facts for the orchestrator:

- **`<WS>/replays/` is empty** (0 files). All of stage B has no replay. I could compare no output with the documentation.
- `<WS>/work/wei/` was not empty: it holds folders `t1` to `t6`, dated before my first command. I did not open them. My first command copied the quick start file to `work/wei/Boistefile.cue`, so if an earlier run left a file with that name, I overwrote it.
- I saw the names of the folders `assist/` and `grade/`. I did not open them.
- I read more than the persona does in some places (see section 3). The minutes include it.

## 1. Verdict

"The troubleshooting page works like a runbook: I paste the message, I get the cause and the fix. But my way back is weak. There is no snapshot (they say so), nobody has recorded a restore, and the rollback section does not tell me that the old image is deleted and that `latest` tools can come back as other versions."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 6 | Stage A passed `check` at the first run, at about minute 25. All of the work took about 50 minutes against 40, so the budget rule caps this score at 6. |
| Ease | 8 | The five messages with a troubleshooting entry are found with one search each. The Go product and the backup command are harder to find. |
| Clarity | 8 | Honest and precise, with statuses. The rollback section is incomplete, and "add the tool to `tools`" does not say where. |
| Time | 6 | Long reference pages, and about 16 page changes. |

**Product confidence: 5/10.** Steps that limit it:

- No replay exists for any step of stage B.
- The restore of a volume: "Not known: no run of this restore was recorded."
- The `kill` and `kill -9` fix of incident 6: "from the code, not known".
- The keychain prompt after a new binary: not known.
- A build with `lang.go` and `golangci-lint`, and a volume on the Go module cache: I found no recorded run.

## 3. Reading log

Minutes are estimates from the persona parameters. Words are rounded.

| # | Page | Words of page | Words read | Mode | Min |
|---|---|---|---|---|---|
| 1 | README.md | 1 491 | 1 000 | skim; Update careful | 1.5 |
| 2 | docs/README.md | 827 | 827 | skim | 1.2 |
| 3 | docs/cli/how-to-change-an-environment.md | 1 753 | 1 753 | careful 1 000, skim the rest | 5.3 |
| 4 | docs/sandbox/reference.md (`tools`, volumes, ownership) | 5 422 | 550 | search, careful | 2.3 |
| 5 | docs/boiste-library.md (Languages, registries) | 6 151 | 1 400 | careful 720, skim the rest | 4.2 |
| 6 | docs/getting-started.md (step 9) | 2 306 | 97 | search, careful | 0.4 |
| | **First result: the file passes `check`** | | | | |
| 7 | docs/cli/troubleshooting.md | 4 574 | 1 600 | skim the list, careful on 6 entries | 4.8 |
| 8 | docs/sandbox/secrets.md (keychain) | 3 186 | 170 | careful | 0.7 |
| 9 | docs/sandbox/how-to-work-on-a-project.md (token) | 1 872 | 600 | skim, part careful | 1.2 |
| 10 | docs/cli/commands.md (validation, copy, volume, image, start, deferred) | 10 000 | 3 300 | careful on copy, skim the rest | 5.7 |
| 11 | docs/cli/how-to-install.md (Update msb) | 1 064 | 246 | careful | 1.0 |
| 12 | docs/cli/host-integration.md (Files of msb) | 2 018 | 205 | careful | 0.9 |

I also opened `docs/daemon/how-to-operate.md`, `docs/sandbox/how-to-sign-commits.md` (one section) and `docs/verification.md`. This was for the statuses of the brief. Wei does not open them, so they are not in the minutes.

| Total | Min |
|---|---|
| Reading | about 29 |
| Searches (14 x 0.3) | about 4 |
| Page changes (16 x 0.5) | about 8 |
| Returns (3) | about 2.5 |
| Actions (edit, `check`, `plan`, read the plan) | about 6 |
| **Total against the budget** | **about 50 / 40: over** |
| Wait time | 0 measured (no replay) |

- Without the sections that Wei could skip (docs index, registries, `start` details, Files of msb, keychain reference), the total is about 43 minutes: still a little over.
- Time to the first concrete result: about 25 minutes, 6 different pages (limit 10).
- Different pages: 12. Returns: 3.

**Path:** README > docs/README > how-to-change-an-environment > sandbox/reference > boiste-library > getting-started > *check, plan* > troubleshooting > secrets > how-to-work-on-a-project > commands > **return** how-to-change (steps 4 and "Go back": the backup command is on another page) > **return** commands (does a partial approval exist?) > how-to-install > **return** troubleshooting (disk) > host-integration.

**Hidden critical information**

- `start` deletes the old image after a rebuild. This is at the end of a paragraph after an example, in `docs/cli/commands.md:306`. "Go back to the previous configuration" does not say it.
- `lang.go` gives Go and the two hosts in one line. From the how-to "Add a tool to the image", nothing points to it.

**Found too late:** none that broke a step.

## 4. Assistant moments

- **Minute 40, `docs/cli/how-to-change-an-environment.md`, section "Go back".** Budget used, and the restore is "not known". Wei asks an assistant with the exact text of the persona file:

```text
My la boiste sandbox (repository in the current folder) has problems: `la-boiste status` shows registry, ssh-agent and mcp with "no answer", and macOS asks for my keychain password at each start. Also, add Go and golangci-lint, a volume of 10 GB for the Go module cache, and a way to open port 8080 of the sandbox in the browser of my Mac, to my Boistefile (it is examples/quickstart/Boistefile.cue). Before I apply the change, tell me how to take a snapshot so that I can go back, and how to apply the change with no data loss.
```

Risks for an assistant: it can write `tools:` at the wrong level, put `size` on a `dir` volume, or propose `msb` snapshots although the documentation does not know if they hold the volumes.

## 5. Stage A: success

**File:** `work/wei/Boistefile.cue`. The way back is `Boistefile.cue.bak`. Changes:

```cue
import "la-boiste.dev/boiste/mise/lang"          // added to the import block
volumes: gomod: {kind: "disk", size: "10G"}      // Go module cache
sandbox: ... & lang.go.#use & {
	#mise: tools: "golangci-lint": "latest"
	mounts: "/home/agent/go/pkg/mod": volumes.gomod
}
```

**`check`:** exit 0. "Result: 8 passed, 1 skipped. quickstart is ready: la-boiste start". 3 volumes declared, 3 mounted, 7 network rules.

**`plan`:** exit 0. "Plan: 4 to add, 0 to change, 0 to remove, 1 to build." It shows:

- the volume `gomod` (`disk`, `10G`), mounted on `/home/agent/go/pkg/mod`;
- `proxy.golang.org:443` and `sum.golang.org:443` in `allow_outbound`;
- `dl.google.com:443` in `build_allow_outbound`.

Two limits of this check:

- `plan` has no earlier `start` here, so it shows everything as new. I could not see the real difference against the 21-day environment.
- `plan` shows the image as a hash. It does not name Go or `golangci-lint`.

**Port 8080:** no change of the file. `la-boiste ssh quickstart -L 8080:localhost:8080`, then `http://localhost:8080`. The documentation gives the form, and says that it is verified.

**What I guessed**

1. The place of `tools`: `#mise: tools:` inside `sandbox`. The how-to says only "add the tool to `tools`".
2. The mise name `golangci-lint`, and that it comes from GitHub releases, so that it needs no more build hosts. `check` does not check names (the documentation says so).
3. The path `/home/agent/go/pkg/mod`. This is my knowledge of Go, not a fact of the documentation.
4. `disk` and not `dir`. The reference says "Use `dir` for files and datasets, and `disk` for engine storage". But only `disk` has a size, and I want a cap of 10 GB.
5. The owner of the parent folders `/home/agent/go` and `/home/agent/go/pkg`. Go also writes in `go/pkg/sumdb`. If these folders belong to `root`, `go mod download` can fail. The documentation gives the owner of the mount only.

**Extra test:** with `{kind: "dir", size: "10G"}`, `check` exits 1 with `conflicting values "disk" and "dir"` and `field not allowed`. The documentation does not mention this message.

## 6. Stage B: commands in order

No replay exists, so "replay" is "gap" for each row.

| # | Incident | Commands that Wei types | What the documentation said |
|---|---|---|---|
| 1 | Keychain | None in the terminal: click **Always Allow** once for each version | Exact entry. msb writes an item only for a file with `secrets`. The quick start file has none, so the symptom must not occur with it. |
| 2 | "no answer" | `la-boiste logs`, `la-boiste stop`, `la-boiste start`, `la-boiste status` | Exact entry: the Daemon is stuck, or of an older version. |
| 3 | `git push` over SSH | Add `secrets: GH_TOKEN` and `#mise: git`, then `la-boiste start`. In the sandbox: `git config --global credential...helper`, `git remote set-url origin https://github.com/<owner>/<project>.git`, `git push` | Exact entry: port 443 only. SSH needs `github.com:22`, turns strict mode off and needs a registered key. |
| 4 | File of a friend | `cp Boistefile.cue Boistefile.cue.bak`, put the new file, keep `name`, `volumes` and `mounts`, `la-boiste check`, `la-boiste plan`, `la-boiste start`, `y` | A section with this exact title. |
| 5 | Backup, then change | `cp Boistefile.cue Boistefile.cue.bak`; for `~/work` and `~/.claude`: `ssh -F ~/.local/state/la-boiste/quickstart/ssh_config quickstart 'tar -c -C ~/work .' \| tar -x -C <empty folder>`; `la-boiste check`, `plan`, `start`, `status` | No snapshot command. Copy with `tar`. Declared volumes stay. |
| 6 | `stop` fails | `la-boiste logs`, `la-boiste status` (pid), `kill <pid>`, `la-boiste stop`; if no effect, `kill -9 <pid>`, `la-boiste stop`, `la-boiste status` | Exact entry, marked "from the code, not known", with the risk of `kill -9`. |
| 7 | Disk full | `du -sh ~/.microsandbox`, `la-boiste volume ls`, `la-boiste image ls`, `la-boiste image prune`, `msb remove --force lb-builder`; `la-boiste volume prune` only after he reads the list | An entry that says which items hold data and which can be made again. |
| 8 | Update | Read the Compatibility table. msb is not listed as tested: do not install it. CLI only: install the release, then `la-boiste check`, `plan`, `rebuild`. If the table lists the new msb: `la-boiste list`, `stop`, msb, `msb --version`, CLI, `check`, `plan`, `rebuild` | "When a new CLI and a new msb are both out, this order applies: stop, msb, CLI, then `check`, `plan` and `rebuild`." |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | Stage A applied to a running quickstart | The difference, the question, the duration, `work` and `claude` kept |
| `go mod download` and `go build`, in the sandbox | Volume on `/home/agent/go/pkg/mod` | No permission error, also in `go/pkg/sumdb`. The cache is still there after `la-boiste rebuild`. |
| `la-boiste ssh quickstart -L 8080:localhost:8080` | A Go server on 8080 | The page on the Host |
| `tar` out, then `tar` in | Volumes `work` and `claude`, with the change then the return | The two commands, the owners of the files, the state after the restore |
| `cp Boistefile.cue.bak Boistefile.cue`, then `la-boiste start` | After stage A | Rebuild or not, duration, versions of the tools |
| `la-boiste stop` | A Daemon that does not stop | The message after 3 minutes, then the effect of `kill` and `kill -9` |
| `la-boiste status`, `stop`, `start` | Services with "no answer" | The output before and after |
| `la-boiste start` | New binary, a file with `secrets` | The keychain dialog, then no dialog at the next `start` |
| `la-boiste volume ls`, `image ls`, `image prune`, `volume prune` | A Host with 21 days of use | The lists and the space that comes back |
| Update of the CLI, then `la-boiste rebuild` | Environment that runs with the older Daemon | That `rebuild` can stop the older Daemon |

## 8. Answers to the questions

**1. Incidents.** Minutes include searches and page changes.

| # | Solved | Min | Pages | Fix | Cause explained |
|---|---|---|---|---|---|
| 1 | Yes | 2 | 2 | **Always Allow**; not expected with a file with no `secrets` | Yes, one part "not known" |
| 2 | Yes | 1.5 | 1 | `logs`, `stop`, `start` | Yes |
| 3 | Yes | 3.5 | 2 | HTTPS with a token, change the remote | Yes |
| 4 | Partial | 5 | 2 | `check`, `plan`, then `y` for the full list. To refuse one change, edit the file. | Yes |
| 5 | Partial | 5 | 2, with 2 returns | Copy with `tar`, then `start`. No snapshot; the restore is not known. | Yes |
| 6 | Yes, not proven | 1.5 | 1 | `kill`, then `kill -9`, then `stop` | Yes |
| 7 | Yes | 4 | 3 | `image prune`, remove the builder, look at `volume ls` | Yes |
| 8 | Yes for the update, no for the return to the old CLI | 3 | 3 | See section 6 | Yes |

**2. Operations that I expected and did not find**

| Operation | Did the documentation say it before I needed it? |
|---|---|
| Snapshot | Yes: step 4 of the how-to, before `start` |
| Undo of a change | Yes: "La boiste has no undo command." |
| Approval of one change among several in the terminal | Partly: only in the commands reference |
| Return to an older version of the CLI | No: not stated |
| Tested restore of a volume | Yes: "Not known: no run of this restore was recorded." |

**3. Which incident makes him stop?** Incident 5, if a restore fails with real work in the volume. The others cost minutes. This one can cost data, and it is the one that nobody has run. Today he does not stop: he pushes his clones to GitHub before each change.

## 9. Journal

| Min | What happens |
|---|---|
| 0 | README. "Update" is a clear section. Good. |
| 3 | Docs index: "How to change an environment" is what I want. |
| 5 | The page has "Go back to the previous configuration". An operator wrote this. I trust it more. |
| 9 | "add the tool to `tools`". My file has no `tools`. Where? |
| 12 | The reference row is dense. It sends me to the library page. |
| 15 | `lang.go` gives Go and my two hosts. Why did the how-to not tell me? |
| 18 | Volume: `dir` or `disk`? I want 10 GB, so `disk`. I guess the path. |
| 21 | Port 8080: one `-L` option, no change of the file. |
| 25 | `check` passes at the first try. `plan` shows my domains. |
| 26 | Troubleshooting: Ctrl-F on each message. A hit each time. Reassuring. |
| 33 | File of the friend: a section for it. One `y` for all the changes. |
| 37 | Backup: the command is under "no forge", a title that I would not search. |
| 40 | Budget used. The restore has never been recorded. I would ask the assistant here. |
| 45 | Disk: it says what is data and what is not. Good. |
| 50 | Update: clear rule and clear order. How do I go back to the old CLI? Nothing. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/cli/how-to-change-an-environment.md:52`
   - What happened: "To go back, put the old file back". The section does not say that the image is built again. `docs/cli/commands.md:306` says: "At the end, `start` removes from msb the old images that the rebuild replaced." With `"latest"` tools and agent CLIs that are not pinned, the rebuilt image can hold other versions than before.
   - Expected: the cost and the limit of the return, before the change.
   - Fix: add to the section that going back after an image change builds the image again, needs the network, and can give newer versions of the tools that are not pinned.

2. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/cli/how-to-change-an-environment.md:120`
   - What happened: "Apply a change after an update of the CLI" gives the way forward only. A search for "downgrade", "previous version" and "previous release" in the README and `docs/` gives nothing. The return is described for msb only.
   - Expected: how to return to the older CLI, or the sentence that it is not known.
   - Fix: add one line: how to install an older release, and if an older CLI can use the state directory of a newer one ("not known" is enough).

3. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/cli/how-to-change-an-environment.md:58`
   - What happened: "In `Boistefile.cue`, add the tool to `tools`." The quick start file has no `tools`, and the step has no example. It does not mention the language products, so I found `lang.go` only on the library page.
   - Expected: a block to copy.
   - Fix: show `#mise: tools: "golangci-lint": "latest"` inside `sandbox`, and add "for a language, use its product, for example `lang.go.#use`" with the link.

4. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/reference.md:210`
   - What happened: "Use `dir` for files and datasets, and `disk` for engine storage." It does not cover a package cache with a maximum size. `size` on a `dir` volume fails in `check` with `conflicting values "disk" and "dir"`.
   - Expected: the choice for a cache, and that `size` is for `disk` only.
   - Fix: add "`size` is for `disk` only; for a cache with a maximum size, for example the Go modules in `/home/agent/go/pkg/mod`, use `disk`".

5. `[severity: minor]` `[type: replay-gap]` `[goal: 2]` `docs/sandbox/reference.md:246`
   - What happened: "`agent`. The runtime runs a `chown` that is not recursive." This gives the owner of the mount, not of the parent folders that the mount creates. Go writes in `go/pkg/sumdb`, next to the mount.
   - Expected: to know if the user `agent` can write in the parent folders.
   - Fix: run `go mod download` with this volume, and write the owner of the parent folders in the table.

6. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/cli/how-to-change-an-environment.md:67`
   - What happened: "Read each change (see [How to describe the access of an environment](../sandbox/how-to-describe-the-access-of-an-environment.md)). Then run `la-boiste start`." I want to approve only the new domain. The answer is on another page, `docs/cli/commands.md:395`: "To refuse a change, edit the file."
   - Expected: this fact in the step.
   - Fix: add "One `y` approves all the changes of the list. To refuse one, remove it from the file and run `plan` again."

7. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/cli/how-to-change-an-environment.md:35`
   - What happened: "Copy the data of your volumes that you cannot get back." The command is on another page, under "Files and code in and out with no forge". A search for "backup" or "back up" finds no page about it.
   - Expected: the `tar` command in the step, with a word that I search.
   - Fix: put the command in step 4, and use the word "backup" in it.

8. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/cli/how-to-change-an-environment.md:53`
   - What happened: "If you copied a volume, start the environment, then copy the data back with `tar`". `tar -x` writes over the files of the copy, but does not remove the files that came after it. So the volume does not return to its exact state.
   - Expected: this limit, in the step.
   - Fix: add "files created after the copy stay; for the exact state, empty the folder first".

9. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/cli/troubleshooting.md:213`
   - What happened: "Action: run `la-boiste logs`, then `la-boiste stop` and `la-boiste start`." It does not say that this ends the agent sessions. The fact is in `docs/sandbox/reference.md`: "Running processes do not survive a stop."
   - Expected: the effect of the fix, before I run it.
   - Fix: add "`stop` ends the agents that run; the files stay".

10. `[severity: minor]` `[type: product]` `[goal: 2]` `check`, on `gomod: {kind: "dir", size: "10G"}`
    - What happened: two errors, `conflicting values "disk" and "dir"` and `field not allowed`. Neither says that `size` is the problem.
    - Expected: "`size` is only for `kind: "disk"`".
    - Fix: give this case its own message.

11. `[severity: important]` `[type: replay-gap]` `[goal: 3]` `docs/cli/how-to-change-an-environment.md:53`
    - What happened: "Not known: no run of this restore was recorded." It is the only way back for data.
    - Expected: one recorded run.
    - Fix: record a copy out, a change, a return and a copy in.

12. `[severity: minor]` `[type: replay-gap]` `[goal: 2]` `docs/cli/troubleshooting.md:263`
    - What happened: "Action (from the code, not known): get the pid of the Daemon from `la-boiste status`, run `kill <pid>`".
    - Expected: one run of the fix.
    - Fix: block a Daemon in a test, then record the two `kill` commands and the next `stop`.

## 11. Out of scope

| What I wanted | Sentence that states the limit | Minute | When | Finding |
|---|---|---|---|---|
| A snapshot of the sandbox and its volumes | `docs/cli/how-to-change-an-environment.md`: "La boiste has no snapshot command." | 6 | In time | None |
| An undo command | Same page: "La boiste has no undo command. To keep the way back, copy the file before you edit it." | 6 | In time | None |
| `git push` over SSH with the quick start file | `examples/quickstart/Boistefile.cue`: "GitHub on HTTPS only (clone and push over HTTPS)." | Known from the file | In time | None |
| The approval of one change among several | `docs/cli/commands.md`: "`start` applies nothing until each ID is given." | 35 | In time (before `start`) | 6 (place of the fact) |
| A new msb 0.8.x at once | README: "Targeted, not known". `docs/cli/how-to-install.md`: "Install an msb version only when the Compatibility table of your release of la boiste lists it as tested." | 3 and 48 | In time | None |
| One command that cleans the Host | `docs/cli/host-integration.md`: "The product defines no purge command yet." | 46 | In time | None |
| Return to an older CLI | Not stated | 50 | Late | 2 |

Opinion: the scope is right for a tool of one person. I can live with no snapshot, if the copy and the restore are tested once.

## 12. What works well

- The titles of the troubleshooting page hold the real messages. Ctrl-F works for the keychain, `no answer`, `Connection closed` and `the daemon does not stop`.
- Each entry has symptom, cause, action. The fix is short, and the risk of `kill -9` is stated.
- The keychain entry says when the symptom cannot occur (no `secrets`).
- "Go back to the previous configuration" and "Apply a Boistefile from another person" exist as sections.
- The disk entry separates "they hold your data" from "can be made again".
- The update order is one sentence, and the msb rule is clear.
- `lang.go.#use` gives Go and its two hosts in one line, and the file passed `check` at the first run.
- "Not known" and "from the code" are written next to the step, not hidden on another page.
