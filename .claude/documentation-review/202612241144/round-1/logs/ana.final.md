# Ana: report, run 202612241144, round 1

## 0. Context check

1. Before I read the clean copy, did my context contain notes about la boiste? **No.** (My context had general user instructions and tool notes, none about la boiste.)
2. Did I read a file outside `<WS>`? **No.** (I only listed the report folder.)

Conditions of this run:

- `<WS>/replays/` is **empty** (0 files). No step of stage B has a replay. All are replay gaps, and no wait time was measured.
- Times are estimates from the persona parameters. Only word counts are measured.
- After the simulated reading, I searched some pages that Ana does not open, to check claims. These facts are marked "check, not Ana". They are not used in her path.

## 1. Verdict

"I understand what it is, and the tutorial is almost made for me: a project on my Mac, no GitHub, commands to copy. But it took much more than my evening, it does not say what to do for my Node 22, and nobody knows if my 8 GB Mac is enough."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Why |
|---|---:|---|
| Goal | 6 | Stage A is done at about minute 23, in the budget. The full scenario needs about 49 minutes, so the budget rule caps this score at 6. |
| Ease | 8 | One tutorial has nearly all the path. Two facts (Node version, memory) need a dense reference page. |
| Clarity | 7 | Steps are precise, and `check` and `plan` match the text. The Node 22 trap, the version numbers and the "verified" claims are not consistent. |
| Time | 6 | About 49 minutes for a budget of 30. |

**Product confidence: 5/10.** Limited by:

- 8 GB of memory: "not known to work". This is her Mac.
- No replay of any step: install, `start`, sign-in, `git push`, port forward, `git fetch`, `stop`.
- Node.js 22 in the sandbox: `check` passes, but the library page says that Node.js did not work without `libatomic`.
- The sign-in after a new `la-boiste ssh`: "Expected, not known".

## 3. Reading log

| # | Page | Words | Words read | Mode | Minutes |
|---|---|---:|---:|---|---:|
| 1 | `README.md` | 1496 | about 820 careful, 680 skimmed | careful, then skim | 6.3 |
| 2 | `docs/getting-started.md`, top to step 4 | 2221 (page) | 979 | careful | 5.8 |
| 3 | `README.md`, Install | | about 300 | return | 2.3 |
| 4 | `docs/getting-started.md`, steps 1 to 4 | | partial | return | 1.0 |
| 5 | `docs/getting-started.md`, steps 5 to 11 | | 1242 | careful | 7.3 |
| 6 | `docs/sandbox/reference.md`, Budget of the Host and Measures | 5306 (page) | 390 | skim | 0.9 |
| 7 | `docs/getting-started.md`, step 5 | | partial | return | 1.6 |
| 8 | `docs/sandbox/reference.md`, Image | | 757 | skim | 1.7 |
| 9 | `docs/getting-started.md`, step 8 | | partial | return | 1.6 |

| Total | Minutes |
|---|---:|
| Reading | 22.0 |
| Page changes (3) | 1.5 |
| Searches (1, `node`) | 0.3 |
| Returns (4) | 6.5 |
| Actions (install 4, file 2, `check` and `plan` 1.5, stage B 11.5) | 19.0 |
| **Total** | **about 49, budget 30: exceeded** |
| Wait time, apart | Not measured. The doc says about 1 minute for the build on the test Mac, "some minutes" for the Apple tools. |

- First concrete result (`check` passes): about minute 21, after 2 different pages (limit 5).
- `plan` read, stage A done: about minute 23.
- Budget used up: about minute 30, just before the sign-in.
- Different pages: 3. Returns: 4.

**Path**

1. README.
2. Tutorial. The README sends her there twice: "To work on a project of your Mac, follow the tutorial instead".
3. README, Install (return). Reason: tutorial step 1 needs the install steps, which are only in the README.
4. Tutorial (return). Reason: continue.
5. Sandbox reference, Budget of the Host. Reason: her 8 GB.
6. Tutorial (return). Reason: continue.
7. Sandbox reference, Image. Reason: Node.js 22.
8. Tutorial (return). Reason: continue.

**Findability**

