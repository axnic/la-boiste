The report is written. As the brief asks, here is all of it. `<WS>/replays/` is empty, so nothing in stage B was compared with a real run.

# Report: Wei, run 202612241144, round 3

## 0. Context check

1. Notes about la boiste in my context before reading the clean copy: **no**. (Only generic user instructions that do not mention la boiste.)
2. Files read outside `<WS>`: **no**. I listed the names in the report folder (`assist/`, `logs/`), and opened nothing there.

Two facts about this run that affect the data:

- **`<WS>/replays/` is empty.** No stage B step could be compared with a real run. Every stage B step is a gap, and "solved" below means "the documentation gives a fix", not "the fix works".
- To find line numbers and check contradictions, I read more text than Wei does. The reading log counts only what Wei reads. Facts from the other parts are marked "hidden".

## 1. Verdict

"The troubleshooting page is a real runbook: I paste the message, I get the cause and the fix. But the guide for adding a tool gives me a Go build that lacks its download host, and `plan` does not show me which tools a friend's file adds to my image."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 8 | Stage A passes `check` at about minute 20. All 8 incidents have an entry or a stated limit; two are partial. |
| Ease | 7 | Error messages are found at the first search. The Go product and the `disk` syntax are not where the change guide sends me. |
| Clarity | 7 | Limits are honest, but "not known" is used in sentences where it has no clear meaning, and two pages disagree on what `start` does with a volume. |
| Time | 6 | About 40.1 minutes for a budget of 40. Nine returns. |

The estimate passes the budget by a few seconds, at the end of incident 8. Stage A was finished long before, so I did not apply the cap of 6 to "Goal".

**Product confidence: 6/10.** Steps that limit it:

- No replay exists for any step.
- `GH_TOKEN` in a `la-boiste ssh` session: "Not known". It decides if `git push` works.
- Restore of a volume copy: "no run of this restore was recorded".
- `kill <pid>` when `stop` hangs: from the code only.
- Owner of `/home/agent/go` when the module cache is mounted below it: "Not known".
- The keychain prompt after a new binary: "not known".

## 3. Reading log

Minutes are estimates from the persona parameters. They include 0.5 for each change of page and 0.3 for each search.

| # | Page | Words of the page | Words read | Mode | Min | Cumul. |
|---|---|---|---|---|---|---|
| 1 | `README.md` | 1500 | ~600 | skim | 1.4 | 1.4 |
| 2 | `docs/cli/how-to-change-an-environment.md` | 1874 | ~900 careful, ~970 skim | careful + skim | 5.6 | 7.0 |
| 3 | `docs/boiste-library.md`, Languages (search `golang`) | 6150 | ~1500 skim, ~300 careful | search + skim | 3.9 | 10.9 |
| 4 | `examples/full-reference/Boistefile.cue` (search `disk`) | not counted | the `volumes` block | search | 1.3 | 12.2 |
| 5 | `docs/cli/commands.md`, `ssh` (search `browser`) | 10000 | ~120 | search | 1.3 | 13.5 |
| 6 | `docs/sandbox/reference.md`, Volume kinds and lifetime | 5465 | ~250 | careful | 1.5 | 15.0 |
| – | Action: edit the file, `check`, `plan`, read the plan | | | action | 4.7 | 19.7 |
| 7 | `docs/cli/troubleshooting.md` (incident 1) | 4574 | ~190 | search | 1.6 | 21.3 |
| 8 | Same page (incident 2) | | ~80 | search | 0.6 | 21.9 |
| 9 | Same page, then `docs/sandbox/how-to-work-on-a-project.md`, then return to `reference.md` (incident 3) | 2064 | ~770 | search + careful | 4.5 | 26.4 |
| 10 | Returns to `how-to-change…` and `commands.md` (incident 4) | | ~500 | return | 3.1 | 29.5 |
| 11 | Returns to `how-to-change…` and `commands.md` (incident 5) | | ~420 | return | 2.7 | 32.2 |
| 12 | Return to `troubleshooting.md` (incident 6) | | ~170 | return, search | 1.5 | 33.7 |
| 13 | Same page, then return to `commands.md` (incident 7) | | ~660 | search + skim | 2.2 | 35.9 |
| 14 | Return to `README.md`, then `docs/cli/how-to-install.md`, then return to `how-to-change…` (incident 8) | 1064 | ~600 | return + careful | 4.2 | 40.1 |

**Totals**

