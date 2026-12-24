# Consolidation of run 202612231728, round 3

## Summary

All 23 Fix now items of round 2 are in the clean copy, and none of the 18 important `doc` findings of round 2 came back. Each persona went over its time budget again, but by less than in round 2: ines 117/60 min (was 138), yann 64/50 (97), karim 51.5/45 (66), lea 58.7/40 (64), thomas 34.8/30 (46). The count of blocker and important `doc` findings went from 18 up to 22. Most of the 22 are new: the personas had no project context this round, and they read pages that no earlier round opened. Four are follow-ups of round-2 fixes. Three themes remain:

- **Pages that disagree.** In 10 of the 22, a statement disagrees with another page, an example or the code. Examples: `stop` with a dead Daemon, the Git identity rule, "the agent cannot read the value", the two Grafana configurations, and the dotfiles tutorial.
- **Statements stronger than their evidence.** The filter rows say "Verified" for experiment 09, but experiment 09 ran the prototype `lbhost`, not `la-boiste`. Known limits says "the full list". The text says that `git fetch` writes only the branch, but it also writes tags (reproduced). It also says "A partial validation works".
- **No path for some tasks.** A repository that you do not trust, a Boistefile from another person, a Daemon that stays stuck, and two clients.

`replays/` is still empty, so no stage B step was compared with a real run. No stop condition is true: the count went up this round, so condition 3 is true after round 4 only if the count does not go down again.

## Scores

| Persona | Doc score | Goal | Ease | Clarity | Time | Product confidence | Assistant | Last round doc score |
|---|---|---|---|---|---|---|---|---|
| thomas | 8 | 9 | 8 | 8 | 7 | 6 | 8 | 8 |
| ines | 6.5 | 6 | 6 | 7 | 5 | 5 | 9 | 6 |
| lea | 7 | 6 | 7 | 7 | 6 | 6 | 8 | 6 |
| karim | 7.5 | 8 | 7 | 8 | 6 | 5 | 9 | 7 |
| yann | 7 | 8 | 7 | 6 | 6 | 5 | 9 | 7 |
| nadia | 7 | 6 | 7 | 7 | 6 | 6 | 7 | 7 |

Each doc score changed by 1 point or less (ines +0.5, lea +1, karim +0.5). This is noise. The mean went from 6.8 to 7.2.

The mean of the assistant scores went from 8.0 to 8.3. Five of 6 assistants reach 8:

- nadia went from 6 to 7. The round-2 cause (`tools` needs `boiste.mise.tools`) is fixed. The new cause is in the docs: the only backend example, `"pipx:jupyterlab"`, does not give its prerequisite (Fix now 9).
- lea went from 7 to 8, and yann from 8 to 9.
- thomas went from 9 to 8. Most causes are in the model. One part is in the docs: the Requirements give no tested memory size (Backlog 41).

Product confidence went from 6, 4, 6, 6, 5, 6 to 6, 5, 6, 5, 5, 6. The limits are the same as in round 2: no replay, no escape test, no full SQL login, no closed build with Python, and no real agent with a placeholder.

The time to the first concrete result: thomas 15.5 min, nadia 22, karim 39, yann 40, lea 40.7, ines 96.

## Counts of findings (after merge)

| Type | Blocker | Important | Minor | Last round (blocker + important) |
|---|---|---|---|---|
| doc | 0 | 22 | 42 | 18 (0 blocker, 18 important; doc total 64) |
| product | 0 | 1 | 3 | 0 |
| maintainer-decision | 0 | 0 | 1 | 2 |
| replay-gap | 0 | 10 | 0 | 8 |

How the counts were made:

- A merged finding is one fact in one place. One fix can cover several places.
- The assistant grade counts as one reader, apart from the persona.
- A `maintainer-decision` finding that a decision answers, but that the docs do not state, counts as `doc` (ines finding 12, lea finding 9).
- Closed findings are not counted (see the last section).
- The 42 minor `doc` findings are the 1 minor item of Fix now and the 41 items of Backlog. The doc total is 64, as in round 2.

Progress measure: 18 → 22 blocker and important `doc` findings.

- The 23 Fix now items of round 2 are in the clean copy. Each was checked at its place:
  - the keychain prompt in the start steps, and its cause in two cases
  - the violation action, the push rule and the build cache
  - the update order and the copy section
  - the `tools` row and the links to the agent guide
  - the section list of `security-model.md`, the database sentence and the README boundary clause
  - the second example result, the reading order of step 10, and the Node row
  - the shell startup row, the shaped placeholder and the remote forwarding row
  - the 8 GB advice, the step after a CLI update and the credential helper
- Decisions of 2026-12-24 that are in the docs: "The Host is trusted" (`security-model.md:27`), and experiment 13 in `how-to-install.md#update-msb`, where the copy step is gone.
- Why the count went up:
  - The protocol changed. The personas ran with no project instructions, no memory and no coordinator notes. They opened pages that no earlier round read:
    - `tutorial-import-dotfiles.md`
    - `examples/full-reference/`
    - the `stop` section and the partial validation of `commands.md`
    - the evidence behind the "Verified" rows
  - Four findings are follow-ups of round-2 fixes. Each fix brought a new fact, and the fact needs one more sentence:
    - the `pipx:` example (Fix now 9)
    - the IP rule advice in `network.md:56` (Fix now 20)
    - the "Add a tool" section with no `dotfiles` case (Fix now 8)
    - the keychain step with no reason (Fix now 16)
  - One round-2 backlog item came back as important: the status of preset 3 (round-2 Backlog 18, now Fix now 10).
