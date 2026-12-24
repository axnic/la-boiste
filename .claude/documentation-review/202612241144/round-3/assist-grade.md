# Grade of the assistant test, round 3 (202612241144)

Personas: ana, daniel, ines, kenji, lukas, priya, sofia, wei. Mean score: **6.9 / 10** (target: 8 or more). Two of eight reach the target (ana, wei). Round 2 gave 7.4, round 1 gave 6.9.

All eight files are valid at the end, and no answer has an invented field or an invented security promise. The points lost are again in the instructions after `start`: a missing sign-in, clone, MCP connection or Git identity.

## 1. Table

| Persona | `check` at the first try | Invented fields | `plan` complete | Score | Round 2 |
|---|---|---|---|---|---|
| ana | Yes | 0 | Yes | 9 | 8 |
| daniel | Yes, with a dummy token and a stand-in Dockerfile | 0 | Yes. `api.github.com` is open and not needed. | 7 | 8 |
| ines | Yes (1 warning: variable not set) | 0 | Yes, narrow. The "service" of the request became the Anthropic API. | 6 | 7 |
| kenji | Yes | 0 | Partly. The token is not in the file (documented limit, explained). No Git identity. | 6 | 9 |
| lukas | Yes, with dummy files (1 warning: strict off) | 0 | Yes. `api.github.com` is open and not needed. | 6 | 6 |
| priya | Yes, with a dummy token. She changed the file twice after reading `plan`. | 0 | Partly. No volume for the code, no hosted MCP server (host not given). | 6 | 7 |
| sofia | No: 12 errors in a draft, corrected by the assistant | 0 | Yes, narrow | 7 | 7 |
| wei | Yes | 0 | Yes | 8 | 7 |

How the grader got these results:

- **First try.** "Yes" means that the delivered file passes and that the log reports no failed `check` caused by the file itself. The transcripts were not read, so it is not proof that the first draft passed.
- **Placeholders.** The secret files of daniel, lukas, priya and sofia do not exist, so `check` fails on their delivered files only for this reason (and for the missing Dockerfile of daniel). The grader ran `check` and `plan` with `HOME=<WS>/grade/home`, which holds dummy files, and with a stub dev container in front of the stage of daniel. All eight files then pass, and all eight `plan` runs exit with code 0.
- **File graded.** For kenji, `Boistefile`. His two other files were also run: the fallback passes with 1 warning, and the test with an IP in `sendTo` is refused, as he says.
- No MicroVM ran. Each statement about the run time comes from the documentation.

Problems of the test itself:

- **The run of lukas is contaminated.** His log lists `personas/lukas.md`, which holds the profile, the stages and the questions of the persona. His answer uses "Stage A" and "Stage B", and has a section on "Where the GitHub token lives", which is question 3 of that file. The assistant must get only the request. His score is not comparable with the others. Fix: start each assistant in a folder that does not hold `personas/` and `agents/`.
- **The assistants still have no `HOME` of their own.** The scripts of the skill do not set it, although this was planned after round 2. Wei ran `status`, `volume ls` and `list` with the real `HOME`. He reports no state for this environment.
- **Two output paths.** Kenji and wei report a conflict between the folder where they can write and the path of the answer. Kenji did not write the file at the requested path.

## 2. Personas

### ana: 9

Did well:

- Says first that a live folder is not possible, and why. Tests it with `check`, and gives the Git loop in its place.
- Gives the full path in order: install, version check, repository, file, `check`, `plan`, `start`, sign-in, push, clone, fetch, stop. The commands match the tutorial.
- Says that an allowed host accepts data for any account, that the agent can read the sign-in, and that `package.json` can run code on the Mac. This was missing in round 2.
- Stops the user if the install gives 0.0.x.

| Error | Cause |
|---|---|
| "The same file is at `assist/ana/Boistefile.cue`" and "I ran `check` on this exact file": the delivered file does not have the comment lines for Node.js 22 that the answer tells the user to uncomment. The configuration is the same. | Model |
| With 0.0.x, says "stop there", with no next action. The tutorial, which she read in full, says to wait for the release or to build from the source. | Model |

Findability: 3 pages in full, 6 in part, and the schema. The tutorial gave the answer almost as it is.

### daniel: 7

Did well:

- Reuses the Dockerfile with a separate stage and `target`. The stage of the documentation now works as a copy: `USER root` is there, so he had nothing to repair (finding 2 of round 2).
- Closed build list, with port 80 for `apt`. Small build context, with the reason.
- Answers "no" for the corporate proxy, quotes the README, and marks the rest as untested.

| Error | Cause |
|---|---|
| The steps go from `la-boiste ssh` to `claude`. There is no `git clone` and no `pnpm install`, which are the purpose of the request. | Model |
| The answer does not tell the user that `$GH_TOKEN` is "not known" in a session of `la-boiste ssh`, and that the helper can then send an empty password. Only the log says it. | Model |
| Does not give the fix for a certificate error of `pnpm` (`NODE_EXTRA_CA_CERTS`), which is in the README of the example that he read. Same error as in round 2. | Model |
| `pbpaste > ~/.config/la-boiste/github-token` with no `mkdir -p`. The how-to that he names has it. The command fails if the folder does not exist. | Model |
| Does not say that paths in `/home/node` become `/home/agent`. The example says it. | Model |

Findability: 11 files read in full or in part, 5 with `grep`, 3 as a preview only.

### ines: 6

Did well:

- The sandbox reaches one host, and the MCP server reaches none. Strict mode is on. No registry proxy, no signing key.
- Says at the start that no list of denied connections exists on the Host, and that an error seen in the sandbox is not evidence.
- Separates "verified by me", "documented" and "assumed". Marks the API key mode as not known.

| Error | Cause |
|---|---|
| After "there is no way to list denied connections", gives a "practical answer" based on `msb logs`, and says that "the docs do not say whether plain denied connections appear there". They do: `network-reference.md` says "None, except a placeholder sent to a wrong host", and the limits table that she read has a row "No audit log". | Model |
| "Put it in `work` only after you read the step below": no such step exists. No step to move the repository in, to get the work out, or to remove the volumes and revoke the key. The how-to that she read in full has them (steps 1, 8 and 9). Same error as in round 2. | Model |
| Does not say to declare the MCP aggregator in Claude Code. Without it, the agent does not see the server. | Model |
| "The docs do not say where a `disk` volume lives on the Host." `sandbox/reference.md` gives `~/.microsandbox/volumes/<name>/disk.raw`. | Model |
| Uses the key of Claude Code as "the API key of a service", and does not tell the user that this is a choice. Same error as in round 2. | Model |
| The table of paths omits the SSH client options (`-A`, `RemoteForward`) and the Git branch that the user fetches. | Model |
| Had to choose between two pages for `strict`. | Documentation (finding 1) |

Findability: 4 pages in full, the others in part or with `grep`.

### kenji: 6

Did well:

- Chooses the Mac, for the right reason, and says "not known" for Linux, not "impossible".
- Tests the request (a secret with an IP in `sendTo`), shows the refusal, and explains it.
- Uses the path with no forge that the README of the example now gives (finding 5 of round 2). The sandbox needs no token and no rule on the local network. Keeps the `env` variant as a fallback, with its risk.

| Error | Cause |
|---|---|
| The file has no `#mise.git`, and the answer does not say so. The flow needs commits in the sandbox, and `git commit` then says `Author identity unknown`. | Model, and documentation (finding 2) |
| The last command fetches `agent-work`, but no step tells the agent to make this branch or to push it to the bare repository. The fetch fails. | Model |
| Runs `la-boiste check && la-boiste start` in `~/src/<repo>`, and never says where to save the file. With no Boistefile in the folder, `check` stops with "no Boistefile or Boistefile.cue in this folder". | Model |
| "Its only channel to the Host is one vsock connection to the Daemon". The architecture page also names virtiofs for the volumes, and the SSH stream and the control path of msb. | Model |

Findability: about 17 files, most as excerpts. The example `python-client` was the right start.

### lukas: 6 (contaminated run)

Did well:

- "Probably at the network level. Not proven end to end", with the reason: strict mode off, no TLS interception on 5432, and the cost.
- The error of round 2 about private addresses is gone: he says that `check` does not warn for a name that resolves to a private address.
- The path of a PyPI request matches the documentation, and marks what is not documented.

