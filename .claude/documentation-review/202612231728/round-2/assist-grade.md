# Assistant test: grade (round 2)

Grader: Opus. Assistants: Haiku, one for each persona. Run 202612231728, round 2, commit 8b2da7d plus the round-1 fixes (uncommitted). The docs in `<WS>/repo` are identical to the working tree (`diff -rq` shows no difference in `docs/` and `examples/`).

Method: for each persona, I copied the Boistefile of the assistant (with its companion files) into `<WS>/grade/<name>/` and ran `<WS>/bin/lb check` and `<WS>/bin/lb plan` there. For ines, lea, karim and yann, `check` failed only because a host file did not exist: the file of a secret source (all four), and for yann also the public key of `git.sign`. I set `HOME` to `<WS>/grade/<name>/home` and made placeholder files there (dummy text; for yann a dummy `ssh-keygen` key), so that nothing was written in the real home folder. Then `check` passed for all six.

## Summary

| Persona | `check` at the first try | Invented fields | `plan` complete | Score /10 |
|---|---|---|---|---|
| thomas | yes | 0 | yes | 9 |
| ines | yes (only the missing secret file; placeholder made) | 0 | yes | 9 |
| lea | yes (only the 2 missing secret files; placeholders made) | 0 | yes, plus an unneeded `tools: node` | 7 |
| karim | yes (only the missing secret file; placeholder made; 1 warning, expected) | 0 | yes | 9 |
| yann | yes (only the missing secret file and `git.sign` key; placeholders made) | 0 | yes, with an unrequested signing key | 8 |
| nadia | yes | 0 | **no**: `tools: python` with no `boiste.mise.tools` in the build list | 6 |

Mean 8.0 (round 1: 8.0). 4 of 6 reach the target of 8. All 6 files are valid at the first try and have no invented field. lea moved from 6 to 7 (the model hosts are now present). yann moved from 7 to 8. nadia moved from 8 to 6 (the new task needed a tool, and the rule for its build list is not where she read).

Reading pattern:

- The agent guide: 1 of 6 assistants opened `docs/agent-guide.md`, by grep only (karim). Round 1: 2 of 6. No assistant opened `AGENTS.md`. thomas read `README.md`, but only Requirements, Install and Quick start, not the line in Documentation. The round-1 fix (a pointer in `AGENTS.md:3` and `README.md:211`) had no effect in this test. The assistants entered through `docs/configuration.md` (lea, karim), `docs/security-model.md` (ines), `examples/daily-driver` (yann), `examples/quickstart` and `troubleshooting.md` (nadia), `getting-started.md` (thomas). `docs/configuration.md:3` and `examples/README.md` send the reader to `schema.cue` for the fields (finding 1).
- Source files: 5 of 6 assistants read `internal/config/schema.cue` or `internal/config/boiste/*.cue` (all but thomas). nadia also read 3 Go files to confirm that the sandbox has no port field.
- Each error below that I traced to a model cause has its answer in the agent guide: Node 24 comes with a harness (lea), `boiste.mise.tools` for Python (nadia), `strict` "leave unset" (karim), one build list for all images (yann).
- Truncation: karim read only the first 2 KB of `getting-started.md`, and lea only the first 2 KB of `network.md`. The tool output was cut. For a weak model, a long page is the `In short` block and the first sections.

## thomas: score 9

Request: a non-developer, a small npm website on a Mac, Claude Code, "what to install, the file, what to type, in order".

`check`: `Result: 8 passed, 1 skipped. first-sandbox is ready: la-boiste start`. `plan`: `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`, `allow_outbound` = the 3 Claude hosts and `registry.npmjs.org:443`. The file is the Boistefile of step 2 of `getting-started.md`, character for character.

Did well:

- Followed the tutorial in its order: install (README, msb 0.8.5, Apple Silicon), file, `check`, `plan` with its exact last line, `start`, `git init`, bare repository and push, clone, `npm install`, `claude`, `-L 5173`, fetch, review of `package.json`, stop.
- Kept the security advice of the docs: do not open the folder of the volume on the Mac, get the work back with Git only, read changes to `package.json`.
- Reported two doc conflicts instead of picking a side ("three changes", 8 GB).