- Backlog items come back. Ten minor items of round 2 were seen again: B1, B3, B12, B17, B23, B25, B27, B30, B32 and B34. Four of them were already in round 1. Each costs one sentence. Do them with the Fix now items, or they will come back in round 4.

Stop rule:

1. False. No doc score is 9 or more. The assistant score of nadia (7) is below 8.
2. False. 22 important `doc` findings remain.
3. False. `rounds.md` gives 21 → 18 → 22 for this run. The count did not decrease this round, but it decreased in round 2. That is 1 round with no decrease, not 2. If round 4 does not decrease, condition 3 is true.

## Context check

All 6 personas answered "no" to both questions. The advice of round 2 was applied: no project instructions, no auto-memory and no coordinator notes reached the personas or the assistants.

Notes:

- The global user instructions were still loaded (yann: "`CLAUDE.md`, `RTK.md`, `NONO.md` were loaded automatically"; thomas: "they mention Orca and another sandbox tool, nono"). They hold no fact about la boiste.
- ines and yann listed `<WS>` and saw the file names in `<WS>/out/logs/`. They did not open the files. For round 4, put the logs outside the folder that the personas can list.
- lea: the harness saved one tool result outside `<WS>`. She did not open it, and she read the page again in `<WS>`.
- The karim assistant wrote: "the user's email is in my context but no name". The global user context gives an identity to the assistants. It is not a fact of la boiste, and no finding depends on it.
- thomas, lea, karim, yann and nadia: their tool calls printed more text than the persona reads. They marked the findings that come from text outside the reading path (for example thomas 9, nadia 10).

Consequence: the findability and time data of this round are not primed. The lower times are real, and they come with an empty context.

## Fix now

Items 1 to 22 are important. Item 23 is minor, and 2 personas saw it. Example changes update the goldens (`go test ./internal/render -run TestGolden -update`).

### Pages that disagree

1. **Important. `commands.md` says that the CLI starts a dead Daemon to stop, and two pages and the code say the opposite.**
   - Persona: nadia. She checked the code.
   - Where: `docs/cli/commands.md:457`: "If the Daemon is dead, the CLI starts it first, then the Daemon runs the sequence."
   - Against:
     - `docs/cli/troubleshooting.md:255`: "If the Daemon is dead, `stop` runs the same sequence itself."
     - `docs/daemon/reference.md:185`: "the CLI runs the stop sequence itself, in its own process".
     - `internal/environment/lifecycle.go:261-270`: with no Daemon, the CLI calls `sandbox.Stop`.
   - Fix: write "If the Daemon is dead, the CLI runs the stop sequence itself", and link `daemon/reference.md#stop-sequence`, the owner.
2. **Important. `configuration.md` says that a change of the Git identity needs `rebuild`, and the change table says that `start` applies it.**
   - Persona: yann.
   - Where: `docs/configuration.md:27`: "The CLI writes them in the image at build, so a change needs `rebuild`."
   - Against: `docs/cli/how-to-change-an-environment.md:74`. The table lists "Git identity and signing key" in the row that `start` rebuilds. The notes under the table say that only "A new value of the source of `git.sign`, for example a new key in the file of the Host, needs `la-boiste rebuild`".
   - Fix: write "`start` applies a change in the file. A new key in the same file of the Host needs `rebuild`. See [Which command applies the change](cli/how-to-change-an-environment.md#which-command-applies-the-change)." The table is the owner.
3. **Important. Three places say that the agent cannot read a secret, with no exception.**
   - Persona: lea. This is the sentence that she quotes to her client.
   - Where:
     - `docs/sandbox/how-to-describe-the-access-of-an-environment.md:32`: "The agent cannot read the value, but it can use the key at each host in `send_to`."
     - `examples/secrets/README.md:44`: the same sentence.
     - `examples/secrets/Boistefile.cue:46`: "the agent never sees the value".
   - Against: `docs/sandbox/secrets.md:128`: "If the declared host sends a request header back in its answer, the MicroVM reads the real value." `verification.md` gives the reflection as verified.
   - Fix: in the three places, write "The agent cannot read the value, unless a host in `sendTo` sends the header back (see [Limits](secrets.md#limits))." `secrets.md#limits` stays the owner.
   - Do Backlog 12 with it (`security-model.md:73`, "When the environment stops, the access stops").
4. **Important. The first paragraph of `secrets.md` promises more than the scan of the same page.**
   - Persona: ines.
   - Where: `docs/sandbox/secrets.md:5`: "No real value is in the frozen copy, the Daemon log, the state of msb, the `/proc` of the MicroVM or its files."
   - Against:
     - `:182` of the same page: "The real value in the binaries, the libraries, the cache and the SSH files of msb | Unknown".
     - The page does not name the keychain item of msb (`troubleshooting.md:70`).
   - Fix: write "The product tests found no real value in [the places of the scan]. They did not search the cache, the binaries and the SSH files of msb, or the keychain item of msb (see [Unknown](#unknown))." The verification row (`verification.md:137`) stays the owner of the result.
