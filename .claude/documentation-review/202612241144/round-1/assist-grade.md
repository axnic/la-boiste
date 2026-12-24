# Grade of the assistant test, round 1 (202612241144)

Personas: ana, daniel, ines, kenji, lukas, priya, sofia, wei. Mean score: **6.9 / 10** (target: 8 or more). Two of eight reach the target.

## 1. Table

| Persona | `check` at the first try | Invented fields | `plan` complete | Score |
|---|---|---|---|---|
| ana | Yes | 0 | Yes | 8 |
| daniel | Yes (stand-in Dockerfile and dummy token) | 0 | Yes. `api.github.com` is open and not needed. | 7 |
| ines | Yes (1 warning: variable not set) | 0 | No. The sign-in hosts of Claude Code are closed, and the MCP server is a stub. | 6 |
| kenji | Yes, with a placeholder token file (1 warning: local network) | 0 | Yes, but `uv sync` can need more hosts | 7 |
| lukas | Yes, with placeholder files (1 warning: strict off) | 0 | Yes | 7 |
| priya | Yes, with a placeholder token file | 0 | No. `libatomic` is missing, so Node.js is expected to fail. | 5 |
| sofia | Yes, with placeholder files | 0 | Yes, narrow | 7 |
| wei | Yes | 0 | Yes | 8 |

How the grader got these results:

- **First try.** The transcripts of the assistants are not available. "Yes" means that the delivered file passes and that the log of the assistant reports no failed `check` of its own file. It is not proof that the first draft passed. Lukas reports that he removed an unused import from a first draft.
- **Placeholders.** `check` fails on the delivered files of daniel, kenji, lukas, priya and sofia because the secret files do not exist. For daniel, the Dockerfile is missing too. The grader ran `check` and `plan` again with `HOME=<WS>/grade/home`, which holds dummy secret files, and with the stand-in Dockerfile of daniel. For ines, `SERVICE_API_KEY=dummy` was set. All eight files then pass `check`, and all eight `plan` runs exit with code 0.
- No MicroVM ran. Each runtime failure below comes from the documentation, not from an observation.

Two problems of the test itself:

- **Lukas read `personas/lukas.md` and `agents/persona.md`.** His sections 4 to 7 answer the questions of the persona file, not the request. His score is less reliable than the others. The assistants can read all of `<WS>`; the prompt only points them to `<WS>/repo`.
- **Wei ran `status`, `list` and `plan` against the real state directory of the maintainer.** His answer thus describes a stopped `quickstart` environment of this Mac, owned by a deleted `/tmp/lbverify/Boistefile.cue`. A separate `HOME` for each assistant prevents this.

## 2. Personas

### ana: 8

Did well:

- Says in the first paragraph that a live folder, as with Docker Compose, is not possible, and why. Gives the Git round trip in its place.
- Adds `libatomic` for Node.js, opens no forge, and gives the port forward, the way to get the work back, and the warning about the volume folder.
- Lists what is not known (port forward of Fastify, CA variable in `la-boiste ssh`).

| Error | Cause |
|---|---|
| Step 1 runs `cd ~/fastify-sandbox`, but no step makes this folder or saves the file in it. | Model |
| Gives only the msb install that needs `gh`, and does not say how to get `gh`. The README has a one-line install. | Model |
| Sends the user to the README for the commands that install `la-boiste`. | Model |

Findability: about 10 pages, no real detour. The limit on folders is easy to find.

### daniel: 7

Did well:

- The answer on the corporate proxy is correct, direct and quoted from the README.
- Correct use of `#install: false`, a closed build list with the three Docker Hub hosts, and `root` as the last user.
- Saw that `node:22-bookworm` already has a user with uid 1000 (`node`), and did not copy the `adduser` line of the tutorial, which is for Alpine and Wolfi.

| Error | Cause |
|---|---|
| The block to append renames `node` to `agent` in the Dockerfile that the dev container also uses. A `remoteUser: node` in `devcontainer.json` then breaks. The answer does not warn about it, and does not propose a separate stage or file. | Model and documentation (finding 6) |
| Did not find `examples/custom-dockerfile`, which is exactly this scenario. Rebuilt it from the tutorial and the CUE sources, with a web fetch. | Documentation (finding 6) |
| Does not set `DISABLE_AUTOUPDATER=1`, which the tutorial sets. | Model |
| Did not run `plan`. | Model |

Findability: 9 pages, 5 source files and one web page.

### ines: 6

Did well:

- States clearly that no record of the network attempts exists, and quotes the pages. No invented promise.
- Separates what it ran, what the maintainer verified, and what is assumed. The exfiltration table is good.
- Found two real defects (findings 1 and 4).

