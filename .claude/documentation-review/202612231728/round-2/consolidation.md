# Consolidation of run 202612231728, round 2

## Summary

Most of the 25 Fix now items of round 1 are in the clean copy. The blocker is gone: the keychain entry exists, and nadia found each error message in under a minute with Ctrl-F. The count of blocker and important `doc` findings went from 21 to 18. Three themes remain:

- Facts that are not where the reader acts. The keychain prompt is not in the start steps. The build cache and the update order are not in the README Update section. The rule "`tools` needs `boiste.mise.tools`" is not in the `tools` row. A method to copy data is not where the docs say "copy the data".
- Stale or opposite statements. The violation action (`security-model.md:147`) and the signing key rule (`security-model.md:73`, `how-to-sign-commits.md:77`) do not state the decisions of 2026-12-23.
- Length and repetition. Round-1 Fix now 14 was not done: `security-model.md` has 5,476 words, two lists of limits and no section list. Each security persona went over its budget again: ines 138/60 min, yann 97/50, karim 66/45, lea 64/40, thomas 46/30.

`replays/` is still empty, so all of stage B is unverified. No stop condition is true.

## Scores

| Persona | Doc score | Goal | Ease | Clarity | Time | Product confidence | Assistant | Last round doc score |
|---|---|---|---|---|---|---|---|---|
| thomas | 8 | 9 | 8 | 8 | 7 | 6 | 9 | 8 |
| ines | 6 | 5 | 7 | 6 | 3 | 4 | 9 | 6 |
| lea | 6 | 6 | 7 | 7 | 5 | 6 | 7 | 7 |
| karim | 7 | 6 | 7 | 8 | 5 | 6 | 9 | 6 |
| yann | 7 | 9 | 8 | 7 | 5 | 5 | 8 | 7 |
| nadia | 7 | 7 | 7 | 7 | 6 | 6 | 6 | 6 |

The doc scores changed by 1 point or less (lea -1, karim +1, nadia +1). This is noise. The mean of the assistant scores stays at 8.0:

- lea went from 6 to 7: the model hosts are now in its file.
- yann went from 7 to 8.
- nadia went from 8 to 6. This drop is real. The cause is in the docs: the rule "a closed build with `tools` needs `boiste.mise.tools`" is not in the pages that her assistant read (Fix now 8).

Product confidence went from 6, 5, 5, 5, 5, 5 to 6, 4, 6, 6, 5, 6. ines went down because of what she found. The three Daemon parts that read sandbox data are not reviewed, no test tries an escape, and the builder is shared.

## Counts of findings (after merge)

| Type | Blocker | Important | Minor | Last round (blocker + important) |
|---|---|---|---|---|
| doc | 0 | 18 | 46 | 21 (1 blocker, 20 important; doc total 55) |
| product | 0 | 0 | 3 | 2 |
| maintainer-decision | 0 | 2 | 2 | 1 |
| replay-gap | 0 | 8 | 5 | 7 |

How the counts were made:

- A merged finding is one fact in one place. One fix can cover several places.
- The assistant grade counts as one reader, apart from the persona.
- Closed findings are not counted (see the last section). They are:
  - 3 decisions: the README review status, the image pins, and the no-cache rebuild.
  - 1 point in the grade notes: `block` against `block and log`.
- The 46 minor `doc` findings are the 5 minor items of Fix now and the 41 items of Backlog.

Progress measure: 21 → 18 blocker and important `doc` findings.

- The blocker is fixed.
- Most important items of round 1 are fixed: the rule with no port, the database status, Python, the SSH push entry, the full-disk entry, the TLS path, the README limits, the placeholder check, and `AGENTS.md`.
- Some items came back in a new form, for example Fix now 14 of round 1 (the security text) and backlog 27 (a tool from PyPI). Others are new, because the docs and the protocol changed. For example, the stage A of nadia now asks for a tool.

These round-1 backlog items are still open, and personas saw them again:

- 18: `schema.cue:299`
- 19: Orca volumes
- 20: `gh` and `api.github.com`
- 21: mise `@latest`
- 24: `cue vet`
- 27: a tool from PyPI. It is now Fix now 7.
- 29: remote forwarding. It now has 2 sources, see Fix now 19.

The two important product items of round 1 are still in the code, and nobody raised them again this round:

- `plan` says `will be updated in-place` for a sandbox that `start` makes again (`internal/render/plan_text.go:323`).
- The strict-off warning of `check` does not say "on ports other than 80 and 443" (`internal/diagnostic/semantic.go:142`). Karim saw the old text in his `check` output.

Stop rule:

1. False. No doc score is 9 or more. The assistant scores of lea (7) and nadia (6) are below 8.
2. False. 18 important `doc` findings remain.
3. False. `rounds.md` gives 21 → 18 for this run, which is a decrease.

## Context check

All 6 personas answered "yes" to question 1. The round-1 advice was not applied: the personas still ran with the project instructions and the auto-memory in their context. Notes from the coordinator session also reached the personas and one Haiku assistant this round.

- thomas: "coordinator background that names a macOS keychain prompt (`dev.microsandbox.managed-secret`) at `start`. [...] treat the findability of F1 as possibly helped by that context."
- ines: "Two topics in those notes are also findings in this report: the secret violation action (F1) and the rule for the signing key (F2). [...] treat these two findings as not fully independent."
- lea: "(a) my search for "keychain" (finding 4) was primed by these notes [...] (b) [...] my attention to it can have been primed."
- karim: "One finding (F7, where msb keeps the real value of a secret) could be primed by them. I mark it, and the orchestrator can drop it."
- yann: "a note named a retry delay. When I read the mcp-servers example I searched the Daemon reference for it. I found no contradiction and report none."
- nadia: "Some of those notes are about incident 1 (the keychain prompt after a recompile) and incident 3 [...]. I found the troubleshooting entries with Ctrl-F on the exact message".
- Grader: the lea assistant (Haiku) wrote "the product decision in the coordinator's round-2 answers is to set `block` explicitly". The coordinator background reached the assistant test.

