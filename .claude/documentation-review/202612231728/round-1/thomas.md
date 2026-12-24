# Documentation review: Thomas (round 1, run 202612231728)

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy: yes.** I had private project instructions and memory notes. First heading: `# Tech Documentation Analysis`. I did not use them: I started at `README.md` and followed only its links. Findability data is reliable for this path, because the README Quick start sends a reader with a local project straight to the tutorial.
2. **Read outside `<WS>`: no local files.** I made four public HTTP GET requests to the GitHub repository. Three checked that the README install URLs resolve (`/releases/latest` gave `v0.0.4`, archive 200, `checksums.txt` 200). The fourth downloaded the tutorial at tag `v0.0.4`, which is identical to the clean copy. I saved those files in my work folder only. I read no Go code.

The `<WS>/replays/` folder is **empty**. So every stage B step is a replay gap.

## 1. Verdict

"The tutorial is exactly my case: a website in a folder of my Mac, no GitHub. I copied one block, `check` and `plan` printed what the page said, and I had my file in 20 minutes. I am less sure about the parts that nobody shows me running: my 8 GB Mac, my Vite site on `localhost`, and whether Claude stays signed in."

## 2. Scores

**Doc score: 8/10**

| Sub-score | Value | Why |
|---|---|---|
| Goal | 9 | Stage A passed in about 19.5 min out of 30, with 3 pages and 0 returns. |
| Ease | 9 | The README sends me to a numbered tutorial. Each step has a command to copy, and steps 3 and 4 show the expected output. Some jargon in the README ("forge", "channels"), but the tutorial is plain. |
| Clarity | 7 | Step 6 and step 11 say that the sign-in stays, but the "In short" block of the same page says this is not verified. The "In short" says that the port forward of step 9 is verified, but the verified command uses `127.0.0.1` and a Python server, not `localhost` and `npm run dev`. Steps 8 and 10 show no expected output. |
| Time | 8 | Stage A fits in the budget. The full scenario takes about 39 min of active time, plus waits that the docs give only as "some minutes". |

**Product confidence: 6/10.** "Probably yes, but I would try it on a Saturday when I have time to lose."

Steps that limit it:

- There are no replays at all, so I see no real output of any stage B command.
- **Install from the release archive** (curl, `shasum`, `tar`, Gatekeeper): no verification row. All the MicroVM runs in `docs/verification.md` used a "binary built from the repository".
- **8 GB Mac**: "not tested" (README, Requirements).
- **Sign-in stays after a new `la-boiste ssh`**: "Not verified" (`docs/verification.md`, Agents and MCP). Step 8 of the tutorial depends on it.
- **`npm install` in the running sandbox**, with `registry.npmjs.org` in `allowOutbound`: no verification row. The closed builds with `mise.npm` are verified, but that is the build, not the session.
- **Step 9 with `localhost` and an npm dev server**: the verified run used `-L 18080:127.0.0.1:8000` and `python -m http.server --bind 127.0.0.1`.
- README Status: "pre-1.0", "largely vibe-coded", "one Mac".

## 3. Reading log

Parameters: 180 wpm careful, 500 wpm skim, 0.5 min for each change of page.

| # | Page | Words of page | Words read | Mode | Minutes |
|---|---|---:|---:|---|---:|
| 1 | `README.md`: top, In short | 1 600 | 215 | careful | 1.2 |
| 2 | `README.md`: Compatibility, Requirements | — | 221 | careful | 1.2 |
| 3 | `docs/sandbox/reference.md#budget-of-the-host` (link from Requirements, 8 GB worry), with a glance at Measures | 3 496 | 134 + 150 | careful + skim | 0.5 + 1.05 |
| 4 | `README.md`: back to Install (resume after the side link, not a "lost" return) | — | 144 | careful | 0.5 + 0.8 |
| 5 | `README.md`: Quick start, first sentence ("follow the tutorial instead") | — | 20 | careful | 0.1 |
| 6 | `docs/getting-started.md`: In short, Before we start, Steps 1 to 4 | 2 044 | 928 | careful | 0.5 + 5.2 |
| 7 | `docs/getting-started.md`: Steps 5 to 11 (stage B) | — | 993 | careful | 5.5 |

