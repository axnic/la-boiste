# Ana, round 2, run 202612241144

## 0. Context check

1. Notes about la boiste before reading the clean copy: **no**. My context held general user instructions, but nothing about this project except its name in the workspace path.
2. File read outside `<WS>`: **no**. I also ran `command -v msb git` and `sw_vers`.

Limits of this run:

- `<WS>/replays/` is **empty**. No stage B step could be compared with a real run.
- After the simulated reading, I searched `verification.md`, `commands.md`, `troubleshooting.md` and `how-to-sign-in-to-claude-code.md` to check claims. Ana did not read these. They are not in her log or her time.
- Minutes are estimates from the persona parameters, not measurements.

## 1. Verdict

"The tutorial is almost written for me: a folder on my Mac, no GitHub, and my work comes back as a branch. It is not a Docker Compose volume, but the README told me that in the first minute. I was not sure where to put the lines for Node.js 22, and nobody knows if my 8 GB Mac is enough."

## 2. Scores

**Doc score: 7.5/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 8 | Stage A done at about minute 24 of 30. The place of the Node.js 22 lines was a guess. |
| Ease | 8 | Three pages, one tutorial in order. Dense intro, and one link into a very dense table. |
| Clarity | 7 | Finding 1 (Node.js 22), finding 2 (0.0.x), the 8 GB sentence. |
| Time | 7 | Stage A fits. The full scenario takes about 41 minutes, more than one evening of 30. |

**Product confidence: 5/10.** Steps that limit it:

- 8 GB Mac: "not known to work".
- No replay for any step of stage B.
- Copy in and out with no forge, and the end of the Claude sign-in: "Seen, no command recorded".
- The sign-in after a new `la-boiste ssh`: not known. She meets this at step 8, minutes after she signs in.
- Node.js 22 with her project: no replay.

## 3. Reading log

| # | Page (words) | Part | Words | Mode | Min |
|---|---|---|---:|---|---:|
| 1 | README (1491) | Intro, In short | 214 | careful | 1.3 |
| 2 | README | Compatibility, Requirements, Install | 324 | careful | 1.9 |
| 3 | README | Quick start | 190 | skim | 0.4 |
| 4 | README | What it protects, What stays open | 371 | skim | 0.8 |
| 5 | getting-started (2306) | Intro | 215 | careful | 1.8 |
| 6 | README | Install | ~65 | return | 0.9 |
| 7 | getting-started | Before we start, steps 1 and 2 | 566 | careful, return | 3.8 |
| 8 | sandbox/reference (5422) | Image | 781 | skim | 2.2 |
| 9 | getting-started | End of step 2 | ~50 | return | 0.8 |
| 10 | getting-started | Steps 3 and 4 | ~300 | careful | 1.8 |
| | **First result: `check` and `plan` pass** | | | | |
| 11 | getting-started | Step 5 | ~94 | careful | 0.6 |
| 12 | sandbox/reference | Budget of the Host | 175 | careful | 1.5 |
| 13 | getting-started | Step 6 | 189 | careful, return | 1.6 |
| 14 | getting-started | Steps 7 to 11 | 809 | careful | 4.8 |

Page changes (0.5 min each) are included in the minutes.

| Total | Stage A | Full scenario |
|---|---:|---:|
| Reading, returns included | 15.7 | 24.2 |
| Searches (`mount`, `8 GB`) | 0.6 | 0.6 |
| Actions | 7.5 | 16.3 |
| **Total against 30** | **23.8** | **41.1** |

- Time to the first concrete result: about 24 minutes.
- Different pages: 3 (limit: 5).
- Wait time, apart: the build. The doc says about 1 minute on the test Mac, longer on a slower one. The doc gives no time for the installs or for `npm install`.

I set "Goal" on stage A, as the brief defines it. The full scenario passes the budget by about 11 minutes. The tutorial warns about this: "It takes about 30 minutes after Install".

**Path:** README → getting-started → README (told to do Install first) → getting-started → sandbox/reference (Node.js 22) → getting-started → sandbox/reference (8 GB) → getting-started. Neither visit to the reference gave her anything new to do.

**Hidden critical information:** none that stopped her. The reference says a `node` in `tools` comes first in the `PATH`. This is useful, but it is in the middle of a long table cell.

**Found too late:** nothing important. The "no folder mount" limit comes at minute 1.

## 4. Assistant moments

None. She stays under her limits in stage A. The most probable moment is about minute 17, at step 2, if her guess for Node.js 22 fails. She would then paste the request of her persona file without change.

Difficulties for an assistant:

- The place of the Node.js 22 lines is not given, and a wrong place passes `check` (finding 1).
- The request asks for changes "in my folder on the Mac, as with a Docker Compose volume". A good assistant must say no and propose the `git fetch` flow. The `mounts` key can tempt a weak one to invent a folder mount.
- The tutorial names (`my-site`, `site.git`, 5173) must change in several commands.

