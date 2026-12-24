# Consolidation of run 202612231728, round 1

## Summary

This is the first round of the English protocol. It has 6 personas (nadia is new), stage B and the assistant test. Each persona passed stage A: `check` and `plan` passed at the first try. The output of `check` and `plan` matched the docs word for word. The 6 assistant files are valid and have 0 invented fields (mean 8.0). There is 1 blocker: the macOS keychain prompt at each `start` is on no page. There are 20 important `doc` findings, in three groups:

- Status contradictions between pages: the rule with no port, the database protocol, Python from mise, the sign-in after a new `ssh`, the SSH push key.
- Missing operations procedures: the msb and CLI update, the cleanup of a full disk, the error of an SSH push.
- Security claims that are stronger than the evidence: the secret placeholder, the MCP aggregator with no authentication, the control path of msb.

Each persona went over its time budget (ines 126/60 min, yann 93/50, lea 77/40, karim 62/45, nadia 53/45, thomas 39/30 for the full scenario). The time goes to about 18,000 words of security text and to returns that the contradictions cause. No replay exists, so all of stage B is unverified. `replay-gaps.md` lists 41 runs. No stop condition is true: do the Fix now list, record the priority 1 replays, then run round 2.

## Scores

| Persona | Doc score | Goal | Ease | Clarity | Time | Product confidence | Assistant | Last round doc score |
|---|---|---|---|---|---|---|---|---|
| thomas | 8 | 9 | 9 | 7 | 8 | 6 | 9 | 7 (old protocol) |
| ines | 6 | 5 | 6 | 8 | 3 | 5 | 9 | 7 (old protocol) |
| lea | 7 | 6 | 7 | 8 | 5 | 5 | 6 | 7 (old protocol) |
| karim | 6 | 8 | 7 | 6 | 5 | 5 | 9 | 7 (old protocol) |
| yann | 7 | 7 | 7 | 6 | 6 | 5 | 7 | 7 (old protocol) |
| nadia | 6 | 6 | 6 | 7 | 5 | 5 | 8 | none (new persona) |

"Last round" is run 202612230123, round 3. That run had no consolidation file, so the values come from `rounds.md`. Its scores mix the doc score and the product confidence, so this comparison is weak. The changes of the doc scores are 1 point or less (thomas +1, ines -1, karim -1), which is noise. In the last round, the assistant scores were thomas 9, lea 9, karim 9, yann 8 and ines 9. The drop of lea from 9 to 6 is real. Its Haiku left out the model hosts (`boiste.claude.outbounds`, `boiste.codex.outbounds`). The cause is the model. A contributing cause is in the docs: `AGENTS.md` does not point to the agent guide (Fix now 21).

## Counts of findings (after merge)

| Type | Blocker | Important | Minor | Last round (blocker + important) |
|---|---|---|---|---|
| doc | 1 | 20 | 34 | 7 (doc total 29; old protocol, 5 personas, no stage B) |
| product | 0 | 2 | 4 | not recorded |
| maintainer-decision | 0 | 1 | 5 | not recorded |
| replay-gap | 0 | 7 | 4 | not measured |

How the counts were made:

- A merged finding is one finding about one fact. One fix covers all its places, and the finding lists each place. For example, the status of the database protocol is one finding with 4 places.
- A merged finding has the highest severity of its parts.
- The assistant grade counts as one reader, apart from the persona.

The progress measure goes from 7 to 21 blocker and important `doc` findings. This is not a regression of the docs. The protocol changed: it added a sixth persona, stage B, the findings of the assistant test, and a check of each quote against the clean copy.

Stop rule:

1. False. No doc score is 9 or more. The assistant scores of lea (6) and yann (7) are below 8.
2. False. 1 blocker and 20 important `doc` findings remain.
3. False. `rounds.md` gives 10 → 7 (a decrease), then 7 → 21. Only one round did not decrease, and the rule needs 2 rounds in a row.

## Context check

All 6 personas answered "yes" to question 1: notes about la boiste were in their context before they read the clean copy.

- thomas: "I had private project instructions and memory notes. First heading: `# Tech Documentation Analysis`. I did not use them".
- ines: "The project instructions started with `# Tech Documentation Analysis` (a map of where each fact lives). Auto-memory notes about product decisions were also in context. I did not use them."
- lea: "I knew where some facts were before I read them, so the findability data can be slightly optimistic."
- karim: "The notes name some of the pages that I opened (network-reference strict mode, reference environment variables). So my path to those pages can be a little shorter than a real reader's path."
- yann: "The notes can still have shaped which checks I thought of first. So the findability data is approximately reliable, not perfect."
- nadia: "The project instructions file began with the heading `# Tech Documentation Analysis` (a map of where each fact lives). [...] I did not use them."

