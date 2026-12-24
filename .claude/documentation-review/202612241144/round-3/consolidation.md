# Consolidation of run 202612241144, round 3

## Summary

The count of important `doc` findings went from 18 to 16, with no `doc` blocker. Two more important findings were closed by earlier decisions of the maintainer, so the real progress is small. The scores did not improve: the mean doc score is 6.8 (7.1 in round 2) and the assistant mean is 6.9 (7.4), and each change of a doc score is 1 point or less. One blocker is not a text problem: the documented files need la boiste 0.1.0, which is not released, so four personas cannot follow the install (Question 1, Fix now 1). The next obstacle is the unknown state of `$GH_TOKEN` in a `la-boiste ssh` session: one replay settles it, and `replays/` is empty for the third round. No stop condition is true.

## Scores

| Persona | Doc score | Goal | Ease | Clarity | Time | Product confidence | Assistant | Last round doc score |
|---|---|---|---|---|---|---|---|---|
| ana | 6.5 | 6 | 7 | 7 | 6 | 4 | 9 | 7.5 |
| daniel | 7 | 8 | 8 | 6 | 7 | 3 | 7 | 7 |
| ines | 7 | 6 | 7 | 8 | 5 | 4 | 6 | 7.5 |
| kenji | 7 | 8 | 7 | 7 | 6 | 4 | 6 | 8 |
| lukas | 7 | 8 | 7 | 7 | 6 | 5 | 6 | 7 |
| priya | 6 | 6 | 6 | 6 | 5 | 4 | 6 | 6 |
| sofia | 7 | 6 | 7 | 7 | 6 | 5 | 7 | 7 |
| wei | 7 | 8 | 7 | 7 | 6 | 6 | 8 | 7 |

The two rounds use skill 3.0.0 and the same panel, so they can be compared. The three doc scores that went down (ana, ines, kenji) moved by 1 point or less: this is noise.

Time of the full scenario against the budget, in minutes (estimates of the personas): ana 39/30, daniel 22/20, ines 102/50, kenji 61/45, lukas 61/40, priya 49/40, sofia 42/35, wei 40/40. All 8 pass `check`, but no scenario fits its budget with a margin.

Reliability:

- **The assistants still have no `HOME` of their own.** The decision after round 2 was to give them one, but `scripts/run-round.sh` does not set it. The assistant of wei ran `status`, `volume ls` and `list` with the real `HOME`.
- **The assistant of lukas read `personas/lukas.md`** (its stages and its questions). Its score of 6 is not comparable. Each assistant starts in `<WS>`, which holds `personas/` and `agents/`.
- daniel wrote two temporary files in `/tmp`, then deleted them. This has no effect on the result.

## Counts of findings (after merge)

| Type | Blocker | Important | Minor | Last round (blocker + important) |
|---|---|---|---|---|
| doc | 0 | 16 | 39 | 18 |
| product | 0 | 1 | 3 | 0 |
| maintainer-decision | 1 | 0 | 0 | 0 |
| replay-gap | 0 | 11 | 2 | 9 |

How the counts were made:

- The assistant grade counts as one reader. The 39 minor `doc` findings are 4 in Fix now and 35 in Backlog.
- The release of 0.1.0 is counted twice on purpose: the release itself is a decision (blocker, ana), and the text of the install is a `doc` finding (important).
- The important `product` finding is not new: round 2 had it as minor. daniel now rates it important.
- Without the two findings closed by a decision (ines 1 and 3), the `doc` count would be 18, the same as in round 2.

Stop rule:

1. False. The best doc score is 7, and two assistant scores of eight are 8 or more.
2. False. 16 important `doc` findings remain.
3. False. The count decreased in each round (28, 18, 16).

## Context check

None. All 8 personas answered "no" to the two questions. Several listed the names in the report folder, and opened nothing there.

## Fix now

"Reproduced" means that the consolidator ran `check` or `plan` with `<WS>/bin/lb`. No MicroVM ran.

`README.md` has 1,500 words, which is exactly its limit. Items 1 and 2 change it, so cut other text in the same edit.

### Goal 1

