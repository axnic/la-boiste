# Grade of the assistant test, round 2 (202612241144)

Personas: ana, daniel, ines, kenji, lukas, priya, sofia, wei. Mean score: **7.4 / 10** (target: 8 or more). Three of eight reach the target. Round 1 gave 6.9, with two of eight. This file replaces the partial grade of 3 personas.

No answer has an invented field, and all eight files are valid. The points lost are in the instructions: steps missing after `start`, and claims that the documentation does not support.

## 1. Table

| Persona | `check` at the first try | Invented fields | `plan` complete | Score | Round 1 |
|---|---|---|---|---|---|
| ana | Yes | 0 | Yes | 8 | 8 |
| daniel | Yes, with a dummy token and his stand-in Dockerfile | 0 | Yes. `api.github.com` is open and not needed. | 8 | 7 |
| ines | Yes (1 warning: variable not set) | 0 | Yes, narrow. The "service" of the request became the Anthropic API. | 7 | 6 |
| kenji | Yes, with a dummy token (1 warning: local network) | 0 | Yes. The token is in `env`, not in `secrets`: this is the documented limit. | 9 | 7 |
| lukas | Yes, with dummy files (1 warning: strict off). He removed an unused import from a draft. | 0 | Yes. `api.github.com` is open and not needed. | 6 | 7 |
| priya | Yes, with a dummy token | 0 | Partly. The hosted MCP server is not there: the request does not give its host. | 7 | 5 |
| sofia | Yes, with dummy files | 0 | Yes, narrow | 7 | 7 |
| wei | Yes | 0 | Yes | 7 | 8 |

How the grader got these results:

- **First try.** "Yes" means that the delivered file passes and that the log reports no failed `check` caused by the file itself. The transcripts were not read, so it is not proof that the first draft passed.
- **Placeholders.** `check` fails on the delivered files of daniel, kenji, lukas, priya and sofia only because the secret files do not exist. The grader ran `check` and `plan` again with `HOME=<WS>/grade/home`, which holds dummy files. All eight files then pass, and all eight `plan` runs exit with code 0.
- **File graded.** For kenji and lukas, `Boistefile` (the file that the answer names), not the older `Boistefile.cue` in the same folder.
- No MicroVM ran. Each statement about the run time comes from the documentation.

Three problems of the test itself:

- **Files of the stopped run stayed in the folders.** Ines, kenji and lukas had a draft from the run that hit the usage limit. Ines read hers and took `strict: true` of the MCP server from it. Lukas reports his and left it alone. Empty `<WS>/assist/<name>/` before a new run.
- **Two output paths.** Ana, daniel, ines and lukas report a conflict between "write only in `<WS>/assist/<name>/`" and the path of the answer. The start of the ines and lukas answers is about this path, not about the request.
- **Wei ran `status` against the real state directory of this Mac** and describes it in his answer, as in round 1. Give each assistant its own `HOME`.

## 2. Personas

### ana: 8

Did well:

- Says first that a live folder, as with Docker Compose, is not possible, and why. Gives the Git round trip in its place.
- The file opens only the Claude hosts and npm. The commands for the copy in, the port forward and the fetch match the tutorial.
- Adds `libatomic` to the optional Node.js 22 lines. Warns about `.env`, `ssh -A`, the volume folder and `package.json`.

| Error | Cause |
|---|---|
| Says that "the docs do not record the exact commands" of the copy with no forge, "so expect to debug it on first use". The tutorial gives these commands, and the answer copies them. | Documentation (finding 3) |
| Sends the user to step 3 of the README for the commands that install `la-boiste`. The user asked what to type, in order. | Model |
| Does not say that each open host accepts data, so the agent can send the code there. | Model |

Findability: 10 pages read in full or in part, 6 more with `grep`. No detour that changed the result.

### daniel: 8

Did well:

- Reuses the Dockerfile with a separate stage and `target`. The build list is closed and correct for Docker Hub, `apt` and npm.
- Finds that the stage of the documentation needs `USER root` when the dev container ends with `USER node`, and adds it. Warns about paths in `/home/node`.
- Answers "no" for the corporate proxy, quotes the README, and marks the rest as an inference. Says that a fine-grained token was not tested.

