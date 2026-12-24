The report is written to `/tmp/lb-dr-runner/out-202612231728-4/thomas.md`. `<WS>/replays/` was empty this round, so no stage B step was compared with a real run. The full report follows.

# Thomas: report, run 202612231728, round 4

## 0. Context check

1. Notes about la boiste in my context before I read the clean copy: **no**. The context held general user instructions and tool lists only. None of them describe la boiste.
2. Files read outside `<WS>`: **no**. I listed the names in the report folder once and opened nothing there.

**Replays:** `<WS>/replays/` is empty in this round. No stage B step could be compared with a real run. Everything in stage B is documentation plus `docs/verification.md`.

## 1. Verdict

"The tutorial is written for exactly my case: a site in a folder, no GitHub, numbered steps, and the work comes back as a branch I can look at in GitHub Desktop. I could do the whole path by copy and paste, but the page asks me to change my name inside a block before I copy it, and nobody has tried this on a Mac like mine with 8 GB."

## 2. Scores

**Doc score: 8/10**

| Sub-score | /10 | Why |
|---|---:|---|
| Goal | 8 | `check` and `plan` passed the first time, in about 16 of 30 minutes. The instruction to edit the block before copying it is a trap. |
| Ease | 8 | One tutorial covers everything. The install is on another page, which costs two returns. |
| Clarity | 8 | Exact outputs, honest limits. The keychain paragraph and one troubleshooting link confuse. |
| Time | 7 | Stage A fits. The whole path is about 34 minutes of my time, over the 30-minute budget, plus the waits. |

The brief caps "Goal" at 6 when the budget ends before the goal. I used its definition of that sub-score ("stage A done in the budget"), so I did not apply the cap. If the goal is "work back in the Mac folder", the cap applies: that point comes at about minute 34.

**Product confidence: 6/10.** Steps that limit it:

- 8 GB of memory: "not tested", stated clearly.
- No replay of any step in this round.
- `npm install` and `npm run dev` of a real website in the sandbox: I found no verification. The port forward was verified with a Python server.
- Sign-in kept after a new `la-boiste ssh`: "not verified", stated clearly.
- Install of the release on a clean Mac: my search of `docs/verification.md` found no entry.

## 3. Reading log

Times are calculated from word counts and the persona parameters. Action times are estimates.

| Page and part | Words read | Mode | Minutes |
|---|---:|---|---:|
| README (1466 words), l. 17-38, In short | 220 | careful | 1.2 |
| README, Compatibility and Requirements | 188 | careful | 1.0 |
| README, Install | 150 | careful | 0.8 |
| README, Quick start | 211 | skim | 0.4 |
| README, What it protects | 384 | skim | 0.8 |
| getting-started (2212 words), summary | 213 | skim | 0.4 |
| getting-started, before we start and step 1 | 224 | careful | 1.2 |
| getting-started, step 2 | 255 | careful | 1.4 |
| getting-started, steps 3 and 4 | 247 | careful | 1.4 |
| sandbox/reference (3788 words), Budget of the Host | about 110 | careful | 0.6 |
| getting-started, steps 5 to 11 | about 1160 | careful | 6.4 |

`getting-started.md` is over the 1 200-word patience, but its summary and list of steps kept me on it.

| Total | Stage A | Stage B | All |
|---|---:|---:|---:|
| Reading | 8.6 | 7.0 | 15.6 |
| Searches | 0 | 0 | 0 |
| Page changes and returns | 1.8 | 1.2 | 3.0 |
| Actions | 6.0 | 9.8 | 15.8 |
| **Total (budget 30)** | **16.4** | **18.0** | **34.4** |

- Time to the first concrete result (`check` passes): about 15 minutes.
- Different pages: 2 before the first result, 3 in total. Returns: 3.
- Wait time, apart: not measured, no replay. The documentation says "about 1 minute" for the build on the test Mac. It gives no duration for the downloads of the install.

**Path**

1. README.
2. getting-started (link "tutorial" in the README).
3. README, return: step 1 of the tutorial sends me to Install.
4. getting-started, return: continue after the install.
5. sandbox/reference, Budget of the Host: my Mac has 8 GB.
6. getting-started, return: continue at step 5, to the end.

