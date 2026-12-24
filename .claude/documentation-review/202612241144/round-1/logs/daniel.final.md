The report is written; here it is in full.

# Daniel: report, run 202612241144, round 1

## 0. Context check

1. Notes about la boiste in my context before I read the clean copy: **no**. My context held only generic user instructions (agents, a command proxy, a sandbox tool called nono). None describes la boiste.
2. Files read outside `<WS>`: **no**. I listed the report folder and the parent folder of `<WS>` (names only).

Transparency: after the persona's reading, I ran extra searches to check claims and confirm findings. Facts that Daniel would not see are marked "hidden". They were not used to write his files. I read no Go code.

## 1. Verdict

"The README is honest and answers my laptop, team and 'what stays open' questions fast, but it never says 'dev container', and the table that does says 'Not checked' in my column. My Boistefile passed `check`, but nobody warned me that my `node:22` base already owns uid 1000, and VS Code is 'Not known'."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 6 | Stage A works, but at about minute 20.3 of 20. By the rule of the brief, 6 is the maximum. |
| Ease | 7 | Limits are easy to find. The dev container comparison is not: no such word in the README, and it sits under "Other projects". |
| Clarity | 7 | Exact wording, good "not known" labels. Gaps: Debian-based Dockerfile, `#mise.git` with an own Dockerfile, version numbers. |
| Time | 7 | README skims well. The answers then need four more pages. |

**Product confidence: 4/10.** What limits it:

- VS Code Remote-SSH: "Not known".
- A Dockerfile on `node:22-bookworm`: no recorded run. The CA in `RUN` steps is "Not known with other base images".
- `pnpm install` in a `la-boiste ssh` session with an own Dockerfile: it is not known if the CA variables reach that session.
- A fine-grained GitHub token: not known.
- No replay exists for any stage B step (`replays/` is empty).
- Tested on one Mac, pre-1.0, and "largely vibe-coded".

## 3. Reading log, path, hidden information

All times are estimates from the persona's parameters.

| # | Page | Words of the page | Words read | Mode | Minutes |
|---|---|---|---|---|---|
| 1 | README.md | 1496 | 1496 skimmed, then about 550 careful ("In short", "What it protects") | skim + careful | 4.1 |
| 2 | Search README: `dev container`, `docker` (0 hits) | | | search | 0.3 |
| 3 | Search README: `proxy`, `team` (proxy: 1 hit, team: 0) | | | search | 0.3 |
| 4 | docs/technical-choices.md, "Other projects" | 2069 | about 250 skimmed, 561 careful | skim + careful | 3.0 |
| 5 | examples/README.md | 695 | 695 | skim | 1.4 |
| 6 | examples/custom-dockerfile/README.md | 243 | 243 | careful | 1.4 |
| 7 | its Boistefile.cue and image/Dockerfile | 262 | 262 | careful | 1.5 |
| 8 | Search docs: `bookworm`, `debian`, `uid 1000` | | | search | 0.3 |
| 9 | Return to the custom-dockerfile README | 243 | about 50 | return | 0.7 |
| 10 | docs/sandbox/how-to-work-on-a-project.md, token section | 1798 | about 725 (code first) | skim + careful | 2.3 |
| 11 | Search docs: `VS Code` | | | search | 0.3 |
| 12 | docs/sandbox/how-to-connect-an-ade.md, "VS Code Remote-SSH" and "Find the SSH target" | 1321 | about 350 | skim + careful | 1.4 |

| Total | Minutes |
|---|---|
| Reading, page changes included | 15.1 |
| Searches | 1.2 |
| Returns | 0.7 |
| Actions (Dockerfile 2, Boistefile 1.5, token 0.5, `check` and `plan` 1) | 5.0 |
| **Total against 20** | **22.0** (stage A done at 20.3, stage B reading after it) |
| Wait time | 0 measured: no replay. |

The install is not in these totals, because the binary was given. A real Daniel spends more time.