1. **Minor. Two key sentences about the network are hard to read, and lose the status of their test.** (ines, kenji)
   - Where: `README.md:156`: "The sandbox has no route to the Host, and no private address unless a rule opens it (you can write a rule for a private address, but how it behaves is not known)." `docs/sandbox/network.md:5`: "The Host has no route from the sandbox", and "where a root agent cannot change it". `docs/architecture.md:50`: "The agent cannot change the allow list, whatever its privileges."
   - Problem: three ideas are in one sentence, and one sentence is in the reversed order. The no-route result and the filter result come from one test with a prototype (`docs/verification.md:114-115`). Only `README.md:155` says so.
   - Fix: write "The sandbox cannot reach the Host. It cannot reach your local network, unless you write a rule for an address. How such a rule behaves is not known." Make the prototype note of line 155 cover the two results. In the two other pages, link to `verification.md#network`.

### Goal 2, important

2. **The install cannot satisfy its own last step, and the README gives no way out.** (ana, daniel, kenji, wei)
   - Where: `README.md:84` ("Download the latest release") and `README.md:96` ("la boiste 0.1.0 or newer (0.1.0 is not released yet)"). `README.md:44` says "v0.1.x: Built and tested". The way out is only in `docs/getting-started.md:28`.
   - Problem: the reader learns it after the installation. The newest tag of the local repository is `v0.0.5`; the releases on GitHub were not checked.
   - Fix: if 0.1.0 is released first (Question 1), delete each "not released yet". If not, put one note at the start of "Install", with the link to the build from the source. Mark v0.1.x "not released yet" in the Compatibility table. Add the same note to the "In short" of the tutorial. Round 2 asked for a way out (its item 4); the edit added only the status.
3. **The instructions that use a placeholder do not say that it can be missing.** (daniel, ines, sofia, priya)
   - Where: `examples/python-client/README.md:24` (no warning), `docs/sandbox/secrets.md:121` ("A program reads the placeholder from the environment"), `docs/sandbox/how-to-work-on-a-project.md:119` (the warning comes after the token is made), `docs/verification.md:120` ("Verified", with no word about the kind of session).
   - Against: `docs/sandbox/reference.md:161`: "A missing placeholder has no known workaround." But the value is fixed, `LB_PH_<NAME>`, so an `export` by hand is an obvious candidate.
   - Fix: `reference.md:161` owns the fact. Replace its last sentence with `export GH_TOKEN=LB_PH_GH_TOKEN`, marked "not known". Then add `echo $GH_TOKEN` and the link to that line in the example and next to the `curl` command of `secrets.md`. Move the warning of the how-to to the start of its token section. In `verification.md:120`, add "kind of session not known", as line 154 does (decision of 2026-12-24). The replay `ssh-env-variables` then replaces all of this.
4. **A promised step is missing: how to send later changes of the Mac into the sandbox.** (ana)
   - Where: `docs/getting-started.md:245` sends the reader to `docs/cli/commands.md:547`, "Files and code in and out with no forge". That section shows only the first push and the clone. No page has `git pull`.
   - Fix: add the second round to `commands.md`, which owns this flow: `git push` again on the Host, then `git pull` on `main` in the clone of the sandbox. The tutorial keeps its link.
5. **In the Gitea variant, the code that puts the token in the sandbox follows the paragraph about keeping it out.** (kenji)
   - Where: `examples/python-client/README.md:32-36`: "To keep the token out of the sandbox, use the path with no forge", then the block `sandbox: env: GITEA_TOKEN: ...`.
   - Problem: a reader can copy the block and believe that the token is hidden. The agent can read it. The fix of round 2 put the paragraph in this place.
   - Fix: make two headed options. "A. No forge: the token stays on the Host" comes first. "B. Direct access: the agent can read the token" holds the rule, the CUE block and the `git config` command.
6. **"Add a tool to the image" does not say where the download hosts come from.** (wei, priya, assistant)
   - Where: `docs/cli/how-to-change-an-environment.md:58-59`; `docs/sandbox/reference.md:53` ("the library adds the build hosts of `tools`"); `docs/boiste-library.md:610` ("A tool from a different source needs its own hosts").
   - Reproduced: with `#mise: tools: go: "latest"`, `check` passes, and `plan` has no `dl.google.com:443`, `proxy.golang.org:443` or `sum.golang.org:443`. The library lists the first one as a build host of Go, so the build probably fails (not run).
   - Fix: make step 1 of the guide "For a language, add `lang.<language>.#use`: it installs the tool and opens its hosts", with Go as the example. In `reference.md:53`, say that the library adds only the hosts of mise itself. In `boiste-library.md`, say how to find the source of a mise tool (check the command in the mise documentation), with `neovim` and `tmux` as examples.
