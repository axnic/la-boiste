The report is saved at the path you gave. Lukas scores the documentation 6/10 and his product confidence is 5/10. `replays/` is empty, so nothing in stage B could be compared with a real run. The full report follows.

# Report: Lukas, platform engineer (run 202612241144, round 1)

## 0. Context check

1. Notes about la boiste in my context before I read the clean copy: **no**. My context held the user's general instructions (CLAUDE.md, RTK.md, NONO.md) and tool notes. None describes la boiste.
2. Files read outside `<WS>`: **no**. I listed the names in the report folder (`assist/`, `logs/`) and did not open them.

Reliability notes:

- My first listing showed the file names of the whole workspace, so I saw page names before a link led me there.
- After the simulated reading, I cross-checked pages that Lukas does not open. Section 3 marks them, and facts found only there are not credited to him.
- `<WS>/replays/` is **empty**. Every step of stage B is a replay gap.

## 1. Verdict

"The network pages are honest and precise, and they name what was not tested. But I needed five pages to get the whole picture, and the documentation contradicts itself on the exact points I care about: `uv` at run time, the environment of my SSH session, and the substitution of a Basic auth token."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 6 | `check` passes with no guess on syntax, but the run ends just over the 40 minutes. The resulting file probably lacks hosts for `uv sync`, and only a note in the library reference says so. |
| Ease | 6 | The parts of the design are spread over the architecture, network, network reference, security model and sandbox reference pages. |
| Clarity | 6 | Strict mode is very clear. Three contradictions touch my scenario (findings 1, 2, 3), and one documented example fails `check`. |
| Time | 6 | About 41 minutes to the `plan` output, about 55 with stage B. |

**Product confidence: 5/10.** Steps that limit it:

- A full SQL login through a domain rule: the documentation says "not known". Only the 8-byte `SSLRequest` was tested, and that server answered `N` (no TLS). My server requires TLS.
- `uv sync`: "not run".
- The environment of a `la-boiste ssh` session (`SSL_CERT_FILE`, `PGPASSWORD`): "not known".
- A closed build with `python`: "not known".
- Clone and push with a fine-grained token: "not known" (verified with a broad token).
- No replay exists for any step.

## 3. Reading log

Speeds: 260 words/min careful, 750 words/min skim. Each page change adds 0.5 min.

| # | Page | Words | Words read | Mode | Min (with page change) |
|---|---|---|---|---|---|
| 1 | README.md | 1496 | 1496 | skim | 2.0 |
| 2 | docs/architecture.md | 1729 | 1729 | careful | 7.2 |
| 3 | docs/technical-choices.md | 2069 | 1200 + 869 | careful + skim | 6.3 |
| 4 | docs/sandbox/network.md | 2209 | 1400 + 809 | careful + skim | 7.0 |
| 5 | docs/sandbox/network-reference.md | 3841 | 1300 + 1500 | careful + skim (Rules, Strict mode) | 7.5 |
| 6 | docs/agent-guide.md, preset 3 | 3071 | 150 | careful | 1.1 |
| 7 | docs/sandbox/how-to-work-on-a-project.md, token section | 1798 | 500 | careful | 2.4 |
| | Searches before the result: 3 (`5432`, `uv`, `GH_TOKEN`) | | | search | 0.9 |
| | Write the file, make two value files, `check`, `plan` | | | action | 6.5 |
| | **Subtotal: `plan` read** | | | | **40.9** |
| 8 | docs/sandbox/secrets.md (Summary, Behavior) | 3134 | 400 + 450 | careful + skim | 2.6 |
| 9 | docs/sandbox/reference.md (Environment variables) | 5306 | 700 | careful | 3.2 |
| 10 | docs/cli/commands.md (`ssh`, `rebuild`) | 9997 | 350 | careful | 1.8 |
| 11 | docs/security-model.md (MicroVM boundary, No route) | 6002 | 330 | careful | 1.8 |
| 12 | docs/verification.md (status rows) | 8104 | 300 | search + careful | 1.5 |
| R1 | network-reference.md | | | return | 1.0 |
| R2 | architecture.md | | | return | 1.0 |
| | Searches: 4 (`SSL_CERT_FILE`, `base64`, `sshd`, `builder`) | | | search | 1.2 |
| | **Total** | | | | **55.0** |