- **First concrete result** (a file that passes `check`, without the token): about minute 17, after 4 different doc pages. That is exactly `max_pages`, counting the two example files as part of their page.
- **Different doc pages:** 6. **Returns:** 1.
- **Wait announced by the docs:** "The first build takes some minutes" (README), and "up to 30 seconds" for `stop` (start and stop guide, which Daniel does not open).

**Path:** README → technical-choices → examples/README → custom-dockerfile (README, Boistefile, Dockerfile) → return to the custom-dockerfile README (the Docker Hub hosts are at its end, away from the example list) → how-to-work-on-a-project → how-to-connect-an-ade.

**Hidden critical information** (facts Daniel needs, in parts he does not read)

- `docs/sandbox/reference.md:33`: the CA in a `RUN` step is "Not known with other base images."
- `docs/sandbox/reference.md:157`: "Whether a session of `la-boiste ssh` has the variables is not known". In the test with `su - agent`, Node.js and `npm` failed without the CA variable.
- `docs/sandbox/reference.md:60`: "A Dockerfile image has none unless you write the `files` entry yourself." (Git identity.)
- `docs/sandbox/tutorial-custom-image.md:52`: "Do not create another user before `agent`." This is the only hint about uid 1000 being taken, and `node:22` breaks it by design.

**Found too late:** VS Code is "Not known" (about minute 22, after the file was written).

## 4. Assistant moments

One temptation, not a full stop: about minute 13, `examples/custom-dockerfile/README.md`. Reason: the example uses Wolfi (`apk`, `adduser -D`), his image is Debian, and the search for `bookworm` or `debian` gives no guidance. He knows Docker, so he solves it himself. A less experienced reader types this:

```text
I use a VS Code dev container (a Dockerfile based on node:22-bookworm, with pnpm) for a private TypeScript monorepo on GitHub, and Claude Code runs in it. Read "la boiste" (current folder) and tell me in five lines what it adds to my dev container. Then write a Boistefile that reuses my Dockerfile, with Claude Code, my private GitHub repository and npm. Also tell me if it works on my company laptop, behind a corporate HTTP proxy.
```

Traps for an assistant:

- It can append `RUN adduser -D -s /bin/zsh agent` to a Debian image that already has uid 1000.
- It can copy `#mise: git:` from the project guide into a Dockerfile sandbox. `check` passes and nothing happens (finding 3).
- The Docker Hub hosts are in the example's README, not in its Boistefile.

## 5. Stage A: success, slightly over budget

Files in `<WS>/work/daniel/`:

- `Boistefile.cue`, `image/Dockerfile`, and `gh-token` (a fake value).
- Test variants: `notoken/` (no secret), `mise/` (with `#mise.git`), `open/` (no build list).

`check`: exit 0, `Result: 8 passed, 1 skipped. monorepo is ready: la-boiste start`.

`plan`: exit 0, `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` It shows what Daniel wants:

- Sandbox network: the three Claude hosts, `github.com:443`, `api.github.com:443`, `registry.npmjs.org:443`.
- Build network: three Docker Hub hosts, `deb.debian.org`, `registry.npmjs.org`.
- Secret `GH_TOKEN` from a file, sent to `github.com` only.
- Volumes `work` and `claude`.

`check` and `plan` do not build. They do not prove that this Dockerfile works.

**Guesses**

1. Rename the existing `node` user: `usermod -l agent -d /home/agent -m node && groupmod -n agent node`. That `node:22` has uid 1000 comes from Daniel's Docker knowledge, not from the docs.
2. `deb.debian.org` in the build list, with no port. `apt` uses plain HTTP there. The docs that he read do not say if a rule with no port covers it.
3. `node:22-bookworm` has a usable "system CA store".
4. `npm install -g` without the example's `--allow-scripts` flag. The example does not explain the flag.
5. The login shell can stay `bash`. The example uses `zsh`.

## 6. Stage B

Commands were decided from the documentation first. `<WS>/replays/` is empty, so every step is a gap and no difference with a replay could be found.

