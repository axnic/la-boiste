# Consolidation of run 202612241144, round 2

## Summary

The count of important `doc` findings went from 28 to 18, with no blocker. The mean doc score went from 6.4 to 7.1, and the assistant mean from 6.9 to 7.4. All 8 personas passed `check` inside their budget, but no full scenario fits its budget. The finding that most readers share is one question with several answers: does a `la-boiste ssh` session have `$GH_TOKEN` and the `env` variables? Six important findings are round 1 fixes that were applied only in part (Fix now 1, 2, 3, 4, 9 and 11). `replays/` is still empty, so no stage B step was compared with a real run. No stop condition is true.

## Scores

| Persona | Doc score | Goal | Ease | Clarity | Time | Product confidence | Assistant | Last round doc score |
|---|---|---|---|---|---|---|---|---|
| ana | 7.5 | 8 | 8 | 7 | 7 | 5 | 8 | 7 |
| daniel | 7 | 8 | 8 | 6 | 7 | 4 | 8 | 7 |
| ines | 7.5 | 8 | 7 | 7 | 6 | 4 | 7 | 6 |
| kenji | 8 | 8 | 8 | 8 | 7 | 4 | 9 | 6 |
| lukas | 7 | 8 | 7 | 7 | 7 | 5 | 6 | 6 |
| priya | 6 | 7 | 7 | 5 | 6 | 4 | 7 | 6 |
| sofia | 7 | 6 | 7 | 7 | 6 | 5 | 7 | 6 |
| wei | 7 | 6 | 8 | 8 | 6 | 5 | 7 | 7 |

The two rounds use skill 3.0.0 and the same panel, so they can be compared. Only kenji (+2) and ines (+1.5) moved by more than 1 point; the other changes are noise. The product confidence did not improve: it depends on runs, not on text.

Time of the full scenario against the budget, in minutes (estimates of the personas): ana 41/30, daniel 22/20, ines 82/50, kenji 55/45, lukas 45/40, priya 52/40, sofia 46/35, wei 50/40.

Reliability:

- The round was stopped by a usage limit, then resumed. `meta.json` lists the 6 personas of the resumed part. The reports of ana and sofia are from the first part, and they are complete.
- Files of the stopped run stayed in the work folders of daniel, kenji, priya and wei, and in the assistant folders of ines, kenji and lukas. The assistant of ines read her old draft.
- The assistant of wei read the real state directory of the Mac again, as in round 1. Give each assistant its own `HOME`.

## Counts of findings (after merge)

| Type | Blocker | Important | Minor | Last round (blocker + important) |
|---|---|---|---|---|
| doc | 0 | 18 | 45 | 28 |
| product | 0 | 0 | 5 | 3 |
| maintainer-decision | 0 | 0 | 1 | 0 |
| replay-gap | 0 | 9 | 2 | 8 |

How the counts were made:

- One fact is one finding, also when it is in several places. The assistant grade counts as one reader.
- The 45 minor `doc` findings are 6 in Fix now and 39 in Backlog.
- wei 5 (`replay-gap`) is the same fact as an assistant `doc` finding. It is counted as `doc` (Fix now 16).

Stop rule:

1. False. The best doc score is 8, and three assistant scores of eight are 8 or more.
2. False. 18 important `doc` findings remain.
3. False. The count decreased (28 to 18).

## Context check

- Notes about la boiste before the reading: none.
- File outside `<WS>`: kenji answered "yes, one": "It is the saved output of a command that I ran on `<WS>/repo`, because the output was too long." The content comes from the clean copy, so the result stays valid.
- Several personas saw file names in `assist/` and `grade/`, and opened none.

## Fix now

"Reproduced" means that the consolidator ran `check` or `plan` with `<WS>/bin/lb`. No MicroVM ran.

`README.md` has 1,491 words for a limit of 1,500. Items 4 and 17 change it, so cut other text in the same edit.

### Goal 1

1. **Important. The comparison page says "Not checked" for the dev container.** (daniel)
   - Where: `docs/technical-choices.md:118-123`, rows "Network filter" and "Secrets", column "A dev container, Docker Sandboxes".
   - Against: `README.md:209`: "A dev container adds a network filter and secrets only if you set them up."
   - Fix: split the column in two. Put the fact of the README in the dev container cells. Keep "Not checked" for Docker Sandboxes. Round 1 asked for this (its item 1); only the README changed.