| Item | Value |
|---|---|
| Reading, with page changes | about 28.5 min |
| Searches | 8, 2.4 min |
| Returns | 9, 4.5 min (page change only; the rereading is in "Reading") |
| Actions | 4.7 min |
| **Total** | **about 40.1 / 40 min** |
| Wait time | Not measured: no replay. The docs announce "some minutes" for a build, 180 s for `start`, 3 minutes for a stuck `stop`. |
| First concrete result (`check` passes) | about minute 19 |
| Different pages | 9 in total, 6 before the first result (limit 10) |

**Path and reasons of the returns:** README → change guide → library → example → commands → reference → [check, plan] → troubleshooting → work on a project → reference (*return*: does `GH_TOKEN` reach my session?) → change guide (*return*: a file from another person) → commands (*return*: what exactly do I approve?) → change guide (*return*: backup step) → commands (*return*: `tar` commands and the value of `<state directory>`) → troubleshooting (*return*: next incident) → commands (*return*: what does `prune` delete?) → README (*return*: Update) → install guide → change guide (*return*: after a CLI update).

**Hidden critical information**

- `docs/cli/commands.md:196`: "the plan does not show its harness, tools or shell". It is the middle of a long bullet in the `plan` reference. The change guide needs it (finding 2).
- `docs/sandbox/reference.md:247`: the owner of the parent folder of my Go cache mount is not known (finding 6).
- `docs/sandbox/how-to-remove-a-sandbox.md:96-97`: `msb image prune` and `msb df`. The disk entry does not name them (finding 7).

**Found too late:** none that cost rework.

## 4. Assistant moments

None needed. Wei stays under 3 minutes on every block. The closest moment is minute 26, on `reference.md`, "A missing placeholder has no known workaround": he would test it himself before asking.

What would trip an assistant that receives his request:

- It can follow "Add a tool to the image" and write `tools: {go: "latest"}`. `check` passes, and the build list has no Go download host (finding 1).
- It must learn that no snapshot exists. This is stated in the change guide, the glossary and the command reference, so it should be found.
- With no terminal, `start` exits with code 3 and needs the IDs. This is well documented.

## 5. Stage A

**Success.** File: `<WS>/work/wei/Boistefile.cue`. Added to the quick start file:

```cue
import "la-boiste.dev/boiste/mise/lang"

volumes: gomod: {kind: "disk", size: "10G"}

sandbox: … & lang.go.#use & {
	#mise: tools: "golangci-lint": "latest"
	mounts: "/home/agent/go/pkg/mod": volumes.gomod
}
```

Port 8080 needs no field: `la-boiste ssh quickstart -L 8080:localhost:8080`.

- `check`: exit 0, "8 passed, 1 skipped. quickstart is ready: la-boiste start". 3 volumes, 7 network rules.
- `plan`: exit 0, "4 to add, 0 to change, 0 to remove, 1 to build".
  - Shown as wanted: volume `gomod` (`disk`, `10G`), its mount, `proxy.golang.org:443`, `sum.golang.org:443`, and `dl.google.com:443` in the build list.
  - **Not shown:** Go and `golangci-lint`. Only the image `hash` changes.
  - It shows everything as new, because this workspace has no previous `start` of the file. On Wei's Mac it would show only the changes.

**Guessed instead of read**

1. The syntax `{kind: "disk", size: "10G"}`: copied from an example. The reference gives the kinds, not the fields.
2. `disk` and not `dir`: "about 10 GB" suggests a size, and only `disk` has one. The docs do not say which kind suits a cache.
3. The path `/home/agent/go/pkg/mod`: from his own knowledge of Go.
4. `golangci-lint` as the mise tool name: `check` does not check names (stated in the reference).

**Extra checks** (in subfolders of the work folder)

| Test | Result |
|---|---|
| `tools: {go: "latest", …}` as the change guide says, with no `lang.go` | `check` passes. The plan has no `dl.google.com`, `proxy.golang.org` or `sum.golang.org`. |
| Same file with and without `golangci-lint` | The two plans differ by the `hash` line only. |
| `{kind: "dir", size: "10G"}` | `check` fails: `conflicting values "disk" and "dir"` and `field not allowed`. Understandable. |

## 6. Stage B

No replay exists, so the column "Replay" would be "gap" on each line.

