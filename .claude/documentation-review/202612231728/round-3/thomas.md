# Thomas, round 3, run 202612231728

## 0. Context check

1. Notes about la boiste in my context before the clean copy: **no**. My context held general user instructions and tool lists (they mention Orca and another sandbox tool, nono), but nothing about la boiste. I did not open the memory folder.
2. File read outside `<WS>`: **no**.

Method note: I printed the README and the tutorial in full, then simulated what Thomas reads. Facts that he would not see are marked "off path".

## 1. Verdict

"The tutorial is made for my case: a website in a Mac folder, not on GitHub, and it goes all the way to getting the work back. I would try it, but the keychain window worries me, nobody tested an 8 GB Mac, and it takes a little more than my half hour."

## 2. Scores

**Doc score: 8/10**

| Sub-score | /10 | Reason |
|---|---:|---|
| Goal | 9 | Stage A passes at the first try, at about minute 17 of 30. |
| Ease | 8 | One tutorial holds the whole route. One return to the README. |
| Clarity | 8 | Outputs match exactly. The keychain window and the "replace your name" order made me hesitate. |
| Time | 7 | The complete route costs about 35 minutes for a budget of 30, wait time not included. |

The brief limits "Goal" to 6 if the budget ends before the goal. It also defines "Goal" as "stage A done in the budget", so I did not apply the limit. If the goal is the full route (stage B included), the limit applies: Goal is then 6.

**Product confidence: 6/10.** Steps that limit it:

- `replays/` is empty: I saw no real run of any stage B step.
- A Mac with 8 GB is not tested. This is my Mac.
- `npm install` and `npm run dev` of a real website in the sandbox: no record found. The port forward was verified with a Python server only.
- Not verified: the sign-in of Claude Code stays after a new `la-boiste ssh`.
- What the keychain item holds is not verified.

## 3. Reading log

Minutes are calculated from word counts and the persona parameters. Action times are estimates.

| Page or section | Words | Words read | Mode | Min |
|---|---:|---:|---|---:|
| README (1474 words): top to Requirements | 459 | 459 | careful | 2.6 |
| README: Install | 150 | 150 | careful | 0.8 |
| README: Quick start | 211 | 211 | skim | 0.4 |
| README: What it protects | 386 | 386 | skim | 0.8 |
| README: Update to the end | 249 | 0 | skipped | 0 |
| Tutorial (2149 words): intro, Before we start | 306 | 306 | careful | 1.7 |
| Tutorial: step 1 | 132 | 132 | careful | 0.7 |
| README: Install | 150 | 30 | return | 0.7 |
| Tutorial: steps 2 to 4 | 500 | 500 | careful | 2.8 |
| Tutorial: step 5 | 126 | 126 | careful | 0.7 |
| Troubleshooting (4232 words): keychain section | about 160 | about 160 | careful | 0.9 |
| Tutorial: steps 6 to 10 | 884 | 884 | careful | 4.9 |
| Tutorial: step 11 to the end | 201 | 201 | careful, then skim | 0.7 |

| Total | Min |
|---|---:|
| Reading | 17.0 |
| Page changes (2) | 1.0 |
| Returns (1) | 0.7 |
| Searches | 0 |
| Actions (stage A 6.3, stage B 9.8) | 16.1 |
| **Total** | **34.8 of 30** |

- First concrete result (`check` passes): about minute 15.5. End of stage A: about minute 17.
- Different pages: 2 before the first result, 3 in total. Returns: 1.
- Wait time, apart: not measured, because there is no replay. The tutorial says "some minutes" for the first build.
- The two main pages are longer than my patience of 1 200 words. Each has a summary and a list of sections at the top, so I continued.

**Path:** README → tutorial → README Install (return: step 1 sends me there) → tutorial → troubleshooting, keychain → tutorial.

**Hidden critical information:** none that blocks. Two facts are off path:

- The measured build time ("Image build, `claude` only | 67 s") is only in `docs/sandbox/reference.md:306`.
- "What the item holds is not verified" (keychain) is only in the troubleshooting page.

**Too late:** the instruction to replace the name comes after the instruction to copy and paste (finding 2).

## 4. Assistant moments

None. I was never blocked. The nearest moment is about minute 19, at the keychain window. There I follow the link instead.

For an assistant, the tutorial is easy to use: one file, one environment name (`first-sandbox`) in all steps, complete commands. It must replace three values: the name, the email and `~/my-site`.

## 5. Stage A: success

File: `work/thomas/first-sandbox/Boistefile.cue`. It is the block of tutorial step 2, with the name and the email replaced.

- `check`: exit code 0. The output is the same as in the tutorial, line for line: `Result: 8 passed, 1 skipped. first-sandbox is ready: la-boiste start`.
- `plan`: exit code 0. `allow_outbound` holds `api.anthropic.com`, `claude.ai`, `platform.claude.com` and `registry.npmjs.org`, as the tutorial shows. It has two volumes (`work`, `claude`), 2 CPUs and 2G. The last line is `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`, as documented.

Guesses: none for the content of the file. One for the method: where to replace `Your Name` in a block that I must paste.

## 6. Stage B

No step has a replay. The status comes from the tutorial and `docs/verification.md`.

| # | Commands | What the documentation says | Status |
|---|---|---|---|
| 1 | The commands of README Install, then `msb --version`, `la-boiste --version`, `git --version` | PATH, developer tools and Gatekeeper are explained | Gap. I did not install anything |
| 2 | `la-boiste start`, then `y` | Question, keychain window, "some minutes", final message | Gap |
| 3 | `msb stop lb-builder` | Gives back up to 4G. The next build is slower | Gap |
| 4 | `la-boiste ssh`, `curl -sS https://example.org/`, `claude`, open the URL, paste the code, `/exit`, `exit` | URL, then a code | Gap. Sign-in and prompt recorded as verified (2026-12-23) |
| 5 | GitHub Desktop: **Add Local Repository**, **create a repository**, **Node** | Nothing goes to GitHub | Gap |
| 6 | `la-boiste ssh first-sandbox -- git init --bare /home/agent/work/site.git`, `cd ~/my-site`, `GIT_SSH_COMMAND=... git push ssh://first-sandbox/home/agent/work/site.git main` | No output shown | Gap. Recorded as verified |
| 7 | `la-boiste ssh first-sandbox`, `git clone -b main ~/work/site.git ~/work/site`, `cd ~/work/site`, `npm install`, `claude` | Example prompt with the branch `agent-work` | Gap |
| 8 | Second terminal: `la-boiste ssh first-sandbox -L 5173:localhost:5173`, `cd ~/work/site`, `npm run dev`, open `http://localhost:5173` | Change the port in two places if needed | Gap. Recorded as verified with Python only |
| 9 | Sandbox: `git push origin agent-work`. Mac: `GIT_SSH_COMMAND=... git fetch ... agent-work:agent-work`, compare, merge | Read the changes first | Gap. Recorded as verified |
| 10 | `exit`, `la-boiste stop first-sandbox` | Works from any folder with the name | Gap |

Places where I hesitate on my real Mac:

- **Prerequisites, PATH, Gatekeeper, text editor:** the documentation answers each one.
- **Permissions:** the keychain window (finding 1).
- **Memory:** 2G and 4G on 8 GB. The documentation tells me what to close and what to stop, but not if it works.
- **Wait time:** "some minutes" is vague.

## 7. Replay gaps