**Hidden critical information:** none that blocks the scenario. The facts I needed are in the steps where I needed them.

**Found late:** the advice for 8 GB (`msb stop lb-builder`) comes after the command `la-boiste start` in step 5. A reader who types each command as it appears closes the other applications too late.

## 4. Assistant moments

None. I never stayed blocked, so I did not use the assistant request.

The likely moment on a real Mac is step 8, if the long `GIT_SSH_COMMAND` line fails. Its two troubleshooting links lead to pages about the Daemon and `ProxyCommand`, which I do not understand.

For an assistant, the tutorial is easy to use: the blocks copy as they are, except for the name, the email and `~/my-site`.

## 5. Stage A: success

File: `work/thomas/first-sandbox/Boistefile.cue`. It is the block of step 2 with my name and email.

- `check`: exit 0. The output is identical to the tutorial, up to `Result: 8 passed, 1 skipped. first-sandbox is ready: la-boiste start`.
- `plan`: exit 0. The `allow_outbound` list is the one in the tutorial: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `registry.npmjs.org`. Two volumes, no secret, 2 CPUs, 2G. Last line as documented: `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`

Guessed: how to replace the name before the copy (I supposed a text editor), and that my Claude Pro subscription counts as "A Claude account that can use Claude Code".

Two extra checks, beyond what Thomas does:

- With `Your Name` and `you@example.com` left in the file, `check` still gives `8 passed, 1 skipped`, with no warning.
- When the folder exists already, `mkdir <folder> && cd <folder>` fails and the shell stays in the current folder. The `cat >` of the tutorial would then write there.

## 6. Stage B: commands in order

I wrote these commands before I looked for replays. Replay used: none, for every step.

| # | What I type | What the documentation says | Status in the documentation |
|---|---|---|---|
| 1 | msb script with `--version 0.8.5`, the two `PATH` lines, the release block, then the three `--version` | Clear. Covers the `PATH`, the developer tools window and the "Apple cannot verify" message | Clean install: no entry found |
| 2 | `la-boiste start`, then `y` | Question quoted, about 1 minute, final line quoted, keychain request announced | Start verified. 8 GB not tested |
| 3 | `la-boiste ssh`, `curl` test, `claude`, open the URL, paste the code, `/exit`, `exit` | Clear. The `curl` error is quoted, so I know it is good news | Sign-in verified. Persistence not verified |
| 4 | GitHub Desktop **Add Local Repository**, or `git init -b main`, `.gitignore`, commit | Clear, both ways given | Not looked up |
| 5 | `la-boiste ssh first-sandbox -- git init --bare /home/agent/work/site.git`, then `git push` with `GIT_SSH_COMMAND` | Copy and paste. I do not understand the line, but I know its purpose | Verified |
| 6 | `la-boiste ssh first-sandbox`, `git clone -b main`, `npm install`, `claude`, prompt with the branch `agent-work` | Clear, with an example prompt | Session verified. `npm install` of a site: no entry found |
| 7 | Second window: `la-boiste ssh first-sandbox -L 5173:localhost:5173`, `npm run dev`, open `http://localhost:5173` | Clear. Says what to do for another port | Port forward verified with a Python server only |
| 8 | `git push origin agent-work`, then on the Mac `git fetch ... agent-work:agent-work`, compare, merge | Clear, with a GitHub Desktop way to review | Verified (fetch of a branch) |
| 9 | `exit`, `la-boiste stop first-sandbox` | Clear. Explains why the name is needed | `stop` verified |

**Where I hesitate on my real Mac**

