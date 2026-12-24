# Round 4: grade of the assistant test

Method: for each persona, I copied the files of the assistant into `<WS>/grade/<name>/`, then ran `<WS>/bin/lb check` and `<WS>/bin/lb plan` (`plan --all` for Ines, as her assistant did). For lea, karim and yann, `check` failed only because the file of a `file:` secret source did not exist. I made dummy files under `<WS>/grade/<name>/home/.config/la-boiste/` and ran again with `HOME` set to that folder, so that nothing was written in the real home. After that, the three files passed.

## Summary

| Persona | `check` at the first try | Invented fields | `plan` complete | Score /10 |
|---|---|---|---|---|
| thomas | yes (8 passed, 1 skipped) | 0 | yes | 9 |
| ines | yes (7 passed, 1 warning: `SERVICE_API_KEY` not set) | 0 | yes | 9 |
| lea | yes, with placeholder secret files (the assistant did not run `check`) | 0 | yes | 8 |
| karim | yes, with placeholder secret files (1 expected warning: strict off for `db.example.com:5432`) | 0 | yes, plus `api.github.com` that the request does not need | 9 |
| yann | yes, with a placeholder token file | 0 | partial: no volume for the state of the agents; the tools are not in the file (sent to the dotfiles repository) | 7 |
| nadia | yes (8 passed, 1 skipped) | 0 | yes (dataset volume set to 24G, not 20G, with a reason) | 10 |

Mean score: 8.7. Five of the six personas reach the target of 8. All six files are valid and no field is invented. No assistant made an invented security promise. The remaining errors are scope choices, omissions, and status claims that are less sure than the documentation.

## thomas (non-developer, website, Claude Code)

What went well:

- The file is the Boistefile of the tutorial (`docs/getting-started.md` step 2) with a new name. It passed `check` at the first try, and the plan matches the tutorial (`Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`).
- The steps are in the correct order: install, check the versions, make the project a Git repository, `check`, `plan`, `start`, sign in, push with no forge, `npm install`, `-L` port forward, fetch, stop. The commands exist and match `docs/cli/commands.md#files-and-code-in-and-out-with-no-forge`. `git clone` without `-b main` is correct, because the image sets `init.defaultBranch = main` (`internal/runtime/sandbox/provision.go:107`), as in the commands.md form.
- It gives the warnings of the documentation: do not open `~/.microsandbox/volumes/mon-site_work/`, read `package.json` before `npm install`, click **Always Allow** on the keychain prompt.

Errors:

1. "**Not tested**: the sign-in staying after a new `la-boiste ssh`, the port forward, and `npm install` of your packages." The port forward is verified (`getting-started.md` In short and step 9, `verification.md:121`). The error is on the safe side: it makes no false promise. Cause: **model**. The assistant log says "The sign-in persistence and the port forward are documented as not verified". This is a misreading of the "In short" block, which says "Verified: ... the port forward of step 9".
2. "Anything else is refused." The statement is about hosts, and it is correct there. But the answer does not say that other channels exist (the tutorial step 4 does). This is a minor overstatement, not an invented promise. Cause: **model** (summary).

Findability: 12 files. The ideal path is 2 pages (README Install, then `getting-started.md`), because the tutorial is exactly this request. The detours were `configuration.md`, `agent-guide.md`, `commands.md`, `boiste-library.md`, `reference.md` and two CUE helpers, all read to confirm facts that the tutorial already gives. Cause: model. The tutorial was enough.

## ines (security audit, untrusted repository)

What went well:

- The file is valid at the first try, with `strict: true`, `disk` volumes, the key in `secrets` with `from: env`, a closed build list and an MCP server with no network. The plan has the four expected hosts, the secret and the MCP block.
- The list of exfiltration paths follows the documentation closely: class A hosts, the sign-in token, use of the key at its host, reflection with the `X-Lb-Check` test, the MCP aggregator with no authentication, persistence through the volumes, the control path of msb, build-only hosts, and the absent channels (registry proxy, SSH agent filter, strict off, local network). Each item is marked verified (in the run), documented, or assumed. "Not verified" claims stay "not verified": a real agent session with a placeholder, and reflection on a MicroVM.
- The advice after the audit matches the documentation: `la-boiste remove`, then `la-boiste volume rm`.

Errors:

1. Incomplete list of channels. The answer omits "SSH port on the loopback" (a channel that exists for each file) and "SSH client options" from `security-model.md#channels-that-are-not-in-allowoutbound`. It also lists the build hosts from `build_allow_outbound` without the two Alpine mirrors that the builder adds on all ports. `plan` does not show these mirrors. Cause: **documentation**, in part. Step 5 of `how-to-describe-the-access-of-an-environment.md` tells the reader to compare only the conditional channels ("a container engine, `toolset.registries`, MCP servers, a signing key"). The channels that always exist appear only in its example result, and the plan hides the Alpine mirrors. See finding 3.