The times are estimates from the parameters, not measures.

- Reading: 44.4 min. Searches: 2.1. Returns: 2.0. Actions: 6.5. **Total: 55.0 min against 40.**
- Time to the first concrete result (`check` passes): about 40 min. The budget ends while he reads the plan.
- Different pages: 7 before the first result (limit 10), 12 in total. Returns: 2.
- Wait time: 0 min measured, because there is no replay. The tutorial says that the first build took "about 1 minute" on the test Mac. The README says "some minutes".

**Path:** README → architecture → technical choices → network → network reference → agent guide (preset 3) → how to work on a project → [file, `check`, `plan`] → secrets → sandbox reference → *return* network reference (what the CA row says about `uv`) → commands → security model → *return* architecture (compare its channel claim with the security model) → verification.

**Opened by the reviewer only, for cross-checks:** boiste-library.md, examples/python-client, troubleshooting.md, how-to-allow-a-domain.md, how-to-change-an-environment.md, getting-started.md (steps 5 and 6), daemon/reference.md (Process, Services), glossary.md (search hits).

**Hidden critical information**

- `docs/boiste-library.md:476`: `uv` with no `--python` needs four more hosts at run time. It sits in "Notes from the tests", under "The registries", in a page of 6137 words. Lukas uses `lang.python.uv.#use` from the preset and never opens this page.

**Information found too late**

- `docs/sandbox/reference.md:157`: `env` values do not reach a login shell as `agent`, and the case of `la-boiste ssh` is not known. He learns it after he wrote `PGPASSWORD` in `env`, as network.md advises.
- `docs/security-model.md:43`: volumes use virtiofs, and msb runs each MicroVM as a Host process with the rights of the user. An architecture page should say this.

## 4. Assistant moments

One moment, at about minute 40. The budget is used, the file passes `check`, and he is not sure that `uv sync` and the database will work. Page: `docs/sandbox/network-reference.md`. He pastes his standard request:

```text
I want an as-code sandbox for a Python project (uv) with Claude Code, a private GitHub repository (token as a secret, not in the VM), PyPI, and a remote PostgreSQL database `db.example.com:5432` (TLS) for the tests. Use the documentation of "la boiste" (current folder). Write the Boistefile, tell me if the access to the database will work and why, and draw the path of a request from the sandbox to PyPI.
```

What can mislead an assistant:

- `docs/sandbox/secrets.md:113` and `:116` use the list form that `check` refuses.
- Preset 3 and the agent guide give the hosts for `uv python install`, but not the longer list of `boiste-library.md:476`.
- Preset 3 has no GitHub token. The assistant must merge it with preset 1.
- Two pages say that msb does not replace a placeholder in Basic auth. An assistant can conclude that `git push` with a token fails.

## 5. Stage A: success for `check` and `plan`, doubt for `uv sync`

Files in `<WS>/work/lukas/`:

- `Boistefile.cue`: the main file.
- `gh-token`, `db-password`: files with dummy values.
- `strict/Boistefile.cue`: variant with an IP rule and `strict: true`.
- `stale/Boistefile.cue`: the example of `secrets.md`, tested as written.

The core of the main file:

```cue
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use &
	lang.python.uv.#use &
{
	#mise: git: {name: "Lukas Becker", email: "lukas@example.com"}
	mounts: "/home/agent/work": volumes.work
	allowOutbound: "db.example.com:5432": true
	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: "github.com": true
	}
	env: PGPASSWORD: from: file: "./db-password"
}
```