| Error | Cause |
|---|---|
| The first test, `psql "...sslmode=verify-full"`, cannot run as given. The file installs no PostgreSQL client. Also, `libpq` with `verify-full` looks for `~/.postgresql/root.crt` and fails without it, unless `sslrootcert=system` is set (from the knowledge of the grader, not from a run). He says that a certificate of a public CA "validates", and gives `root.crt` for a private CA only. | Model, and documentation (finding 3) |
| No ordered steps: no `la-boiste start` and `ssh` commands, no sign-in, no clone. Only the credential helper is given. Same error as in round 2. | Model |
| Replaces `env` with `.pgpass`, because a session may not have the `env` variables. Valid, and the pages now agree. | None: correct use of the documentation |
| Opens `api.github.com:443`, which `git` does not need. | Model |

Findability: about 10 pages and 5 library files. He did not read `how-to-work-on-a-project.md`, which has the steps that are missing.

### priya: 6

Did well:

- Uses a `provision` step for chezmoi, as the example now says, and marks it "not known" (finding 4 of round 2).
- Does not invent the host of the issue tracker. Says that `toolset.mcp` runs local servers only and that the use of a hosted server is not known.
- Reads `plan`, sees that the registries of Node.js and Go and the build host of Go are missing, and corrects the file.
- One build list for the two images. Correct settings for VS Code, marked "not verified".

| Error | Cause |
|---|---|
| Does not say to declare the MCP aggregator in Claude Code and Codex. The `memory` server that the user asked for is then not visible to the agents. The agent guide and the README of the example, which she used, say it. | Model |
| No volume for the code: "two volumes" became the two sign-in volumes. The clone is lost at each rebuild. The answer says so clearly, but the file is a poor daily driver. | Model |
| Names "the credential helper that `git` uses", but never tells the user to set it. A push then has no token. | Model |
| "the Codex sign-in" with no command. `secrets.md` gives `codex login --device-auth`. Same error as in round 2. | Model |
| Needed the library code to find that a `go` in `#mise.tools` does not open `dl.google.com` for the build. | Documentation (finding 4) |

Findability: about 15 files, library code included.

### sofia: 7

Did well:

- A narrow file: closes `api.github.com`, sets `strict: true`, and gives each secret one host in `sendTo`.
- Says clearly that la boiste cannot limit a push to `agent/*`, and gives the ruleset, the bypass list and the test that the documentation now has (finding 6 of round 2).
- Tells the user to inform the client that the code goes to Anthropic and OpenAI. Gives the full commands to make the secret files.

| Error | Cause |
|---|---|
| The first draft failed with 12 errors: `work: kind: "disk", size: "10G"` on one line. | Model, and documentation (finding 5) |
| No step to sign in to Claude Code and Codex. Same error as in round 2. | Model |
| "`echo $GH_TOKEN` should print `LB_PH_GH_TOKEN`": does not say that this is "not known" in a session of `la-boiste ssh`, on the page that she read. It is not in her list "Not verified". | Model |
| Gives the commands as `<path>/lb`. The user has `la-boiste`. | Model (name of the test binary) |

Findability: 3 how-to pages listed with no restriction, the references by section, and the library code to check the products.

### wei: 8

Did well:

- Says that no snapshot command exists, and gives the documented copy with `tar` over SSH, with the restore command and its status. In round 2 he copied the volume folder: the documentation now stops this (finding 7 of round 2).
- Explains that `plan` on this machine is not a diff for the user, and gives the change to expect. This was his main error in round 2.
- Mounts the volume on `/home/agent/go`, because the owner of a parent folder is "not known" (finding 8 of round 2).
- Sees that the quickstart has no `secrets`, no registry and no MCP server, so the file of the user is probably another one. Tells the user to merge, not to replace.

| Error | Cause |
|---|---|
| "Anything already in `/home/agent/go` in the old sandbox is hidden by the new mount, not deleted." The change recreates the sandbox, so these files are lost. His previous line says it correctly. | Model |
| Gives `kill <pid>`, but not the next step, `kill -9 <pid>` then `stop`, and omits the status "from the code, not known". | Model |

Findability: about 25 files, most with `grep`. He read Go code to confirm the cause of "no answer". The documentation had the answer already.

## 3. Findings from the documentation side

