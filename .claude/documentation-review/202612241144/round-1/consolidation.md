# Consolidation of run 202612241144, round 1

## Summary

All 8 personas wrote a file that passes `check`, but none finished the full scenario in its time budget, and no doc score is above 7 (mean 6.4; assistant mean 6.9). There is no blocker, and 28 important `doc` findings remain. The main cause is one fact with two different statements: old list syntax that `check` refuses, "verified" against "not known", port 22 of the forge helpers, and the levels of the network rules. The second cause is a run-time need that is absent from the example that the reader copies: the hosts of `uv sync`, `libatomic`, and the MCP declaration. `replays/` is empty, so no stage B step was compared with a real run. No stop condition is true.

## Scores

| Persona | Doc score | Goal | Ease | Clarity | Time | Product confidence | Assistant | Last round doc score |
|---|---|---|---|---|---|---|---|---|
| ana | 7 | 6 | 8 | 7 | 6 | 5 | 8 | new persona |
| daniel | 7 | 6 | 7 | 7 | 7 | 4 | 7 | new persona |
| ines | 6 | 6 | 6 | 6 | 5 | 4 | 6 | 7 (history only) |
| kenji | 6 | 6 | 6 | 6 | 5 | 4 | 7 | new persona |
| lukas | 6 | 6 | 6 | 6 | 6 | 5 | 7 | new persona |
| priya | 6 | 7 | 6 | 5 | 6 | 4 | 5 | new persona |
| sofia | 6 | 6 | 7 | 6 | 6 | 5 | 7 | new persona |
| wei | 7 | 6 | 8 | 7 | 7 | 6 | 8 | new persona |

**No comparison with the last round.** This round uses skill 3.0.0. The last round (run 202612231728, round 4) uses skill 1.0.0, with another panel and another rubric. Its scores and counts are history only. This round is the new baseline.

Time against the budget, in minutes (estimates of the personas): ana 49/30, daniel 22/20, ines 80/50, kenji 61/45, lukas 55/40, priya 46.6/40, sofia 47.5/35, wei 44/40.

Reliability of the assistant test (from the grade):

- The assistant of lukas read `personas/lukas.md` and `agents/persona.md`. Its score is less reliable.
- The assistant of wei read the real state directory of the maintainer's Mac. A separate `HOME` for each assistant prevents this.

## Counts of findings (after merge)

| Type | Blocker | Important | Minor | Last round (blocker + important) |
|---|---|---|---|---|
| doc | 0 | 28 | 34 | 16 (history only) |
| product | 0 | 3 | 3 | 2 (history only) |
| maintainer-decision | 0 | 0 | 1 | 1 (history only) |
| replay-gap | 0 | 8 | 0 | 12 (history only) |

How the counts were made:

- One fact is one finding, also when it is in several places.
- The assistant grade counts as one reader.
- The 34 minor `doc` findings are 4 in Fix now and 30 in Backlog.
- Closed and removed findings are not counted.

Stop rule:

1. False. No doc score is 9 or more, and only ana and wei have an assistant score of 8.
2. False. 28 important `doc` findings remain.
3. False. This is the first round of the run.

## Context check

None. All 8 personas answered "no" to both questions.

- ines listed `<WS>/work/*/` and saw the file names of other personas, and did not open the files.
- Several personas printed more text than the persona reads. They marked the facts from it as hidden, "audit" or "extra reading".

## Fix now

"Reproduced" means that the consolidator ran `check` or `plan` with `<WS>/bin/lb`. No MicroVM ran.

`README.md` has 1,496 words for a limit of 1,500. Items 1, 2, 6, 19, 20 and 22 change it, so cut other text in the same edit.

### Goal 1

1. **Important. The README does not compare la boiste with a dev container.** (daniel)
   - Where: `README.md:209`; `docs/technical-choices.md:118-123`.
   - Problem: the README says only "Other tools also isolate an agent." In the table, the network filter and the secrets of "A dev container, Docker Sandboxes" are "Not checked".
   - Fix: in "Why la boiste", add one sentence on what la boiste adds to a dev container and one on what a dev container does better, with the link. In the table, give the plain dev container its own column with checked answers.
   - Conflict: README length against detail. The README gets two sentences, and the table stays in `technical-choices.md`.
