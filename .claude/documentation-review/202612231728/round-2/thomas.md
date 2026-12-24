# Persona report: Thomas (onboarding), round 2, run 202612231728

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy: yes.** The project instructions loaded into my context start with the heading `# Tech Documentation Analysis`, which is a map of where each fact lives. Memory notes of the maintainer were also there (first line: `- [Assisted-by trailer](feedback-assisted-by-trailer.md)`), and so was coordinator background that names a macOS keychain prompt (`dev.microsandbox.managed-secret`) at `start`. I did not use the fact map. The keychain finding (F1) comes from `docs/cli/troubleshooting.md`, which a reader can reach from the tutorial. The background still made me look for it, so treat the findability of F1 as possibly helped by that context.
2. **Files read outside `<WS>`: no.** I read only `<WS>/agents/persona.md`, `<WS>/personas/thomas.md`, files under `<WS>/repo/`, and my own work folder. I ran `<WS>/bin/lb` only with `--version`, `--help`, `check` and `plan`.

**Note to the orchestrator:** `<WS>/replays/` is **empty** (0 files, `grep -H '^| Command' replays/*.md` matches nothing). So every stage B step below is a replay gap. I checked each one against `docs/verification.md`.

## 1. Verdict

"I had a valid file and a plan that showed what I wanted in about 20 minutes, with only three pages. The tutorial is the right path for me. But the whole Saturday flow takes me about 45 minutes, not 30. macOS asks for my password at `start` and the tutorial does not warn me. And I am not sure that checking out the agent's branch to 'read' it is safe."

## 2. Scores

**Doc score: 8/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 9 | Stage A done at about minute 21, with 3 pages (budget 30, max 5 pages). The file of the tutorial passed `check` on the first try. The `check` and `plan` output matched the tutorial exactly. |
| Ease | 8 | One clear path: README Install, then the Quick start link "follow the tutorial instead", then numbered steps. Detours: the 8 GB link does not answer the 8 GB question, and the keychain prompt is only in troubleshooting. |
| Clarity | 8 | The commands copy as they are and the names are the same on all pages. The review step (step 10) is weaker than the security model on the files that run code. The In short of the README has jargon ("placeholder", "declared host sends the header back", "ADE"). |
| Time | 7 | Stage A fits the budget. The full scenario costs me about 46 min of reading and actions, plus about 8 to 13 min of waiting. The tutorial says "about 30 minutes". The budget runs out during step 7. |

**Product confidence: 6/10.** "Do I use it this week for my website?" Probably yes, carefully. These steps limit it:

- No replay exists for any step: install, first `start`, keychain prompt, sign-in, `npm install`, `npm run dev`, push/fetch, `stop`.
- 8 GB Mac: "not tested" (README Requirements).
- Keychain prompt: its cause is marked "(not verified)" in troubleshooting.
- `npm install` in the sandbox (runtime, through the filter) has no row in `docs/verification.md`.
- Port forward: verified with `python -m http.server --bind 127.0.0.1` and `-L 18080:127.0.0.1:8000`, not with a Node dev server and `-L 5173:localhost:5173` as the tutorial does.
- The sign-in that stays after a new `la-boiste ssh`: not verified (the tutorial says so).
- The install from the release archive and the msb install script: no row in `verification.md`.
- README Status: "pre-1.0", "largely vibe-coded", one Mac tested.

## 3. Reading log, totals, path