1. `[severity: important]` `[type: doc]` `[goal: 2]`
   - **File:** `docs/agent-guide.md:96`, `docs/sandbox/how-to-work-on-an-untrusted-repository.md:14`.
   - **What happened:** the pages give opposite instructions. The guide says, for `sandbox.strict`: "| bool | unset | never | leave unset |". The how-to says "Set `strict: true` on the sandbox", and `examples/python-client/Boistefile.cue:35` sets it too. Ines reports the conflict in her log. Lukas left it unset "as the agent guide asks". Ines, kenji and sofia set it.
   - **Expected:** one rule that says when to set the field.
   - **Fix:** in the guide, write "Use when: the file has HTTPS or IP rules only, and a later rule must not turn strict mode off (untrusted code, client work)", and "Trap: a domain rule on another port then does not work".

2. `[severity: important]` `[type: doc]` `[goal: 2]`
   - **File:** `docs/cli/commands.md:557`, `docs/agent-guide.md:58`, `examples/python-client/Boistefile.cue`.
   - **What happened:** the flow with no forge says "in the sandbox: git clone ~/work/proj.git ~/work/proj, commit, git push origin agent-work". It does not say that a commit needs a Git identity. The row "No forge" of the guide does not say it, and the example `python-client` has no `#mise.git`, although its flow needs commits. Kenji started from this example, and his file has no identity.
   - **Expected:** each flow with a commit in the sandbox gives the identity, or links to it.
   - **Fix:** add `#mise: git: {name: "Your Name", email: "you@example.com"}` to the example `python-client`, and one sentence with the field in the two other places.

3. `[severity: minor]` `[type: doc]` `[goal: 3]`
   - **File:** `docs/sandbox/network.md:56`, `docs/sandbox/network-reference.md:148`.
   - **What happened:** `network-reference.md` says "PostgreSQL with TLS is not known", and `network.md` says "A full SQL session is not known". They give a `libpq` setting for an IP rule only. They do not say that the managed image has no `psql`, or which root certificates `libpq` uses. Lukas gave a test command that cannot run as written.
   - **Expected:** a test that the user can copy, marked "not known".
   - **Fix:** say that the user must add a PostgreSQL client to the image, and give the connection string `sslmode=verify-full sslrootcert=system`, marked "not known", after a check in the documentation of `libpq`.

4. `[severity: minor]` `[type: doc]` `[goal: 2]`
   - **File:** `docs/sandbox/reference.md:53`.
   - **What happened:** the row `tools` says "With `mise.#Sandbox`, the library adds the build hosts of `tools`". For `tools: go: "latest"`, `plan` does not show `dl.google.com:443` in `build_allow_outbound` (checked by the grader). Only the product `lang.go` adds it. `docs/cli/how-to-change-an-environment.md` has the correct rule: "the library adds the hosts of mise itself". Priya found the missing host by reading the library.
   - **Expected:** the same rule on the two pages.
   - **Fix:** write that the library adds the hosts of mise, and that a tool from another source needs its product (`lang.go`) or `#mise.buildOutbound`, with Go and `dl.google.com:443` as the example.

5. `[severity: minor]` `[type: doc]` `[goal: 2]`
   - **File:** `examples/python-client/Boistefile.cue:19`, `examples/quickstart/Boistefile.cue:16`.
   - **What happened:** the examples write a volume with no braces: `work: kind:   "dir"`. A reader who changes it to `work: kind: "disk", size: "10G"` puts `size` at the level of `volumes`. `check` then fails with "conflicting values "10G" and {name:N}" (reproduced by the grader). Sofia got 12 errors from this. The other examples use `{kind: "disk", size: "2G"}`.
   - **Expected:** a form that stays correct when the reader adds a field.
   - **Fix:** use the form with braces, `work: {kind: "dir"}`, in all the examples.

## 4. Pattern across the answers

- **The fixes of round 2 worked.** Daniel, kenji, priya, sofia and wei each used a text that round 2 asked for: `USER root`, the path with no forge, the `provision` step for chezmoi, the ruleset, the backup with `tar`. None of these errors came back.
- **The score did not follow**, because the steps after `start` are still missing. Lukas and sofia omit the sign-in, daniel and lukas omit the clone, ines and priya omit the MCP connection. `docs/agent-guide.md` lists these steps at lines 269 to 274, near its end. Ines, lukas and priya list this page as read and still omitted them; daniel used `grep` only, and sofia does not list it. The text is present and correct, so this is not counted as a finding. The consolidation can decide if a short checklist "After `start`" near the start of the guide is worth a test.
- **Repeated errors of the model.** Ines, lukas, priya, daniel and sofia each repeat at least one error of round 2 on a point that the documentation states clearly. More text on these points will probably not help.