2. **Minor. A comma breaks a security warning.** (ana, daniel, ines, kenji, lukas, sofia)
   - Where: `README.md:175`: "run code on the Host, Do not open it with `git`, an editor or Finder."
   - Fix: "...run code on the Host. Do not open the folder of a volume with `git`, an editor or Finder."

### Goal 2, important

3. **`check` refuses the example for an API of your own.** (ines, kenji, lukas, priya, sofia, assistant)
   - Where: `docs/sandbox/secrets.md:113` and `:116`: `allowOutbound: ["api.example.com:443"]`, `sendTo: ["api.example.com"]`.
   - Fix: write `allowOutbound: "api.example.com:443": true` and `sendTo: {"api.example.com": true}`.
4. **`uv sync` is a normal step, but the library page says that it needs more hosts.** (kenji, lukas, sofia, assistant)
   - Where: `examples/python-client/README.md:24`: "clone the repository and run `uv sync`". Also `docs/agent-guide.md:54` and preset 3 (`:218`), and `docs/sandbox/how-to-allow-a-domain.md:32`.
   - Against: `docs/boiste-library.md:476`: `uv` with no `--python` needs `github.com`, `mise-versions.jdx.dev`, `release-assets.githubusercontent.com` and `tuf-repo-cdn.sigstore.dev`; "it did not work in the test without them".
   - Fix: the library page keeps the fact. Add `env: UV_PYTHON_DOWNLOADS: "never"` to the example and to preset 3, with "not known" until the replay `ssh-uv-sync`. In the other two places, add one line and the link.
5. **The need for `libatomic` is not where the reader copies Node.js.** (ana, priya, assistant)
   - Where: `docs/getting-started.md:206`; `docs/sandbox/reference.md:50`; `docs/agent-guide.md:113`; `examples/daily-driver/Boistefile.cue:45`; `examples/full-reference/Boistefile.cue:96`.
   - Against: `docs/boiste-library.md:477`: "It did not work in the test without it." `check` says nothing.
   - Fix: add `packages: {libatomic: true}` to the row of the agent guide and to the two examples, or state why the Node.js of a harness makes it unnecessary. Add it to the Node.js row of the reference. In step 2 of the tutorial, before the build, say that the default is Node.js 24 and give the line for Node.js 22. Question 1 can remove this need.
6. **The README does not say which version the reader gets.** (ana, daniel)
   - Where: `README.md:44` ("v0.0.x") and `README.md:189` ("Upgrade to 0.1.0 (breaking change)").
   - Problem: the install takes the latest release. The newest tag in the local repository is `v0.0.5`; the consolidator did not check the releases on GitHub. If 0.1.0 is not released, a new reader installs a CLI older than the syntax of the tutorial.
   - Fix: add a 0.1.x row to the table, or mark 0.1.0 as "not released yet". Write the minimum version in step 1 of the tutorial.
7. **No page says clearly which variables a `la-boiste ssh` session has.** (daniel, lukas, priya)
   - Where: `docs/sandbox/reference.md:157`: "Whether a session of `la-boiste ssh` has the variables is not known".
   - Against: `docs/sandbox/secrets.md:136` ("The secret works from the session"), `docs/sandbox/network-reference.md:70`, and `docs/verification.md:154`, where `$GH_TOKEN` in the sandbox was the placeholder.
   - Problem: `examples/custom-dockerfile/README.md:28` says "run `pnpm install`" and `docs/sandbox/network.md:56` puts the database password in `env`, both with no caution.
   - Fix: `reference.md#environment-variables` owns the answer, in a short table: `secrets`, `env` and the CA variables, for `la-boiste ssh` and for `su - agent`. Link it from the four other places. In the custom-dockerfile example, add the workaround `export NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem`.