| Run | Result |
|---|---|
| `check`, value files missing | Exit 1, two errors `the file does not exist`. The documentation announces this. |
| `check`, files present | Exit 0. `Result: 7 passed, 1 warning, 1 skipped. pydb can start.` The same counts as preset 3. |
| `plan` | Exit 0. `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` |
| `check`, IP rule and `strict: true` | Exit 0. `Result: 8 passed, 1 skipped. pydb is ready: la-boiste start` |
| `check`, example of `secrets.md:111-119` | Exit 1. `this field is a set: write {"value": true} instead of ["value"]` |

`plan` shows what he wants:

- Eight outbound rules: three for Claude, two for GitHub, two for PyPI, and `db.example.com:5432   # needs strict off`.
- `strict_hostnames = false`.
- `GH_TOKEN` with `send_to = ["github.com"]`, with no value.
- Two writable volumes, `work` and `claude`.
- A separate `build_allow_outbound` list.

What he guessed:

- That the PyPI hosts are enough for `uv sync`. `boiste-library.md:476` suggests that this is wrong.
- That `PGPASSWORD` and `SSL_CERT_FILE` are visible in a `la-boiste ssh` session.
- That the PostgreSQL client negotiates TLS end to end. The documentation supports it (no interception outside port 443), but it was not tested with PostgreSQL.

## 6. Stage B: commands in order

No replay exists, so the column "Replay" is a gap for each step.

| # | Command | What the documentation says | Status in the documentation | Replay |
|---|---|---|---|---|
| 1 | `la-boiste start`, then `y` | Shows the changes, asks `Validate N change(s) and N build(s)? [y/N]`, builds in about 1 minute on the test Mac | A closed build with `python` is not known | Gap |
| 2 | `la-boiste ssh` | Opens a shell as `agent` | `-L` and the path are verified; the variables of the session are not known | Gap |
| 3 | `claude` | Shows a URL, paste the code | Sign-in verified | Gap |
| 4 | `git config --global credential.https://github.com.helper '!f() { echo username=<user>; echo "password=$GH_TOKEN"; }; f'` | Run again after each `start` that rebuilds or recreates | Verified with a broad token | Gap |
| 5 | `git clone https://github.com/<owner>/<project> ~/work/<project>` | Works with the placeholder | Verified with a broad token | Gap |
| 6 | `cd ~/work/<project> && uv sync` | "`uv sync` uses the same settings (not run)" | Not run | Gap |
| 7 | `uv run pytest` against `db.example.com:5432` | A domain rule works with strict off | Only `SSLRequest` verified; full login not known | Gap |
| 8 | `git push origin <branch>` | Same helper as the clone | Verified with a broad token | Gap |
| 9 | `exit`, then `la-boiste rebuild` | New root file system. "Only the declared volumes stay." | Rebuild verified by tests of the image package | Gap |
| 10 | `la-boiste ssh -- ls /home/agent/work` | The clone is there. The credential helper is gone. | Stated clearly | Gap |

If step 6 fails with `UnknownIssuer`, `troubleshooting.md:135` gives the fix (`SSL_CERT_FILE` or `--tls-ca-store system`). If it fails on DNS, that page names two hosts, not the four of `boiste-library.md:476`.

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | Managed image, Claude Code + `python` 3.13 + `uv`, closed build, one secret | Build success, duration, any keychain dialog, final message |
| `la-boiste ssh`, then `env` | Same environment, interactive session, and `la-boiste ssh -- env` | Presence of `SSL_CERT_FILE`, `PGPASSWORD`, `GH_TOKEN` |
| `uv sync` | Project with a lock file, only the PyPI hosts and `github.com:443` open | CA trust, which interpreter `uv` selects, any denied host |
| `uv run pytest` or `psql` | Server that requires TLS, domain rule, strict off | TLS handshake with the real certificate, login, one query |
| Same | IP rule, `strict: true`, `hostaddr=<ip>` and `host=<name>` | The same, with certificate check |
| `git clone`, `git push` | Private repository, fine-grained token | Success, and `$GH_TOKEN` still `LB_PH_GH_TOKEN` |
| `la-boiste rebuild` | Clone in the volume `work` | Prompts, duration, clone present, sign-in of Claude Code kept |