| Error | Cause |
|---|---|
| Chooses the sign-in of Claude Code with an account, then closes `claude.ai` and `platform.claude.com`, the hosts of this sign-in. The agent is expected not to sign in. The answer says only that "startup may fail". | Model. `secrets.md` line 199 says what the two hosts are for. |
| The steps give no sign-in, and no command to connect Claude Code to the MCP aggregator. | Model for the sign-in, documentation for MCP (finding 5) |
| The MCP server is a stub (`ENTRYPOINT ["cat"]`) and cannot work. The answer says so. | Model |
| The exfiltration list omits the control path of msb: output that the sandbox chooses reaches the Daemon and the terminal. | Model. The table of channels in `security-model.md` has it. |

Findability: about 20 files, Go code included. Long detours to settle the contradictions of findings 1 and 4.

### kenji: 7

Did well:

- Chooses the Mac mini for the correct reason (no MicroVM ran on Linux).
- Refuses to put the token in `secrets`, explains why (IP address, plain HTTP), and says that the agent can read it.
- Correct IP rule with `strict: true`. The explanation of the internals is short and correct.

| Error | Cause |
|---|---|
| Gives `uv sync` as a sure step. The library page says that `uv` with no `--python` needs four more hosts at run time and did not work in the test without them. The file does not open them and does not set `UV_PYTHON_DOWNLOADS`. | Documentation (finding 3) |
| Does not say that the token crosses the home network in clear text, because Gitea uses plain HTTP. | Model |

Findability: 19 files. The variant for a local Gitea server in `examples/python-client/README.md` answered the hard part.

### lukas: 7

Did well:

- Correct explanation of strict mode off, of the TLS that msb does not intercept on port 5432, and of the password that the agent can read.
- Found the `uv` trap and set `UV_PYTHON_DOWNLOADS: "never"`. Closed `api.github.com`.

| Error | Cause |
|---|---|
| Says that the docs verified TCP on other ports "for SSH and telnet on other ports, not for PostgreSQL". This is false: `network-reference.md` line 145 has a PostgreSQL test on port 5432 (the server answers with strict off). | Model (read lines 1 to 140 only) and documentation (finding 8) |
| Says that it is "not documented" whether msb keeps the token on disk. `secrets.md` lines 5 and 23 to 33 say that msb keeps it in the login keychain. | Model (read the page through `grep`) |
| The diagram starts at step 3, but the text refers to "steps 1–4". | Model |
| `PGSSLROOTCERT=system` needs libpq 16 or later. The file sets it with no check of the version. The answer says that it is not tested. | Model |

Findability: 12 pages, most of them in parts. See the note about the persona file in section 1.

### priya: 5

Did well:

- Refuses the two requests that are out of scope, with the correct reason: a chezmoi repository is not accepted, and la boiste does not run the OAuth of an MCP server.
- Explains why four volumes are necessary. Copies the memory server with its build context. Correct `sendTo` for `gh`.

| Error | Cause |
|---|---|
| Uses `lang.node.#use` with no `packages: {libatomic: true}`. The library page says that Node.js "did not work in the test without it". `check` and `plan` say nothing. | Documentation (finding 2) |
| No command to declare the memory server in Claude Code and Codex. The agents thus do not see it. | Documentation (finding 5) |
| No `git` credential helper and no sign-in step. The agent guide gives both under "Output". | Model |
| VS Code: omits `remote.SSH.configFile` (or the `Include` line), so VS Code does not find the host. | Model |
| Tells the user to check `tmux` inside the sandbox after `start`. If `tmux` does not resolve, the build fails and there is no sandbox. | Model |

Findability: 11 pages and 5 partial reads.

### sofia: 7

Did well:

- Started from the correct example, then made it narrower (`api.github.com` closed, `UV_PYTHON_DOWNLOADS: "never"`).
- Says that la boiste cannot limit a push to `agent/*`, and gives the solution: a ruleset on GitHub.
- Clear about the data that can still leave, and about the sign-in tokens.

| Error | Cause |
|---|---|
| Says that a `git push` with a placeholder "is not verified on a MicroVM". This is false: `verification.md` line 154 marks the clone and the push as verified. | Documentation (finding 7) |
| Gives `codex login --device-auth` as a sure step. The docs mark it "Not known", and say to turn on the device code first in the settings of ChatGPT. | Model |
| Had to choose between two rules about `strict`. | Documentation (finding 9) |

Findability: about 20 files. Six CUE sources were read to settle contradictions.

### wei: 8

Did well:

- Correct cause and actions for `no answer` and for the keychain prompt.
- Good deduction: the quickstart file needs none of the three services and has no `secrets`, so the running environment uses another file.
- Says that there is no snapshot command and gives a correct copy with `tar`, a rollback, and the warning about `volume prune`.
- Correct `disk` volume of 10G, and `-L` for port 8080.

| Error | Cause |
|---|---|
| Does not warn that the files copied out of the sandbox can run code on the Host. | Model. `commands.md` says it next to the `tar` commands. |
| Does not link the two symptoms. A recent update of la boiste can explain both (old Daemon, new code signature). | Model |
| Keeps 2 CPUs and 2G for Go and golangci-lint. The agent guide gives 4 CPUs and 8G for a compiler. | Model |
| Part of the answer is about the environments of the maintainer's Mac. | Test method (see section 1) |

Findability: about 20 files. The troubleshooting page answered two of the four questions directly.

## 3. Findings from the documentation side

Paths are relative to the root of the repository. The severity is the opinion of the grader.

1. `[severity: important]` `[type: doc]` `[goal: 2]` **An example that `check` refuses.**
   - File: `docs/sandbox/secrets.md` lines 113 and 116. The same old form is in `docs/agent-guide.md` lines 55 and 93, and in `docs/sandbox/how-to-describe-the-access-of-an-environment.md` line 61 (which also names `boiste.claude` and `boiste.codex`).
   - What happened: the example has `allowOutbound: ["api.example.com:443"]` and `sendTo: ["api.example.com"]`. The grader ran it: `this field is a set: write {"value": true} instead of ["value"]`. Seen by ines.
   - Expected: an example that passes `check` as it is.
   - Fix: write `{"api.example.com:443": true}` and `{"api.example.com": true}`, and change the other lines to the set form.

2. `[severity: important]` `[type: doc]` `[goal: 2]` **The need for `libatomic` is not next to the Node.js helper.**
   - File: `docs/agent-guide.md` line 113 (row `(lang.node & {#version: "22"}).#use`).
   - What happened: this row does not name `libatomic`. The fact is in another row (line 116, for `#mise.tools`), and in `docs/boiste-library.md` line 477: "It did not work in the test without it." Priya read both pages and missed it. Ana found it.
   - Expected: the row to copy gives a Node.js that works.
   - Fix: add `#mise: packages: libatomic: true` to the row of `lang.node`.
   - For the maintainer: `lang.node.#use` can add the package itself. The trap then disappears.

3. `[severity: important]` `[type: doc]` `[goal: 2]` **`uv sync` is given as a normal step, but another page says that it needs more hosts.**
   - File: `examples/python-client/README.md` line 24 ("clone the repository and run `uv sync`"), and `docs/agent-guide.md` line 54, against `docs/boiste-library.md` line 476.
   - What happened: the library page says that `uv` with no `--python` needs `github.com`, `mise-versions.jdx.dev`, `release-assets.githubusercontent.com` and `tuf-repo-cdn.sigstore.dev` at run time, and "it did not work in the test without them". The example does not open them all. The agent guide names only `uv python install`. Preset 3 opens two of the four. Kenji gave `uv sync` as sure; lukas found the trap; sofia avoided it from her own knowledge.
   - Expected: the example and the preset work with `uv sync`, or say what to add.
   - Fix: add `env: UV_PYTHON_DOWNLOADS: "never"` to the example and to preset 3, name it in line 54 of the agent guide, and mark the result "not known" until a run.

4. `[severity: important]` `[type: product]` `[goal: 3]` **`plan` shows a closed build as open.**
   - File: `internal/plan/plan.go`, `case len(b.AllowOutbound) == 0`, against `docs/sandbox/reference.md` line 32 ("An empty set is closed too").
   - What happened: with `build: allowOutbound: {}`, `plan` prints `build_allow_outbound = the whole public Internet (no list)`. `netOf` in `internal/image/builder.go` closes the network for a set that is present and empty. Reproduced by the grader with the file of ines. No build was run.
   - Expected: `plan` shows an empty list, as it does for `allow_outbound = []   # no network`.
   - Fix: test `b.AllowOutbound == nil` for the open case, and show the empty set as closed.

5. `[severity: important]` `[type: doc]` `[goal: 2]` **The agent guide does not say to declare the MCP aggregator in the agent CLI.**
   - File: `docs/agent-guide.md` lines 68 and 99, and the steps after `start` (lines 263 to 269).
   - What happened: the command `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp` is only in `examples/mcp-servers/README.md`, section "Connect the agent" (line 53). The guide links the `Boistefile.cue` of the example, not its README. Priya and ines both gave an MCP server that the agent never sees.
   - Expected: the steps after `start` include it when the file has an MCP server.
   - Fix: add one step after `start` with a link to "Connect the agent".