Question 2 (read outside `<WS>`):

- karim read `~/Library/Application Support/rtk/tee/1798048487_grep_0_cli_commands_md.log`. It is the overflow log of his own `grep '^#'` on `commands.md`.
- nadia wrote `/tmp/nadia_token_section.txt` by error, then removed it.
- The other personas: no.

Consequence:

- Each primed finding is in the clean copy at the place that it quotes, so it stays.
- The findability and time data of the keychain, the violation action, the signing key and karim F7 can be optimistic.
- For round 3, run the personas and the assistants with no project instructions, no auto-memory and no coordinator background.

The round-1 artefact is gone. Nadia's `plan` showed `4 to add`, so the state directory of the Host no longer leaks into the plan.

## Fix now

1. **Important. The start steps do not tell the reader about the keychain prompt.**
   - Personas: thomas, lea, nadia.
   - Where:
     - `docs/getting-started.md:129`: "`start` shows the changes and asks `Validate N change(s) and 1 build(s)? [y/N]`. Answer `y`."
     - `README.md:139`: "Run `la-boiste start`, read the changes, and answer `y`. The first build takes some minutes."
     - The only place is `docs/cli/troubleshooting.md:67-72`.
   - Problem:
     - Nadia clicked **Allow** 14 days ago, because no page told her to click **Always Allow**. This is the cause of her incident 1.
     - Thomas saw "an unexplained password dialog in the middle of the tutorial".
     - Lea asks what the item `dev.microsandbox.managed-secret` holds, so that a careful user can decide.
   - Fix:
     - Add one sentence to step 5 of the tutorial and to step 4 of the Quick start: "macOS asks for the keychain password for `dev.microsandbox.managed-secret`: click **Always Allow** (see [troubleshooting](...#macos-asks-for-the-keychain-password-at-each-start))."
     - The troubleshooting entry stays the owner. It says what the item holds, or "not known".
   - Input needed: the maintainer says what the item holds.
   - Conflict: the README has 1,494 words, and its limit is 1,500. Fix now 1, 4 and 13 add about 35 words. Take them from the token sentence of the In short (Backlog 3) and from the list of the Status section, which repeats `verification.md`.
   - Replay: `start-keychain-prompt`.
2. **Important. Two pages give opposite statements about the violation action.**
   - Personas: ines, lea. Karim checked the code.
   - Where:
     - `docs/security-model.md:147`: "On a refused secret, la boiste keeps the default of msb, which is not guaranteed."
     - Against `docs/sandbox/secrets.md:132`: "La boiste sets block and log, the default of msb 0.8.5, so that a new version of msb cannot change it."
     - The code is `internal/runtime/msb/config.go:234`, `SecretViolationAction: ms.ViolationActionBlockAndLog`.
   - Decision of 2026-12-23 (secret violation action): `secrets.md` states it, but `security-model.md` does not.
   - Fix: state the decision of 2026-12-23 in `security-model.md:147`: "On a refused secret, la boiste sets block and log explicitly (see [Secrets reference](sandbox/secrets.md#limits))." If you do Fix now 10, this bullet goes into the Known limits row "Secret placeholders".
3. **Important. Two places still forbid what the push rule allows.**
   - Persona: ines.
   - Where:
     - `docs/security-model.md:73`: "Use a key that signs only: do not register it as an access key on a forge."
     - `docs/sandbox/how-to-sign-commits.md:77`: "Never use a key that is registered as an access key".
     - Against `how-to-sign-commits.md:10` ("Register it as an access key [...] only if you want to push over SSH") and `:58` ("You must register this key on the forge").
   - Decision of 2026-12-23 (push): its consequence says "Remove the absolute 'do not register it as an access key'". `:10` and `:58` follow it. `:73` and `:77` do not.
   - Fix: state the decision of 2026-12-23 in the two places.
     - `security-model.md:73`: "Register this key only where the agent must push over SSH. HTTPS with a token is the recommended push. See [Push the commit](sandbox/how-to-sign-commits.md#push-the-commit)."
     - `how-to-sign-commits.md:77`: "Never use a key that you use for other access, for example your personal key."
     - `#push-the-commit` stays the owner of the rule.
4. **Important. The README says that `rebuild` builds the image again, but the cache can keep the old agent CLIs.**
   - Personas: yann, nadia.
   - Where:
     - `README.md:183`: "**The image.** The agent CLIs are not pinned. `la-boiste rebuild` builds the image again."
     - Against `docs/sandbox/reference.md:48`: "So a `rebuild` can keep an older version of an agent CLI. La boiste has no option to build with no cache."
   - Problem: a reader of the Update section thinks that `rebuild` gets the new Claude Code.
   - Fix:
     - In the "Build cache" row of `reference.md#image` (the owner), give the action of today: "To get the newest agent CLIs, remove the builder with `msb remove --force lb-builder`, then run `rebuild`. The layer cache is lost (see [Builder](#builder)). Not verified: that this gives the newest version."
     - In `README.md:183`, write: "The agent CLIs are not pinned, and `rebuild` can keep a cached version: see [Build cache](docs/sandbox/reference.md#image)."
   - Decision of 2026-12-23 (pin versions): this decision replaces the action later. A new version in the field changes the install step.
   - Replay: `rebuild-agent-cli-cache`.
