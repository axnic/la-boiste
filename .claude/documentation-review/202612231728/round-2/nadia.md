# Persona report: Nadia (daily operations), run 202612231728, round 2

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy: yes.** The project instructions file begins with the heading `# Tech Documentation Analysis` (a map of where each fact lives). My context also held auto-memory lines (first line: `- [Assisted-by trailer](feedback-assisted-by-trailer.md) — commits use "Assisted-by:"...`) and notes from the coordinator session. Some of those notes are about incident 1 (the keychain prompt after a recompile) and incident 3 (HTTPS recommended for push, SSH allowed through the agent). I did not use them. For incidents 1 and 3, I found the troubleshooting entries with Ctrl-F on the exact message, so the findability data for these incidents does not depend on the notes.
2. **I read no file outside `<WS>`.** For one precise claim, I read Go code in `<WS>/repo/internal/environment/` (see finding 13). By error, one `tee` command wrote a copy of a doc section to `/tmp/nadia_token_section.txt`. I removed the file at once. I made no other write outside my work folder and this report.

Note: `<WS>/replays/` is empty in this round, so every step of stage B is a replay gap.

## 1. Verdict

"For the errors, Ctrl-F on the troubleshooting page found each message in under a minute, and each fix was clear. Adding JupyterLab and making the update safe took guesswork. Also, I only clicked 'Allow' on the keychain prompt 14 days ago because nobody told me to click 'Always Allow'."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 7 | Stage A passed `check` and `plan` in about 33 min (budget 45), but I had to guess how to install JupyterLab (`"pipx:jupyterlab"`) and which build hosts it needs. |
| Ease | 7 | The troubleshooting page is excellent for Ctrl-F. Stage A facts were spread over 7 pages, and the index has no how-to for "add a tool or a language to the image". |
| Clarity | 7 | The README says that `rebuild` rebuilds the image (so it updates the agent CLIs), but the reference says that the cache can keep the old CLI. The update order for a CLI and msb that are both new is not given. The "What survives" table has no column for a recreated sandbox. |
| Time | 6 | Stage A used 73 % of the budget. The 7 incidents cost about 49 more minutes, in 7 separate sessions. |

**Product confidence: 6/10.** I already use it every day, so the base works. These steps limit the score:

- A closed build with Python from mise is not verified (`docs/verification.md`, Build and image summary). JupyterLab through the mise `pipx:` backend is not documented at all.
- An update of msb with existing data is not tested (`docs/cli/how-to-install.md:119`). My 20 GB dataset is in a volume, and I have no disk space to copy it first.
- The cause of the keychain prompt is "not verified".
- That the Claude Code sign-in survives a rebuild is "Expected, not verified".
- What `stop` does on a Daemon that does not answer is not documented, and no replay shows it.
- This round has no replays, so I saw no real output for any stage B step.

## 3. Reading log