8. **Two pages deny the Basic auth substitution that `git push` uses.** (kenji, lukas, assistant)
   - Where: `docs/boiste-library.md:451` and `docs/sandbox/how-to-use-a-private-registry.md:131`: "msb does not replace a placeholder inside a base64 header".
   - Against: `docs/sandbox/secrets.md:139`, `docs/security-model.md:82` and `docs/verification.md:154` (verified with `git`).
   - Fix: keep `secrets.md`. On the two registry pages, give the real reason why a token of pip, uv or Go is an error, or "not known". The error text in `internal/config/boiste/mise/lang/use.cue:107` has the same false reason.
9. **The dev container example covers a Wolfi base only.** (daniel, assistant)
   - Where: `examples/custom-dockerfile/README.md:9`; `examples/custom-dockerfile/image/Dockerfile:8`; `docs/sandbox/tutorial-custom-image.md:43` and `:52`.
   - Problem: `RUN adduser -D -s /bin/zsh agent` is not the Debian syntax, and `node:22-bookworm` already has a user with uid 1000 (from the knowledge of the persona and the grader, not from a build). No page under `docs/`, except `docs/verification.md`, links the example.
   - Fix: add a part "From a Debian or `node` image" with the rename of the user, in a separate stage so that the dev container does not change, and the `apt` host of the build. Mark it "not known" until the replay. Link the example from the tutorial and the agent guide.
10. **The field table of the agent guide disagrees with the schema.** (priya, assistant)
    - Where: `docs/agent-guide.md:55` and `:93` (`sendTo` as a list), and `:97` ("do not write them for a managed image", for `files` and `provision`).
    - Against: `check` refuses a list. `docs/sandbox/reference.md:88` and the full reference allow the fields. Reproduced: `files` next to `#mise.git` passes `check`.
    - Fix: write `sendTo: {"host": true}` in both rows. Limit `:97` to the entries that the library writes, for example `/etc/gitconfig`.
11. **The agent guide does not say to declare the MCP aggregator in the agent CLI.** (assistant: priya, ines)
    - Where: the steps after `start` in `docs/agent-guide.md:263-269`. The command is only in `examples/mcp-servers/README.md:53`.
    - Problem: two assistants gave an MCP server that the agent never sees.
    - Fix: add one step, "with an MCP server: declare the URL of the aggregator", with a link to "Connect the agent".
12. **The tutorial skips the commit and the password warning for a project that is already in Git.** (ana)
    - Where: `docs/getting-started.md:163`: "If it is one already, go to step 8."
    - Problem: `git push` sends commits only, so uncommitted work stays out with no message.
    - Fix: "If it is one already, run `git status`, commit your changes, check that no commit holds a password, then go to step 8."
13. **The variant for a local Gitea server has no code.** (kenji)
    - Where: `examples/python-client/README.md:30`: "so the token is an `env` variable that the agent can read".
    - Fix: add the `env: GITEA_TOKEN: from: file: "./gitea-token"` line and the `git config` command for `credential.http://192.168.1.20:3000.helper`. Say that plain HTTP sends the token in clear text on the local network. Status: "not known".
14. **The full reference states two limits that the CLI does not have.** (priya)
    - Where: `examples/full-reference/Boistefile.cue:118` and `:148`; `examples/full-reference/README.md:16` and `:17`.
    - Problem: "a sandbox with `git` refuses its own `files`" and "a `lang` product accepts text values only in `env`". Reproduced as false: `git`, a file and `env: FOO: from: env:` together pass `check` with `lang.node`, `node.pnpm`, `python`, `python.uv`, `go` and `java.maven`, and with the pnpm and Python registry products together.
    - Fix: remove the two claims, use the options in the file, and update the goldens.
15. **The action for a Daemon that does not stop has no effect in the described case.** (wei)
    - Where: `docs/cli/troubleshooting.md:259` and after: "run `kill <pid>`, then run `la-boiste stop` again".
    - Problem: the consolidator read the code. `la-boiste stop` sends SIGUSR1. The Daemon takes it and runs the stop sequence in `exit` (`internal/runtime/daemon/daemon.go:250`). After that, it does not read its signal channel again, and `signal.Notify` catches SIGTERM. So a later `kill <pid>` does nothing. Nobody ran it.
    - Decision: the decision of 2026-12-24 chose this action. This is new evidence against it: see Question 2.
    - Fix, after the answer: add `kill -9 <pid>` when the process is still there, then `la-boiste stop`, with "from the code, not known" and the risk.