| # | Command | What the documentation says | Replay |
|---|---|---|---|
| 1 | `la-boiste start`, read, answer `y` | README quick start: "The first build takes some minutes." With `secrets`, it points to the Keychain item: macOS can ask for the password, click **Always Allow**. | Gap |
| 2 | VS Code: set `remote.SSH.configFile` to `~/.local/state/la-boiste/monorepo/ssh_config` and `remote.SSH.localServerDownload` to `always`, connect to host `monorepo` | ADE guide: "Not known." The settings are precise and usable. | Gap |
| 3 | In the sandbox: `git config --global credential.https://github.com.helper '!f() { echo username=me; echo "password=$GH_TOKEN"; }; f'` | Project guide, step 4. Run it again after a recreated sandbox. | Gap |
| 4 | `git clone https://github.com/<owner>/<project> ~/work/<project>` | Project guide. `docs/verification.md:120` records a verified manual run, on the quickstart image and with a broad token. | Gap |
| 5 | `cd ~/work/<project> && pnpm install`, then `pnpm test` | custom-dockerfile README: "then run `pnpm install`". No word on a certificate problem. | Gap |
| 6 | `exit`, then `la-boiste stop` | README quick start, step 6. | Gap |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | Own Dockerfile on `node:22-bookworm`, closed build list, one secret | `apt-get` and `npm` work through the filter, the renamed uid 1000 user is accepted, the Keychain dialog, the duration |
| VS Code Remote-SSH | `ssh_config` of the state directory, `localServerDownload: always` | The server installs and the window opens; memory used |
| `git clone` over HTTPS | Private repository, fine-grained token, own Dockerfile, in a `la-boiste ssh` session | `$GH_TOKEN` is the placeholder in that session, and the clone succeeds |
| `pnpm install`, `pnpm test` | Same session, own Dockerfile | No certificate error, `NODE_EXTRA_CA_CERTS` present |
| `la-boiste stop` | VS Code still connected | Messages and duration |

## 8. Answers to the persona questions

**1. What it adds, what the dev container does better.** La boiste adds a kernel of its own, a deny-by-default network filter outside the sandbox that root in it cannot change, tokens as placeholders, and a `plan` to approve before `start`. The dev container does better on "The ecosystem: images, tools and editors that already work with containers", on Linux, and on protocols that are not HTTP, such as a database.

This is partly my deduction: for the network and the secrets of a dev container, the table says "Not checked".

**2. Where can he use it?**

- **Own Mac: yes.** README:48, "macOS arm64 (Apple Silicon) | Tested". His 18 GB is above the 8 GB that is "not known to work".
- **Company laptop: no.** README:61-62, "A corporate HTTP proxy is not supported."
- **Team: the file only.** README:201-202, "La boiste is for one person, on their own Host. You can share a `Boistefile.cue`, but each person approves their own copy".

**3. Three limits for his friend.**

1. An allowed host is a way out: "GitHub, npm and the Claude hosts accept data for any account."
2. "The agent can read the sign-in token of its CLI."
3. A volume is a folder of the Host: the agent can write files there that run code on the Host if you open it with `git` or an editor.

**4. Does he try it this weekend?** **No, not as a replacement.** The gain is real for someone who runs `--dangerously-skip-permissions`. But his daily tool, VS Code, is "Not known", his Dockerfile needs changes that the docs do not describe, and it cannot follow him to work. He stars it. One recorded run with VS Code and a `node:22` image would change his answer.

## 9. Journal