Question 2 (read outside `<WS>`):

- thomas made 4 public HTTP GET requests to GitHub: the release URLs, and the tutorial at `v0.0.4`.
- ines, karim and nadia listed the names in the report folder. They did not open the files.
- lea wrote a copy of one section to `/tmp`, then deleted it.
- yann ran `mise dotfiles --help`, `msb --version` and `msb update --help`.

Consequence: the findability and time data of all 6 personas can be optimistic, because the private notes map where each fact lives. For round 2, run the personas without the project instructions and without the auto-memory in their context.

Run artefact: `plan` compares the file with the real state directory of this Host. That directory already holds an environment named `quickstart`. So nadia and the grader saw removals (`GH_TOKEN`, `github.com:22`, `git_sign`) that do not come from their file. For round 2, use a unique environment name for each persona, or a state directory in the workspace.

## Fix now

1. **Blocker. The keychain prompt at each `start` is on no page.**
   - Personas: nadia, assistant (nadia).
   - Where: `docs/cli/troubleshooting.md` has no entry for it. A search for "keychain" or "managed-secret" in `docs/` and `README.md` finds nothing. The code knows the symptom: `internal/runtime/daemon/daemon.go:114` says "A failure like a refused Keychain read repeats at each try, and each try asks the user again: back off."
   - Problem: macOS asks for the keychain password for `la-boiste` (item `dev.microsandbox.managed-secret`) at each `start`. The page says "Find your symptom in the list below." The nadia assistant guessed a registry `command` source that the user's file does not have.
   - Fix: add the entry "macOS asks for the keychain password at each `start`". Give the cause, say whether "Always Allow" is safe, and give the action. Link the retry delay in `daemon/reference.md#supervision-loop`.
   - Input needed: the maintainer gives the cause. Record the replay `start-keychain-prompt`.
2. **Important. "A rule with no port opens all ports" is false for a domain rule.**
   - Personas: ines, yann.
   - Where:
     - `docs/sandbox/network-reference.md:32` "| Rule with no port | All ports open |"
     - `docs/security-model.md:209` "A domain with no port opens all ports."
     - `internal/config/schema.cue:404-405` "Without a port, all ports are open."
     - `examples/full-reference/Boistefile.cue:144` and `:149` (`// domain, all ports`)
   - Problem: in auto mode, a domain rule with no port keeps strict mode on. The probes of both personas showed no warning and no `strict_hostnames` line. `internal/config/outbound.go` says: "A rule with no port, an IP address and a CIDR block give false". With strict mode on, only TLS and HTTP pass (`network-reference.md:91`).
   - Fix: in the owner of the rule (`network-reference.md#rules`), write it for each target. An IP or CIDR rule with no port opens all ports. A domain rule with no port does not turn strict mode off. With strict mode on, it lets only TLS and HTTP pass. With strict mode off, it opens all ports of the resolved addresses (not tested). The 3 other places give one clause and link `#rules`.
   - Replay: `ssh-no-port-domain-rule`.
3. **Important. A stale "not known" in the MCP example.**
   - Personas: ines, yann.
   - Where: `examples/mcp-servers/README.md:29` "The behavior of a domain rule with another port is not known."
   - Problem: `network-reference.md#strict-mode` has verified results. The `Boistefile.cue:14` of the same example says "A domain rule on port 4318 turns strict mode off for all of them".
   - Fix: replace the sentence with a link to Strict mode.
4. **Important. The status of a database protocol is different in 4 places.**
   - Personas: karim, assistant (karim).
   - Where:
     - `docs/sandbox/network.md:56` "A remote database is not tested". Line 54 of the same page says that the `SSLRequest` got the answer of a real server, which is remote.
     - `docs/sandbox/network-reference.md:251` "TCP protocols other than SSH and telnet, to a domain rule | Not tested". The test results of the same page show IMAPS and PostgreSQL (`:142`).
     - `docs/security-model.md:170` "A database protocol is not tested."
     - `docs/sandbox/how-to-describe-the-access-of-an-environment.md:36` "for example a database protocol".
   - Evidence: `verification.md:126`. Only the 8-byte `SSLRequest` ran, with `msb run`, not in a la boiste sandbox.
   - Fix: write one statement in `network-reference.md` (the owner of the non-HTTP TCP results). "SSH, telnet, IMAPS, NTP and the PostgreSQL `SSLRequest` worked with strict mode off (see the test results). A full SQL session from a la boiste sandbox is not tested." `network.md:56` and `security-model.md:170` use the same words. The how-to at `:36` uses another unverified example, for example wildcard rules.
   - Decision of 2026-12-23 (strict mode): checked. The docs state the rule, and this finding is only about the test status.
   - Replay: `ssh-postgres-remote-login`.