Findability: 14 files, plus directory listings. `security-model.md` (5 526 words) and `verification.md` were too large for one output, so the assistant read them from saved files. The path was correct: the untrusted-repository how-to, then the describe-access how-to, then the linked sections. But a links-only how-to with 9 steps across 4 long pages costs a weak model much reading.

## lea (client project, Claude Code and Codex, private GitHub, API key)

What went well:

- The file is narrow and correct. It writes `github.com:443` by hand, not `boiste.github.outbounds`, which would add port 22 and turn strict mode off. It does not add `api.github.com` (no `gh`). Each secret has a `sendTo` of exactly one host, there is one volume for each harness, and the build list is closed. With the placeholder files, `check` passed (8 passed) and the plan shows 9 hosts, all on port 443.
- The three sentences about reach are correct: placeholders, reflection as the only way to read a key, readable sign-in tokens, and class A hosts that accept data for any account.

Errors:

1. The assistant did not run `check` or `plan` ("I did not want to write under round-4"). The file was valid, but the answer says "the CUE is not validated". Cause: **model** (too careful about the state folder of the wrapper). Contributing cause: the assistant never opened `docs/agent-guide.md`, whose Protocol step 3 says to run `check`. See finding 4.
2. README step 4: "In the sandbox, after each rebuild: `git config --global credential...`". The documentation says "again after each `start` that rebuilds or recreates the sandbox" (`how-to-work-on-a-project.md:112`, `agent-guide.md:270`). A `start` after a change of the network list recreates the sandbox without a rebuild, and the helper is then lost. Cause: **model** (simplification). The documentation is clear, but the assistant did not read the agent guide (finding 4).
3. The header comment of the file says "Narrowest reach: 7 hosts on port 443", but the README and the plan show 9. Cause: **model** (the draft was not updated).
4. "It cannot reach the Host's files beyond the one `work` volume". The `claude` and `codex` volumes are also Host folders that the agent writes. This is a minor imprecision. Cause: **model**.

Findability: about 17 files. The assistant read `README.md`, then 6 CUE files of `internal/config/boiste/`, 3 example files, `schema.cue` and 5 doc pages. It did not read the agent guide or `AGENTS.md`. `README.md` names the agent guide only in its last section (line 217).

## karim (Python with uv, private GitHub, PyPI, PostgreSQL)

What went well:

- The assistant merged Preset 3 (Python, uv, PostgreSQL) and Preset 1 (GitHub token) of the agent guide. It added `env` for the PostgreSQL variables, with `PGPASSWORD` from a file, flagged as readable in the VM because a placeholder works in HTTP headers only. The file is valid with placeholder files, and the strict-off warning is expected and explained.
- The answer about the database is the answer of the documentation: a domain rule on 5432 turns strict off, a name that shares the address passes on ports other than 80 and 443, and an IP rule keeps strict on. The `SSLRequest` test is verified and a full SQL login is not tested. It also says that `db.example.com` is a placeholder, that TLS on 5432 is not intercepted, and that the clone with a fine-grained token is not verified (the test used a broad token). All these claims match `network-reference.md:93,143`, `verification.md:109,126` and the known limits.

Errors:

1. `api.github.com` is in `allowOutbound` and in `sendTo`, but the request uses no `gh`. This is one class A host more than the request needs, and the token can be used there. Cause, `allowOutbound`: **documentation**. `agent-guide.md:51` (Infer, "GitHub, HTTPS") and Preset 1 (`agent-guide.md:151`) add `api.github.com` with no condition, while `how-to-work-on-a-project.md:92` says to add it only for `gh`. See finding 2. Cause, `sendTo`: **model**. The log says "The how-to page uses only `github.com`", so the assistant knew the rule.
2. The steps after `start` do not say that the credential helper must be set again after each `start` that recreates the sandbox. This is a minor omission. Cause: **model** (the agent guide has the sentence).

Findability: about 17 files, with `agent-guide.md` and `configuration.md` read in full. The preset matched the request at once. The extra reads were for confirmation.

## yann (daily driver, fish, mise, dotfiles, two agents, MCP)

What went well:

- The file is valid with a placeholder token file. It has `shell: "fish"`, Claude Code and Codex, the `memory` MCP server built from the example Dockerfile with `sessions: "shared"` and its own `disk` volume, and one build list shared by the sandbox and the MCP image (as the "Traps" table says, to keep the cache of the builder). `GH_TOKEN` is sent to `github.com` and `api.github.com`, which is correct because `gh` is requested. The resources are 4 CPUs and 8G.
- The editor access is correct: no field, use the `ssh_config` of the state directory, VS Code not verified, `localServerDownload`.
- It explains why `tools` is not in the file: the schema refuses `tools` with `dotfiles`, so the tools go in the mise configuration of the dotfiles repository. This is correct.

Errors:

1. The answer does not keep the state of the agents. The assistant read "two volumes" as a maximum, so it used `harness: {claude: true, codex: true}` with no `#use` and no state volume, and kept `work` and `memory`. The sign-in of both agents is lost at each new sandbox. The documentation is clear ("Several agents: one `#use` and one volume each", Interview default "sign-in volume of the agent CLI"), and the persona wanted one volume for the state of the agents. The assistant gave the alternative, but it chose the weaker default. Cause: **model**.
2. The answer does not say that the `dotfiles` repository is a mise configuration repository cloned into `~/.config/mise`, and not the usual dotfiles repository of the user (fish configuration, stow or chezmoi). The answer tells the user to add the tools to "your dotfiles' `config.toml` or `mise.toml`". For Yann, whose usual dotfiles are a stow-style repository, this setup does not apply his fish configuration, and a repository that ships `home/.config/mise/config.toml` conflicts. Cause: **documentation**. The rule is only in `examples/daily-driver/README.md:5` and in the tutorial. `docs/sandbox/reference.md#image` has no `dotfiles` row, and `agent-guide.md:86` says "Use when: the user has dotfiles". See finding 1.

Findability: about 17 files. These were the examples (daily-driver, mcp-servers, fish-shell, secrets), `configuration.md`, `agent-guide.md`, parts of `boiste-library.md`, `schema.cue` by grep, and 5 doc pages by grep. The assistant learned the `tools`/`dotfiles` exclusion from the schema error and the example comment, not from a reference page.

## nadia (status "no answer", keychain, JupyterLab, 20 GB dataset)

What went well:

- The file is valid at the first try. It has `tools: {python: "3.13.1", uv: "0.5.11", "pipx:jupyterlab": "4.3.4"}`, PyPI only in the build list (as `reference.md:47` says), a `disk` volume mounted under `/home/agent`, and no new runtime host.
- The diagnosis of "no answer" is correct and goes further than the documentation. `commands.md:483` says that a service is listed only when the configuration needs it. So three services for the quickstart file point to another file or an older Daemon. The code confirms this: `status` lists the services from the spec of the file that it reads (`internal/environment/status.go:214-220`). The next steps (`logs`, `stop`, `start`, then `kill <pid>` marked as untested) match the troubleshooting page and the maintainer's decision.
- The keychain answer matches `troubleshooting.md:67-74`: **Always Allow**, one prompt for each version, both from the maintainer and not verified.
- The change is applied with no data loss: `check`, `plan`, save the files of the root disk (the volumes stay), `start`, copy in with the `tar` over `ssh -F` form of `commands.md`, then `la-boiste ssh quickstart -L 8888:localhost:8888`. It does not run `volume rm`, `prune` or `remove`. The size of a `disk` volume is fixed, and `start` refuses a change of size, as `reference.md:173` says.

Errors: none that change the result. Two choices are explained: 24G for 20 GB of data (ext4 overhead, a reason that is not measured), and the extra caveat on the keychain prompt (see finding 5).

Findability: about 17 files, including 2 Go files (`daemon.go`, `diagram.go`), read to confirm the conditions of the services. The documentation had these conditions (`daemon/reference.md`, `commands.md#status`). The Go reads were a detour for confirmation. Cause: model.

## Findings from the documentation side

1. `[severity: important]` `[type: doc]`
   - File and line: `docs/agent-guide.md:86`, `docs/sandbox/reference.md` (section Image, no row), `examples/daily-driver/README.md:5`.
   - What happened: the catalog row of the agent guide says "the user has dotfiles" in the column "Use when". The page that owns the facts of the image, `reference.md#image`, has no `dotfiles` row. The rule "The dotfiles of this example are a repository for mise only: it is cloned into `~/.config/mise`. It is not your usual dotfiles repository, for example one for stow or chezmoi." is only in the README of one example. Yann's assistant told the user to put his tools in "your dotfiles' `config.toml` or `mise.toml`" and did not say that his usual dotfiles (fish configuration) are not applied this way.
   - What I expected: one row in `reference.md#image` that says what `dotfiles` takes, where the CLI clones it, and what it does not do, and a "Use when" in the agent guide that names a mise configuration repository.
   - Fix: add a `dotfiles` row to `docs/sandbox/reference.md#image` (a mise configuration repository, cloned into `~/.config/mise`, which brings `tools`, `aliases` and the `[dotfiles]` of mise, and is not a stow or chezmoi repository), and change "Use when" in `agent-guide.md:86` to "the user has a mise configuration repository" with a link to that row.

