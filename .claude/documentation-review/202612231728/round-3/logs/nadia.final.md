# Nadia: report of round 3 (run 202612231728)

The report is also in `out/nadia.md`.

## 0. Context check

1. Before I read the clean copy, did my context contain notes about la boiste? **No.** It held general instructions of the user (tools, agents, sandbox of the session), nothing about la boiste.
2. Did I read a file outside `<WS>`? **No.**

Method notes, so that the data is read correctly:

- `<WS>/replays/` is **empty**. No step of stage B has a replay. All statements of stage B come from the documentation only.
- The minutes are calculated with the parameters of the persona, not measured. My tools often printed a whole page or a long section. The log counts what Nadia reads, and the findings that she does not see are marked.
- One claim was checked in the Go code: who runs the stop sequence when the Daemon is dead (finding 1).

## 1. Verdict

"I pasted my error messages in the troubleshooting page and three of them were there, with the fix. The colleague's file and the choice of the volume for my dataset are the two moments where I had to work it out myself, and the whole session took a little more than my 45 minutes."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---:|---|
| Goal | 6 | Stage A passes at minute 23. The seven incidents end at about minute 48, over the budget of 45. The rule of the brief sets 6 or less. |
| Ease | 7 | The exact messages are found with Ctrl-F. Jupyter, the shared file and the disk space have no entry of their own. |
| Clarity | 7 | Precise pages. One contradiction on `stop`, one misleading sentence on partial validation. |
| Time | 6 | 9 returns. Incidents 4 and 7 need several pages. |

**Product confidence: 6/10.** Steps that limit it:

- No replay for any step of stage B.
- A closed build with Python from mise: "not verified". A tool from PyPI in a closed build: "not verified". My stage A needs both.
- The cause of the keychain prompt: "not verified".
- An msb update with large volumes: "not tested". I have a volume of 20 GB.
- A push with a fine-grained token: "not verified yet".
- A Daemon that is stuck: no statement that `stop` works on it.

## 3. Reading log

| # | Page | Words of the page | Words read | Mode | Minutes (page change included) |
|---:|---|---:|---:|---|---:|
| 1 | `README.md` | 1474 | 1474 | skim | 2.3 |
| 2 | `docs/README.md` | 761 | 761 | skim | 1.7 |
| 3 | `docs/cli/how-to-change-an-environment.md` | 1289 | 700 | careful, in part | 3.5 |
| 4 | `docs/sandbox/reference.md` (`tools`, Python, volume kinds) | 3748 | 550 | search, then careful | 2.9 |
| 5 | `docs/boiste-library.md` (Build hosts) | 2528 | 350 | careful, one section | 2.0 |
| 6 | `docs/sandbox/how-to-allow-a-domain.md` | 1175 | 400 | careful, in part | 2.2 |
| 7 | `docs/cli/commands.md` (table, `ssh`) | 9634 | 250 | careful, in part | 1.6 |
| | Searches of stage A (3) | | | | 0.9 |
| | Write the file, `check`, `plan` | | | action | 5.5 |
| | **First concrete result: about minute 22 (`check`), 22.6 with `plan`** | | | | **22.6** |
| 8 | Incident 1: `docs/cli/troubleshooting.md` | 4232 | 160 | search | 1.5 |
| 9 | Incident 2: same page | | 80 | search | 1.7 (action 1.0) |
| 10 | Incident 3: same page, then `docs/sandbox/how-to-work-on-a-project.md` | 1757 | 90 + 503 | search, then careful | 6.4 (action 3.0) |
| 11 | Incident 4: returns to `how-to-change` and `commands.md` | | 300 + 1511 | careful, then skim | 4.9 |
| 12 | Incident 5: returns to `how-to-change` and `commands.md` | | 300 + 100 | careful | 3.7 (action 1.0) |
| 13 | Incident 6: returns to `troubleshooting` and `commands.md` | | 130 + 150 | search | 2.6 |
| 14 | Incident 7: `docs/cli/how-to-install.md`, returns to `README` (2) and `how-to-change` | 1057 | 330 + 270 | careful | 4.6 |

