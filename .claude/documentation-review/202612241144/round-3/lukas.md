# Report: Lukas, platform engineer (run 202612241144, round 3)

## 0. Context check

1. Before I read the clean copy, did my context contain notes about la boiste? **No.** It held general user instructions, tool lists and an empty memory index, with nothing about how la boiste works.
2. Did I read a file outside `<WS>`? **No.** I listed the file names of the report folder. That listing shows files of other personas, and I opened none of them.

Two notes on the reliability of the data:

- **`<WS>/replays/` is empty.** `ls -laR` shows no file. Every stage B step is therefore a replay gap, and no output was compared with the documentation.
- I printed some pages in full, and I read `network-reference.md` and `secrets.md` before I wrote the file. The log below simulates the order and the sections of the persona. It is an estimate, not a measure.

## 1. Verdict

"This is not a marketing README: it tells me where TLS ends, what strict mode costs me for Postgres, and what nobody tested. But the architecture page is vaguer than the pages around it on processes, on the Daemon and on who touches my token, and nobody can tell me yet if `$GH_TOKEN` exists in the shell that I open."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 8 | The file passed `check` at about minute 32 of 40, on the first run. |
| Ease | 7 | The answers exist, but packets, secrets, relays and variables are on 6 pages. |
| Clarity | 7 | Strict mode and the TLS path are precise. Some pages contradict each other (findings 1, 2, 4, 5). |
| Time | 6 | About 61 minutes for the full scenario, against 40. |

**Product confidence: 5/10.** Steps that limit it:

- `GH_TOKEN`, `PGPASSWORD` and `SSL_CERT_FILE` in a `la-boiste ssh` session: not known.
- PostgreSQL with TLS and a full SQL login: not known.
- `uv sync` in the sandbox: not run. `uv pip install` works.
- A closed image build with Python from mise: not known.
- `git push` with a fine-grained token: not known. It was verified with a broad token.
- No replay was available for any step.

## 3. Reading log

| # | Page | Words | Words read | Mode | Min |
|---|---|---|---|---|---|
| 1 | README.md | 1500 | 1500 | skim | 2.0 |
| 2 | docs/architecture.md | 2112 | 1530 + 580 | careful + skim (aggregator) | 6.7 |
| 3 | docs/technical-choices.md | 2072 | 900 + 1170 | careful + skim | 5.1 |
| 4 | docs/sandbox/network.md | 2228 | 1200 + 1030 | careful + skim | 6.0 |
| 5 | examples/python-client (README and file) | ~750 | 750 | skim | 1.0 |
| 6 | docs/agent-guide.md, preset 3 | 3200 | 250 | search, careful | 1.0 |
| - | **First result: `check` passes** | | | | **at ~32** |
| 7 | docs/sandbox/network-reference.md | 3917 | 1000 + 1000 | careful (strict mode) + skim | 5.1 |
| 8 | docs/sandbox/secrets.md | 3217 | 1010 | careful (3 sections) | 3.9 |
| 9 | docs/sandbox/how-to-work-on-a-project.md | 2064 | 590 | careful (1 section) | 2.3 |
| 10 | docs/sandbox/reference.md | 5465 | 665 | careful (1 section) | 2.6 |
| 11 | docs/security-model.md | 6269 | 350 | careful (2 sections) | 1.3 |
| 12 | docs/architecture.md | 2112 | 420 | **return** | 2.1 |
| 13 | docs/daemon/reference.md | 3770 | 150 | careful (services table) | 0.6 |
| 14 | docs/cli/commands.md | 10000 | 180 | careful (`rebuild`) | 0.7 |
| 15 | docs/verification.md | 8151 | 400 | search | 1.5 |

| Total | Minutes |
|---|---|
| Reading | 39.8 |
| Returns (1) | 2.1 |
| Searches (7) | 2.1 |
| Page changes (12) | 6.0 |
| Actions (write 5, `check` and `plan` 2, code checks 4) | 11.0 |
| **Total against the budget** | **61 / 40** |
| Wait time | Not measured: no replay. The README says "The first build takes some minutes". |

- Time to the first concrete result: about 32 minutes, after 6 different pages (limit: 10).
- The budget ends at about minute 40, in the secrets reference. Stage A is done, but stage B is not prepared.
- Different pages: 14.