5. **Important. Python from mise is both "verified" and "not verified".**
   - Personas: karim, nadia, assistant (nadia).
   - Where:
     - "Not verified": `docs/verification.md:62`, `docs/verification.md:67` ("`python` is not verified") and `docs/boiste-library.md:374`.
     - "Verified": `docs/verification.md:123` ("managed image with `tools: {python, uv}`") and `docs/sandbox/reference.md:129` ("Python tools (verified 2026-12-23 ...").
   - Fix: in `verification.md:123` (the owner of the status), give the build list of that run. If the build list was closed with `mise.base` and `mise.tools`, mark Python as verified at `:62`, at `:67` and in `boiste-library.md:374`. If it was not, write in `:123` and in `reference.md:129` "the Python runtime is verified. A closed build is not verified."
   - Replay: `start-python-uv-closed-build`.
6. **Important. The signing key and the SSH push contradict each other.**
   - Personas: yann, nadia.
   - Where:
     - `docs/sandbox/how-to-sign-commits.md:10` "Make a new key for it. Do not register it as an access key"
     - `docs/sandbox/how-to-sign-commits.md:58` "A push over SSH also works [...] on a server where the key is registered"
     - `examples/daily-driver/README.md:22-23` and `:50` ("A push over SSH to `github.com` works with the key of `git.sign`")
     - `examples/daily-driver/Boistefile.cue:39` and `examples/full-reference/Boistefile.cue:89` (`~/.ssh/id_ed25519.pub`)
   - Problem: the only key that a file can declare is `git.sign`. So a push over SSH needs the thing that line 10 forbids. The examples also use the personal key of the user.
   - Fix: after Question 8, give one rule in `how-to-sign-commits.md#push-the-commit`, which owns this fact. In the examples, use a dedicated path (for example `~/.ssh/lb_signing.pub`) and link the rule.
7. **Important. There is no update procedure for msb, and the CLI update leaves out the running Daemon.**
   - Personas: yann, nadia.
   - Where:
     - `README.md:199` "**msb.** Stay in the versions of [Compatibility](#compatibility). `msb update` can go out of them." `msb update` has no version option.
     - `docs/cli/how-to-change-an-environment.md:93-99` gives the steps `check`, `plan` and `rebuild`, with nothing about the running Daemon.
     - `docs/cli/troubleshooting.md:199` is the only page that says what to do: "`unreadable answer` [...] after an update of la boiste [...] run `la-boiste stop`, then `la-boiste start`".
   - Fix:
     - In how-to-change, "Apply a change after an update of the CLI", add the step: "If the environment runs, run `stop` then `start` (or `rebuild`), so that the Daemon has the new version."
     - In `docs/cli/how-to-install.md`, which owns the install variants, add a section "Update msb". Its steps: stop the environments, run the install script with `--version 0.8.<n>`, then run `msb --version` and `la-boiste check`. Say what happens to `lb-builder` and to the volumes.
     - `README.md#update` gives the order in one line and links the two pages.
   - Conflict: nadia asks for 5 numbered steps in the README. The README is already 1,600 words (`wc -w`), and its limit is 1,500. So the steps go to the how-to pages, and the README links to them.
   - Replays: `update-cli-running-env`, `update-msb-0.8.x`.
8. **Important. The sign-in after a new `ssh` is a fact in the steps and "not verified" in the banner.**
   - Personas: thomas, nadia, assistant (thomas).
   - Where:
     - `docs/getting-started.md:155` "The sign-in stays in the volume `claude`, also after a rebuild."
     - `docs/getting-started.md:254` "Claude Code keeps its sign-in"
     - `examples/quickstart/Boistefile.cue:20` "Its sign-in and history survive a rebuild."
     - Against: `getting-started.md:3` "Not verified: that the sign-in stays after a new `la-boiste ssh`" and `README.md:209-210`.
   - Fix: first record `ssh-claude-signin-new-session`, which is cheap.
     - If the sign-in stays: remove "Not verified" from `getting-started.md:3`, from the README Status and from `verification.md`.
     - If not, or before the replay: at `:155`, at `:254` and in the quickstart comment, write "expected, not verified: if Claude Code asks you to sign in again, do it again".
9. **Important. No troubleshooting entry for a `git push` over SSH that fails.**
   - Persona: nadia.
   - Where: `docs/cli/troubleshooting.md` has no entry for it. "Connection closed" is only in `network-reference.md:112`, and there only for strict mode on with a `:22` rule.
   - Fix: add the entry "`git push` over SSH fails".
     - Cause: the quickstart file opens GitHub on port 443 only. SSH needs a `github.com:22` rule, which turns strict mode off, and a key that is registered on the forge (see Fix now 6).
     - Action: use HTTPS with a token. Link `how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push` and Strict mode. Do not restate strict mode.
   - Replay: `ssh-git-push-ssh-no-rule`.