7. **The chezmoi and stow case has no block to copy.** (priya)
   - Where: `examples/daily-driver/README.md:5`: "or in a `provision` step. Not known: no run did this."
   - Problem: `provision` runs as `root`, the dotfiles belong to `agent`, and the tool must be in `tools`. priya guessed all three.
   - Fix: add a `provision` example that runs chezmoi as `agent`, with the tool in `#mise.tools` and no `dotfiles` field. Keep "Not known" until the replay `start-provision-chezmoi`.
8. **A value of the agent guide fails `check`.** (priya)
   - Where: `docs/agent-guide.md:81`: `{claude: {npm: ["@anthropic-ai/claude-code"]}}`.
   - Reproduced: `cmds   # field not allowed`. With `cmds: []`, the file passes.
   - Fix: add `cmds: []` to the value, and say that both keys are required. If Product 2 is done, only the value of today stays.
9. **"Protect the main branch" does not limit the token to `agent/*`.** (sofia)
   - Where: `docs/sandbox/how-to-work-on-a-project.md:131`: "add a ruleset for the branch `main`".
   - Problem: the token can still push to each other branch. A client contract can ask for "only `agent/*`". The limit of la boiste itself is closed (out of scope). This is about the advice for the forge.
   - Fix: say that this ruleset protects `main` only. Add a second ruleset for all the branches except `agent/**`, marked "not known", after a check in the GitHub documentation.
10. **Two pages give opposite instructions for `strict`.** (assistant: ines, lukas)
    - Where: `docs/agent-guide.md:96`: "`sandbox.strict` | bool | unset | never | leave unset". `docs/sandbox/how-to-work-on-an-untrusted-repository.md:14`: "Set `strict: true` on the sandbox". `examples/python-client/Boistefile.cue:35` sets it too.
    - Fix: in the guide, write "Use when: the file has only HTTPS or IP rules, and a later rule must not turn strict mode off (untrusted code, client work)". Trap: "a domain rule on another port then does not work, and `check` still exits with 0" (reproduced).
11. **Flows that need a commit in the sandbox do not give a Git identity.** (sofia, assistant)
    - Where: `examples/python-client/Boistefile.cue` (no `#mise: git`), `docs/cli/commands.md:557` ("commit, git push origin agent-work"), `docs/agent-guide.md:58` (row "No forge").
    - Fix: add `#mise: git: {name: "Your Name", email: "you@example.com"}` to the example, and one sentence with this field in the two other places. Round 2 had the example in its backlog (item 30).

### Goal 2, minor, 2 readers or more

12. **The paragraph about the variables of a session points the wrong way, and is too long to use.** (daniel, lukas)
    - Where: `docs/sandbox/reference.md:165`: "The table below gives the result". The table is above. Rounds 1 and 2 had this in their backlog.
    - Fix: write "The table above". Put a short list "Check and repair your session" first, and move the record of the test to `verification.md`. Do it with item 3.
13. **"Not known" is used in instructions, where it has no clear meaning.** (ana, wei)
    - Where: `docs/getting-started.md:135` ("Not known (Requirements): on a Mac with 8 GB of memory, close the other applications"), `docs/getting-started.md:161` ("Expected, not known: the sign-in stays"), `docs/cli/troubleshooting.md:72` ("cause given by the maintainer, not known"), `:263` and `:264` ("Action (from the code, not known)").
    - Fix: write "La boiste is not known to work on a Mac with 8 GB. If you try, close the other applications during the first build." Write "The sign-in should stay, but this is not tested." For an action, write "read in the code, not tested". For a cause, write "not verified".
    - Conflict: "not known" stays the word for a missing fact in the reference pages and in `verification.md`. Only the instructions change.

### Goal 3, important

14. **For a file from another person, the guide does not say what the plan hides.** (wei)
    - Where: `docs/cli/how-to-change-an-environment.md:67`: "Read each change". The limit is only in `docs/cli/commands.md:196`: "the plan does not show its harness, tools or shell".
    - Reproduced: with one more tool, `golangci-lint`, only the `hash` line of `plan` changes.
    - Fix: add "The plan shows a change of the managed image only as a new `hash`. To see the tools and the packages, run `diff Boistefile.cue.bak Boistefile.cue`." Link `commands.md#plan`, which keeps the detail.