| # | Page | Words of page | Words read | Mode | Minutes |
|---|---|---:|---:|---|---:|
| 1 | README.md (In short → Install) | 1 494 | 565 | careful | 3.14 |
| 2 | docs/sandbox/reference.md#budget-of-the-host (from Requirements "A Mac with 8 GB is not tested") | 3 510 | 134 + 215 | careful (Budget) + skim (Measures) | 0.5 + 1.17 |
| 3 | README.md (back to Install) | 1 494 | ~113 | return | 1.13 |
| 4 | README.md Quick start | – | 197 | skim | 0.39 |
| 5 | README.md What it protects | – | 370 | skim | 0.74 |
| 6 | docs/getting-started.md In short → Step 3 | 2 083 | 796 | careful | 0.5 + 4.42 |
| 7 | docs/getting-started.md Step 4 | – | 142 | careful | 0.79 |
| — | **Stage A ends here** | | | | |
| 8 | docs/getting-started.md Steps 5–6 | – | 286 | careful | 1.59 |
| 9 | getting-started.md: Ctrl-F "keychain" (0 hits), scroll to "If something fails" | – | – | search | 0.3 |
| 10 | docs/cli/troubleshooting.md In short + keychain entry | 4 185 | 232 + 113 | skim + careful | 0.5 + 0.46 + 0.63 |
| 11 | docs/getting-started.md (back to step 5) | – | ~30 | return | 0.67 |
| 12 | docs/getting-started.md Steps 7–9 | – | 474 | careful | 2.63 |
| 13 | docs/getting-started.md Steps 10–end | – | 385 | careful | 2.14 |

Actions (estimated):

- Stage A: msb + PATH + archive + shasum + versions, 4.0. Step 1, 0.3. Paste the heredoc and change the name and email, 2.5. `check` and compare, 0.5. `plan` and find the part, 0.7. Total **8.0**.
- Stage B: `start` + `y`, 0.5. Keychain dialog, 0.5. Step 6, 3.0. Step 7 (GitHub Desktop), 2.0. Step 8, 4.0. Step 9, 2.0. Step 10, 4.0. `stop`, 0.5. Total **16.5**.

**Totals**

| Item | Stage A | Stage B | All |
|---|---:|---:|---:|
| Reading | 10.65 | 7.45 | 18.1 |
| Searches | 0 | 0.3 | 0.3 |
| Page changes | 1.0 | 0.5 | 1.5 |
| Returns | 1.13 | 0.67 | 1.8 |
| Actions | 8.0 | 16.5 | 24.5 |
| **Total** | **20.8** | **25.4** | **46.2** (budget 30) |

- Time to the first concrete result (`check` passes): **about 19.3 min**.
- Pages before the first result: **3** (README, reference.md, getting-started.md). Different pages in all: **4**. Returns: **2**.
- Wait time (apart): downloads about 1 min. First build: the tutorial says only "some minutes"; reference#measures gives 67 s for the `claude` image build, plus the builder and BuildKit download, so I estimate 3 to 6 min. `npm install` about 1 min. Claude Code work 2 to 5 min. **About 8 to 13 min.**
- The budget runs out at about minute 31, during step 7.

**Path**

1. README (Install).
2. reference.md#budget-of-the-host, from the 8 GB sentence.
3. Return to README. Reason: the link did not say if 8 GB works, so I go back to resume Install.
4. README Quick start, which sends me to the tutorial, and a skim of What it protects.
5. getting-started.md, steps 1 to 6.
6. troubleshooting.md, for the keychain dialog during `start`.
7. Return to getting-started.md. Reason: resume step 5 after the detour.
8. getting-started.md, steps 7 to 11.

**Hidden critical information, or information found too late**

- **The keychain password dialog at `start`.** It is only in `docs/cli/troubleshooting.md:67-72`. The tutorial's step 5 does not mention it. I found it after the dialog appeared.
- **The 8 GB advice.** It is in `getting-started.md:131` (step 5), not in the section that the README's 8 GB sentence links to. I found it after the start of the install.
- **The files that run code on the Mac** (`.vscode/tasks.json`, `.envrc`, mise configuration). They are only in `security-model.md:95`, and Thomas never reads the security model. Step 10 warns only about `package.json`.
- **TextEdit smart quotes.** No page mentions them. The CLI catches them (see F5).

## 4. Assistant moments

