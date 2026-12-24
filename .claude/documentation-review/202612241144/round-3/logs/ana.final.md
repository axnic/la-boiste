# Report: Ana, round 3 (run 202612241144)

The same report is in `$TMPDIR/tmp.gi4XtY0UFS/ana.md`.

## 0. Context check

1. Notes about la boiste in my context before I read the clean copy: **no**. The context held general user instructions and tool lists only. The folder names told me that this is a documentation review.
2. File read outside `<WS>`: **no**. I listed the folder of the report (it holds `assist/` and `logs/`) and opened nothing in it.

## 1. Verdict

"I understand what it is, and the tutorial is almost exactly my case: a Node project in a Mac folder, no GitHub. But the version that the tutorial needs is not released, my 8 GB Mac is 'not known to work', and I do not know how to send my own later edits to the sandbox. I would wait for 0.1.0."

## 2. Scores

**Doc score: 6.5/10**

| Sub-score | /10 | Why |
|---|---:|---|
| Goal | 6 | Stage A passes in about 20 minutes. The complete evening needs about 39 minutes against 30, so the brief limits this score to 6. |
| Ease | 7 | One tutorial covers the whole path. The release problem sends me to two more pages, for developers. |
| Clarity | 7 | Commands copy as they are, and the outputs of `check` and `plan` match. One link does not give what it promises. |
| Time | 6 | Over budget. The tutorial does announce "about 30 minutes after Install". |

**Product confidence: 4/10.** Steps that limit it:

- 0.1.0 is not released, so the normal install cannot run the tutorial today.
- 8 GB of memory: not known to work.
- No replay exists for any step (`replays/` is empty).
- Sign-in, session with a prompt, and copy in and out: done once by the maintainer, with no command recorded.
- It is not known that the sign-in stays after a new `la-boiste ssh`.

## 3. Reading log

All times are estimates from the persona parameters. A page change is included in its row.

| # | Page and part | Words of page | Words read | Mode | Min |
|---|---|---:|---:|---|---:|
| 1 | README, top and "In short" | 1500 | 260 | careful | 1.5 |
| 2 | README, Compatibility to Install | | 339 | careful | 2.0 |
| 3 | README, first line of Quick start, "What it protects" | | ~400 | skim | 0.9 |
| 4 | getting-started, summary and headings | 2381 | ~170 | careful | 1.5 |
| 5 | getting-started, Before we start, step 1 | | 270 | careful | 1.6 |
| 6 | README, Install | | ~70 | return | 0.9 |
| 7 | how-to-install, "Build la-boiste from the source" | 1064 | ~80 | skim | 0.7 |
| 8 | CONTRIBUTING, Development environment | 1334 | ~200 | careful | 1.7 |
| 9 | getting-started, step 1 | | ~35 | return | 0.7 |
| 10 | getting-started, step 2 | | 342 | careful | 2.0 |
| 11 | getting-started, steps 3 to 5 | | 394 | careful | 2.3 |
| 12 | getting-started, step 6 | | 189 | careful | 1.1 |
| 13 | getting-started, steps 7 and 8 | | 394 | careful | 2.3 |
| 14 | getting-started, steps 9 to 11 | | 417 | careful | 2.5 |
| 15 | cli/commands.md, "Files and code in and out with no forge" | 10000 | ~250 | skim | 1.1 |
| 16 | getting-started, step 10 | | ~40 | return | 0.5 |
| 17 | getting-started, next steps and status | | 202 | skim | 0.4 |

| Total | Min |
|---|---:|
| Reading and page changes, without returns | 21.6 |
| Returns (3) | 2.1 |
| Searches (2: "8 GB", "pull") | 0.6 |
| Actions (install 3.0, file 2.0, `check` 0.3, `plan` 0.7, start 0.5, sign-in 2.0, copy in 2.5, dev server 1.0, get back 2.5, stop 0.3) | 14.8 |
| **Total against 30** | **39.1 (over)** |

- **Wait time, apart:** no replay, so not measured. The tutorial says about 1 minute for the build on the test Mac, and more on a slower Mac or network. The downloads have no announced duration.
- **First concrete result** (`check` passes): about minute 20.
- **Different pages:** 4 before the first result, 5 in total.
- The time to build from the source is not counted. I would not do it.

**Path:** README → getting-started → README (return: step 1 sends me to Install) → how-to-install → CONTRIBUTING → getting-started (return: I do not want to build from the source) → commands.md → getting-started (return: the linked section did not answer).

**Hidden critical information:** none that blocks stage A.

**Information found too late:** the latest release is too old for the tutorial. README says it in step 4 of Install, after the installs of msb and la boiste.

**Findability**