- **Text editor:** covered (TextEdit, plain text, file name). Editing the block before the copy is not.
- **Gatekeeper, `PATH`, versions:** covered at the right place.
- **Permissions:** the keychain window is announced, but its explanation speaks of `secrets`, and my file has none.
- **Memory:** 2G and 4G on an 8 GB Mac. The page is honest, but I start without knowing if it works.
- **Wait time:** given for the build, not for the install.

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| Install block of the README | Clean Mac, no `~/.local/bin` in the `PATH`, no developer tools | Full output, duration, value of `TAG`, the `OK` line, any macOS window |
| `la-boiste start` | First start, file with no `secrets` | Question, spinner, duration, final lines, and whether the keychain window appears |
| `la-boiste start` | Mac with 8 GB | Whether the build ends, memory pressure, duration |
| `la-boiste ssh`, then `claude` | First sign-in, then a second `la-boiste ssh` | First screens of Claude Code, the code step, whether the sign-in stays |
| `git init --bare` over `la-boiste ssh`, then `git push` | Tutorial step 8 | Output, any host key question |
| `git clone -b main`, `npm install` | Small site with npm, only `registry.npmjs.org` open | Success, duration |
| `la-boiste ssh first-sandbox -L 5173:localhost:5173`, `npm run dev` | A dev server that listens on `localhost`, for example Vite | The page in the browser of the Mac |
| `git push origin agent-work`, then `git fetch` | Tutorial step 10 | Output on both sides |
| `la-boiste stop first-sandbox` | From another folder | Output, duration |

## 8. Answers to the persona questions

1. **Where does the website live, and how does it come back?** The original stays in my Mac folder. A copy goes into the sandbox with `git push`, and the agent works on that copy in `~/work/site`, which is kept in the volume `work`. It comes back as a branch, `agent-work`, that I fetch into my folder, read, then merge. Nothing changes in my files before I select or merge that branch.
2. **What can Claude Code touch on my Mac?** "Not my photos, my documents, my SSH keys or my browser passwords: it does not see my folders. It sees the copy of the site that I gave it, and its own sign-in. It can send what it sees to Claude and to npm. The danger is what comes back: the code it wrote can run on my Mac if I do `npm install` or `npm run` without reading it. And I must not open the volume folder on the Mac." The documentation says each of these. Browser passwords are not named, I deduced them from "The agent does not see your files".
3. **Does my 8 GB Mac work?** Not known. The README says "A Mac with 8 GB is not tested." The sandbox takes up to 2G and the builder up to 4G. The advice is to close the other applications during the first build, then run `msb stop lb-builder`.

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | README. "Isolated virtual machine" and "does not see your files": this is what I want. |
| 1 | "tested on one Mac" worries me a little, but it is honest. |
| 2 | "A Mac with 8 GB is not tested." That is my Mac. I continue with a doubt. |
| 4 | The Quick start sends me to the tutorial for a project of my Mac. Good. |
| 5 | The summary of the tutorial describes my case exactly. |
| 6 | Step 1 sends me back to the README to install. I copy four blocks and understand few of them. |
| 11 | Versions print. Back to the tutorial. |
| 13 | "first replace `Your Name`... Then copy the whole block". I cannot edit a web page. I paste into TextEdit, change it, and copy again. |
| 15 | `check` shows the same lines as the page. Very reassuring. |
| 16 | `plan` ends with the announced line. I see the four hosts. |
| 18 | I read about the memory of my Mac, then `start`. |
| 20 | Keychain paragraph: "real values of the `secrets`". I have no secrets. I click **Always Allow** because the page says so. |
| 23 | Sign-in done. The `curl` test that fails on purpose convinces me. |
| 25 | GitHub Desktop makes the repository. "Nothing goes to GitHub" is the sentence I needed. |
| 28 | The long `GIT_SSH_COMMAND` line. I paste it and hope. |
| 30 | Budget used. I continue because each step worked on paper. |
| 34 | The branch is in GitHub Desktop, and I can compare. Then `stop`. |

Minutes after 16 suppose that each step works as the documentation says.

## 10. Findings

1. `[important]` `[doc]` `docs/getting-started.md:36`
   - What happened: "In the block below, first replace `Your Name` and `you@example.com`: if you keep them, the commits of the agent have the name `Your Name`. Then copy the whole block and paste it in the terminal". A web page cannot be edited before the copy. A beginner pastes the block as it is, and `check` does not warn (tested).
   - Expected: an order of actions that I can do.
   - Fix: let the reader paste the block first, then give a command or an editor step (`open -e Boistefile.cue`) that changes the two values.