- Stage A: none. I was never blocked. The tutorial file worked as it is.
- Optional moment at **minute ~31, getting-started.md step 7/8**. Reason: the budget is used up, and the next steps have long `GIT_SSH_COMMAND=...` lines with a path that he must edit. He is not blocked. He is tired and could hand over the rest. The exact request:

  ```text
  I have a small website (HTML, CSS, JavaScript, with npm) in a folder on my Mac. I want to use Claude Code on it, but it must not touch my other files. I found the project "la boiste", in the repository of the current folder. Help me set it up: tell me what to install, write the configuration file that I need, and tell me what to type, in order. I am not a developer.
  ```

- **Risk for an assistant:** `llms.txt` sends assistants to `docs/agent-guide.md` first, not to the tutorial. The "Need" table of the agent guide has a Python/uv row with the hosts that the sandbox needs while it runs, but no Node/npm row. `boiste.mise.npm` is listed only as "build list when the image installs an agent CLI" (`agent-guide.md:118`). An assistant can then write a Boistefile with no `registry.npmjs.org` in `sandbox.allowOutbound`, and `npm install` fails in the sandbox (see F3).

## 5. Stage A: success

Files written:

- `<WS>/work/thomas/first-sandbox/Boistefile.cue`: the heredoc of getting-started.md step 2, with the name and email changed. No other change.
- `<WS>/work/thomas/textedit/Boistefile.cue`: the same file with curly quotes, to simulate an edit in TextEdit.

`check` (first-sandbox) passed and matched the tutorial line for line:

```text
  ✓ Network        4 rules, none opens the local network
  ...
Result: 8 passed, 1 skipped. first-sandbox is ready: la-boiste start
```

The `plan` output matched too:

- `allow_outbound` holds `api.anthropic.com:443`, `claude.ai:443`, `platform.claude.com:443` and `registry.npmjs.org:443`.
- Volumes: `claude` and `work`. `git_name` and `git_email` are set. Memory is 2G.
- `build_allow_outbound` holds 6 hosts, including the R2 storage host, which the tutorial explains as "Chainguard and its Cloudflare storage".
- The last line is `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`

`check` on the TextEdit copy (curly quotes) failed:

```text
  ✗   21 |      image: from: mise: git: {name: “Thomas Martin”, email: “thomas@example.com”}   # curly quotation mark '“' (use neutral '"')
Result: 1 passed, 1 failed, 1 skipped (1 error). Nothing was started.
```

The message is clear, but no page tells the reader about smart quotes.

What I guessed:

- How to replace `Your Name` "before you paste". The tutorial gives no way to edit a heredoc before the paste. I pasted it into TextEdit first.
- How to open the file later. "Use a code editor" gives no command, for example `open -e Boistefile.cue`.
- That the `registry.npmjs.org` in `allow_outbound` is enough for his Vite project. The tutorial says "If `npm install` cannot reach a host, see How to allow a domain".

## 6. Stage B: commands in order

All of these are replay gaps, because `replays/` is empty. The "Verification" column gives the row in `docs/verification.md`.