5. **Important. No page gives the order when a new CLI and a new msb are both out.**
   - Persona: nadia.
   - Where:
     - `README.md:179-182`: "install a version of [Compatibility](#compatibility)".
     - `docs/cli/how-to-install.md:106-119`, "Update msb".
     - `docs/cli/how-to-change-an-environment.md#apply-a-change-after-an-update-of-the-cli`.
   - Problem: no page says if a new 0.8.x, which is "Targeted, not tested", counts. Nadia put the order together from 3 pages.
   - Fix: in `how-to-install.md#update-msb` (the owner of the install variants):
     - Add the rule: "Install an msb version only when the Compatibility table of your release of la boiste lists it as tested."
     - Add the order for both: stop the environments and `lb-builder`, then msb, then the CLI, then **Always Allow** at the keychain prompt, then `check`, `plan` and `rebuild`.
     - `README.md#update` links it in one line.
   - Conflict: nadia asks for the list in the README. The README limit sends the list to the how-to, and the README links it.
   - See Question 4.
   - Replays: `update-msb-0.8.x`, `update-cli-running-env`.
6. **Important. Six places say "copy the data", and none gives a method or a link.**
   - Personas: nadia, assistant (nadia).
   - Where:
     - `docs/cli/how-to-change-an-environment.md:9` ("Copy anything that you need"), `:31` and `:70`
     - `docs/cli/troubleshooting.md:198`
     - `docs/sandbox/reference.md:174`
     - `docs/cli/how-to-install.md:119`
     - The only method, `tar` over the `ssh_config`, is in `docs/cli/commands.md:543` "#### Code in and out with no forge". The title of that section is about code.
   - Problem: the nadia assistant wrote "the docs I read do not say how to copy 20 GB into the new `dataset` volume". A `disk` volume has no folder on the Host, so this copy is the only way in or out.
   - Fix:
     - Rename the section "Files and code in and out with no forge". Keep the anchor, or update its links.
     - Add the example of a volume: `ssh -F <state directory>/ssh_config <name> 'tar -c -C ~/data .' | tar -x -C <empty folder>`. Add one sentence: the copy needs the same free space on the Host.
     - Link the section from the 6 places.
     - In `how-to-change-an-environment.md:9`, add: "Or move the files into a declared volume (`mv` in the sandbox) before the change."
   - Replay: `copy-volume-data-tar`.
7. **Important. No page says how to name a tool that is not in the mise registry, for example JupyterLab.**
   - Persona: nadia. This is backlog 27 of round 1, raised again.
   - Where:
     - `docs/sandbox/reference.md:47` (the `tools` row).
     - `docs/README.md`: the How-to list has no "add a tool".
     - A search for `pipx` or `jupyter` in `docs/` and `examples/` finds nothing.
   - Problem: nadia guessed `"pipx:jupyterlab"` and the build hosts. `check` accepts any key, so an error shows only at the build.
   - Fix:
     - In the `tools` row of `reference.md#image` (the owner), add: a key is a mise tool name, with an optional backend prefix, for example `"pipx:jupyterlab"`; `check` does not check the names; a tool from PyPI needs `pypi.org:443` and `files.pythonhosted.org:443` in the build list (not verified).
     - Add a short section "Add a tool to the image" to `how-to-change-an-environment.md`: edit `tools`, add the build hosts, then `check`, `plan` and `start`. It links the row.
   - Conflict: nadia asks for a new how-to page. One section in the existing how-to is enough. The facts stay in the reference.
   - Same row as Fix now 8: do both together.
   - Replay: `start-python-jupyterlab-closed-build`.
8. **Important. The `tools` row and the quickstart file do not say that a closed build with `tools` needs `boiste.mise.tools`.**
   - Source: assistant (nadia). It caused the score drop from 8 to 6.
   - Where:
     - `docs/sandbox/reference.md:47`.
     - `examples/quickstart/Boistefile.cue:30-31`: "The build of the image reaches only these hosts."
     - `docs/cli/how-to-change-an-environment.md:68`, the image row of the change table.
     - The rule is only in `docs/boiste-library.md:374`, `security-model.md` and the agent guide.
   - Problem: the assistant added `tools: python` and kept `[boiste.mise.base, boiste.mise.npm]`. `check` passes, and the build is expected to fail.
   - Fix:
     - In the `tools` row, add: "A closed build with `tools` needs `boiste.mise.tools` in `build.allowOutbound` (see [mise](../boiste-library.md#mise))."
     - In the quickstart comment, add: "Add `boiste.mise.tools` if you add `tools`."
     - Example changes update the goldens.
   - Replay: `start-python-uv-closed-build`.