**Path and return.** The order is the table. The one return is to `architecture.md`, because `security-model.md` says that a MicroVM is a process with my user rights, and I remembered "not known".

**Hidden critical information**

- The variables that may be missing in a `la-boiste ssh` session are in `sandbox/reference.md`, inside paragraphs of 100 to 250 words. The how-to links there, so it can be found, but late.
- The three Daemon services are conditional. This is in `daemon/reference.md` only, not in the architecture page.

**Found too late:** none that made me write the file again.

## 4. Assistant moments

I was never blocked. The probable moment is minute 40, in `docs/sandbox/secrets.md`: the budget is used, the file passes, and stage B is still spread over several pages. I would type the request of my persona file:

```text
I want an as-code sandbox for a Python project (uv) with Claude Code, a private GitHub repository (token as a secret, not in the VM), PyPI, and a remote PostgreSQL database `db.example.com:5432` (TLS) for the tests. Use the documentation of "la boiste" (current folder). Write the Boistefile, tell me if the access to the database will work and why, and draw the path of a request from the sandbox to PyPI.
```

What can mislead an assistant: preset 3 has the database but no GitHub token, and the `python-client` example has the token but `strict: true`. An assistant that merges them and keeps `strict: true` gets a file that passes `check` with exit code 0, while the database rule does not work. The warning says so, but the exit code does not.

## 5. Stage A: success

Files in `<WS>/work/lukas/`: `Boistefile.cue`, two variants (`strict/`, `ip/`) and dummy secret files.

| File | `check` | `plan` |
|---|---|---|
| Main (domain rule on 5432) | `Result: 7 passed, 1 warning, 1 skipped. lukas-py can start.` | 8 rules, `strict_hostnames = false`, `"db.example.com:5432",   # needs strict off` |
| `strict: true` | `7 passed, 1 warning, 1 skipped. lukas-py can start, 1 rule does not work.` | `# does not work: strict is true` |
| IP rule (`203.0.113.10:5432`) | `8 passed, 1 skipped. lukas-py is ready: la-boiste start` | No strict line |

`plan` of the main file shows what I want:

- Hosts: 3 for Claude, 2 for GitHub, 2 for PyPI, and the database.
- `GH_TOKEN` with its source and `send_to = ["github.com"]`, and `PGPASSWORD` as a file source in `env`.
- Volumes `work` and `claude`, both writable.
- One image to build. The tools `python` and `uv` are not listed: the image shows only `dockerfile = "inline"` and a hash.

One failed run was my own doing: I tried a `../` path for a secret in the variants. The schema accepts `~/`, `/` and `./` only. The error message was clear enough to fix it.

**Guesses**

1. The union of preset 3 and the `python-client` example is valid. It is.
2. My test suite reads `PGPASSWORD`. This depends on my project.
3. With a domain rule, the TLS of Postgres goes from the client to the server with no interception. The docs say that msb intercepts port 443 only, but Postgres with TLS is "not known".

## 6. Stage B

There is no replay for any command.

| # | Command | What the documentation says | Status in the docs |
|---|---|---|---|
| 1 | `la-boiste start`, then `y` | It validates the changes, builds, and creates the volumes, the sandbox and the Daemon. macOS can ask for the keychain password: **Always Allow**. | Start: seen. Closed build with Python: not known. |
| 2 | `la-boiste ssh` | It opens a shell. | Verified |
| 3 | `echo $GH_TOKEN; echo ${PGPASSWORD:+set}; echo $SSL_CERT_FILE` | The first must print `LB_PH_GH_TOKEN`. "Not known: that a session of `la-boiste ssh` has this variable." | Not known |
| 4 | `claude`, then the sign-in | Open the URL on the Host and paste the code. | Seen, no command recorded |
| 5 | `git config --global credential.https://github.com.helper '!f() { echo username=me; echo "password=$GH_TOKEN"; }; f'` | Run it again after each rebuild, because `~/.gitconfig` is not in a volume. | Verified with a broad token |
| 6 | `git clone https://github.com/<owner>/<project> ~/work/<project>` | msb replaces the placeholder inside `Authorization: Basic`. | Verified |
| 7 | `cd ~/work/<project> && uv sync` | uv trusts the CA through `SSL_CERT_FILE`. If the variable is missing: `UnknownIssuer`, then export it or use `--tls-ca-store system`. | `uv pip install` verified, `uv sync` not run |
| 8 | `uv run pytest` against `db.example.com:5432` | The domain rule works with strict mode off. | Only the `SSLRequest` message was tested, on a server with no TLS |
| 9 | `git push origin <branch>` | It uses the same helper. | Verified with a broad token |
| 10 | `exit`, then `la-boiste rebuild` | It asks for validation, builds all again, and keeps the declared volumes. | Verified |
| 11 | `la-boiste ssh -- ls /home/agent/work/<project>` | The clone is still there. | Documented: a named volume "Survives a rebuild" |