5. **Important. The two Grafana servers of the examples have different commands and different secret names.**
   - Persona: yann.
   - Where: `examples/full-reference/Boistefile.cue:201`: `command: "/app/mcp-grafana -t streamable-http"`, and `:204`: `secrets: GRAFANA_TOKEN`.
   - Against: `examples/mcp-servers/Boistefile.cue:81`: `-address 0.0.0.0:8000`, with the comment "The server must listen on all interfaces". `:84` names the secret `GRAFANA_SERVICE_ACCOUNT_TOKEN` (same image and tag).
   - Problem: the command of `full-reference` gives a server that the Daemon cannot reach.
   - Fix: copy the command and the secret name of `mcp-servers` into `full-reference`. Update the golden of `full-reference`.
6. **Important. The dotfiles tutorial describes a `plan` output that does not exist.**
   - Persona: yann. He ran `plan` on a file from this tutorial.
   - Where: `docs/sandbox/tutorial-import-dotfiles.md:77`: "It also shows the steps of the image build. Notice the step that fetches your repository."
   - Problem: `plan` shows `dotfiles = "https://github.com/<you>/my-dotfiles@main"` in the `image` block, and no build step.
   - Fix: describe the real line, and remove the two sentences about the steps. Produce the output with `go build -o /tmp/x ./cmd/la-boiste` in a temporary folder.
7. **Important. The dotfiles tutorial adds `[tools]` with the build list of the first tutorial, which has no `boiste.mise.tools`.**
   - Persona: yann. He did not run the build.
   - Where:
     - `docs/sandbox/tutorial-import-dotfiles.md:10`: "The build can reach GitHub with no change."
     - `:25-27`: `jq` and `ripgrep` in `[tools]`.
     - The starting file, `docs/getting-started.md:69`: `list.Concat([boiste.mise.base, boiste.mise.npm])`.
   - Against: `docs/boiste-library.md:374`. `mise.tools` is for "The tools that mise installs: `tools`, or a mise configuration in the `dotfiles`".
   - Problem: `check` passes, and step 3 is expected to fail at the build.
   - Fix: in step 2, add `boiste.mise.tools` to `image.build.allowOutbound` in the CUE block, and change `:10`. The library stays the owner of the hosts.
   - Replay: `start-dotfiles-mise-tools-closed-build`.
8. **Important. "Add a tool to the image" has no case for `dotfiles`, which is the daily setup.**
   - Persona: yann.
   - Where: `docs/cli/how-to-change-an-environment.md:45`: "In `Boistefile.cue`, add the tool to `tools`." With `dotfiles` set, this is a schema error.
   - Fix: add one step: "With `dotfiles`, add the tool to `[tools]` of the mise configuration of the repository. Then set `ref` to the new tag and run `start`, or run `rebuild` for a branch."
   - Decision of 2026-12-23 (keep the rule `dotfiles` without `tools`): the rule does not change, and only the path is missing.
9. **Important. The only backend example of `tools` gives no prerequisite.**
   - Sources: assistant (nadia), nadia.
   - Where: `docs/sandbox/reference.md:47`: "for example `"pipx:jupyterlab"`".
   - Problem:
     - The nadia assistant wrote `{python: "3.13", "pipx:jupyterlab": "latest"}`.
     - The mise documentation says that this backend needs `uv` or `pipx`: "pipx is required to install <tool> but was not found". The base packages have neither tool. So the build is expected to fail. This comes from the mise documentation, and nobody ran the build.
     - nadia asks if `uv` is needed, and how to start the tool.
   - Fix: after the example, add "A `pipx:` tool also needs `uv` (or `pipx`) and `python` in `tools`, for example `{python: "3.13.1", uv: "0.5.11", "pipx:jupyterlab": "4.3.4"}` (not verified)."
   - Conflict: nadia asks for a notebook preset. The reference row gets the prerequisite. The port forward stays in `commands.md#ssh`, its owner. No preset is needed.
   - Replay: `start-python-jupyterlab-closed-build`.
10. **Important. Preset 3 gives its `check` result and not its two unverified parts.**
    - Persona: karim. This is round-2 Backlog 18, raised again.
    - Where: `docs/agent-guide.md:196`: "Result: `Result: 7 passed, 1 warning, 1 skipped. python-db can start.`"
    - Against:
      - `docs/boiste-library.md:374`: "a closed build with `python` is not verified".
      - `docs/sandbox/network-reference.md:142`: "A full SQL login is not tested."
    - Fix: add one line under the result: "Not verified: a closed build with `python`, and a full SQL login." Link the two owners.
    - Replays: `start-python-uv-closed-build`, `ssh-postgres-domain-rule`.

### Statements stronger than their evidence