9. **Important. The pages where readers enter send them to `schema.cue`, not to the field catalog.**
   - Sources: assistant (all 6), karim.
   - Where:
     - `docs/configuration.md:3`: "It does not list the fields. The schema [`internal/config/schema.cue`] gives each field".
     - `examples/README.md:8`: "The schema is in [`internal/config/schema.cue`]".
     - `docs/README.md` has no "Reference" link to the field table.
   - Problem:
     - The assistants: only 1 of 6 opened `docs/agent-guide.md`, and only by grep. No assistant opened `AGENTS.md`. 5 of 6 read `schema.cue`. Four errors of this round have their answer in the guide: Node with a harness, `mise.tools`, `strict`, and one build list. The round-1 fix (`AGENTS.md:3`, `README.md:211`) had no effect.
     - Karim: he found the only field table ("Catalog fields") only through the preset link.
   - Fix:
     - At the top of `configuration.md` and in the NOTE of `examples/README.md`, add: "To write a Boistefile, read the [agent guide](agent-guide.md) first: it lists the fields, the helpers and the traps."
     - In the Reference section of `docs/README.md`, add: "Fields of a Boistefile: [Catalog fields](agent-guide.md#catalog-fields)".
     - The grader proposes a root `CLAUDE.md` with `@AGENTS.md`, because Claude Code reads `CLAUDE.md`, not `AGENTS.md`. This also changes the context of every Claude Code session of the maintainer in this repository: it is the choice of the maintainer.
   - Conflict: karim wants a table for a human, and the guide says "For an AI agent". The table stays in one place, and the link gives it a human label.
10. **Important. `security-model.md` has two lists of the same limits and no section list.**
    - Personas: ines, lea. Round-1 Fix now 14 was not done: the page went from 5,464 to 5,476 words, and `verification.md` from 6,186 to 6,150.
    - Where:
      - `docs/security-model.md:141` "Each limit below is a choice or a known gap."
      - `:164` "This is the full list of the known limits."
      - Both lists hold the secret placeholders, TLS interception, the sign-in, `env`, Git over SSH, the volumes and the MCP aggregator.
      - The In short (`:5`) has no section list.
    - Problem: the error of Fix now 2 is in the duplicate. The page is more than 2 times the page patience of lea, and the project rule asks for a section list in a page of more than 1,200 words.
    - Fix:
      - Merge "Accepted choices and limits" into "Known limits": one row for each limit. A bullet that only links becomes a row, or goes.
      - Add a "Sections:" line under the In short.
11. **Important. `network.md` says "The documented way is a database in the sandbox", and the preset uses a remote database.**
    - Persona: karim.
    - Where:
      - `docs/sandbox/network.md:56`.
      - Against `docs/agent-guide.md:193` (Preset 3, `db.example.com:5432`). `examples/README.md:26` lists that preset.
    - Problem: karim could not tell if a remote database is supported or only tolerated, so he came back to the page. The same sentence also has "the port", with no referent, and it joins `ssh -R` to the database (karim minor 2, merged here).
    - Fix: write "For a remote database, use a domain rule on its port (strict mode off, `check` warns) or an IP rule (strict mode on). A full SQL session is not tested. To need no rule, run the database in the sandbox. `ssh -R` does not work, so a service of the Host stays out of reach."
    - Do it with Fix now 12 and Backlog 38: one rewrite of "Protocols that are not HTTP".
    - Replays: `ssh-postgres-domain-rule`, `ssh-postgres-ip-rule`.
12. **Important. The non-HTTP results are given again in many places.**
    - Persona: karim. Ines and lea report the same cost on other pages.
    - Where:
      - `docs/sandbox/network.md:54` and `:56`: two paragraphs in a row with the same results.
      - `docs/sandbox/network-reference.md:52`, `:142` and `:251`.
      - `docs/technical-choices.md:127`.
      - `docs/security-model.md:170`.
    - Problem: karim lost about 5 min, and that time put stage A over budget.
    - Fix: keep the results in `network-reference.md` (the owner). Each other place gets one sentence and a link.
    - Conflict: Fix now 4 of round 1 asked these places to "use the same words" as the owner, and that made the copies. One fact has one place: replace the copies with links.
13. **Important. The README does not say that msb and the hypervisor are trusted with no escape test.**
    - Persona: ines.
    - Where:
      - `README.md:149`: "**Your files.** The MicroVM has its own kernel. It sees only its volumes and the Host files that you mount."
      - The facts are in `docs/security-model.md:41-43` ("no test tries an escape") and `:50` (msb sees the HTTPS traffic in clear text).
    - Fix: add one clause to the bullet: "msb and the hypervisor are trusted, and no test tries an escape (see [The MicroVM boundary](docs/security-model.md#the-microvm-boundary))."
    - Conflict: ines asks for a new bullet. The README limit allows one clause (see Fix now 1).
14. **Important. The how-to "what can the agent reach" has one example only, with no secret and no forge.**
    - Persona: lea.
    - Where: `docs/sandbox/how-to-describe-the-access-of-an-environment.md:3` ("This page holds no fact of its own"). Its example is the tutorial file.
    - Problem: lea read 5 pages, about 13,000 words, for a file with 2 harnesses, a token and an API key. She went over her budget.
    - Fix: add a second example result in "Check the result" for `claude` and `codex`, `GH_TOKEN` and one API key. Give its rows: the hosts and their classes, the channels ("none"), each key and its hosts, the readable tokens, and the items that are not verified.
    - Conflict: the page holds no fact. A worked result is not a new fact: each row links its owner.
    - Do it with Backlog 7 (the step for the volumes).
15. **Important. Tutorial step 10 checks out the branch of the agent before the reader reads it.**
    - Persona: thomas.
    - Where:
      - `docs/getting-started.md:242`: "In GitHub Desktop, select the branch `agent-work` in **Current Branch**, and read each change in **History**."
      - `:244` names only `package.json`.
      - The list of the files that run code is in `docs/security-model.md:95`: `.vscode/tasks.json`, `.envrc`, the configuration of mise.
    - Fix:
      - Read first, with `git log -p main..agent-work` or the branch compare view of GitHub Desktop, then select the branch.
      - In `:244`, name `.vscode/`, `.envrc` and the mise files next to `package.json`, and link `security-model.md#volumes-and-host-files` (the owner of the list).
      - The tutorial keeps one sentence.