| Error | Cause |
|---|---|
| "The renaming works from the docs; I have not run it." The page says "Not known: no build ran with this stage". The end of the answer does say that the build is untested. | Model |
| Does not give the fix for a certificate error of `pnpm` (`export NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem`), which is in the README of the example that he read. | Model |
| Had to repair the stage of the example. | Documentation (finding 2) |
| Opens `api.github.com:443`, which `git` does not need. | Model |

Findability: about 15 files, many as excerpts. The example led directly to the solution.

### ines: 7

Did well:

- The sandbox reaches one host. The MCP server reaches none and has no secret. Strict mode is on, and there is no registry proxy and no signing key.
- Answers the question about the connections correctly: no record exists, on the Host or in `la-boiste logs`. Promises nothing.
- Separates "verified by me", "verified by the docs" and "assumed". Says that the tests of the blocked paths used a prototype.

| Error | Cause |
|---|---|
| Uses the key of Claude Code as "the API key of a service". The answer does not tell the user about this choice: only the log says "Guessed the service". | Model |
| Closes the sign-in hosts, so the agent depends on the API key mode, which is "not known". The answer says so, but gives no way back if it fails. | Model |
| No step to move the repository in, to get the work out, or to remove the volumes and revoke the key after the audit. The how-to that she read in full gives them (steps 1, 8 and 9). | Model |
| Calls the control path of msb "Not an outward path". The table says that the output, which root in the sandbox controls, comes back to the Daemon and the CLI. | Model |
| The table of paths omits the SSH client options (`-A`, `RemoteForward`) and the Git branch that the user fetches. | Model |

Findability: 5 pages in full, about 10 with `grep`. The channels table of `security-model.md` gave most of the list.

### kenji: 9

Did well:

- Chooses the Mac, for the right reason, and says "not known" for Linux, not "impossible".
- Tests the request (a secret with an IP in `sendTo`), sees the refusal, explains it, and uses `env` with a clear warning that the agent can read the token.
- Marks the private address as not known and gives a test for it. Says that plain HTTP shows the token on the network.
- The explanation of the internals is short and correct.

| Error | Cause |
|---|---|
| Step 5 says "Test the network first", but it comes after the clone of step 4. | Model |
| If the private address does not work, the answer stops there. The flow with no forge (the Mac clones from Gitea and pushes to the sandbox) is the documented way around. | Model, and documentation (finding 5) |
| Asks the user to check if `$GITEA_TOKEN` reaches the session, because the pages do not agree. | Documentation (finding 1) |

Findability: about 17 files. The Gitea variant of `examples/python-client` gave the answer almost as it is.

### lukas: 6

Did well:

- "Probably yes" for the connection and the TLS handshake, and "not verified" for the full SQL login. Explains strict mode, its cost, and the IP rule.
- Gives a correct `libpq` setting (`sslmode=verify-full&sslrootcert=system`) and says that it comes from his own knowledge.
- The path of a PyPI request matches the documentation.

| Error | Cause |
|---|---|
| "If the name resolves to a private address, `check` marks the rule as opening the local network." This is false: neither command resolves names. `security-model.md` says "`plan` cannot mark it". The user can trust a warning that never comes. | Model |
| No step after `start`: no `la-boiste ssh`, no credential helper, no clone, no `claude auth login`. The text "The repository is cloned into the volume `work`" reads as if this is automatic. Without the helper, `git` does not send the token. | Model |
| Replaces `env` with `.pgpass` and `uv.toml`, because one page says that `env` is lost and preset 3 uses it. The result is valid, but the detour is long. | Documentation (finding 1) |
| Says that the order of `files` and `provision` is not documented, and adds a `chown` step. `sandbox/reference.md` gives the order and says that the CLI gives the file to `agent`. The step is harmless. | Model |
| Opens `api.github.com:443`, which `git` does not need. | Model |

Findability: about 20 files, library code included. This is the longest path of the round. Two long pages came back cut, and he did not read the rest.

### priya: 7

Did well:

- Finds that `dotfiles` refuses chezmoi, and uses an optional `provision` step, marked "not verified on a MicroVM".
- Does not invent the host of the issue tracker. Says that `toolset.mcp` runs local servers only and that OAuth is out of scope.
- Gives one build list to the two images, so the builder is not made twice. Explains why four volumes are necessary, not two.

