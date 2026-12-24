# Consolidation of run 202612231728, round 4

## Summary

The 23 Fix now items of round 3 are in the clean copy, none of the 22 important `doc` findings of round 3 came back unchanged, and the count of blocker and important `doc` findings went from 22 down to 16. Of the 16, six are follow-ups of round-3 fixes that need one more sentence (keychain item, untrusted-repository guide, file from another person, prototype caveat, name in the tutorial block), two are round-3 backlog items raised again as important (lock file, API key of your own), and eight are on pages or questions that no earlier round opened (loopback ports in the code, fish example, VS Code, Hugging Face, database password, `dotfiles` row). Ines needed much less time (84.8 min, was 117; first result at minute 49, was 96), and the mean assistant score went from 8.3 to 8.7. `replays/` is still empty, so no stage B step was compared with a real run, and product confidence stays at 5 or 6. No stop condition is true: the count decreased this round, so condition 3 cannot be true before round 6.

## Scores

| Persona | Doc score | Goal | Ease | Clarity | Time | Product confidence | Assistant | Last round doc score |
|---|---|---|---|---|---|---|---|---|
| thomas | 8 | 8 | 8 | 8 | 7 | 6 | 9 | 8 |
| ines | 7 | 6 | 7 | 7 | 6 | 5 | 9 | 6.5 |
| lea | 7 | 6 | 7 | 8 | 5 | 5 | 8 | 7 |
| karim | 8 | 9 | 7.5 | 8 | 7 | 5 | 9 | 7.5 |
| yann | 7 | 8 | 7 | 7 | 6 | 5 | 7 | 7 |
| nadia | 7 | 6 | 7 | 7 | 7 | 5 | 10 | 7 |

Each doc score changed by 0.5 point or less (ines +0.5, karim +0.5). This is noise. The mean went from 7.2 to 7.3.

The mean of the assistant scores went from 8.3 to 8.7. Five of 6 reach 8:

- nadia went from 7 to 10. The round-3 cause (the `pipx:` prerequisite) is fixed.
- yann went from 9 to 7. One cause is the model (no state volume for the agents). One cause is the documentation: no page says what `dotfiles` takes (Fix now 16).
- thomas went from 8 to 9, lea stays at 8, karim and ines stay at 9.

Product confidence went from 6, 5, 6, 5, 5, 6 to 6, 5, 5, 5, 5, 5. The limits are the same as in round 3: no replay, the filter tests of a prototype only, no real agent with a placeholder, no Codex sign-in, no full SQL login, no closed build with Python, and no test of two environments against a hostile agent.

Time against the budget (round 3 in brackets): thomas 34.4/30 (34.8), ines 84.8/60 (117), lea 61/40 (58.7), karim 51.6/45 (51.5), yann 68/50 (64), nadia 46.6/45 (48). Time to the first concrete result: thomas 15 min, nadia 24, yann 38, karim 39.7, lea 41, ines 49 (was 96).

## Counts of findings (after merge)

| Type | Blocker | Important | Minor | Last round (blocker + important) |
|---|---|---|---|---|
| doc | 0 | 16 | 44 | 22 (0 blocker, 22 important; doc total 64) |
| product | 0 | 2 | 2 | 1 |
| maintainer-decision | 0 | 1 | 0 | 0 |
| replay-gap | 0 | 12 | 2 | 10 |

How the counts were made:

- A merged finding is one fact in one place. One fix can cover several places.
- The assistant grade counts as one reader, apart from the persona.
- Closed findings are not counted (see the last section).
- The 44 minor `doc` findings are the 1 minor item of Fix now and the 43 items of Backlog. The doc total is 60 (64 in round 3).
- `maintainer-decision`: yann 3 is counted once, for its open part (an option to build with no cache). Its other part is closed by a decision.
- `replay-gap`: ines 7 and lea 12 (a real agent with a placeholder) are one finding.

Progress measure: 22 → 16 blocker and important `doc` findings.

- The 23 Fix now items of round 3 are in the clean copy. Each was checked at its place, for example:
  - the stop sequence with a dead Daemon, the Git identity rule and the two Grafana servers
  - the exception "unless a host in `sendTo` sends the header back", and the scan sentence of `secrets.md:5`
  - the dotfiles tutorial (the `plan` line and `boiste.mise.tools`), and the case of `dotfiles` in "Add a tool to the image"
  - the `pipx:` prerequisite, the "Not verified" line of preset 3, and the prototype caveat in `verification.md:104-105`
  - the sentence on the assumptions in Known limits, `--no-tags`, the partial validation and the aggregator decision
  - the keychain sentence of step 5, the `kill <pid>` step, "Apply a Boistefile from another person", the untrusted-repository how-to and the IP rule row
  - "Keep two projects apart", the shared account row, and "about 1 minute" for the first build