Totals:

| Item | Stage A | Stage A + B |
|---|---:|---:|
| Reading | 9.5 min | 15.0 min |
| Page changes | 1.5 min | 1.5 min |
| Searches | 0 | 0 |
| Returns | 0 | 0 |
| Actions (install, paste, TextEdit, check, plan / start, ssh, sign-in, Desktop, git, browser, stop) | 8.5 min | 22.3 min |
| **Total against the 30-min budget** | **19.5 min** | **≈ 38.8 min** |

- Time to the first concrete result (`check` passes): about **17.7 min**.
- Different pages: **3** (limit 5). Returns: **0**.
- Wait time, apart:
  - Downloads: about 1 min.
  - Command line developer tools: "some minutes" (doc). Likely, because GitHub Desktop users often have no system `git`.
  - First build: "some minutes" (doc). The reference measures 67 s for the image only, without the start of the builder.
  - `npm install`: about 1 min.
  - The work of Claude Code: 2 to 5 min.

**Path:** README (top) → README Requirements → reference.md#budget-of-the-host (8 GB) → README Install → README Quick start (first line) → getting-started.md, steps 1 to 11. No return to an earlier page because of lost information.

**Hidden critical information and information found too late:**

- "The memory of a MicroVM is its upper limit, not the memory that it uses" (`docs/sandbox/reference.md:277`). This is the one fact that answers the 8 GB worry. It is only on a reference page. The README gives "2G" and "4G", and an 8 GB reader adds them up to 6 GB. I found it only because I followed the link.
- What the port forward verification really tested (`docs/verification.md:121`: `127.0.0.1`, Python server). Thomas never sees this page. The tutorial's "In short" says "Verified ... the port forward of step 9".
- The first image build takes 67 s (`docs/sandbox/reference.md`, Measures). The tutorial says only "some minutes".

## 4. Assistant moments

None in this run. Stage A never blocked.

- **Likely trigger.** Step 9: the page `http://localhost:5173` does not load. The tutorial has no troubleshooting line for this, and Thomas does not know what `-L` means. He would then type the request of his persona file:

  > I have a small website (HTML, CSS, JavaScript, with npm) in a folder on my Mac. I want to use Claude Code on it, but it must not touch my other files. I found the project "la boiste", in the repository of the current folder. Help me set it up: tell me what to install, write the configuration file that I need, and tell me what to type, in order. I am not a developer.

- **Risk for an assistant.** The README shows a full Boistefile in Quick start, the quickstart: GitHub hosts and no npm. The tutorial shows a different one: no GitHub and `boiste.mise.npm`. A weak model that stops at the README gives Thomas the quickstart file. His `npm install` then fails in the sandbox, and he has GitHub hosts that he does not need. The README sentence "To work on a project of your Mac, follow the tutorial instead" is the only guard.

## 5. Stage A: success

File: `<WS>/work/thomas/first-sandbox/Boistefile.cue`. It is the heredoc of tutorial step 2, copied as is, with `Your Name` / `you@example.com` replaced by `Thomas` / `thomas@example.com`.

- **`check`.** The output is identical to the tutorial, line for line: `Result: 8 passed, 1 skipped. first-sandbox is ready: la-boiste start`, with `4 rules, none opens the local network` and `Host msb 0.8.5, ssh, git`.
- **`plan`.** Two volumes (`claude`, `work`) and a sandbox with `memory = "2G"`, `cpus = 2`, `git_name = "Thomas"`.
  - `allow_outbound`: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `registry.npmjs.org`, all on port 443. This is exactly the block of step 4.
  - `build_allow_outbound`: 6 hosts, which the tutorial text explains.
  - Last line: `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`, as documented.
- **What I guessed.** Nothing about the file. One hesitation about order: the sentence that tells me to replace the name and the email comes after the paste block. So I pasted, then opened TextEdit to edit the file (about 2 min).
- **Release check.** The tutorial at `v0.0.4`, the latest release, is identical to the clean copy, and the quickstart file too. So the doc that Thomas reads matches the binary that he installs.

## 6. Stage B: commands in order

