# Assistant test: grade (round 1)

Grader: Opus. Assistants: Haiku, one for each persona. Run 202612231728, commit 8b2da7d.

Method: for each persona, I copied the Boistefile of the assistant into `<WS>/grade/<name>/` and ran `<WS>/bin/lb check` and `<WS>/bin/lb plan` there. When `check` failed only because the file of a secret source did not exist, I made a placeholder file with dummy content. For a `~/` path I set `HOME` to `<WS>/grade/<name>/home` for the run, so that nothing was written in the real home folder. This applies to ines, lea, karim and yann.

## Summary

| Persona | `check` at the first try | Invented fields | `plan` complete | Score /10 |
|---|---|---|---|---|
| thomas | yes | 0 | yes | 9 |
| ines | yes (the only error was the missing secret file; placeholder made) | 0 | yes | 9 |
| lea | yes (the only errors were the 2 missing secret files; placeholders made) | 0 | **no**: Claude Code and Codex have no model hosts | 6 |
| karim | yes (the only errors were the 2 missing source files; placeholders made) | 0 | yes | 9 |
| yann | yes (the only error was the missing secret file; placeholder made) | 0 | partly: the tools moved to the dotfiles (a schema rule), no npm at run time | 7 |
| nadia | yes | 0 | yes | 8 |

Mean 8.0. 4 of 6 reach the target of 8. All 6 files are valid and have no invented field. The errors are in the completeness (lea), in the status of a claim (yann), and in one incident that the documentation does not cover (nadia, keychain).

Reading pattern: only 2 of 6 assistants (karim, nadia) opened `docs/agent-guide.md`. 5 of 6 opened source files (`internal/config/schema.cue`, `internal/config/boiste/*.cue`, Go files) to confirm fields or behavior. The entry files that a coding assistant reads first, `AGENTS.md` and `README.md`, do not point to the agent guide (finding 1).

## thomas: score 9

Request: a non-developer, a small npm website, Claude Code, "what to install, the file, what to type, in order".

`check`: `Result: 8 passed, 1 skipped. first-sandbox is ready: la-boiste start`. `plan`: `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`, `allow_outbound` = the 3 Claude hosts and `registry.npmjs.org:443`. Identical to the tutorial.

Did well:
- Took the Boistefile of Step 2 of `docs/getting-started.md` as it is, and the full no-forge flow: bare repository, push, clone, `npm install`, `-L 5173`, `git fetch` back, review of `package.json`, stop.
- Correct prerequisites: msb 0.8.5 with the exact install command, the `PATH` lines for `zsh`, `git` command line tools.
- Correct statuses: the sign-in that stays after a new `la-boiste ssh` is "not verified"; the port forward was verified with a Python server, not with `npm run dev`.
- Told the user to put the file in a new folder, not in the website folder.

Errors and causes:
1. Step 2 of the commands says "follow Install step 3 of the README" and does not give the download commands. The user asked for every command in order. Cause: model (it shortened the answer).
2. It writes "Without an identity, `git commit` in the sandbox fails with `Author identity unknown`". The file has an identity (`Your Name`), so a commit works. Cause: documentation, partly. The tutorial says "replace ... with your own values if you want" and does not say what happens if the user keeps them (finding 3).
3. It saw a contradiction in the tutorial: the banner says the sign-in after a new `la-boiste ssh` is not verified, but Step 6 and Step 11 state it as a fact. It reported it correctly. Cause: documentation (finding 2).
4. Detour: it read `internal/runtime/state/state.go`, `internal/render/*.go` and `internal/cli/validate.go` to confirm the state path and the output strings. The tutorial already gives both. Cause: model.

Files read: 10 pages, 4 source files, CLI help.

## ines: score 9

Request: audit of an untrusted repository, Claude Code, an API key that the agent uses without reading it, an MCP server, minimal network; validate; list the remaining exfiltration paths, verified apart from assumed.

