The report is written to `$TMPDIR/tmp.NmZgDldkKH/daniel.md`. Two things affect how you use it:

- **Overwritten files:** `work/daniel/` already held files from an earlier run at 12:09. I overwrote its `Boistefile.cue`, `gh-token` and `image/Dockerfile` before I noticed. `idtest/`, `merged/` and `typo/` are from that run and are untouched.
- **No replays:** `replays/` is empty, so nothing in stage B was compared with a real run.

The full report follows.

---

# Daniel: report, run 202612241144, round 2

## 0. Context check

1. Notes about la boiste in the context before reading: **No.** The context held general user instructions and tool lists, nothing about la boiste.
2. Files read outside `<WS>`: **No.** A first file listing of `<WS>` showed the folder names `assist/` and `grade/`. I did not open them.
3. The work folder was not empty: an earlier run left files there at 12:09. I saw this only at the end. My run overwrote its `Boistefile.cue`, `gh-token` and `image/Dockerfile`. I did not read the earlier content, and I did not touch `idtest/`, `merged/` and `typo/`, which are not mine.
4. My tools printed some pages in full. The log below counts what Daniel would read. The facts that he would miss are marked as hidden.

## 1. Verdict

"The README told me in four minutes what I gain, that my company laptop is out, and what stays open. But the recipe for my `node:22-bookworm` Dockerfile forgets Claude Code, no build ever ran with it, and VS Code is 'not known': I bookmark it, I do not switch."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---:|---|
| Goal | 8 | Files pass `check` and `plan` at about minute 19 of 20. The Debian recipe, copied as written, gives a sandbox with no `claude`. |
| Ease | 8 | Four pages, each one click from the README or from the example. |
| Clarity | 6 | The Debian recipe is incomplete, the dev container column says "Not checked", and the project guide does not cover a custom image. |
| Time | 7 | The first result comes in the budget, with almost no margin. Stage B goes over it (about 22 minutes). |

**Product confidence: 4/10.** Steps that limit it:

- The build from `node:22-bookworm` with the `agent` stage: "Not known: no build ran with this stage."
- VS Code Remote-SSH: "Not known".
- `pnpm install` in an image of my own: no replay, and the example prepares me for a possible certificate error.
- The presence of `GH_TOKEN` in a `la-boiste ssh` session of an image of my own: not known. The verified clone used the quickstart image.
- No replay exists for any step of stage B.

## 3. Reading log

Times are estimates from the persona parameters.

| # | Page | Words | Words read | Mode | Minutes |
|---|---|---:|---:|---|---:|
| 1 | `README.md` | 1491 | about 890 careful, 600 skimmed | careful + skim | 4.2 |
| 2 | `docs/technical-choices.md`, section "Other projects" | 2069 | about 250 careful, 450 skimmed | skim + careful | 2.1 |
| 3 | `examples/custom-dockerfile/` (README, Boistefile, Dockerfile) | about 700 | all | careful | 3.1 |
| 4 | `docs/sandbox/how-to-work-on-a-project.md` | 1872 | about 780 careful, 375 skimmed | careful + skim | 4.0 |
| | **Actions**: token, `Boistefile.cue`, Dockerfile, `check`, `plan` | | | | 5.5 |
| | **First concrete result** | | | | **18.9** |
| 5 | `docs/sandbox/how-to-connect-an-ade.md` | 1321 | about 400 | careful, two sections | 2.3 |
| 6 | Return to page 4 for the credential helper | 1872 | about 130 | return | 1.0 |
| | **Total** | | | | **22.2** |

- Reading and page changes: 15.7. Searches: 0. Returns: 1.0. Actions: 5.5. Total: 22.2 against 20.
- The stage A goal was reached inside the budget. The budget ran out during stage B.
- Different pages before the first result: 4 (the maximum is 4). Different pages in total: 5. Returns: 1.
- Wait time: not measurable, no replay. The README says "The first build takes some minutes".

**Path:** README → technical choices → custom-dockerfile example → work on a project → connect an ADE → work on a project (return: the clone needs a credential helper, and the example only links to the page).

**Hidden critical information** (seen only when I checked claims as a reviewer, not used by Daniel):

