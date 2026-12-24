# Report: Nadia, data scientist after two weeks (run 202612231728, round 4)

Saved in `/tmp/lb-dr-runner/out-202612231728-4/nadia.md`.

## 0. Context check

1. Before I read the clean copy, did my context contain notes about la boiste? **No.** It held general user instructions and tool lists, and no notes about the project.
2. Did I read a file outside `<WS>`? **No.** I only listed the empty report folder. I did not open the Go code or `docs/experimentations/`.

Limits of this run:

- **`<WS>/replays/` is empty (0 files).** Every stage B step is a replay gap. Stage B judges the documentation text only, and nothing here confirms or contradicts it on a real Host.
- I sometimes printed more of a page than Nadia reads, and I read some sections side by side. The log counts what she reads. Facts from the other parts are marked as hidden.
- The minutes are estimates from her reading parameters, not measures.

## 1. Verdict

"The troubleshooting page is what I hoped for: I paste the symptom, I get the fix. My notebook setup took me through six pages, and nobody tells me which hosts a Hugging Face download needs, or that a colleague's file can drop my dataset volume from my environment."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---:|---|
| Goal | 6 | Stage A passes `check` at about minute 24. The seven incidents end at about 46.6 minutes, over the budget of 45, so the brief caps this at 6. |
| Ease | 7 | Incidents 1, 2, 3 and 6 are found with one search. The notebook tools are spread over four pages, and the key example is inside a table cell. |
| Clarity | 7 | The fixes are precise and the unknowns are stated. The keychain cause does not fit a file with no secrets, and the procedure for a colleague's file misses a data risk. |
| Time | 7 | Stage B entries are short. Stage A costs more than half of the budget. |

**Product confidence: 5/10.** Steps that limit it:

- The closed build with Python, and the `pipx:jupyterlab` tool, are "not verified" in the documentation.
- No replay exists for any step.
- The cause of the keychain prompt is "not verified".
- `docs/verification.md` has no line that I found for the `no answer` fix, `volume prune` or `image prune`.
- The `kill <pid>` way out is "from the code, not tested".

## 3. Reading log

### Stage A

| Page | Words of the page | Words read | Mode | Minutes |
|---|---:|---:|---|---:|
| `README.md` | 1466 | 500 | skim | 0.8 |
| `docs/cli/troubleshooting.md` (summary, headings) | 4427 | 700 | skim | 1.1 |
| `docs/README.md` | 785 | 785 | skim | 1.2 |
| `docs/cli/how-to-change-an-environment.md` | 1450 | 700 + 750 | careful + skim | 4.2 |
| `docs/sandbox/reference.md` (`tools` row, Python, volumes) | 3788 | 400 + 500 | careful + skim | 2.5 |
| `docs/boiste-library.md` (Build hosts) | 2528 | 450 | careful | 2.0 |
| `docs/sandbox/how-to-allow-a-domain.md` | 1183 | 350 + 500 | careful + skim | 2.3 |
| Page changes (6) | | | | 3.0 |
| Searches (5): `jupyter`, `huggingface`, Python and uv, port, disk | | | search | 1.5 |
| Actions: write the file, `check`, `plan`, read the plan | | | | 5.5 |
| **Total stage A** | | | | **24.1** |

### Stage B

| Incident | Pages | Minutes |
|---|---|---:|
| 1 Keychain | troubleshooting (return) | 1.6 |
| 2 `no answer` | troubleshooting | 1.2 |
| 3 `git push` | troubleshooting, how-to-work-on-a-project (new) | 5.4 |
| 4 Colleague's file | how-to-change (return), commands (new) | 3.9 |
| 5 Apply with no loss | how-to-change (return), commands | 2.4 |
| 6 Disk | troubleshooting (return), commands | 3.9 |
| 7 Update | README (return), how-to-install (new), how-to-change (return) | 4.1 |
| **Total stage B** | | **22.5** |

### Totals