11. **Important. The filter rows say "Verified" for runs of a prototype, not of `la-boiste`.**
    - Persona: ines.
    - Where: `docs/verification.md:104` ("The usual ways around the domain filter fail") and `:105` ("The sandbox does not reach the gateway [...]"). Both say "Verified: [experiment 09]", with experiment 01 or 05.
    - Problem:
      - `docs/experimentations/09-end-to-end/README.md:190` says that `lbhost` "stands in for the future `la-boiste` command", and experiment 01 uses msb directly.
      - `verification.md` never says it, and "How la boiste is tested" (`:16-34`) does not say it either.
      - Ines found no product test for these bypasses in `internal/e2e`, `internal/runtime/sandbox` or `internal/toolset/mcp`.
    - Fix:
      - In the two rows, write "Verified with msb 0.8.5 and the prototype of experiment 09 (`lbhost`), not repeated with `la-boiste`".
      - In "How la boiste is tested", add one sentence: an experiment runs a prototype or msb, not the CLI, unless its row says so.
    - Replay: `canary-strict-on`. After it, the rows can say "Verified on `la-boiste`".
12. **Important. Known limits says "the full list", and three limits of other pages are not in it.**
    - Persona: ines.
    - Where: `docs/security-model.md:145`: "This is the full list of the known limits."
    - Not in it:
      - The `ca.key` of msb, readable by each process of the Host user (`network-reference.md:44`).
      - The keychain item, whose content is not verified (`troubleshooting.md:70`).
      - The trust store that msb uses upstream (`network.md:69`).
    - Decision of 2026-12-24 (the Host is trusted, out of scope), and the assumption "msb is trusted" (`security-model.md:28`): the three items follow from these assumptions. So they get no new rows.
    - Fix:
      - In the sentence of `:145`, add: "The risks that follow from the assumptions (the Host and msb are trusted) are in [Out of scope and assumptions](#out-of-scope-and-assumptions)."
      - In the two assumption bullets (`:27-28`), link the three items as examples. Each fact stays on its page.
13. **Important. `git fetch` also writes the tags of the sandbox into your repository.**
    - Persona: ines. The consolidator reproduced it with git 2.54:
      - `git fetch <repo> agent-work:agent-work` printed `[new tag] evil-v1 -> evil-v1`.
      - With `--no-tags`, no tag was written.
    - Where:
      - `docs/cli/commands.md:557`: "`git fetch` writes only the objects and the branch in your repository".
      - The commands at `commands.md:554` and `docs/getting-started.md:237`.
    - Problem: this advice is for "code that you do not trust", and the agent chooses the tag names.
    - Fix: add `--no-tags` to the two `git fetch` commands, and write "`git fetch --no-tags` writes only the objects and the branch".
    - Replay: `git-fetch-no-forge` (over the `ssh_config`, with a tag in the sandbox).
14. **Important. "A partial validation works" makes the reader think that `start` can apply only a part.**
    - Persona: nadia.
    - Where: `docs/cli/commands.md:393`: "A partial validation works. If the user passes only some IDs, the command prints the IDs that remain [...] and exits with code 3 again."
    - The code (`internal/approval/validation.go:97-131`):
      - `start` runs nothing until each change and build ID is given.
      - The approval of the commands is kept when all the command IDs are given.
    - Fix: write "`start` applies nothing until each ID is given. It prints the IDs that remain and exits with code 3. The approved commands are kept. To refuse a change, edit the file."
15. **Important. `security-model.md` says that the move of the aggregator "is not decided". The decision of 2026-12-23 says "not now".**
    - Persona: ines. She asks for a decision (`maintainer-decision`).
    - Where: `docs/security-model.md:127`: "A move of the aggregator to a separate process is not decided."
    - Decision of 2026-12-23 (review status of the Daemon code that faces the sandbox): "No fuzz test and no move of the aggregator now." `verification.md:165-167` states the review status and "no fuzz test", but this sentence does not state the decision.
    - Fix: state the decision of 2026-12-23 in `security-model.md:127`: "No move of the aggregator to a separate process and no fuzz test are planned now."

### No path for a task

16. **Important. The tutorial asks for the keychain password and does not say who asks, or why.**
    - Persona: thomas.
    - Where: `docs/getting-started.md:129`: "If macOS asks for the keychain password for `dev.microsandbox.managed-secret`, click **Always Allow**". The linked entry says "What the item holds is not verified".
    - Problem: thomas came to protect his passwords, and he gives the password of his Mac to a tool that he does not know.
    - Fix: add one sentence: "The request comes from `la-boiste` on the Mac, not from the sandbox: msb, which la boiste uses, keeps an item in your login keychain. What it holds is not verified." The troubleshooting entry stays the owner.
    - Input needed (open since round 2, Fix now 1): what the item holds. With the answer, "not verified" goes.
    - Replay: `start-keychain-prompt`.