The documentation prepared me for each step, including the failures of step 7. It has no workaround for step 3: "A missing placeholder has no known workaround."

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | My file, first build, one secret | Duration, validation screen, keychain dialog, closed build with `python` and `uv` |
| `la-boiste ssh`, then `env` | Interactive, and with `-- env` | `GH_TOKEN`, `PGPASSWORD` and `SSL_CERT_FILE` in both |
| `uv sync` | A real `pyproject.toml` and lock file, closed network | Success, or the exact TLS error |
| `psql "host=db.example.com sslmode=verify-full"` | Domain rule, strict off, a server that requires TLS | Handshake with the certificate of the server, login, one query |
| The same with `hostaddr=<ip>` | IP rule, strict on | The same |
| `git push origin <branch>` | Fine-grained token, from a `la-boiste ssh` session | Success |
| `la-boiste rebuild`, then `ls ~/work` | A clone in the volume | The clone is there, and the duration |

## 8. Answers to the questions of the persona

**1. Components**

On the Host:

- **CLI** `la-boiste`: one process for each command. It starts the Daemon, and it carries my SSH through `la-boiste connect`, which runs `msb ssh serve --stdio`.
- **Daemon** `la-boiste daemon`: one detached process for each environment. It creates the sandbox through the msb SDK. It can serve the registry proxy, the SSH agent filter and the MCP aggregator.
- **msb**: one process for each MicroVM, with my user rights, according to `security-model.md`. It holds the network filter, the DNS proxy, the TLS interception and the secret substitution.

In MicroVMs:

- **Sandbox**: sshd, the agent, my tools, and one guest relay for each Daemon service.
- **Builder**: BuildKit, one for the Host.
- **MCP servers**: one MicroVM each. I have none.

Channels: vsock from the sandbox to the Daemon (one port for each service), virtiofs for the volumes, the network path of msb, and the SSH stream and control path of msb.

With my file, no Daemon service is active: I have no container engine, no signing key and no MCP server.

**2. `uv sync` to PyPI**

1. `uv` asks the DNS proxy of msb for `pypi.org`. It answers, because the name is declared.
2. `uv` opens TLS to port 443. **TLS ends in msb, on the Host.** `uv` must trust the CA of msb, through `SSL_CERT_FILE`.
3. msb checks the SNI and the `Host` header.
4. msb opens a second TLS session to PyPI and checks its certificate.
5. The same happens for `files.pythonhosted.org`.

The Daemon and the vsock channel see nothing of this. msb sees all of it in clear text.

**3. The GitHub token**

- It lives in my file on the Host, then in msb, and in a login keychain item that msb writes. The sandbox holds `LB_PH_GH_TOKEN`.
- Processes of my Host user can read the file. Root in the sandbox finds no real value.
- The agent can use the token at `github.com` while the sandbox runs. A host in `sendTo` that echoes a header gives the value back.
- In the code, the Daemon also reads the value to create the sandbox. The architecture page does not say it (finding 3).

**4. `db.example.com:5432`**

Possible, under conditions:

- **Domain rule:** strict mode is off for the whole sandbox. `check` warns and `plan` marks the rule. Any service on the resolved address and port is reachable with no check of the name. Names stay checked on ports 80 and 443.
- **IP rule:** strict mode stays on with no warning. I must connect by address, with `hostaddr=<ip>` and `host=<name>`. The rule is wrong when the address changes.
- **`strict: true` with the domain rule:** it does not work, and `check` says so.
- **Password:** it cannot be a placeholder. The agent can read it, so I use an account with few rights.
- **Not known:** Postgres with TLS, and a full login.

It is safe enough for a test database with a limited account. I would not use it for production data.

**5. Why not Docker with an egress proxy**