15. **The daily-driver example promises a repeatable image.** (priya)
    - Where: `examples/daily-driver/Boistefile.cue:50`: "Pin "ref" to a tag or a commit to make the image repeatable." Against `docs/security-model.md:173`: "Two builds of one file can differ."
    - Fix: write "to pin the dotfiles; the agent CLIs and the system packages stay unpinned".
16. **The example for client work does not lead to the answers for the client.** (sofia)
    - Where: `examples/python-client/README.md` has no link to `docs/sandbox/how-to-describe-the-access-of-an-environment.md`. sofia used five pages, among them the 30 rows of `docs/security-model.md:161`.
    - Fix: link the guide from the example, and use the python-client file as the second worked example of the guide. It is almost the same file already.
    - Conflict: sofia asks for a table in the example. The guide owns the result table, so the example only links to it.

### Goal 3, minor, 2 readers

17. **The names of replays are in user pages.** (lukas, wei)
    - Where: `docs/verification.md:154` ("Replay `ssh-env-variables`"), `docs/sandbox/reference.md:247` ("until the replay `start-go-golangci`").
    - Fix: in `verification.md`, write the command: `la-boiste ssh -- env`, then `env` in an interactive session. In `reference.md`, write "Not known", and advise a mount on `/home/agent/go`, which belongs to `agent` by the same table. Round 2 removed one such name (its item 12), and its edits added these two.

### Goal 4, important

18. **The architecture page says "not known" for a fact that the security model gives.** (lukas, kenji)
    - Where: `docs/architecture.md:19`: "Its processes: not known" (twice). `docs/security-model.md:43`: "msb runs each MicroVM as a process on the Host, with the rights of the user".
    - Fix: write "One process of the Host for each MicroVM, with the rights of the user" in the msb row. Keep "not known" only for other processes. The fix of round 2 (its item 24) added this row.
19. **The architecture page presents the three services of the Daemon as always active.** (lukas)
    - Where: `docs/architecture.md:5` ("which serves the registry proxy, the SSH agent filter and the MCP aggregator") and `:56` ("A sandbox without its Daemon has no use"). `docs/daemon/reference.md` gives a condition for each service, and `internal/environment/daemon.go` confirms it.
    - Fix: add "each one only when the file needs it", with a link to the services table of the Daemon reference. Correct the sentence of line 56.
20. **The architecture page hides that the Daemon reads the secret values.** (lukas)
    - Where: `docs/architecture.md:30`: "The Daemon reads this copy only."
    - Checked in the code: the Daemon also resolves `env` and `secrets` from their sources on the Host when it creates the sandbox (`internal/runtime/sandbox/sandbox.go:82-87`), and it reads the known hosts file.
    - Fix: write that the Daemon takes its configuration from this copy only, and that it reads the sources of `env` and `secrets` and gives the values to msb. Correct the row "Frozen copy" of `docs/cli/host-integration.md` too.

## Backlog

Minor `doc` findings that one reader saw. "(R2)" means that round 2 had it in its backlog too.