| Error | Cause |
|---|---|
| "`codex` sign-in" with no command. `secrets.md` gives `codex login --device-auth` and says that it is not known. | Model |
| Puts the credential helper before `la-boiste ssh`. The helper is a command of the sandbox. Gives a page name, not the command. | Model |
| Connects the MCP aggregator to Claude Code only, not to Codex, and does not say so. | Model |
| The chezmoi step is a guess. The documentation refuses chezmoi and gives no other way. | Documentation (finding 4) |
| Does not say that each open host accepts data. | Model |

Findability: about 20 files. `examples/daily-driver` and `examples/mcp-servers` were the right start.

### sofia: 7

Did well:

- A narrow file: closes `api.github.com` with `false`, and gives each secret one host in `sendTo`.
- Says clearly that la boiste cannot limit a push to `agent/*`, and moves this rule to GitHub.
- States that a host that echoes a header gives the real key back, that the sign-in tokens are readable, and that GitHub accepts data for any account.
- Explains the reach in three sentences, as asked.

| Error | Cause |
|---|---|
| No step to open the sandbox or to sign in to Claude Code and Codex. The sign-in of Codex is also "Not known", and the answer does not say so. | Model |
| "Save it with `chmod 600 <file>`": this command does not create the file. The how-to gives the full commands. | Model |
| Writes the GitHub ruleset from memory, and says that it did not check it. The documentation says only "Add a rule on the forge". | Documentation (finding 6) |
| Does not say that a run with a fine-grained token is not known. | Model |

Findability: 3 pages read in full, 3 in part, the others with `grep`. One page was not read because the output was lost.

### wei: 7

Did well:

- Says that no snapshot command exists and that no field opens a port. Proves the second with a test file, then gives `la-boiste ssh quickstart -L 8080:localhost:8080`.
- Sees that the quickstart has no `secrets`, so the documented cause of the keychain prompt does not explain this case. Does not invent another cause.
- The new volume does not touch the two existing ones. Warns about files outside the volumes and about `volume prune`.

| Error | Cause |
|---|---|
| "expect: 4 to add, 1 to build". This is the plan of an environment that does not exist. For the environment of the user, `plan` shows only the changes: the new volume, and a changed sandbox. A user who sees another count, or who reads "4 to add" as new volumes, can fear a loss of data. This is the main question of the request. | Model |
| The snapshot is a `cp` of the volume folders in `~/.microsandbox/volumes/`, and the way back is a copy into them. The documented way is `tar` over SSH. The answer says that its way is not tested, and names the documented one second. | Model, and documentation (finding 7) |
| Gives `kill` and `kill -9` as "the docs say", and omits their status "from the code, not known". | Model |
| Does not know who owns `/home/agent/go`, the parent folder of the new mount. | Documentation (finding 8) |

Findability: about 22 files, most with `grep`. The troubleshooting page answered the two problems directly.

## 3. Findings from the documentation side

1. `[severity: important]` `[type: doc]` `[goal: 2]`
   - **File:** `docs/sandbox/reference.md:155`, `docs/sandbox/how-to-work-on-a-project.md:119`, `docs/agent-guide.md:221`.
   - **What happened:** the pages do not agree about the variables in a session of `la-boiste ssh`. The reference says "Not known" for `secrets` and for `env`. The how-to says "in the sandbox, `echo $GH_TOKEN` prints `LB_PH_GH_TOKEN`". `docs/verification.md:120` says "Verified" for a clone and a push with the credential helper, which reads `$GH_TOKEN`. Preset 3 uses `env: PGPASSWORD` with no caveat, while `docs/sandbox/network.md:56` says that the session "may not have the `env` variables". Lukas replaced `env` with files. Kenji gave the doubt to the user.
   - **Expected:** one answer to "does my session see `secrets` and `env`?".
   - **Fix:** in the table of the reference, use the verified clone and push as the evidence for `secrets`, keep "not known" for `env` only if no run shows it, and link preset 3 to this table. A replay of `la-boiste ssh`, then `printenv`, closes the point for `env`.

2. `[severity: important]` `[type: doc]` `[goal: 2]`
   - **File:** `examples/custom-dockerfile/README.md:40`.
   - **What happened:** the stage starts with "FROM devcontainer AS agent", then runs `apt-get` and `usermod`. The text above it says "your dev container, unchanged". A dev container often ends with `USER node`, so these commands do not run as `root`, and the last user is not `root`, which the same page requires. Daniel added `USER root` himself.
   - **Expected:** a stage that works when the dev container ends with another user.
   - **Fix:** add `USER root` after `FROM devcontainer AS agent`, and say that paths in `/home/node` (`PATH`, `PNPM_HOME`) must change to `/home/agent`.