### Goal 2, important

2. **The pages disagree on the variables of a `la-boiste ssh` session.** (daniel, lukas, priya, sofia, assistant)
   - Where: `docs/sandbox/reference.md:157-161`: "Not known: `su agent -c` stood in for it" and "A missing placeholder has no known workaround." `docs/sandbox/secrets.md:136`: not known.
   - Against: `docs/sandbox/how-to-work-on-a-project.md:119`: "`echo $GH_TOKEN` prints `LB_PH_GH_TOKEN`". `docs/verification.md:154`: verified in the sandbox. The clone and push of `:120` use a helper that reads `$GH_TOKEN`.
   - Fix: write in `verification.md:154` which kind of session the run used; only the maintainer knows it. The table of `reference.md` owns the answer: give that result for `secrets`, and keep "not known" for `env` and the CA variables. Align `secrets.md:136`. Link the table from step 4 of the project guide and from preset 3 (`docs/agent-guide.md:221`, `PGPASSWORD`). If the session is not known, the replay `ssh-env-variables` settles all of it.
3. **The `agent` stage for a Debian image is incomplete.** (daniel, assistant)
   - Where: `examples/custom-dockerfile/README.md:36-47`.
   - Problem 1: the stage does not install Claude Code, but `Boistefile.cue` of the example has `#install: false`. The reader gets a sandbox with no `claude`, and `check` and `plan` say nothing.
   - Problem 2: a dev container that ends with `USER node` runs `apt-get` and `usermod` with no root rights, and the last user is not `root`, which line 9 requires.
   - Fix: add `USER root` after `FROM devcontainer AS agent`. Add the `ENV` line and the `npm install -g ... @anthropic-ai/claude-code` line of `image/Dockerfile`. Add the agent CLI to the requirements of line 9. Say that paths in `/home/node` become `/home/agent`. Keep "Not known" until the replay.
4. **The version that the reader needs has no action, and the README does not give it.** (ana, kenji)
   - Where: `docs/getting-started.md:28`: "If the install gives 0.0.x, 0.1.0 is not released yet." `README.md:96` asks only that each command prints a version.
   - Problem: the newest tag in the local repository is `v0.0.5`; the releases on GitHub were not checked. If 0.1.0 is not released, each new reader stops here.
   - Fix: release 0.1.0 before these pages are published, then delete the sentence. Until then, say what to do, for example "wait for 0.1.0" or a build from the source. In step 4 of the README, write "msb 0.8.5, and la boiste 0.1.0 or newer".
5. **The tutorial does not say where the Node.js 22 lines go.** (ana)
   - Where: `docs/getting-started.md:70`.
   - Problem: at the end of the file, the two lines pass `check` and have no effect. Reproduced: the image hash is the same as with no lines (`49efc1e17011`); inside `sandbox` it changes and `nodejs.org:443` appears.
   - Fix: put the two lines as comments in the `sandbox` block of the file. Add `node --version` to step 8.
6. **The Gitea variant does not give the path that keeps the token out of the sandbox.** (kenji, assistant)
   - Where: `examples/python-client/README.md:30`.
   - Fix: add one sentence with a link to "Files and code in and out with no forge": the Host clones from the forge, pushes to the sandbox and fetches the branch back. The sandbox then needs no rule for the local network and no token.
7. **The Gitea variant uses `$GITEA_TOKEN` with no check.** (kenji)
   - Where: `examples/python-client/README.md:33-39`, against `docs/sandbox/reference.md:158` (`env`: "Not known").
   - Fix: add `echo ${GITEA_TOKEN:+set}` before the `git config` command, and link the table of item 2 for an empty result.
8. **The guide for parallel agents works only with an ADE.** (priya)
   - Where: `docs/sandbox/how-to-run-parallel-agents.md:13-15`: "In the ADE, add the repository."
   - Fix: add a short part "Without an ADE" with `git worktree add` for each agent and one terminal for each. In "Limits", add that the agents share the MCP servers with `sessions: "shared"`. Round 1 had this in its backlog.