2. `[important]` `[replay-gap]` `docs/getting-started.md:223`
   - What happened: "The port forward is verified with `la-boiste ssh` on a MicroVM". The recorded test used `python -m http.server 8000 --bind 127.0.0.1`. The step uses `npm run dev` and `localhost`. I found no verification of `npm install` and `npm run dev` for a website.
   - Expected: a run of the case that the tutorial describes.
   - Fix: record steps 8 and 9 with a small npm site, for example Vite on port 5173.

3. `[important]` `[replay-gap]` `README.md:60`
   - What happened: "A Mac with 8 GB is not tested." The statement is honest, but it leaves my main decision open.
   - Expected: one real result.
   - Fix: run the first build on a Mac with 8 GB, and write the result there.

4. `[minor]` `[doc]` `docs/getting-started.md:131`
   - What happened: "on a Mac with 8 GB of memory, close the other applications during the first build" comes after the command `la-boiste start`.
   - Expected: the advice before the command.
   - Fix: move this sentence above the `start` block.

5. `[minor]` `[doc]` `docs/getting-started.md:129`
   - What happened: "msb keeps in this item of your login keychain the real values of the `secrets` of a sandbox". The tutorial file has no `secrets`, so I do not know why macOS asks, or if it will ask.
   - Expected: one sentence for my case.
   - Fix: say whether the request appears with no `secrets`, and what **Always Allow** gives access to, then link to troubleshooting for the rest.

6. `[minor]` `[doc]` `docs/getting-started.md:39`
   - What happened: `mkdir ~/first-sandbox && cd ~/first-sandbox`. If I paste the block again in a new terminal, `mkdir` fails, `cd` does not run, and the next line writes `Boistefile.cue` in the current folder.
   - Expected: a block that I can paste twice. Finding 1 makes a second paste likely.
   - Fix: use `mkdir -p`.

7. `[minor]` `[doc]` `docs/getting-started.md:191`
   - What happened: "[SSH cannot connect](cli/troubleshooting.md#ssh-cannot-connect-and-the-daemon-is-dead) (the environment does not run)". The target gives another cause: "the Daemon stopped while the environment runs", with words that I do not know (`ProxyCommand`).
   - Expected: the action for an environment that does not run.
   - Fix: write "run `la-boiste start` in `~/first-sandbox`" in the tutorial, and keep the link for the other case.

8. `[minor]` `[doc]` `docs/getting-started.md:256`
   - What happened: "The next `la-boiste start` in `~/first-sandbox` does not build the image again." The tutorial does not say how to send my new Mac changes to the sandbox the next weekend.
   - Expected: the short loop of a second session.
   - Fix: add two lines (push `main` again, then `git pull` in the sandbox), or link to "Files and code in and out with no forge" in `docs/cli/commands.md`.

9. `[minor]` `[doc]` `docs/getting-started.md:14`
   - What happened: "A Claude account that can use Claude Code." I have a Pro subscription and must guess that it is enough.
   - Expected: the usual plans named.
   - Fix: name examples of accounts that work, or link to the page of Anthropic.

10. `[minor]` `[replay-gap]` `README.md:88`
    - What happened: the install takes its version from `https://github.com/axnic/la-boiste/releases/latest`. I did not run it. I found no entry for the install on a clean Mac in `docs/verification.md`. On GitHub, `releases/latest` ignores pre-releases, so the block would fail if every release is marked as one.
    - Expected: a recorded install.
    - Fix: record the whole Install section on a clean Mac account, and add the result to `docs/verification.md`.

## 11. What works well

- The README sends a reader with a project on the Mac to the tutorial, at the start of Quick start.
- The tutorial matches the real need: a local folder, no forge, and the work back.
- The outputs of `check` and `plan` in the tutorial are the real ones. This gave me the most confidence.
- The `curl` test that must fail shows the protection in one line.
- GitHub Desktop steps next to the `git` commands, with "Nothing goes to GitHub".
- Errors of a new Mac (`PATH`, developer tools, Apple warning) are in step 1, where they happen.
- "Not tested" and "not verified" are written clearly, in the step that they concern.
- The warning to read `package.json` before running the work on the Mac.