| Minute | What happens |
|---|---|
| 0 | README. First lines are clear: a MicroVM, one file, SSH. "Tested on one Mac" is honest. |
| 2 | "Corporate HTTP proxy is not supported." The work laptop is out. Good to know now. |
| 4 | "What stays open" is the best part. I trust the author more. |
| 4.5 | Ctrl-F "dev container", "docker": nothing. Annoying. "Why la boiste" talks about Orca, which I do not use. |
| 5 | The link "About the technical choices" looks like the only place for a comparison. |
| 8 | Found it, below coop and paddock, which I do not know. My column: "Not checked", twice. I deduce the answer from the other columns. |
| 9.4 | examples/README: "A Node.js monorepo with the Dockerfile of its dev container". That is me. Why was this not in the README? |
| 12 | The example Dockerfile is Wolfi with `apk`. Mine is Debian. `node` already has uid 1000. No help in the docs. |
| 13 | Back to the README of the example for the Docker Hub hosts. |
| 17 | `check` passes the first time. Good output. |
| 20.3 | Token added, `plan` reads like Terraform. I like it. Coffee is finished. |
| 22 | VS Code: "Not known". I close the tab. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 1]` **The README never compares with a dev container.**
   - Where: `README.md:209`; `docs/technical-choices.md:118-123`.
   - What happened: the README says only "Other tools also isolate an agent." It has no hit for "dev container" or "Docker". The comparison is under the heading "Other projects", after two projects I do not know. In the column "A dev container, Docker Sandboxes", the network filter and the secrets are both "Not checked".
   - Expected: two sentences in the README on what it adds to a dev container and what a dev container does better, and a filled column for a plain dev container.
   - Fix: add these two sentences to "Why la boiste" with a link to the table, and split the column so that a plain dev container has its own checked answers.

2. `[severity: important]` `[type: doc]` `[goal: 2]` **The dev container example does not cover a normal dev container base image.**
   - Where: `examples/custom-dockerfile/README.md:9`; `examples/custom-dockerfile/image/Dockerfile:8`.
   - What happened: the README promises "The reuse of a Dockerfile: it needs a user `agent` (uid 1000), a system CA store and `root` as the last user." The Dockerfile is Wolfi and uses `RUN adduser -D -s /bin/zsh agent`. On `node:22-bookworm`, that syntax is not the Debian one, and the uid 1000 already belongs to `node` (my Docker knowledge, not built here). The docs do not mention it.
   - Expected: the lines to add to a Debian or `node:*` Dockerfile.
   - Fix: add a "From a Debian or `node` image" variant with the user rename and the `apt` build host, and state whether it was tested.

3. `[severity: important]` `[type: product]` `[goal: 2]` **`#mise.git` is ignored without a message when the image is an own Dockerfile.**
   - Where: `docs/sandbox/how-to-work-on-a-project.md:79`.
   - What happened: I pasted `#mise: git: {name: "Your Name", email: "you@example.com"}` (with other values) into my Dockerfile sandbox. `check` gives "8 passed, 1 skipped", and `plan` shows no trace of the identity. The guide does not say that this line needs `mise.#Sandbox`. The troubleshooting page does ("without `mise.#Sandbox`, `#mise` is not read", `docs/cli/troubleshooting.md:316`).
   - Expected: a warning from `check`, or a note in the guide.
   - Fix: make `check` warn when `#mise` is set without `mise.#Sandbox`, and add one sentence to the guide with the `git config` alternative.

4. `[severity: important]` `[type: doc]` `[goal: 2]` **The example tells me to run `pnpm install` and hides a known doubt.**
   - Where: `examples/custom-dockerfile/README.md:28`; `docs/sandbox/reference.md:157`.
   - What happened: the example says "In the sandbox, clone your repository over HTTPS, then run `pnpm install`." The reference says "Whether a session of `la-boiste ssh` has the variables is not known", after a test where Node.js and `npm` failed in `su - agent` without the CA variable.
   - Expected: the doubt and the workaround next to the command.
   - Fix: add one line to the example: if `pnpm` reports a certificate error, run `export NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem`.