9. **The rule for `libatomic` is not the same on each page.** (priya)
   - Where, missing: `docs/boiste-library.md:642` has `tools: node: "22"` with no `libatomic`. Reproduced: `check` gives "8 passed, 1 skipped". The consolidator found the same in the "After" example of `docs/configuration.md:209`.
   - Where, not needed: `docs/boiste-library.md:492`, `:520` and `:613`, and `docs/sandbox/how-to-use-a-private-registry.md:30` and `:80` add it by hand next to a `lang.node` product. `docs/boiste-library.md:477` and `:576` and `docs/configuration.md:180` say that each Node.js image needs it.
   - Fix: apply the decision of 2026-12-24 everywhere: only a `node` in `#mise.tools` needs the package. Add it to the two examples, remove it from the `lang.node` examples, and limit the three sentences.
10. **The remedy for a push to `main` has no steps.** (sofia, assistant)
    - Where: `docs/security-model.md:181` and `examples/python-client/README.md:46`: "Add a rule on the forge that refuses the token on each branch except `agent/*`."
    - Problem: a client contract can depend on this rule. A branch rule on GitHub probably applies to people and not to one token (knowledge of the persona, not checked).
    - Fix: add a short section "Protect the main branch" to `docs/sandbox/how-to-work-on-a-project.md`: a link to the GitHub page about rulesets, the case of a person who can bypass the rule, and a test push to `main` that must fail. Check the facts in the GitHub documentation first. The other two places link to it. The limit itself is closed (out of scope).
11. **"Go back to the previous configuration" does not say that the image is built again.** (wei)
    - Where: `docs/cli/how-to-change-an-environment.md:52`, against `docs/cli/commands.md:306`: "`start` removes from msb the old images that the rebuild replaced."
    - Fix: say that a return after an image change builds the image again, needs the network, and can give other versions of what is not pinned.

### Goal 2, minor, 2 readers or more

12. **A maintainer word is in user pages.** (kenji, lukas, sofia)
    - Where: `examples/python-client/README.md:24` and `docs/agent-guide.md:222`: "until the replay `ssh-uv-sync`".
    - Fix: write "Not known: `uv sync` in the sandbox. `uv pip install` works." The round 1 fix added this text.
13. **"Seen, no command recorded" confuses the reader of the tutorial.** (ana, assistant)
    - Where: `docs/getting-started.md:3`. ana skipped the block. The assistant told its user that the commands are not in the documentation.
    - Fix: keep the summary, the duration and the steps at the top. Move the status to the end, in plain words: "The maintainer did these steps once and did not keep the commands of that run."
    - Conflict: the status words of `verification.md` stay as they are there. Only the tutorial uses plain words.
14. **A user of chezmoi or stow has no next step.** (priya, assistant)
    - Where: `examples/daily-driver/README.md:5`; `docs/sandbox/reference.md:52`.
    - Fix: in the example, add one sentence: run the tool in the sandbox after each `start` that recreates it, or in a `provision` step, marked "not known". The reference links to it.
15. **The backup of a volume needs three places.** (wei, assistant)
    - Where: `docs/cli/how-to-change-an-environment.md:35`; the command is in `docs/cli/commands.md:570-574`, under "no forge".
    - Fix: put the `tar` command for `work` in step 4, with the word "backup". Say if a copy of the folder `~/.microsandbox/volumes/<name>_<volume>` of a stopped environment is supported, or "not known". `commands.md` keeps the details.
16. **The owner of the parent folder of a mount is not stated.** (wei, assistant)
    - Where: `docs/sandbox/reference.md:241-247`. For a volume on `/home/agent/go/pkg/mod`, the owner of `/home/agent/go` is not given. If it is `root`, Go cannot write next to the mount.
    - Fix: add "parent folders that the mount creates: not known" to the table, until the replay `start-go-golangci`.

### Goal 3, important

17. **The network pages present prototype tests as tests of la boiste.** (ines)
    - Where: `docs/sandbox/network.md:44` ("The end-to-end tests tried the usual ways around the filter"), `docs/sandbox/network-reference.md:72` ("Blocked paths"), `README.md:155`.
    - Against: `docs/verification.md:114`: prototype, "not repeated with `la-boiste`". In `verification.md:28`, "end-to-end" means the real CLI.
    - Fix: add "(tested once with a prototype, not with `la-boiste`)" in the three places, as `docs/security-model.md:53` does. Round 1 had this in its backlog.