| Total | Minutes |
|---|---:|
| Reading and first page changes | 30.6 |
| Searches (8) | 2.4 |
| Returns (9, 0.5 each; the partial rereads are in "Reading") | 4.5 |
| Actions | 10.5 |
| **Total against 45** | **48.0** |
| Wait time | Not known: no replay |

Different pages: 7 before the first result (limit 10), 10 in total. Returns: 9.

**Path and returns**

README → docs/README → how-to-change → sandbox/reference → boiste-library → how-to-allow-a-domain → commands → troubleshooting (incidents 1, 2, 3) → how-to-work-on-a-project → how-to-change (R1) → commands (R2) → how-to-change (R3) → commands (R4) → troubleshooting (R5) → commands (R6) → README (R7) → how-to-install → README (R8) → how-to-change (R9).

- R1, R2: no entry for a file from another person. I put the answer together from two pages.
- R3, R4: what survives is on one page, the copy commands on another.
- R5, R6: the space list is in troubleshooting, the meaning of the statuses is in the commands.
- R7, R8: the Update section, then the Compatibility table.
- R9: the end of the update procedure is on this page.

**Hidden critical information**

- The answer on disk space is under "A build fails with an error that does not name the disk". My build does not fail. I found it only because I searched "disk".
- `dir` or `disk` for 20 GB: the table gives the facts, but no advice for ordinary data.
- The name of the colleague's file: the rule "the name belongs to another file" is in troubleshooting, not where a shared file is mentioned.

## 4. Assistant moments

None before the end of the budget. At minute 45, in incident 7, Nadia has gone past her two meetings. She has the answer in front of her, so she continues for 3 minutes. If she stopped there, she would type the request of her persona file as it is.

What can make an assistant fail:

- The example of the token section shows a complete `sandbox` block. An assistant that pastes it over the file loses the new hosts, tools and mounts.
- `boiste.mise.tools` (hosts) and `image.from.mise.tools` (tools) look alike. The library page warns about it.
- With no terminal, `start` needs the IDs, and the IDs of the first round again in the second one. This is documented.

## 5. Stage A: success

File: `work/nadia/Boistefile.cue`, from the quickstart. Added:

- tools `python: "3.13"`, `uv: "latest"`, `"pipx:jupyterlab": "latest"`;
- volume `dataset` (`dir`), mounted on `/home/agent/dataset`;
- `huggingface.co:443`, `pypi.org:443`, `files.pythonhosted.org:443` in `allowOutbound`;
- `boiste.mise.tools` and the two PyPI hosts in the build list.

`check`: `Result: 8 passed, 1 skipped. quickstart is ready: la-boiste start` (exit 0). First try, no error.

`plan`: `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.` (exit 0). It shows the three volumes, the three mounts, the three tools, 8 outbound rules and 11 build rules. No environment exists here, so everything is new. On Nadia's Mac, the plan must show only the changes.

JupyterLab in the browser (not run). In one terminal: `la-boiste ssh quickstart -L 8888:localhost:8888`. In that session: `jupyter-lab --no-browser --port 8888`. Then open the URL with its token on the Mac.

**Guesses**

1. `dir` and not `disk` for the dataset. `check` accepts the two (I also tried `disk` with `size: "30G"`).
2. The command to start JupyterLab. The documentation names the tool, not the command. I guess that `pipx:` exposes `jupyter-lab` and perhaps not `jupyter`.
3. JupyterLab from `pipx:` lives in its own Python environment, so pandas needs a separate kernel. This is my own Python knowledge, not tested.
4. `huggingface.co` is perhaps not enough: large files can come from another host. The domain page warns about CDNs in general and says how to find the name.
5. 2G of memory is probably too small for pandas on a large dataset. I left the default. The out-of-memory entry gives the fix.

## 6. Stage B

No replay exists, so the "replay" column is "gap" everywhere.