| Step | Commands from the documentation | What the documentation said |
|---|---|---|
| Keep the way back | `cp Boistefile.cue Boistefile.cue.bak` | Clear. |
| Copy the clones out | `ssh -F ~/.local/state/la-boiste/quickstart/ssh_config quickstart 'tar -c -C ~/work .' \| tar -x -C <empty folder>` | Clear once the state directory is known. "Seen, no command recorded". |
| Apply stage A | `la-boiste check`, `la-boiste plan`, `la-boiste start`, answer `y` | Clear: image rebuilt, sandbox recreated, volumes kept, no `stop` needed. |
| See the web page | `la-boiste ssh quickstart -L 8080:localhost:8080` | Clear, marked verified. |
| 1. Keychain | Click **Always Allow** once for each version | Clear. It also says that a file with no `secrets` creates no item. |
| 2. "no answer" | `la-boiste logs`, `la-boiste stop`, `la-boiste start` | Clear: Daemon stuck, or from an older version. |
| 3. `git push` | Token file, `secrets: GH_TOKEN`, `la-boiste start`, credential helper, `git remote set-url origin https://…` | Cause clear. The last link is "Not known". |
| 4. Friend's file | `cp` to `.bak`, new file in place, keep `name`, `volumes`, `mounts`, then `check`, `plan`, `start` | Good order. Does not say what the plan hides. |
| 6. `stop` hangs | pid from `status`, `kill <pid>`, `la-boiste stop`; then `kill -9 <pid>`, `la-boiste stop`, `la-boiste status` | Clear, with the risk. From the code only. |
| 7. Disk | `la-boiste volume ls`, `volume prune`, `image prune`, `msb remove --force lb-builder`, `du -sh ~/.microsandbox` | Clear on what holds data and what can be made again. |
| 8. Update | Read Compatibility; keep msb 0.8.5 if the new version is not listed as tested. Install the CLI, then `check`, `plan`, `rebuild`. If msb is listed: stop, msb, CLI, `check`, `plan`, `rebuild`. | Clear order and clear rule. |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | Quick start environment, then stage A applied | The plan of a change, the question, duration, volumes kept |
| `go mod download`, `go install`, `golangci-lint run` | In that sandbox | Owner of `/home/agent/go`, memory use with the default 2G |
| `la-boiste ssh quickstart -L 8080:localhost:8080` | A Go server on 8080 | The page on the Mac |
| `echo $GH_TOKEN`, `git push` | In a `la-boiste ssh` session | The placeholder, then a successful push |
| `tar` out, then `tar` in | Volume `work`, after a rollback of the file | Files, owners and modes restored |
| `la-boiste start` twice | A file with `secrets`, **Allow** then **Always Allow**, then a new binary | When the prompt comes back |
| `la-boiste status`, `stop`, `start` | A Daemon that is stuck, or of an older version | The exact text, and that the fix works |
| `kill <pid>`, `kill -9 <pid>`, `la-boiste stop` | A Daemon that does not stop | The state of the sandbox and of a `disk` volume afterwards |
| `volume prune`, `image prune`, builder removal | A Mac used for some weeks | Space recovered by each |
| CLI update, `rebuild` | An environment that runs with the old Daemon | Messages, and if a `stop` is needed first |

## 8. Answers to the questions of the persona

**1. Incidents**

| # | Solved | Min | Pages opened | Fix | Cause explained |
|---|---|---|---|---|---|
| 1 Keychain | Yes | 1.6 | 1 | **Always Allow** | Yes, partly marked as not verified. For his file, with no `secrets`, the docs say that msb writes no item. |
| 2 "no answer" | Yes | 0.6 | 1 | `logs`, `stop`, `start` | Yes |
| 3 `git push` over SSH | **Partial** | 4.5 | 3 | HTTPS with a token | Yes. If the variable is missing in the session, there is no workaround. |
| 4 Friend's file | **Partial** | 3.1 | 2 | `plan`, then `start`; edit the file to refuse a part | Yes, but the plan hides tools and packages |
| 5 Snapshot | Yes, by another way | 2.7 | 2 | No snapshot: copy the file and the volume, then `start` | Yes |
| 6 `stop` hangs | Yes | 1.5 | 1 | `kill`, then `stop` | Yes |
| 7 Disk | Yes, for the main items | 2.2 | 2 | `prune` commands, builder removal | Yes |
| 8 Update | Yes | 4.2 | 3 | Keep msb unless listed as tested; CLI, `check`, `plan`, `rebuild` | Yes |

**2. Operations expected and not found**