10. **Important. The full-disk entry gives no way to get back the space of the builder disk.**
    - Persona: nadia.
    - Where: `docs/cli/troubleshooting.md:117` says the builder disk "grows and does not shrink". Line 118 gives only `image prune` and `volume prune`. `msb remove --force lb-builder` is only in `docs/sandbox/reference.md:34` and in `docs/sandbox/how-to-remove-a-sandbox.md:77`.
    - Fix: in the action, list each item that takes space, with its command:
      - volumes: `volume ls`, `volume prune`
      - images: `image prune`
      - the builder: `msb remove --force lb-builder` (the next build takes about 1 min more). Link `reference.md#builder`.
      - other msb data: `du -sh ~/.microsandbox`. Link `cli/host-integration.md`.
    - The facts about the builder stay in `reference.md#builder`.
    - Replay: `disk-cleanup-full`.
11. **Important. The control path of msb is said to go "into the sandbox, not out of it".**
    - Persona: ines.
    - Where: `docs/security-model.md:199` "| Control path of msb | Always | [...] | A path from the Host into the sandbox, not out of it. |"
    - Problem: the output of these commands comes back. For example, the stop sequence returns the names of the processes that it killed (`internal/runtime/sandbox/sandbox.go`). Root in the sandbox chooses those names.
    - Fix: write "Commands go in. Their output, which root in the sandbox controls, comes back to the Daemon and to the CLI." Question 1 decides whether the output is cleaned before it reaches a terminal.
12. **Important. "What stays open" in the README does not name the persistence or the MCP aggregator.**
    - Persona: ines.
    - Where: `README.md:173-193`. The facts are in `security-model.md:186` ("A hijacked session can leave a hook or a file that acts in the next sessions. For a repository that you do not trust, use one environment for it only.") and in `security-model.md:131` and `:196` (the aggregator: "Each tool of each MCP server, with no authentication").
    - Fix: add no new bullet. In the volume bullet, add "and they keep these files for the next sessions: for a repository that you do not trust, use one environment for it only". In the bullet "`allowOutbound` is not the only path out", name "the MCP aggregator, with no authentication".
    - Conflict: the README word limit. One clause in each existing bullet keeps the list at 8 bullets.
13. **Important. A key in the secrets of an MCP server reads as a restriction, but every process can use it.**
    - Persona: ines.
    - Where: `docs/sandbox/secrets.md:84` "the agent uses the key only through the tools of the server."
    - Fix: add "Each process in the sandbox can call these tools: the aggregator has no authentication" and link Channels. Do not restate the channels table.
14. **Important. About 18,000 words of security text, with facts told again in many places.**
    - Persona: ines. Lea (77/40 min) and karim (62/45 min) lost their time in the same pages.
    - Where:
      - `docs/security-model.md` (5,464 words), `docs/verification.md` (6,186), `docs/sandbox/network-reference.md` (3,565) and `docs/sandbox/secrets.md` (2,791).
      - The cost of strict mode is told again in `README.md:184`, `security-model.md:47`, `security-model.md:169`, `verification.md:107` and `verification.md:125`. Its owner is `network-reference.md#strict-mode`.
      - The DNS row `verification.md:115` is one table cell of 336 words.
    - Fix:
      - `security-model.md:47` and `:169` give one sentence about strict mode and link its owner.
      - Each verification row gives the result and links the method in the RESULT file of the experiment.
    - Conflict: other fixes add text (Fix now 15, 16 and 19). Each addition goes to the page that owns the fact, and the other pages link to it. This is the same rule that removes the repeated text.
15. **Important. The README says that a secret "stays on the Host", with no exception.**
    - Persona: lea.
    - Where: `README.md:30` "A token in `secrets` is a placeholder: the real value stays on the Host." and `README.md:170` "A token in `secrets` enters as a placeholder." The exception is in `secrets.md:7` and `secrets.md:128`: an echoed header gives the real value to the MicroVM.
    - Fix: at `:30`, add "unless the declared host sends the header back". In the bullet "A secret is usable while the sandbox runs", add the same clause, with the existing link to the Limits of the Secrets reference.
    - Conflict: the README length. One clause each, and the facts stay in `secrets.md`.
16. **Important. The page that answers "what can the agent reach" is found too late.**
    - Persona: lea.
    - Where: `README.md:231` is the only README link, in the last section. `security-model.md` links it only at `:250`, at the end. The "Before you start" of `how-to-describe-the-access-of-an-environment.md:5-7` asks for a file that passes `check`.
    - Fix: at `README.md:175`, after "The full list is in [...]", add "To list what the agent can reach with your file, see How to describe the access of an environment". Add the same link in the "In short" of `security-model.md`.