- The 10 recurring backlog items that were applied after round 3 did not come back, with one exception. The fix of round-3 Backlog 1 moved the instruction "replace `Your Name`" before the block, and thomas cannot edit a web page (Fix now 8).
- Six findings are follow-ups of round-3 fixes:
  - Fix now 1 (prototype caveat, from round-3 Fix now 11)
  - Fix now 3 and 4 (keychain item, from round-3 Fix now 4 and 16 and the decision of 2026-12-24)
  - Fix now 8 (the name in the block, from round-3 Backlog 1)
  - Fix now 9 (sign-in token, from round-3 Fix now 19)
  - Fix now 14 (keep your volumes, from round-3 Fix now 18)
- Two round-3 backlog items came back as important: Fix now 6 (round-3 Backlog 22) and Fix now 11 (round-3 Backlog 14). Nine other backlog items came back again (marked "R3 Bn" in Backlog). Each costs one sentence. Do them with the Fix now items, or they will come back in round 5.

Stop rule:

1. False. No doc score is 9 or more. The assistant score of yann (7) is below 8.
2. False. 16 important `doc` findings remain.
3. False. `rounds.md` gives 21 → 18 → 22 → 16 for this run. The count decreased this round. Condition 3 needs 2 rounds in a row with no decrease, so it can be true after round 6 at the earliest.

## Context check

None. All 6 personas answered "no" to both questions.

Notes:

- ines: "the tool harness injected `repo/AGENTS.md` when I opened a file of `docs/`. I did not use it for the findings." `AGENTS.md` is a file of the clean copy, not a project note.
- lea: "One long output of `docs/verification.md` was saved by the tool harness in its own `tool-results` folder, and I read it there. It is a copy of workspace content."
- thomas, ines, karim, yann and nadia listed the report folder, and opened no file in it. This round, the logs were written outside the workspace, as the round-3 advice asked.
- yann: `check` tested if Host files exist, for example `~/.ssh/lb_signing.pub`. This is the product behavior, not a read of a note.
- thomas, karim, yann and nadia printed more text than the persona reads. They counted only the persona's reading in the log, and marked facts from the other parts as hidden.

Consequence: the findability and time data of this round are not primed.

## Fix now

Items 1 to 16 are important. Item 17 is minor, and 2 personas saw it. Example changes update the goldens (`go test ./internal/render -run TestGolden -update`). README budget: Fix now 1 and Backlog 8, 29, 38 and 42 touch `README.md`, which has 1,466 of 1,500 words.

### Statements that disagree, or that are stronger than their evidence

1. **Important. The two central network claims have no caveat outside `verification.md`.**
   - Persona: ines.
   - Where:
     - `docs/security-model.md:53`: "The filter blocks the usual ways around a domain filter: a direct IP address, [...] and QUIC."
     - `docs/security-model.md:57-59`, "No route to the Host".
     - `README.md:155-156`: "root in the sandbox cannot change the filter. The sandbox has no route to the Host".
   - Against: `docs/verification.md:104-105`: "Verified with msb 0.8.5 and the prototype of experiment 09 (`lbhost`), not repeated with `la-boiste`".
   - Fix: after each claim, add "(tested once with a prototype, not with `la-boiste`: see [Verification status](verification.md#network))". `verification.md` stays the owner of the result. In the README, use the short link form (about 8 words).
   - Replay: `canary-strict-on`. After it, remove the three caveats.
2. **Important. "One loopback port exists" is false.**
   - Persona: ines. She checked the code.
   - Where: `docs/security-model.md:61`: "In the other direction, no port is open outside the Host. But one loopback port exists: msb binds the SSH port of each sandbox on `127.0.0.1` of the Host."
   - Against:
     - The same page, `:133` and `:186`: "The port of an HTTP MCP server is on `127.0.0.1` of the Host."
     - The builder publishes the `buildkitd` port with `Ports`, not `LoopbackPorts` (`internal/image/builder.go:236`). In the builder VM, `buildkitd` listens on `tcp://0.0.0.0:1234` with no TLS option (`:208`). No page names this port.
     - The comment of `WithPorts` in the msb Go SDK 0.8.5 (`core/options.go:966`, checked by the consolidator): "reachable on localhost ports on the host". So the builder port is probably on the loopback. Nobody checked it on a Host.
   - Fix:
     - At `:61`, write "Loopback ports exist" and list the three: the SSH port of each sandbox, the port of each HTTP MCP server, and the BuildKit port of the builder (no TLS).
     - Add a row "Builder port on the loopback" to the table of `:184-191` (the owner), with "from the msb SDK documentation, not tested" until the replay.
     - Decision of 2026-12-24: the builder changes in a branch. If that branch changes this port, write the result of the branch.
   - Replay: `host-listening-ports`.