| Incident | Commands or actions, in order | What the documentation said | Replay |
|---|---|---|---|
| 1. Keychain | Click **Always Allow** at the next prompt, once for each version of la boiste | Exact match on `dev.microsandbox.managed-secret`. **Allow** gives one access only. A refusal makes the Daemon try again and ask again. | Gap |
| 2. `no answer` | `la-boiste logs`, `la-boiste stop`, `la-boiste start`, `la-boiste status` | Exact match. The Daemon is stuck, or it is an older version with no control socket. | Gap |
| 3. `git push` | Token in a file with mode 600; `secrets: GH_TOKEN` with `sendTo: ["github.com"]`; `check`, `plan`, `start`; credential helper in the sandbox; change the remote to `https://`; push | Exact match on `Connection closed`. Port 22 is closed on purpose. The change of the remote of an existing clone is my guess. | Gap |
| 4. Colleague's file | Keep a copy of my file. Put the new file in its place. `la-boiste check`, `la-boiste plan`, read the diff, `la-boiste start`, `y` only if the diff shows the domain and nothing else | `plan` shows the changes since the last `start` and runs no command. `start` asks once for all the changes. To refuse one part, I must edit the file. | Gap |
| 5. Apply stage A | `mv` the notebooks into `~/work`; optional copy with `tar`; `la-boiste check`, `plan`, `start`, `status` | `start` rebuilds the image and creates a new sandbox. Declared volumes stay, all other files are lost. | Gap |
| 6. Disk | `du -sh ~/.microsandbox`; `la-boiste volume ls`; `la-boiste image prune`; `msb remove --force lb-builder`; `la-boiste volume prune` only after I read the list | Images and builder can be made again. Volumes hold data. The builder disk grows to 16 GiB and does not shrink. | Gap |
| 7. Update | Read the release notes and the Compatibility table of the new release. If the new msb is not listed as tested, keep msb and update the CLI only: install, `check`, `plan`, `rebuild`. If it is tested: `list`, `stop` each environment, `msb stop lb-builder`, msb, `msb --version`, CLI, `check`, `plan`, `rebuild`. Then **Always Allow** | The order is explicit: "stop, msb, CLI, then `check`, `plan` and `rebuild`". Never `msb update`. | Gap |

## 7. Replay gaps

| # | Command | Situation | What I need to see |
|---:|---|---|---|
| G1 | `la-boiste start` | Keychain prompt, **Allow**, then a second start with **Always Allow**, then a third start | The prompt stops. `docs/verification.md:149` says "Not verified" for the cause. |
| G2 | `la-boiste status`, `logs`, `stop`, `start` | Daemon that does not answer | The lines of the log, and whether `stop` works on a stuck Daemon |
| G3 | `git push` | SSH remote with the quickstart file, then the HTTPS fix | The message, then a push that works, with a fine-grained token |
| G4 | `la-boiste plan`, `start` | Running environment, a file that adds one domain | The diff with only the domain, and the question |
| G5 | `la-boiste start` | Stage A file on the running quickstart | The build with Python, uv and `pipx:jupyterlab` in a closed list, its duration, and the volumes after it |
| G6 | `la-boiste ssh quickstart -L 8888:localhost:8888` | JupyterLab in the sandbox | The page in the browser of the Mac. The forward itself is recorded as verified with a Python web server. |
| G7 | `la-boiste volume ls`, `image prune`, `msb remove --force lb-builder` | After several rebuilds | The space that comes back |
| G8 | Update of the CLI, then `check`, `plan`, `rebuild` | Environment that runs with the old Daemon | The status before the rebuild, the prompt, the data after it |

## 8. Answers to the questions

**1. Each incident**

| Incident | Solved | Minutes | Pages opened | Fix | Cause explained |
|---|---|---:|---:|---|---|
| 1. Keychain | Yes, on paper | 1.5 | 1 | **Always Allow** | Yes, and marked "not verified" |
| 2. `no answer` | Partial | 1.7 | 1 | `logs`, `stop`, `start` | Yes, two causes. No next step if `stop` fails. |
| 3. `git push` | Yes, with one guess | 6.4 | 2 | HTTPS with a token | Yes |
| 4. Colleague's file | Partial | 4.9 | 2 | `plan`, then `start` and `y` | Yes for the mechanism. No procedure for a shared file. |
| 5. No data loss | Yes | 3.7 | 2 | Files in a volume, then `start` | Yes |
| 6. Disk | Yes | 2.6 | 2 | `image prune`, builder, then volumes with care | Yes |
| 7. Update | Yes | 4.6 | 3 | Keep the tested msb; stop, msb, CLI, `check`, `plan`, `rebuild` | Yes |