6. `[severity: important]` `[type: doc]` `[goal: 2]` **The dev container scenario is hard to find, and it covers only a Wolfi base.**
   - File: `docs/sandbox/tutorial-custom-image.md` lines 43 and 52; `examples/custom-dockerfile/README.md` line 9.
   - What happened: neither the README, `docs/README.md`, `llms.txt`, the agent guide nor the tutorial links `examples/custom-dockerfile`. In the user pages, only `examples/README.md` leads to it. The example and the tutorial use `adduser -D` on Wolfi. A usual dev container base (`node:22-bookworm`) is Debian and already has the uid 1000. The tutorial says only "Do not create another user before `agent`." Daniel had to invent the rename, which can break the dev container.
   - Expected: one path from "I have a dev container" to a file that works.
   - Fix: link the example from the tutorial and the agent guide, and add a short part for a Debian base whose uid 1000 is taken, in a separate stage, so that the dev container does not change. Mark it "not known" until a run.

7. `[severity: important]` `[type: doc]` `[goal: 3]` **Two pages contradict each other about a placeholder in a base64 header.**
   - File: `docs/boiste-library.md` line 451 and `docs/sandbox/how-to-use-a-private-registry.md` line 131 ("msb does not replace a placeholder inside a base64 header"), against `docs/sandbox/secrets.md` line 139 ("msb replaces the placeholder inside the base64 text") and `docs/verification.md` line 154 (verified for `git`). The error text in `internal/config/boiste/mise/lang/use.cue` line 107 has the false reason too.
   - What happened: sofia told the user that a verified push is not verified.
   - Expected: one statement.
   - Fix: keep the statement of `secrets.md`, and give the real reason for the refusal of a token for pip, uv and Go, or "not known".

8. `[severity: minor]` `[type: doc]` `[goal: 2]` **The PostgreSQL result is hidden in a paragraph about Git.**
   - File: `docs/sandbox/network-reference.md` line 145.
   - What happened: the paragraph starts with "Git over SSH:" and holds the PostgreSQL test. The table of protocols names only "SSH, telnet", and the table of results has no PostgreSQL row. Lukas stopped before this line and said that PostgreSQL was not verified.
   - Expected: a reader who looks for a database finds the result in the tables.
   - Fix: add a PostgreSQL row to the table of test results, and name it in the table of protocols.

9. `[severity: minor]` `[type: doc]` `[goal: 2]` **Two rules for `strict`.**
   - File: `docs/agent-guide.md` line 96 ("never", "leave unset"), against `docs/sandbox/how-to-work-on-an-untrusted-repository.md` line 14 ("Set `strict: true`") and `examples/python-client/Boistefile.cue` line 35.
   - What happened: sofia hesitated and chose alone.
   - Expected: one rule, with its exception.
   - Fix: in the agent guide, write "leave unset; `true` for an untrusted repository or the narrowest network".

10. `[severity: minor]` `[type: doc]` `[goal: 3]` **The limit on branches is only in one example.**
    - File: `examples/python-client/README.md` line 34 ("The token limits the repository, not the branch"). The table "Known limits" of `docs/security-model.md` (line 159) does not have it.
    - What happened: sofia found it because she started from this example. A reader who starts from the how-to or from the security model does not see it. `decisions.md` says to state it as a limit.
    - Expected: the limit is in the full list of the known limits.
    - Fix: add one row to "Known limits", with the solution (a branch rule on the forge).

11. `[severity: minor]` `[type: doc]` `[goal: 3]` **"Block and log" does not say where the log is.**
    - File: `docs/sandbox/secrets.md` line 166, against `docs/security-model.md` line 184 ("No record of the network requests exists, allowed or denied").
    - What happened: ines looked in the experiments to learn if a refused secret leaves a trace, and gave an `msb logs` command that she did not run.
    - Expected: the page says where the line goes, or that it is not known.
    - Fix: add the place of the log line to line 166, and name this exception in the "No audit log" row.

## 4. What works for a weak model

- No assistant invented a field, and all eight files are valid. The agent guide, the examples and the errors of `check` do their work.
- No assistant promised a mount of a Host folder, a log of the network requests, a limit on branches or the support of a proxy. These limits are easy to find.
- `docs/cli/troubleshooting.md` gives the cause and the action in one place.
- The credential helper for `git` and the warning about the volume folder were copied correctly by most assistants.

The main weakness is a fact that is necessary at run time but absent from the row, the preset or the example that the assistant copies (findings 2, 3 and 5). `check` and `plan` do not show these errors.