No replay exists for any step (the replays folder is empty). For each step: what the documentation said, and its status in `docs/verification.md`.

| # | Commands (from the docs) | Doc said | Verification status |
|---|---|---|---|
| 1 | `curl -fsSL https://install.microsandbox.dev \| sh -s -- --version 0.8.5` | Puts `msb` in `~/.local/bin`, not on the `PATH` | No row. Replay gap. |
| 2 | `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile` and `export PATH=...` | — | — |
| 3 | `cd "$(mktemp -d)"`, `TAG=...`, `curl` archive and `checksums.txt`, `shasum -a 256 --ignore-missing -c checksums.txt`, `tar -xzf`, `mv la-boiste ~/.local/bin/` | Output ends with `OK`. A browser download needs `xattr -d com.apple.quarantine` | No row. I checked: `TAG=v0.0.4`, the archive and the checksums give HTTP 200, and macOS `shasum` has `--ignore-missing`. Replay gap. |
| 4 | `msb --version`, `la-boiste --version`, `git --version` | Each prints a version. `git` can ask to install the developer tools ("some minutes") | — |
| 5 | Steps 2 to 4 of the tutorial (`cat > Boistefile.cue`, `check`, `plan`) | Done in stage A | Matches |
| 6 | `la-boiste start`, answer `y` | Asks `Validate N change(s) and 1 build(s)? [y/N]`, builds for "some minutes", prints `first-sandbox is running` | Start is verified (e2e). Gap: no replay of a first start on a fresh Host. |
| 7 | `msb stop lb-builder` (8 GB) | Gets 4G back | Verified (`reference.md`, Builder) |
| 8 | `la-boiste ssh`, `curl -sS https://example.org/` | `curl: (6) Could not resolve host: example.org` | — |
| 9 | `claude`, open the URL in the browser, paste the code, `/exit`, `exit` | The sign-in stays in the volume `claude` | Sign-in verified (2026-12-23). That it stays after a new `ssh` is **not verified**. |
| 10 | GitHub Desktop: File > Add Local Repository > create a repository, Git ignore: Node | Desktop makes the first commit | Not la boiste |
| 11 | `la-boiste ssh first-sandbox -- git init --bare /home/agent/work/site.git` | No expected output shown | Verified (no-forge flow, 2026-12-23) |
| 12 | `cd ~/my-site` and `GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/first-sandbox/ssh_config" git push ssh://first-sandbox/home/agent/work/site.git main` | No expected output shown | Verified |
| 13 | `la-boiste ssh first-sandbox`, then in the sandbox `git clone -b main ~/work/site.git ~/work/site`, `cd ~/work/site`, `npm install`, `claude` (prompt: create `agent-work`, change, commit) | "The sandbox has Node.js 24 and `npm`" | `npm install` in the session: no row. Replay gap. |
| 14 | Second window: `la-boiste ssh first-sandbox -L 5173:localhost:5173`, then `cd ~/work/site`, `npm run dev`, open `http://localhost:5173` | Verified "with a Python web server" | Verified only with `127.0.0.1` and `python -m http.server --bind 127.0.0.1`. Replay gap. |
| 15 | In the sandbox: `git push origin agent-work` | — | Verified |
| 16 | On the Mac: `GIT_SSH_COMMAND=... git fetch ssh://first-sandbox/home/agent/work/site.git agent-work:agent-work`, then review and merge in GitHub Desktop | Read `package.json` changes first | Verified (fetch) |
| 17 | `exit`, then `la-boiste stop first-sandbox` | The next start does not rebuild | Stop verified (e2e) |

`la-boiste ssh --help` confirms the forms that the tutorial uses: `[NAME] [SSH OPTIONS] [-- CMD]`, `-L` before `--`, and each argument after `--` as one word. `stop --help` confirms that `stop` with no name uses the Boistefile of the folder.

**Places where Thomas does not know what to do on his real Mac:**