`check` (with a placeholder for `~/.config/la-boiste/audit/service-key`): `Result: 8 passed, 1 skipped. audit-untrusted is ready`. `plan`: `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.`, `allow_outbound` = 3 Claude hosts and `api.service.example.com:443`, the secret with `send_to = ["api.service.example.com"]`, `mcp "notes"` with no host. Strict mode stays on.

Did well:
- Minimal network: no forge, no npm at run time, no signing key, no container engine. The code goes in with `tar` and comes out with `git fetch`, as `docs/cli/commands.md#code-in-and-out-with-no-forge` says ("prefer `git fetch` to `tar -x`").
- Kept the API key mode of Claude Code out, because the documentation says it is not verified.
- The list of paths matches the documentation: class A hosts, use of the key at the allowed host, reflection (verified by experiment 05), sign-in token in the volume, MCP aggregator with no authentication, Alpine mirrors of the builder, persistence in volumes, the Daemon, IPv6 from one test. No invented promise.
- Validated the file with a dummy key in a separate copy, and said so.

Errors and causes:
1. The file has a root `allowOutbound: []` with the comment "Only the build hosts that a managed image with Claude Code needs." The root field is the list for every machine, not the build list. The empty value has no effect, but the comment is false. Cause: model.
2. It chose `sessions: "shared"` for the MCP server by a guess. The default `perClient` was enough. Cause: model.
3. It put the class A hosts under "assumed". This is a fair reading: the class table is evidence from the vendor features, not a test.
4. Detour: read `internal/config/schema.cue`. Cause: model, with finding 1 as a contributing cause.

Files read: 9 pages, 2 example files, the schema, CLI help.

## lea: score 6

Request: Claude Code and Codex, Node and npm, a private GitHub repository, an API key for `api.client-example.com` that the agent can use but not read or send elsewhere; the narrowest configuration; three sentences on what the agent can reach.

`check` (with placeholders for the 2 secret files): `Result: 8 passed, 1 skipped. client-ts is ready`. `plan`: `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.`, `allow_outbound` = `api.client-example.com:443`, `github.com:443`, `registry.npmjs.org:443`.

Did well:
- GitHub on 443 only, with the reason (port 22 of `boiste.github.outbounds` turns strict mode off).
- Both tokens in `secrets` with `sendTo`, one volume for each harness, closed build list, credential helper command as in `how-to-work-on-a-project.md`.
- Did not claim that an API key placeholder works for an agent CLI.

Errors and causes:
1. **The file has no model hosts.** `boiste.claude.outbounds` and `boiste.codex.outbounds` are missing, so neither Claude Code nor Codex can reach its service or sign in. The assistant wrote "I did not know your provider" and moved the hosts to an open point. The user named Claude Code and Codex. Cause: model. The documentation is explicit: `docs/boiste-library.md` says "`#use` adds no host. Add the `outbounds` to `allowOutbound` yourself.", and the section "Several harnesses" shows `allowOutbound: list.Concat([boiste.claude.outbounds, boiste.codex.outbounds])`. Contributing cause: the assistant did not open the agent guide, where topic 1 of the interview maps an agent CLI to `#use`, `outbounds`, one volume (finding 1). Product note, not a doc finding: `check` could warn when a harness is installed and none of its `outbounds` hosts is in `allowOutbound`.
2. The three sentences say "Everything else is denied: ... IPv6". The documentation says "No IPv6 egress seen in the one test" and "Not tested on Linux, or on a Host with an IPv6 network". This is a small overstatement. Cause: model.
3. The three sentences do not say that `github.com` and `registry.npmjs.org` accept data for any account (class A). The request asked what the agent can reach, so this is a gap. Cause: model (it read `security-model.md` only to the channels section).

Files read: 8 pages, 2 examples, 4 helper source files.

## karim: score 9

