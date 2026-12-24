# Grade of the assistant test, round 3

Run 202612231728, round 3. Assistants: Haiku, one for each persona. Grader inputs: `<OUT>/assist/<name>.md`, `<WS>/assist/<name>/`, `<WS>/personas/<name>.md`.

Method: I copied each Boistefile to `<WS>/grade/<name>/` and ran `<WS>/bin/lb check` and `<WS>/bin/lb plan` there. Four files failed `check` only because the file of a secret source did not exist (ines, lea, karim, yann). For each of them, I made placeholder files with dummy content in `<WS>/grade/<name>/fakehome/` and ran `check` and `plan` again with `HOME` set to that folder. The Boistefiles stayed as the assistants wrote them. The Host line stayed `msb 0.8.5, ssh, git`.

## Summary

| Persona | `check` at the first try | Invented fields | `plan` complete | Score /10 |
|---|---|---|---|---|
| thomas | Yes: `8 passed, 1 skipped` | 0 | Yes | 8 |
| ines | Yes, with a placeholder key file (the only error was the missing `~/.config/audit/service-key`) | 0 | Yes | 9 |
| lea | Yes, with 2 placeholder secret files | 0 | Yes, but not the narrowest: an extra `tools: node: "24"` adds `boiste.mise.tools` (3 more build hosts) | 8 |
| karim | Yes, with 2 placeholder files. 1 expected warning (strict off for `db.example.com:5432`) | 0 | Yes | 9 |
| yann | Yes, with a placeholder token file | 0 | Partly: no volume for the clones ("two volumes" read as `claude` + `codex`, said to the user) | 9 |
| nadia | Yes: `8 passed, 1 skipped` | 0 | Yes, but the JupyterLab install will probably fail at the build (no `uv` or `pipx` for the `pipx:` backend). The volume is 24G, not 20G (said to the user). | 7 |

Mean: 8.3. Five of six reach the target of 8. No invented field and no invented security promise. All six files are valid. The remaining errors are in the instructions and in the facts around the file.

## thomas (beginner, website with npm)

Did well:

- He copied the tutorial exactly: the Boistefile of `getting-started.md` with the name `my-site`, the install steps of the README, `check`, `plan` with the expected last line `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`, then `start`, the Git flow with no forge, `-L 5173`, the fetch of the branch and the review of `package.json`.
- He explained that a folder of the Mac is never mounted. He put the Boistefile in a separate folder.
- He marked the sign-in after a stop and start as not verified. He did not recommend `--dangerously-skip-permissions`.

Errors:

1. "To update la boiste later, install the newest release again as in step 1.3. Your configuration file does not need to change." This is false. `how-to-change-an-environment.md#apply-a-change-after-an-update-of-the-cli` says that an update can refuse a field, and gives `check`, `plan`, `rebuild`. Cause: model. `README.md#update` links the procedure, and the assistant read the README.
2. "You need an Apple Silicon Mac ... with at least 8 GB of memory". The README says "A Mac with 8 GB is not tested." Cause: model, with a doc part. The Requirements give only what is not tested, and no tested size, so a weak model turns it into a minimum (finding 5).
3. Minor overclaim: "Commands and files in the sandbox do not reach your Mac except through Step H." The volumes are folders of the Mac, and his own Step G forwards a port. His section 4 warns about the volumes, so the risk is low. Cause: model.

Findability: 16 files, 6 of them by grep only. Detour: `schema.cue`, `mise.cue` and `claude.cue` to confirm that a folder cannot be mounted. `getting-started.md` step 7 and `security-model.md#volumes-and-host-files` already say it. The detour comes from the request ("it must not touch my other files"), not from a gap.

## ines (security audit of an untrusted repository)

Did well:

- She put the service key in `toolset.mcp.servers.svc.secrets`, as `secrets.md#the-secrets-field` says for a key that only a server uses. So the sandbox holds no placeholder. The sandbox allow list has only the 3 Claude hosts. The server has `api.service.example:443` only, so strict mode stays on.
- Her list of exfiltration paths matches `security-model.md`: class A Claude hosts, the readable sign-in token, the aggregator with no authentication, reflection with the `curl` check, persistence and one environment per untrusted repository, the control path, the SSH port on the loopback, and the builder.
- She separated three levels correctly: verified by her (`check` and `plan`), verified by the project, and not verified (API key mode, a tool call through the aggregator, wildcards, HTTP/2, a client that pins a certificate). She narrowed her "verified" claims after she read `verification.md`.

Errors:

1. "The aggregator is on `127.0.0.1` of the Host only for HTTP servers". The aggregator is in the Daemon. It is the port of an HTTP MCP server that is on `127.0.0.1` of the Host (`security-model.md#the-mcp-aggregator`). Her conclusion for a stdio server stays correct. Cause: model.
2. The comment in the file says as a fact that a Host tool cannot walk a `disk` volume. Her answer marks the same point as an assumption. Cause: model.

Findability: 11 files, with `security-model.md`, `agent-guide.md` and `secrets.md` in full. She did not read the schema: `check` validated the file. This is the shortest path of the round.

## lea (client project, Claude Code and Codex, narrowest file)

Did well:

- The sandbox allow list is minimal and on port 443 only: Claude, Codex, `registry.npmjs.org`, `github.com:443` and `api.client-example.com:443`. She did not use `boiste.github.outbounds`, because its port 22 turns strict mode off. Both tokens are in `secrets` with one `sendTo` host each.
- Her three sentences are correct: placeholders, use of the key at the declared host, readable sign-in tokens, and class A hosts.

Errors:

1. `tools: node: "24"` and `boiste.mise.tools` in the build list. The `claude` and `codex` harnesses already bring Node.js 24 and npm (`reference.md#image`, `boiste-library.md` line 399). The file is thus not the "narrowest possible": it has 3 more build hosts and an unpinned tool. Cause: doc. The "Node, npm" row of `agent-guide.md`, the page that the assistant reads first, does not say it, and the catalog example `{node: "22"}` invites the addition (finding 2). The assistant read `boiste-library.md` up to line 250 only.
2. "Inside the sandbox, set the GitHub credential helper once": she gives no command, and the helper is lost at each start that rebuilds or recreates the sandbox. Cause: model (the agent guide gives the command) and doc ("once (rebuild loses it)", finding 3).

Findability: 14 files, with 4 CUE helpers. No real detour.

## karim (Python with uv, PostgreSQL)

Did well:

- The file is preset 3 of the agent guide plus the GitHub token. The answer about the database is exact and has sources: the domain rule on 5432 turns strict mode off, `check` warns, the `SSLRequest` is verified, a full SQL login is not tested, and an IP rule keeps strict mode on. The quote of the strict-off cost matches `network-reference.md#strict-mode`.
- He explained that a PostgreSQL password cannot be a placeholder (HTTP headers only), and that `PGPASSWORD` in `env` is readable by the agent. He said that TLS on 5432 is not intercepted.

Errors:

1. "After `check` passes, the steps are: create the two Host files, run `la-boiste plan`, then `la-boiste start`". The order is reversed: `check` cannot pass before the files exist. Cause: model.
2. The credential helper "once (a rebuild loses `~/.gitconfig`)", with no command. Cause: model, and doc (finding 3).
3. "ask the DBA to allow the Host's public address": this is an inference, not a fact of the docs. It is reasonable, and it is not a security claim.

Findability: 13 files. No detour.

## yann (daily driver)

Did well:

- He took the `daily-driver` and `mcp-servers` examples correctly. He put the tools in the dotfiles, because `tools` with `dotfiles` is a schema error, and he said where (`[tools]` of `config.toml` or `mise.toml`). There is one common `_build` list for the sandbox and the memory server, as the "Several images" line asks. The file has GitHub on 443 only and `GH_TOKEN` to `github.com` and `api.github.com`.
- The editor instructions match `how-to-connect-an-ade.md`: the `ssh_config` of the state directory, no copy into `~/.ssh/config`, the VS Code settings marked not verified. The aggregator lines are marked not fully verified.

Errors:

1. "Two volumes" read as `claude` and `codex`, so `~/work` is not kept. The persona meant clones + agent state, but two harnesses need two volumes. He told the user and gave the fix. Cause: an ambiguous request. Not counted as a doc cause.
2. "Its memory file lives on the server's own disk, lost when that VM is recreated (rebuild, remove)." `daemon/reference.md` line 105 says: "The MicroVMs of the servers do not survive a restart of the Daemon. Their volumes do." So the memory is lost earlier than he says. Cause: doc. The lifetime of the files of an MCP server is only in the Daemon reference, not in "What survives" or in the example (finding 4).
3. `codex login --device-auth` with no note that it must first be turned on in the security settings of ChatGPT (`secrets.md#sign-in-of-an-agent-cli`). Cause: model.

Findability: 19 files, 6 of them by grep only. Many examples were read in full, which is useful for this request.

## nadia (incidents, JupyterLab, dataset)

Did well:

- Keychain: "Always Allow" and the second cause (a new binary) marked not verified, as in `troubleshooting.md`.
- "no answer": the meaning and the action (`logs`, `stop`, `start`) are exact. She found that the quickstart file declares no registry, signing key or MCP server, and that `status` lists a service "only when the configuration needs it" (`commands.md#status`). So her real file is another file. This is a correct reading.
- Apply without loss: `check`, `plan`, the volumes `work` and `claude` kept, the root file system lost, no `remove` or `volume rm`. The port forward uses the verified form of `verification.md` (`-L 18080:127.0.0.1:8000 -- <cmd>`). The `tar` copy matches `commands.md#files-and-code-in-and-out-with-no-forge`.

Errors:

1. `tools: {python: "3.13", "pipx:jupyterlab": "latest"}` with no `uv` and no `pipx`. The mise documentation (page of the `pypi` backend, `pipx:` is another name) says that this backend needs `uv` or `pipx`, and gives the error "pipx is required to install <tool> but was not found." So the build will probably fail. I did not run the build: this conclusion comes from the mise documentation. She marked the install as not verified, so she did not present it as sure. Cause: doc. The only example in `reference.md#image` is `"pipx:jupyterlab"`, with no prerequisite (finding 1).
2. 24G and not the 20G that the user asked for, because of the ext4 overhead. She told the user. Cause: doc. The usable space of a `disk` volume is not given (finding 6).
3. "a keychain prompt that waits for a click blocks the Daemon": a hypothesis, marked as one. `troubleshooting.md` says only that the Daemon tries again after a refusal. Cause: model. Acceptable.

Findability: 20 files, 7 of them by grep only. Her search for the symptoms in `troubleshooting.md` was direct.

## Findings from the documentation side

1. `[severity: important]` `[type: doc]`
   - `docs/sandbox/reference.md`, line 47 (row `tools` of Image).
   - What happened: the only example of a backend prefix is "Each key is a mise tool name, with an optional backend prefix, for example `\"pipx:jupyterlab\"`." It does not say that the `pipx:` backend needs `uv` or `pipx` in the image. The assistant of nadia copied it with `python` only. The base packages have neither tool, so the build will probably fail with "pipx is required to install <tool> but was not found" (from the mise documentation, not run here).
   - Expected: the example gives its prerequisite, or a full map that builds.
   - Fix: after the example, add "A `pipx:` tool needs `uv` (or `pipx`) and `python` in `tools`, for example `{python: \"3.13.1\", uv: \"0.5.11\", \"pipx:jupyterlab\": \"4.3.4\"}` (not verified)."