- `docs/sandbox/reference.md:157`: whether the placeholder of a secret reaches a `la-boiste ssh` session is "Not known", and line 161 says "A missing placeholder has no known workaround."
- `docs/sandbox/reference.md:60`: "A Dockerfile image has none unless you write the `files` entry yourself" (Git identity). The project guide does not say it.

**Late information:** none that cost time. The README says that VS Code is "Not known" only in "Status", near its end, but Daniel saw it before he wrote a file.

## 4. Assistant moments

None before the first result. At about minute 20, on `how-to-connect-an-ade.md`, Daniel is out of budget. If he continues, he types the request of his persona file:

```text
I use a VS Code dev container (a Dockerfile based on node:22-bookworm, with pnpm) for a private TypeScript monorepo on GitHub, and Claude Code runs in it. Read "la boiste" (current folder) and tell me in five lines what it adds to my dev container. Then write a Boistefile that reuses my Dockerfile, with Claude Code, my private GitHub repository and npm. Also tell me if it works on my company laptop, behind a corporate HTTP proxy.
```

Traps for an assistant: the Debian stage has no Claude Code install, and `check` does not see it. The project guide uses `#mise: git`, which has no effect with a Dockerfile image and gives no warning.

## 5. Stage A: success

Files in `work/daniel/`: `Boistefile.cue`, `image/Dockerfile`, `image/.dockerignore`, `gh-token` (a dummy value). The folders `v-mise/`, `v-install/` and `v-nohelp/` are variants that I used to test findings.

- **`check`**: first try, exit 0. "Result: 8 passed, 1 skipped. monorepo is ready: la-boiste start".
- **`plan`**: exit 0. "Plan: 3 to add, 0 to change, 0 to remove, 1 to build." It shows:
  - the Dockerfile, target `agent`, 4 CPUs and 8G;
  - the volumes `work` and `claude`;
  - `GH_TOKEN` from the file, sent to `github.com` only;
  - outbound: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.github.com`, `github.com`, `registry.npmjs.org`, all on 443;
  - build outbound: `deb.debian.org`, the three Docker Hub hosts, `registry.npmjs.org`.

`check` and `plan` do not build the image. They do not prove that the Dockerfile works.

**Guesses:**

1. The Debian stage must also install Claude Code. I took the line from the Wolfi Dockerfile, and dropped `--allow-scripts` because I did not know if the npm of Node 22 needs it.
2. The `ENV` line of the Wolfi Dockerfile is also useful in the Debian stage.
3. The `secrets` block of the project guide works with a Dockerfile image, although its example uses `mise.#Sandbox`.
4. `args: NODE: "22"` is not needed with my Dockerfile.

## 6. Stage B

I decided the commands from the documentation, then looked for replays. `<WS>/replays/` is empty (0 files), so each step is a gap.

| # | Command | What the documentation said | Status in the documentation |
|---|---|---|---|
| 1 | `la-boiste start`, then `y` | Shows the changes, asks for approval, builds. With a secret, macOS can ask for the keychain password: "Always Allow". | Build with this stage: not known |
| 2 | `la-boiste ssh`, then `claude` | Open the URL on the Host, paste the code back. | Sign-in seen, no command recorded |
| 3 | In VS Code: `remote.SSH.configFile` = `~/.local/state/la-boiste/monorepo/ssh_config`, `remote.SSH.localServerDownload` = `always`, connect to `monorepo` | Clear settings, marked "Not known". | Not known |
| 4 | `git config --global credential.https://github.com.helper '!f() { echo username=me; echo "password=$GH_TOKEN"; }; f'` | Run it again after each rebuild. | Verified with the quickstart image |
| 5 | `git clone https://github.com/<owner>/<project> ~/work/<project>` | Clone under `~/work`. | Verified with the quickstart image, private repository |
| 6 | `cd ~/work/<project> && pnpm install` | If a certificate error appears, `export NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem`. | No recorded run with this image |
| 7 | `pnpm test` | Nothing specific. Tests that need a PostgreSQL server on the Host cannot reach it: "The sandbox has no route to the Host". | Not covered |
| 8 | `exit`, then `la-boiste stop` | Keeps the sandbox and its files. | Stop verified |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | Dockerfile from `node:22-bookworm` with the `agent` stage, closed build list, one secret | The build passes, its duration, the keychain prompt |
| VS Code Remote-SSH | `localServerDownload: always`, sandbox from a Debian image | The connection, the memory used, an extension install |
| `echo $GH_TOKEN` and `git clone` | `la-boiste ssh` in an image of my own, private repository, fine-grained token | The placeholder is present and the clone passes |
| `pnpm install` | Same image | Whether the CA variable is set, and whether the export is needed |
| `claude` | Same image, first sign-in | The sign-in passes with the CA of msb |
| `la-boiste stop` | A VS Code server is connected | Duration and message |