| # | Page | Words of page | Words read | Mode | Minutes |
|---|---|---:|---:|---|---:|
| A1 | README.md | 1494 | 800 | first look + careful (In short, Compatibility, Requirements, Update, Status, Documentation) | 3.5 |
| A2 | docs/README.md | 754 | 754 | skim | 1.7 |
| A3 | search `jupyter`, `python` in docs/examples | – | – | search ×2 | 0.6 |
| A4 | examples/README.md | 760 | 760 | skim (table: "Python with uv" points to the agent guide) | 1.7 |
| A5 | docs/agent-guide.md (#preset-3, #traps) | 2692 | 550 | careful on 2 sections | 2.9 |
| A6 | docs/sandbox/reference.md (#image, #storage, #what-survives) | 3510 | 1050 | careful on tables | 5.1 |
| A7 | search `pipx`/`uv tool`/`pip install`, `tools:` in examples | – | – | search ×2 | 0.6 |
| A8 | docs/boiste-library.md (#build-hosts-mise) | 2528 | 430 | search + careful | 2.7 |
| A9 | docs/sandbox/how-to-allow-a-domain.md | 1155 | 850 | first look + careful (find names, declare) | 3.5 |
| – | **write file, `check`** | | | action | 6.5 |
| A10 | search `browser` | – | – | search | 0.3 |
| A11 | docs/getting-started.md (#step-9) | 2083 | 130 | careful | 1.1 |
| A12 | docs/cli/commands.md (#ssh) | 9578 | 170 | careful | 1.2 |
| – | **`plan`, read the output** | | | action | 1.5 |
| B1 | docs/cli/troubleshooting.md (In short + keychain entry) | 4185 | 440 | skim + search + careful | 1.8 |
| B2 | troubleshooting, search `no answer`, status entry | (same) | 380 | search + careful | 2.0 |
| B3 | troubleshooting, search `Connection closed` | (same) | 90 | search + careful | 0.7 |
| B3 | docs/sandbox/how-to-work-on-a-project.md (In short, token sections) | 1737 | 770 | careful | 3.8 |
| B4 | troubleshooting, search `approve` (no entry) | (same) | – | search | 0.3 |
| B4 | docs/cli/commands.md (In short, table, #plan, #validation-of-changes) | 9578 | 1120 | **return** + careful | 5.3 |
| B5 | docs/README.md | 754 | 150 | **return** (find the change how-to) | 0.7 |
| B5 | docs/cli/how-to-change-an-environment.md | 1192 | 950 | careful | 4.6 |
| B6 | troubleshooting, search `disk`, disk entry | (same) | 150 | **return** + search + careful | 1.5 |
| B6 | docs/cli/commands.md (#volume, #image) | 9578 | 650 | **return** + careful | 3.3 |
| B6 | docs/cli/host-integration.md (#files-of-msb) | 1485 | 480 | first look + careful | 1.9 |
| B7 | README.md (#update, #compatibility) | 1494 | 170 | **return** | 1.2 |
| B7 | docs/cli/how-to-install.md (#update-msb) | 963 | 440 | first look + careful | 1.7 |
| B7 | how-to-change-an-environment.md (#apply-a-change-after-an-update-of-the-cli) | 1192 | 130 | **return** | 1.1 |

**Totals**

| Item | Stage A | Stage B | Total |
|---|---:|---:|---:|
| Reading | 22.4 | 27.8 | 50.2 |
| Searches (0.3 each) | 2.1 (7) | 1.5 (5) | 3.6 |
| Returns (0.5 + reread, already in the rows) | 0 | 6 returns | – |
| Actions (estimated) | 8.0 | 17.5 | 25.5 |
| **Total** | **≈ 33 min** (73 % of 45) | **≈ 49 min** (7 incidents, 2 to 12 min each) | **≈ 82 min** |
| Wait (not in the budget) | – | image rebuild with Python + JupyterLab (not measured: the doc gives 67 s for `claude` only and 14 s for a cached rebuild), msb install, CLI download, re-download of a 20 GB dataset | – |

- Time to the first concrete result (`check` passes): about 29 min, after 7 different pages (max 10).
- Different pages: 9 in stage A, 14 in all.
- Returns: 6 (commands.md ×2, README, docs/README, troubleshooting, how-to-change).

**Path**

README → docs/README → examples/README → agent-guide#preset-3 → sandbox/reference#image, #storage → boiste-library#build-hosts-mise → how-to-allow-a-domain → (`check` passes) → getting-started#step-9 → commands#ssh → (`plan`) → troubleshooting (keychain, no answer, Connection closed) → how-to-work-on-a-project#give-a-token → commands#validation-of-changes (return: I had seen commands.md for `-L`) → docs/README (return: to find "change an environment") → how-to-change-an-environment → troubleshooting#disk (return) → commands#volume, #image (return) → host-integration#files-of-msb → README#update (return) → how-to-install#update-msb → how-to-change#apply-a-change-after-an-update-of-the-cli (return: the README links there).

Reasons for the returns: the fact was scattered (update: README, how-to-install, how-to-change), or the page is the reference for a second command (commands.md).

**Hidden critical information, and information found too late**

- "Click **Always Allow**" (troubleshooting:71) is only on the troubleshooting page. Step 5 of the tutorial and step 4 of the README quick start say nothing about the keychain prompt. I found it 14 days too late, which is why incident 1 exists.
- "a `rebuild` can keep an older version of an agent CLI. La boiste has no option to build with no cache" is in a row of the reference Image table (reference.md:48). README#update, the only page that I read for an update, says "`la-boiste rebuild` builds the image again".
- A file outside a volume is lost when the sandbox is recreated (not only rebuilt). I found this in how-to-change-an-environment.md:9 and commands.md#change-of-the-configuration, but not in the "What survives" table (reference.md:228), which I read in stage A. So I thought that my `~/.gitconfig` helper survives a network change.
- Guidance on a file from another person ("Read a file that you did not write before you start it") is in security-model.md, an explanation page that I do not read. commands.md#validation-of-changes was enough for my need.

## 4. Assistant moments

| Minute | Page | Reason | Exact request |
|---|---|---|---|
| ≈ 16 | docs/sandbox/reference.md#image, after a search for `pipx`, `uv tool` and `pip install` found no hit | No page says how to install a Python package tool (JupyterLab) in the managed image, or whether to install it in a volume instead. I guessed `"pipx:jupyterlab"` and continued, but I was not sure. | ``My la boiste sandbox (repository in the current folder) has problems: `la-boiste status` shows registry, ssh-agent and mcp with "no answer", and macOS asks for my keychain password at each start. Also, add JupyterLab on port 8888 (I want to open it in the browser of my Mac) and a volume for a dataset of 20 GB to my Boistefile (it is examples/quickstart/Boistefile.cue). Tell me how to apply the change without losing my data.`` |

Risks for an assistant:

- **JupyterLab.** Nothing documents the name of a non-registry mise tool. An assistant can write `jupyterlab: "latest"` (not a mise tool name). `check` accepts any key, so the failure comes only at the build.
- **Copy of the token example.** The example of how-to-work-on-a-project.md:77 sets a whole new `allowOutbound` list. An assistant that copies it as it is removes the `huggingface.co` and PyPI rules.
- **The port.** The port for JupyterLab is not a field of the Boistefile, but the persona request reads as if it were. The agent guide has no row for "open a server of the sandbox in the browser". An assistant can look for a `ports` field.
- **Status services.** The quickstart file does not use the registry, the SSH agent filter or MCP. So by the docs, its `status` cannot list these three services. An assistant can loop on "why are these services there?" instead of applying stop and start.

## 5. Stage A: success

File: `<WS>/work/nadia/Boistefile.cue` (the quickstart file plus my changes):

- `volumes.data: {kind: "dir"}`, mounted at `/home/agent/data`.
- `image: from: mise: tools: {python: "3.12", uv: "latest", "pipx:jupyterlab": "latest"}`.
- `allowOutbound`: the quickstart rules plus `(boiste.#OnPort & {#port: 443, #hosts: ["pypi.org", "files.pythonhosted.org", "huggingface.co"]}).out`.
- Build list: `boiste.mise.base`, `boiste.mise.tools`, `boiste.mise.npm`, plus `pypi.org:443` and `files.pythonhosted.org:443`.
- Browser access: not a field. It is `la-boiste ssh quickstart -L 8888:localhost:8888` (commands.md#ssh, getting-started step 9).

`check`: `Result: 8 passed, 1 skipped. quickstart is ready: la-boiste start`. The Image line is `sandbox: managed (claude), tools: pipx:jupyterlab, python, uv`.

`plan`: `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.` (everything is new, because this Host has no `quickstart` state). The plan shows:

- 3 volumes, with `data` mounted writable.
- The tools map, with `"pipx:jupyterlab" = "latest"`.
- `allow_outbound` with `huggingface.co:443`, `pypi.org:443` and `files.pythonhosted.org:443`.
- `build_allow_outbound` with the two PyPI hosts.

What I guessed:

1. `"pipx:jupyterlab"` as a `tools` key. The mise `pipx:` backend is not in the docs.
2. That JupyterLab needs `pypi.org` and `files.pythonhosted.org` at build time. boiste-library.md:374 says only "A tool from a different source needs its own hosts".
3. `dir` rather than `disk` for 20 GB of data. The reference says `dir` = "Size of the folder" and `disk` = fixed capacity, so `dir` looked right. The docs do not say where a `dir` volume lives on the Mac.
4. That `huggingface.co:443` alone is not enough (the files come from a CDN). The doc tells me to add each name from the errors, which is honest. But each new name means a `start` that recreates the sandbox.

## 6. Stage B: commands in order

No replays exist in this round. The status of each step is from `docs/verification.md`.

**Incident 1: keychain prompt.**

- Commands: `la-boiste start`, then click **Always Allow** in the macOS dialog.
- Doc: troubleshooting:67-72. The cause is marked "not verified": a new code signature for each binary. **Allow** gives one access only.
- Replay: gap. verification.md has no row for this statement.

**Incident 2: services with "no answer".**

- Commands: `la-boiste logs`, then `la-boiste stop`, then `la-boiste start`, then `la-boiste status`.
- Doc: troubleshooting:209 says "It is stuck, or it is a Daemon of an older version of la boiste, with no control socket".
- Replay: gap. Verification: none for this symptom.

**Incident 3: `git push` over SSH fails with `Connection closed`.**

- Commands, on the Mac:
  1. Make a fine-grained token on GitHub.
  2. `mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste`
  3. `pbpaste > ~/.config/la-boiste/github-token && chmod 600 ~/.config/la-boiste/github-token`
  4. Add `secrets: GH_TOKEN: {from: file: "~/.config/la-boiste/github-token", sendTo: ["github.com"]}` to `sandbox` and merge it with my own `allowOutbound`.
  5. `la-boiste check`, then `la-boiste plan`, then `la-boiste start` (I combined this with incident 5).
- Commands, in the sandbox:
  1. `git config --global credential.https://github.com.helper '!f() { echo username=me; echo "password=$GH_TOKEN"; }; f'`
  2. `git remote set-url origin https://github.com/<me>/<project>.git` (a guess: no page gives it).
  3. `git push`
- Doc: troubleshooting:214-218 and how-to-work-on-a-project#give-a-token-for-a-private-repository-and-a-push.
- Replay: gap. Verification: a push over HTTPS with a placeholder token is verified (with a broad token; a fine-grained token is not verified).

**Incident 4: a new version of the Boistefile from a colleague.**

- Commands:
  1. `diff Boistefile.cue ~/Downloads/Boistefile.cue`.
  2. `cp Boistefile.cue Boistefile.cue.mine`.
  3. Copy the file of the colleague over mine, in the same folder. I did not use `-c` from another folder: commands.md#start says that `start` refuses a second file with the same `name`.
  4. `la-boiste check`, then `la-boiste plan`.
  5. `la-boiste start`, read the change blocks, then answer `y` to `Validate N change(s) and N build(s)? [y/N]`.
- Doc: commands.md#plan, #validation-of-changes. The validation is "one for each section: images, volumes, network, values", with one y/N for all of them in a terminal. So "approve only the domain" means that the plan must show only the network change. Otherwise, I must edit the file.
- Replay: gap. Verification: "a network change" approval is verified; "`plan --all` on a started environment" is not verified.

**Incident 5: apply stage A with no data loss.**

- Commands:
  1. `la-boiste ssh quickstart -- sh -c 'du -sh ~/* ~/.[a-z]*'` to find what is outside `~/work` and `~/.claude` (a guess: no page says how to find files outside the volumes).
  2. `la-boiste ssh quickstart -- sh -c 'mv ~/notebooks ~/work/'` if needed (a guess).
  3. `la-boiste check`, then `la-boiste plan`.
  4. `la-boiste start`, then answer `y`.
  5. `la-boiste status`.
  6. Download the dataset into `~/data`.
  7. Set the git credential helper again.
  8. `la-boiste ssh quickstart -L 8888:localhost:8888`, then `jupyter lab --no-browser --port 8888` in the sandbox.
- Doc: how-to-change-an-environment.md, "Which command applies the change" (image change: "Rebuilds the stale images and creates a new sandbox"), and "After a rebuild".
- Replay: gap. Verification: "A closed build with Python from mise ... not verified". The `-L` port forward is verified with `python -m http.server`.

**Incident 6: the disk of the Mac is almost full.**

- Commands: `du -sh ~/.microsandbox`, `la-boiste volume ls`, `la-boiste image ls`, `la-boiste image prune`, `la-boiste volume prune` (it asks first; it removes only `undeclared`/`orphan` volumes), and `msb remove --force lb-builder`.
- Doc: troubleshooting:122-129, commands.md#volume, #image, host-integration.md#files-of-msb.
- Replay: gap. Verification: none found for prune or for the builder removal.

**Incident 7: new la boiste release and new msb 0.8.x.**

My order, deduced from three pages (no page gives it):

1. Read Compatibility of the new release.
2. `la-boiste list`, then `la-boiste stop quickstart`, then `msb stop lb-builder`.
3. Copy the data of the volumes. I cannot: the disk is full.
4. `curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.<n>`, then `msb --version`. I do this only if the new Compatibility table names this version, because "Other msb 0.8.x" is "Targeted, not tested".
5. Install the new `la-boiste` (README Install step 3).
6. **Always Allow** on the keychain prompt.
7. `la-boiste check`, then `la-boiste plan`, then `la-boiste rebuild`, then `la-boiste status`.

- Doc: README#update, how-to-install.md#update-msb, how-to-change#apply-a-change-after-an-update-of-the-cli.
- Replay: gap. Verification: "Not tested: an update of msb with existing data".

## 7. Replay gaps

| # | Command | Situation | What I need to see |
|---|---|---|---|
| 1 | `la-boiste start` | macOS, first start of a new binary | The macOS dialog (exact text, item name, buttons). After **Always Allow**, no prompt at the next `start` and none from the Daemon retries. After **Allow**, a prompt at each `start`. Whether `msb` itself asks after an msb update. |
| 2 | `la-boiste status` | Daemon stuck, or Daemon of an older version | The exact `✗ Service … no answer` lines and the verdict line. The `la-boiste logs` lines that tell the cause. That `stop` works on a Daemon that does not answer, and how long it takes. |
| 3 | `git push` (in the sandbox) | quickstart file, remote `git@github.com:` | The exact error (`Connection closed …`). Then the HTTPS push after `git remote set-url` with the token helper. |
| 4 | `la-boiste plan`, then `start` | started environment, a file that adds one domain | The `~ sandbox` block with only the added rule, the `# (N unchanged …)` lines, and `Validate 1 change(s) and 0 build(s)? [y/N]`. |
| 5 | `la-boiste plan` | started environment, a file that removes a volume | What the `volume.<name>` block says (`will be destroyed`?) while the volume is kept as `undeclared`. |
| 6 | `la-boiste start` | quickstart started, then stage A change (tools python/uv/`pipx:jupyterlab`, new `dir` volume, new rules) | `Updating`, the build lines and the duration, `Sandbox Removed` with the reason, `Volume data Created`, and that `~/work` and `~/.claude` are kept. Whether `pipx:jupyterlab` builds with PyPI in the closed build list. |
| 7 | `la-boiste ssh quickstart -L 8888:localhost:8888` + `jupyter lab --no-browser --port 8888` | after 6 | JupyterLab opens in the browser of the Mac at `localhost:8888` (token URL). |
| 8 | `la-boiste volume ls`, `volume prune`, `image ls`, `image prune`, `msb remove --force lb-builder`, `du -sh ~/.microsandbox` | Host with several builds | The outputs and the reclaimed space, and that the next build recreates the builder. |
| 9 | msb install `--version 0.8.<n>` over 0.8.5 | environments stopped, volumes with data | `msb --version`, `la-boiste check`, then a `start` with the volumes intact. |
| 10 | `la-boiste rebuild` | after a CLI update, Claude Code has a new npm version | Whether the agent CLI version changes, or stays from the cache. |

## 8. Answers to the questions of the persona file

**1. Per incident**

| Incident | Solved | Minutes | Pages opened | Fix | Cause explained |
|---|---|---:|---|---|---|
| 1 Keychain | Yes | 2.3 | troubleshooting | Click **Always Allow** at the next `start`. This is needed again after each update of la boiste. | Yes, but marked "not verified". It does not say what the msb item holds. |
| 2 "no answer" | Yes (if stop/start works) | 3.5 | troubleshooting | `la-boiste logs`, then `stop`, then `start` | Yes: Daemon stuck, or an older Daemon with no control socket. What to look for in the logs is not said. Note: by commands.md:483 and the code, these three services are not listed for a quickstart file. |
| 3 SSH push | Yes, partly | 12.5 | troubleshooting, how-to-work-on-a-project | Push over HTTPS with a fine-grained token in `secrets` and the credential helper. `git remote set-url` is not in the docs. | Yes: the quickstart opens GitHub on 443 only, and SSH needs `:22` (strict mode off) and a registered key. |
| 4 Colleague's change | Yes | 7.6 | commands | diff, replace the file in place, `plan`, `start`, then `y`. | Yes. Approval covers all the shown changes together. To approve "only that", the plan must show only that change. |
| 5 Apply with no loss | Partly | 9.3 | docs/README, how-to-change-an-environment | Move everything into `~/work` first, then `start`, then move the dataset to `~/data`, then set the git helper again. | Yes for "what is lost". There is no help to find what is outside the volumes, or where to copy 20 GB. |
| 6 Disk | Yes | 8.7 | troubleshooting, commands, host-integration | `image prune`, `msb remove --force lb-builder`, then `volume prune` after I read `volume ls`. | Mostly. The location of `dir` volumes and of the old sandboxes is not given. Snapshots are mentioned with no way to remove them. |
| 7 Update | Partly | 5.2 | README, how-to-install, how-to-change | Stop, msb (only if the new Compatibility table names it), CLI, keychain, check, plan, rebuild. | The order is not given. "Copy the data of a volume" is not possible for a 20 GB volume on a full disk. It is not clear whether `rebuild` updates Claude Code. |

**2. Which incident makes her stop using la boiste, and why**

Incident 7, together with incident 6. The msb update is "not tested with existing data", and the docs tell her to copy her volumes first. Her disk is almost full and the dataset is 20 GB, so she cannot copy it. She stays on msb 0.8.5 and on her current la boiste version, and she stops updating. That is not "stop using", but it is the point where she no longer trusts the upgrade path. Nothing else blocks her: each error message was on the troubleshooting page.

## 9. Journal

| Min | What I do | Blocks or reassures |
|---:|---|---|
| 0 | Open README, read In short, Update, Documentation | Reassures: short "In short" block, clear section list. |
| 4 | docs/README index, look for "add a tool" | Blocks a little: there is no how-to for tools. "change an environment" is about applying, not writing. |
| 7 | Search `jupyter`: 0 hits. Search `python`: examples table → "Python with uv (a preset)" | Reassures: there is a Python example. Surprise: it lives in a guide "For an AI agent". |
| 9 | Agent guide preset 3: `tools: {python: "3.13", uv: "latest"}` + build lists | Reassures: a copyable block. |
| 12 | Reference Image table: `tools` versions; search `pipx`: nothing | Blocks: how do I get JupyterLab? |
| 16 | Decide to guess `"pipx:jupyterlab"`. Assistant moment noted. | Frustration: I know pip, not mise backends. |
| 17 | boiste-library build hosts: "A tool from a different source needs its own hosts" | Partial: so I add PyPI to the build list (a guess). |
| 20 | Storage, What survives: named volume survives a rebuild. `dir` vs `disk`. | Reassures: clear table. |
| 23 | how-to-allow-a-domain: `#OnPort`, subdomains not covered, `start` recreates the sandbox | Reassures. Worry: each new HF CDN name = a sandbox recreate. |
| 29 | Write the file, `check` passes | Reassures: clear output. |
| 30 | Search `browser`: commands#ssh `-L` and tutorial step 9 | Reassures: verified, and the port is not a field. |
| 33 | `plan`: rules, volume and tools as wanted | Stage A done. |
| — | Incident 1: Ctrl-F `keychain`, entry found at once | Reassures. Annoyed: the tutorial did not tell me to click Always Allow. |
| — | Incident 2: Ctrl-F `no answer` | Reassures: one clear action. Doubt: my file uses none of these services. |
| — | Incident 3: Ctrl-F `Connection closed`: the cause names my quickstart file | Very good. Then a long how-to for the token, with no "change your remote URL" step. |
| — | Incident 4: no troubleshooting entry, so commands.md "I want to…" table → plan, validation | Good table. Long page, but the anchors work. |
| — | Incident 5: how-to-change: table of what `start` does | Reassures. "Copy anything that you need": copy where? |
| — | Incident 6: Ctrl-F `disk` → list of items with commands | Reassures. Heading is about a failing build, not "free disk space". |
| — | Incident 7: README Update → how-to-install Update msb → "Not tested … Copy the data of a volume" | Blocks: no order, no way to copy 20 GB, and is a new 0.8.x OK or not? |

## 10. Findings

1. `[severity: important]` `[type: doc]` docs/getting-started.md:129 and README.md:139 (Quick start step 4)
   - What happened: neither page mentions the macOS keychain prompt at the first `start`. The fix, "click **Always Allow**", is only at docs/cli/troubleshooting.md:71. Nadia clicked "Allow" 14 days ago, so incident 1 comes from the onboarding path.
   - Expected: the start step warns about the prompt and says which button to click.
   - Fix: in tutorial step 5 and in Quick start step 4, add one sentence: "macOS asks for the keychain password for `dev.microsandbox.managed-secret`: click **Always Allow** (see troubleshooting)."

2. `[severity: important]` `[type: doc]` README.md:183 vs docs/sandbox/reference.md:48
   - What happened: README Update says "The agent CLIs are not pinned. `la-boiste rebuild` builds the image again." The reference says "So a `rebuild` can keep an older version of an agent CLI. La boiste has no option to build with no cache." A reader of the Update section thinks that `rebuild` updates Claude Code.
   - Expected: the Update section says whether `rebuild` gets the new agent CLI, and what to do if it does not (for example `msb remove --force lb-builder`, if that clears the cache).
   - Fix: in README#update, replace the image line with the cache fact and the action that gets a new agent CLI.

3. `[severity: important]` `[type: doc]` README.md:179-182 and docs/cli/how-to-install.md:106-119
   - What happened: when a new CLI and a new msb are both out, no page gives the order. "install a version of [Compatibility](#compatibility)" does not say whether a new 0.8.x, which is "Targeted, not tested", counts. Nadia does not know if she must wait for a release that names it.
   - Expected: one ordered list for "both are new", and the rule "install an msb version only when the Compatibility table of your la boiste release lists it as tested".
   - Fix: add a short ordered list to README#update: stop, msb, CLI, Always Allow, check, plan, rebuild. State the rule for the msb version.

4. `[severity: important]` `[type: doc]` docs/cli/how-to-install.md:119, docs/cli/how-to-change-an-environment.md:9, 4
   - What happened: three steps say to copy data, with no way and no destination given: "Copy the data of a volume that you must keep before the update", "Copy anything that you need", and "Copy the data of your volumes that you cannot get back". The only copy method is `tar` over ssh, in commands.md#code-in-and-out-with-no-forge, "for code". For a 20 GB dataset on a full disk, Nadia cannot follow these steps.
   - Expected: a short how-to with `tar` over the `ssh_config` (volume → Host) and the space it needs, or a note that a file outside a volume can be moved into a declared volume (`mv` in the sandbox) before a recreate.
   - Fix: add a "Copy the data of a volume to the Host" section in how-to-change-an-environment.md and link it from the three places.

5. `[severity: important]` `[type: doc]` docs/README.md (How-to guides) and docs/sandbox/reference.md:47
   - What happened: no how-to explains how to add a language or a tool to the image. The only Python example is "a preset" inside docs/agent-guide.md (for an AI agent). Nothing says how to install a Python package tool such as JupyterLab: the mise backend syntax (`"pipx:jupyterlab"`), or "install it with uv in a volume". `check` accepts any key, so an error shows only at the build.
   - Expected: a how-to, or a row in the reference, on `tools` keys (the mise tool names and backends) and on where a tool installed with `pip`/`uv tool` must live to survive a rebuild.
   - Fix: add a short "How to add tools to the image" how-to with a Python + uv + JupyterLab example and the build hosts that it needs.

6. `[severity: minor]` `[type: doc]` docs/sandbox/reference.md:228-238 ("What survives")
   - What happened: the table has the columns "Stop, then start", "Rebuild" and "Sandbox removed", but no column for a sandbox that `start` recreates after a network, mount or resource change. That case is in how-to-change-an-environment.md:9 and commands.md#change-of-the-configuration only.
   - Expected: "Recreated by `start`" in the same table.
   - Fix: add a "Recreated (config change)" column, with the same values as "Rebuild" for the root file system.

7. `[severity: minor]` `[type: doc]` docs/sandbox/how-to-work-on-a-project.md:112
   - What happened: "The file `~/.gitconfig` is not in a volume, so run this command again after a rebuild." A `start` that recreates the sandbox (for example a new rule for huggingface.co) also loses it.
   - Expected: "after a rebuild or a recreated sandbox".
   - Fix: change to "run this command again after each `start` that rebuilds or recreates the sandbox".

8. `[severity: minor]` `[type: doc]` docs/cli/troubleshooting.md:216-218
   - What happened: the action is "push over HTTPS with a token". The linked how-to only shows `git clone https://…`. A user with an existing `git@github.com:` clone must guess `git remote set-url`.
   - Expected: the command for an existing clone.
   - Fix: add "For an existing clone: `git remote set-url origin https://github.com/<owner>/<project>.git`."

9. `[severity: minor]` `[type: doc]` docs/sandbox/how-to-work-on-a-project.md:77
   - What happened: the example sets a whole `allowOutbound: list.Concat([boiste.claude.outbounds, ["github.com:443", "api.github.com:443"], boiste.mise.npm])`. A reader (or an assistant) who copies it over a changed file loses the rules of that file (here huggingface.co and PyPI).
   - Expected: a note that only the `secrets` and `git` blocks are new.
   - Fix: add "Keep your own `allowOutbound`: only `secrets` and `git` are new in this block."

10. `[severity: minor]` `[type: doc]` docs/cli/troubleshooting.md:122 (heading)
    - What happened: the only disk-space entry is titled "A build fails with an error that does not name the disk". A user whose disk is almost full, with nothing failing yet, finds it only through the "full disk" link in the In short block.
    - Expected: a heading for the symptom "The disk of the Host is full, or what can I remove".
    - Fix: rename it "The disk of the Host is full, or a build fails with an error that does not name the disk".

11. `[severity: minor]` `[type: doc]` docs/sandbox/reference.md:311-316 and docs/cli/host-integration.md:48-56
    - What happened: the msb data table gives the location of a named `disk` volume and of owned volumes, but not of a `dir` volume, which holds Nadia's 20 GB. "msb keeps the snapshots" comes with no way to see or remove them. The old sandboxes are not in the troubleshooting list of items that take space.
    - Expected: the location of each big item and whether la boiste or msb can remove it.
    - Fix: add rows for `dir` volumes, sandboxes and snapshots, each with its removal command or "no command".

12. `[severity: minor]` `[type: doc]` docs/cli/how-to-change-an-environment.md:100
    - What happened: "4. If the environment runs, run `la-boiste stop` then `la-boiste start` (or `rebuild` in step 3), so that the Daemon has the new version." The parenthesis can mean "or run rebuild instead" or "rebuild in step 3 already did it".
    - Expected: one reading only.
    - Fix: "If you ran `rebuild` in step 3, the Daemon already has the new version. Otherwise run `la-boiste stop`, then `la-boiste start`."

13. `[severity: minor]` `[type: doc]` docs/cli/troubleshooting.md:209 with docs/cli/commands.md:483
    - What happened: commands.md says "A service is listed only when the configuration needs it". I checked this one claim in the code: it is true (internal/environment/daemon.go:65-80 lists `registry` only for a registry need, `ssh-agent` only with `git.sign`, and `mcp` only with MCP servers). So a quickstart file never shows these three lines. The troubleshooting entry does not tell the reader which configuration produces which service line. A user who sees lines for services that their file does not use has no explanation, and can think it is another environment.
    - Expected: the entry says that the three lines appear only when the file uses a registry, a signing key or MCP servers, and that `status <name>` shows one environment.
    - Fix: add to the entry: "Each line appears only if the file uses it: `registry` (container engine or registries), `ssh-agent` (`git.sign`), `mcp` (MCP servers)."

14. `[severity: minor]` `[type: doc]` docs/cli/troubleshooting.md:209
    - What happened: "Action: run `la-boiste logs`, then `la-boiste stop` and `la-boiste start`." It does not say what to look for in the logs. It does not say what to do if `stop` hangs or fails on a stuck Daemon, or if the problem comes back.
    - Expected: one line on the log lines that show the cause, and a next step if it repeats (bug report section).
    - Fix: add "If it comes back, attach the files of [What to attach to a bug report](#what-to-attach-to-a-bug-report)."

15. `[severity: minor]` `[type: doc]` docs/cli/troubleshooting.md:70 and docs/verification.md
    - What happened: the cause is "(not verified)", but verification.md has no row for it, although verification.md says it gives "the verification status of each statement about tests".
    - Expected: a row with "To verify".
    - Fix: add a verification row: "Keychain prompt after each new binary; Always Allow stops it. Not verified. To verify: install two builds and start each twice."

16. `[severity: minor]` `[type: doc]` docs/cli/commands.md:188 vs docs/sandbox/reference.md:170
    - What happened: plan blocks say "`will be destroyed`" for a removed resource, while a volume removed from the file is kept as `undeclared`. No page says what `plan` shows for a volume that leaves the file. A file from a colleague without my `data` volume can make it `undeclared`, and a later `volume prune` removes 20 GB.
    - Expected: a plain statement of the plan line for a removed volume, and that `volume prune` will then remove it.
    - Fix: in commands.md#plan, add "A volume that leaves the file is not destroyed: it becomes `undeclared` (see `volume prune`)", and adjust the comment if needed.

17. `[severity: important]` `[type: replay-gap]` Stage B, all steps
    - What happened: `<WS>/replays/` is empty this round.
    - Expected: replays of the stage B steps in section 7, mainly the stage A change with `pipx:jupyterlab` in a closed build, `status` with "no answer", and the msb update over existing data.
    - Fix: record the replay gaps of section 7.

18. `[severity: minor]` `[type: maintainer-decision]` docs/cli/how-to-install.md:119
    - What happened: the msb update with existing data is "Not tested". The advice to copy volumes first does not scale for a data user.
    - Expected: a tested update path, or an explicit "keep msb 0.8.5 until a release lists the new version".
    - Fix: decide whether to test an msb update with existing volumes, or to advise staying on the tested version.

## 11. What works well

- **Troubleshooting with Ctrl-F.** Each exact message (`dev.microsandbox.managed-secret`, `no answer`, `Connection closed`) is in a symptom line, with a cause and an action. The "In short" block links the common problems. Keep the "Symptom / Cause / Action" form.
- **The SSH push entry.** It names the quickstart file and the strict mode trade-off. It is the exact cause for her file.
- **how-to-change-an-environment.md, "Which command applies the change".** The table (what you changed → what `start` does) is the best part for daily operations.
- **commands.md "I want to…" table.** It made a 9 600-word page usable: "Open a server of the sandbox in the browser of the Host → ssh".
- **`check` and `plan` outputs.** They are clear and they show the tools, volumes and rules exactly. The `Validate N change(s)…` text is quoted in the docs.
- **Honest status.** "Not tested", "not verified" and "Expected, not verified" are clear and in place: the msb update, a closed build with Python, the sign-in after a rebuild.
- **The disk entry** lists each item with its command and its cost ("takes about 1 minute more").
- **The volume-kind change** (refuse, then the exact 4 steps) is precise and the same on every page.