17. **Important. No step shows how to check that the token is a placeholder.**
    - Persona: lea.
    - Where: `docs/sandbox/how-to-work-on-a-project.md:106-118` (steps 4 and 5). The only expected output is in a row of `verification.md`.
    - Fix: add "Check the result: in the sandbox, `echo $GH_TOKEN` prints `LB_PH_GH_TOKEN`" after step 4. The rule for the name (`LB_PH_<NAME>`) stays in `secrets.md`.
    - Replay: `ssh-secret-placeholder-echo`.
18. **Important. The short forms of "strict off" hide that ports 80 and 443 still check the name.**
    - Persona: karim.
    - Where: `docs/sandbox/network-reference.md:92` "Strict off | The rule applies to the addresses that the domain resolved to, for every protocol. Another name that shares an address with the domain [...] passes too." Line 112 says "the name is checked on port 80 and on port 443 with strict off". `security-model.md:169` already says this.
    - Fix: add "on ports other than 80 and 443" to the table cell. The same text is in a `check` warning, which is code: see Product 2.
19. **Important. No page shows where the TLS of the sandbox ends.**
    - Persona: karim.
    - Where: `docs/sandbox/network.md:60-64` says only "msb decrypts the HTTPS traffic of the sandbox. The sandbox trusts a CA of msb." That msb checks the certificate of the server is only implied in `secrets.md:112`.
    - Fix: in `network.md#the-cost-of-tls-interception` (the owner), add the path of one request in 4 steps:
      1. The DNS proxy answers only the declared names.
      2. TLS ends in msb. The client trusts the CA of msb through `SSL_CERT_FILE` and `REQUESTS_CA_BUNDLE`.
      3. msb checks the name in the SNI and in `Host`.
      4. msb opens a new TLS session to the server and checks its certificate. Give the trust store of msb, or write "not known".
    - The architecture page links to this section.
20. **Important. The only Python with uv configuration is in a page for AI agents.**
    - Persona: karim.
    - Where: `docs/agent-guide.md:193` (Preset 3, in a page that starts "For an AI agent. Read it once."). `examples/README.md:20` lists Python only as a Dockerfile example.
    - Fix: add a row to `examples/README.md` that links `agent-guide.md#preset-3-python-with-uv-postgresql-over-tcp`. A new example folder is not necessary.
21. **Important. `AGENTS.md` does not point to the agent guide.**
    - Source: assistant (4 of 6 assistants did not open the guide).
    - Where: `AGENTS.md:3-5` links only `docs/README.md` and `CONTRIBUTING.md`. The only link to the guide is `docs/README.md:19`.
    - Problem: the lea assistant left out the model hosts, which topic 1 of the guide maps. 5 of 6 assistants read the schema or the Go code to find fields that the guide lists.
    - Fix: add one line at the top of `AGENTS.md`: "To write a Boistefile for a user, read `docs/agent-guide.md` first". Add the same line in the Documentation section of the README.
22. **Minor, 2 sources. The sentence about the name and the email comes after the paste block.**
    - Sources: thomas, assistant (thomas).
    - Where: `docs/getting-started.md:72` "replace `Your Name` and `you@example.com` with your own values if you want." Thomas read this sentence after he had pasted the block. The assistant told the user that a commit fails without a change, which is false.
    - Fix: put the sentence before the block: "Before you paste, replace `Your Name` and `you@example.com`. If you keep them, the commits of the agent have the name `Your Name`."
23. **Minor, 2 personas. "channels that stay open" in the README.**
    - Personas: thomas, lea.
    - Where: `README.md:30` "plus the [channels that stay open](#what-stays-open)".
    - Problem: thomas does not understand "channels". lea sees the link go to a list of limits, but "Channels" is the name of the table in the security model.
    - Fix: write "plus [some other ways out](#what-stays-open)".
    - Conflict: thomas wants plain words, and lea wants one name for one thing. Plain words with no reuse of the term "channels" satisfy both. The README list already links the channels table.
24. **Minor, 2 personas. The status summaries are stronger than the rows.**
    - Personas: ines, lea.
    - Where:
      - `README.md:208-210` "Verified: the ways around the network filter fail, [...] the secret placeholders [...]. Not verified: [...] its API key mode, Linux, an ADE other than Orca."
      - `docs/verification.md:3` "Verified on a MicroVM: the blocked paths around the network filter, [...] the MCP aggregator".
    - Problem:
      - The bypass tests ran before the `strict` field existed, so with strict mode on.
      - The placeholders were verified with a simulated agent only.
      - For the aggregator, only `claude mcp list` "connected" is verified.
      - The Codex sign-in and a real agent session with a placeholder are not in the "Not verified" list.
    - Fix: give the condition of each claim: strict mode on, a simulated agent, `claude mcp list` with no tool call. Add "the sign-in of Codex, a real agent session with a placeholder" to "Not verified". The README keeps a short list and the link.