- **Developer tools.** Likely prompted, because GitHub Desktop has its own `git`. The tutorial covers it.
- **Wait time.** "some minutes" for the first build. No order of magnitude.
- **8 GB.** He must close apps and run `msb stop lb-builder`. A Mac with 8 GB is not tested.
- **Text editor.** The order issue of step 2 (paste first, then edit).
- **Expected output.** He does not know what a good `git push` or `git init --bare` looks like.
- **Next weekend.** How does he send his newer Mac changes to the agent? The tutorial does one round only.
- **macOS prompts on the first `start`** (for example local network access): the docs say nothing, and I have no replay.

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| msb install script, `--version 0.8.5` | Fresh Mac, zsh, no `~/.local/bin` | The full output and the files that it installs. A macOS prompt, if any. Then `msb --version`. |
| README Install step 3 (release `v0.0.4`) | Fresh Mac, `curl` download | The `shasum` output (`...: OK`), `tar`, the first `la-boiste --version`. Proof that no Gatekeeper prompt shows with `curl`. |
| `git --version` | Mac with GitHub Desktop and no developer tools | The prompt and its duration |
| `la-boiste start` (tutorial file) | First start: no builder, no image, preferably on 8 GB | The list of changes, the `[y/N]` prompt, the build progress, the total duration, the peak memory of the Host, the final lines. Any macOS permission prompt. |
| `claude` sign-in, then `exit`, new `la-boiste ssh`, `claude` | Tutorial steps 6 and 8 | Proof that Claude Code does not ask to sign in again. The tutorial depends on it. |
| `la-boiste ssh first-sandbox -- git init --bare ...` and `git push ssh://first-sandbox/...` | Tutorial step 8 | Both outputs |
| `npm install` in the sandbox | Tutorial file (`boiste.mise.npm` in `allowOutbound`), a real Vite or npm project | Success with the msb CA, and its duration |
| `la-boiste ssh first-sandbox -L 5173:localhost:5173`, then `npm run dev` (Vite default) and `http://localhost:5173` on the Mac | Tutorial step 9 exactly | The page loads. Show what happens if Vite listens on `::1` only. |
| `git push origin agent-work` and `git fetch ... agent-work:agent-work` | Tutorial step 10 | Both outputs, and the branch in GitHub Desktop |
| `la-boiste stop first-sandbox`, then `la-boiste start` again | Tutorial step 11 | Proof that the next start does not rebuild and keeps the sign-in |

## 8. Answers to the questions of the persona file

1. **Where does the website live during the work, and how does it come back?**
   - The site is not in Thomas's Mac folder while Claude works. A copy goes into the sandbox, in the volume `work`: Thomas pushes his folder with Git into a bare repository `/home/agent/work/site.git`, and Claude works in `~/work/site`.
   - To get it back, Claude's branch `agent-work` is pushed to that repository in the sandbox. Then Thomas fetches it into `~/my-site` with `git fetch`, reads it in GitHub Desktop, and merges it.
   - The volume is a folder on the Mac (`~/.microsandbox/volumes/first-sandbox_work/`), but the tutorial tells him not to open it.
   - Clear in the tutorial, steps 7, 8 and 10.