| # | Command (from the docs) | Doc source | Verification status |
|---|---|---|---|
| 1 | `curl -fsSL https://install.microsandbox.dev \| sh -s -- --version 0.8.5` | README Install 1 | No row |
| 2 | `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile` ; `export PATH=...` | README Install 2 | No row |
| 3 | `cd "$(mktemp -d)"` ; `TAG=$(curl ... releases/latest ...)` ; 2× `curl -fsSLO` ; `shasum -a 256 --ignore-missing -c checksums.txt` ; `tar -xzf` ; `mv la-boiste ~/.local/bin/` | README Install 3 | No row |
| 4 | `msb --version` ; `la-boiste --version` ; `git --version` | README Install 4, tutorial step 1 | No row (only `--version` of Linux archives) |
| 5 | `mkdir ~/first-sandbox && cd ~/first-sandbox` ; heredoc ; `la-boiste check` ; `la-boiste plan` | tutorial 2–4 | Run here, OK |
| 6 | `la-boiste start`, answer `y`; **macOS keychain dialog → Always Allow** | tutorial 5 + troubleshooting | `start` verified by e2e; keychain: no row, cause "(not verified)" |
| 7 | (8 GB) `msb stop lb-builder` after the build | tutorial 5 | No row |
| 8 | `la-boiste ssh` ; `curl -sS https://example.org/` | tutorial 6 | Verified ("`example.org` did not resolve") |
| 9 | `claude` → URL in the Mac browser → paste code → `/exit` ; `exit` | tutorial 6 | Verified (manual run 2026-12-23) |
| 10 | GitHub Desktop: File > Add Local Repository > create a repository, Git ignore Node | tutorial 7 | Not la boiste |
| 11 | `la-boiste ssh first-sandbox -- git init --bare /home/agent/work/site.git` ; `cd ~/my-site` ; `GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/first-sandbox/ssh_config" git push ssh://first-sandbox/home/agent/work/site.git main` | tutorial 8 | Verified (no-forge row, quickstart) |
| 12 | `la-boiste ssh first-sandbox` ; `git clone -b main ~/work/site.git ~/work/site` ; `cd ~/work/site` ; `npm install` ; `claude` | tutorial 8 | clone verified; **`npm install` no row**; sign-in after a new ssh **not verified** |
| 13 | (2nd window) `la-boiste ssh first-sandbox -L 5173:localhost:5173` ; `cd ~/work/site` ; `npm run dev` ; open `http://localhost:5173` | tutorial 9 | Verified with Python and `127.0.0.1` only |
| 14 | (sandbox) `git push origin agent-work` ; (Mac) `cd ~/my-site` ; `GIT_SSH_COMMAND=... git fetch ssh://first-sandbox/home/agent/work/site.git agent-work:agent-work` | tutorial 10 | Verified (no-forge row) |
| 15 | GitHub Desktop: select `agent-work`, read History, select `main`, Branch > Merge into Current Branch | tutorial 10 | Not la boiste |
| 16 | `exit` ; `la-boiste stop first-sandbox` | tutorial 11 | stop verified (e2e) |

What the documentation prepared me for: the `start` question (`Validate N change(s) and 1 build(s)? [y/N]`), the final `first-sandbox is running` line, the `curl: (6)` output, the sign-in URL and code, and what to do if a command fails in step 8. What it did not prepare me for in the tutorial: the macOS keychain dialog (documented only in troubleshooting), and how long the first build takes ("some minutes").

## 7. Replay gaps

1. **msb install script on a clean Mac.** Situation: no msb, zsh. What I need to see: the output, any `sudo` or macOS prompt, where `msb` lands, and `msb --version`.
2. **README Install step 3, release download.** Situation: a clean Mac with curl. What I need to see: the value of `TAG`, the `shasum` output ending in `OK`, and that the binary runs with no Gatekeeper dialog. I am worried that the Release badge uses `include_prereleases`: if all the releases are pre-releases, `releases/latest` does not point to a tag.
3. **First `la-boiste start` of first-sandbox.** What I need to see: the exact question, the spinner and its steps, the total duration (builder + BuildKit + image), the keychain dialog (when, its text, and what Allow / Always Allow / Deny do), any firewall dialog, and the last lines.
4. **Memory on an 8 GB Mac** during the first build and with `npm run dev` + Claude Code running, and the effect of `msb stop lb-builder`.
5. **`npm install` of a Vite project in the sandbox** with `boiste.mise.npm` in `allowOutbound` (msb CA, registry).
6. **`la-boiste ssh first-sandbox -L 5173:localhost:5173` with `npm run dev` (Vite).** I need to see the page in the Mac browser and hot reload over the forward. I want to know if `localhost` on the sandbox side reaches a Node server that listens on `localhost` (IPv4 or IPv6).
7. **`claude` after a new `la-boiste ssh`** (step 8). I need to know if it asks to sign in again.
8. **The first `git push` over `GIT_SSH_COMMAND` from the Mac.** I need to know if ssh asks a host-key question.
9. **`la-boiste stop first-sandbox` while the step 9 session is still open in the second window.**