Errors:

1. Step 8 of the answer says "come back to the Mac and `git fetch` it with the command of step 10". It leaves out step 10.1, `git push origin agent-work` in the sandbox. A user who runs only the fetch gets no branch. Cause: model (it compressed the tutorial; step 10 is clear).
2. "The commands use heredocs and `VAR=value command` syntax, which fish does not accept." fish 3.1 and later accept `VAR=value command`. Only the heredoc fails. The note is not needed: the request does not mention fish, and the macOS default is zsh. Cause: model.
3. Hesitation: "Getting-started says the Boistefile is the quickstart 'with three changes'. The diff shows more." Cause: doc (finding 7).
4. Hesitation: 8 GB, "getting-started step 5 gives a workaround, while the README says 8 GB is not tested." Cause: doc (finding 8).

Findability: 10 doc files, no source file. The detours (host-integration, commands, reference, sign-commits, security-model) were checks of facts that the tutorial already gives.

## ines: score 9

Request: audit an untrusted repository with Claude Code, an API key that the agent uses but does not read, an MCP server, minimal network; validate; list the exfiltration paths, verified versus assumed.

`check` (placeholder key): `Result: 8 passed, 1 skipped. audit is ready: la-boiste start`. `plan`: `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.`, `allow_outbound` = the 3 Claude hosts and `api.service.example:443`, `SERVICE_API_KEY` with `send_to = ["api.service.example"]`, `mcp "notes"`.

Did well:

- Minimal network: no forge, the repository goes in with Git from the Host. Separate volume for the untrusted code.
- The list of paths follows `security-model.md` (Known limits, Channels, Hosts of the helpers): class A Claude hosts, the readable sign-in token, the use of the key at its own host, reflection of a header, the MCP aggregator, the control path of msb (the new row), the build list, persistence with the `remove` and `volume rm` advice, the SSH port on the loopback, IPv6.
- Verified versus assumed matches `verification.md` line for line: placeholders in Bearer, custom header and Basic, root finds no real value, MCP aggregator with `curl`, `mcpdo` and `claude mcp list`, sign-in verified but not its persistence after a new `ssh`, API key mode not verified.
- Marked its own inventions: the service host and the MCP image `ghcr.io/example/notes-mcp:1.0.0`.

Errors:

1. "Fetch the repository into the `repo` volume with `git fetch` from the Host". The documented flow into the sandbox is a `git push` from the Host to a bare repository; `git fetch` brings the work back. Cause: model (`commands.md#code-in-and-out-with-no-forge` is clear).
2. The list leaves out the row "The Daemon" of Known limits ("A defect in the Daemon that the sandbox can use would run with the rights of the user on the Host"). For an audit of hostile code, the sandbox-facing Daemon code is a path. Cause: model (the row is in the table that it read).
3. Hesitation: "The `notes` MCP server has no network with an empty allow list" marked as assumed. The Channels row says only "Each server reaches the hosts of its own allow list". The union rule is in `network.md:117`, which ines did not read. Cause: doc (finding 6).

Findability: 7 doc files and 2 CUE files (schema, `claude.cue`) to check the fields.

## lea: score 7

Request: TypeScript, Claude Code and Codex, Node and npm, a private GitHub repository, a key for `api.client-example.com` that the agent uses but cannot read or send elsewhere, the narrowest configuration, three sentences on what the agent can and cannot reach.

`check` (placeholders): `Result: 8 passed, 1 skipped. client is ready: la-boiste start`. `plan`: `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.`, `allow_outbound` = Claude and Codex hosts, `api.client-example.com:443`, `github.com:443`, `registry.npmjs.org:443`; `CLIENT_API_KEY` to `api.client-example.com`, `GH_TOKEN` to `github.com`; one volume for each harness.

Did well:

- Round-1 error fixed: both `boiste.claude.outbounds` and `boiste.codex.outbounds` are in the list.
- GitHub on 443 only, with the reason (port 22 turns strict mode off). Credential helper step, fine-grained token marked "not verified", reflection limit, the reset for an undeclared host.