1. README Install on a clean Mac: the outputs, the `OK` line, any macOS window.
2. First `start` with the managed `claude` image: the question, the exact text of the keychain window, the duration, the last lines. If possible on 8 GB, with the memory pressure.
3. `msb stop lb-builder` after the build: the output, and the state of the environment.
4. First `claude` in the sandbox: each screen before and after the URL. Then `exit`, a new `la-boiste ssh`, and `claude` again, to see if the sign-in stays.
5. Steps 7 and 8 with a folder that is not a repository: the GitHub Desktop screens and the output of the push.
6. `npm install` and `npm run dev` of a small website, then the page in the browser of the Mac through `-L 5173:localhost:5173`.
7. Step 10: push, fetch, and the compare view in GitHub Desktop.
8. `la-boiste stop first-sandbox`: the output.

## 8. Answers to the questions

1. **Where does my website live, and how does it come back?** The original stays in my Mac folder. Claude works on a copy inside the sandbox, in `~/work/site`, kept in the volume `work`. It comes back with Git: the agent's branch is pushed inside the sandbox, I fetch it into my folder, I read it, then I merge it.
2. **What can Claude Code touch on my Mac?** Not my photos, documents, SSH keys or browser passwords: it sees only the copy that I send. It can read all of that copy and its own Claude sign-in token, and it can send data to Claude and npm. The danger comes back with the work: a changed `package.json` can run code on my Mac, so I must read the changes first. The project also says that no test tries to escape from the virtual machine.
3. **Does my 8 GB Mac work?** Not known. The documentation says "A Mac with 8 GB is not tested". It advises me to close the other applications during the first build, then to run `msb stop lb-builder`.

## 9. Journal

| Minute | What I do and feel |
|---:|---|
| 0 | README. "The agent does not see your files, your SSH keys": this is what I want. |
| 2 | "A Mac with 8 GB is not tested." Honest, but not good for me. |
| 4 | Quick start tells me to follow the tutorial for a project on my Mac. Good. |
| 5 | The tutorial names my exact case, `npm run dev` included. Reassured. |
| 8 | Back to the README for Install. I paste blocks that I do not understand, but each has a purpose and a check. |
| 13 | I must replace my name before I paste. Where? I paste in a text editor first. |
| 15.5 | `check` gives exactly the output of the page. Very reassuring. |
| 17 | `plan` is long, but the page shows me the part to look at. |
| 18 | `start`. A window can ask for my keychain password, for a "secret". I came here to protect my passwords. I open the link. |
| 20 | The link says that nobody verified what the item holds. I continue, with a doubt. |
| 23 | Signed in, if it works as the page says. |
| 26 | GitHub Desktop is an option. I know this app. |
| 29 | The long `GIT_SSH_COMMAND` line is cryptic, but I can copy it. |
| 30 | Budget finished, just before I see my site. I am near the end, so I continue. |
| 34 | The work is back as a branch. The warning about `package.json` is clear. |
| 35 | Stopped. |

## 10. Findings

1. `[important]` `[doc]` `docs/getting-started.md:129`
   - What happened: "If macOS asks for the keychain password for `dev.microsandbox.managed-secret`, click **Always Allow**". The tutorial does not say who asks, why, or what the access covers. The linked section says "What the item holds is not verified".
   - Expected: a reason, before I give my Mac password to a tool that I chose to protect my passwords.
   - Fix: add one sentence: the request comes from `la-boiste` on the Mac, not from the agent; it is for this one msb item; its content is not verified.

2. `[minor]` `[doc]` `docs/getting-started.md:36-38`
   - What happened: "Copy the whole block below and paste it in the terminal:" comes before "Before you paste, replace `Your Name` and `you@example.com`." I cannot easily edit a pasted block of several lines in a terminal.
   - Expected: the replacement first, with a place to do it.
   - Fix: put the replacement first and say to do it in a text editor, or set the two values in shell variables at the top of the block.

3. `[minor]` `[doc]` `docs/getting-started.md:3`
   - What happened: "It takes about 30 minutes, plus some minutes for the first build." I calculate about 35 minutes with the README, at my reading speed.
   - Expected: a time that includes Install, or a place to pause.
   - Fix: say if the time includes Install, and name a good stop point, for example after step 6.