## 8. Answers to the questions of the persona

1. **Where does the website live during the work, and how does it come back?** During the work it lives in the sandbox, in the volume `work`: a bare copy at `/home/agent/work/site.git` and a working copy at `/home/agent/work/site`. On the Mac, that volume is the folder `~/.microsandbox/volumes/first-sandbox_work/`, which I must not open. To get the work back:
   - Claude Code commits on the branch `agent-work`.
   - In the sandbox, I run `git push origin agent-work` to the bare copy.
   - On the Mac, I run `git fetch` of that branch over the environment's `ssh_config` into `~/my-site`.
   - I read the changes in GitHub Desktop and merge them into `main`.
2. **What can Claude Code touch on my Mac, in Thomas's words?** "Not my photos, documents, SSH keys or passwords. It runs in a small separate computer inside my Mac. It sees only the copy of my site that I push in, and its own sign-in folder. On the Internet it reaches only Claude and npm. But it can send my code, or its own Claude sign-in token, to those sites. Its folders live on my Mac and I must not open them. When I take its work back, I must read the changes before I run `npm` on my Mac, because `package.json` can run code."
3. **Does the 8 GB Mac work, according to the documentation?** It is **not tested** (README Requirements). The sandbox takes up to 2G and the builder up to 4G, and the builder stays on after the build. The tutorial says to close the other apps during the first build and to run `msb stop lb-builder` afterwards. The reference says that these numbers are upper limits and that idle use is small (about 180 MiB on the Host). So: probably yes, but at my own risk.

## 9. Journal

| Min | What I do | Blocks / reassures |
|---:|---|---|
| 0 | README top | The logo and "Run Claude Code ... in an isolated virtual machine" reassure me. "The agent does not see your files, your SSH keys" is exactly my need. "placeholder... declared host sends the header back" means nothing to me. |
| 2 | Requirements | "A Mac with 8 GB is not tested" worries me. I click the link. |
| 3 | reference.md Budget | A table of G and GiB, nothing about 8 GB. I see "Image build, `claude` only 67 s", which is useful. I go back. |
| 5 | README Install | 4 numbered steps, copy and paste. "the output ends with `OK`" reassures me. |
| 9 | Install done (estimated) | |
| 9.5 | Quick start | "To work on a project of your Mac, follow the tutorial instead": the right signpost. |
| 10 | What it protects (skim) | "Do not open it" about a volume: OK, I will not go there. |
| 11 | Tutorial In short | "about 30 minutes", which is all my budget. "Verified / Not verified" three times: honest, but dense. |
| 13 | Step 1 | The three failure bullets (PATH, developer tools, quarantine) are where I need them. |
| 15 | Step 2 | "Before you paste, replace": how? I paste into TextEdit, edit, then copy and paste into Terminal. |
| 19 | Step 3, `check` | The output is identical to the tutorial. First success. |
| 21 | Step 4, `plan` | I find the four hosts. Stage A is done. |
| 22 | Step 5, `start` | macOS asks my Mac password for "dev.microsandbox.managed-secret". Nothing about it in the tutorial. This is scary: is it a trick? |
| 23 | Ctrl-F "keychain" in the tutorial: 0 hits. I go to "If something fails", then troubleshooting. | Its In short lists "a keychain password". The entry says click **Always Allow**. The cause is "not verified". I click. |
| 25 | Back to step 5 | The build waits for "some minutes". I have no idea how long. |
| 29 | Step 6, sign-in | The URL, the code, `/exit`: clear. |
| 31 | Step 7 | **Budget gone.** GitHub Desktop: a familiar tool. Good. |
| 35 | Step 8 | Long commands with `~/my-site` to replace. `npm install`. A prompt for Claude. |
| 39 | Step 9 | A second window, `-L 5173:localhost:5173`. The site shows (assumed). |
| 43 | Step 10 | Push and fetch. "select the branch `agent-work`" in Desktop: now the agent's files are in my Mac folder before I have read them? The warning names only `package.json`. |
| 46 | Step 11, stop | Which window gets `exit`? I have two open. |