| Fact | Pages | Returns |
|---|---:|---:|
| What it is, and that my folder is not mounted | 1 | 0 |
| 8 GB of memory | 1 | 0 |
| A Boistefile for my case, with npm and Node.js 22 | 2 | 0 |
| Port 3000 in my browser | 2 | 0 |
| Get the work back | 2 | 0 |
| Send later edits of the Mac to the sandbox | 3, not found | 1 |

## 4. Assistant moments

**Minute 11, `CONTRIBUTING.md`, Development environment.** I need 0.1.0, it is not released, and the other way needs mise, Go and a C compiler. I type:

```text
I have a small Node.js API (TypeScript, Fastify, npm) in a folder on my Mac. It is not on GitHub. I want to try Claude Code on it, but it must not touch my other files or my SSH keys. I found "la boiste", in the repository of the current folder. Help me set it up: tell me what to install, write the configuration file that I need, and tell me what to type, in order. I want to see the changes of the agent in my folder on the Mac, as with a Docker Compose volume.
```

Risks for an assistant:

- It can use the release and the set syntax together, which the tutorial says do not match.
- It can propose a folder mount, as with Docker. The documentation says clearly that this is not possible.
- It can start from the quickstart, which opens GitHub and does not open npm.

## 5. Stage A: success

**Files:** `work/ana/first-sandbox/Boistefile.cue`, the block of step 2 with the two Node.js 22 lines enabled and my name and email. `work/ana/node24/Boistefile.cue` is the block as it is, for comparison.

- **`check`:** both the block as copied and my version give `Result: 8 passed, 1 skipped. first-sandbox is ready: la-boiste start`. The output of the block is the same as in the tutorial.
- **`plan`:** two volumes (`work`, `claude`) and one sandbox with 2 CPUs and 2G. `allow_outbound` has the three Claude hosts and `registry.npmjs.org:443`, as in the tutorial. The last line is the same: `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`
- **Difference:** with Node.js 22, `build_allow_outbound` also has `mise-versions.jdx.dev`, `nodejs.org` and `tuf-repo-cdn.sigstore.dev` (finding 6).
- **Limit of this test:** the binary of the workspace prints `la-boiste version dev`. It is not the release that Ana would download.

**Guessed:** nothing in the file.

## 6. Stage B

No replay exists, so no output below was seen. Each step is a replay gap.

| # | Commands, from the documentation | What the documentation says | Status in the documentation |
|---|---|---|---|
| 1 | The commands of README Install, steps 1 to 3, then `msb --version`, `la-boiste --version`, `git --version` | PATH, Gatekeeper (`xattr`) and the developer tools window are explained. It also says that 0.1.0 is not released. **Ana stops here today.** | The tutorial says "tested on macOS with Apple Silicon" |
| 2 | In `~/first-sandbox`: write the file, `la-boiste check`, `la-boiste plan`, `la-boiste start`, then `y` | Question `Validate N change(s) and 1 build(s)? [y/N]`, build of about 1 minute, final message | 8 GB: not known |
| 3 | `la-boiste ssh`, `claude`, open the URL, paste the code, `/exit`, `exit` | URL and code are explained, with a troubleshooting link | Seen once, no command recorded |
| 4 | In `~/code/my-api`: `git status`, commit, `git branch --show-current` | The project must be a Git repository. Mine is one. | Ordinary Git |
| 5 | `la-boiste ssh first-sandbox -- git init --bare /home/agent/work/site.git`, then the `git push` of step 8 from `~/code/my-api` | Complete commands. "bare" is not explained. | Seen once, no command recorded |
| 6 | `la-boiste ssh first-sandbox`, then `git clone`, `npm install`, `node --version`, `claude` | Complete, with an example prompt that asks for the branch `agent-work` | Seen once, no command recorded |
| 7 | `la-boiste ssh first-sandbox -L 3000:localhost:3000`, then `cd ~/work/site && npm run dev`, open `http://localhost:3000` | The example uses 5173 and says how to change it | Verified with a Python server |
| 8 | Sandbox: `git push origin agent-work`. Mac: the `git fetch` of step 10, `git log -p main..agent-work`, `git merge agent-work` | Complete. It says to read before running, and names `package.json` and `.vscode/`. | Seen once, no command recorded |
| 9 | `exit`, then `la-boiste stop first-sandbox` | Complete, from any folder | No replay |

Step 2 comes before step 4 because the project can only enter a sandbox that runs. The tutorial has this order too.

**Where Ana does not know what to do on her Mac:**