## 8. Answers to the questions

**1. The components, in my words**

On the Host:

- **CLI**: a short process. It reads the file, builds the image through msb, starts the Daemon, and is the `ProxyCommand` of SSH.
- **Daemon**: one detached process for each running environment. It creates and stops the MicroVMs through msb. It holds the registry proxy, the SSH agent filter and the MCP aggregator. Each one exists only when the file needs it, so my file uses none of them, if the image has no container engine.
- **msb**: "runs each MicroVM as a process on the Host, with the rights of the user". It also does the network filter, the DNS proxy, the TLS interception and the secret substitution. The documentation does not say which msb process does which job.
- **SSH agent of the Host**, and the ADE or terminal.

In MicroVMs:

- **Sandbox**: the agent, its tools, the container engine if declared, and one guest relay for each active service.
- **One MicroVM for each MCP server.**
- **Builder** (`lb-builder`): BuildKit, shared by the environments, runs during a build only.

Channels: vsock between sandbox and Daemon; the msb SSH stream for the shell; the msb control path for provisioning; virtiofs for volumes and Host files; the msb network path for Internet traffic. The architecture page does not name virtiofs or the builder.

**2. A packet from `uv sync` to PyPI**

1. `uv` asks for `pypi.org`. The DNS proxy of msb answers, because the name is declared.
2. `uv` opens TLS to port 443. **TLS ends in msb**, on the Host. `uv` must trust the CA of msb, through `SSL_CERT_FILE`.
3. msb checks the name in the SNI and in the `Host` header.
4. msb opens a second TLS session to the real server and checks its certificate. The trust store that it uses is not known.

The same applies to `files.pythonhosted.org`. The Daemon does not see this traffic. msb sees it in clear text. `network.md` explains this very well.

**3. The GitHub token**

- It lives in a file on the Host. msb also keeps the value in an item of the login keychain.
- The sandbox holds `LB_PH_GH_TOKEN`. msb puts the real value in HTTP headers to `github.com` only.
- Who can read it: a process of my Host user can read the file. In the sandbox, nobody can read it directly, root included. Any process there can *use* it at `github.com`, and a host that echoes the header would reveal it.

**4. `db.example.com:5432`**

- Possible: probably. Not proven, because a full SQL login is not known.
- With a domain rule: strict mode turns off for the whole sandbox. `check` warns and `plan` shows `strict_hostnames = false`. On 5432, any name on the resolved address passes. Names are still checked on ports 80 and 443.
- With `strict: true`: a domain rule on 5432 does not work. An IP rule works, and `check` gives no warning. The client must then connect by address, and the rule breaks if the address changes.
- msb does not intercept TLS on 5432, so the client sees the real certificate. The Python client does not need the CA of msb for it.
- Safe enough for a test database with an account with few rights. The agent can read the password.

**5. Why this and not Docker with an egress proxy**

The agent gets its own kernel in a MicroVM, and msb filters names outside it, so root in the sandbox cannot change the filter; secrets are placeholders, and one file is planned and approved before it runs. In return, a container with a `CONNECT` or SOCKS proxy carries any TCP protocol, such as my database, more simply, and it is proven on Linux.

**6. Architecture page against the code (4 claims checked)**