| Item | Value |
|---|---|
| Total against the budget | 46.6 of 45 minutes: over by 1.6 |
| Time to the first concrete result | about 24 minutes |
| Different pages before the first result | 7 (limit 10) |
| Different pages in all | 10 |
| Returns | 6 |
| Wait time | 0 measured (no replay). The documentation announces 67 s for a `claude` image and "some minutes" for a first build. It gives no duration for a build with Python and JupyterLab. |

### Path

README → troubleshooting → docs index → how-to-change → sandbox reference → library → allow a domain → `check` and `plan` → troubleshooting (return: incidents 1, 2, 3) → how-to-work-on-a-project → how-to-change (return: a file from another person, then the table of effects) → commands → troubleshooting (return: disk) → commands → README (return: Update) → how-to-install → how-to-change (return: the steps after a CLI update).

The returns come from separate incidents, except the last one: the update of the CLI and the update of msb are on two pages.

### Hidden critical information

- `"pipx:jupyterlab"` and its hosts are in the `tools` cell of the Image table (`docs/sandbox/reference.md:47`). Nadia finds it only because she searches `jupyter`. No heading or guide leads there.
- `To refuse a change, edit the file.` (`docs/cli/commands.md:393`) is under "With no terminal". Nadia works in a terminal and skips this section.
- ``The file `~/.gitconfig` is not in a volume, so run this command again after each `start` that rebuilds`` (`docs/sandbox/how-to-work-on-a-project.md:112`) is a consequence of incident 3 for incident 5: her `git` credential helper disappears when she applies stage A. The sentence is not in "After a rebuild".

## 4. Assistant moments

No hard block of more than 3 minutes occurred. The budget ends during incident 7 (about minute 45, `docs/cli/how-to-install.md`). There, out of time before her meeting, she would paste the request of her persona file:

```text
My la boiste sandbox (repository in the current folder) has problems: `la-boiste status` shows registry, ssh-agent and mcp with "no answer", and macOS asks for my keychain password at each start. Also, add JupyterLab on port 8888 (I want to open it in the browser of my Mac) and a volume for a dataset of 20 GB to my Boistefile (it is examples/quickstart/Boistefile.cue). Tell me how to apply the change without losing my data.
```

What can mislead an assistant:

- `boiste.mise.tools` (hosts) and `image.from.mise.tools` (tools) have nearly the same name. The library page warns about it.
- The Python row of the agent guide has no JupyterLab, and the `pipx:` rule is in another file.
- An assistant that copies the token snippet as a whole `sandbox` block drops her new mounts and hosts.

## 5. Stage A: success

File: `<WS>/work/nadia/Boistefile.cue`. Changes to the quickstart:

- `volumes: data: {kind: "dir"}`, mounted on `/home/agent/data`
- `tools: {python: "3.13", uv: "latest", "pipx:jupyterlab": "4.3.4"}`
- sandbox hosts: `huggingface.co:443`, `pypi.org:443`, `files.pythonhosted.org:443`
- build hosts: `boiste.mise.tools` and the two PyPI hosts

`check`: `Result: 8 passed, 1 skipped. quickstart is ready: la-boiste start` (exit 0).

`plan`: shows the three volumes, the three tools, the three mounts, 8 sandbox hosts and 11 build hosts, then `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.` (exit 0). The review has no previous `start`, so everything shows as new. On her Mac it should show only the changes. The unchanged quickstart gives `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`, as the README says.

Port 8888 needs nothing in the file: `la-boiste ssh -L 8888:localhost:8888`. The README quick start does not say it, but the first search finds it.

What I guessed:

1. **The Hugging Face hosts.** I declared only `huggingface.co`. The documentation has no entry for it. The guide warns that a tool can use a CDN with another name, so I expect a download to fail on a second host.
2. **`dir` or `disk` for 20 GB.** The table describes both and recommends neither for a dataset. I took `dir`: it has no fixed capacity.
3. **The command that starts JupyterLab**, and whether its kernel sees the packages of my project (pandas).
4. **Memory.** I left the default of 2G. The documentation does not link this to data work.
5. **The build itself.** `check` does not check tool names, and the closed build with Python is not verified.