18. **Three pages say that no record of a denied request exists, but msb logs a refused secret.** (ines)
    - Where: `docs/sandbox/network-reference.md:49`, `docs/security-model.md:185`, `docs/sandbox/how-to-allow-a-domain.md:133`; against `docs/sandbox/secrets.md:166` ("block and log").
    - Evidence: `docs/experimentations/05-mcp-secrets/RESULT.md:141-146` shows two WARN lines, read with `msb logs <vm> --source all --debug`, in an MCP server MicroVM.
    - Fix: `secrets.md` owns the fact and gives the command, with "not known in a sandbox of `la-boiste`". The three pages add "except a placeholder sent to a wrong host" and the link.
19. **The VS Code section advises what the same page forbids.** (priya)
    - Where: `docs/sandbox/how-to-connect-an-ade.md:58`: put `Include <state directory>/ssh_config` in `~/.ssh/config`. Line 48: "Do not copy the entry into `~/.ssh/config`", because of `ForwardAgent yes` in `Host *`.
    - Problem: `docs/cli/host-integration.md:31` says that the file sets no `ForwardAgent`, so the `yes` of the user applies through an `Include` too. The sandbox then gets the whole SSH agent of the Host. This comes from the rules of OpenSSH, not from a run.
    - Fix: remove the `Include` option and keep `remote.SSH.configFile`. If the maintainer wants the `Include`, the generated file must first set `ForwardAgent no`; this is a product change.
20. **The parallel agents guide does not say that nobody tested it.** (priya)
    - Where: `docs/sandbox/how-to-run-parallel-agents.md:3`, against `docs/verification.md:186`: "Not known: the runs used one worktree and one compose project".
    - Fix: add "Not known: no run used two agents at once" at the top.
21. **The PostgreSQL test did not cover TLS.** (lukas)
    - Where: `docs/sandbox/network-reference.md:145`: "the server answers `N` with strict off".
    - Problem: `N` means that the server refuses TLS. The page says only that a full login is not known.
    - Fix: add "`N` means that this server has no TLS: PostgreSQL with TLS is not known". Give PostgreSQL its own row in the table of test results.
22. **No page says how to return to an older CLI.** (wei)
    - Where: `docs/cli/how-to-change-an-environment.md:120-129`. A search for "downgrade" and "previous version" finds nothing.
    - Fix: add one line: how to install an older release, and "not known" for an older CLI that reads the state directory of a newer one. Round 1 had this in its backlog.

### Goal 3, minor, 2 readers

23. **The sign-in of Claude Code has two statuses, and its evidence proves nothing.** (ines, sofia)
    - Where: `docs/sandbox/how-to-sign-in-to-claude-code.md:3`: "Verified on 2026-12-23". `docs/verification.md:201` and `docs/security-model.md:170`: "Seen, no command recorded".
    - Also, "The daemon log showed no refused host" (same line, and `verification.md:201`): `docs/sandbox/how-to-allow-a-domain.md:133` says that this log never shows them.
    - Fix: write "Seen, no command recorded" in the how-to, and remove the sentence about the log in both pages.

### Goal 4, important

24. **msb is not in the component table.** (lukas)
    - Where: `docs/architecture.md:15-21`. msb filters the network, ends TLS and holds the real secret values, but it has no row.
    - Fix: add a row for msb: where it runs, its lifetime, what it holds, with "not known" for its processes if necessary. Add "creates and stops the sandbox" to the row of the Daemon.

## Backlog

Minor `doc` findings that one reader saw. "(R1)" means that round 1 had it in its backlog too.