5. `[severity: minor]` `[type: doc]` `[goal: 3]` **I learned late that VS Code is not tested.**
   - Where: `README.md:22-23` and `README.md:198`.
   - What happened: the introduction says "from a terminal or from an ADE (for example Orca)". Status says "Not known, among others: Linux, an ADE other than Orca". A VS Code user does not recognise himself in "ADE".
   - Expected: the name "VS Code" in the README.
   - Fix: write "an ADE other than Orca, for example VS Code Remote-SSH" in Status, with a link to the ADE guide.

6. `[severity: minor]` `[type: doc]` `[goal: 2]` **The best example for a dev container user is not visible from the README.**
   - Where: `README.md:217`.
   - What happened: the README links only to "the [examples](examples/README.md)". The example for my exact case is one page further.
   - Expected: a direct link.
   - Fix: link `examples/custom-dockerfile` from the README with the words "reuse the Dockerfile of your dev container".

7. `[severity: minor]` `[type: product]` `[goal: 3]` **`plan` does not say that the build network is open.**
   - Where: `docs/security-model.md:183`; output of `plan`.
   - What happened: without `build.allowOutbound`, `plan` drops the `build_allow_outbound` block and prints nothing in its place, and `check` does not warn. The security model says that in this case "the build reaches the whole public Internet."
   - Expected: a visible line, because `plan` is where I approve the network.
   - Fix: print `build_allow_outbound = (open: public Internet)` when no list is set.

8. `[severity: minor]` `[type: doc]` `[goal: 2]` **The version numbers do not agree.**
   - Where: `README.md:44` and `README.md:189`.
   - What happened: Compatibility lists only "v0.0.x", and Update describes "Upgrade to 0.1.0 (breaking change)". I cannot tell which one I install, or if the examples match it.
   - Expected: one current version.
   - Fix: add a 0.1.x row to the table, or mark 0.1.0 as not released yet.

9. `[severity: minor]` `[type: doc]` `[goal: 3]` **Two sentences of the security section are damaged or cryptic.**
   - Where: `README.md:175` and `README.md:156`.
   - What happened: "The agent can write files there that run code on the Host, Do not open it with `git`, an editor or Finder." has a comma in place of a full stop. "no private address unless a rule opens it (such a rule is not known)" does not say what is not known.
   - Expected: clean sentences in the section that matters most.
   - Fix: use a full stop in the first, and write "(not tested with such a rule)" in the second, if that is the meaning.

10. `[severity: minor]` `[type: replay-gap]` `[goal: 2]` **No replay for any step of stage B.**
    - Where: `<WS>/replays/` (empty); `docs/sandbox/how-to-connect-an-ade.md:56`.
    - What happened: "Not known. These settings come from the VS Code Remote Development FAQ" (link removed from the quote). This step decides whether I use the tool.
    - Expected: one recorded run on the real Host.
    - Fix: record the five runs of section 7, VS Code first.

## 11. Out of scope

| What I wanted | Where the limit is stated | Minute | In time? |
|---|---|---|---|
| Use on the company laptop | `README.md:61-62`: "A corporate HTTP proxy is not supported." | 2 | In time |
| One managed setup for the team | `README.md:201-202`: "La boiste is for one person, on their own Host. You can share a `Boistefile.cue`, but each person approves their own copy" | 3 | In time |
| My folder mounted in the sandbox, as in a dev container | `README.md:34`: "The sandbox does not see your folders." | 1 | In time |
| VS Code as in Dev Containers | `docs/sandbox/how-to-connect-an-ade.md:56`: "Not known." | 22 | Late (finding 5) |

Opinion: the scope is right for a personal project. "No mounted folder" is a real change of habit for a dev container user, and the README says it early.

## 12. What works well

- "In short" and "What stays open" in the README: the limits are plain and come before the install.
- The corporate proxy, the one-person scope and the unmounted folders are each stated in one sentence, in time.
- "Not known" is used honestly everywhere.
- The `custom-dockerfile` example has the right scenario, a short file and useful comments.
- `check` passed on the first try, and its output is readable.
- `plan` looks like Terraform and shows hosts, secrets and volumes with no secret value.
- The VS Code section, although untested, gives exact settings and hosts.