25. **Minor, 2 personas. "It can block SSH" is vague.**
    - Personas: karim, yann.
    - Where: `docs/architecture.md:23` "The egress filter is for HTTP and TLS, so it can block SSH to the forge." and `internal/config/boiste/boiste.cue:24-25` "so it can block SSH".
    - Fix: write "SSH to a forge needs a domain rule on port 22, which turns strict mode off (see Strict mode)."

## Backlog

Minor `doc` findings that one reader saw:

1. thomas. `docs/getting-started.md:127`, `:3` and `README.md:157` say "some minutes" for the first build. Give a range from the replay `start-first-tutorial`.
2. thomas. `docs/getting-started.md`, steps 8 and 10 (`git init --bare`, `git push`, `git fetch`): no expected output. Add the last line of each output, from `ssh-no-forge-push` and `git-fetch-no-forge`.
3. thomas. `docs/getting-started.md:204` and `:254` do not say how to send newer changes of the Mac the next time. In step 11, add "Next time: push `main` again with the step 8 command, then run `git pull` in `~/work/site`."
4. thomas. `README.md:58-59` "the sandbox has 2G and the builder 4G". Add the clause "these are upper limits" and link `reference.md#budget-of-the-host`, which owns the measure (about 180 MiB at idle). This is one clause, because of the README limit.
5. ines. `docs/sandbox/secrets.md:5` "No real value is in the frozen copy, [...]". Write "The tests found no real value in [...]. Other places of msb were not scanned" (see `secrets.md:182`).
6. ines. `docs/sandbox/reference.md:161`: a `dir` volume has the size "Size of the folder", and no limit says that it can fill the Host disk. Add a Known limits row and suggest a `disk` volume with a size for untrusted code (to verify).
7. ines. `docs/architecture.md:37` "The agent cannot reach it." Every packet reaches the filter. Write "The agent cannot change it."
8. ines. `docs/README.md` has no "MCP" entry. Add one line that links the mcp-servers example and `network-reference.md#mcp`.
9. lea. `docs/sandbox/how-to-run-parallel-agents.md:38` says as a fact "start refuses the second file", and `docs/security-model.md:185` says "Not tested: [...] the same Boistefile name in two folders". Give one status, for example "from the code, not tested on a MicroVM".
10. lea. `docs/security-model.md:185` and `how-to-run-parallel-agents.md:42` say "two machines of 4G", but the sandbox has 2G. Write the configuration that was meant, for example "two sandboxes of 2G and the builder of 4G".
11. lea. `docs/sandbox/secrets.md:128` has `-H "X-Lb-Check: $NAME"`, which a reader can type as is. Give `$API_TOKEN` as the example and both outputs: one line, or no line. Use the replay `ssh-reflection-check`.
12. lea. `docs/security-model.md:176`: the Known limits row "TLS interception" says only "On port 443 only". Add "msb on the Host decrypts the HTTPS of the sandbox (see Out of scope and assumptions)". Line 164 says that this table is the full list.
13. karim. `docs/agent-guide.md:56`: the only IP example of a database is private (`10.0.0.5:N`). Preset 3 has no password and no `GH_TOKEN`, and it uses `uv: "latest"` against the Traps row of the same page. Add "a public IP rule keeps strict mode on with no warning; the password goes in `env`, and the agent can read it". Pin `uv`.
14. karim. `docs/sandbox/network.md:58`: the rule "the password goes in `env`" is in the paragraph about a database in the sandbox. Write "for a database in or out of the sandbox".
15. karim. `docs/sandbox/reference.md:168-169`: "Named volume" and "Owned volume" are not mapped to the Boistefile. Add "Each entry of `volumes` is a named volume. msb makes the owned volumes, and a Boistefile cannot declare one."
16. karim. `docs/architecture.md:27-37`, `docs/sandbox/network.md:33` and `docs/technical-choices.md:58-60` give the same reasons. Keep the full text in `network.md`. `architecture.md` keeps one sentence for each point, with a link (same rule as Fix now 14).
17. yann. `examples/full-reference/README.md:3` and `Boistefile.cue:3` say "Every option of the draft schema", but `strict`, the `file` source of a secret and `#install: false` are not there. Add them and remove "draft" (`schema.cue:1-2` says "single source of truth").
18. yann. `internal/config/schema.cue:298-300` "SSH to a host is not verified". Write "An `ssh://` or `git@` dotfiles URL is not verified in a build: use `https://`."
19. yann. `docs/sandbox/how-to-connect-an-ade.md:65` asks for "a volume for the data of the Orca server and a volume for the worktrees", then gives one path. Say that one volume on `/home/agent/orca` holds both, or give the two paths.
20. yann. `docs/sandbox/secrets.md:87-90`: the example `sendTo: ["github.com"]` breaks `gh`, which calls `api.github.com`. Add `api.github.com`, and say which host `git` uses and which host `gh` uses. `gh` with a placeholder is not verified: replay `ssh-github-fine-grained-token`.
21. yann. `docs/cli/how-to-install.md:69` `mise use -g github:axnic/la-boiste@latest`. Show `@<tag>`, and one sentence about `latest` for a pre-1.0 tool.
22. yann. `docs/verification.md:178`: the fish-shell example has no row of its own, and its only row is in "Daemon, storage and ADE". Add a row under "Build and image".
23. yann. `docs/cli/design.md:111`: the legend of the Mermaid diagram does not explain the parentheses `(allow)` and `(build)`. The `sendTo` hosts look like rules with no port. Explain the parentheses and mark the `sendTo` hosts as secret destinations. The second part can need a change of the output.
24. yann. `examples/README.md:36-42`: `cue vet` works only inside `examples/`. Say that outside `examples/`, the validator is `la-boiste check`.
25. yann. `docs/sandbox/how-to-connect-an-ade.md:54`: VS Code takes one `remote.SSH.configFile`, and each environment has its own file. Say how to reach several environments, for example with one file that has an `Include` for each `ssh_config` and no `Host *`. Mark it "not verified".
26. assistant (yann). `docs/sandbox/how-to-connect-an-ade.md:50-52`: "Not verified." is on its own line, apart from the settings. Put the status in the heading: "VS Code Remote-SSH (not verified)".
27. nadia. `docs/sandbox/reference.md#image` and `docs/agent-guide.md:54`: no example of a tool from PyPI, and "jupyter" is on no page. `check` accepts any tool name. Add a row "a tool from PyPI: `"pipx:<name>": "<version>"`, with `pypi.org:443` and `files.pythonhosted.org:443` in `build.allowOutbound` (not verified)", and say that `check` does not check the tool names.
28. nadia. `docs/cli/how-to-change-an-environment.md:31` "4. Optional. Copy the data of your volumes that you cannot get back." This step has no command. Also, the risk is for the files outside the volumes. Write "Move the files that you need into a declared volume, or copy them to the Host with `tar` (see Code in and out with no forge)."
29. nadia. `docs/sandbox/network-reference.md:169` "Remote forwarding [...] | Unknown |" against `:250` "Does not work [...] (verified 2026-12-23)". Write "Does not work (see Unknown)" at `:169`.
30. nadia. No how-to for a Boistefile that another person sends. Add 5 lines to how-to-change: `diff` the two files, keep only the changes that you accept, run `plan`, read each new rule, secret and command, then run `start`. This agrees with the positioning decision: each person approves their own copy.