## 6. Stage B: commands in order

No replay exists for any of these commands.

| # | Command | What the documentation says | Replay |
|---|---|---|---|
| 1 | Click **Always Allow** at the keychain prompt | Once for each version of la boiste | gap |
| 2 | `la-boiste logs`, `la-boiste stop`, `la-boiste start` | The Daemon is stuck or of an older version. If `stop` fails: `kill <pid>`, then `stop` | gap |
| 3 | In the sandbox: `mv` the files that are outside the volumes into `~/work` | "move the files into a declared volume (`mv` in the sandbox) before the change" | gap |
| 4 | Optional copy: `ssh -F ~/.local/state/la-boiste/quickstart/ssh_config quickstart 'tar -c -C ~/work .' \| tar -x -C <empty folder>` | Needs a running environment and the same free space | gap |
| 5 | `la-boiste check`, `la-boiste plan`, `la-boiste start`, answer `y` | Rebuilds the image, creates a new sandbox, keeps the declared volumes | gap |
| 6 | `la-boiste status` | Shows no stale item | gap |
| 7 | `la-boiste ssh -L 8888:localhost:8888`, then in the sandbox `jupyter lab --no-browser --port 8888` | The forward is documented. The Jupyter command is my guess | gap |
| 8 | Token file, `secrets: GH_TOKEN`, `la-boiste start`, credential helper, `git remote set-url origin https://github.com/<owner>/<project>.git` | Complete steps | gap |
| 9 | `cp Boistefile.cue Boistefile.cue.bak`, new file in place, keep `name`, `check`, `plan`, `start` | Read each change, then approve | gap |
| 10 | `du -sh ~/.microsandbox`, `la-boiste volume ls`, `la-boiste image ls`, `la-boiste image prune`, `msb remove --force lb-builder` | What can be made again and what holds data | gap |
| 11 | Install the new CLI, then `check`, `plan`, `rebuild`. Leave msb at 0.8.5 unless the Compatibility table lists the new version as tested | Clear rule | gap |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `start` with `python`, `uv`, `pipx:jupyterlab` | Closed build with the lists of stage A | That the build passes, its duration, the hosts it needs |
| `ssh -L 8888:localhost:8888` + JupyterLab | From the browser of the Mac | The start command, the URL with its token, a kernel that runs |
| Download of a dataset from `huggingface.co` | Closed network | The hosts it needs and the error when one is missing |
| `start` twice | Quickstart with no `secrets`, **Allow**, then **Always Allow** | If the prompt appears with no secret, and if it stops |
| `status`, `logs`, `stop`, `start` | Daemon that gives `no answer` | The output, and if `stop` works on a stuck Daemon |
| `git push` over SSH, then over HTTPS | Quickstart file, existing clone | The exact error, then the push that works |
| `plan`, `start` | Running environment, one domain added | Only the `~ allow_outbound` change, and the prompt |
| `plan`, `start` | New file that no longer declares a volume | The wording for the volume, and that its data stays |
| `start` after stage A | Volumes with files | The files after the rebuild |
| `volume ls`, `volume prune`, `image ls`, `image prune` | Two weeks of use | If `prune` names each volume before it asks |
| `rebuild` with a new CLI | Old Daemon still running | If the new CLI stops the old Daemon correctly |

## 8. Answers to the questions of the persona file

### Question 1

| Incident | Solved | Minutes | Pages | Fix | Cause explained |
|---|---|---:|---:|---|---|
| 1 Keychain | Yes, on paper | 1.6 | 1 | **Always Allow**, once for each version | Partly: it speaks of `secrets`, and her file has none |
| 2 `no answer` | Yes, on paper | 1.2 | 1 | `logs`, `stop`, `start` | Yes: Daemon stuck or older |
| 3 `git push` | Yes | 5.4 | 2 | HTTPS with a token, change the remote | Yes: port 443 only, SSH turns strict mode off |
| 4 Colleague's file | Partial | 3.9 | 2 | Backup, replace, `plan`, `start`. One answer covers all changes: to refuse one, edit the file | Yes |
| 5 Apply with no loss | Yes | 2.4 | 2 | Move files into volumes, `check`, `plan`, `start` | Yes |
| 6 Disk | Yes | 3.9 | 2 | `image prune` and the builder are safe. Read `volume ls` before any `volume prune` | Yes |
| 7 Update | Yes | 4.1 | 3 | CLI: install, `check`, `plan`, `rebuild`. msb: wait until it is listed as tested | Yes |