16. **No page tells how to go back after a change.** (wei)
    - Where: `docs/cli/how-to-change-an-environment.md:35`; `docs/cli/commands.md:570`.
    - Problem: the pages give the copy of a volume out. They do not give the restore, the return to the old file, or the state of a volume that the old file does not declare.
    - Fix: add a section "Go back to the previous configuration" to the change guide: copy the file first, put it back, run `start`, restore the volume with `tar`, and the link to `undeclared` in Volume lifetime.
17. **The token procedure does not announce the keychain prompt.** (wei)
    - Where: `docs/sandbox/how-to-work-on-a-project.md:101-109`. The page does not contain the word "keychain".
    - Fix: at the `start` step, add "macOS can ask for your keychain password: click **Always Allow**", with the link to Keychain item of msb.

### Goal 2, minor, 2 readers or more

18. **Old names stay in three pages.** (ines, priya, sofia, assistant)
    - Where: `docs/sandbox/how-to-describe-the-access-of-an-environment.md:61` (`boiste.claude`, `boiste.codex`, and `sendTo` as a list); `docs/sandbox/reference.md:53` (`boiste.mise.tools`); `examples/full-reference/Boistefile.cue:74` ("see node-private-registry", which does not exist).
    - Fix: use `agentic.claude`, `agentic.codex` and the set form; `#mise.buildOutbound`; and a link to How to use a private registry.
19. **The README names no example by its scenario.** (daniel, sofia)
    - Where: `README.md:217`: "and the [examples](examples/README.md)".
    - Fix: name two: "reuse the Dockerfile of your dev container" (`custom-dockerfile`) and "work for a client" (`python-client`).
20. **A VS Code user does not see the VS Code page.** (ana, daniel)
    - Where: `docs/getting-started.md:268` and `README.md:198`. Both say only "ADE".
    - Fix: write "Orca or VS Code (VS Code: not known)" in the tutorial, and "an ADE other than Orca, for example VS Code Remote-SSH" in Status, with the link.

### Goal 3, important

21. **The same run is "verified" on one page and "not known" on another.** (ana, ines, kenji, priya)
    - Flows with no forge: `docs/getting-started.md:3`, `docs/cli/commands.md:549` and `docs/verification.md:169` say verified; `docs/verification.md:131` says "Not known: no command was recorded".
    - Sign-in of Claude Code: `docs/verification.md:3` and `:196`, and `docs/security-model.md:170` say verified; `docs/verification.md:201` says "Not known", then "Seen".
    - IP and CIDR rules: `docs/security-model.md:176` says verified; `docs/verification.md:119` says "Not known".
    - Fix: add one status to `verification.md`, "Seen, no command recorded", and use it in the rows, the summaries and the linked pages.
22. **"such a rule is not known" reads as "no such rule exists".** (kenji, daniel)
    - Where: `README.md:156`; also "Designed for, not known" in `README.md:49`.
    - Fix: "You can write a rule for a private address, but how it behaves is not known." For Linux: "Not known: no MicroVM ran on Linux".
    - Conflict: kenji asks to replace "not known" with "not tested". The vocabulary of the docs is fixed ("not known" = not tested). Resolution: keep the words, and make the sentence say what is not known.
23. **"IP rules work" is next to private addresses, which were not tested.** (kenji)
    - Where: `docs/sandbox/how-to-allow-a-domain.md:66`; `docs/sandbox/network.md:46-50`; `examples/python-client/README.md:30` ("The other machines stay closed.").
    - Against: `docs/security-model.md:176`: "The behavior of wildcard and private address rules is not known."
    - Fix: add "private addresses: not known" to each place, and do not state the python-client sentence as a fact.
24. **The project guide promises "a forge of your own", then refuses a local one.** (kenji)
    - Where: `docs/sandbox/how-to-work-on-a-project.md:7`, against `:158` ("a forge on your local network, is not possible").
    - Fix: in the "In short" block, say that a forge on the local network cannot use `secrets`, with a link to the Gitea variant (item 13).