| Fact | Pages | Returns | Found |
|---|---:|---:|---|
| What it is | 1 | 0 | Yes |
| Folders are not mounted | 1 | 0 | Yes, `README.md:34` |
| Configuration to copy | 2 | 0 | Yes |
| Memory of 8 GB | 1 | 0 | Yes, the answer is "not known" |
| Node.js 22 | 3 | 1 | Partly: no example, no warning |
| Port 3000 | 2 | 0 | Yes: use your port in the two places of `-L` |
| Get the work back | 2 | 0 | Yes |

**Hidden critical information**

- Node.js from `tools` needs `packages: {libatomic: true}`. It is in `docs/boiste-library.md:477` and `:576`, not in the Image section where the tutorial sends her.
- VS Code can perhaps open the sandbox with Remote-SSH (not known to work). It is in `docs/sandbox/how-to-connect-an-ade.md`. She does not know the word "ADE", so she does not open it.

**Found too late:** Node.js 24 is announced in step 8, after the image is built.

## 4. Assistant moments

One moment, at about minute 35: `docs/sandbox/reference.md`, section Image. She is over budget. The table cell about Node.js is dense, and it has no example to copy. She types:

```text
I have a small Node.js API (TypeScript, Fastify, npm) in a folder on my Mac. It is not on GitHub. I want to try Claude Code on it, but it must not touch my other files or my SSH keys. I found "la boiste", in the repository of the current folder. Help me set it up: tell me what to install, write the configuration file that I need, and tell me what to type, in order. I want to see the changes of the agent in my folder on the Mac, as with a Docker Compose volume.
```

Difficulties for an assistant:

- The last sentence asks for something that la boiste refuses. The assistant must say so, and not invent a folder mount.
- The `libatomic` rule is not near `tools`.
- `my-site`, `site.git`, `first-sandbox` and port 5173 must all be replaced.

## 5. Stage A: success

Files, in `<WS>/work/ana/`:

- `first-sandbox/Boistefile.cue`: the block of the tutorial, with her name and a fake email. **This is her file.**
- `node22/Boistefile.cue`: the same with the name `my-api` and `#mise: tools: node: "22"` (a trial).
- `folder-mount/Boistefile.cue`: a Docker Compose style mount (a probe, not Ana).
- `node22-libatomic/Boistefile.cue`: the fix that finding 1 proposes (a probe, not Ana). It passes `check`.

| File | `check` | `plan` |
|---|---|---|
| `first-sandbox` | Exit 0. "Result: 8 passed, 1 skipped." The output is the same as in the tutorial. | Exit 0. `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` Four allowed hosts: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `registry.npmjs.org`. Volumes `work` and `claude`. 2 CPUs, 2G. |
| `node22` | Exit 0, same result, **no warning about `libatomic`** | Exit 0. Adds the build hosts `mise-versions.jdx.dev`, `nodejs.org`, `tuf-repo-cdn.sigstore.dev`. |
| `folder-mount` | Exit 1, 3 errors on `Volumes` | Not run |

Guesses:

1. That her API works with Node.js 24.
2. How to write Node.js 22. The reference names `tools`, but it shows no example for Node.js. I guessed `#mise: tools: node: "22"`.
3. That the latest release accepts the syntax of the tutorial (finding 2).

## 6. Stage B: commands in order

Every row is a **replay gap**, because the replays folder is empty.