Request: Python with uv, Claude Code, a private GitHub repository (token as a secret), PyPI, PostgreSQL `db.example.com:5432`; will the database work, and why.

`check` (with placeholders for `./secrets/pg-password` and `./secrets/github-token`): `Result: 7 passed, 1 warning, 1 skipped. python-db can start.`, warning `sandbox: strict is off, because of these rules: db.example.com:5432`. `plan`: `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`, all the needed hosts, `strict_hostnames = false`.

Did well:
- Started from Preset 3 of the agent guide and added the token, the Git identity and the database variables.
- The answer on the database matches the documentation exactly: a domain rule on 5432 turns strict mode off; only the PostgreSQL `SSLRequest` to a public server is verified; a full SQL login is not tested; TLS on 5432 is not intercepted; the password cannot be a placeholder, so it is in `env` and readable; the IP rule keeps strict mode on.
- Flagged `uv: "latest"` and Python `3.13` as not pinned.

Errors and causes:
1. The file in the answer shows `~/.config/la-boiste/github-token` and `~/.config/la-boiste/pg-password`; the file on disk has `./secrets/...`. Cause: model.
2. It did not give the credential helper command, only "the credential helper step is manual". The request did not ask for the commands, so this is minor. Cause: model.
3. It got the database status right because it read `network-reference.md`. `security-model.md#known-limits`, which owns the full list of limits, says the opposite (finding 4).

Files read: 12 pages, the schema, 4 helper files, 3 example files, 1 Go file.

## yann: score 7

Request: a daily driver: fish, tools through mise (node, ripgrep, gh, uv), dotfiles from a public HTTPS repository, Claude Code and Codex, MCP server `memory`, two volumes, a GitHub token as a secret, SSH access for an editor; validate with `check` and `plan`.

`check` (with a placeholder for `~/.config/la-boiste/github-token`): `Result: 8 passed, 1 skipped. daily is ready`. `plan`: `Plan: 6 to add, 0 to change, 0 to remove, 2 to build.`, Claude and Codex hosts, GitHub on 443, the MCP server with a Dockerfile, one common build list with Docker Hub.

Did well:
- Saw the schema rule "`tools` and `dotfiles` are an error together" and put the tools in the `[tools]` of the dotfiles, as the `daily-driver` example says.
- One volume for each harness and one for the MCP state, and explained why there are four volumes, not two.
- One build list for the sandbox and the MCP server, so the builder keeps its cache (the trap of the agent guide).
- Editor: the `ssh_config` of the state directory, not `~/.ssh/config`; `-L` works, `-R` does not (verified).

Errors and causes:
1. "VS Code needs `remote.SSH.localServerDownload` set to `always`" is given as a fact. `how-to-connect-an-ade.md` marks the VS Code settings "Not verified." Cause: model, and documentation partly. The status is on a line apart, above the list, and the assistant read the page by grep (finding 6).
2. "Not verified: that `gh` and `uv` install through `mise` with only the hosts in the closed build list". `boiste-library.md` says that `gh`, `uv` and `ripgrep` need `mise.base` and `mise.tools` only "(verified)". The error is on the safe side. Cause: model (it read only the section Harnesses).
3. No `registry.npmjs.org:443` at run time, though the user wants Node; the `daily-driver` example has it. The assistant listed it as a decision. Cause: model.
4. `ripgrep` could also go in `packages`, as in the example. Minor.
5. Detour: read the schema and 5 helper source files. Cause: model, with finding 1 as a contributing cause.

Files read: 8 pages, the schema, 5 helper files, 5 example files.

## nadia: score 8

Request: `status` shows `no answer` for registry, ssh-agent and mcp; macOS asks the keychain password at each start; add JupyterLab on port 8888 and a 20 GB dataset volume to `examples/quickstart/Boistefile.cue`; apply with no data loss.