25. **The limit on branches is in one example only, and its remedy is not sufficient.** (sofia, assistant)
    - Where: `examples/python-client/README.md:34`: "To let the agent push only `agent/*`, protect `main` on the forge". `docs/sandbox/how-to-work-on-a-project.md:129` says only "Ask the agent to work on a branch".
    - Decision (before 2026-12-21): "State it as a limit". Known limits of `docs/security-model.md` does not have it.
    - Fix: add a row to Known limits (the owner): "La boiste cannot limit a push to some branches. Add a rule on the forge that refuses the token on each branch except `agent/*`." Link it from the example and from "What to keep in mind".
26. **Known limits says that the forge helpers open port 22.** (priya, sofia)
    - Where: `docs/security-model.md:165`: "The helpers of all forges, also `scm.github.outbounds`, have a port 22 rule" and "For GitHub, write the HTTPS hosts by hand."
    - Against: `internal/config/boiste/mise/scm/github.cue`, `docs/sandbox/how-to-work-on-a-project.md:97` and `plan`: port 443 only, unless `#ssh: true`.
    - Fix: say that only `#ssh: true` adds port 22 and turns strict mode off. Remove the advice. Correct the same idea in `docs/sandbox/network-reference.md:145`.
27. **The table of host classes omits the hosts of the languages.** (sofia)
    - Where: `docs/security-model.md:219`: "This table classifies each host of the helpers". PyPI, Go, crates.io, Maven, Gradle and Yarn are absent.
    - Fix: add the run-time hosts of the `lang` products with a class and its evidence, `pypi.org` and `files.pythonhosted.org` first.
28. **Three pages give a false rule about the network levels.** (ines)
    - Where: `docs/sandbox/network.md:31`, `docs/configuration.md:38`, `docs/sandbox/how-to-allow-a-domain.md:42`: "No level can remove a rule of another level."
    - Against: `docs/sandbox/network-reference.md:38`: "`false` in `sandbox` closes a rule that the root opens". ines tested it: the reference is right.
    - Fix: remove the sentence in the three pages, and link Rules.
29. **The guide for untrusted code starts from a file that opens npm.** (ines)
    - Where: `docs/sandbox/how-to-work-on-an-untrusted-repository.md:13`. The tutorial file opens `registry.npmjs.org:443`, a class A host.
    - Fix: add "and remove the rule `registry.npmjs.org:443`" to step 2.
30. **The same guide moves the install of the dependencies to the build, with no warning.** (ines)
    - Where: `docs/sandbox/how-to-work-on-an-untrusted-repository.md:15`.
    - Problem: the install scripts then run in the build, and the build list of a managed image holds class A hosts.
    - Fix: say in step 4 that the install scripts run in the build with the hosts of `build_allow_outbound`, and link the classes. The part about the shared builder is closed (see the last section).
31. **No page says that `toolset.mcp` runs local servers only.** (priya)
    - Where: `examples/mcp-servers/README.md:86` and `docs/sandbox/secrets.md:206` speak of OAuth only.
    - Decision (before 2026-12-21): the OAuth sign-in of an MCP server is out of scope.
    - Fix: say in the example that `toolset.mcp` needs an `image`, so a hosted server has no place in it. State the status of a hosted server that the user declares in the agent CLI, with its domain in `allowOutbound`: "not known".

### Goal 4, important

32. **The architecture page omits the builder and most of the channels.** (kenji, lukas)
    - Where: `docs/architecture.md:5` ("only over one vsock channel to the Daemon") and `:9` (Overview).
    - Against: `docs/security-model.md:43` names virtiofs, vsock, the network path, the SSH stream and the control path.
    - Fix: add one table: component (with the builder), where it runs, lifetime, channel. Add two sentences on how the image is built, and a link to the places on the disk.
    - Conflict: kenji finds the page long, and lukas asks for more. Resolution: move the details of the MCP aggregator to the Daemon reference (Backlog 11), and use the space for the table.

## Backlog

Minor `doc` findings that one reader saw.