16. **Important. The agent guide has no Node and npm row for the run time.**
    - Persona: thomas.
    - Where:
      - `docs/agent-guide.md:117`: `boiste.mise.npm` is "build list when the image installs an agent CLI".
      - The Infer table (`:54`) has a "Python, uv" row for the sandbox, and no "Node, npm" row.
      - `llms.txt` does not list the tutorial.
    - Problem: an assistant can leave `registry.npmjs.org` out of `sandbox.allowOutbound`, and `npm install` then fails. This is a prediction: the thomas assistant followed the tutorial and got 9.
    - Fix:
      - Add an Infer row "Node, npm: `boiste.mise.npm` in `sandbox.allowOutbound` for `npm install`".
      - In `llms.txt`, list `docs/getting-started.md` as the path for a beginner with no forge.
17. **Important. No page says which startup files the managed image writes for each shell.**
    - Persona: yann.
    - Where:
      - `docs/verification.md:181`: "Dotfiles that replace the fish configuration. | Not verified".
      - `docs/sandbox/reference.md#image` has no row for the shell startup.
    - Problem: yann cannot tell if a `config.fish` from the `[dotfiles]` section of mise replaces the mise activation and the hand-over to the login shell. This is the core of his scenario.
    - Fix: add a row "Shell startup" to `reference.md#image`. For each `shell`, give the paths that the image writes, and say if a dotfile in `~/.config/fish` (or `~/.zshrc`) replaces them.
    - Input needed: the paths, from `internal/image/gen.go`.
    - Replays: `start-daily-driver-fish-dotfiles`, `ssh-fish-dotfiles-startup`.
18. **Important. The secrets reference offers a "shaped placeholder" that la boiste cannot set.**
    - Persona: lea.
    - Where:
      - `docs/sandbox/secrets.md:120` ("A shaped placeholder can pass such a check.") and `:161`.
      - Against `:101` ("La boiste sets the placeholder `LB_PH_<NAME>`") and `#Secrets` in `internal/config/schema.cue:353`, which has only `from` and `sendTo`.
    - Fix: write "msb accepts a placeholder of another shape, but la boiste always sets `LB_PH_<NAME>` and has no field for it."
    - If a field is wanted, it is a product change and a decision of the maintainer.
19. **Minor, 2 sources. One page gives two statuses for remote forwarding.**
    - Sources: ines, assistant. This is backlog 29 of round 1.
    - Where:
      - `docs/sandbox/network-reference.md:169`: "| Remote forwarding, from the sandbox to the Host | Unknown |".
      - Against `:250`: "Does not work [...] (verified 2026-12-23, msb 0.8.5)".
    - Fix: write "Does not work. See [Unknown](#unknown)."
20. **Minor, 2 sources. The 8 GB link does not answer, and the tutorial does not give the status.**
    - Sources: thomas, assistant (thomas).
    - Where:
      - `README.md:59`: "A Mac with 8 GB is not tested. See [Budget of the Host]". `reference.md:275-286` has no word about 8 GB.
      - `docs/getting-started.md:131`: "On a Mac with 8 GB of memory, close the other applications".
    - Fix:
      - Put the 8 GB advice in `reference.md#budget-of-the-host` (the owner): not tested, close the other applications during the first build, then `msb stop lb-builder`.
      - The tutorial starts its sentence with "Not tested ([Requirements](../README.md#requirements)):" and links the section.
21. **Minor, 2 personas. Step 4 after an update of the CLI can be read in two ways.**
    - Personas: yann, nadia.
    - Where: `docs/cli/how-to-change-an-environment.md:100`: "If the environment runs, run `la-boiste stop` then `la-boiste start` (or `rebuild` in step 3), so that the Daemon has the new version."
    - Fix: write "If you ran `rebuild` in step 3, the Daemon has the new version. If not, run `la-boiste stop`, then `la-boiste start`."
    - Replay: `update-cli-running-env` shows whether `rebuild` replaces the Daemon. Until then, the fix states only what the docs already say.
22. **Minor, 2 personas. The credential helper is also lost when `start` makes the sandbox again.**
    - Personas: yann, nadia.
    - Where: `docs/sandbox/how-to-work-on-a-project.md:112`: "The file `~/.gitconfig` is not in a volume, so run this command again after a rebuild."
    - Fix:
      - Write "after each `start` that rebuilds or recreates the sandbox".
      - Add yann's durable way: "Not verified: a `credential` line in the git configuration of your dotfiles."
    - Replay: `start-recreate-after-network-change`.
23. **Minor, 2 sources. The Cause line of the keychain entry does not explain a prompt at each start.**
    - Sources: nadia, assistant (nadia).
    - Where: `docs/cli/troubleshooting.md:70`: "each new binary of la boiste has a new code signature, so macOS asks again". This gives one prompt for each version. Only the Action line explains a prompt at each start. `docs/verification.md` has no row for this cause.
    - Problem: the assistant concluded "Your case is different from the docs" and invented a CDHash check.
    - Fix:
      - Write the Cause as two cases: "You clicked **Allow**, which gives one access only: a prompt at each `start`. Or this is a new binary of la boiste with a new code signature: one prompt for each version (not verified)."
      - Add a row to `verification.md`: "Not verified. To verify: install two builds and start each two times."
    - Decision of 2026-12-23 (keychain): the cause stays "not verified", as decided.

## Backlog

Minor `doc` findings that one reader saw:

1. thomas. `docs/getting-started.md:38` and `:76`: "Before you paste, replace" gives no way to edit before the paste, and TextEdit changes `"` into curly quotes. Write: "Paste the block, then run `open -e Boistefile.cue`, turn off **Edit > Substitutions > Smart Quotes**, and change the name and the email." `check` already gives a clear message.
2. thomas. `docs/getting-started.md:3` and `:129`: "about 30 minutes, plus some minutes". The active time was about 46 min. Give "about 45 minutes the first time", and the build wait from [Measures](sandbox/reference.md#measures).
3. thomas. `README.md:30`: "the real value stays on the Host, unless the declared host sends the header back". `:22` has "ADE" with no expansion. Write it in plain words, and keep the exception, which lea asked for in round 1: "Tokens that you give stay on your Mac, with limits (see [What stays open](#what-stays-open))." Link "ADE" to the glossary. This also gives the words that Fix now 1, 4 and 13 need.
4. thomas. `docs/getting-started.md:248`: "In the sandbox, run `exit`." Step 9 left a second window. Write: "In each terminal window of the sandbox, stop the server with Ctrl-C, then run `exit`."
5. ines. `docs/security-model.md:111` and `docs/cli/commands.md:334`: "there is no `--yes`". Against `commands.md:632`: "`-y` (`--yes`) does not ask" (`volume rm`, `volume prune`). Write "no `--yes` for `start`, `build` and `rebuild`".
6. ines. `docs/sandbox/network-reference.md:43`: "On when the configuration declares at least one domain." `examples/mcp-servers/README.md:29` says the same. The code turns it on when `len(net.Allow) > 0` (`internal/runtime/sandbox/sandbox.go:126`, `internal/toolset/mcp/vm.go:154`), so also for an IP rule. Write "On when the allow list has at least one rule."
7. ines. `docs/sandbox/how-to-describe-the-access-of-an-environment.md:3`: the 4 items leave out the volumes and the Host files. Add a step: "Read the `mounts` of the plan. Each `dir` volume is a Host folder that keeps files for the next sessions (see Volumes and Host files)." Do it with Fix now 14.
8. ines. `docs/security-model.md:181`: "Output that root in the sandbox chooses reaches the Daemon and your terminal." It does not say what that means. Add "for example terminal escape sequences". The row is the decided text (decision of 2026-12-23, control path), and this adds an example. It does not change the decision.
9. ines. `examples/mcp-servers/README.md:7`: "A server sees neither the agent nor the other servers." No row verifies the server-to-server case. Write "Not verified" for the second half, or add the row.
10. ines. `docs/verification.md:164-166`: the Statement column says "The maintainer reviewed the MCP aggregator line by line". The Page column points to `security-model.md#the-mcp-aggregator`, also for the registry proxy and the SSH agent filter. Write the statement as a subject ("Line-by-line review of the MCP aggregator"), and point to the right pages.
11. ines. `docs/sandbox/network-reference.md:92`: "Another name that shares an address with the domain [...] passes too". Against `:112`: "A shared address on another port, with a real domain, is not known". Add "(follows from the test of the resolved address; not seen with a real shared domain)".
12. ines. `examples/mcp-servers/Boistefile.cue:16`: the root `allowOutbound: ["otel.example.com:4318"]` turns strict mode off for every machine, and the sandbox list has `"github.com"`. A copy for a minimal network keeps both. Add "Remove this rule for a minimal network", or move the rule to one server.
13. ines. No page gives a pattern to run the tests of a repository with a minimal network. Add a short pattern to `how-to-allow-a-domain.md`: install the dependencies in the image build (closed list), and keep the registry out of the sandbox list. Mark it "not verified".
14. lea. `docs/security-model.md:55`: "It has one vsock channel to the Daemon." For a file with no Daemon service, no page says what the Daemon serves on this channel. Add it to the Channels section.
15. lea. `docs/verification.md` has no row for the violation action. `secrets.md:132` says "A unit test checks the setting." Add a row with the name of the test, and "reset seen with the default of msb 0.8.5".
16. karim. `docs/sandbox/network-reference.md:39`: "| Place of the filter | msb, on the Host side of the MicroVM |". No row gives the exit: the msb process, the network of the Host, the resolver. Add a row "Exit to the Internet", or "not known". This affects a Host VPN and the firewall.
17. karim. `docs/sandbox/reference.md:129`: only `uv pip install` is named. Add "`uv sync` uses the same TLS settings (not run)."
18. karim. `docs/agent-guide.md:195`: Preset 3 does not give its status. Add "Not verified: the closed build with `python`, a full SQL session."
19. karim (primed, see Context check). `docs/architecture.md:81`: "msb holds the real value on the Host." `secrets.md:113` says only where the value is not. Add one row to `secrets.md#behavior`: where msb keeps the value, or "not known".
20. karim. `docs/sandbox/reference.md:233`: "| Named volume (`dir` or `disk`) | Kept | Kept | Kept |". It has no row in `verification.md`, and the evidence is in experiment 08. Add the row.
21. yann. `examples/fish-shell/README.md:29` ("To get the tools of `mise`, call the shell") against `docs/sandbox/reference.md:131` ("Its `PATH` has the mise shims") and `daily-driver/README.md:45`. The `PATH` row (`reference.md:121`) does not list the shims folder. Fix the fish-shell README ("`fish -ic` is for the aliases only"), and add the shims folder to the row.
22. yann. `docs/sandbox/reference.md:120`: the condition of `SSH_AUTH_SOCK` is "SSH login session of `agent`". `how-to-connect-an-ade.md:101` says that with no signing key, the variable is empty. Add "and the file declares `git.sign`".
23. yann. `internal/config/schema.cue:352`: "(see "_sandboxSendToError" and "_mcpSendToError")". The fields are `sandbox: _sendToError` and `toolset: mcp: servers: (n): _sendToError` (`:99`, `:107`). Use the real names.
24. yann. `internal/config/schema.cue:299`: "SSH to a host is not verified". This is backlog 18 of round 1. Write "A dotfiles URL over SSH is not verified."
25. yann. `docs/sandbox/how-to-connect-an-ade.md:65`: "Declare a volume for the data of the Orca server and a volume for the worktrees", then one path. This is backlog 19 of round 1. Say that one volume on `/home/agent/orca` holds both, or give two paths.
26. yann. `docs/configuration.md:71`: the list of what is not pinned leaves out the builder image (`alpine:3.21`), BuildKit, the layer cache and msb. Link `sandbox/reference.md#image` and `#builder` as the full list.
27. yann. `docs/cli/how-to-install.md:87`: `mise use -g github:axnic/la-boiste@latest`. This is backlog 21 of round 1. Add the form `@v0.0.<n>`, and say that msb must still match Compatibility.
28. yann. `examples/README.md:40`: `cue vet` works only in `examples/`. This is backlog 24 of round 1. Say that outside the repository, the validator is `la-boiste check`.
29. yann. `docs/sandbox/secrets.md:89`: `sendTo: ["github.com"]` for `GH_TOKEN`. `gh` also needs `api.github.com`. This is backlog 20 of round 1. Add a comment: "Add `api.github.com` if the agent uses `gh`."
30. yann. `docs/sandbox/reference.md:131` and `examples/daily-driver/README.md:45` give only `zsh -lic`. Partly found: `docs/cli/commands.md:541` already gives `bash -lic` and `fish -lic`. The fish-shell README uses `fish -ic`, with no `-l`. Write "`<login shell> -lic`", and link `commands.md#ssh`.
31. nadia. `docs/sandbox/reference.md:228-238` ("What survives") has no column for a sandbox that `start` makes again after a change of the network, a mount or the resources. Add a column "Recreated by `start`".
32. nadia. `docs/cli/troubleshooting.md:218`: "push over HTTPS with a token". For an existing clone, the remote is `git@github.com:`. Add "For an existing clone: `git remote set-url origin https://github.com/<owner>/<project>.git`."
33. nadia. `docs/sandbox/how-to-work-on-a-project.md:77`: the example gives a whole `allowOutbound`. A copy over a changed file loses its rules. Add "Keep your own `allowOutbound`: only `secrets` and `git` are new in this block."
34. nadia. `docs/cli/troubleshooting.md:122`: the only disk entry has the heading "A build fails with an error that does not name the disk". Rename it "The disk of the Host is full, or a build fails with an error that does not name the disk".
35. nadia. `docs/sandbox/reference.md:311-316` and `docs/cli/host-integration.md:52`: the table gives no place for a `dir` volume. "msb keeps the snapshots" gives no way to see or remove them. Add rows for `dir` volumes, sandboxes and snapshots, each with its command or "no command".
36. nadia. `docs/cli/troubleshooting.md:209` with `docs/cli/commands.md:483`: a service line shows only when the file uses that service. The entry does not say so. Add "`registry` (container engine or registries), `ssh-agent` (`git.sign`), `mcp` (MCP servers)." Nadia checked the code: `internal/environment/daemon.go:65-80`.
37. nadia. `docs/cli/troubleshooting.md:209`: "run `la-boiste logs`, then `la-boiste stop` and `la-boiste start`". It does not say what to look for in the logs, or what to do if the problem comes back. Add "If it comes back, attach the files of [What to attach to a bug report](#what-to-attach-to-a-bug-report)."
38. assistant (karim). `docs/sandbox/network.md:58`: "It goes in `env`, and the agent can read it." The assistant put the password as a literal in the file. Add "Give it a source: `env: PGPASSWORD: from: file: "~/.config/la-boiste/pg-password"`." Do it with Fix now 11.
39. assistant (ines). `docs/security-model.md:197`, MCP aggregator row: "Each server reaches the hosts of its own allow list." `docs/sandbox/network.md:117` gives the union of the root list, `toolset.mcp.allowOutbound` and the list of the server. The owner of the channels must give the full rule.
40. assistant (thomas). `docs/getting-started.md:74`: "with three changes". The name changes too. Remove the count, or write "four".
41. nadia. `docs/cli/commands.md:188`: a removed resource "will be destroyed". A volume that leaves the file is kept as `undeclared` (`reference.md:170`), and a later `volume prune` removes it. Add "A volume that leaves the file is not destroyed: it becomes `undeclared` (see `volume prune`)."

## Product

1. **Minor, 2 personas (ines, yann). The `mcp` block of `plan` does not show `allow_outbound` when it is empty, `strict`, `sessions` or `transport`.**
   - Problem: ines cannot see from the plan that her server has no network, and yann cannot see `sessions: "shared"`.
   - Fix: show `allow_outbound = []` (or "none"), and `transport` and `sessions`. `docs/cli/commands.md:188` lists the attributes and changes with it.
   - Probable place: `internal/render/plan_text.go`.
2. **Minor, 2 personas (karim, yann). The Mermaid output has no strict-off mark, and the `sendTo` hosts look like rules.** This is backlog 23 of round 1.
   - Problem:
     - `db.example.com:5432` has a plain `allow` edge with no strict mark.
     - The `github.com` node lists the bare `sendTo` hosts next to the `:443` rules.
     - `docs/cli/commands.md:261` says "with the one destination that receives it", but the edge lists several hosts.
   - Fix: add the strict-off mark, and show the `sendTo` hosts only on the secret edge. Fix the words of `commands.md:261`.
   - Probable place: `internal/render/plan_diagram.go`.
3. **Minor (yann). `check` accepts two different build lists with no warning.**
   - Problem: `reference.md:32` says "Prefer one common list". A different list makes the builder again and loses its cache. The yann assistant made this error.
   - Fix: give a `check` warning when two build lists differ.
   - Probable place: `internal/diagnostic/semantic.go`.

Still open from round 1 and not counted (see Counts): `plan_text.go:323` ("updated in-place"), `semantic.go:142` (strict-off warning), and minor items 3 to 6 of round 1. These were not checked again.

## Questions for the maintainer

1. **Must the threat model say something about the shared builder?** (ines, important)
   - Where: `docs/sandbox/reference.md:14`: "| Builder | 1 for the Host, shared by all the environments | [...] | BuildKit and its layer cache |". `security-model.md:199` says only "The sandbox does not use this path. The build does."
   - Problem: a `RUN` step from the Dockerfile of an untrusted repository runs in a builder that stays on, and its layer cache serves the builds of the other environments.
   - Options:
     - a. Doc: add a Known limits row "Shared builder", status "not tested". It says what one build can do to the next builds.
     - b. Product: one builder or one cache for each environment. Doc: `reference.md#builder` and the Budget of the Host change (more memory and disk).
     - c. Doc: state why it is not a risk, with the evidence (for example, how BuildKit isolates the steps).
2. **Must the docs advise a separate macOS user account for really hostile code?** (ines, important)
   - Where: `docs/security-model.md:41`: "A defect in msb, in the hypervisor or in one of these devices can give code in the sandbox the rights of the user on the Host." No page tells the user how to limit these rights.
   - Options:
     - a. Doc: a short advice in "The MicroVM boundary": run la boiste in a macOS user account with no secrets and no SSH keys. Mark it "not tested" (msb install, keychain item).
     - b. Doc: state that this is out of scope. The Host is trusted, and the user chooses the defense in depth.
3. **Are the programs of the Host that read the volume folders a risk?** (ines, minor)
   - Where: `docs/security-model.md:95` speaks of the tools that the user runs. Spotlight, Time Machine and the antivirus also read `~/.microsandbox/volumes/`.
   - Options:
     - a. Doc: say that they read files but do not run them (to verify), and how to exclude `~/.microsandbox` from them.
     - b. Doc: state that this is out of scope (the Host is trusted).
4. **What is the path for an msb update with existing data?** (nadia, minor; see Fix now 5)
   - Where: `docs/cli/how-to-install.md:119`: "Not tested: an update of msb with existing data [...] Copy the data of a volume that you must keep". This advice does not work for 20 GB on a full disk.
   - Options:
     - a. Test it: record `update-msb-0.8.x` with volumes and the builder. Then remove "Not tested" and the copy step.
     - b. Doc: "Keep msb 0.8.5 until a release of la boiste lists the new version as tested". This goes in `how-to-install.md#update-msb`, and the README links it.
     - c. Both: b now, a before the next release.

## Not found in the current docs, or closed

Not found:

- None. Each `doc` and `product` finding was found in `<WS>/repo` at the place that it quotes. Some line numbers are off by 1: `network-reference.md:168` is `:169`, and `reference.md:15` is `:14`.
- One finding was found only in part: yann's "no page gives the fish form of `-lic`". `commands.md:541` already gives `fish -lic`, so Backlog 30 covers only the pages that leave it out.

Closed by a decision:

- ines finding 3 (`README.md:188-189`, "I reviewed a good part of the code" against the rows "no line-by-line review"). It is closed by the decision of 2026-12-23 on the review status of the Daemon code that faces the sandbox. `verification.md:164-166` states the status of each component, and the decision says "Not a finding to raise again while the status is stated". The wording of these rows stays open as Backlog 10.
- karim finding 11 (a version field for each harness and a digest for the base). It is closed by the decision of 2026-12-23 to pin versions: decided, planned. `reference.md:45` keeps "Not pinned", as the decision asks.
- yann finding 2 (`rebuild --no-cache`). It is closed by the same decision. In round 1, Question 7 offered "only a no-cache rebuild option" (option c), and the maintainer chose the version field. A new version in the field changes the install step, so the cache does not keep the old CLI. The doc part, what to do today, is Fix now 4.
- The grade note "`block` or `block and log`". It is closed by the decision of 2026-12-23 on the secret violation action. The decision gives the value "block and log, the default of msb 0.8.5". It is the same as `config.go:234` and `secrets.md:132`. Only `security-model.md:147` does not state it (Fix now 2).

Decisions that were checked and that leave the finding open:

- Keychain (2026-12-23): the troubleshooting entry exists as decided. Fix now 1 and 23 are about other places and about the wording.
- Push (2026-12-23): `how-to-sign-commits.md:10` and `:58` state it. `:77` and `security-model.md:73` do not (Fix now 3).
- Strict mode (2026-12-23): the docs state the rule. Fix now 11 and 12 are about clarity and repetition, not about the rule.
- Control path (2026-12-23): the Known limits row exists. Backlog 8 adds an example and does not change the decision.
- Two harnesses on one volume, and `tools` with `dotfiles`: no finding asks for a change. The yann assistant shared one state volume, and the grader did not count it as an error.

Assistant errors with a model cause were not counted as findings. Examples: the thomas assistant left out the push before the fetch, the ines assistant used `git fetch` to bring the code in, and the lea assistant added `tools: node`.