| Operation | Said before he needed it? |
|---|---|
| Snapshot | Yes, in step 4 of the change guide, before `start` |
| Undo command | Yes, "La boiste has no undo command", with a procedure |
| Approve only a part of a change | Yes, in the command reference: "To refuse a change, edit the file." |
| See the tools and packages that a change adds | No: only in the `plan` reference (finding 2) |
| Give back the free space of a `disk` volume | No (finding 7) |
| One command for a full cleanup | Yes, stated as not defined |

**3. Which incident makes him stop?** None today. Incident 3 is the most likely one: pushing is daily work, the helper must be typed again after each recreated sandbox, and the docs cannot say if the token variable is in his session. Incident 6 would be next if it came back, because its fix was never run.

## 9. Journal

| Min | What happens |
|---|---|
| 0 | README, only to find the page about changes. |
| 2 | Change guide. "Which command applies the change" is the table he wants. Reassured: no `stop` needed, volumes stay. |
| 6 | "Add a tool": add it to `tools`. Go too? He also needs the proxy hosts, so he searches `golang`. |
| 8 | Finds `lang.go`, which opens both hosts. "Why did the guide not send me here?" |
| 11 | How to write a 10 GB volume? Not in the volume table. He copies it from an example. |
| 13 | `-L` found at once with "browser". |
| 19 | `check` passes. The plan shows the hosts and the volume, but no Go and no linter. He looks twice. |
| 21 | Troubleshooting, Ctrl-F on the keychain item: direct hit. |
| 22 | "no answer": direct hit, three commands. Very good. |
| 24 | "Connection closed": direct hit. Then a five-step procedure for a token. |
| 26 | "Not known" on the variable that the helper needs. Doubt. |
| 29 | Friend's file: good order. He would trust the plan, and miss a new tool. |
| 32 | No snapshot, said plainly, with a replacement. He accepts. |
| 34 | `kill`, then `kill -9`, with the risk. This is how he writes runbooks. |
| 36 | Disk: data and rebuildable items are separated. Good. |
| 40 | Update: clear rule for msb. Budget used. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/cli/how-to-change-an-environment.md:58-59`
   - What happened: the section "Add a tool to the image" says "In `Boistefile.cue`, add the tool to `tools`." and "If the tool comes from a source other than GitHub releases, add its hosts to `#mise.buildOutbound`". It does not name the language products. With `tools: {go: "latest"}`, `check` passes, but the plan has no `dl.google.com` in the build list and no Go proxy at run time. The library reference lists `dl.google.com` as a build host that Go needs, so the build should fail (not run).
   - Expected: the guide sends a language to `lang.<language>.#use`.
   - Fix: add as step 1 "For a language (Go, Node.js, Python, Rust, Java), add `lang.<language>.#use`: it installs the tool and opens its hosts", with a link to Languages and a Go example.

2. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/cli/how-to-change-an-environment.md:67`
   - What happened: for a file from another person, the guide says "Run `la-boiste check`, then `la-boiste plan`. Read each change". The plan does not show the tools, packages, harness or shell of a managed image. I tested it: adding `golangci-lint` changes only the `hash` line. The limit is only in `docs/cli/commands.md:196`: "the plan does not show its harness, tools or shell".
   - Expected: the limit at the place where I approve somebody else's file.
   - Fix: add "The plan shows a change of the managed image only as a new `hash`: run `diff Boistefile.cue.bak Boistefile.cue` to see the tools and packages", and repeat the limit in "See a change before start".

3. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `docs/sandbox/how-to-work-on-a-project.md:119`
   - What happened: "Not known: that a session of `la-boiste ssh` has this variable." The push over HTTPS, the documented fix of incident 3, depends on it. `docs/sandbox/reference.md:161` adds "A missing placeholder has no known workaround."
   - Expected: a yes or a no for the normal way to open a session.
   - Fix: run the replay `ssh-env-variables`, then replace the sentence with the result.

4. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/reference.md:208`
   - What happened: the row says "An ext4 disk image, sparse file | Fixed capacity" but gives no field. In the user documentation, `{kind: "disk", size: "4G"}` appears only in the guide for AI agents (`docs/agent-guide.md:79`) and in example files.
   - Expected: the syntax where the kinds are described, and which kind to choose for a cache.
   - Fix: add one CUE line for each kind under the table, and say that `size` is for `disk` only.

5. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-recover-after-a-crash.md:44`
   - What happened: "msb attaches the volumes when it creates the sandbox, so `start` does not attach the new volume." The change guide says the opposite: for "a volume or a mount", `start` "Creates a new sandbox."
   - Expected: one rule on the two pages.
   - Fix: correct the crash guide to say that `start` recreates the sandbox when a volume or a mount changed, or explain the exception.

6. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/sandbox/reference.md:247`
   - What happened: "Not known, until the replay `start-go-golangci`. If the owner is `root`, a tool cannot write next to the mount." The replay name means nothing to a reader. The consequence, that `go install` could fail, is not on a page that a Go user reads.
   - Expected: a plain statement and a safe choice.
   - Fix: replace it with "Not known", and advise a mount on `/home/agent/go` (the named `dir` or `disk` mount itself belongs to `agent`, says the same table).

7. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/cli/troubleshooting.md:129-133`
   - What happened: the entry ends with "Other data of msb: `du -sh ~/.microsandbox` gives the total." It does not name the pulled images or how to remove them. `msb image prune` and `msb df` are only in "Clean the Host fully" of the removal guide. It also does not say if a `disk` volume gives space back after files are deleted.
   - Expected: the complete list in the entry about a full disk.
   - Fix: add `msb df` and `msb image prune`, with the warning that they also act on images that la boiste did not make, and state if a `disk` volume shrinks or that it is not known.

8. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/cli/troubleshooting.md:263-264` and `:72`
   - What happened: "Action (from the code, not known): get the pid of the Daemon", "(cause given by the maintainer, not known)". An action cannot be "not known". During an incident I stop to decode it.
   - Expected: "not tested".
   - Fix: write "read in the code, not tested" for an action and "not verified" for a cause; keep "not known" for a missing fact.

9. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/cli/how-to-change-an-environment.md:35`
   - What happened: the backup command uses `<state directory>` with no value and no link on the term. I returned to `commands.md` to find `~/.local/state/la-boiste/<name>/ssh_config`.
   - Expected: a command to paste before a risky change.
   - Fix: write the macOS path in the command.

10. `[severity: minor]` `[type: doc]` `[goal: 2]` `README.md:96`
    - What happened: "la boiste 0.1.0 or newer (0.1.0 is not released yet)". The Update section sends me to these steps, and this check cannot pass today.
    - Expected: a version that I can get.
    - Fix: name the current release, or remove the version until 0.1.0 is out.

## 11. Out of scope

| Limit | What I wanted | Where it is stated | Minute | In time? |
|---|---|---|---|---|
| No snapshot | Go back after a failed change | `docs/cli/how-to-change-an-environment.md:35`: "La boiste has no snapshot command." | 4 | In time |
| No undo | One command to go back | Same page: "La boiste has no undo command." | 4 | In time |
| No partial approval | Approve only one change | `docs/cli/commands.md`: "To refuse a change, edit the file." | 29 | In time |
| The plan hides the content of a managed image | See each tool that a friend adds | `docs/cli/commands.md:196`: "the plan does not show its harness, tools or shell" | Not seen by Wei | Late: finding 2 |
| SSH to GitHub turns strict mode off | `git push` over SSH | `docs/cli/troubleshooting.md`, "`git push` over SSH fails" | 23 | In time |
| No purge command | One cleanup command | `docs/cli/host-integration.md`: "The product defines no purge command yet." | Not needed | In time |
| msb versions other than 0.8.5 | Install the new msb at once | `README.md`, Compatibility: "Targeted, not known" | 37 | In time |

Opinion: the scope is right for one person on one Mac. A copy with `tar` is an acceptable replacement for a snapshot.

## 12. What works well

- **Troubleshooting by exact message.** "no answer", "Connection closed", "the daemon does not stop" and `dev.microsandbox.managed-secret` all hit at the first search. Keep the literal text in each entry.
- **The shape Symptom, Cause, Action**, with the risk before `kill -9`.
- **The table "Which command applies the change".** It answers "do I lose data?" in seconds.
- **"Go back to the previous configuration"**, including what happens to a volume that the old file does not declare.
- **The disk entry** separates "they hold your data" from "can be made again".
- **The msb rule**: install a version only when the Compatibility table lists it as tested, with the order stop, msb, CLI.
- **Limits said plainly and early**: no snapshot, no undo, no `--yes`.
- **`lang.go.#use`**: one line gives the tool, the proxy hosts and the build host.
- **`check` errors** point to the wrong line of the file.