| Claim | Code | Verdict |
|---|---|---|
| "It has one vsock channel" (`architecture.md:29`) | One route for each service, each with its own Unix socket and vsock port: 5000 (`internal/toolset/registry/service.go`), 6000 (`internal/runtime/sshagent/service.go`), 7010 (`internal/toolset/mcp/service.go`) | Imprecise. It is one mechanism with up to three ports. |
| The diagram "Who talks to whom" shows `sshd` in the sandbox | `connect` runs `msb ssh serve --stdio <name>` (`internal/runtime/msb/ssh.go`, `internal/cli/ssh.go`). A search for `sshd` in `internal` and `cmd` (tests excluded, first 10 lines of output read) showed no use of it, and the managed images in those lines install `openssh-client` only. | Disagrees. The server belongs to msb. The code does not show where msb runs it. |
| The aggregator "connects to `port` and `path` … of the MicroVM" (`architecture.md:60`) | It connects to `127.0.0.1:<hostPort>` on the Host, a published port (`internal/toolset/mcp/vm.go`) | Incomplete. The page hides a loopback port with no authentication, which other pages state. |
| Call limit of 2 minutes, answer limit of 1 MiB (`architecture.md:67`) | `2 * time.Minute` and `1 << 20` (`internal/toolset/mcp/aggregator.go`) | Agrees. |

## 9. Journal