1. ana. `docs/getting-started.md:131`: "Not known: on a Mac with 8 GB of memory, close the other applications". Write "We do not know if a Mac with 8 GB works", in "Before we start". Also raised in round 4 of the last run.
2. ana. `README.md:34`: say directly that you cannot mount a folder, as with a Docker Compose volume.
3. ana. `docs/getting-started.md:227`: say to leave Claude Code (`/exit`) or to stop the server first.
4. ines. `docs/sandbox/how-to-work-on-an-untrusted-repository.md`, "Before you start": say that no record of the connections exists (show the limit earlier).
5. ines. `docs/sandbox/network.md:41` and `:44`, `docs/sandbox/network-reference.md:72`: add "tested once with a prototype, not with `la-boiste`", and "with strict mode on" to the DNS sentence.
6. ines. The same guide: add links for a secret and for an MCP server.
7. ines. `docs/security-model.md:61`: state the ingress default of msb. The code sets `DefaultIngress` to allow (`internal/runtime/msb/config.go:232`), and no page says it.
8. ines. `docs/security-model.md:70`: "keeps each credential out of the sandbox". Name the sign-in token as the exception.
9. ines. `docs/sandbox/how-to-sign-commits.md:80`: "The cause is not known." `docs/verification.md:124` says "Cause known", with the fix.
10. sofia. `examples/python-client/README.md:9`: "The narrowest network", but `api.github.com:443` is open with no use. Close it with `false`, or remove the word.
11. kenji. `docs/architecture.md:51`: move the details of the MCP aggregator to the Daemon reference. Do it with Fix now 32.
12. lukas. `docs/assets/diagrams/who-talks-to-whom.mmd`: rename the node `sshd` to "msb SSH server".
13. lukas. `docs/architecture.md:60`: add "through a port published on `127.0.0.1` of the Host", with the link.
14. lukas. `docs/architecture.md:23`: "only for the declared domains". Write "declared rules", and name the registry proxy as the exception.
15. lukas. `docs/architecture.md:23`: say that TLS on port 443 ends in msb, then link. Also raised in round 4 of the last run.
16. lukas. `docs/sandbox/network-reference.md:115`, `docs/sandbox/reference.md:157` and `:159`: put the conclusion first, move the method to `verification.md`, and give the Python tools a heading.
17. lukas. `docs/sandbox/secrets.md:195`: "A shaped placeholder can pass such a check", but `:140` says that la boiste cannot set one. Remove the sentence.
18. priya. `docs/sandbox/how-to-run-parallel-agents.md:3`: add a section "Without an ADE" with `git worktree add`.
19. priya. `examples/daily-driver/README.md:5`: give the next step to a reader with a chezmoi or stow repository.
20. priya. `docs/sandbox/reference.md:73` ("except `auggie`") and `:92` (`ssh-keyscan`): the product `agentic.auggie` exists, and `docs/cli/commands.md:695` gives an HTTPS source for most forges. Correct the rows, and add `auggie` to the import table of `docs/boiste-library.md`.
21. sofia. `examples/python-client/Boistefile.cue:13`: "change the name, the volumes and the hosts". Use the list of the README: `name`, the files of the secrets, the host of the API.
22. sofia. `docs/sandbox/secrets.md:200`: link the Codex sign-in from the python-client README, with "not known".
23. wei. `docs/boiste-library.md:394`: give one cache volume for a language, with its mount path and its kind.
24. wei. `docs/cli/how-to-change-an-environment.md:53`: say that one `y` accepts all the changes, and give `diff Boistefile.cue.bak Boistefile.cue`.
25. wei. `README.md:183` and the CLI update section: say how to install a previous version of the CLI, or "not known".
26. wei. `docs/sandbox/how-to-recover-after-a-crash.md:34` and `:44`: `volume prune` keeps a volume that the last `start` declares, and `start` does attach a new volume (table of the change guide). Use `stop`, `volume rm <env>_<volume>`, `start`.
27. wei. `docs/cli/troubleshooting.md:125`: say if a `disk` volume gives space back, or "not known".
28. assistant (lukas). `docs/sandbox/network-reference.md:145`: the PostgreSQL result is in a paragraph about Git. Add a row to the table of test results, and name it in the table of protocols.
29. assistant (sofia). `docs/agent-guide.md:96`: `strict` "never". Write "leave unset; `true` for an untrusted repository or the narrowest network". Also raised in round 4 of the last run.
30. assistant (ines). `docs/sandbox/secrets.md:166`: "block and log" does not say where the log line goes. Say it, or "not known".