3. `[severity: minor]` `[type: doc]` `[goal: 3]`
   - **File:** `docs/getting-started.md:3`, `docs/verification.md:13`.
   - **What happened:** the tutorial says "Seen, no command recorded: the copy in and out with Git and no forge". Ana understood that the documentation does not give the commands, and told the user to expect to debug them.
   - **Expected:** a status that a reader cannot take for a missing instruction.
   - **Fix:** in the tutorial, write that the maintainer saw these steps work once, but did not keep the commands of that run.

4. `[severity: minor]` `[type: doc]` `[goal: 3]`
   - **File:** `docs/sandbox/reference.md:52`, `examples/daily-driver/README.md:5`.
   - **What happened:** the pages say "It is not a stow or chezmoi repository" and stop there. Priya wrote a `provision` step from a guess (`su -l agent`, `mise exec -- chezmoi init --apply`).
   - **Expected:** what a user of chezmoi or stow must do.
   - **Fix:** add one sentence: run the tool by hand in the sandbox after each `start` that recreates it, or in an optional `provision` step, marked "not known".

5. `[severity: minor]` `[type: doc]` `[goal: 2]`
   - **File:** `examples/python-client/README.md:28`.
   - **What happened:** the section "Variant: a forge on your local network" ends with "Not known: all of this variant" and gives no other way. Kenji tells the user that, if the test fails, the project cannot use this Gitea from the sandbox.
   - **Expected:** the way that needs no rule on the local network and no token in the sandbox.
   - **Fix:** link to "Files and code in and out with no forge" in `docs/cli/commands.md`: the Host clones from the forge, pushes to the sandbox, and fetches the branch back.

6. `[severity: minor]` `[type: doc]` `[goal: 2]`
   - **File:** `docs/security-model.md:181`, `examples/python-client/README.md:46`.
   - **What happened:** the limit is clear, but the action is only "Add a rule on the forge that refuses the token on each branch except `agent/*`." Sofia wrote the GitHub steps from memory.
   - **Expected:** the steps for GitHub, or a link to them.
   - **Fix:** add a link to the GitHub page about rulesets, in one place, and point the other pages to it.

7. `[severity: minor]` `[type: doc]` `[goal: 2]`
   - **File:** `docs/cli/how-to-change-an-environment.md`, step 4 and "Go back to the previous configuration", and `docs/cli/commands.md:570`.
   - **What happened:** the backup of a volume needs three places: the how-to, the `tar` command in `commands.md`, and the restore command in the how-to. No page says if a copy of the volume folder on the Host is correct. Wei chose that copy.
   - **Expected:** the full backup command where the user needs it, and a clear answer about the copy of the folder.
   - **Fix:** in step 4, give the `tar` command for the volume `work`, and say if a copy of `~/.microsandbox/volumes/<env>_<volume>` with the environment stopped is supported or not known.

8. `[severity: minor]` `[type: doc]` `[goal: 2]`
   - **File:** `docs/sandbox/tutorial-custom-image.md:50`, `docs/sandbox/reference.md:98`.
   - **What happened:** the pages say that the CLI gives the volumes under `/home/agent` to `agent`. They do not say who owns a parent folder that the mount creates, for example `/home/agent/go` for a volume on `/home/agent/go/pkg/mod`. If `root` owns it, `go install` cannot write in `~/go/bin`. Wei could only tell the user to check.
   - **Expected:** the owner of the parent folders, because a cache volume is a common need.
   - **Fix:** state it in the reference, or mark it "not known" until a replay, with a mount on `/home/agent/go` as the safe example.

Finding 1 of the partial grade (`libpq` and `psql` for a remote database) is not in this list: the new answer of lukas gives a correct setting. The documentation still says nothing about the root certificate, and the setting came from the knowledge of the model.

## 4. Pattern across the answers

Lukas and sofia give no complete list of steps after `start`, and priya gives it out of order. `docs/agent-guide.md` has these steps in the section "Output", after the presets and the traps. Lukas read lines 150 to 260 only, so he stopped before them. Sofia read the full page and still omitted them, so the cause is not only the position. No finding: the evidence is one persona.