## Product

1. **Important. `plan` says "updated in-place" when `start` makes a new sandbox.**
   - Persona: nadia.
   - Problem: `plan` prints `# sandbox will be updated in-place` above `~ hash ... # start rebuilds it`. But `start` makes a new sandbox, and the files outside the volumes are lost. "in-place" tells a reader who fears data loss the opposite.
   - Probable place: `internal/render/plan_text.go:323` (`resourceWhy`, `plan.Changed`). The list in `docs/cli/commands.md:188` must change too.
   - Fix: print "will be recreated (files outside volumes are lost)" when the sandbox is replaced.
2. **Important. The strict-off warning of `check` says too much.**
   - Persona: karim. This is the code part of Fix now 18.
   - Problem: the warning says "A domain rule then applies to the addresses of the domain, and a name that shares an address with it passes too." On ports 80 and 443, the name is still checked.
   - Probable place: `internal/diagnostic/semantic.go:142`.
   - Fix: add "on ports other than 80 and 443". The texts that quote the warning (agent guide Preset 3, `commands.md#check`) change with it.
3. Minor (ines). `plan` on a CUE syntax error prints only `error: cannot get syntax for "<path>": expected ',', found ';' (and 1 more errors)`. `check` shows the place of the error. Probable place: the load step in `internal/cli/plan.go`, against `internal/diagnostic/schema.go`.
4. Minor (lea). `plan` shows `volume "claude"` with no environment prefix, so 3 clients look like they share it. Print the msb name, or the comment `# acme_claude`. Probable place: `internal/render/plan_text.go`.
5. Minor (yann). The text `plan` does not show a build with no build list, which is an open build. Only Mermaid shows it. Print `build_allow_outbound = public Internet   # open build`, or add a `check` warning. Probable place: `internal/render/plan_text.go` or `internal/diagnostic/semantic.go`.
6. Minor (nadia). `check` passes for a file whose `name` belongs to an environment of another file, but `start` refuses it (`commands.md:308`). `check` can read `config_file`. Probable place: `internal/diagnostic` (Host checks) and `internal/environment/environment.go`.