**2. Which incident makes her stop using la boiste?** None on the documentation alone. The nearest is incident 2, if `stop` and `start` do not repair it. She never debugged a daemon, the page gives nothing after that, and another page tells her not to kill the Daemon. The keychain prompt is the most irritating one, but its fix takes one click.

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 to 4 | README, then the index. I see the links to troubleshooting and to the change guide. |
| 4 to 8 | Change guide. The warning on files outside the volumes comes before the steps. Reassuring. |
| 8 to 11 | I search "jupyter". One hit, `"pipx:jupyterlab"`, in a long table row. It also gives the PyPI hosts for the build. Lucky. |
| 11 to 17 | Build hosts, domain, port forward. For `dir` or `disk`, I guess. |
| 17 to 23 | I write the file. `check` passes at the first try. The plan is easy to read. |
| 23 to 26 | Incidents 1 and 2: Ctrl-F, two exact hits. Very good. |
| 26 to 32 | Incident 3: exact hit, then a longer procedure with a token. Nothing says what to do with my existing clone. |
| 32 to 37 | Incident 4: no hit for "colleague". I read the validation section quickly. "A partial validation works" makes me think that I can approve one change only. |
| 37 to 41 | Incident 5: clear. I move the notebooks into `work`. |
| 41 to 43 | Incident 6: found with "disk", under a title about builds. |
| 43 to 48 | Incident 7: README, install page, Compatibility, change guide. Clear order. My budget ends here. |

## 10. Findings

1. `[important]` `[type: doc]` `docs/cli/commands.md:457`
   - What happened: this page says "If the Daemon is dead, the CLI starts it first, then the Daemon runs the sequence." Two pages say the opposite: `docs/cli/troubleshooting.md:255` "If the Daemon is dead, `stop` runs the same sequence itself." and `docs/daemon/reference.md:185` "the CLI runs the stop sequence itself, in its own process."
   - Expected: one answer. The code (`internal/environment/lifecycle.go`, function `stop`) agrees with the last two: with no Daemon, the CLI stops the sandbox itself.
   - Fix: correct the sentence of `commands.md`, or replace it with a link to the stop sequence.

2. `[important]` `[type: doc]` `docs/cli/troubleshooting.md:211`
   - What happened: "It is stuck, or it is a Daemon of an older version of la boiste, with no control socket. Action: run `la-boiste logs`, then `la-boiste stop` and `la-boiste start`." Nothing says what to look for in the log, or what to do if `stop` does not end. The code has an error for this case, "the daemon does not stop (see ...)", and I found no page that names it. `docs/daemon/how-to-operate.md` says "do not kill the Daemon to stop an environment".
   - Expected: a next step for a person who never debugged a daemon.
   - Fix: add the message of a failed `stop` on a stuck Daemon, and the supported action after it.

3. `[important]` `[type: doc]` `docs/cli/commands.md:393`
   - What happened: "A partial validation works. If the user passes only some IDs, the command prints the IDs that remain, with the same blocks, and exits with code 3 again." I understood that I can approve the domain and refuse the rest. In fact nothing starts until every ID is given.
   - Expected: the sentence says that approval is all or nothing.
   - Fix: write "You cannot apply only a part: `start` does nothing until each ID is given. To refuse a change, edit the file."

4. `[important]` `[type: doc]` `README.md:199`, `docs/cli/how-to-change-an-environment.md`
   - What happened: "You can share a `Boistefile.cue`, but each person approves their own copy." No page says how to review a new version from another person: replace my file, compare with my own edits, keep the same `name`. In a second folder, the same `name` makes `start` refuse (`docs/cli/troubleshooting.md:191`).
   - Expected: a short procedure, found with "share" or "colleague".
   - Fix: add a section "Review a Boistefile from another person" to the change guide: keep a copy, replace the file, `check`, `plan`, `start`.