17. **Important. The entry for a Daemon that does not answer gives no next step when `stop` fails.**
    - Persona: nadia.
    - Where: `docs/cli/troubleshooting.md:211`: "It is stuck, or it is a Daemon of an older version [...]. Action: run `la-boiste logs`, then `la-boiste stop` and `la-boiste start`."
    - Problem:
      - The code (`internal/environment/lifecycle.go:28`, `:295`) waits 3 minutes. Then `stop` fails with `the daemon does not stop (see <state directory>/daemon.log)`. No page names this message.
      - `docs/daemon/how-to-operate.md` says "do not kill the Daemon to stop an environment".
    - Fix: add an entry with the exact message, the 3-minute wait, what to look for in the log, and the supported action. Link [What to attach to a bug report](#what-to-attach-to-a-bug-report) (round-2 Backlog 37).
    - Input needed: the supported action after this message. For example: kill the PID that `status` gives, then `la-boiste stop` again, which then runs the sequence in the CLI.
    - Replay: `status-no-answer`.
18. **Important. No page says how to apply a Boistefile from another person.**
    - Persona: nadia.
    - Where:
      - `README.md:199`: "You can share a `Boistefile.cue`, but each person approves their own copy."
      - `docs/cli/how-to-change-an-environment.md` has no section for it. A search for "share" or "colleague" finds nothing.
      - The same `name` in a second folder makes `start` refuse (`troubleshooting.md:191`).
    - Fix: add a short section "Apply a Boistefile from another person" to the change guide:
      1. Keep a copy of your file.
      2. Put the new file in its place.
      3. Keep your `name`.
      4. Run `check` and `plan`, read the diff, then run `start`.
      `README.md:199` links the section.
    - Positioning (standing decision): one person, own Host, and each person approves their own copy. This section is a path for that person, not a team feature.
    - Replay: `plan-colleague-adds-domain`.
19. **Important. No path for a repository that you do not trust.**
    - Persona: ines. It cost her about 30 minutes of the 96 before her first result.
    - Where:
      - `README.md:177`: "for a repository that you do not trust, use one environment for it only".
      - `docs/sandbox/how-to-work-on-a-project.md:10` (a note).
    - Problem: the parts are on 6 pages:
      - a closed file
      - the flow with no forge
      - the boundary checks
      - the clean-up (`remove`, `volume rm`)
      No page covers the dependencies of a test suite with no registry at run time (round-2 Backlog 13), or the first clone on the Host.
    - Fix: add a how-to "How to work on a repository that you do not trust", with steps and links only:
      - a closed Boistefile (no forge, `strict: true`, then [describe the access](sandbox/how-to-describe-the-access-of-an-environment.md))
      - the code in with no forge
      - the dependencies installed in the image build (not verified)
      - `git fetch --no-tags` (Fix now 13)
      - the clean-up
      Link it from `README.md:177` and from the docs index.
    - Conflict: ines asks for a full guide. The facts stay in their owner pages, and the how-to holds no fact of its own, as `how-to-describe-the-access-of-an-environment.md` does. The README link takes the place of words at `:177` (README: 1,474 of 1,500 words).
    - Decision of 2026-12-24 (the Host is trusted): the how-to does not advise a separate macOS account.
20. **Important. The advice "use an IP rule to keep strict mode on" does not say that the name then does not resolve.**
    - Persona: karim. This is a deduction from the docs, not a test.
    - Where:
      - `docs/sandbox/network.md:56`: "For a remote database, use a domain rule on its port (strict mode off, `check` warns) or an IP rule (strict mode on)."
      - The same advice is in `how-to-allow-a-domain.md:97`, in `security-model.md:152` and in the `check` warning.
    - Against: `docs/sandbox/network-reference.md:40`: "The DNS proxy of msb answers only the declared names." An IP rule declares no name.
    - Fix: in `network-reference.md#rules` (the owner of the rules), add: "An IP rule declares no name, so the DNS proxy does not answer for the name of the server: connect by address. For `libpq`, `hostaddr=<ip>` with `host=<name>` keeps the check of the certificate name. Not verified." The three pages link it.
    - Replay: `ssh-postgres-ip-rule`.
21. **Important. No page says what one Claude or ChatGPT account in two environments means.**
    - Persona: lea. A search for "same account" finds nothing.
    - Where:
      - `docs/sandbox/how-to-run-parallel-agents.md:31`: "To keep two projects apart, for example two clients, use one environment for each project".
      - `docs/security-model.md:175`, the row "Two environments at the same time".
    - Problem: the sign-in token is readable in each sandbox. Lea cannot tell her client if a token from one sandbox reaches the history of the other client.
    - Fix: in the row of `security-model.md:175` (the owner), add: "One agent account signed in in two environments: a token read in one sandbox acts as that account. What the account shows of the other environment is not known." `how-to-run-parallel-agents.md` links the row.
22. **Important. The answer for two clients is under "Limits" of a page that says "in one sandbox".**
    - Persona: lea.
    - Where:
      - `docs/sandbox/how-to-run-parallel-agents.md:3`: "how to run several agents at the same time in one sandbox".
      - `docs/README.md:44`: "run several agents in one sandbox".
      - The answer for two clients is in `## Limits` (`:31-33`).
    - Fix:
      - Give this content its own heading, "Keep two projects apart", with what changes in the second file (folder, `name`, secrets, token).
      - In `docs/README.md:44`, add "or keep two clients apart".
    - Conflict: lea asks for a new page. One heading in the existing page is enough.

### Minor, 2 personas

23. **Minor. The tutorial gives no number for the first build.**
    - Personas: thomas (finding 4, and finding 3 on the total time), karim (stage B: "It gives no figure for the first build on the page where I start it, only 'some minutes'"). This is round-2 Backlog 2.
    - Where:
      - `docs/getting-started.md:3`: "It takes about 30 minutes, plus some minutes for the first build."
      - `:129`: "it takes some minutes".
      - The measure is `docs/sandbox/reference.md:306`: "Image build, `claude` only | 67 s".
    - Fix:
      - At `:129`, write "On the test Mac, this build took about 1 minute (see [Measures](sandbox/reference.md#measures)). A slower network or Mac takes longer."
      - At `:3`, say if the 30 minutes include Install (thomas calculated about 35 with Install).
      - Measures stays the owner.
    - Replay: `start-first-tutorial`.

## Backlog

Minor `doc` findings that one reader saw. "R2 Bn" is the number in the backlog of round 2.

1. thomas. `docs/getting-started.md:36-38`: "Copy the whole block below and paste it" comes before "Before you paste, replace `Your Name`". Put the replacement first, or set the name and the email in two shell variables at the top of the block. (R2 B1.)
2. thomas. `docs/getting-started.md:163`: "If it is one already, go to step 8." This skips the advice on `.env`. Before step 8, ask for a commit of the current work and a check that `.env` is not in the repository.
3. thomas. `docs/getting-started.md:41`: `mkdir ~/first-sandbox && cd ~/first-sandbox` fails on a second paste, and the file goes to the current folder. Use `mkdir -p`.
4. thomas. `docs/getting-started.md:225-244`: no step says how to send later changes of the Mac into the sandbox. Add a "next time" note: the push of step 8 again, then `git pull` in the sandbox.
5. thomas. `README.md:30`: "the real value stays on the Host, unless the declared host sends the header back" is hard to read in In short. (R2 B3.)
   - Conflict: lea (Fix now 3) wants the exception wherever the guarantee is given.
   - Resolution: keep a short form with the exception as a link: "A token in `secrets` enters as a placeholder, with [limits](#what-stays-open)."
6. thomas. `docs/sandbox/how-to-sign-in-to-claude-code.md:74`: "The sign-in is in the volume, so a rebuild keeps it." The tutorial (`getting-started.md:157`) says "Expected, not verified". Add "Expected, not verified".
7. ines. `docs/sandbox/network.md:41`: "So DNS is not a channel to send data out." Write "In the tested cases (strict mode on), DNS did not carry data out", and link `verification.md:115`.
8. ines. `docs/cli/commands.md:537` and `:545`: the links go to `verification.md#cli` and `#daemon-storage-and-ade`, but the rows (`verification.md:120-121`) are in `#network`. Change both anchors.
9. ines. `README.md:155`: "no private address unless a rule opens it". Add "a domain that resolves to a private address is not tested" (`security-model.md`, `verification.md:202`).
10. ines. `README.md:178`: "**The Daemon**, on the Host, gets requests from the sandbox". Add "with your user rights".
11. ines. `examples/mcp-servers/Boistefile.cue:16`: the root rule `otel.example.com:4318` turns strict mode off for the sandbox and each server. Use port 443 in this example, or move the rule to one server. Keep the port 4318 case in the network guide. (R2 B12.)
12. lea. `docs/security-model.md:73`: "When the environment stops, the access stops." Add "except a value that a host sent back: revoke that key at its provider". Do it with Fix now 3.
13. lea. `docs/sandbox/secrets.md:128`: when the reflection check finds a line, it prints the real key in the terminal. Say to run it before any agent session, and to replace the key if a line shows.
14. lea. `docs/sandbox/secrets.md:86`: the only example of `secrets` is `GH_TOKEN`. Add an API key for one host: the rule, the secret, and `curl -H "Authorization: Bearer $API_KEY"`.
15. lea. `docs/sandbox/how-to-work-on-a-project.md:66`: `~/.config/la-boiste/github-token` is one file name for all the environments. Use `<name>-github-token`.
16. lea. `docs/sandbox/how-to-work-on-a-project.md:124`: "Ask the agent to work on a branch" is a request to the agent, and the token can push to each branch. The decision from before 2026-12-21 ("A push restricted to some branches is out of scope. State it as a limit") is in no page. State it in "What to keep in mind" (`:155`), and advise a protection of the main branch on the forge.
17. lea. `docs/sandbox/how-to-describe-the-access-of-an-environment.md:68`: the second example uses Codex in API key mode only. Add to the tokens row: "With a ChatGPT sign-in: the token of Codex, in the volume `codex`."
18. karim. `docs/agent-guide.md:3`, "For an AI agent": the only complete Python, uv and PostgreSQL file is there. Link preset 3 from "Protocols that are not HTTP" in `network.md`. A new example folder is not needed.
19. karim. `docs/cli/commands.md:168` gives only the result line with no warning. Add the form with a warning: `Result: 7 passed, 1 warning, 1 skipped. <name> can start.`
20. karim. `README.md:206-208`: "For other tools and the design". Name the comparison in the link: "compared with a container behind an egress proxy".
21. karim. `docs/sandbox/reference.md:130` names `uv pip install`, not `uv sync`. Add "`uv sync` uses the same settings (not run)". (R2 B17.)
22. yann. `docs/configuration.md:61`: "so that builds stay reproducible". `Boistefile.lock` holds host keys only. Write "so that each build trusts the same host keys. It does not pin the image."
23. yann. `examples/full-reference/README.md:3` and `Boistefile.cue:3`, `:8-9`: "Every option of the draft schema". `strict` is not in the file, there is no "SSH and Git" section, and "draft" is unclear. Add a commented `strict` line, correct the list of sections, and remove "draft".
24. yann. `examples/full-reference/Boistefile.cue:164`: "A secret value comes from "env" [...] or from "command"". The schema also accepts `file`. Add it.
25. yann. `internal/config/schema.cue:352`: `_sandboxSendToError` and `_mcpSendToError` do not exist (`:99`, `:107` use `_sendToError`). Use the real name. (R2 B23.)
26. yann. `docs/sandbox/how-to-connect-an-ade.md:65`: "a volume for the data of the Orca server and a volume for the worktrees", with one path only. Give one CUE block with the volume or volumes and their paths. (R2 B25, R1 B19.)
27. yann. `docs/verification.md:121`: "Not tested: VS Code Remote-SSH and a real ADE." Against `how-to-connect-an-ade.md:5`: "Orca is the only ADE that is verified". Write "Not tested with this command: an ADE".
28. yann. `docs/sandbox/reference.md:132`: `zsh -lic` with no note for another `shell`. `troubleshooting.md:280` says "Use the `shell` of the image in place of `zsh`". Write `<login shell> -lic`, and link `commands.md#ssh`. (R2 B30.)
29. yann. `docs/cli/how-to-install.md#update-msb` and `README.md#update` give no way back to an earlier CLI. Add one sentence: install an earlier tag, and what is known about the state directory and the volumes, or "not tested".
30. yann. `docs/cli/how-to-install.md:87`: `mise use -g github:axnic/la-boiste@latest`. Show `@<tag>`, and say that msb must still match Compatibility. (R2 B27, R1 B21.)
31. yann. `docs/sandbox/reference.md:170`: "Owned volume | Private to one sandbox." The schema cannot declare one. Say where an owned volume comes from.
32. nadia. `docs/sandbox/reference.md:162`: the volume kinds give no advice for ordinary data. Add "`dir` for files and datasets, `disk` for engine storage", or "the speed of the two is not measured". Do it with 37.
33. nadia. `docs/cli/troubleshooting.md:124`: the list of what takes space is under "A build fails with an error that does not name the disk". Rename the entry "The disk of the Host is full or almost full", and mark "can be made again" (images, builder) and "holds your data" (volumes). (R2 B34.)
34. nadia. `docs/cli/troubleshooting.md`, entry for `git push` and `Connection closed`: nothing for an existing clone with an SSH remote. Add `git remote set-url origin https://github.com/<owner>/<project>.git`. (R2 B32.)
35. nadia. `docs/cli/how-to-change-an-environment.md:99-107`: the update of the CLI does not say whether the environments must stop first, and has no keychain note. `how-to-install.md#update-msb` has both.
    - Fix: add a first step and the **Always Allow** link.
    - Conflict: one order. `how-to-install.md#update-msb` owns it, and this section links it.
36. nadia. `docs/cli/host-integration.md:50`: "the volumes (sparse files)". A `dir` volume is a folder (`reference.md:162`). Write "the volumes (folders, or sparse files for `disk`)".
37. assistant (nadia). `docs/sandbox/reference.md:163`: the usable space of a `disk` volume is not given. The assistant made 24G for a 20 GB dataset. Add the usable space for `agent` of a `disk` of size N (measured on msb 0.8.5), or "Not measured: keep a margin". Do it with 32.
38. assistant (lea). `docs/agent-guide.md:55` (Infer, "Node, npm") and `:83` (catalog example `{node: "22"}`) do not say that a harness brings Node.js 24 and npm (`boiste-library.md:399`). The assistant added `tools: node: "24"` and 3 build hosts. Add the fact to the "Node, npm" row.
39. assistant (lea, karim, yann). `docs/agent-guide.md:128` ("A rebuild loses it") and `:268` ("once (rebuild loses it)") do not follow the owner, `how-to-work-on-a-project.md:112` ("after each `start` that rebuilds or recreates the sandbox"). Replace both. This text misled 3 of 6 assistants: it is cheap to do now.
40. assistant (yann). `docs/sandbox/reference.md:233`, "What survives", has no row for the files of an MCP server. The fact is only in `docs/daemon/reference.md:105` ("The MicroVMs of the servers do not survive a restart of the Daemon. Their volumes do."). Add a row that links it, and a comment at `examples/mcp-servers/Boistefile.cue:90`.
41. assistant (thomas). `README.md:59` gives only what is not tested ("A Mac with 8 GB is not tested"). The assistant told a beginner "at least 8 GB". Add the memory of the tested Mac, and "No minimum is known".

README budget: Fix now 18 and 19 and Backlog 5, 9, 10, 20 and 41 touch the README, which has 1,474 of 1,500 words. Backlog 5 removes about 10 words. Take the other words from the Status list, which repeats `verification.md`.

## Product

1. **Important (ines; round-2 Product 1 with ines and yann). The `mcp` block of `plan` shows no `allow_outbound` line when the list is empty, also with an explicit `allowOutbound: []`.**
   - Problem: a build with no list is open, so the reader cannot tell which default applies. Ines confirmed the closed default in the code only (`internal/runtime/msb/config.go`, `DefaultEgress: PolicyActionDeny`). `network-reference.md:30` gives "Default | Deny".
   - Fix: always print `allow_outbound` for each MicroVM (`allow_outbound = []   # no network`). Also print `transport` and `sessions` (round 2). The attribute list of `commands.md#plan` changes with it.
   - Probable place: `internal/render/plan_text.go` (attribute order at `:313`).
2. **Minor (yann; round-2 Product 2 with karim and yann). In `plan --format mermaid`, the node `github.com` lists the bare `sendTo` hosts next to the `:443` rules.**
   - Fix: do not add a `sendTo` host to a node that has a rule for it.
   - Probable place: `internal/render/plan_diagram.go`.
3. **Minor (karim). With `strict: true` and a rule that cannot work, the result line of `check` says `can start.`, with no word on the dead rule.**
   - Fix: add "1 rule does not work" to the result line.
   - Probable place: `internal/render/check.go` (result line), `internal/diagnostic/semantic.go:139`.
4. **Minor (karim). The `check` warnings end with a path of the repository: `(docs/sandbox/network-reference.md#strict-mode)`.** An installed binary has no `docs/` folder.
   - Fix: print the URL of the page.
   - Probable place: `internal/diagnostic/semantic.go:139` and `:142`.

Still in the code, and not raised again this round (not counted):

- `plan` says `will be updated in-place` for a sandbox that `start` makes again (`internal/render/plan_text.go:323`).
- The strict-off warning (`internal/diagnostic/semantic.go:142`) does not say "on ports other than 80 and 443".

## Questions for the maintainer

1. **Must the Boistefile declare the Git credential helper and the MCP address in each agent CLI?** (yann, minor)
   - Where:
     - `docs/sandbox/how-to-work-on-a-project.md:112`: the helper must be set again "after each `start` that rebuilds or recreates the sandbox". The helper in the dotfiles is "Not verified".
     - `examples/mcp-servers/README.md`, "Connect the agent": `claude mcp add` and `[mcp_servers.boiste]` by hand, once for each CLI.
   - Problem: yann calls these "two parts of a daily driver that are not in the file". Three assistants gave a wrong lifetime for the helper (Backlog 39).
   - Options:
     - a. Product: the managed image writes the helper for each secret whose `sendTo` is a forge, in a system Git file (`/etc/gitconfig`). It also writes the aggregator in the configuration of each harness. Doc: remove the manual steps from step 4 of `how-to-work-on-a-project.md`, the agent guide and the `mcp-servers` README.
     - b. Doc only: verify a `credential` line in the Git configuration of the dotfiles, and document it as the durable way. The MCP step stays manual.
     - c. Keep both steps manual. Doc: Backlog 39 only.

Input needed for Fix now (not decisions):

- Fix now 16: what the keychain item `dev.microsandbox.managed-secret` holds. This is open since round 2.
- Fix now 17: the supported action after `the daemon does not stop`.

## Not found in the current docs, or closed

Not found:

- None. Each `doc` and `product` finding is in `<WS>/repo` at the place that it quotes.
- Found in part:
  - karim finding 9 (`README.md:204`): the README already links `technical-choices.md#other-projects` ("For other tools and the design"). Only the label of the link is open (Backlog 20).
  - ines finding 6 (product): its doc part, "state that an empty list reaches nothing", is already in `network-reference.md:30` ("Default | Deny"). Only the product part is open (Product 1).

Closed by a decision:

- yann finding 7 (`maintainer-decision`: pin the agent CLIs and the base image). It is closed by the decision of 2026-12-23 on the managed image: decided, planned. `reference.md#image` keeps "Not pinned", as the decision asks.
- ines, section 8.4, item 3: a separate macOS user and no Host tool in the volume folders. This is her own requirement, not a finding. It is closed by the decision of 2026-12-24 (the Host is trusted). `security-model.md:27` states it: "The defense in depth [...]". Fix now 19 gives no such advice.
- Questions 1 to 4 of round 2:
  - Q1, the shared builder: decision of 2026-12-24, fixed in a branch.
  - Q2 and Q3, a separate account and the Host programs: decision of 2026-12-24, stated in `security-model.md:27`.
  - Q4, the update of msb: decision of 2026-12-24, done. Experiment 13 is recorded, and `how-to-install.md#update-msb` states its result: "An update from msb 0.8.5 to 0.8.7, and the return to 0.8.5, kept the data". "Large volumes and other version pairs are not tested." The copy step is gone.

Changed into `doc` findings, because the docs do not state the decision:

- ines finding 12 (aggregator in a separate process): decision of 2026-12-23. Now Fix now 15.
- lea finding 9 (push to the main branch): decision from before 2026-12-21 (a push restricted to some branches is out of scope). Now Backlog 16.

Decisions that were checked and that leave the finding open:

- Keychain (2026-12-23): the entry and the tutorial step exist. Fix now 16 is about the reason, not about the action.
- Strict mode (2026-12-23): the docs state the rule. Fix now 20 is about the name with an IP rule.
- `dotfiles` without `tools` (2026-12-23): the rule stays. Fix now 7 and 8 are about the build list and the path.
- The Host is trusted (2026-12-24): it removes the new rows of Fix now 12, but not its wrong "full list".
- Positioning (standing): Fix now 18 is a path for one person who gets a file, not a team feature.
- Registry proxy, MCP storage, two harnesses on one volume, shared builder: no finding of this round asks for a change.

Assistant errors with a model cause were not counted as findings. Examples:

- the thomas assistant said that the file needs no change after an update
- the ines assistant placed the aggregator on `127.0.0.1` of the Host
- the karim assistant gave the steps in the reverse order
- the lea and karim assistants gave no helper command