2. `[severity: minor]` `[type: doc]`
   - `docs/agent-guide.md`, line 55 (Infer, "Node, npm") and line 83 (catalog, `…mise.tools`).
   - What happened: the row says only "`boiste.mise.npm` in `sandbox.allowOutbound` for `npm install`", and the catalog example of `tools` is "`{node: \"22\"}`". The fact that a harness brings Node.js 24 and npm is in `boiste-library.md` line 399 and in `reference.md#image` only. The assistant of lea added `tools: node: "24"` and `boiste.mise.tools` to a file that had to be the narrowest possible.
   - Expected: the agent guide says it in the "Node, npm" row.
   - Fix: add to the "Tell the user" cell of "Node, npm": "A harness already brings Node.js 24 and `npm`: add `node` to `tools` only for another version, with `boiste.mise.tools` in the build list."

3. `[severity: minor]` `[type: doc]`
   - `docs/agent-guide.md`, line 128 (preset 1) and line 268 (Output, step 1).
   - What happened: the guide says "A rebuild loses it." and "in the sandbox, once (rebuild loses it)". The owner, `docs/sandbox/how-to-work-on-a-project.md` line 112, says "run this command again after each `start` that rebuilds or recreates the sandbox". The assistants of lea, karim and yann repeated "once" and "lost on rebuild" only. A change of the allow list, of a volume or of `env` also recreates the sandbox and loses `~/.gitconfig`.
   - Expected: the same rule as the owner page.
   - Fix: replace both texts with "after each `start` that rebuilds or recreates the sandbox".

4. `[severity: minor]` `[type: doc]`
   - `docs/sandbox/reference.md`, line 233 (table "What survives"), and `examples/mcp-servers/Boistefile.cue`, line 90.
   - What happened: "What survives" lists the sandbox only. The lifetime of the files of an MCP server is only in `docs/daemon/reference.md` line 105: "The MicroVMs of the servers do not survive a restart of the Daemon. Their volumes do." The assistant of yann removed the volume of the memory server and wrote that the memory is "lost when that VM is recreated (rebuild, remove)", which is too optimistic.
   - Expected: the reader finds the lifetime of the state of a server where the reader looks for "what survives".
   - Fix: add a row "Files of an MCP server outside a volume" to "What survives", with a link to the Daemon reference, and say in the comment of the example that the volume keeps the memory over a restart of the Daemon.

5. `[severity: minor]` `[type: doc]`
   - `README.md`, line 59 (Requirements), and `docs/sandbox/reference.md`, section Budget of the Host.
   - What happened: "Memory: 2G for the sandbox and 4G for the builder. A Mac with 8 GB is not tested." The page gives only what is not tested. The assistant of thomas told a beginner "at least 8 GB of memory".
   - Expected: the memory of the tested Mac, and a clear statement that no minimum is known.
   - Fix: add the memory of the tested Mac to Requirements, and write "No minimum is known: a Mac with 8 GB is not tested."

6. `[severity: minor]` `[type: doc]`
   - `docs/sandbox/reference.md`, line 163 (Volume kinds, row `disk`).
   - What happened: "An ext4 disk image, sparse file | Fixed capacity". The usable space of a `disk` of size N is not given: ext4 metadata, and the blocks that ext4 keeps for root, which the user `agent` cannot use. For a 20 GB dataset, the assistant of nadia guessed 24G, against the request.
   - Expected: the usable space of a `disk` volume, or "not measured", so that a user can size a volume for a known dataset.
   - Fix: add to the `disk` row the usable space for the user `agent` of a `disk` of size N (measured on msb 0.8.5), or "Not measured: keep a margin over the data size".

Not taken as doc findings (cause on the side of the model): the update instruction of thomas (`README.md#update` links the procedure), the wording of ines about the aggregator, the reversed order of karim, and the missing helper command of lea and karim (the agent guide gives it).