| Min | Event |
|---|---|
| 0-2 | README. "What stays open" is honest, so I continue. |
| 2-9 | Architecture. The overview is clear. No word on where the image is built, or how a volume reaches the VM. The TLS answer is behind a link. |
| 9-15 | Technical choices. The container comparison admits what a container does better. This builds trust. |
| 15-22 | Network. The four steps of an HTTPS request are what I wanted. The database paragraph answers me and links to a preset. |
| 22-30 | Network reference. Strict mode is excellent: behavior, cost, test table. One paragraph is a wall of text. |
| 30-34 | Preset 3 and the token guide. I can merge them. |
| 34-41 | I write the file. `check` finds the missing files, then passes with the warning that I expected. The plan is very readable. Budget used. |
| 41-47 | Secrets, then environment variables. I read that `env` values may not reach my shell. I doubt `PGPASSWORD` and `uv`. |
| 47-55 | Commands, security model, verification. I find virtiofs and the loopback ports, which I expected on the architecture page. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` **Run-time hosts of `uv` are hidden and contradicted.**
   - `docs/boiste-library.md:476`, against `docs/sandbox/how-to-allow-a-domain.md:32` and `docs/agent-guide.md:54`, `:218`.
   - What happened: the library page says "`uv` with no `--python`, and Poetry, need `github.com`, `mise-versions.jdx.dev`, `release-assets.githubusercontent.com` and `tuf-repo-cdn.sigstore.dev` at run time too." and "it did not work in the test without them". The page to allow a domain lists only "`pypi.org`, `files.pythonhosted.org`" for `pip` and `uv`. Preset 3 opens two of the four extra hosts.
   - Expected: the page and the preset for `uv` say what `uv sync` needs.
   - Fix: put this fact in preset 3, in the `uv` row of the agent guide and in the PyPI row, with the ready line for `UV_PYTHON_DOWNLOADS=never`.

2. `[severity: important]` `[type: doc]` `[goal: 2]` **Two pages deny the Basic auth substitution that `git push` uses.**
   - `docs/boiste-library.md:451` and `docs/sandbox/how-to-use-a-private-registry.md:131`, against `docs/sandbox/secrets.md:139`.
   - What happened: the first two say "msb does not replace a placeholder inside a base64 header". The third says "`Authorization: Basic`, where msb replaces the placeholder inside the base64 text", and `verification.md:154` verifies it with `git`.
   - Expected: one answer.
   - Fix: correct the two registry pages, or state the exact case that fails.

3. `[severity: important]` `[type: doc]` `[goal: 2]` **It is unclear if `env` and CA variables reach a `la-boiste ssh` session.**
   - `docs/sandbox/reference.md:157`, against `docs/sandbox/secrets.md:136`, `docs/sandbox/network-reference.md:70` and `docs/sandbox/network.md:56`.
   - What happened: the reference says "Whether a session of `la-boiste ssh` has the variables is not known". The secrets page says of an `msb ssh` session "The same placeholder. The secret works from the session.", and the network reference says "`uv` needs `SSL_CERT_FILE`, which msb sets." The network page advises `env` for the database password with no caution.
   - Expected: one statement, next to each piece of advice that depends on it.
   - Fix: state in one place what a `la-boiste ssh` session has, and link to it from the `uv` row and the database paragraph.

4. `[severity: important]` `[type: doc]` `[goal: 2]` **An example in the secrets reference fails `check`.**
   - `docs/sandbox/secrets.md:113` and `:116`.
   - What happened: the example has `allowOutbound: ["api.example.com:443"]` and `sendTo: ["api.example.com"]`. `check` exits 1 with `this field is a set: write {"value": true} instead of ["value"]`.
   - Expected: the form of 0.1.0, as in the example just above it.
   - Fix: write `{"api.example.com:443": true}` and `{"api.example.com": true}`.

5. `[severity: important]` `[type: doc]` `[goal: 4]` **The architecture page omits channels and a component.**
   - `docs/architecture.md:5`, against `docs/security-model.md:43`.
   - What happened: the page says "The sandbox reaches the Host only over one vsock channel to the Daemon". The security model says "The MicroVM reaches the Host through virtual devices and channels of msb: virtiofs for the volumes and the Host files, vsock for the channel of the Daemon, the network path of msb, and the SSH stream and the control path of msb." The builder MicroVM is absent from the architecture page.
   - Expected: the page on components lists every MicroVM and every channel.
   - Fix: add one table to the architecture page: component, where it runs, lifetime, channel. Include the builder, virtiofs, the SSH stream and the control path.

6. `[severity: minor]` `[type: doc]` `[goal: 4]` **The diagram shows an `sshd` that la boiste does not install.**
   - `docs/assets/diagrams/who-talks-to-whom.mmd`, node `SSHD["sshd"]`.
   - What happened: the code calls `msb ssh serve --stdio`, and other pages say "the msb SSH server".
   - Expected: the same name in the diagram and the text.
   - Fix: rename the node to "msb SSH server".

7. `[severity: minor]` `[type: doc]` `[goal: 4]` **The architecture page does not say that HTTP MCP servers publish a loopback port.**
   - `docs/architecture.md:60`.
   - What happened: "the aggregator connects to `port` and `path` (default `/mcp`) of the MicroVM". The network reference adds that the port is "Published on `127.0.0.1` of the Host" and that "Each local process can call the server with no authentication."
   - Expected: the path as it is, or a link.
   - Fix: add "through a port published on `127.0.0.1` of the Host" and link to the network reference.

8. `[severity: minor]` `[type: doc]` `[goal: 4]` **"Only for the declared domains" ignores the registry proxy.**
   - `docs/architecture.md:23`.
   - What happened: "The sandbox reaches the Internet only for the declared domains, through msb." The same page says at line 94 "The registry proxy is open to every public registry by default."
   - Expected: the exception next to the rule.
   - Fix: add "and, with a container engine, public registries through the registry proxy". Say "declared rules", because IP rules exist too.

9. `[severity: minor]` `[type: doc]` `[goal: 4]` **The path of TLS is not on the architecture page.**
   - `docs/architecture.md:23`.
   - What happened: "Where the TLS of the sandbox ends is in [The cost of TLS interception](sandbox/network.md#the-cost-of-tls-interception)." This is the first question of a platform engineer, and it costs one more page.
   - Expected: one sentence with the answer.
   - Fix: write "TLS on port 443 ends in msb, on the Host; msb opens a second TLS session to the server", then link.

10. `[severity: minor]` `[type: doc]` `[goal: 2]` **Key facts are in walls of text.**
    - `docs/sandbox/network-reference.md:115`, `docs/sandbox/reference.md:157` and `:159`.
    - What happened: one paragraph mixes the rule, the test method and the exceptions. "`uv sync` uses the same settings (not run)" is in the middle of line 159, under the heading "Environment variables".
    - Expected: the answer first, the test record elsewhere.
    - Fix: keep the conclusion in a short table and move the method to `verification.md`. Give the Python tools their own heading.

11. `[severity: minor]` `[type: doc]` `[goal: 3]` **The secrets page suggests a shaped placeholder that la boiste cannot set.**
    - `docs/sandbox/secrets.md:195`, against `:140`.
    - What happened: "A [shaped placeholder](#behavior) can pass such a check." But "la boiste always sets `LB_PH_<NAME>` and has no field for it."
    - Expected: no advice that the product cannot apply.
    - Fix: remove the sentence, or add "la boiste cannot set one".

12. `[severity: minor]` `[type: doc]` `[goal: 3]` **Typing error in a security warning.**
    - `README.md:175`.
    - What happened: "The agent can write files there that run code on the Host, Do not open it with `git`, an editor or Finder."
    - Expected: two sentences.
    - Fix: replace the comma with a period.

13. `[severity: important]` `[type: replay-gap]` `[goal: 2]` **`uv sync` in a `la-boiste ssh` session.**
    - `docs/sandbox/reference.md:159`.
    - What happened: "`uv sync` uses the same settings (not run)." No replay exists.
    - Expected: one real run with the hosts of `lang.python.uv.#use`.
    - Fix: record `env`, then `uv sync`, on the environment of preset 3.