| # | Command | What the documentation says |
|---|---|---|
| 1 | `curl -fsSL https://install.microsandbox.dev \| sh -s -- --version 0.8.5` | `msb` goes in `~/.local/bin`, not in the `PATH`. |
| 2 | The two `PATH` lines, then the release block of the README | `shasum` ends with `OK`. Gatekeeper: no problem with `curl`; `xattr -d` if a browser downloaded the file. Well prepared. |
| 3 | `msb --version`, `la-boiste --version`, `git --version` | Each prints a version. The Apple tools window is explained. |
| 4 | `cd ~/first-sandbox && la-boiste start`, answer `y` | The question, about 1 minute of build on the test Mac, then `first-sandbox is running`. |
| 5 | `la-boiste ssh`, then `claude` | Open the URL, accept, paste the code. Then `/exit` and `exit`. |
| 6 | `cd ~/code/my-api && git status`, commit if needed | **Not in the doc for a project that is already in Git** (finding 3). |
| 7 | `la-boiste ssh first-sandbox -- git init --bare /home/agent/work/site.git` | Clear. |
| 8 | `cd ~/code/my-api`, then `GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/first-sandbox/ssh_config" git push ssh://first-sandbox/home/agent/work/site.git main` | Clear. The branch name is explained. The normal output is not shown. |
| 9 | `la-boiste ssh first-sandbox`, then `git clone -b main ~/work/site.git ~/work/site`, `cd ~/work/site`, `npm install`, `claude` | Clear. Ask for the branch `agent-work` and a commit. |
| 10 | Second terminal: `la-boiste ssh first-sandbox -L 3000:localhost:3000`, then `cd ~/work/site && npm run dev` | The example uses 5173, and the text says to replace it. Open `http://localhost:3000`. |
| 11 | In the sandbox: `git push origin agent-work` | It does not say to leave Claude Code or the dev server first (finding 8). |
| 12 | On the Mac: `cd ~/code/my-api`, then the same `GIT_SSH_COMMAND` with `git fetch --no-tags ssh://first-sandbox/home/agent/work/site.git agent-work:agent-work` | Clear. |
| 13 | `git log -p main..agent-work`, then `git merge agent-work` | Very clear, with what to read in `package.json`. |
| 14 | `exit`, then `la-boiste stop first-sandbox` | Clear, and it works from any folder. |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| Install block of the README | Clean Mac, Apple Silicon | The value of `$TAG`, the `OK` line, the version, any macOS window |
| `la-boiste check` with the released binary | Tutorial file, latest release | That the release accepts the set syntax |
| `la-boiste start` | First start, then the same on a Mac with 8 GB | Full output, question, duration, memory of the builder |
| `la-boiste ssh`, `claude` | First sign-in | The screens, the URL, the code |
| `la-boiste ssh` again, `claude` | After `exit`, and after `stop` and `start` | If the sign-in stays |
| `git init --bare`, `git push` | Project of the Mac, no forge | Output, any SSH question about a host key |
| `git clone`, `npm install` | Fastify and TypeScript project | Success with only `registry.npmjs.org` open |
| `npm run dev` with `-L 3000:localhost:3000` | Fastify on port 3000 | The page in the browser of the Mac |
| `git push origin agent-work`, `git fetch` | After a commit of the agent | Output of both sides |
| `la-boiste stop first-sandbox` | From another folder | Output and duration |
| `start` with `tools: {node: "22"}` | With and without `libatomic` | If `node --version` works |

`docs/verification.md` records manual runs for the no-forge flow (`:131`), the port forward (`:132`) and the sign-in (`:200`, `:201`). See finding 4 for their status.

## 8. Answers to the questions

1. **What is it, and is it for me?** It is a command that puts Claude Code in a small virtual machine on my Mac, with one file that says which websites it can reach. Yes, it is for me, if my 8 GB are enough.
2. **Where does my project live?** In a copy inside the sandbox, in the volume `work`. I send it with `git push`, and I get a branch back with `git fetch`. It is **not** what I expected from Docker Compose: I do not see the changes at once in VS Code. The README told me at the start. I can see the running site at once in my browser, with the port forward.
3. **What can Claude Code touch on my Mac?** Not my files, my SSH keys or my browser passwords. It can change the copy of my project and its own sign-in. It can send my code to Claude and npm. Its volumes are folders on my Mac, so I must not open them. The code that comes back can be dangerous if I run it before I read it.
4. **Does my 8 GB Mac work?** Nobody knows. The README says "A Mac with 8 GB is not known to work". The sandbox takes up to 2G, and the builder up to 4G during the build. The advice is to close the other applications.

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | I read the top of the README. "Isolated virtual machine": good. |
| 1 | "The sandbox does not see your folders." Not like Docker Compose, but it says so immediately. "Forge" is explained in brackets. |
| 3 | "A Mac with 8 GB is not known to work." I worry, but I continue. |
| 5 | The quick start sends me to the tutorial for a project of my Mac. Good. |
| 6 | I see "Upgrade to 0.1.0" and "v0.0.x" on the same page. Which one do I install? |
| 7 | Tutorial. Clear steps, but the first paragraph is long, with many "Verified" and "Not known". |
| 9 | Back to the README to install. I copy the commands. |
| 18 | I paste the file, and I change my name. |
| 21 | `check` is all green, the same as in the page. I am happy. |
| 23 | `plan` shows four hosts. I understand it. |
| 26 | Step 5: I open the reference about memory. No clear answer. |
| 30 | My evening is finished, and I am not signed in yet. I continue because the steps are clear. |
| 34 | Step 8: "The sandbox has Node.js 24." My project uses 22. I open the reference: a big table. |
| 35 | No example. I think about asking Claude. I keep Node.js 24 and hope. |
| 42 | Port forward: I replace 5173 with 3000. Easy. |
| 46 | I fetch the branch and read the diff. I like that `main` did not change. |
| 49 | `stop`. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` **Node.js 22: the linked section hides a requirement.**
   - Where: `docs/getting-started.md:206`, `docs/sandbox/reference.md:50`.
   - What happened: the tutorial says "For another version of Node.js, see [Image](sandbox/reference.md#image)." That section says "A `node` in `tools` installs with mise", with no example and no word about `libatomic`. But `docs/boiste-library.md:477` says "Node.js: the image needs the apk package `libatomic` at run time (`packages: {libatomic: true}`). It did not work in the test without it." My file with `node: "22"` and no `libatomic` passes `check` and `plan` with no warning. I did not run it, so the failure is not confirmed for this image.
   - Expected: lines to copy, in step 2, before the build.
   - Fix: in step 2, say that the default is Node.js 24, and give the line `#mise: {tools: {node: "22"}, packages: {libatomic: true}}`; add `libatomic` to the Node.js row of the reference.