4. `[minor]` `[doc]` `docs/getting-started.md:129`
   - What happened: "The first start builds the image, so it takes some minutes." A measured value exists only in the reference: "Image build, `claude` only | 67 s".
   - Expected: an order of magnitude, to know when something is wrong.
   - Fix: give the measured time with its conditions, and say that a slow connection or a smaller Mac takes longer.

5. `[minor]` `[doc]` `docs/getting-started.md:163`
   - What happened: "If it is one already, go to step 8." This skips the advice on `.env` and passwords below it. It also does not say that changes with no commit stay on the Mac.
   - Expected: the two checks for an existing repository too.
   - Fix: before step 8, ask for a commit of the current work and a check that `.env` is not in the repository.

6. `[minor]` `[doc]` `docs/getting-started.md:41`
   - What happened: `mkdir ~/first-sandbox && cd ~/first-sandbox`. If the folder exists and I paste the block again in a new terminal, `mkdir` fails, `cd` does not run, and the next command writes `Boistefile.cue` in the current folder. I deduced this from the commands and did not run it.
   - Expected: a block that I can paste twice.
   - Fix: use `mkdir -p`.

7. `[minor]` `[doc]` `docs/getting-started.md:225-244`
   - What happened: step 10 explains how to fetch again, but no step explains how to send later changes of the Mac into the sandbox.
   - Expected: the return trip for the second weekend.
   - Fix: add the push of step 8 and a `git pull` in the sandbox as a short "next time" note.

8. `[minor]` `[doc]` `README.md:30`
   - What happened: "A token in `secrets` is a placeholder: the real value stays on the Host, unless the declared host sends the header back." I do not understand this, and it is in the summary.
   - Expected: plain words in "In short".
   - Fix: keep the simple idea here and leave the exception to "What stays open", which already has it.

9. `[minor]` `[doc]` `docs/sandbox/how-to-sign-in-to-claude-code.md:74` (off path, seen during a check)
   - What happened: "The sign-in is in the volume, so a rebuild keeps it." The tutorial says "Expected, not verified: the sign-in stays in the volume `claude`, also after a rebuild."
   - Expected: the same certainty on the two pages.
   - Fix: add "expected, not verified" to line 74.

10. `[important]` `[replay-gap]` `README.md:59`
    - What happened: "A Mac with 8 GB is not tested."
    - Expected: to know if my Mac can do the first build.
    - Fix: run the tutorial once on an 8 GB Mac and record the result.

11. `[important]` `[replay-gap]` `docs/getting-started.md:213`
    - What happened: `la-boiste ssh first-sandbox -L 5173:localhost:5173` is for an npm server. The record in `docs/verification.md:121` used a Python server and `127.0.0.1` in place of `localhost`.
    - Expected: a run with `npm run dev`.
    - Fix: replay step 9 with a small npm website.

12. `[important]` `[replay-gap]` `docs/getting-started.md:157`
    - What happened: "Expected, not verified: the sign-in stays in the volume `claude`". Steps 6, 8 and 9 open several sessions, so this matters on the first day.
    - Expected: to know if I sign in one time or each time.
    - Fix: replay `claude`, `exit`, `la-boiste ssh`, `claude`.

## 11. What works well

- The README sends a reader with a Mac project to the tutorial, at the top and again in Quick start.
- The tutorial covers the full scenario with no forge, in numbered steps, with a list of the steps at the top.
- The documented output of `check` and the parts of `plan` are exactly what the CLI prints.
- GitHub Desktop and `git` are both explained.
- Step 1 explains `command not found`, the developer tools and Gatekeeper where I need them.
- "In the sandbox" and "On the Mac" are clear in each step.
- The test with `example.org` lets me see the protection work.
- The limits are honest: 8 GB, not verified items, allowed hosts that accept data.
- The warning to read `package.json` before I run the work on the Mac is concrete.