## Product

1. **Important. `#mise` is ignored with no message when the image is an own Dockerfile.** (daniel)
   - Reproduced: a Dockerfile sandbox with `#mise: git:` gives `8 passed, 1 skipped`, and `plan` shows no identity.
   - Fix: a `check` warning when `#mise` is set without `mise.#Sandbox`. Add one sentence to `docs/sandbox/how-to-work-on-a-project.md:79`.
   - Probable place: `internal/config/schema.cue`, `internal/diagnostic/`.
2. **Important. `check` does not say that a secret cannot work on a host without HTTPS on port 443.** (kenji)
   - Reproduced: with `sendTo: "gitea.lan"` and only `gitea.lan:3000` open, `check` ends with "can start." The warning says only "no rule opens HTTPS (port 443, tcp) to it".
   - Fix: add the effect: the request with the placeholder is refused (`docs/sandbox/secrets.md:145`).
   - Probable place: `internal/diagnostic/semantic.go`.
3. **Important. `plan` shows a closed build as open.** (assistant: ines)
   - Reproduced: `build: allowOutbound: {}` gives `build_allow_outbound = the whole public Internet (no list)`. `internal/image/builder.go:89` closes the network for an empty set.
   - Fix: test `b.AllowOutbound == nil` for the open case, and show the empty set as closed.
   - Probable place: `internal/plan/plan.go:409`.
4. **Minor. `plan` shows nothing when the build network is open.** (daniel)
   - Reproduced: with no `build` block, there is no `build_allow_outbound` line, and `check` gives no warning. This is the opposite error of Product 3. Fix the two together. The last run raised it as important.
   - Probable place: `internal/plan/plan.go:408` (`case b == nil`).
5. **Minor. An IP address in `sendTo` gives an unclear error.** (kenji)
   - Reproduced: `"192.168.1.20": "192.168.1.20"   # field not allowed`.
   - Fix: "sendTo needs a domain, not an IP address". Probable place: the error messages of the schema, `internal/config/`.
6. **Minor. The error for a folder mount does not say that folders are refused.** (ana, probe)
   - Reproduced: `kind: "dir"` with a `path` gives `conflicting values "disk" and "dir"`.
   - Fix: print the rule and the Git alternative. Probable place: the error messages of the schema, `internal/config/`.

## Questions for the maintainer

1. **Must the Node.js products add `libatomic` to the image?** (priya 5, minor; it decides Fix now 5)
   - a. Yes, in `lang.node.#use` and its variants. Product: one change in `internal/config/boiste/mise/lang/node.cue`. Doc: the need stays only for `#mise.tools: node`.
   - b. No. Doc only: Fix now 5 as written.
   - c. No, but `check` warns when `node` is in the tools with no `libatomic`. Doc: Fix now 5, and the text of the warning in `commands.md#check`.
   - Recommendation: a.
2. **What is the supported action when `kill <pid>` has no effect on the Daemon?** (wei 1, a `doc` finding: Fix now 15; it extends your decision of 2026-12-24)
   - a. Doc: `kill -9 <pid>`, then `la-boiste stop`, marked "from the code, not known", until the replay.
   - b. Product: a second signal ends the Daemon at once. Doc: `kill <pid>` stays the action.
   - c. Keep the current text. Doc: say that `kill <pid>` can have no effect during a stop, and point to the bug report.
   - Recommendation: a now, b later.

## Limits that the readers met