- Version: wait, or build from the source with tools that she does not know.
- Memory: 8 GB is "not known to work". The advice is to close the other applications, but VS Code and a browser are part of her work.
- Later edits: no command to bring a new commit of the Mac into the clone in the sandbox.
- Words: "bare", "ADE", "strict mode", "placeholder". The glossary has ADE and placeholder.

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| README Install, steps 1 to 4 | Clean Apple Silicon Mac, release 0.1.0 | Each output, the duration, no Gatekeeper window |
| `la-boiste start`, first time | Tutorial file with Node.js 22, if possible on 8 GB | The question, the progress, the duration, the peak memory |
| `la-boiste ssh`, then `claude` | First sign-in, then a second session after `exit` | The URL, the code, and if the sign-in stays |
| `git init --bare` through `ssh`, then `git push` | Local project, no forge | Any SSH question about the host key, the push output |
| `git clone`, `npm install`, a prompt | Fastify and TypeScript project, Node.js 22 | `npm install` works with only the npm host open |
| `la-boiste ssh first-sandbox -L 3000:localhost:3000`, `npm run dev` | Node.js server that listens on localhost | The page in the browser of the Mac |
| `git push origin agent-work`, then `git fetch` | Return of the work | The branch in the Mac repository |
| `la-boiste stop first-sandbox`, then `start` | Second evening | No build, the project is still there |

## 8. Answers to the persona questions

1. **What is it, and is it for me?** It is a command that starts a small virtual machine where Claude Code works alone, with only the internet hosts that I choose. The need is mine. The state of the project (no 0.1.0, 8 GB not known) is not ready for me this week.
2. **Where does my project live?** A Git copy lives in a volume of the sandbox. The original stays in `~/code/my-api`. The work comes back as a branch that I fetch, read and merge. It is **not** what I expected from Docker Compose: VS Code does not show the changes at once. README says this at the start ("The sandbox does not see your folders"), so I was not surprised late.
3. **What can Claude Code touch on my Mac?** Not my files, SSH keys or browser passwords. It can write in its own volumes, which are folders of my Mac under `~/.microsandbox/volumes/`, so I must not open them with VS Code, git or Finder. It can read all the code that I push, and it can send it to the hosts that I open. Code that it wrote can run on my Mac if I merge it and run it without reading.
4. **Does my 8 GB Mac work?** Nobody knows. The documentation says "not known to work": 2G for the sandbox, and up to 4G more during a build.

## 9. Journal

| Min | What happens |
|---:|---|
| 0 | I read the top of README. I understand it. "The sandbox does not see your folders": not like Docker, but it is clear. |
| 2 | Requirements: "A Mac with 8 GB is not known to work". I am worried, but I continue. |
| 3 | Install has numbered steps and commands to copy. Good. |
| 6 | I installed both tools. Step 4 wants 0.1.0 and says that it is not released. Why did I install it? |
| 8 | The tutorial has my exact case: no forge, `npm run dev`. I am happy. |
| 9 | Step 1 says to wait or to build from the source. I follow the link. |
| 11 | mise, Go, cgo, cross-compile. This is not for me. I ask an assistant, or I stop. The rest supposes that I have 0.1.0. |
| 15 | I copy the block and remove two `//` for Node.js 22. Easy. |
| 20 | `check` passes, with the output of the tutorial. |
| 23 | `plan` shows only Claude and npm. This reassures me. |
| 27 | Start and sign-in. "Expected, not known": I read this sentence twice. |
| 30 | My evening is over. The project is not in the sandbox yet. |
| 36 | Port 3000 is easy to adapt. The work comes back as a branch. |
| 38 | I want to send my own new edit. The link gives the first copy only. I go back with no answer. |
| 39 | `stop`. |

## 10. Findings

1. `[severity: blocker]` `[type: maintainer-decision]` `[goal: 2]` `README.md:96`, `docs/getting-started.md:28`
   - What happened: the install gives the latest release, but the tutorial needs a version that does not exist. Quotes: "la boiste 0.1.0 or newer (0.1.0 is not released yet)" and "Wait for the release of 0.1.0, or build la boiste from the source".
   - Expected: the normal install gives a version that runs the tutorial.
   - Fix: release 0.1.0 before publishing these pages, or give a tutorial file that works with the current release.

2. `[severity: important]` `[type: doc]` `[goal: 2]` `README.md:84` and `README.md:96`
   - What happened: I learn that the release is too old only after I install it. Step 3 says "Download the latest release of `la-boiste`" with no warning, and the warning is at the end of step 4.
   - Expected: the warning before step 1, and at the top of the tutorial.
   - Fix: until 0.1.0 is released, put a short note at the start of Install and in the "In short" of the tutorial.

3. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/getting-started.md:245`, `docs/cli/commands.md:547`
   - What happened: the text promises "To send later changes of the Mac into the sandbox, see [Files and code in and out with no forge]". That section shows the first push and the clone, and never says how to update the clone that exists. A search for `git pull` in `docs/` and `examples/` finds nothing.
   - Expected: the commands for the second evening.
   - Fix: add to step 10 the second `git push` from the Mac, then `git pull` on `main` in `~/work/site`.

4. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/getting-started.md:135`
   - What happened: "Not known ([Requirements](../README.md#requirements)): on a Mac with 8 GB of memory, close the other applications during the first build". This mixes a status and an instruction, so I do not know if 8 GB is unknown or if closing the applications is enough.
   - Expected: two sentences.
   - Fix: write "La boiste is not known to work on a Mac with 8 GB. If you try, close the other applications during the first build."

5. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/getting-started.md:28`
   - What happened: the paragraph about versions ends with "If one of them fails:", after two sentences about the release. "them" is far from the three commands.
   - Expected: the version rule and the errors in two paragraphs.
   - Fix: start a new paragraph with "If one of the three commands fails:".

6. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/getting-started.md:123`
   - What happened: the text lists the build hosts as "the Wolfi base and its packages (Chainguard and its Cloudflare storage), mise (GitHub), and the npm packages". With the Node.js 22 option of the same tutorial, my plan also shows `mise-versions.jdx.dev`, `nodejs.org` and `tuf-repo-cdn.sigstore.dev`.
   - Expected: a word about these three hosts.
   - Fix: add "With Node.js 22, the list also has three hosts for the download of Node.js."

7. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/getting-started.md:74` and `docs/getting-started.md:76`
   - What happened: line 74 is one long paragraph with the differences from the quickstart, the name, and Node.js 22. The name is explained two times: "replace `Your Name` and `you@example.com` with your own values if you want" and "replace `Your Name` and `you@example.com`, and save".
   - Expected: a short list of the edits to make.
   - Fix: replace the two paragraphs with a list of two edits (name and email, Node.js 22), and shorten the comparison with the quickstart.

8. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/getting-started.md:187`
   - What happened: "Git uses it to push to a repository in the sandbox", then `git init --bare`. I do not know "bare", or why there is a `site.git` and also a `site`.
   - Expected: one sentence about the two copies.
   - Fix: add "`site.git` is the exchange point between the Mac and the sandbox. The agent works in the clone, `site`."

9. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/getting-started.md:161`
   - What happened: "Expected, not known: the sign-in stays in the volume `claude`, also after a rebuild." The first words are hard to understand in the middle of a step.
   - Expected: a plain sentence.
   - Fix: write "The sign-in should stay in the volume `claude`, but this is not tested."

10. `[severity: minor]` `[type: doc]` `[goal: 3]` `README.md:44`
    - What happened: the table says "v0.1.x | Built and tested", and line 96 says that 0.1.0 is not released.
    - Expected: the same status in the two places.
    - Fix: mark v0.1.x as "not released yet" in the table.

11. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `docs/getting-started.md:277`
    - What happened: "did not keep the commands of that run". No replay covers any step of stage B.
    - Expected: one recorded run of the complete tutorial.
    - Fix: record the runs of section 7, first the complete tutorial with a Node.js project.

12. `[severity: important]` `[type: replay-gap]` `[goal: 3]` `README.md:60`
    - What happened: "A Mac with 8 GB is not known to work." This decides if I can use the tool. The status is clear, so it does not lower the doc score.
    - Expected: a result.
    - Fix: run the first build and a session on an 8 GB Mac, or measure the peak memory of the builder.

## 11. Out of scope

| What I wanted | File and sentence | Minute | In time? | Finding |
|---|---|---:|---|---|
| My folder mounted, with changes visible at once in VS Code | `README.md:34`: "The sandbox does not see your folders." | 1 | In time | None |
| Certainty for 8 GB | `README.md:60`: "A Mac with 8 GB is not known to work." | 2 | In time | 12 (replay) |
| A guarantee that my code cannot leave | `README.md:32`: "An allowed host, for example GitHub or the Claude API, accepts data for any account." | 1 | In time | None |
| Open the volume in VS Code instead of using Git | `README.md:175`: "Do not open the folder of a volume with `git`, an editor or Finder." | 4 | In time | None |

Opinion: I miss the live folder, but the reason is good. A branch that I read before I merge is safer for a person who is afraid of agents.

## 12. What works well

- The tutorial is one page for the whole path, for a project with no forge. Keep this case as the main one.
- The block of step 2 copies as it is and passes `check`. The outputs of `check` and `plan` in the text match the real ones.
- "In short" in README says early that the sandbox does not see my folders.
- README Quick start sends a person with a Mac project to the tutorial in its first line.
- Node.js 22 needs only two `//` removed, and the comment is in the file.
- The `curl` to `example.org` in step 6 lets me see the protection.
- Step 10 says to read the changes before running them, and names the dangerous files.
- The common install problems (PATH, developer tools, Gatekeeper) are where I meet them.
- The status of what is not tested is honest.