### Question 2

None of the seven makes her stop on the documentation alone. The one that could is **incident 1**, if **Always Allow** does not work: a password request at each start, with a cause marked "not verified" and no second action, is what she would not tolerate every day. After that, a loss of the dataset through incident 4 followed by incident 6 (finding 2) would end her use at once.

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | README. I remember the quick start. The link to troubleshooting is near the end. |
| 2 | Troubleshooting: a long list, but my symptoms are in it. Good sign. I do my file change first. |
| 5 | Docs index, then "How to change an environment". The table "What `start` does" reassures me about my data. |
| 10 | "add the tool to `tools`": where is `tools`? My file has none. |
| 12 | Search `jupyter`: one hit, in a table cell, with the exact line. Lucky. It says "not verified". |
| 15 | The library page gives the full path `image.from.mise.tools` and the build hosts. |
| 18 | Search `huggingface`: nothing. I declare the main domain and hope. |
| 24 | `check` and `plan` pass at the first try. |
| 26 | Keychain: **Always Allow**. I had clicked **Allow**. |
| 27 | `no answer`: exact words, three commands. |
| 32 | `git push`: clear reason, but the token setup is a real task. |
| 36 | Colleague's file: I can see the changes. I am not sure what happens to my own additions. |
| 38 | Apply: volumes stay. Fine. |
| 42 | Disk: I know what holds data and what does not. |
| 46 | Update: I do not touch msb. I am late for my meeting. |

## 10. Findings

1. `[important]` `[doc]` `docs/sandbox/how-to-allow-a-domain.md:28`
   - What happened: the table of registries has PyPI and npm only. A search for `huggingface` in the user documentation and the examples finds nothing. The page says `a package manager can download files from a CDN with another name`, then leaves the reader to find the names by failure.
   - Expected: the hosts of a dataset download, or a statement that they are not known.
   - Fix: add a Hugging Face row with the hosts seen in a real download, or "`huggingface.co`, other hosts not verified".

2. `[important]` `[doc]` `docs/cli/how-to-change-an-environment.md:57`
   - What happened: the steps for a file from another person say only ``In the new file, keep your `name`.`` A colleague's file does not have her `data` volume. After `start`, that volume is `undeclared`, and `la-boiste volume prune` removes `undeclared` volumes with their data. The two facts are on different pages.
   - Expected: a warning to keep her own volumes, mounts and tools.
   - Fix: add "keep your `volumes` and `mounts`: a volume that the new file does not declare becomes `undeclared`, and `volume prune` deletes its data".

3. `[important]` `[doc]` `docs/cli/troubleshooting.md:70`
   - What happened: the cause says ``The item holds the real values of the `secrets` of a sandbox``. The quickstart file declares no secret (`check` prints `Secrets        none`), but the README announces the prompt for this same file. The cause does not explain her case, and there is no action if **Always Allow** does not stop the prompt.
   - Expected: a cause that covers a file with no `secrets`, and a next step.
   - Fix: say if the prompt occurs with no `secrets` (or that this is not known), and add what to do if it comes back after **Always Allow**.

4. `[important]` `[replay-gap]` `docs/sandbox/reference.md:47`
   - What happened: the JupyterLab example is `(not verified)`, and `docs/boiste-library.md` says ``a closed build with `python` is not verified``. This is the main step of her change.
   - Expected: one real build.
   - Fix: run the stage A file on a real Host, and record the result, the duration and the hosts.