1. ana. `docs/getting-started.md:28`: "If one of them fails" is far from the three commands. Start a new paragraph. Do it with Fix now 2.
2. ana. `docs/getting-started.md:123`: with Node.js 22, the build list has three more hosts (`mise-versions.jdx.dev`, `nodejs.org`, `tuf-repo-cdn.sigstore.dev`). Say it.
3. ana. `docs/getting-started.md:74` and `:76`: the name and the email are explained twice. Make a list of two edits.
4. ana. `docs/getting-started.md:187`: explain `site.git` (the exchange point) and `site` (the clone of the agent).
5. daniel. `examples/custom-dockerfile/README.md:28`: the linked snippet uses `mise.#Sandbox`. Give the `secrets` block here, and say that the identity comes from `git config`, because `#mise: git` has no effect with a Dockerfile image. (R2)
6. daniel. `README.md:62`: "A corporate HTTP proxy is not supported" is at the end of the line about disk space, and the "full list" of `docs/security-model.md:161` does not have it. Give it its own line, and a row in Known limits.
7. daniel. `README.md:209`: say in one sentence what a container does better.
8. daniel. `README.md`, "Documentation": repeat the link to the Dockerfile example in "Why la boiste".
9. ines. `docs/daemon/reference.md:68`: "The vsock channel is the only path." Write "the only path to the services of the Daemon".
10. ines. `docs/security-model.md:185`: the registry proxy writes a log line for each `CONNECT` host and each refusal (`internal/toolset/registry/proxy/connect.go:105` and `:119`). Add this exception, and in `docs/sandbox/network-reference.md:49` too.
11. ines. `docs/sandbox/how-to-work-on-an-untrusted-repository.md`: add a step for a key or an MCP server, with a link to `docs/sandbox/secrets.md:100`.
12. kenji. `docs/assets/diagrams/how-it-works.mmd` and `who-talks-to-whom.mmd:27`: the builder is in neither diagram. Do not write "shared" (decision of 2026-12-24). (R2)
13. kenji. `docs/sandbox/how-to-work-on-a-project.md:166` and `docs/security-model.md:178`: name plain HTTP too, not only "a local HTTPS endpoint". (R2)
14. kenji. `docs/architecture.md:24`: the locations on the disk are on three pages. Add the path of a `dir` volume to the table of `docs/sandbox/reference.md`, "msb data on the Host". (R2)
15. lukas. `docs/sandbox/reference.md:163` and `:165`: "La boiste sets none of the four CA variables itself", then "`python.uv` sets `SSL_CERT_FILE`". `plan` shows `SSL_CERT_FILE` for the python-client file. Say that the library sets one for some products. Do it with Fix now 12.
16. lukas. `docs/technical-choices.md:68` and `docs/sandbox/network-reference.md:45`: TLS interception is on when the list has at least one rule, an IP rule included (`internal/runtime/sandbox/sandbox.go`, `network`).
17. lukas. `docs/architecture.md:15-22`: add a row for the guest relays. Do it with Fix now 18 to 20.
18. lukas. `examples/python-client/README.md`: say to remove `strict: true` for a database rule, with a link to preset 3 of the agent guide.
19. priya. `examples/daily-driver/README.md`: say that the credential helper must be set again after each recreated sandbox. The declarative way that she asks for is closed (decision of 2026-12-24).
20. priya. `docs/sandbox/reference.md:73`: remove "except `auggie`", and add `auggie` to the import table (`docs/boiste-library.md:16`).
21. priya. `examples/full-reference/Boistefile.cue:274`: remove ", except "mise"". The schema has the same forms (`schema.cue:280`).
22. priya. `docs/boiste-library.md:3` and its import table: add `#Registries` to the content of `boiste`.
23. priya. `examples/daily-driver/README.md:47`: `fish -ic`, `bash -ic`, but `docs/cli/commands.md:545` has `-lic`. Use one form.
24. priya. `docs/sandbox/reference.md:150`: name the file that `MISE_ENV=lb` selects, `~/.config/mise/config.lb.toml`.
25. sofia. `examples/python-client/Boistefile.cue:2` and `:44`: "cannot read", "It never reads the key". Add "unless the API sends the header back". (R2)
26. sofia. `examples/python-client/README.md:9`: "The narrowest network", but `api.github.com:443` is open with no use. Set it to `false`: `check` then passes with 10 rules in place of 11 (reproduced). (R2)
27. sofia. `examples/python-client/Boistefile.cue:13`: "change the name, the volumes and the hosts" forgets the secrets. A reader can give the token of one client to another. Use the list of the README.
28. sofia. `docs/sandbox/how-to-run-parallel-agents.md:57`, `docs/security-model.md:192`: "two machines of 4G", but the default is 2G. (R2)
29. sofia. `docs/verification.md:187` and `:191`: the same row twice. (R2)
30. wei. `docs/sandbox/reference.md:208`: give one CUE line for each kind of volume, say that `size` is for `disk` only, and which kind to use for a cache. (R2)
31. wei. `docs/sandbox/how-to-recover-after-a-crash.md:44`: "`start` does not attach the new volume". `docs/cli/how-to-change-an-environment.md` says that `start` creates a new sandbox for a new volume or mount. Correct the crash guide.
32. wei. `docs/cli/troubleshooting.md:129-133`: add `msb df` and `msb image prune` with their warning, and say if a `disk` volume gives space back, or "not known".
33. wei. `docs/cli/how-to-change-an-environment.md:35`: write the macOS path in place of `<state directory>`.
34. Assistant (lukas). `docs/sandbox/network.md:56` and `docs/sandbox/network-reference.md:148`: say that the managed image has no `psql`, and give a connection string to test TLS, after a check in the `libpq` documentation.
35. Assistant (sofia). The examples write `work: kind: "dir"` with no braces. A reader who adds `, size: "10G"` on this line gets 3 errors in a small file (reproduced). Use `{kind: "dir"}` in each example and in `docs/configuration.md:128` and `:205`.