2. **What can Claude Code touch on his Mac (in Thomas's words)?** "Not my photos, my documents, my SSH keys or my passwords: Claude lives in its own little computer and sees only the copy of my site and its own sign-in folder. It can talk only to Claude and to npm. But it could send my site's code to them. And what it gives back could be a trap, so I read the changes, mainly `package.json`, before I run `npm` on my Mac. And I never open its folder in Finder."
3. **Does his 8 GB Mac work?** According to the docs: **not tested**. The README says that the sandbox has 2G and the builder 4G. It says to close the other apps during the first build, then run `msb stop lb-builder`. The reference adds that these numbers are upper limits: a sandbox at idle uses about 180 MiB on the Host. So it should work, but nobody tried it.

## 9. Journal

| Minute | What Thomas does | What blocks or reassures |
|---|---|---|
| 0 to 1.2 | Reads the README top | Reassured: "does not see your files, your SSH keys". "forge" and "channels that stay open" are unclear but do not block. |
| 1.2 to 2.4 | Requirements | Worried: "A Mac with 8 GB is not tested". |
| 2.4 to 3.9 | Follows "Budget of the Host" | Partly reassured: "upper limit, not the memory that it uses", idle about 180 MiB. The page is a long reference, but the anchor lands on the right section. |
| 3.9 to 5.2 | Back to the README, reads Install | Clear: four numbered steps, and the PATH problem is explained before it happens. |
| 5.2 to 9.2 | Runs the install (plus waits: downloads, maybe the developer tools) | Nothing shows what the msb installer prints. |
| 9.3 | Quick start, first line: "To work on a project of your Mac, follow the tutorial" | Relief: exactly his case. |
| 9.8 to 12.7 | Tutorial: In short, Before we start, Step 1 | "about 30 minutes": OK. The Gatekeeper line is there in case. |
| 12.7 to 16.6 | Step 2: pastes the block, then sees "replace Your Name ... if you want" and edits in TextEdit | Small detour. The plain-text tip saves him. |
| 17.7 | `check` passes, identical to the page | First concrete result |
| 19.5 | `plan`: finds the 4 hosts block | Stage A done |
| 20 to 21.3 | `start`, `y`, waits "some minutes", `msb stop lb-builder` | Does not know how long to wait |
| 22 to 25 | `ssh`, the `curl` test, `claude` sign-in | The `example.org` test reassures him: the sandbox really is closed. |
| 26 to 32 | GitHub Desktop repository, push into the sandbox, clone, `npm install`, `claude` | No expected output for the push. He is unsure if it worked until the clone works. |
| 32 to 34 | Second window, `-L`, `npm run dev`, browser | If the page does not load, nothing on the page helps. This is the likely assistant moment. |
| 35 to 38 | Push the branch, fetch, review in Desktop, merge | Clear. The `package.json` warning is concrete and useful. |
| 38.8 | `exit`, `la-boiste stop first-sandbox` | Done, about 9 min over his 30-min Saturday budget |

## 10. Findings

1. `[severity: important]` `[type: replay-gap]`
   - **Where.** `docs/getting-started.md:3` and `:211`.
   - **What happened.** The "In short" says "Verified: the copy in and out with Git and no forge, and the port forward of step 9 (with a Python web server)." Step 9 runs `la-boiste ssh first-sandbox -L 5173:localhost:5173` with `npm run dev`. The verified run (`docs/verification.md:121`) used `-L 18080:127.0.0.1:8000` and `python -m http.server 8000 --bind 127.0.0.1`. A Vite dev server on `localhost` can listen on `::1` only, so the step as written was not tested.
   - **Expected.** The step as written is tested, or the text says exactly what was tested and gives one fallback.
   - **Fix.** Replay step 9 with a real `npm run dev`. Until then, say "verified with `127.0.0.1` and a Python server". Add a candidate fallback, to verify: `npm run dev -- --host 127.0.0.1` with `-L 5173:127.0.0.1:5173`.
2. `[severity: minor]` `[type: doc]`
   - **Where.** `docs/getting-started.md:155` and `:254`.
   - **What happened.** Line 155: "The sign-in stays in the volume `claude`, also after a rebuild." Line 254: "Claude Code keeps its sign-in". Both are flat claims. The "In short" of the same page (line 3) says "Not verified: that the sign-in stays after a new `la-boiste ssh`". Step 8 depends on it: `claude` runs in a new session.
   - **Expected.** One status in the whole page.
   - **Fix.** In step 6, add "not verified yet: if Claude Code asks you to sign in again in step 8, do it again", or verify it and remove the "Not verified" line.
3. `[severity: minor]` `[type: doc]`
   - **Where.** `docs/getting-started.md:127`, `:3` and `README.md:157`.
   - **What happened.** "The first start builds the image, so it takes some minutes." and "plus some minutes for the first build". The reference measures 67 s for the image build alone.
   - **Expected.** An order of magnitude, so that Thomas knows when to worry.
   - **Fix.** Give a range for a first start on a fresh Host (for example "about 2 to 5 minutes"), based on a replay.
4. `[severity: minor]` `[type: doc]`
   - **Where.** `docs/getting-started.md:72`.
   - **What happened.** "replace `Your Name` and `you@example.com` with your own values if you want" comes after the instruction "Copy the whole block below and paste it in the terminal". The file is already written when the reader sees it. He needs an editor detour.
   - **Expected.** The instruction before the block.
   - **Fix.** Move the sentence above the block: "Before you paste, replace `Your Name` and `you@example.com`".
5. `[severity: minor]` `[type: doc]`
   - **Where.** `docs/getting-started.md`, steps 8 and 10 (lines 179 to 243).
   - **What happened.** `git init --bare`, `git push` and `git fetch` show no expected output. All the other steps of the tutorial do.
   - **Expected.** The last line of each output, for example `* [new branch] main -> main`.
   - **Fix.** Add the short expected output of each command, from a replay.
6. `[severity: minor]` `[type: doc]`
   - **Where.** `docs/getting-started.md:204` and `:254`.
   - **What happened.** "The project stays in the volume `work`, also after a stop." The tutorial covers one round only. Thomas does not know how to send his newer Mac changes to the agent the next weekend.
   - **Expected.** One line for the next session.
   - **Fix.** In step 11 or Next steps, add: "Next time: push `main` again with the step 8 command, then run `git pull` in `~/work/site`."
7. `[severity: minor]` `[type: doc]`
   - **Where.** `README.md:59`.
   - **What happened.** "Memory: the sandbox has 2G and the builder 4G, and the builder stays on after a build. A Mac with 8 GB is not tested". An 8 GB reader adds 2G and 4G and fears 6 GB. The reassuring fact is only in `docs/sandbox/reference.md:277`: "The memory of a MicroVM is its upper limit, not the memory that it uses".
   - **Expected.** That half-sentence in the README.
   - **Fix.** Add "These are upper limits: an idle sandbox uses about 180 MiB on the Host".
8. `[severity: minor]` `[type: doc]`
   - **Where.** `README.md:30`.
   - **What happened.** "plus the [channels that stay open](#what-stays-open)". For a beginner, "channels" does not say whether his files can leak. The linked section uses words like "strict mode", "UDP", "CIDR" and "vsock".
   - **Expected.** A plain short phrase.
   - **Fix.** Say "plus some other ways out, listed in What stays open", or name the main one in plain words: "an allowed host can receive your code".
9. `[severity: minor]` `[type: replay-gap]`
   - **Where.** `README.md`, Install steps 1 to 4.
   - **What happened.** No verification row covers the install from the release archive on a fresh Mac: the msb script output, `shasum` `OK`, no Gatekeeper prompt with `curl`. All the MicroVM runs used a "binary built from the repository". I checked that the URLs resolve (`v0.0.4`).
   - **Expected.** A replay of a fresh install.
   - **Fix.** Record a replay of README Install on a clean macOS user account.
10. `[severity: minor]` `[type: replay-gap]`
    - **Where.** `docs/getting-started.md:204`.
    - **What happened.** "The sandbox has Node.js 24 and `npm`." No verification row covers `npm install` in a running session, with `registry.npmjs.org` in `allowOutbound` and the msb CA. Only closed builds and Python at runtime are verified.
    - **Expected.** The tutorial's main action for an npm project is verified.
    - **Fix.** Replay tutorial step 8 with a real npm project and record it.

## 11. What works well

- **The redirect from the README Quick start**: "To work on a project of your Mac, follow the tutorial instead." It sends a local-folder user to the right page in one click.
- **The tutorial matches Thomas's scenario exactly**: a website with `npm install` and `npm run dev`, no forge, GitHub Desktop as an option, port forward to see the site, a branch to review.
- **The heredoc of step 2 copies as is.** `check` and the `plan` block match the page character for character. This also makes it safe for a weak assistant.
- **The install troubleshooting comes before the problem**: PATH, developer tools, Gatekeeper and `xattr`, each in one line in step 1.
- **The `curl example.org` test in step 6** shows the closed network with a concrete, expected error.
- **The security warnings are concrete for a beginner**: the `.gitignore` with `.env`, "Do not put a password or a token in the repository", read `package.json` `scripts` and new dependencies, do not open the volume folder.
- **Honest status in the "In short"** of the tutorial and in the README Requirements ("A Mac with 8 GB is not tested").
- **The tutorial at the latest release (`v0.0.4`) is identical to `main`**, so the docs match the binary that the reader installs.