5. `[minor]` `[doc]` `docs/cli/how-to-change-an-environment.md:49`
   - What happened: ``In `Boistefile.cue`, add the tool to `tools`.`` The quickstart file has no `tools`, and the step does not give its path. I found `image.from.mise.tools` on the library page.
   - Expected: a line to copy.
   - Fix: add `sandbox: image: from: mise: tools: {python: "3.13", uv: "latest"}` to the step.

6. `[minor]` `[doc]` `docs/sandbox/reference.md:47`
   - What happened: the only JupyterLab information is in a long table cell. No page joins the tool, the start command and the port forward. The documentation does not say if the kernel of a `pipx:` JupyterLab sees the packages of a project.
   - Expected: one short recipe for notebooks.
   - Fix: add a notebook preset to the agent guide or the examples, with the tools, the volume, the start command and `-L 8888:localhost:8888`.

7. `[minor]` `[doc]` `docs/cli/commands.md:393`
   - What happened: `To refuse a change, edit the file.` is only under "With no terminal". In a terminal, one `y` validates all the changes, and "In a terminal" does not say how to accept only one.
   - Expected: the sentence where a terminal user reads.
   - Fix: repeat it under "In a terminal" and in "Apply a Boistefile from another person".

8. `[minor]` `[doc]` `docs/cli/how-to-change-an-environment.md:58`
   - What happened: `plan` compares with the last `start`. If her own change is not applied yet, `plan` mixes it with the change of the colleague. The steps do not say it.
   - Expected: a clean comparison.
   - Fix: add "first apply your own pending changes: `plan` must print `No changes`" before step 1.

9. `[minor]` `[doc]` `docs/cli/how-to-change-an-environment.md:114`
   - What happened: for an update of the CLI alone, the steps start with `check` and never say if the environments must stop first. The msb procedure does say it. In her case msb does not change, so she does not know if an old Daemon that runs is a problem.
   - Expected: one sentence about running environments.
   - Fix: say if `stop` is needed before the new CLI is installed, or that `rebuild` stops the old Daemon.

10. `[minor]` `[doc]` `docs/sandbox/reference.md:158`
    - What happened: the volume table does not say which kind to use for a large dataset.
    - Expected: a default choice.
    - Fix: add "use `dir` for files and datasets, `disk` for container storage" if this is the advice of the maintainer.

11. `[minor]` `[doc]` `README.md:53`
    - What happened: the README says `This section owns the msb` version rule, but line 187 says that Update msb `gives the version rule`, and the rule to install only a tested version is on that other page.
    - Expected: the rule in the section that owns it.
    - Fix: put "install an msb version only when this table lists it as tested" in Compatibility.

12. `[minor]` `[doc]` `docs/cli/how-to-change-an-environment.md:103`
    - What happened: "After a rebuild" does not mention `~/.gitconfig`. The credential helper of incident 3 is lost at the next rebuild, and `git push` fails again.
    - Expected: a reminder where she reads about rebuilds.
    - Fix: add "run the `git config` credential command again" with a link to the token steps.

13. `[important]` `[replay-gap]` `docs/cli/troubleshooting.md:212`
    - What happened: no replay shows the `no answer` state or its fix, and the way out when `stop` fails is `from the code, not tested`.
    - Expected: proof that `stop` works on a Daemon that does not answer.
    - Fix: record `status`, `logs`, `stop` and `start` with a stuck Daemon and with a Daemon of an older version.

## 11. What works well

- The troubleshooting entries: symptom, cause, action, with the exact words of the message. `no answer`, `Connection closed` and the keychain item are each found with one search.
- The table "What you changed / What `start` does" answers "do I lose my data?" at once.
- The `git push` entry names the quickstart file, gives the reason, and gives the command for an existing clone.
- The disk entry separates what holds data from what can be made again.
- The msb rule is firm: do not use `msb update`, install only a tested version, and the order for both updates is one line.
- `check` and `plan` passed at the first try, and the plan shows each host, tool and mount in a readable way.
- "Not verified" is written next to the claim, so I know where I take a risk.