2. `[severity: important]` `[type: doc]` `[goal: 2]` **The README does not say which version the reader gets.**
   - Where: `README.md:44`, `README.md:189`.
   - What happened: the compatibility table has only "v0.0.x". Lower, the README says "**Upgrade to 0.1.0 (breaking change).** The lists of the file are sets now". The tutorial uses the new syntax (`"registry.npmjs.org:443": true`), and the install takes the latest release. If this release is still v0.0.x, the file of the tutorial can fail. I could not check the releases from the workspace.
   - Expected: one version, the same everywhere, and the minimum version for the tutorial.
   - Fix: add 0.1.x to the table, and write the minimum version in step 1 of the tutorial.

3. `[severity: important]` `[type: doc]` `[goal: 2]` **A project that is already in Git skips the commit and the `.env` warning.**
   - Where: `docs/getting-started.md:163`.
   - What happened: "If it is one already, go to step 8." I skip the rest of step 7. But `git push` sends only commits, so my changes that are not committed do not go in, with no message. I also miss "Do not put a password or a token in the repository: the agent can read all of it."
   - Expected: a short check for my case.
   - Fix: write "If it is one already, run `git status`, commit your changes, check that no commit holds a password, then go to step 8."

4. `[severity: important]` `[type: doc]` `[goal: 3]` **"Verified" and "Not known" for the same fact.**
   - Where: `docs/getting-started.md:3`, `docs/cli/commands.md:549`, `docs/verification.md:131`, `:169`, `:196`, `:201`.
   - What happened: the tutorial says "Verified: the copy in and out with Git and no forge". The row in the verification page says "Not known: no command was recorded for the manual run on 2026-12-23", but the summary of another section of that page says that "the flows without a forge over the `ssh_config`" are verified. The sign-in has the same problem: the summary says verified, the row says "Not known: no command was recorded" and then "Seen: the sign-in with the pasted code worked".
   - Expected: one status for each fact.
   - Fix: use one status, for example "Seen once, no record", in the row, the summary, the tutorial and the CLI page.

5. `[severity: minor]` `[type: doc]` `[goal: 2]` **The sentence about 8 GB is confusing.**
   - Where: `docs/getting-started.md:131`.
   - What happened: "Not known ([Requirements](../README.md#requirements)): on a Mac with 8 GB of memory, close the other applications during the first build". I do not understand what is not known: the Mac, or the advice.
   - Expected: a direct sentence, before the install.
   - Fix: write "We do not know if a Mac with 8 GB works. If you try, close the other applications during the first build." and put it in "Before we start".

6. `[severity: minor]` `[type: doc]` `[goal: 3]` **The README uses "folder" and "mount" in ways that seem to disagree.**
   - Where: `README.md:34`, `:152`, `:175`.
   - What happened: "The sandbox does not see your folders", then "It sees only its volumes and the Host files that you mount", then "A volume is a folder of the Host". With Docker Compose, I mount folders, so I ask myself if I can. The direct sentence, "La boiste does not mount a folder of the Host", is only in other pages.
   - Expected: the direct sentence in the README.
   - Fix: at line 34, write "You cannot mount a folder of your computer, as with a Docker Compose volume."