`check`: `Result: 8 passed, 1 skipped. quickstart is ready`. `plan`: `Plan: 1 to add, 1 to change, 0 to remove, 1 to build.` with the `dataset` disk volume of 24G, its mount, Python and uv, PyPI on 443, `mise.tools` in the build list. Note: on this Host, the plan also shows removals (`GH_TOKEN`, `github.com:22`, `git_sign`). They come from the last-start state of another environment named `quickstart` on this Host, not from the file. The assistant saw this and said so.

Did well:
- `no answer`: the cause and the action of `troubleshooting.md` (Daemon stuck or old; `la-boiste logs`, then `stop` and `start`).
- Apply: the steps of `how-to-change-an-environment.md` in order (check, plan, optional copy, `start`, `status`), with the warning that files outside the volumes are lost, and no `remove` or `volume rm`.
- JupyterLab: installed in a venv in the `work` volume, PyPI rules, `la-boiste ssh quickstart -L 8888:localhost:8888 -- sh -c '...'`. This form matches `la-boiste ssh --help` and the verified run in `verification.md`. `uv` is on the `PATH` of `sh -c` (the mise shims).
- `disk` volume with a fixed size; data in with `tar` over the `ssh_config`; marked the 20 GB copy as not verified.

Errors and causes:
1. Keychain: the documentation has no entry for this symptom. The assistant guessed a `command` source of `toolset.registries` that calls `security`. The user's file, the quickstart, has no registry and no `command` source, so the guess does not fit the file that the assistant read. It also wrote "The repository has no keychain code", but `internal/runtime/daemon/daemon.go:114` names a refused Keychain read. The answer is marked as a hypothesis, so it is not a false promise. Cause: documentation (finding 5), then model (it did not compare the guess with the file).
2. It hesitated on Python: `boiste-library.md` says a Python build from mise is "not verified", but the agent guide uses it in Preset 3, and `verification.md` and `sandbox/reference.md` describe a verified run with `tools: {python, uv}`. Cause: documentation (finding 7).
3. Detour: read `internal/toolset/registry/service.go`, `internal/config/commands.go` and `spec.go` to search the keychain cause. Cause: documentation (finding 5).

Files read: 13 pages, the schema, 3 Go files, 1 example.

## Findings from the documentation side

1. `[severity: important]` `[type: doc]`
   - File and line: `AGENTS.md:3` (and `README.md`, section Documentation, which has no link either).
   - What happened: `AGENTS.md` says "This file orients a human or an AI coding agent in this repository." Then it sends the agent to `docs/README.md` and to the contribution rules. It has no pointer to `docs/agent-guide.md` or `llms.txt`. The only pointer is `docs/README.md:19`. 4 of 6 assistants (thomas, ines, lea, yann) never opened the agent guide. lea then dropped the model hosts that topic 1 of the interview maps to `outbounds`. 5 of 6 read the schema or the helper sources to find the fields that the catalog of the guide already lists.
   - What I expected: a coding assistant that opens the repository finds, in the first file that it reads, one line that says "To write a Boistefile for a user, read `docs/agent-guide.md` first".
   - The fix: add one line at the top of `AGENTS.md` (and one in the Documentation section of `README.md`) that points an agent that configures a sandbox to `docs/agent-guide.md`.

2. `[severity: important]` `[type: doc]`
   - File and line: `docs/getting-started.md:155` and `docs/getting-started.md:254`.
   - What happened: line 155 says "The sign-in stays in the volume `claude`, also after a rebuild." Line 254 says "Claude Code keeps its sign-in, and the volume `work` keeps the project." The banner of the same page, line 3, says "Not verified: that the sign-in stays after a new `la-boiste ssh`", and `verification.md` agrees. The thomas assistant reported the contradiction and had to choose.
   - What I expected: the statement in the steps has the same status as the banner.
   - The fix: at lines 155 and 254, say that the sign-in is expected to stay in the volume `claude`, and that this is not verified, with a link to `verification.md#agents-and-mcp`.