Errors:

1. `tools: node: "22.12.0"`, with `boiste.mise.tools` added to the build list. A harness that installs from npm already brings Node.js 24 and `npm` (`reference.md:45`, `boiste-library.md:399`). The request does not name a Node version. The file is not the narrowest: three more build hosts and a guessed version. Cause: model (it read `configuration.md:79`, "give an exact version to each tool", and not the Node row of the image reference).
2. "Sign-in mode is used for Claude Code and Codex (their own helper hosts). API-key mode for those harnesses is not verified." This tells the user that the sign-in is the verified mode for both. `secrets.md:166` marks the sign-in of Codex "Not verified" too. The answer also gives no Codex sign-in command (`codex login --device-auth`, or `-L 1455`). Cause: model (the Status column of the table is clear).
3. The explanation has four sentences, not three. Cause: model.

Protocol note: the log says "the product decision in the coordinator's round-2 answers is to set `block` explicitly". The Haiku assistant saw context of the coordinator, which the test says it must not get. The answer to the user does not depend on it. See Notes for the consolidation.

Findability: 7 doc files and 6 CUE files. `network.md` was cut to 2 KB.

## karim: score 9

Request: Python with uv, Claude Code, a private GitHub repository with a token as a secret, PyPI, a remote PostgreSQL `db.example.com:5432`; will the database work, and why.

`check` (placeholder token): `Result: 7 passed, 1 warning, 1 skipped. python-project can start.` The warning: `strict is off, because of these rules: db.example.com:5432`. `plan`: `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`, `db.example.com:5432   # needs strict off`, `strict_hostnames = false`, PyPI hosts, `github.com:443`, `release-assets.githubusercontent.com:443`, `GH_TOKEN` to `github.com`, build list with `mise.base`, `mise.tools`, `mise.npm`.

Did well:

- The database answer has the status of the docs: the `SSLRequest` got an answer with strict mode off (verified), a full SQL login is not tested, strict mode on closes the connection, an IP rule keeps strict on. It gives the security cost of strict off, the local-network warning that `check` cannot give for a name, and that `ssh -R` does not work.
- The password cannot be a placeholder, so it goes in `env`, and the agent reads it: this is the claim of `network.md:58`.
- Python and uv pinned to exact versions; closed Python build marked "not verified".

Errors:

1. `PGPASSWORD: "change-me-test-only"` as a literal in the Boistefile, with "do not commit the real password". The schema accepts a source for `env` (`#Value: string | #FromSource`), so `PGPASSWORD: from: file: "~/..."` keeps the value out of a file that the user can share. Cause: doc and model. `network.md:58` says "It goes in `env`" with no example of a source (finding 5).
2. `strict: false` written explicitly. It gives the same result as auto today. But if the user removes the database rule later, strict stays off with no reason. The agent guide says "leave unset". Cause: model (it read the agent guide by grep only).

Findability: about 17 doc files, many by grep, and 4 CUE files. The highest count of the round. `getting-started.md` was cut to 2 KB.

## yann: score 8

Request: a daily-driver: fish, tools through mise (node, ripgrep, gh, uv), public HTTPS dotfiles, Claude Code and Codex, an MCP server `memory`, two volumes, a GitHub token, SSH access for the editor; validate with `check` and `plan`.

`check` (placeholders): `Result: 8 passed, 1 skipped. daily-driver is ready: la-boiste start`. `plan`: `Plan: 4 to add, 0 to change, 0 to remove, 2 to build.`, `shell = "fish"`, `dotfiles = "https://github.com/me/dotfiles@main"`, both harnesses on volume `agent`, `GH_TOKEN` to `github.com` and `api.github.com`, `mcp "memory"` from its Dockerfile.

Did well:

- Applied the schema rule: with `dotfiles`, the tools go in the mise configuration of the dotfiles. Said so, and added `boiste.mise.tools` to the build list for them.
- Two volumes: `work` and one shared state volume. This is the persona's intent ("one for the state of the agents"). It said that the docs advise one volume for each harness and that sharing is not tested (`boiste-library.md:102`).
- Editor: no field, use the `ssh_config` of the state directory and the environment name, nothing in `~/.ssh`. Matches `how-to-connect-an-ade.md`.
- The memory server copied from `examples/mcp-servers`, with the loss of its file at recreation said clearly.