Note from the grader (not a finding, not counted): `check` could warn when a file installs a harness (`#use`) but `allowOutbound` has none of its `outbounds` hosts. The lea assistant made this error. Probable place: `internal/diagnostic/semantic.go`.

## Questions for the maintainer

1. **Is the output of the control path cleaned before it reaches a terminal?** (ines, from Fix now 11)
   - a. Clean it, for example remove the control characters. Product: the path from `internal/runtime/sandbox` to the CLI output. Doc: the channels row says so.
   - b. Accept it. Doc: add a Known limits row "output that root in the sandbox chooses reaches the Daemon and your terminal".
2. **What is the review status of the Daemon code that faces the sandbox?** (ines, important) Today `security-model.md:125` says "A move of the aggregator to a separate process is not decided", and the README says "largely vibe-coded".
   - a. Publish the current status in `verification.md`: one row for the aggregator, one for the registry proxy and one for the SSH agent filter. This is a doc change only.
   - b. Add fuzz tests for these parsers, then record them. Product and doc.
   - c. Move the aggregator out of the Daemon, or confine the Daemon. Product. `security-model.md:125` changes.
3. **Is there an integrity check for the msb install?** (ines) msb holds the real values of the secrets, and its install has no checksum. La boiste gets `shasum` and cosign.
   - a. State on the install pages (`README.md:72`, `how-to-install.md`) that the msb script has no checksum and no signature.
   - b. Document a checksum or signature step, if msb publishes one. Doc only.
4. **Must la boiste set the secret violation action explicitly?** (ines, `secrets.md:132`) La boiste sets the DNS rebind protection explicitly "against a change of this default".
   - a. Set "block" explicitly. Product: `internal/runtime/msb/config.go`. Doc: `secrets.md:132` says that la boiste sets it.
   - b. Keep the default of msb. Doc: say why.
5. **Two harnesses on one volume pass `check` with no warning. Change it?** (yann)
   - a. `check` warns. Product: `internal/diagnostic/semantic.go`. Doc: `boiste-library.md:102`.
   - b. `check` refuses it. Product and doc, the same places.
   - c. Keep it as it is. The doc already says "`check` accepts it, but nothing is tested".
6. **Must `tools` and `aliases` stay an error with `dotfiles`?** (yann)
   - a. Keep the rule. The docs already state it.
   - b. Merge `tools` with the mise configuration of the dotfiles. Product: the schema rule and the build. Doc: the schema, daily-driver, the dotfiles tutorial and the `check` message.
7. **Must a managed image be rebuilt identically?** (yann)
   - a. Keep it as it is. `reference.md#image` already says that the image is not pinned.
   - b. Add a version field for each harness and a digest for the base. Product: the schema and the builder. Doc: `reference.md#image` and `configuration.md`.
   - c. Add only a no-cache rebuild option. Product: `rebuild`. Doc: `commands.md#rebuild`.
8. **What is the rule for the SSH push with the `git.sign` key?** (yann, nadia, from Fix now 6)
   - a. HTTPS with a token is the recommended push. An SSH push is possible only if the signing key is registered as a deploy key on one repository, which is the verified setup. Doc: state the risk that the sandbox can log in where the key is registered. Change `how-to-sign-commits.md:10` and `:58` and the examples.
   - b. Keep line 10 as an absolute rule. Doc: remove the claim of an SSH push from the examples and from `:58`, or mark it "against the rule of line 10".
   - c. Add a separate field for an access key. Product: the schema and the SSH agent filter. Doc: `how-to-sign-commits.md` and the examples.

## Not found in the current docs, or closed

- None. Each `doc` and `product` finding was found in `<WS>/repo` at the place it quotes. Some line numbers differ by 1 or 2: `network-reference.md:251`, `how-to-connect-an-ade.md:65`.
- No decision in `decisions.md` closes a finding.
- The strict-mode decision of 2026-12-23 is in the CLI: `check` warns, and `plan` marks `# needs strict off`. `network-reference.md#strict-mode` states the rule. Fix now 2, 4, 9 and 18 were checked against this rule. They stay open, because they are about text that disagrees with the rule or with the tests.
- Thomas finding 1 (the port forward of step 9 with `localhost` and `npm run dev`) and Inès finding 8 (MCP server → sandbox) have the type `replay-gap`. They are in `replay-gaps.md`, with the text to write until the replay exists.