La boiste gives the sandbox its own kernel, a name-based filter outside the MicroVM, and placeholders for HTTP secrets, all in one file whose changes I approve. A container behind a proxy shares a kernel and I must build that network myself, but it carries any TCP protocol, such as my database, more simply, and it is proven on Linux.

**6. Architecture page against the code.** I checked 4 claims.

| Claim | Code | Result |
|---|---|---|
| "one vsock channel to the Daemon, which serves the registry proxy, the SSH agent filter and the MCP aggregator" | `internal/environment/daemon.go`, `services`: each service only when the file needs it. Each route has its own vsock port (`internal/runtime/sandbox/route.go`). | **Incomplete**: the services are conditional, and the "channel" is one port for each service |
| "The Daemon reads this copy only." | `RunDaemon` reads the frozen copy, then `state.KnownHosts`. `internal/runtime/sandbox/sandbox.go` resolves `env` and `secrets` from their Host sources when it makes the sandbox. | **Disagrees** if read literally |
| "It limits the time of each call (2 minutes) and the size of each answer (1 MiB)" | `internal/toolset/mcp/aggregator.go`: `2 * time.Minute`, `1 << 20` | Agrees |
| TLS interception is on when the list contains domains (`technical-choices.md`, `network-reference.md`) | `sandbox.go`, `network`: on when the list has **any** rule, an IP rule included | **Disagrees** for a list with IP rules only |

## 9. Journal

| Min | What happens |
|---|---|
| 0 | I skim the README. "What stays open" and "largely vibe-coded" are honest. I continue. |
| 3 | Architecture. The component table is what I want. "Its processes: not known" for the central component annoys me. |
| 10 | Technical choices. "What a container does better" names databases. This earns my trust. |
| 15 | Network. The 4 steps of an HTTPS request answer my packet question. The database paragraph answers the next one. |
| 22 | The Python example is almost my project. Preset 3 has my database. |
| 25 | I write the file. |
| 32 | `check` passes with the warning that I expected. The link goes to the right section. |
| 33 | Strict mode reference. The test table is excellent. "PostgreSQL with TLS is not known" is my exact case. |
| 40 | Secrets reference. My budget ends here. |
| 45 | The project how-to is clear. Then: "Not known: that a session of `la-boiste ssh` has this variable." |
| 48 | Environment variables. I read one paragraph twice: does la boiste set `SSL_CERT_FILE` or not? |
| 51 | The security model says that a MicroVM is a process with my user rights. I go back to the architecture page. |
| 55 | I check 4 claims in the code. Two disagree, and one is incomplete. |
| 61 | I stop. I would try it on a side project, not with my real database yet. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 4]` `docs/architecture.md:19` and `docs/security-model.md:43`
   - What happened: the architecture page says "Its processes: not known". The security model says "msb runs each MicroVM as a process on the Host, with the rights of the user".
   - Expected: the same fact on both pages. It is the first thing that I look for.
   - Fix: write in the table that msb runs one process for each MicroVM with the rights of the user, and keep "not known" only for what is not known.

2. `[severity: important]` `[type: doc]` `[goal: 4]` `docs/architecture.md:5`, `:56`
   - What happened: the page says that the Daemon "serves the registry proxy, the SSH agent filter and the MCP aggregator", and that "A sandbox without its Daemon has no use, because the services of the Host are not available to it". `docs/daemon/reference.md` says that each service exists only under a condition. My file activates none, and my sandbox is still useful.
   - Expected: the condition of each service on the page that explains the components.
   - Fix: add "only when the file needs it" with the three conditions, and correct the sentence at line 56.

3. `[severity: important]` `[type: doc]` `[goal: 4]` `docs/architecture.md:30`
   - What happened: "The Daemon reads this copy only." The frozen copy has no secret value, so I asked who reads my token file. In the code, the Daemon resolves `env` and `secrets` from the Host when it creates the sandbox, and it reads the known hosts file. The page mentions only msb as the holder of real values.
   - Expected: the full path of a secret, since the Daemon also parses untrusted data.
   - Fix: write that the Daemon takes its configuration from this copy only, and that it reads the secret sources and gives the values to msb.

4. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/reference.md:163`, `:165`
   - What happened: "La boiste sets none of the four CA variables itself", then, in the next paragraph, "`python.uv` sets `SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt`". `plan` shows `"SSL_CERT_FILE" = literal` for my file.
   - Expected: one clear answer about who sets the variable.
   - Fix: write that msb sets the four variables, and that the `#use` of the Node.js products and of `python.uv` also sets one of them.

5. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/technical-choices.md:68`, `docs/sandbox/network-reference.md` (row "TLS interception")
   - What happened: "On when the configuration declares at least one domain." The code turns it on for any rule, an IP rule included.
   - Expected: the condition of the code.
   - Fix: write "On when the allow list has at least one rule".

6. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/reference.md:165`
   - What happened: the paragraph holds a test method, results for five tools, a possible fix and the library defaults. It says "The table below gives the result for each kind of variable", but the table is above.
   - Expected: what to type in my shell, in a few lines.
   - Fix: put a short "Check and repair your session" list first, move the test record to `verification.md`, and correct "below".

7. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/architecture.md:15` to `:22`
   - What happened: the component table has no row for the guest relays. They appear only in the text and in one diagram, although they are the guest end of the vsock channel.
   - Expected: each running part in the table.
   - Fix: add a row "Guest relay: a process in the sandbox, one for each active service, from a local port or socket to one vsock port".

8. `[severity: minor]` `[type: doc]` `[goal: 2]` `examples/python-client/README.md` and `docs/agent-guide.md:190`
   - What happened: the token and the database are in two different examples, and the first has `strict: true`, which stops a database rule.
   - Expected: a note in the Python example for a project with a database.
   - Fix: add one line to the example that says to remove `strict: true` for a database rule, with a link to preset 3.

9. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/verification.md:154`
   - What happened: the next step is "Replay `ssh-env-variables`". Nothing in the documentation says what this is.
   - Expected: a step that a reader can do.
   - Fix: replace it with the command, `la-boiste ssh -- env`, and an interactive session.

10. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `docs/sandbox/how-to-work-on-a-project.md`, step 4
    - What happened: "Not known: that a session of `la-boiste ssh` has this variable." The clone, the push, `uv` and the database password all depend on it, and "A missing placeholder has no known workaround."
    - Expected: a known result for the main way into the sandbox.
    - Fix: record `env` in both kinds of `la-boiste ssh` session.

11. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `docs/sandbox/network-reference.md:148`
    - What happened: "PostgreSQL with TLS is not known." The one test used a server with no TLS.
    - Expected: one login on a server that requires TLS.
    - Fix: record a `psql` session with `sslmode=verify-full`, with a domain rule and with an IP rule.

12. `[severity: minor]` `[type: replay-gap]` `[goal: 2]` `docs/sandbox/reference.md:167`
    - What happened: "`uv sync` uses the same settings (not run)."
    - Expected: a run, because it is the first command of a uv project.
    - Fix: record `uv sync` after a closed build with `lang.python.uv`.

## 11. Out of scope

| What I wanted | Where the limit is stated | Minute | When |
|---|---|---|---|
| A database rule by name with strict mode on | `docs/technical-choices.md`: "With la boiste, a protocol that is not HTTP needs strict mode off or an IP rule" | ~14 | In time |
| The database password as a placeholder | `docs/sandbox/network.md:56`: "A database password cannot be a secret placeholder" | ~19 | In time |
| My local folder in the sandbox | `README.md`: "The sandbox does not see your folders." | ~1 | In time |
| A push limited to some branches | `examples/python-client/README.md`: "The token limits the repository, not the branch." | ~22 | In time |
| Linux | `README.md`: "Not known: no MicroVM ran on Linux" | ~1 | In time |

My opinion: the scope is right for one person. Strict mode for the whole machine, and not for each rule, is the limit that costs me most. The documentation says it clearly.

## 12. What works well

- `docs/sandbox/network.md`, "The cost of TLS interception": 4 numbered steps that say exactly where TLS ends.
- `docs/sandbox/network.md:56`: one paragraph answers the whole database question.
- The strict mode tables, with real hosts, dates and the failures.
- The `check` warning for strict mode: it names the rule and the consequence, and links to the right section.
- `plan`: `# needs strict off` and `# does not work: strict is true` next to the rule.
- "What a container does better" in `docs/technical-choices.md`. It is why I believe the rest.
- "Not known" used in a precise way, on the page where I need it.
- `examples/python-client/Boistefile.cue`: the comments explain the reason of each line.
- The README section "What stays open", before the user invests time.