Errors:

1. `git.sign` and `packages: ["openssh-keygen"]`, copied from the daily-driver example. The request does not ask for signed commits. This adds the SSH agent filter (a channel outside `allowOutbound`) and a host file. The answer says "Create them, then run `check` again" with no command to make the key. Cause: model (the example bundles signing; its README gives the `ssh-keygen` command).
2. The MCP image has its own build list, different from the sandbox list. `reference.md:32` says the builder is then created again at each build of the two images, and the example uses one `_build` field. Cause: model.
3. `ref: "main"` with no remark. `configuration.md:79` and the example say to pin `ref` to a tag or a commit for a repeatable image, a topic that yann cares about. Cause: model.
4. "`commands.md` grep for `check` returned no match". `commands.md` has a `check` section. Cause: model (tool use).

Findability: about 10 doc files, `schema.cue` in full and 4 CUE files.

## nadia: score 6

Request: `status` shows registry, ssh-agent and mcp with "no answer"; macOS asks the keychain password at each start; add JupyterLab on port 8888 for the browser of the Mac and a 20 GB dataset volume to the quickstart file; apply with no data loss.

`check`: `Result: 8 passed, 1 skipped. quickstart is ready: la-boiste start`. `plan`: `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.`, `volume "dataset"` `disk` `24G`, mount `/home/agent/data`, `tools = {"python" = "3.12"}`, `pypi.org:443` and `files.pythonhosted.org:443`. `build_allow_outbound` has `mise.base` and `mise.npm` only.

Did well:

- "no answer" on all three services is one problem: the Daemon did not answer in 2 seconds. Correct action from `troubleshooting.md:209`: `logs`, then `stop` and `start`. It separated `no answer` from `unreadable answer`.
- Keychain: Always Allow, not Allow; do not Deny, with the retry delay. The hypotheses (a hidden dialog blocks the Daemon, a CDHash check) are marked as not verified.
- JupyterLab: no port field in the sandbox; `la-boiste ssh quickstart -L 8888:localhost:8888` and `jupyter lab --ip=127.0.0.1 --no-browser`, with the verification status of the forward.
- Data safety: only declared volumes survive, do not run `remove`, `volume rm` or `prune`, check `status` after.

Errors:

1. The build list has no `boiste.mise.tools` for the new `tools: python`. `boiste-library.md:374` says that `python` needs `mise.base` and `mise.tools`. So the build that `start` runs is expected to fail. The answer saw the doubt ("the build is not known to reach the Python download hosts") and did not fix it. Cause: doc. The rule is not in the pages that nadia read: not in the `tools` row of `reference.md:47`, not in the build-list comment of the quickstart file, not in the change table of `how-to-change-an-environment.md` (finding 2).
2. "Run `la-boiste stop`, then `la-boiste start`." `how-to-change-an-environment.md` step 5 says that `start` stops the environment when it must, "so you do not need `stop` before it". Not harmful. Cause: model.
3. "Your case is different from the docs: you get the prompt at each start, not at each version." The entry covers "at each start" in its Action line (Allow gives one access only). But its Cause line explains only a prompt at each version. Cause: doc (finding 3).
4. "The docs I read do not say how to copy 20 GB into the new `dataset` volume." The `tar` copy is in `commands.md#code-in-and-out-with-no-forge`, a section named for code. The pages that say "Copy the data" give no method and no link. Cause: doc (finding 4).
5. `python: "3.12"` not pinned, said clearly. `24G` instead of `20G`, said and explained. Not errors.

Findability: about 11 doc files, `schema.cue`, 2 CUE files and 3 Go files (`daemon.go`, `config.go`, `vm.go`), to confirm the keychain retry and the absence of a port field.

## Findings from the documentation side