3. **Important. The keychain item has two levels of certainty, and its lifetime is not given.**
   - Persona: lea.
   - Where:
     - `docs/sandbox/secrets.md:5`: "They did not search the keychain item of msb, which holds the real values". No status.
     - `docs/cli/troubleshooting.md:70`: "(given by the maintainer, not verified: msb 0.8.5 does not document it)".
     - `docs/getting-started.md:129`: "(given by the maintainer, not verified)".
     - No page says what happens to the item after `stop` and `remove`. `docs/security-model.md:73` ("When the environment stops, the access stops") is about the sandbox.
   - Decision of 2026-12-24: "The docs state it as given by the maintainer." `secrets.md:5` does not.
   - Fix:
     - `secrets.md` lists "the place where each secret lives", so it is the owner. Add one row to its Summary table: "Keychain item `dev.microsandbox.managed-secret` (login keychain of the Host) | the real values of `secrets` | given by the maintainer, not verified | after `stop` and `remove`: not known".
     - In `troubleshooting.md:70` and `getting-started.md:129`, keep the action, and link that row in place of the explanation.
   - Conflict: lea asks for the row in `secrets.md`, and troubleshooting has the facts today. Resolution: the reference holds the fact, and troubleshooting holds the symptom and the action.
   - Replay: `keychain-item-lifetime`. Input: Question 2.