1. ana. `docs/getting-started.md:131`: status and instruction are in one sentence. Write "La boiste was never tested on a Mac with 8 GB", then the advice, then the 2G after the build. (R1)
2. ana. `docs/getting-started.md:179`: say that a project that needs a `.env` needs one in the sandbox, with test values only.
3. ana. `README.md:152`: "the Host files that you mount" suggests a folder mount. Say in line 34 that a project folder cannot be mounted. (R1)
4. ana. `docs/getting-started.md:213` uses `localhost`, but `docs/verification.md:132` tested `127.0.0.1`. Use the tested form.
5. daniel. `docs/sandbox/how-to-work-on-a-project.md:78-79`: with a Dockerfile image, `#mise: git` has no effect. Say to copy only `secrets` and to use `git config`.
6. ines. `docs/sandbox/how-to-work-on-an-untrusted-repository.md:18-19`: say that the connections of the code leave no list. (R1)
7. ines. `docs/sandbox/network.md:41`: "DNS is not a channel to send data out". Add "with strict mode on and the tested rules". Do it with Fix now 17. (R1)
8. ines. `docs/verification.md:187` and `:191`: the same row twice. Keep one, with the two links.
9. kenji. `docs/security-model.md:178`: name plain HTTP and IP addresses too, for a `sendTo` host.
10. kenji. `docs/sandbox/network-reference.md:76`: write "Plain HTTP to an IP address that no rule opens". Experiment 09 confirms this condition (`http://1.1.1.1/`, `RESULT.md:235`).
11. kenji. `docs/architecture.md:11` and `:27`: the builder is in neither diagram. Do it with Fix now 24.
12. kenji. `docs/sandbox/reference.md:361-368`: add the path of a `dir` volume. The images and the builder disk stay in `docs/cli/host-integration.md`, which owns the list.
13. kenji. `docs/glossary.md:29`: no page names the hypervisor that msb uses on macOS. Name it, with its source.
14. kenji. `docs/sandbox/how-to-work-on-a-project.md:158`: link the Gitea variant here too, and add the exception to line 7.
15. kenji. `README.md:23`: ADE has no definition at its first use. Link the glossary.
16. kenji. `README.md:156`: three ideas in one sentence. Write three sentences.
17. lukas. `docs/architecture.md:5` and `:41`: "one vsock channel" is three vsock ports in the code (5000, 6000, 7010). Say "one port for each service".
18. lukas. `docs/architecture.md:35`: say that TLS on port 443 ends in msb, then link. Write "declared domains and addresses". (R1)
19. lukas. `docs/sandbox/reference.md:165`: "The table below" is above. Split the paragraph. (R1, in part)
20. priya. `docs/sandbox/secrets.md:186` and the comments of three examples and of the sign-in how-to say that the sign-in survives a rebuild. `docs/boiste-library.md:133` says "Expected, not known". Write "expected".
21. priya. `examples/mcp-servers/README.md:69`: "So the declaration stays after a rebuild", then `:71` "Not known". Write "should stay (not known)".
22. priya. `docs/sandbox/how-to-work-on-a-project.md:117`: give a `files` entry for the credential helper, after a test. The decision of 2026-12-24 keeps the manual step, so this is an addition only.
23. priya. `examples/daily-driver/README.md`: say under "Limits" that the example was only checked, never started (`docs/verification.md:203`).
24. priya. `docs/configuration.md:218`: give one list "What is pinned", with the apk packages, the builder and the `lang.*` defaults. `reference.md#image` owns the pin policy, so put it there and link it.
25. priya. `docs/boiste-library.md:619`: "(verified)". `docs/verification.md:70` says "Seen, no command recorded".
26. priya. `docs/sandbox/how-to-sign-commits.md:80`: "The cause is not known." `docs/verification.md:124` gives the cause and the fix. (R1)
27. priya. `docs/sandbox/how-to-connect-an-ade.md:93`: nothing on `tmux`, `TERM` or a lost connection. Add it after one real session.
28. sofia. `examples/python-client/Boistefile.cue:2` and `:44`: "It never reads the key." Add "unless the host sends the header back".
29. sofia. `docs/sandbox/how-to-run-parallel-agents.md:52`, `docs/security-model.md:192` and `docs/verification.md:187`: two files with the same name are "not known", but `docs/cli/commands.md:310` says that `start` refuses the second. Write "refused by `start` (not tested on a MicroVM)".
30. sofia. `examples/python-client/Boistefile.cue`: add `#mise: git` with a name and an email.
31. sofia. `examples/python-client/README.md:9`: "The narrowest network", but `api.github.com:443` is open with no use. Close it with `false`. Two assistants left it open too. (R1)
32. sofia. `docs/security-model.md:192`: "For two clients, the separation against a hostile agent is not known." Put it in the "Limits" of python-client, and in `README.md:178` if the word limit allows it.
33. sofia. `examples/python-client/README.md:26`: link directly to `#keep-two-projects-apart`.
34. sofia. `docs/sandbox/how-to-run-parallel-agents.md:52`: "two machines of 4G", but the default is 2G. Say where 4G comes from.
35. wei. `docs/cli/how-to-change-an-environment.md:58`: show `#mise: tools: "golangci-lint": "latest"` inside `sandbox`, and name the `lang.*` products.
36. wei. `docs/sandbox/reference.md:210`: say that `size` is for `disk` only, and which kind to use for a cache with a maximum size. (R1, in part)
37. wei. `docs/cli/how-to-change-an-environment.md:67`: say that one `y` approves all the changes, and how to refuse one. (R1)
38. wei. `docs/cli/how-to-change-an-environment.md:53`: `tar -x` keeps the files that came after the copy. Say it.
39. wei. `docs/cli/troubleshooting.md:213`: say that `stop` ends the agents that run, and that the files stay.