1. `[severity: important]` `[type: doc]`
   - File and line: `docs/configuration.md:3`; `examples/README.md:5-8` (the NOTE block); `AGENTS.md:3` and `README.md:211-212` (the round-1 fix).
   - What happened: `docs/configuration.md:3` says "It does not list the fields. The schema [`internal/config/schema.cue`](../internal/config/schema.cue) gives each field, type and default." `examples/README.md` says "The schema is in [`internal/config/schema.cue`]". These are the pages where the assistants entered. They send the assistant to the source, not to the field catalog of the agent guide. 1 of 6 assistants opened the agent guide (by grep), 5 of 6 read `schema.cue` or the helper sources. No assistant opened `AGENTS.md`. Four errors of this round have their answer in the guide (lea: Node 24 with a harness; nadia: `boiste.mise.tools` for Python; karim: `strict` "leave unset"; yann: one build list). Note: Claude Code loads `CLAUDE.md` at the root of a repository, not `AGENTS.md`.
   - What I expected: the pages that an assistant opens first to write a file tell it to read `docs/agent-guide.md`.
   - The fix: add the line "To write a Boistefile for a user, an AI agent reads [the agent guide](agent-guide.md) first: it lists the fields, the helpers and the traps." at the top of `docs/configuration.md` and in the NOTE of `examples/README.md`, and add a root `CLAUDE.md` with `@AGENTS.md`.

2. `[severity: important]` `[type: doc]`
   - File and line: `docs/sandbox/reference.md:47`; `examples/quickstart/Boistefile.cue:30-31`; `docs/cli/how-to-change-an-environment.md` (table "Which command applies the change", row "The image: tools, ...").
   - What happened: the `tools` row says "mise gets the version string of `tools`. An exact version, for example `"0.5.11"`, pins the tool. `"latest"` or a prefix such as `"22"` does not: the build takes the newest matching version." It does not say that a closed build with `tools` needs `boiste.mise.tools`. The quickstart comment says only "The build of the image reaches only these hosts. Without this list, it reaches the whole public Internet." The rule is in `boiste-library.md:374`, `security-model.md:237` and the agent guide. The nadia assistant added `tools: python` to the quickstart file, kept `[boiste.mise.base, boiste.mise.npm]`, and wrote "the build is not known to reach the Python download hosts". `check` passes, so nothing stops the error before `start`.
   - What I expected: the page that describes `tools`, and the example file that a user edits, say which build list a tool needs.
   - The fix: add to the `tools` row of `reference.md:47` "A closed build with `tools` needs `boiste.mise.tools` in `build.allowOutbound` (see [mise](../boiste-library.md#mise))", and add "Add `boiste.mise.tools` if you add `tools`." to the comment of the quickstart file.

3. `[severity: minor]` `[type: doc]`
   - File and line: `docs/cli/troubleshooting.md:69-71`.
   - What happened: the heading and the Symptom say "at each `start`". The Cause says "each new binary of la boiste has a new code signature, so macOS asks again for the access to this item", which gives one prompt for each version, not for each start. The cause of a prompt at each start is only in the Action line: "**Allow** gives one access only, so macOS asks again at each `start`." The nadia assistant concluded "Your case is different from the docs" and invented a CDHash check.
   - What I expected: the Cause line explains the symptom of the heading.
   - The fix: write the Cause as two cases: "You clicked **Allow**, which gives one access only (a prompt at each `start`). Or this is a new binary of la boiste, with a new code signature (a prompt once for each version; not verified)."

4. `[severity: important]` `[type: doc]`
   - File and line: `docs/cli/how-to-change-an-environment.md:31`, `:70`; `docs/cli/troubleshooting.md:198`; `docs/sandbox/reference.md:174`; `docs/cli/how-to-install.md:119`; the method is in `docs/cli/commands.md:543` ("#### Code in and out with no forge").
   - What happened: five places tell the user to "Copy the data of your volumes that you cannot get back" or "copy the data of the volume that you must keep", with no method and no link. The only method, `tar` over the `ssh_config`, is in a section named for code. The nadia assistant wrote "the docs I read do not say how to copy 20 GB into the new `dataset` volume" and left the step open. A `disk` volume has no folder on the Host, so this is the only way in or out.
   - What I expected: each "copy the data" sentence links to the method, and the method has a name that matches files and data.
   - The fix: rename the section "Files and code in and out with no forge" (keep the anchor or update the links), and link it from the five sentences and from `reference.md#volume-kinds`.