## 8. Answers to the questions

**1. What it adds, and what the dev container does better.** La boiste gives the agent its own kernel, a network closed by default and secrets that enter as placeholders, all built in and shown by `plan` before `start`. My dev container works with my editor and runs on Linux today, and it has the whole container ecosystem.

**2. Where can he use it?**

- **His own Mac: yes.** "macOS arm64 (Apple Silicon) | Tested" (`README.md`). 18 GB is above the 2G for the sandbox and 4G for the builder. The 8G of the example is a choice to adapt.
- **The company laptop: no.** "A corporate HTTP proxy is not supported." (`README.md:62`)
- **His team: only by sharing the file.** "La boiste is for one person, on their own Host. You can share a `Boistefile.cue`, but each person approves their own copy" (`README.md:201`)

**3. Three limits for his friend.**

- An allowed host such as GitHub or npm accepts data for any account, so a hostile agent can send my code there.
- The agent can read the sign-in token of its own CLI.
- A volume is a folder of the Host: if I open it with `git` or an editor on the Host, files that the agent wrote can run code.

**4. Does he try it this weekend? No.** The gain is real and clear. But his exact case joins two untested things: a Debian image and VS Code. He would try the quickstart on a rainy day, and he would switch after one recorded run of each.

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | Opens the README. The first paragraph and "In short" say what it is. Good: "tested on one Mac" is said at once. |
| 2 | "A corporate HTTP proxy is not supported." The company laptop is out. Annoyed, but it took two minutes. |
| 3 | "What stays open" is honest. Trust goes up. |
| 4 | "Why la boiste" compares with a dev container in three sentences. That was the question. Follows the link. |
| 5 | The comparison table: the dev container column says "Not checked" twice. Disappointed. The list "What a container does better" is fair. |
| 7 | The custom-dockerfile example is exactly his case: pnpm monorepo, and a section for `node` images. |
| 8 | "Not known: no build ran with this stage." Confidence drops. |
| 9 | The `agent` stage has no Claude Code, but a comment of the Boistefile says "The Dockerfile installs Claude Code". Copies the line from the Wolfi Dockerfile. |
| 10 | Project guide: token, `secrets`, credential helper. Precise and complete, but written for the managed image. |
| 14 | Makes the token and writes the files. |
| 19 | `check` passes the first time. `plan` is readable: he sees each domain. |
| 20 | VS Code: "Not known", with good settings. Out of budget. |
| 22 | Has all the commands of stage B. Closes the tab, keeps a bookmark. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` `examples/custom-dockerfile/README.md:34-47`
   - What happened: the Debian recipe says "Add a separate stage, so that the dev container does not change", then "Then set `target: "agent"`." The stage does not install Claude Code, and the text does not say so. The Boistefile of the example has `#install: false`, with the comment "The Dockerfile installs Claude Code". A reader who copies the stage gets a sandbox with no `claude`. I tested the variant: `check` says "8 passed, 1 skipped" and `plan` gives no warning.
   - Expected: a stage that is complete for the Boistefile next to it.
   - Fix: add the `ENV` line and `RUN npm install -g @anthropic-ai/claude-code` to the `agent` stage, and list the agent CLI in the requirements of line 9.