## 5. Stage A: success, with one guess

Files in `<WS>/work/ana/`:

- `first-sandbox/Boistefile.cue`: her file, the tutorial file with Node.js 22.
- `node24/`, `attempt-outside/`, `nolib/`, `typo/`: variants to test probable mistakes.

**`check`:** the same output as the tutorial, line for line. `Result: 8 passed, 1 skipped. first-sandbox is ready: la-boiste start`

**`plan`:** `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`, as the tutorial says.

- Allowed hosts: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `registry.npmjs.org`, all on 443. Same list as the doc.
- Volumes: `claude` on `/home/agent/.claude`, `work` on `/home/agent/work`. No folder of the Mac, no secret.
- Node.js 22: **not visible**. The only sign is one more build host, `nodejs.org:443`.

**Guess:** the two Node.js lines go inside `sandbox: ... & { }`, under `#mise: git`. The tutorial does not say it.

| Variant | `check` | `plan` |
|---|---|---|
| Tutorial file (Node.js 24) | 8 passed | hash `49efc1e17011` |
| Lines inside `sandbox` | 8 passed | hash `21977163d360`, `nodejs.org` present |
| **Same lines at the end of the file** | **8 passed** | **hash `49efc1e17011`: lines ignored, Node.js 24** |
| Inside, without `libatomic` | 8 passed | builds; the doc says that Node.js then does not work |
| Typo `tool` for `tools`, inside | fails, `field not allowed`, exact line shown | not run |

## 6. Stage B

No replay exists, so the last column is always "gap". The status comes from `docs/verification.md`, or from the page named.

| # | Command | What the doc said | Status | Replay |
|---|---|---|---|---|
| 1 | `curl -fsSL https://install.microsandbox.dev \| sh -s -- --version 0.8.5`, the two `PATH` lines, the release block of README step 3, then the three `--version` | Clear. Covers `PATH`, checksum, Gatekeeper and developer tools. | No status searched for the install script | gap |
| 2 | `cd ~/first-sandbox && la-boiste start`, answer `y` | Question, duration and final message are given | Build of `claude` only: 67 s (reference, Measures) | gap |
| 3 | `la-boiste ssh`, `curl -sS https://example.org/`, `claude`, open the URL, paste the code, `/exit`, `exit` | Clear, with a troubleshooting link | URL: verified. Pasted code and session: seen, no command recorded | gap |
| 4 | `cd ~/code/my-api && git status`, commit, `git branch --show-current` | Clear for a project that already uses git | Not applicable | gap |
| 5 | `la-boiste ssh first-sandbox -- git init --bare /home/agent/work/my-api.git` | Clear; she changes the names | Seen, no command recorded | gap |
| 6 | `GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/first-sandbox/ssh_config" git push ssh://first-sandbox/home/agent/work/my-api.git main` | Long, but it copies | Seen, no command recorded | gap |
| 7 | `la-boiste ssh first-sandbox`, then `git clone -b main ~/work/my-api.git ~/work/my-api`, `cd ~/work/my-api`, `npm install`, `claude` | Clear, with an example prompt that asks for a branch and a commit | Clone: seen. Her `npm install`: gap | gap |
| 8 | Second terminal: `la-boiste ssh first-sandbox -L 3000:localhost:3000`, `cd ~/work/my-api`, `npm run dev`, open `http://localhost:3000` | Clear: "use this port in the two places" | Verified with `127.0.0.1` and a Python server | gap |
| 9 | Sandbox: `git push origin agent-work`. Mac: `cd ~/code/my-api`, the `git fetch --no-tags ... agent-work:agent-work` line, `git log -p main..agent-work`, `git merge agent-work` | Very clear, with what to read before running | Seen, no command recorded | gap |
| 10 | `exit`, `la-boiste stop first-sandbox` | Clear, and it says why the name is needed | Stop: 0.4 s (reference, Measures) | gap |

**Where she hesitates on her real Mac**

- *Versions:* what to do if the install gives 0.0.x (finding 2).
- *Memory:* the doc speaks about the build. It does not say what to expect after it, with the 2G sandbox, VS Code and a browser open.
- *Gatekeeper, `PATH`, developer tools:* well covered in step 1.
- *`.env`:* it stays out of Git, so the API has no `.env` in the sandbox (finding 5).
- *Words:* "placeholder", "forge" (explained by its examples), "Seen, no command recorded", "set syntax", "Wolfi".

## 7. Replay gaps

The whole folder is empty. In order of value for Ana:

1. `la-boiste start`, first build, on an **8 GB** Mac: does it finish, how long, does the Mac swap?
2. Full install on a new Mac: the output of the msb script, any macOS prompt, the version that `releases/latest` gives.
3. `claude` sign-in, `exit`, new `la-boiste ssh`, `claude`: does it ask again?
4. `git init --bare`, `git push`, `git clone`, agent commit, `git push`, `git fetch`: full output, and any host key question.
5. The build with Node.js 22 and `libatomic`, then `node --version` and `npm install` in an SSH session.
6. `-L 3000:localhost:3000` with a Fastify server on its default address.
7. `la-boiste stop first-sandbox`, then a second `start`.

## 8. Answers to the questions

1. **What is it, and is it for me?** "A command that puts Claude Code in a small separate computer inside my Mac, with only the internet sites that I list. Yes, it is for me, if my 8 GB are enough."
2. **Where does my project live?** "In the sandbox, as a Git copy in the volume `work`. My folder on the Mac does not change while the agent works. The agent pushes a branch, I fetch it, I read it, and I merge it. It is not Docker Compose: I do not see the changes at once in VS Code. I can see the running site at once through the port. I lose the live view, but nothing enters my folder before I read it."
3. **What can Claude Code touch on my Mac?** "Not my files, my SSH keys or my browser passwords. It can change the copy of my project, and it can read everything that I commit. It can read its own Claude sign-in. It can send my code to Claude or npm. The danger comes back if I run its code on my Mac without reading it." The README names files and SSH keys. She deduces the browser passwords from "does not see your files".
4. **Does an 8 GB Mac work?** "Nobody knows. The README says 'not known to work'. The build uses up to 4G, then the sandbox up to 2G. The advice is to close the other applications during the first build."

## 9. Journal

| Min | Event |
|---:|---|
| 0 | README. The bold sentence says what I want. |
| 1 | "The sandbox does not see your folders." Not like Compose. Disappointed, but there is a tutorial for my case. |
| 2 | "A Mac with 8 GB is not known to work." I nearly stop. It is free, so I try. |
| 3 | Quick start sends me to the tutorial. Good. |
| 5 | The tutorial intro is one heavy block. "Seen, no command recorded"? I skip to the steps. |
| 6 to 10 | Back to the README to install, then step 1. The Gatekeeper help reassures me. |
| 13 | I paste the file. My project uses Node.js 22: the lines are there, but where do I put them? |
| 16 | The Image table is too dense. I go back and guess: under the other `#mise` line. |
| 21 | `check` is identical to the page. I feel safe. |
| 24 | `plan` shows the four hosts. I cannot see Node.js 22. |
| 27 | Step 5, the 8 GB sentence again, and one more link that says the same thing. |
| 31 | Sign-in. My evening budget is finished. I continue because each step works on paper. |
| 36 | Push and clone. I change `my-site`, `site.git` and the port. |
| 41 | I fetch the branch, read it, merge it, and stop. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` `repo/docs/getting-started.md:70`
   - Quote: "For Node.js 22, add `#mise: tools: node: "22"` and `#mise: packages: {libatomic: true}` before the build"
   - What happened: the text says when, not where. At the end of the file, the lines pass `check` and are ignored: the image hash is the same as with Node.js 24. The user gets the wrong version with no message.
   - Expected: lines that I can copy to a known place, and a way to check the result.
   - Fix: put the two lines as comments inside the `sandbox` block of the file, and add `node --version` to step 8.

2. `[severity: important]` `[type: doc]` `[goal: 2]` `repo/docs/getting-started.md:28`
   - Quote: "If the install gives 0.0.x, 0.1.0 is not released yet."
   - What happened: this is a dead end. The page says that its file needs 0.1.0, then gives no action. It matters only if the latest release is still 0.0.x, which I could not check.
   - Expected: what to do in this case.
   - Fix: release 0.1.0 before publishing this page and delete the sentence, or say which version of the tutorial to follow.

3. `[severity: minor]` `[type: product]` `[goal: 2]` `repo/docs/getting-started.md:82`
   - Quote: "first-sandbox is ready: la-boiste start"
   - What happened: `check` prints this for a file with `#mise` at the top level, where it has no effect. The same typo inside `sandbox` is refused with a very good message. `plan` shows only `dockerfile = "inline"` and a hash, so the tools of the image are not visible.
   - Expected: a warning, or the tools in the plan.
   - Fix: make `check` refuse or warn about a definition such as `#mise` at the top level.

4. `[severity: minor]` `[type: doc]` `[goal: 3]` `repo/docs/getting-started.md:131`
   - Quote: "Not known ([Requirements](../README.md#requirements)): on a Mac with 8 GB of memory, close the other applications during the first build"
   - What happened: the sentence mixes a status and an instruction, so I do not know what is "not known". The linked section repeats the same advice. Nothing speaks about the work after the build.
   - Expected: a simple sentence, and what to expect with VS Code and a browser open.
   - Fix: write "La boiste was never tested on a Mac with 8 GB. If you try, close the other applications during the build; after it, the sandbox uses up to 2G."