## 10. Findings

1. `[severity: important]` `[type: doc]` **docs/getting-started.md:129-131 (Step 5).**
   - What happened: the tutorial says "`start` shows the changes and asks `Validate N change(s) and 1 build(s)? [y/N]`. Answer `y`." It never mentions a system dialog. But docs/cli/troubleshooting.md:69 says: "at each `start`, macOS asks for the keychain password, for `la-boiste` and the item `dev.microsandbox.managed-secret`." A non-developer who wants a trusted environment sees an unexplained password dialog in the middle of the tutorial.
   - What I expected: step 5 warns about the dialog and says what to click.
   - Fix: add one sentence to step 5: "macOS asks for your Mac password for `dev.microsandbox.managed-secret`: click **Always Allow** (see [troubleshooting](cli/troubleshooting.md#macos-asks-for-the-keychain-password-at-each-start))."
2. `[severity: important]` `[type: doc]` **docs/getting-started.md:242-244 (Step 10).**
   - What happened: "In GitHub Desktop, select the branch `agent-work` in **Current Branch**, and read each change in **History**." This puts the agent's files in the Mac folder before the review. The warning that follows names only one file: "A change to `package.json` can run code at the next `npm install` or `npm run`." But docs/security-model.md:95 lists other files that run code when a Host tool opens them: "`.vscode/tasks.json` for an editor", "`.envrc` for direnv", "a task or a configuration of mise".
   - What I expected: read the diff before the checkout, and the full list of files that run code.
   - Fix: tell the reader to read `git log -p main..agent-work` (or the branch compare view of Desktop) before they select the branch, and to name `.vscode/`, `.envrc` and mise files next to `package.json`.
3. `[severity: important]` `[type: doc]` **docs/agent-guide.md:118 (assistant path).**
   - What happened: the only `boiste.mise.npm` row says "build list when the image installs an agent CLI". The "Need" table has a runtime-host row for "Python, uv" but no row for Node/npm. An assistant that answers Thomas's request with `llms.txt` → agent guide can leave `registry.npmjs.org` out of `sandbox.allowOutbound`, and `npm install` then fails in the sandbox.
   - What I expected: the same guidance that getting-started.md step 2 gives ("It adds `boiste.mise.npm` (`registry.npmjs.org`), so that `npm install` works in the sandbox").
   - Fix: add a "Node, npm" row: `boiste.mise.npm` in `sandbox.allowOutbound` for `npm install`. Also list the tutorial in `llms.txt` as the beginner path with no forge.
4. `[severity: important]` `[type: replay-gap]` **`<WS>/replays/`.**
   - What happened: the folder is empty, so no stage B step has a replay: install, first `start` with the keychain dialog and the build duration, `npm install`, `npm run dev` over `-L`, `stop`.
   - What I expected: replays at least for `start`, `ssh -L`, and push/fetch.
   - Fix: record the replays listed in section 7 (or check why the workspace has none).
5. `[severity: minor]` `[type: doc]` **docs/getting-started.md:38 and :76.**
   - What happened: "Before you paste, replace `Your Name` and `you@example.com`." No method is given for an edit before the paste. Then: "With TextEdit, select **Format > Make Plain Text** first". TextEdit also changes typed `"` into curly quotes by default. My TextEdit simulation then failed `check` with `curly quotation mark '“' (use neutral '"')`. The CLI message is clear, but the doc gives no warning.
   - What I expected: one way to edit that works.
   - Fix: say "paste the block, then run `open -e Boistefile.cue`, turn off **Edit > Substitutions > Smart Quotes**, and change the name and email".