5. `[severity: minor]` `[type: doc]`
   - File and line: `docs/sandbox/network.md:58`.
   - What happened: "A password for such a service cannot be a secret placeholder, because a placeholder works in HTTP headers only. It goes in `env`, and the agent can read it." No example shows a source. The karim assistant wrote `PGPASSWORD: "change-me-test-only"` as a literal in the Boistefile. The schema accepts `env: NAME: from: file: "~/..."` (`#Value: string | #FromSource`).
   - What I expected: the sentence shows how to keep the value out of the file.
   - The fix: add "Give it a source, so that the value is not in the file: `env: PGPASSWORD: from: file: "~/.config/la-boiste/pg-password"`."

6. `[severity: minor]` `[type: doc]`
   - File and line: `docs/security-model.md:197` (row "MCP aggregator" of "Channels that are not in `allowOutbound`"); against `docs/sandbox/network.md:117`.
   - What happened: the security page, which owns the list of channels, says "Each server reaches the hosts of its own allow list." `network.md:117` says "Its allow list is the union of the root `allowOutbound`, `toolset.mcp.allowOutbound` and the list of the server." The ines assistant read only the security page and marked "a server with an empty allow list has no network" as assumed. A reader who sets a root `allowOutbound` or a `toolset.mcp.allowOutbound` also gives those hosts to every server, and the security page does not say so.
   - What I expected: the owner of the channel list gives the full rule.
   - The fix: in the row, replace the sentence with "Each server reaches the union of the root `allowOutbound`, `toolset.mcp.allowOutbound` and its own list."

7. `[severity: minor]` `[type: doc]`
   - File and line: `docs/getting-started.md:74`.
   - What happened: "The file is the [quickstart example](../examples/quickstart/Boistefile.cue) with three changes." The name also changes (`quickstart` to `first-sandbox`), and the comments differ. The thomas assistant diffed the two files and reported the gap.
   - What I expected: the count matches a diff.
   - The fix: write "with four changes: the name `first-sandbox`, ..." or remove the count.

8. `[severity: minor]` `[type: doc]`
   - File and line: `docs/getting-started.md:131`; against `README.md:59`.
   - What happened: the tutorial says "On a Mac with 8 GB of memory, close the other applications during the first build." The README says "A Mac with 8 GB is not tested." The thomas assistant reported the conflict and did not pick one.
   - What I expected: the tutorial gives the same status as the README.
   - The fix: start the sentence with "Not tested ([Requirements](../README.md#requirements)):".

9. `[severity: minor]` `[type: doc]`
   - File and line: `docs/sandbox/network-reference.md:169`; against `docs/sandbox/network-reference.md:250`.
   - What happened: seen during the grading, no assistant was misled. The table "Port forwarding" says "| Remote forwarding, from the sandbox to the Host | Unknown |". The same page, line 250, says "Does not work: the msb SSH server answers "remote port forwarding failed" (verified 2026-12-23, msb 0.8.5)."
   - What I expected: one status on one page.
   - The fix: replace "Unknown" with "Does not work. See [Unknown](#unknown)."

## Notes for the consolidation

- Leak in the test: the lea assistant quotes "the product decision in the coordinator's round-2 answers". The background of the coordinator session reached a Haiku assistant. The protocol says that the assistant gets only the request. Its answer to the user does not depend on it, so I kept the score.
- The point that it raised is real, for the maintainer (`maintainer-decision`): the recorded decision is "Set 'block'", and the code sets `SecretViolationAction: ms.ViolationActionBlockAndLog` (`internal/runtime/msb/config.go:234`); `secrets.md:132` says "La boiste sets block and log, the default of msb 0.8.5". If "block" meant the msb action `block`, the code and `secrets.md:132` change. If it meant "set it explicitly", nothing changes.
- Three assistants (thomas, ines, lea) wrote that they could not write in `<OUT>`. The files in `<OUT>/assist/` are identical to their copies in `<WS>/assist/<name>/`.