5. `[severity: minor]` `[type: doc]` `[goal: 2]` `repo/docs/getting-started.md:179`
   - Quote: "The `.gitignore` file keeps `node_modules` and `.env` (a file of passwords) out of the repository."
   - What happened: this is right, but an API that needs a `.env` then fails in the sandbox at `npm run dev`, and the tutorial does not say why.
   - Expected: one sentence about it.
   - Fix: add in step 8 "If your project needs a `.env`, create one in the sandbox with test values only: the agent can read it."

6. `[severity: minor]` `[type: doc]` `[goal: 1]` `repo/README.md:152`
   - Quote: "It sees only its volumes and the Host files that you mount."
   - What happened: line 34 says that the sandbox does not see my folders. Here "that you mount" makes a Docker Compose user think that a project folder can be mounted. The clear rule, "La boiste does not mount a folder of the Host in the sandbox", is in `docs/sandbox/how-to-work-on-a-project.md:16`, which Ana does not open.
   - Expected: the same clear rule in the README.
   - Fix: add to line 34 "You cannot mount a project folder as with Docker Compose: you see the changes on your computer after a `git fetch`."

7. `[severity: minor]` `[type: doc]` `[goal: 2]` `repo/docs/getting-started.md:3`
   - Quote: "Seen, no command recorded: the copy in and out with Git and no forge, the sign-in of Claude Code and a session with a prompt."
   - What happened: the first paragraph mixes the summary, the duration and three levels of test status. A second-language reader does not understand "Seen, no command recorded" and skips the block.
   - Expected: what we do, how long it takes, then the steps.
   - Fix: keep two sentences and the list of steps, and move the test status to the end of the page in plain words.

8. `[severity: minor]` `[type: doc]` `[goal: 2]` `repo/docs/getting-started.md:223`
   - Quote: "The port forward is verified with `la-boiste ssh` on a MicroVM"
   - What happened: the tutorial command uses `localhost` as the target. The recorded test in `docs/verification.md:132` used `127.0.0.1`.
   - Expected: the verified command and the tutorial command are the same.
   - Fix: use `-L 5173:127.0.0.1:5173` in the tutorial, or record a run with `localhost`.

9. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `repo/README.md:60`
   - Quote: "A Mac with 8 GB is not known to work."
   - What happened: the limit is clear and in time, so it is not a doc defect. It blocks my decision.
   - Expected: one real result.
   - Fix: record the first `start` on an 8 GB Mac, or in a similar memory limit.

10. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `repo/docs/getting-started.md:157`
    - Quote: "Expected, not known: the sign-in stays in the volume `claude`, also after a rebuild."
    - What happened: the tutorial signs in at step 6, exits, and opens a new session at step 8, so every reader meets this question.
    - Expected: a known answer.
    - Fix: record sign-in, `exit`, `la-boiste ssh`, `claude`.

11. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `repo/docs/getting-started.md:181`
    - Quote: "## Step 8: Copy the project into the sandbox"
    - What happened: `<WS>/replays/` is empty, so steps 5 to 11 have no recorded output to compare.
    - Expected: one recorded run of the full tutorial.
    - Fix: record the tutorial from step 5 to step 11.

## 11. Out of scope

| Wanted | Limit stated in | Exact sentence | Minute | In time? | Finding |
|---|---|---|---:|---|---|
| Project folder mounted as in Docker Compose, changes seen at once in VS Code | `README.md:34` | "The sandbox does not see your folders. Code goes in and out with Git, through a forge (GitHub, GitLab) or with no forge." | 1 | in time | 6 (wording only) |
| Be sure that 8 GB is enough | `README.md:60` | "A Mac with 8 GB is not known to work." | 2 | in time | 4 (wording), 9 |
| An agent that cannot send my code to any other place | `README.md:32` | "An allowed host, for example GitHub or the Claude API, accepts data for any account." | 1 | in time | none |
| Open the volume folder in VS Code instead of using Git | `README.md:175` | "Do not open the folder of a volume with `git`, an editor or Finder." | 3 | in time | none |

Opinion: the Git flow is a fair price. It makes me read the changes before they enter my folder, which is why I want a sandbox.

## 12. What works well

- README "In short": what it is, what it protects, what stays open and where the project lives, in one minute.
- The first line of Quick start, which sends a person with a project to the tutorial.
- A tutorial for a project that is **not on GitHub**, from the install to the merge.
- The outputs of `check` and `plan` in the tutorial are identical to the real ones.
- Step 1 covers `PATH`, developer tools and Gatekeeper where they happen.
- The `curl https://example.org/` test: I see the protection work myself.
- Step 10 says what to read before running the code: `scripts`, new dependencies, `.vscode/`.
- The error message for a wrong field inside `sandbox` shows the exact line.
- The doc says "not known" when it does not know. I trust the rest more.