2. `[severity: minor]` `[type: doc]`
   - File and line: `docs/agent-guide.md:51` and `docs/agent-guide.md:151` (Preset 1).
   - What happened: the Infer row "GitHub, HTTPS" emits `["github.com:443", "api.github.com:443"]` with no condition, and Preset 1 has `#hosts: ["github.com", "api.github.com"]`. But `how-to-work-on-a-project.md:92` says "`api.github.com` is for `gh`, the GitHub CLI: add it to `sendTo` only if the agent uses `gh`. For the narrowest list, with no `gh`, write only `"github.com:443"`." Karim's assistant (no `gh`) added the class A host `api.github.com` to `allowOutbound`, and also to `sendTo`.
   - What I expected: the agent guide emits `api.github.com` only when the user uses `gh`.
   - Fix: in `agent-guide.md:51`, emit `github.com:443` only and add `api.github.com:443` "only with `gh` (then also in `sendTo`)", and use the same rule in Preset 1.

3. `[severity: minor]` `[type: doc]`
   - File and line: `docs/sandbox/how-to-describe-the-access-of-an-environment.md:30` (step 5).
   - What happened: "Read the column "Exists when" of [Channels that are not in `allowOutbound`](...), and compare it with your file: a container engine, `toolset.registries`, MCP servers, a signing key." The step names only the conditional channels. Ines's assistant followed the page, and its list of exfiltration paths left out "SSH port on the loopback" (it exists for each file). Its build-hosts item also left out the two Alpine mirrors on all ports, which `plan` does not show (`commands.md:190`).
   - What I expected: step 5 names the channels that exist for each file, as the example result of the same page does ("The builder (build only), the control path of msb and the SSH port on the loopback exist for each file").
   - Fix: add to step 5 "The builder (with the two Alpine mirrors on all ports, which `plan` does not show), the control path of msb and the SSH port on the loopback exist for each file: list them too."

4. `[severity: minor]` `[type: doc]`
   - File and line: `README.md:217`.
   - What happened: the pointer for an AI agent, "To write a Boistefile for a user, an AI agent reads [the agent guide](docs/agent-guide.md) first.", is in the last section of the README, Documentation. Lea's assistant read `README.md`, never opened the agent guide, and read 6 CUE helper files instead. It then skipped `check` (Protocol step 3 of the guide) and gave the wrong lifetime of the credential helper ("after each rebuild"). The guide gives the correct lifetime at `agent-guide.md:270`. `AGENTS.md:3` has the pointer at the top, but a Claude-based assistant does not load `AGENTS.md` by itself.
   - What I expected: an assistant that reads only the top of the README finds the agent guide.
   - Fix: move the one-line pointer to the agent guide to the top of `README.md`, just under the title or in "In short".

5. `[severity: minor]` `[type: doc]`
   - File and line: `docs/cli/troubleshooting.md:70` and `docs/getting-started.md:129`.
   - What happened: the troubleshooting page says "The item holds the real values of the `secrets` of a sandbox". The tutorial file has no `secrets`, but step 5 still says "macOS can ask for the keychain password for `dev.microsandbox.managed-secret`". Nadia's assistant (quickstart file, no `secrets`) concluded "The keychain explanation in the docs (the `secrets` item) may not apply: your file declares no secrets", and added a caveat to the user.
   - What I expected: one sentence that says whether msb writes and reads this item for a file with no `secrets`.
   - Fix: in `troubleshooting.md:70`, state whether the prompt also comes with no `secrets` (the tutorial file has none), or say "not known" if the maintainer does not know.

6. `[severity: minor]` `[type: doc]` (seen during the grading; it caused no error in this round)
   - File and line: `docs/agent-guide.md:97` and `docs/sandbox/how-to-work-on-an-untrusted-repository.md:14`.
   - What happened: the catalog says `` `sandbox.strict` | bool | unset | never | leave unset ``. The how-to for an untrusted repository says "3. Set `strict: true` on the sandbox", and the "Strict mode off" row of the known limits in `security-model.md` says "or set `strict: true`". Ines's assistant followed the how-to. An assistant that reads only the agent guide gets the opposite instruction.
   - What I expected: the agent guide and the how-to give the same rule.
   - Fix: in `agent-guide.md:97`, set "Use when" to "code that you do not trust (keeps strict mode on if a rule is added later)", and replace "never" with that rule.