## Product

1. **Minor. `#mise` is accepted with no message where nothing reads it.** (ana, daniel)
   - Reproduced in two cases: `#mise` at the top level of the file, and `#mise` in a sandbox with an own Dockerfile. Both give "8 passed, 1 skipped". It causes Fix now 5. Round 1 raised the second case as important (its product item 1).
   - Fix: a `check` warning, "nothing reads `#mise`". Probable place: `internal/config/schema.cue`, `internal/diagnostic/`.
2. **Minor. An IP address in `sendTo` gives an unclear error.** (kenji)
   - Reproduced: `"192.168.1.20": "192.168.1.20"   # field not allowed`. Raised in round 1.
   - Fix: "a sendTo host must be a domain name". Probable place: the error messages of the schema, `internal/config/`.
3. **Minor. `size` on a `dir` volume gives an unclear error.** (wei)
   - Reproduced: `conflicting values "disk" and "dir"` and `field not allowed`, plus four errors on `mounts` in the quickstart file.
   - Fix: "`size` is only for `kind: "disk"`". Same place. Do it with the folder mount message of round 1.
4. **Minor. The strict mode advice of `check` omits the cost of an IP rule.** (lukas)
   - Reproduced: with an IP rule, `check` is green and does not say that the name of the server no longer resolves.
   - Fix: add "(then connect by address)" to the message, and update `docs/sandbox/how-to-allow-a-domain.md:107`. Probable place: `internal/diagnostic/`.
5. **Minor. One cause gives two errors.** (priya)
   - Reproduced: a missing signing key is reported under `sshAgent` and under `"/etc/gitconfig#key"`. priya saw the same with `dotfiles` and `tools` (not repeated here).
   - Fix: one error, on the field that the user wrote. Probable place: `internal/diagnostic/`.

Round 1 product items 2, 3, 4 and 6 (the effect of a secret on a host without port 443, the two `plan` errors about the build network, the folder mount message) were not raised again. The Go code did not change since, so they are still open.

## Questions for the maintainer

1. **Must the port of the builder be bound to `127.0.0.1` explicitly?** (lukas, minor)
   - Today, `internal/image/builder.go:346` uses `Ports`. The MCP servers use `LoopbackPorts` (`internal/toolset/mcp/vm.go:139`). BuildKit has no TLS and no authentication. `docs/security-model.md:64` and `:208` say that the listen address is "not known".
   - a. Yes, use `LoopbackPorts`. Product: a small change. Doc: the two "not known" go away.
   - b. No, but verify with `lsof` (replay `host-listening-ports`). Doc: the result replaces "not known".
   - c. Leave it. Doc: no change.
   - Recommendation: a.

Two fixes also need a fact or a choice from the maintainer: the kind of session of the verified run (Fix now 2), and whether to keep the `Include` option with a product change (Fix now 19).

## Limits that the readers met