7. `[severity: minor]` `[type: doc]` `[goal: 3]` **Broken sentence in a safety warning.**
   - Where: `README.md:175`.
   - What happened: "The agent can write files there that run code on the Host, Do not open it with `git`, an editor or Finder." There is a comma before a new sentence, and "it" is not clear.
   - Expected: two short sentences.
   - Fix: write "...run code on the Host. Do not open the folder of a volume with `git`, an editor or Finder."

8. `[severity: minor]` `[type: doc]` `[goal: 2]` **Step 10 does not say in which terminal to type.**
   - Where: `docs/getting-started.md:227`.
   - What happened: "In the sandbox, in `~/work/site`, send the branch of the agent". At this moment, Claude Code runs in one terminal and the web server in the other.
   - Expected: how to get a free prompt.
   - Fix: add "Exit Claude Code with `/exit`, or stop the server with Ctrl-C, first."

9. `[severity: minor]` `[type: doc]` `[goal: 2]` **A VS Code user does not find the VS Code page.**
   - Where: `docs/getting-started.md:268`.
   - What happened: "To drive the agents from an ADE: [How to connect an ADE to a sandbox]". I do not know "ADE", so I do not see that this page has a VS Code section.
   - Expected: the name of my editor.
   - Fix: write "To open the sandbox from Orca or VS Code (VS Code: not known to work)".

10. `[severity: minor]` `[type: product]` `[goal: 3]` **The error for a folder mount does not say that folders are refused.** (Probe, not in Ana's path.)
    - Where: output of `check`; `docs/security-model.md:98`.
    - What happened: with `mounts: "/home/agent/work": {kind: "dir", path: "~/code/my-api"}`, `check` says `conflicting values "disk" and "dir"`, `conflicting values "file" and "dir"` and `field not allowed`. The security page documents a clear message, but for a mount of kind `file` only.
    - Expected: a message that says that a folder of the Host cannot be mounted.
    - Fix: detect `kind: "dir"` with `path` in `mounts`, and print the rule with the Git alternative.

11. `[severity: important]` `[type: replay-gap]` `[goal: 2]` **No replay exists for this round.**
    - Where: `<WS>/replays/` (empty).
    - What happened: I could not compare any step of stage B with a real run.
    - Expected: the recorded runs that the brief describes.
    - Fix: record the commands of section 7, or check why the folder was not filled.

12. `[severity: important]` `[type: replay-gap]` `[goal: 3]` **The 8 GB Mac.**
    - Where: `README.md:59`.
    - What happened: "A Mac with 8 GB is not known to work." The limit is clear and in time, but it blocks my decision.
    - Expected: one real run.
    - Fix: run the first build and a session on a Mac with 8 GB, and record the result.

## 11. Out of scope

| What I wanted | Where the limit is stated | Minute | When |
|---|---|---:|---|
| My project folder mounted in the sandbox, with live changes in VS Code | `README.md:34`: "The sandbox does not see your folders. Code goes in and out with Git, through a forge (GitHub, GitLab) or with no forge." | 1 | In time. Finding 6 is about the wording only. |
| A guarantee that my code cannot leave | `README.md:32`: "An allowed host, for example GitHub or the Claude API, accepts data for any account." | 1 | In time |
| A guarantee for 8 GB of memory | `README.md:59`: "A Mac with 8 GB is not known to work." | 3 | In time (finding 12 is a replay gap) |

Opinion: the Git flow is more work than a mounted folder, but the reason is good. I can read the changes before they are in my folder.

## 12. What works well

- The README says in its first lines what it is, what it protects, what stays open, and that folders are not mounted.
- The README sends a reader with a project on the Mac to the tutorial, not to the quick start.
- The tutorial covers this exact case: a local project, no forge, from the install to `stop`.
- The configuration block copies and passes `check` with no change. The outputs of `check` and `plan` are the same as in the page.
- The tutorial explains `PATH`, the Apple tools window and Gatekeeper before they block the reader.
- The test with `https://example.org/` lets the reader see the protection.
- Step 10 says what to read before the merge, and gives both GitHub Desktop and `git`.
- "Not known" is written honestly, for example for the 8 GB Mac and the sign-in.