6. `[severity: minor]` `[type: doc]` **README.md:59-60.**
   - What happened: "A Mac with 8 GB is not tested. See [Budget of the Host](docs/sandbox/reference.md#budget-of-the-host)." The linked section (reference.md:275-286) has no word about 8 GB. The useful advice is in getting-started.md:131: "On a Mac with 8 GB of memory, close the other applications during the first build ... run `msb stop lb-builder`."
   - What I expected: the link answers "does my 8 GB Mac work and what do I do".
   - Fix: move the 8 GB advice into the Budget of the Host section, and link to it from the README and from step 5.
7. `[severity: minor]` `[type: doc]` **docs/getting-started.md:3 and :129.**
   - What happened: "It takes about 30 minutes, plus some minutes for the first build." For a non-developer who reads English as a second language, the active time is about 46 min. Step 5 gives no number for the build ("it takes some minutes"), but reference#measures has one.
   - What I expected: a realistic total and a build wait in minutes.
   - Fix: say "about 45 minutes the first time", and give the measured build wait with a link to [Measures](sandbox/reference.md#measures).
8. `[severity: minor]` `[type: doc]` **README.md:30 and :22.**
   - What happened: the In short holds "A token in `secrets` is a placeholder: the real value stays on the Host, unless the declared host sends the header back." The intro holds "from an ADE (for example Orca)". This is jargon in the first lines for a beginner. The secret caveat is already in What stays open.
   - What I expected: plain words in the In short.
   - Fix: replace the sentence with "Tokens that you give stay on your Mac (limits in [What stays open](#what-stays-open))", and expand "ADE" or link it to the glossary.
9. `[severity: minor]` `[type: doc]` **docs/getting-started.md:248 (Step 11).**
   - What happened: "In the sandbox, run `exit`." Step 9 left a second terminal window with a sandbox session and a dev server.
   - What I expected: to know which windows to close.
   - Fix: "In each terminal window that shows the sandbox, stop the server with Ctrl-C and run `exit`."
10. `[severity: minor]` `[type: replay-gap]` **docs/getting-started.md:213-223 (Step 9).**
    - What happened: "The port forward is verified with `la-boiste ssh` on a MicroVM." The verified case is Python with `127.0.0.1` (verification.md:121), while the step uses a Node dev server and `localhost`. The In short of the tutorial says so honestly.
    - What I expected: a run with `npm run dev`.
    - Fix: record a replay of Vite with `-L 5173:localhost:5173`.

## 11. What works well (do not break it)

- **The routing.** The README Quick start says "To work on a project of your Mac, follow the [tutorial] instead". The In short of the README points to the tutorial for a project with no forge. I reached a valid file in 3 pages.
- **The tutorial file.** The heredoc copies as it is. `check` and `plan` match the tutorial line for line, and the `Plan: 3 to add...` line matches too.
- **Step 1.** The three failure bullets (PATH, developer tools, quarantine) come exactly when a Mac beginner meets them.
- **Steps 7 and 8.** GitHub Desktop is offered as a first-class path (Git ignore = Node), and `.gitignore` for `node_modules` and `.env` comes with the reason why.
- **The flow with no forge.** A bare repo in the volume, a branch from the agent, and `git fetch` of that branch on the Mac. The reader never opens the volume. The warning on `package.json` scripts and dependencies is concrete.
- **Honest statements.** The tutorial In short says what is verified and what is not. Step 6 says what to do if Claude Code asks to sign in again.
- **The curly-quote message of `check`** (`curly quotation mark '“' (use neutral '"')`) is excellent for TextEdit users.
- **The troubleshooting In short** lists the common first-install problems, the keychain dialog included, so that it is reachable in one hop.
- **Step 5** gives a concrete 8 GB action (`msb stop lb-builder`).