5. `[minor]` `[type: doc]` `docs/sandbox/reference.md:162`
   - What happened: "`dir` | A folder that msb keeps, shared with virtiofs | Size of the folder | Not supported." The table helps to choose for a container engine only. For a dataset of 20 GB, I guessed. The choice matters, because the kind cannot change without a copy of the data.
   - Expected: one line of advice for ordinary data.
   - Fix: add "Use `dir` for files and datasets, `disk` for container storage", or state that the speed of the two is not measured.

6. `[minor]` `[type: doc]` `docs/sandbox/reference.md:47`
   - What happened: "Each key is a mise tool name, with an optional backend prefix, for example `"pipx:jupyterlab"`." This is the only mention of Jupyter in the documentation. The command that starts it, the port forward and the kernel for pandas are not there. The page does not say if the `pipx:` backend needs `uv` or `python` in `tools`; `check` passes with no `uv`.
   - Expected: a notebook example, because the documentation names this tool.
   - Fix: add a small notebook preset: the tools, the build hosts, `ssh -L 8888:localhost:8888` and the start command.

7. `[minor]` `[type: doc]` `docs/cli/troubleshooting.md:124`
   - What happened: the list of what takes space is under "A build fails with an error that does not name the disk". My symptom is "the disk of my Mac is almost full", with no failed build.
   - Expected: a heading with my symptom, and what is safe to remove.
   - Fix: add an entry "The disk of the Host is almost full", with "can be made again" (images, builder) and "holds your data" (volumes).

8. `[minor]` `[type: doc]` `docs/sandbox/how-to-work-on-a-project.md:116`
   - What happened: the steps end with "Clone the project". The troubleshooting entry sends here a person who already has a clone with an SSH remote. No page gives `git remote set-url`.
   - Expected: the command for an existing clone.
   - Fix: add `git remote set-url origin https://github.com/<owner>/<project>` to the `git push` entry.

9. `[minor]` `[type: doc]` `docs/cli/how-to-change-an-environment.md:105`
   - What happened: "Run `la-boiste rebuild` to apply the new version to the sandbox." For an update of the CLI only, this section does not say if the environment can run during the update. The msb procedure stops everything first (`docs/cli/how-to-install.md:110`). The section also does not announce the new keychain prompt.
   - Expected: the same order in the two cases, or the reason for the difference.
   - Fix: add a first step ("stop the environments", or "you do not need to stop them") and the **Always Allow** note.

10. `[minor]` `[type: doc]` `docs/cli/host-integration.md:50` (Nadia does not open this page)
    - What happened: "This state holds the images, the volumes (sparse files), the snapshots, the builder disk and the sandboxes." The sandbox reference says that a `dir` volume is a folder; only a `disk` volume is a sparse file.
    - Expected: the same facts on the two pages.
    - Fix: write "the volumes (folders, or sparse files for `disk`)".

11. `[important]` `[type: replay-gap]` All of stage B
    - What happened: `<WS>/replays/` holds no file.
    - Expected: at least G2 and G5. They decide if I trust the repair of the Daemon and the build of my notebook tools.
    - Fix: record the replays of section 7.

## 11. What works well

- The troubleshooting headings and symptoms hold the exact messages: `dev.microsandbox.managed-secret`, `no answer`, `Connection closed`. Ctrl-F finds each one at once.
- Each entry gives the symptom, the cause and the action, in few lines.
- "Files outside the declared volumes are lost" comes before the steps of the change guide.
- The table "Which command applies the change" answers "what will `start` do?" in one look.
- The update order is one sentence, and the ban on `msb update` has its reason.
- The `I want to…` table at the top of the long commands page.
- `check` and `plan` are clear, and the example of the documentation matches the real output.
- The documentation says "not verified" where it is not verified. This makes the rest credible.