14. `[severity: important]` `[type: replay-gap]` `[goal: 2]` **A full PostgreSQL session with TLS.**
    - `docs/sandbox/network.md:56`.
    - What happened: "A full SQL session is not known." The test server answered `N`, so TLS on 5432 was never negotiated.
    - Expected: a login and a query on a server that requires TLS.
    - Fix: record `psql "sslmode=verify-full ..."` with a domain rule, then with an IP rule.

15. `[severity: minor]` `[type: replay-gap]` `[goal: 2]` **The other steps of stage B.**
    - `docs/sandbox/how-to-work-on-a-project.md:60`.
    - What happened: "A run with a fine-grained token is not known yet." No replay exists for `start`, the clone, the push or `rebuild` either.
    - Expected: one recorded run of the whole path.
    - Fix: record the commands of section 6 in one session.

## 11. Out of scope

| Wanted | Where the limit is stated | Minute | In time? |
|---|---|---|---|
| The database password as a placeholder | `docs/sandbox/network.md:56`: "A database password cannot be a secret placeholder (HTTP headers only: see [Behavior](secrets.md#behavior))." | 19 | In time |
| A domain rule on 5432 with strict mode on | `docs/technical-choices.md:127`: "With la boiste, a protocol that is not HTTP needs strict mode off or an IP rule" | 14 | In time |
| A mount of my project folder | `README.md:34`: "The sandbox does not see your folders." | 1 | In time |
| A record of denied requests on the Host | `docs/sandbox/network-reference.md:49`: "None. msb exposes no such record." | 25 | In time |
| A credential helper that survives a rebuild | `docs/sandbox/how-to-work-on-a-project.md:117`: "The file `~/.gitconfig` is not in a volume, so run this command again after each `start` that rebuilds or recreates the sandbox." | 33 | In time |

Opinion: the scope is right for one person on one Mac. Strict mode for the whole machine, and not for one rule, is a limit of msb and it is well explained.

## 12. What works well

- `network.md`, "The cost of TLS interception": four numbered steps, with the unknown part named.
- The strict mode section: behavior, cost, and a test table with both modes.
- The database paragraph in `network.md`: both options, the password limit, and a link to a preset that passes `check` with the announced result.
- The container comparison in `technical-choices.md`, with "What a container does better". It does not read as marketing.
- "Not known" is stated openly almost everywhere, with the date and the msb version.
- The `check` warning names the rule, explains the effect and links to the right section.
- The `plan` output: `# needs strict off`, `send_to`, and separate run and build hosts.
- "What stays open" in the README, before the installation.