Nine of these items were in the backlog of round 2, and each one is an edit of a few words. Do them with the Fix now items of the same page, so that they do not come back in round 4.

Not counted, from the assistant grade: the answers often omit the steps after `start` (sign-in, clone, MCP connection). `docs/agent-guide.md:269-274` has these steps, near its end, so the text is correct. One cheap test is to move this list near the start of the guide and to compare the next assistant scores.

## Product

1. **Important. `#mise` is accepted with no message where nothing reads it.** (daniel)
   - Reproduced: in `examples/custom-dockerfile`, `sandbox: #mise: git: {...}` gives the same `check` result and the same `plan` as with no line. The identity is lost. Rounds 1 and 2 had this item.
   - Fix: a `check` error or warning, "nothing reads `#mise`". Probable place: `internal/config/schema.cue`, `internal/diagnostic/`.
2. **Minor. A harness entry with no `cmds` gives the opposite message.** (priya)
   - Reproduced: `cmds   # field not allowed`, although `cmds` is missing, plus a second error on `image.from`. `cmds` has a default in the library.
   - Fix: apply the default, or name the missing field. Probable place: `internal/config/boiste/mise/image.cue:55`.
3. **Minor. An IP address in `sendTo` gives an unclear error.** (kenji)
   - Reproduced: `"192.168.1.20": "192.168.1.20"   # field not allowed`. Rounds 1 and 2 had this item.
   - Fix: "sendTo takes a domain name, not an IP address or a port". Probable place: the error messages of the schema, `internal/config/`.
4. **Minor. `check` shows a warning under "1 error" with no mark.** (ines)
   - Reproduced: with an unset variable and a missing key file, the line `the variable AUDIT_UNSET_X is not set` comes first under `✗ Secrets        1 error`. ines fixed the wrong thing first.
   - Fix: put `!` before the warning, or write "1 error, 1 warning". Probable place: `internal/diagnostic/`.

Items 3, 4 and 5 of the product list of round 2 (`size` on a `dir` volume, the cost of an IP rule in the strict mode advice, one cause with two errors) were not raised as findings. They were not repeated here, so they are probably still open.

## Questions for the maintainer

1. **When is 0.1.0 released, compared to these pages?** (ana: blocker; daniel, kenji and wei meet the same wall)
   - Today, `README.md:96` and `docs/getting-started.md:28` ask for a version that the install does not give. The set syntax of each documented file needs it.
   - a. Release 0.1.0 before the pages are published. Doc: delete each "not released yet". Product: none, only the release.
   - b. Publish the pages now, with a clear note at the start of "Install" and the build from the source. Doc: Fix now 2. A beginner such as ana still stops there.
   - c. Give a tutorial file that works with the current release. Doc: a second file to maintain until 0.1.0.
   - Recommendation: a. Until the release, apply Fix now 2.

## Limits that the readers met