2. `[severity: important]` `[type: doc]` `[goal: 1]` `docs/technical-choices.md:121-122`
   - What happened: the README sends a dev container user here, but in the column "A dev container, Docker Sandboxes" the rows "Network filter" and "Secrets" say "Not checked". The README itself answers: "A dev container adds a network filter and secrets only if you set them up." (`README.md:209`). The two pages do not agree on what is known.
   - Expected: the detailed page says at least as much as the README.
   - Fix: split the column in two, and fill the dev container cells with the fact of the README.

3. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-work-on-a-project.md:78-79`
   - What happened: the custom-dockerfile example sends the reader here for the token. The block also has "#mise: git: {name: "Your Name", email: "you@example.com"}". In a file with a Dockerfile image and no `mise.#Sandbox`, this line has no effect. Only `docs/sandbox/reference.md:60` says that a Dockerfile image has no Git identity.
   - Expected: one sentence for the reader who has an image of their own.
   - Fix: add "With a Dockerfile image, copy only `secrets`, and set the identity with `git config`."

4. `[severity: minor]` `[type: product]` `[goal: 2]` `Boistefile.cue`, variant `work/daniel/v-mise/`
   - What happened: with `#mise: git: {...}` and no `mise.#Sandbox`, `check` passes and `plan` shows nothing about the identity. The setting is dropped with no message.
   - Expected: a warning that nothing reads `#mise`.
   - Fix: make `check` warn when `#mise` is set and the sandbox does not use `mise.#Sandbox`.

5. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/sandbox/reference.md:157`
   - What happened: for a `la-boiste ssh` session, the placeholder of `secrets` is "Not known", with "A missing placeholder has no known workaround." (line 161). `docs/verification.md:154` says that `$GH_TOKEN` in the sandbox was the placeholder and that the clone of a private repository succeeded with the quickstart. The project guide presents the step with no reservation for an image of your own.
   - Expected: the same status on the three pages.
   - Fix: write in `reference.md` that the quickstart run saw the placeholder, and keep "not known" for an image of your own.

6. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `examples/custom-dockerfile/README.md:47`
   - What happened: "Not known: no build ran with this stage." This is the case of most dev container users, and it blocks the decision.
   - Expected: one recorded build and start.
   - Fix: run `start` with the `node:22-bookworm` stage and record it.

7. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `docs/sandbox/how-to-connect-an-ade.md:56`
   - What happened: "Not known. These settings come from the [VS Code Remote Development FAQ]". VS Code is the editor of a dev container user.
   - Expected: one recorded connection.
   - Fix: connect VS Code with `remote.SSH.localServerDownload: always` and record the result.

8. `[severity: minor]` `[type: replay-gap]` `[goal: 2]` `<WS>/replays/`
   - What happened: the folder is empty, so no step of stage B could be compared with a real run.
   - Expected: at least `start`, `ssh`, clone and `stop`.
   - Fix: record the steps of section 7.

## 11. Out of scope

| Limit | What I wanted | Where it is stated | Minute | In time? |
|---|---|---|---:|---|
| Corporate proxy | The same setup on the company laptop | `README.md:62`: "A corporate HTTP proxy is not supported." | 2 | In time |
| One person | Share the setup with the team | `README.md:201`: "La boiste is for one person, on their own Host. You can share a `Boistefile.cue`, but each person approves their own copy" | 4 | In time |
| No mount of a project folder | Keep the bind mount of the dev container | `README.md`, "In short": "The sandbox does not see your folders." | 1 | In time |
| No route to the Host | Use a PostgreSQL server that runs on the Mac for the tests | `README.md`, "What it protects": "The sandbox has no route to the Host" | 3 | In time |

Opinion: the scope is right for a pet project. The proxy limit removes the weekday use, but the README says it early enough that nobody loses time.

## 12. What works well

- "In short" at the top of the README: what it is, what it protects, what stays open, in under a minute.
- "What stays open" in the README itself, not only in the security page.
- The three sentences in "Why la boiste" that compare with a dev container, and that say what the dev container does better.
- The proxy limit in "Requirements", before the install.
- The link "reuse the Dockerfile of your dev container" in the README, and an example that is a pnpm monorepo.
- The credential helper with its check (`echo $GH_TOKEN` prints `LB_PH_GH_TOKEN`).
- The two choices for the VS Code server, with exact settings and hosts.
- `check` and `plan`: short, readable, and correct on the first try.