| Limit | Personas | Stated in | Learned (minute) | Result |
|---|---|---|---|---|
| No mount of a project folder | ana, daniel | `README.md:34` | 1, in time | Closed. Wording: Backlog 3 |
| 8 GB of memory is not known to work | ana | `README.md:60` | 2, in time | Closed. Replay gap |
| An allowed host accepts data for any account | ana, ines, sofia | `README.md:32` and `:164` | 1 to 4, in time | Closed |
| Do not open the folder of a volume | ana | `README.md:175` | 3, in time | Closed |
| No corporate HTTP proxy | daniel | `README.md:62` | 2, in time | Closed |
| One person, no team setup | daniel | `README.md:201` | 4, in time | Closed |
| No route to the Host | daniel | `README.md:156` | 3, in time | Closed |
| No record of the connections | ines, lukas, sofia | `docs/security-model.md:185`, `docs/sandbox/network-reference.md:49` | 12 to 24, in time | Closed. The statement is not exact: Fix now 18 |
| No test tries an escape | ines | `README.md:153` | 4, in time | Closed |
| The sign-in token of the agent CLI is readable | ines, kenji, sofia | `README.md:167` | 3 to 7, in time | Closed |
| A secret is usable during the run | ines, sofia | `README.md:169` | 3 and 4, in time | Closed |
| No authentication on the MCP URL | ines | `docs/security-model.md:138` | 20, in time | Closed |
| Linux is not known | kenji | `README.md:50` | 3, in time | Closed |
| No `secrets` for a forge on the local network | kenji | `docs/sandbox/how-to-work-on-a-project.md:3` | 27, in time | Closed (late in round 1). Other way: Fix now 6 |
| A private address rule is not known | kenji | `README.md:156` | 7, in time | Closed. Replay gap |
| A database password cannot be a placeholder | lukas | `docs/sandbox/network.md:56` | 18, in time | Closed |
| A domain rule on 5432 needs strict mode off | lukas | `docs/technical-choices.md:127` | 14, in time | Closed |
| PostgreSQL with TLS is not known | lukas | Not stated clearly | 45, late | Fix now 21 |
| No rule for branches | lukas, sofia | `docs/security-model.md:181` | 40 (late, no work lost) and 7 (in time) | Closed. Remedy: Fix now 10 |
| No chezmoi repository in `dotfiles` | priya | `examples/daily-driver/README.md:5` | 6, in time | Closed. Next step: Fix now 14 |
| No OAuth and no hosted server in `toolset.mcp` | priya | `examples/mcp-servers/README.md:86-87` | 11, in time | Closed (not stated in round 1) |
| Agent CLIs are not pinned | priya | `docs/sandbox/reference.md:51` | 3, in time | Closed (decided, planned) |
| No build without cache | priya | `docs/sandbox/reference.md:54` | 26, in time | Closed (decision of 2026-12-24) |
| Two environments against a hostile agent: not known | sofia | `docs/security-model.md:192` | 12, in time but hard to see | Closed. Visibility: Backlog 32 |
| No snapshot, no undo | wei | `docs/cli/how-to-change-an-environment.md:35` and `:49` | 6, in time | Closed |
| No `git push` over SSH with the quickstart file | wei | `examples/quickstart/Boistefile.cue` | From the file, in time | Closed |
| No partial approval in a terminal | wei | `docs/cli/commands.md:395` | 35, in time | Closed. Place: Backlog 37 |
| Other msb 0.8.x are not known | wei | `README.md`, Compatibility | 3, in time | Closed |
| No purge command | wei | `docs/cli/host-integration.md` | 46, in time | Closed |
| Return to an older CLI | wei | Not stated | 50, late | Fix now 22 |

Opinions: all 8 personas find the scope right or reasonable for one person. Their wishes are a tested run on Linux (kenji), a list of refused names (ines), chezmoi (priya), and one tested copy and restore (wei).

## Not found in the current docs, or closed

- No finding was removed as "not found". Each `doc` and `product` finding was found at its place in `<WS>/repo/`.
- Closed by a decision or by the scope: only the limits marked "Closed" in the table above. No persona raised them as findings.
- kenji 5 (Backlog 11) stays: it asks for the builder in a diagram. The part "shared by all the environments" is closed by the decision of 2026-12-24 ("fixed in a branch"), so do not add that word to the diagram.