4. **Important. The keychain cause does not cover a file with no `secrets`, and there is no next step.**
   - Personas: nadia (important), thomas (minor), assistant (nadia, minor).
   - Where:
     - `docs/cli/troubleshooting.md:70`: "The item holds the real values of the `secrets` of a sandbox".
     - `docs/getting-started.md:129`: the same cause, in a tutorial whose file has no `secrets` (`check` prints `Secrets none`).
     - `README.md` announces the prompt for the quickstart file, which also has no `secrets`.
   - Problem: thomas clicks **Always Allow** "because the page says so". The nadia assistant added a caveat that the cause "may not apply". There is no action if the prompt comes back after **Always Allow**.
   - Fix:
     - In the troubleshooting entry, say if the prompt also comes with no `secrets`, and why, or write "not known".
     - Add a last action: if the prompt comes back after **Always Allow**, attach `daemon.log` to a bug report ([What to attach](#what-to-attach-to-a-bug-report)).
     - In `getting-started.md:129`, keep one sentence for the tutorial case and the link.
   - Input needed: Question 2. Replay: `start-keychain-prompt`.
5. **Important. The fish example says that the mise tools need the shell. `commands.md` says the opposite.**
   - Persona: yann.
   - Where: `examples/fish-shell/README.md:29`: "To get the tools of `mise`, call the shell: `fish -ic 'jq --version'`."
   - Against: `docs/cli/commands.md:541`: "The `PATH` has the mise shims, because the image sets `ENV PATH` (verified 2026-12-23, msb 0.8.5)." `docs/sandbox/reference.md#environment-variables` says the same.
   - Fix: write "The mise tools work in `sh -c` (see [Environment variables](../../docs/sandbox/reference.md#environment-variables)). Only the aliases and `SSH_AUTH_SOCK` need the login shell: `fish -ic 'greet'`."
   - Replay: `ssh-sh-c-mise-path`.
6. **Important. `configuration.md` says that `Boistefile.lock` keeps builds reproducible.**
   - Persona: yann. Round-3 Backlog 22, raised again.
   - Where: `docs/configuration.md:61`: "The user commits this file, so that builds stay reproducible and a changed host key is noticed."
   - Against: `docs/configuration.md:71`: "The CLI does not pin the base image, the system packages and the `latest` version of an agent CLI." The lock holds host keys only.
   - Fix: write "so that each build trusts the same host keys and a changed host key is noticed. It does not pin the image." Link the rows of [Image](sandbox/reference.md#image) from `:71`.
   - Conflict: yann asks for a new table of what is pinned. The rows exist in `reference.md#image` (Base, `mise`, Node.js of a harness, Agent CLI versions, `tools`, Build cache), which is the owner. No new table.
7. **Important. The dotfiles pages do not say that a repository with a mise configuration was never built.**
   - Persona: yann.
   - Where: `docs/verification.md:70`: "Verified: manual closed build with `https://github.com/octocat/Hello-World` (no mise configuration in it)". `examples/daily-driver/README.md` and `docs/sandbox/tutorial-import-dotfiles.md` describe `[tools]` and aliases from the repository with no status.
   - Fix: add one sentence to the Dotfiles section of the example and to the tutorial: "Not verified: a build with a repository that has a mise configuration (see [Verification status](...))". Do it with Fix now 16.
   - Replay: `start-dotfiles-mise-tools-closed-build`.

### No path, or a fact that is missing where the reader needs it

8. **Important. The tutorial asks the reader to edit a block on the web page before the copy.**
   - Persona: thomas. This is the fix of round-3 Backlog 1, which made a new problem.
   - Where: `docs/getting-started.md:36`: "In the block below, first replace `Your Name` and `you@example.com` [...]. Then copy the whole block and paste it in the terminal".
   - Problem: a web page cannot be edited. A beginner pastes the block as it is. `check` gives `8 passed, 1 skipped` with `Your Name` (thomas tested it).
   - Fix: let the reader paste the block as it is. Then add one step: "Open the file with `open -e Boistefile.cue`, replace `Your Name` and `you@example.com`, and save." Do Backlog 2 (`mkdir -p`) in the same block.
9. **Important. The untrusted-repository guide does not say that the code can read the sign-in token of the agent.**
   - Persona: ines.
   - Where: `docs/sandbox/how-to-work-on-an-untrusted-repository.md:12-19`. No step names the token, a separate account or a revocation.
   - Fact: `docs/sandbox/secrets.md#sign-in-of-an-agent-cli`: the token is readable in the sandbox. Class A Claude hosts accept data for any account.
   - Fix:
     - Add a step before `start`: "The code that you run can read the sign-in token of the agent CLI. Use an account or a key that you can revoke (see [Sign-in of an agent CLI](secrets.md#sign-in-of-an-agent-cli))."
     - In step 8, add "revoke the session of the agent CLI at its provider".
     - Do Backlog 6 with it.
   - The how-to keeps steps and links only.
10. **Important. The worst case for one file is spread over several sections, and step 5 names only the conditional channels.**
    - Personas: lea, assistant (ines).
    - Where:
      - `docs/security-model.md:145`: "This is the full list of the known limits." The table has more than 30 rows with no grouping.
      - `docs/sandbox/how-to-describe-the-access-of-an-environment.md:30` (step 5): "compare it with your file: a container engine, `toolset.registries`, MCP servers, a signing key."
    - Problem: the ines assistant followed step 5 and left out the SSH port on the loopback and the two Alpine mirrors of the builder, which exist for each file. lea read many rows that do not concern her file.
    - Fix:
      - Add a column "Applies to" to Known limits ("every file", or the field that adds the limit), or sort the rows into these two groups.
      - In step 5, add: "The builder (with the two Alpine mirrors on all ports, which `plan` does not show), the control path of msb and the SSH port on the loopback exist for each file: list them too."
    - Conflict: lea asks for five lines of facts in the access how-to. That page "holds no fact of its own". Resolution: the facts stay in `security-model.md`, which gets the grouping. The how-to names the channels and links them.
11. **Important. No example shows a key for an API of your own.**
    - Persona: lea. Round-3 Backlog 14, raised again.
    - Where: `docs/sandbox/secrets.md:86-91`. The only example is `GH_TOKEN`. The other examples use `gh api user` and the `X-Lb-Check` test.
    - Fix: in "The `secrets` field" (the owner), add a second example. Give `API_KEY` with `sendTo: ["api.example.com"]`, its rule `"api.example.com:443"` in `allowOutbound`, and one line `curl -sS -H "Authorization: Bearer $API_KEY" https://api.example.com/<path>`. Say that a program reads the placeholder from the environment (for example `process.env.API_KEY`) and that msb replaces it in the header.
12. **Important. The page on a remote database does not say where its password goes.**
    - Persona: karim.
    - Where:
      - `docs/sandbox/network.md:56`. The paragraph on a remote database has no password.
      - `:58` says "A password for such a service cannot be a secret placeholder", but for a service in the sandbox.
      - Preset 3 (`docs/agent-guide.md:194-226`) has no password. The rule is only in `examples/secrets/README.md:43`.
    - Fix:
      - Move the password sentence of `:58` to the end of `:56`, so that it covers both cases: "A database password cannot be a secret placeholder (HTTP headers only: see [Behavior](secrets.md#behavior)). Put it in `env` or a file mount. The agent can read it, so use an account with few rights."
      - In preset 3, add the line `env: PGPASSWORD: from: file: "~/.config/la-boiste/db-password"` with this comment.
    - Replay: `ssh-postgres-domain-rule`.
13. **Important. No page gives the hosts of a Hugging Face download.**
    - Persona: nadia.
    - Where: `docs/sandbox/how-to-allow-a-domain.md:28-31`. The table has PyPI and npm only. A search for `huggingface` in the docs and the examples finds nothing.
    - Fix: add a row "Hugging Face (`huggingface_hub`) | `huggingface.co`. The file downloads use other hosts: not verified." After the replay, give the hosts.
    - Replay: `ssh-huggingface-download`.
14. **Important. "Apply a Boistefile from another person" does not say to keep your volumes.**
    - Persona: nadia.
    - Where: `docs/cli/how-to-change-an-environment.md:57`: "In the new file, keep your `name`."
    - Against: `docs/sandbox/reference.md#volume-lifetime`. A volume that the file no longer declares is `undeclared`, and `la-boiste volume prune` removes it.
    - Fix: write "keep your `name`, your `volumes` and your `mounts`. A volume that the new file does not declare becomes `undeclared`, and `la-boiste volume prune` deletes its data (see [Volume lifetime](../sandbox/reference.md#volume-lifetime))." Do Backlog 26 with it.
    - Replay: `plan-volume-removed`.
15. **Important. The VS Code step does not say that `remote.SSH.configFile` replaces the default SSH file.**
    - Persona: yann. He knows this from VS Code, and did not test it.
    - Where: `docs/sandbox/how-to-connect-an-ade.md:58`: "Set `remote.SSH.configFile` to `<state directory>/ssh_config`".
    - Problem: when the setting is the custom file, VS Code lists the hosts of that file only. The other SSH hosts and a second environment are not in the list.
    - Fix: check the effect. Then add one sentence, and a way to keep the other hosts: a workspace setting, or an `Include <state directory>/ssh_config` line at the top of `~/.ssh/config` (not verified). The section is already "Not verified".
    - Replay: `vscode-remote-ssh-connect` (a graphical interface).
16. **Important. No reference row says what `dotfiles` takes.**
    - Persona: assistant (yann).
    - Where:
      - `docs/sandbox/reference.md#image` has no `dotfiles` row.
      - `docs/agent-guide.md:86` says "the user has dotfiles" in "Use when".
      - The rule is only in `examples/daily-driver/README.md:5`: "The dotfiles of this example are a repository for mise only: it is cloned into `~/.config/mise`. It is not your usual dotfiles repository".
    - Problem: the yann assistant told the user to put his tools in "your dotfiles' `config.toml`". It did not say that a stow-style repository (fish configuration) is not applied.
    - Fix:
      - Add a `dotfiles` row to `reference.md#image`. Say that it is a mise configuration repository, cloned into `~/.config/mise`. Say that it brings `tools`, `aliases` and the `[dotfiles]` of mise, and that it is not a stow or chezmoi repository. Link the status of Fix now 7.
      - In `agent-guide.md:86`, write "the user has a mise configuration repository", with a link to the row.
      - `examples/daily-driver/README.md:5` keeps one sentence and the link.

### Minor, 2 personas

17. **Minor. The strict mode table gives no clear answer for HTTP on port 80.**
    - Personas: karim, yann.
    - Where: `docs/sandbox/network-reference.md:92`: with strict on, the rule applies to "TLS and HTTP", but "A rule with a TCP port other than 443, or with `/udp`, does not work".
    - Against:
      - `:113`: "On port 80 with HTTP, msb checks the name in the `Host` header in both modes".
      - `check` marks `example.org:80` as `# needs strict off`.
    - Fix: add a row "HTTP, port 80" to the protocol table. Give the result of `:113`, and say that the CLI turns strict off for a domain rule on port 80. With it, fix the sentence of `docs/sandbox/how-to-allow-a-domain.md:103`: "A name that shares an address with the domain then passes too, on ports other than 80 and 443". The owner is `network-reference.md#strict-mode`. The message of `check` is Product 2.

## Backlog

Minor `doc` findings that one reader saw. "R3 Bn" is the number in the backlog of round 3. Do the items marked "R3" with the Fix now items: they came back again.

1. thomas. `docs/getting-started.md:131`: "on a Mac with 8 GB of memory, close the other applications during the first build" comes after the `start` command. Move it above the block.
2. thomas. `docs/getting-started.md:39`: `mkdir ~/first-sandbox && cd ~/first-sandbox` fails on a second paste, and the file goes to the current folder. Use `mkdir -p`. Do it with Fix now 8. (R3 B3.)
3. thomas. `docs/getting-started.md:191`: the link "SSH cannot connect (the environment does not run)" goes to an entry for a dead Daemon. Write "run `la-boiste start` in `~/first-sandbox`" and keep the link for the other case.
4. thomas. `docs/getting-started.md:256`: no step says how to send later changes of the Mac into the sandbox. Add two lines (push `main` again, `git pull` in the sandbox), or link `commands.md#files-and-code-in-and-out-with-no-forge`. (R3 B4.)
5. thomas. `docs/getting-started.md:14`: "A Claude account that can use Claude Code." Link the page of Anthropic that names the plans.
6. ines. `docs/sandbox/how-to-work-on-an-untrusted-repository.md:13`: "Start from [Your first sandbox]". That file opens `registry.npmjs.org:443` at run time (class A). Add "and remove `boiste.mise.npm` from `allowOutbound` of the sandbox". Do it with Fix now 9.
7. ines. `docs/verification.md:127` ("The call of the aggregator on `127.0.0.1:4483`: not tested.") and `:196` ("Verified"). Say that the call was not part of the run of `:127`, and link `:196`.
8. ines. `README.md:198`, Status: "Not verified, among others" does not list an MCP tool call by an agent. Add it.
9. ines. `docs/cli/commands.md:545`: the link goes to `verification.md#daemon-storage-and-ade`. The row is in `#network` (`:120`). Change the anchor. (R3 B8.)
10. lea. `docs/sandbox/how-to-sign-in-to-claude-code.md:74`: "The sign-in is in the volume, so a rebuild keeps it." Line 3 of the same page says "Not verified". Write "Expected, not verified", as the tutorial does. Same for `docs/boiste-library.md:100`. (R3 B6.)
11. lea. `examples/secrets/README.md:9`: "| `secrets` | No |" under "The agent sees the value". Write "No, unless the host sends the header back". This is the last place of round-3 Fix now 3.
12. lea. `docs/sandbox/secrets.md:166`: the Codex sign-in is one table cell. Add a short section "Sign in to Codex" to the sign-in guide, with "Not verified".
13. lea. `docs/sandbox/how-to-work-on-a-project.md` (near `boiste.mise.npm`) and `docs/agent-guide.md:55` (row "Node, npm") do not say that a harness brings Node.js 24 and `npm`. Link the row "Node.js of a harness" of `reference.md#image` (the owner). (R3 B38.)
14. lea. `docs/boiste-library.md:174`: "`outbounds` covers the API, the sign-in with ChatGPT and the model stream". Say which host each sign-in mode needs, or "not known".
15. lea. `docs/sandbox/how-to-run-parallel-agents.md:3`: the introduction says "in one sandbox". Add one sentence with a link to "Keep two projects apart".
16. karim. `docs/agent-guide.md:3`: the only Python, uv and PostgreSQL file is in a page "For an AI agent". Link preset 3 from "Protocols that are not HTTP" in `docs/sandbox/network.md`. Resolution of round 3: a link, no new example folder. (R3 B18, R2 B18: third time.)
17. karim. `docs/sandbox/network-reference.md:113`: one paragraph of 246 words on the cost of strict off. Start with two sentences (what becomes reachable, what stays checked), and move the test details to "Test results".
18. karim. `docs/cli/commands.md:597` ("builds all the images again") against `docs/cli/how-to-change-an-environment.md:99` ("builds again only the image steps that changed"). In `commands.md`, add "unchanged steps can come from the cache (see [Build cache](../sandbox/reference.md#image))".
19. karim. `docs/architecture.md:23`: "Where the TLS of the sandbox ends is in [...]". Write "The TLS of the sandbox ends in msb, on the Host", then the link.
20. karim. `docs/technical-choices.md:68`: "The cost is in [About the security model](security-model.md)". Link `sandbox/network.md#the-cost-of-tls-interception`.
21. karim. `docs/sandbox/network-reference.md:41`: the only recipe for an IP rule is for `libpq`. Add one connection string for a driver that does not use `libpq`, or "not known", next to the advice in `network.md:56`.
22. karim. `docs/agent-guide.md:54`: say when `release-assets.githubusercontent.com` is not needed (the Python of the image), and that `.venv` in the clone is in the volume.
23. nadia. `docs/cli/how-to-change-an-environment.md:49`: "add the tool to `tools`". Give the line `sandbox: image: from: mise: tools: {python: "3.13"}`.
24. nadia. `docs/sandbox/reference.md:47`: no recipe joins JupyterLab, its start command and the port forward. Resolution of round 3: no preset. Add the start command (`jupyter lab --no-browser --port 8888`, not verified) to the `tools` row, and link `commands.md#ssh` for `-L`.
25. nadia. `docs/cli/commands.md:393`: "To refuse a change, edit the file." is only under "With no terminal". Repeat it under "In a terminal".
26. nadia. `docs/cli/how-to-change-an-environment.md:52-57`: add a first step, "first apply your own pending changes: `plan` must print `No changes`". Do it with Fix now 14.
27. nadia. `docs/cli/how-to-change-an-environment.md:112-118`: the update of the CLI does not say if a running environment must stop first. Link the order of `how-to-install.md#update-msb`, the owner. (R3 B35.)
28. nadia. `docs/sandbox/reference.md:158-163`: the volume kinds give no advice for a dataset. Add "`dir` for files and datasets, `disk` for engine storage", or "not measured". (R3 B32.)
29. nadia. `README.md:53` says "This section owns the msb version rule", and `:187` says that Update msb "gives the version rule". Put "install an msb version only when this table lists it as tested" in Compatibility, and keep the order in `how-to-install.md`.
30. nadia. `docs/cli/how-to-change-an-environment.md:103`, "After a rebuild": no reminder of the credential helper. Add one line that links step 4 of `how-to-work-on-a-project.md` (the owner, decision of 2026-12-24).
31. yann. `docs/cli/commands.md:208`: the example shows `+ "example.org:80",` with no remark. The real `plan` adds `# needs strict off` and `strict_hostnames = false`. Use a rule on 443, or add both. Do it with Fix now 17.
32. yann. `docs/verification.md:51` ("the server of an ADE [...] Not verified") against `:172` ("604 MB with two agents", verified). Limit `:51` to the case that is still open.
33. yann. `examples/daily-driver/Boistefile.cue:50`: `resources: {cpus: 4, memory: "8G"}` is "Not verified" (`docs/verification.md:50`). Say it in the comment.
34. yann. `docs/verification.md:74`: "The `from: "<image>"` form" is "Not verified", but `examples/smoke` uses it for `mise run test:e2e`. Say what the end-to-end test covers.
35. yann. `examples/full-reference/Boistefile.cue:3` and `README.md:3`: "Every option of the draft schema", but `strict` is absent. The registry comment (`:163`) omits the source `file`. Add a commented `strict` line and `file`, and remove "draft". (R3 B23, B24.)
36. yann. `docs/README.md:64` gives "Catalog fields" as the field reference. It has no row for `toolset.registries` or `toolset.mcp…allowOutbound`. Add them, and link the schema on the same line.
37. yann. `examples/README.md:44`: "No output means that the shape of the file is correct". `check` always prints a checklist. Write "No output of `cue vet` means...".
38. yann. `README.md:198`: "Each MicroVM run used one Mac with msb 0.8.5." Add "(the update test also used 0.8.7)", as `verification.md:33` says.
39. yann. `examples/mcp-servers/memory/Dockerfile:2`: `@modelcontextprotocol/server-memory` has no version. Pin it, or add a comment.
40. yann. `examples/agents/README.md:20`: "Stop with `la-boiste stop`, run `la-boiste rebuild`, then start again". `rebuild` stops and starts (`commands.md:597`). Write "Run `la-boiste rebuild`".
41. assistant (karim). `docs/agent-guide.md:51` (Infer, "GitHub, HTTPS") and `:151` (preset 1) add `api.github.com` with no condition. `how-to-work-on-a-project.md:92` adds it only for `gh`. Use the same rule.
42. assistant (lea). `README.md:217`: the pointer to the agent guide is in the last section. Move the one line to the top (In short, or under the title).
43. assistant (ines). `docs/agent-guide.md:97`: `sandbox.strict` "never | leave unset". The untrusted-repository how-to says "Set `strict: true`". Write "code that you do not trust (keeps strict mode on if a rule is added later)".

## Product

1. **Important (ines). With no `build` block, `plan` and `check` do not show that the build network is open.**
   - What happens: for a file with no `image.build`, `check` prints `8 passed, 1 skipped` with no warning, and `plan` has no `build_allow_outbound` line. The consolidator reproduced it with the `openbuild` file of ines. A `build` block with an empty list shows "whole Internet". An absent list means "closed" for an MCP server and "open" for a build.
   - Fix: emit `build_allow_outbound = whole Internet` also when the block is absent, and give a `check` warning for an open build. Update `commands.md#plan`, `#check` and the goldens.
   - Probable place: `internal/plan/plan.go:469-471` (the `b == nil` case emits nothing), `internal/diagnostic/semantic.go`.
2. **Important (karim). The strict-off warning says that a name with the same address "passes too", with no port limit.**
   - Where: `internal/diagnostic/semantic.go:142`. The same text is quoted in `docs/cli/commands.md:172` and `docs/sandbox/how-to-allow-a-domain.md:112`.
   - Against: `docs/sandbox/network-reference.md:93`: "passes too, on ports other than 80 and 443".
   - Problem: from the warning alone, karim believes that his database rule weakens the filter for GitHub and PyPI.
   - Fix: add "on ports other than 80 and 443" to the message, and update the two quotes. The doc sentence of `how-to-allow-a-domain.md:103` is in Fix now 17.
   - This was in round 3 as "still in the code, not raised again".
3. **Minor (ines; round 2 and round 3, Product 1). The `mcp` block of `plan` shows no `allow_outbound` line when the list is empty.**
   - Fix: print `allow_outbound = []   # no network`.
   - Probable place: `internal/plan/plan.go` (network entries), `internal/render/plan_text.go:313`.
4. **Minor (yann; round 2 and round 3, Product 2). In `plan --format mermaid`, the `github.com` node lists the bare `sendTo` hosts next to the `:443` rules.**
   - Fix: do not add a `sendTo` host to a node that has a rule for it.
   - Probable place: `internal/plan/diagram.go:260` (`g.secrets`), `internal/render/plan_diagram.go`.

Still in the code, and not raised again this round (not counted):

- `plan` says `will be updated in-place` for a sandbox that `start` makes again (`internal/render/plan_text.go`).
- With `strict: true` and a rule that cannot work, the result line of `check` says `can start.` (round-3 Product 3). karim saw it again in stage A, with no finding.
- The `check` warnings end with a path of the repository (round-3 Product 4).

## Questions for the maintainer

1. **Must `rebuild` have an option to build with no cache?** (yann 3, important)
   - Where: `docs/sandbox/reference.md#image`, row "Build cache": "La boiste has no option to build with no cache. To get the newest agent CLIs, remove the builder with `msb remove --force lb-builder`, then run `rebuild`."
   - The other part of yann 3 (a version field for each harness) is closed by the decision of 2026-12-23.
   - Options:
     - a. Product: add `la-boiste rebuild --no-cache`. Doc: the Build cache row gives the option in place of `msb remove --force lb-builder`, and `README.md#update` links it.
     - b. Wait for the version field of the decision of 2026-12-23. A new version changes the text of the step, so the cache cannot keep an old CLI. Doc: the Build cache row says "the version field will replace this workaround", and keeps the workaround until then.
     - c. Out of scope. Doc: the Build cache row says "No option is planned", and keeps the workaround.
2. **What does msb do with the keychain item for a file with no `secrets`, and how long does the item stay?** (Fix now 3 and 4: nadia, thomas, lea, assistant)
   - Where: `docs/cli/troubleshooting.md:70`, `docs/getting-started.md:129`, `docs/sandbox/secrets.md:5`.
   - Problem: the tutorial and the quickstart have no `secrets`, but the README and the tutorial announce the prompt. No page gives the lifetime of the item after `stop` or `remove`.
   - Options:
     - a. You know the answer. Doc: write it, with "given by the maintainer, not verified", in the row of Fix now 3 and in the entry of Fix now 4.
     - b. Record `start-keychain-prompt` (quickstart file) and `keychain-item-lifetime` first. Doc: until then, write "not known" in both places. Then write the result and remove "not verified".

## Not found in the current docs, or closed

Every `doc` and `product` finding was found at its place in `<WS>/repo/`. None was removed as "not found".

Closed by a decision:

- ines 2 (`[doc]`, important): hostile install scripts run in the shared builder. Closed by the decision of 2026-12-24 ("decided, fixed in a branch"): no doc change on `main` now.
- ines 13 (`[maintainer-decision]`, minor): a review or a fuzz test of the MCP aggregator before a wider announcement. Closed by the decision of 2026-12-23. `docs/verification.md:165-167` states the status of each component ("no line-by-line review", "no fuzz test"), and `docs/security-model.md:127` states "not now".
- lea 10, karim 14 and yann 4 (`[product]`; yann important, lea and karim minor): a credential helper declared in the file. Closed by the decision of 2026-12-24 (manual step). The owner, `docs/sandbox/how-to-work-on-a-project.md:112`, and `docs/agent-guide.md:128` and `:270` give the same lifetime ("after each `start` that rebuilds or recreates the sandbox"). The reminder that is missing in "After a rebuild" is Backlog 30.
- yann 3, first part (`[maintainer-decision]`, important): a version field for each harness. Closed by the decision of 2026-12-23 ("decided, planned"). `docs/sandbox/reference.md#image` keeps "Not pinned", as the decision says. The second part (no-cache option) is Question 1.

Merged into another finding:

- thomas 5 and assistant 5 into Fix now 4 (nadia 3).
- assistant 3 into Fix now 10 (lea 2).
- yann 8 into Fix now 17 (karim 8).
- lea 12 into the replay `ssh-agent-calls-api-with-placeholder` (ines 7).