| Limit | Personas | Stated in | Learned (minute) | Result |
|---|---|---|---|---|
| No mount of a project folder | ana, daniel, lukas | `README.md:34` | 1, in time | Closed |
| 8 GB of memory is not known to work | ana | `README.md:60` | 2, in time | Closed. Replay gap |
| An allowed host accepts data for any account | ana, daniel, ines, sofia | `README.md:32` and `:164` | 1 to 33, in time | Closed |
| Do not open the folder of a volume | ana | `README.md:175` | 4, in time | Closed |
| No corporate HTTP proxy | daniel | `README.md:62` | 3, in time | Closed. Place: Backlog 6 |
| One person, no team setup | daniel | `README.md:201` | 4, in time | Closed |
| VS Code is not known | daniel | `README.md:198` | 4, in time | Closed. Replay gap |
| No record of the connections | ines, sofia | `docs/security-model.md:185` | 26 and 24, in time | Closed. Accuracy: Backlog 10 |
| No test tries an escape | ines | `docs/security-model.md:45` | 5, in time | Closed |
| The sign-in token of the agent CLI is readable | ines, sofia | `README.md:167` | 5 and 3, in time | Closed |
| No authentication on the MCP URL | ines | `docs/security-model.md:138` | 20, in time | Closed |
| One builder for all the environments | ines | `docs/sandbox/reference.md:15`, not as a limit | 85, late | Closed (decision of 2026-12-24, fixed in a branch) |
| Linux is not known | kenji, lukas | `README.md:50` | 3 and 1, in time | Closed. Replay gap |
| No `secrets` for a forge on the local network | kenji | `docs/sandbox/how-to-work-on-a-project.md:3` | 30, in time | Closed. HTTP case: Backlog 13 |
| A private address rule is not known | kenji | `README.md:156` | 8, in time | Closed. Wording: Fix now 1. Replay gap |
| No rule for branches | kenji, lukas, sofia | `examples/python-client/README.md:49` | 6 to 34, in time | Closed. Advice for the forge: Fix now 9 |
| A database rule by name needs strict mode off | lukas | `docs/technical-choices.md`, "What a container does better" | 14, in time | Closed |
| A database password cannot be a placeholder | lukas | `docs/sandbox/network.md:56` | 19, in time | Closed |
| No hosted server and no OAuth in `toolset.mcp` | priya | `examples/mcp-servers/README.md:86-87` | 10, in time | Closed |
| No chezmoi repository in `dotfiles` | priya | `examples/daily-driver/README.md:5` | 6, in time | Closed. Other way: Fix now 7 |
| Agent CLIs are not pinned | priya | `docs/sandbox/reference.md:51` | 26, late: the example suggests the opposite | Fix now 15 |
| One volume for each harness | priya | `examples/daily-driver/README.md` | 6, in time | Closed |
| A declared host that echoes a header gives the key | sofia | `examples/python-client/README.md:50` | 6, in time | Closed. The file contradicts it: Backlog 25 |
| Two clients against a hostile agent: not known | sofia | `docs/security-model.md:192` | 24, in time | Closed |
| No snapshot, no undo | wei | `docs/cli/how-to-change-an-environment.md:35` | 4, in time | Closed |
| No partial approval | wei | `docs/cli/commands.md` | 29, in time | Closed |
| The plan hides the content of a managed image | wei | `docs/cli/commands.md:196` | Not seen on his path, late | Fix now 14 |
| SSH to GitHub turns strict mode off | wei | `docs/cli/troubleshooting.md` | 23, in time | Closed |
| No purge command | wei | `docs/cli/host-integration.md` | In time | Closed |
| Other msb versions are not known | wei | `README.md`, Compatibility | 37, in time | Closed |

Opinions: all 8 personas find the scope right or reasonable for one person. Their wishes are the missing connection log in "What stays open" of the README (ines), the no-forge path as the normal way for a home forge (kenji), strict mode for each rule (lukas) and pinned agent CLIs (priya).

## Not found in the current docs, or closed

- No finding was removed as "not found". Each `doc` and `product` finding was found at its place in `<WS>/repo/`.
- **ines 1 (important): the review status of the Host parsers is softened.** Closed by the decision of 2026-12-23: "Not a finding to raise again while the status is stated", and `docs/verification.md:177-179` states it. For information: the row "The Daemon" of `docs/security-model.md:191` says "Not all of its code is reviewed" and links to the README, not to these three lines. A change of this link would be enough for a reader like ines.
- **ines 3 (important): the shared builder is not in the threat model.** Closed by the decision of 2026-12-24: fixed in a branch, no doc change on `main` now. If the branch is not merged before these pages are published, open this finding again.
- **priya 13 (maintainer-decision): a version of a harness through `npm: ["@anthropic-ai/claude-code@2.0.0"]`.** Closed by the decision of 2026-12-23: a version field is planned. For information: `check` accepts this value with `cmds: []` (reproduced), and no build was run.
- The limits marked "Closed" in the table above.