| Limit | Personas | Stated in | Learned (minute) | Result |
|---|---|---|---|---|
| No mount of a folder of the Host | ana, daniel, lukas | `README.md:34` | 1, in time | Closed. Wording: Backlog 2 |
| An allowed host accepts data for any account; a rule cannot select an account | ana, ines, sofia | `README.md:32`, `docs/security-model.md:224` | 1 to 28, in time | Closed |
| 8 GB of memory is not known to work | ana | `README.md:59` | 3, in time | Closed. Replay gap |
| No corporate HTTP proxy | daniel | `README.md:61-62` | 2, in time | Closed |
| One person, no team setup | daniel | `README.md:201-202` | 3, in time | Closed |
| VS Code is not known | daniel | `docs/sandbox/how-to-connect-an-ade.md:56` | 22, late | Fix now 20 |
| No record of the network requests | ines, lukas, sofia | `docs/security-model.md:184`, `docs/sandbox/network-reference.md:49` | 10 to 26, in time | Closed. Earlier in the guide: Backlog 4 |
| The sign-in token of the agent CLI is readable | ines, sofia | `README.md:167` | 4 and 5, in time | Closed |
| No test tries an escape | ines | `README.md:153` | 4, in time | Closed |
| No authentication on the MCP URL | ines | `docs/security-model.md:138` | 21, in time | Closed |
| Linux is not known | kenji | `README.md:49` | 2, in time | Closed |
| No secret for a forge on the local network | kenji | `docs/sandbox/how-to-work-on-a-project.md:158` | 32, late | Fix now 24 |
| A private address rule is not known | kenji | `docs/security-model.md:176` | 7 (unclear), 34 (clear), late | Fix now 22 and 23 |
| A database password cannot be a placeholder | lukas | `docs/sandbox/network.md:56` | 19, in time | Closed |
| A domain rule on 5432 needs strict mode off | lukas | `docs/technical-choices.md:127` | 14, in time | Closed |
| The Git credential helper does not survive a rebuild | lukas | `docs/sandbox/how-to-work-on-a-project.md:117` | 33, in time | Closed |
| No chezmoi repository in `dotfiles` | priya | `examples/daily-driver/README.md:5` | 6, in time | Closed. Next step: Backlog 19 |
| No OAuth sign-in of an MCP server | priya | `examples/mcp-servers/README.md:86` | 12, in time | Closed |
| No hosted MCP server in `toolset.mcp` | priya | Not stated | 16, from the schema | Fix now 31 |
| Agent CLIs are not pinned | priya | `docs/sandbox/reference.md:51` | 25, in time | Closed |
| No rule for branches | sofia | `examples/python-client/README.md:34` | 20, in time, but the remedy is wrong | Fix now 25 |
| A host that sends the header back reveals the key | sofia | `README.md:169-170` | 4, in time | Closed |
| Two environments against a hostile agent: not known | sofia | `docs/security-model.md:191` | 11, in time | Closed. Replay gap |
| Class of PyPI | sofia | Not stated | 41, late | Fix now 27 |
| No snapshot | wei | `docs/cli/how-to-change-an-environment.md:35` | 4, in time | Closed. The way back: Fix now 16 |
| No partial approval in a terminal | wei | `docs/cli/commands.md:395` | 30, late | Backlog 24 |
| Return to an older CLI | wei | Not stated | 44, late | Backlog 25 |
| Space of a `disk` volume | wei | Not stated | 38, late | Backlog 27 |
| Other msb 0.8.x are not known | wei | `README.md`, Compatibility | 1, in time | Closed |

Opinions: all 8 personas find the scope reasonable for one person or a personal project. Three ask for one more sentence or example: no connection record in the README (ines), a full example for a home forge (kenji), and hosted MCP servers (priya).

## Not found in the current docs, or closed

- wei 9 (`doc`, minor): "The `plan` reference does not list one text of the `hash` line." Removed: the page says the opposite. `docs/cli/commands.md:197` gives `# to build: its inputs changed since the last build`, in the same item.
- priya 14 (`maintainer-decision`, minor): a `check` warning for two harnesses on one volume. Closed by the decision of 2026-12-23.
- ines 5, the part about the shared builder and the removal of `lb-builder`: closed by the decision of 2026-12-24 ("decided, fixed in a branch"). The part about the hosts of the build is Fix now 30.
- All the other `doc` and `product` findings were found at their place in `<WS>/repo/`.