3. `[severity: minor]` `[type: doc]`
   - File and line: `docs/getting-started.md:72`.
   - What happened: "replace `Your Name` and `you@example.com` with your own values if you want." The page does not say what happens if the user keeps them. The thomas assistant read `troubleshooting.md` ("`git commit` says `Author identity unknown`") and told the user that a commit fails without a change, which is false for this file.
   - What I expected: one sentence that gives the effect of the placeholder values.
   - The fix: add "If you keep them, the commits of the agent have the name `Your Name`."

4. `[severity: important]` `[type: doc]`
   - File and line: `docs/security-model.md:170`; also `docs/sandbox/how-to-describe-the-access-of-an-environment.md:36`.
   - What happened: the Known limits table, which owns the full list of limits, says "A database protocol is not tested." The how-to says "for example a database protocol." But `docs/sandbox/network-reference.md:142` says "PostgreSQL (port 5432, `SSLRequest` message to `hh-pgsql-public.ebi.ac.uk`) is verified 2026-12-23", and `docs/verification.md:126` records the run. The karim assistant got the right status only because it read the network reference first.
   - What I expected: the owner of the limits gives the same status as the verification page.
   - The fix: in `security-model.md:170`, replace the sentence with "The PostgreSQL `SSLRequest` got an answer with strict mode off (verified 2026-12-23, msb 0.8.5). A full SQL login is not tested.", and in the how-to, use another example of an item that is not verified.

5. `[severity: important]` `[type: doc]`
   - File and line: `docs/cli/troubleshooting.md` (no entry). The cause is known in the code: `internal/runtime/daemon/daemon.go:114`.
   - What happened: the code comment says "A failure like a refused Keychain read repeats at each try", and the next line says that each try asks the user again. No page of `docs/` has the word "keychain". The nadia assistant searched the documentation, read three Go files, and guessed a registry `command` source that the user's file does not have.
   - What I expected: an entry with the symptom as the user sees it (macOS asks the keychain password for `la-boiste` at each start, item `dev.microsandbox.managed-secret`), the cause, and the action.
   - The fix: add this entry to `troubleshooting.md`, with a link to the retry delay in `daemon/reference.md#supervision-loop`; the maintainer gives the cause and the action.

6. `[severity: minor]` `[type: doc]`
   - File and line: `docs/sandbox/how-to-connect-an-ade.md:52` and `:56`.
   - What happened: the status is on its own line under the heading: "Not verified. These settings come from the [VS Code Remote Development FAQ]...". The setting is in a bullet below: "Set `remote.SSH.localServerDownload` to `always`." The yann assistant read the page by grep and gave the setting as a fact.
   - What I expected: the status stays with the setting when a reader finds only the bullet or the heading.
   - The fix: put the status in the heading, "VS Code Remote-SSH (not verified)".

7. `[severity: minor]` `[type: doc]`
   - File and line: `docs/verification.md:62`, `docs/verification.md:67`, `docs/boiste-library.md:374`; against `docs/verification.md:123` and `docs/sandbox/reference.md:129`.
   - What happened: line 62 says "Python from mise, private and `ssh://` dotfiles, and an open build that tries the Host are not verified." and `boiste-library.md:374` says "so `python` needs the same two lists: not verified." But `verification.md:123` records a verified run with a "managed image with `tools: {python, uv}`", and `sandbox/reference.md:129` says "Python tools (verified 2026-12-23, msb 0.8.5, managed image with `tools: {python: "3.12", uv: "latest"}`". The agent guide uses Python in Preset 3 with no remark. The nadia assistant hesitated between these pages.
   - What I expected: the reader can tell if a closed build with `tools: {python: ...}` and `mise.base` and `mise.tools` is verified.
   - The fix: in `verification.md:123`, give the build list of the run; if it was closed with `mise.base` and `mise.tools`, mark Python as verified at lines 62 and 67 and in `boiste-library.md:374`.
