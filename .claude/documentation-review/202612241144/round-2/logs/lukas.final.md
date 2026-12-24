# Report: Lukas, run 202612241144, round 2

## 0. Context check

1. Notes about la boiste in my context before reading: **no**. My context held general user instructions, nothing about this project.
2. Files read outside `<WS>`: **no**. Inside `<WS>`, I saw the folder names `assist/` and `grade/` in a listing and did not open them.

Limit of the data: some of my shell calls printed whole pages where Lukas reads only sections. The log below counts what he reads. Minutes are estimates from his parameters, not measurements. `<WS>/replays/` is empty, so stage B has no replay at all.

## 1. Verdict

"This is not marketing: it tells me where TLS ends, what strict mode costs and what was never tested. But the architecture page leaves msb, the part that does the filtering and holds my secrets, out of its component table, and nobody can tell me if my environment variables reach a `la-boiste ssh` session."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 8 | The file passes `check` and `plan` in about 32 of 40 minutes. |
| Ease | 7 | The database answer is spread over 4 places. The packet path is one link away from the architecture page. |
| Clarity | 7 | Honest, but one how-to promises what the reference calls not known, and "one vsock channel" is three ports. |
| Time | 7 | Stage A fits. With the stage B reading, I pass the budget by about 5 minutes. |

**Product confidence: 5/10.** Steps that limit it:

- Environment variables in a `la-boiste ssh` session: not known. `uv`, the token and the database password all depend on them.
- A PostgreSQL session with TLS: not tested. A full SQL login: not known.
- `uv sync`: not run by the maintainer.
- Closed build with `python`: not known.
- No replay of any step.

## 3. Reading log, path, hidden information

| # | Page | Words | Read | Mode | Min (with page change) |
|---|---|---|---|---|---|
| 1 | README.md | 1491 | 1491 | skim | 2.0 |
| 2 | docs/architecture.md | 2043 | ~1700 | careful, MCP part skimmed | 7.0 |
| 3 | docs/technical-choices.md | 2069 | ~1000 + rest | careful + skim | 5.7 |
| 4 | docs/sandbox/network.md | 2221 | ~1100 | careful (outbound part) | 4.7 |
| 5 | docs/sandbox/network-reference.md | 3860 | ~1800 | half careful, half skim | 5.2 |
| 6 | examples/python-client (README and file) | ~600 | ~600 | skim | 1.3 |
| 7 | docs/agent-guide.md, preset 3 only | 3170 | ~200 | careful | 1.3 |
| 8 | docs/sandbox/reference.md, Environment variables | 5422 | ~750 | careful | 3.4 |
| 9 | docs/sandbox/secrets.md | 3186 | ~1300 | skim, `secrets` part careful | 3.0 |
| 10 | docs/sandbox/how-to-work-on-a-project.md | 1872 | ~500 | careful (token part) | 2.4 |
| 11 | docs/cli/how-to-change-an-environment.md | 1753 | ~400 | skim | 1.5 |
| 12 | docs/cli/commands.md (`start`, `ssh`, `rebuild`) | 10000 | ~700 | skim | 1.5 |

| Total | Minutes |
|---|---|
| Reading and page changes | 39 |
| Searches (4: database, CA, strict, uv) | 1.2 |
| Returns (1) | 0.7 |
| Actions (write 3, `check` and `plan` 1) | 4 |
| **Total** | **about 45 of 40** |
| Wait time | Unknown, no replay. The README says "some minutes" for the first build. |

- First concrete result (`check` passes): about minute 32, after 7 pages (limit 10). The budget is passed only during stage B.
- Different pages: 12. Returns: 1.
- **Path:** README > architecture > technical-choices > network > network-reference > python-client > agent-guide (preset 3) > *check and plan* > reference (environment variables) > secrets > how-to-work-on-a-project > how-to-change-an-environment > commands > **return** to network-reference (does the PostgreSQL test cover TLS?).

**Hidden critical information**

- `docs/sandbox/reference.md:157-161`: the session variables are "Not known" in `la-boiste ssh`. This decides if `uv sync`, `git push` and the database login work. It is under "Environment variables" in a 5422-word page, and the how-to does not say it.
- `docs/sandbox/network-reference.md:145`: the PostgreSQL result is in the middle of a paragraph that starts with "Git over SSH".

**Found too late:** the session variables, after the file was written.

## 4. Assistant moments

Lukas is not blocked, so he does not need one. He would be tempted at minute 36, on `docs/sandbox/reference.md`, by the "Not known" cells for the session variables. He would type his standard request:

```text
I want an as-code sandbox for a Python project (uv) with Claude Code, a private GitHub repository (token as a secret, not in the VM), PyPI, and a remote PostgreSQL database `db.example.com:5432` (TLS) for the tests. Use the documentation of "la boiste" (current folder). Write the Boistefile, tell me if the access to the database will work and why, and draw the path of a request from the sandbox to PyPI.
```

Risk for an assistant: it can read "PostgreSQL ... is verified" and answer that a TLS database works. The test does not show that (finding 2).

## 5. Stage A: success

File: `work/lukas/Boistefile.cue`, with dummy `gh-token` and `db-password` files. It uses `agentic.claude`, `scm.github`, `lang.python.uv`, two `dir` volumes, `GH_TOKEN` in `secrets` with `sendTo` `github.com`, and the rule `db.example.com:5432`.

- **`check`:** exit 0. `Result: 7 passed, 1 warning, 1 skipped. lukas-py can start.` The warning is `strict is off, because of these rules: db.example.com:5432`. The documentation announced it.
- **`plan`:** exit 0. `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` It shows 8 outbound rules: 3 Claude hosts, 2 GitHub hosts, 2 PyPI hosts and the database marked `# needs strict off`. It also shows `strict_hostnames = false`, the secret by source and `send_to`, and both volumes.
- **Variant `strict: true`:** exit 0. `lukas-py can start, 1 rule does not work.` Clear.
- **Variant with an IP rule** (`203.0.113.10:5432`): `8 passed, 1 skipped`, no warning. `check` does not say that the name `db.example.com` then does not resolve.

Guesses:

- The presets merge: preset 3 has no `scm.github.#use`, the Python example has no database. It worked.
- `PGPASSWORD` reaches the test process. Not known according to the reference.

## 6. Stage B

No replay exists, so every row is a gap.

| # | Command | What the documentation says | Status in the documentation |
|---|---|---|---|
| 1 | `la-boiste start`, then `y` | Shows the changes, asks `Validate N change(s) and N build(s)? [y/N]`, builds. macOS can ask for the keychain password: click **Always Allow**. | Closed build with `python`: not known |
| 2 | `la-boiste ssh` | Opens a shell | Variables in this session: not known |
| 3 | `echo $GH_TOKEN` | Prints `LB_PH_GH_TOKEN` | The how-to says yes, the reference says not known |
| 4 | `git config --global credential.https://github.com.helper '!f() { echo username=<me>; echo "password=$GH_TOKEN"; }; f'` | Run again after each rebuild | Verified (quickstart) |
| 5 | `git clone https://github.com/<me>/<project> ~/work/<project>` | Private clone over HTTPS | Verified with a broad token, not with a fine-grained one |
| 6 | `claude` | Open the URL on the Host, paste the code back | Seen, no command recorded |
| 7 | `cd ~/work/<project> && uv sync` | uv trusts the CA of msb through `SSL_CERT_FILE` | `uv pip install` verified. `uv sync` "not run". |
| 8 | `uv run pytest` against `db.example.com:5432` | The domain rule works with strict off. TLS is not intercepted on this port. | `SSLRequest` only. Full SQL login not known. |
| 9 | `git push origin <branch>` | msb puts the token in the header | Verified with a broad token |
| 10 | `exit`, then `la-boiste rebuild` | New root file system, volumes stay, new SSH host key | Documented, no replay |
| 11 | `la-boiste ssh -- ls /home/agent/work` | The clone is there. The credential helper of step 4 is gone. | Documented, no replay |

**Does uv trust the CA of the proxy?** Yes if `SSL_CERT_FILE` is set. msb sets it, and `lang.python.uv.#use` sets it too (visible in `plan`). If the session loses it, uv fails with `invalid peer certificate: UnknownIssuer`. The troubleshooting page gives the fix.

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | This file, first build | Duration, keychain dialog, closed build with `python` and `uv` |
| `la-boiste ssh -- env`, and `env` in an interactive session | Same | `GH_TOKEN`, `PGPASSWORD`, `SSL_CERT_FILE`, `UV_PYTHON_DOWNLOADS` present or lost |
| `uv sync` | Interactive session | Success with only the two PyPI hosts |
| `psql "host=... sslmode=verify-full"` or `uv run pytest` | A server that requires TLS, strict off | Server answers `S`, TLS handshake, login, one query |
| `git push` | Fine-grained token | Success |
| `la-boiste rebuild`, then `ls ~/work` | Clone in the volume | Clone still there, credential helper gone |

## 8. Answers to the questions

**1. Components.**

- *On the Host:* the CLI (one process for each command). One Daemon for each environment, with the registry proxy, the SSH agent filter and the MCP aggregator. msb, which runs the MicroVMs and holds the network filter, the DNS proxy, the TLS interception and the secret substitution. My own SSH agent. The documentation does not say which msb process does what.
- *In the sandbox MicroVM:* sshd, the agents, the optional container engine, and guest relays that link local sockets to vsock.
- *Other MicroVMs:* one for each MCP server, and one shared builder with BuildKit.
- *Channels:* vsock between sandbox and Daemon. The msb SSH stream between CLI and sandbox. The msb control path between Daemon and sandbox. virtiofs for the volumes. stdio or HTTP between aggregator and MCP servers. A Host port between CLI and BuildKit.

**2. `uv sync` to PyPI.** uv asks for `pypi.org`, and the DNS proxy of msb answers because the name is declared. uv connects on 443, and **TLS ends in msb**, with a certificate of the msb CA. msb checks the SNI and the `Host` header, then opens a second TLS session to PyPI. The Daemon never sees this traffic. The same path serves `files.pythonhosted.org`. The trust store that msb uses upstream is not known.

**3. GitHub token.** The real value is in my file on the Host, in msb, and in an msb item of the login keychain. The sandbox holds `LB_PH_GH_TOKEN`. Processes of my Host user can read the file. No process in the sandbox can read the value, but each one can *use* it at `github.com`, and a host that echoes a header would reveal it.

**4. `db.example.com:5432`.** Possible according to the documentation, not proven for my case.

- *Domain rule:* strict mode goes off for the whole sandbox, and `check` warns. Any service on the resolved address and that port is reachable. Names on 443 and 80 are still checked.
- *IP rule:* strict stays on and `check` is silent, but the name does not resolve. I must connect by address (`hostaddr` with `host` for libpq, not known).
- *`strict: true` with the domain rule:* the rule does not work, and `check` says so.
- *TLS:* msb does not intercept it outside 443, so my client should see the real certificate. This was seen for IMAPS, not for PostgreSQL.
- *Password:* it cannot be a placeholder, so the agent can read it. Use a test account.

**5. Why not Docker with an egress proxy?** The sandbox has its own kernel, and the domain filter, the secret placeholders and the approval of each change are built in, where with containers I build the network and the proxy myself. In return, a container proxy carries any TCP protocol and runs on Linux today, while la boiste is tested on one Mac and relies on a 0.8 version of msb.

**6. Architecture page against the code** (4 claims checked)

| Claim | Code | Result |
|---|---|---|
| "one vsock channel to the Daemon" (`architecture.md:5`) | Three vsock ports, each with its own service: 5000 registry (`internal/toolset/registry/service.go:20`), 6000 SSH agent (`internal/runtime/sshagent/service.go:17`), 7010 MCP (`internal/toolset/mcp/service.go:20`). Each route links one Host socket to one port (`internal/runtime/sandbox/route.go:9`). | **Imprecise** |
| The Daemon creates the sandbox (diagram "who talks to whom") | `internal/runtime/daemon/daemon.go:86` calls `sandbox.Ensure`, which calls `msb.Create` | Agrees. The component table does not say it. |
| Call limit 2 minutes, answer limit 1 MiB (`architecture.md:79`) | `internal/toolset/mcp/aggregator.go:93` and `:97` | Agrees |
| "The CLI reaches BuildKit on a port of the Host" (`architecture.md:21`) | The CLI dials `127.0.0.1` (`internal/image/builder.go:225`). The port is published with `Ports` (`builder.go:346`), not with `LoopbackPorts`, which MCP servers use (`internal/toolset/mcp/vm.go:139`). | Agrees. The listen address is not fixed by la boiste (finding 7). |

## 9. Journal

| Minute | What happens |
|---|---|
| 0-2 | README. "Pre-1.0, tested on one Mac": good, no marketing. "What stays open" convinces me to continue. |
| 2-9 | Architecture. Good reasons for vsock and for the outside filter. I look for msb in the table: not there. Where does TLS end? "See network.md". |
| 9-15 | Technical choices. The container table admits what a proxy does better. I trust the author more. |
| 15-20 | Network. The four-step HTTPS path is what I wanted from the architecture page. A paragraph on databases answers my case. |
| 20-26 | Network reference, strict mode. Excellent tables. The PostgreSQL facts are buried. |
| 26-29 | Python example, then preset 3, which is almost my file. |
| 29-32 | I write the file. `check` passes at the first try, with the warning I expected. |
| 32-36 | Environment variables. "Not known" for `la-boiste ssh`, the command that I will use. Annoying. |
| 36-41 | Secrets and the token how-to. The how-to says that `echo $GH_TOKEN` works. Which page is right? |
| 41-45 | Rebuild and `start`. Clear. I go back to the PostgreSQL test: the server answered `N`, so no TLS was tested. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` **Two pages disagree on the variables of a session.**
   - Where: `docs/sandbox/how-to-work-on-a-project.md:119` and `docs/sandbox/reference.md:157-161`.
   - What happened: the how-to says "in the sandbox, `echo $GH_TOKEN` prints `LB_PH_GH_TOKEN`, not the token." The reference says for a session of `la-boiste ssh`: "Not known: `su agent -c` stood in for it", then "A missing placeholder has no known workaround." `docs/verification.md:154` reports that `$GH_TOKEN` was the placeholder in the sandbox, without saying in which kind of session.
   - Expected: one answer, because the token, `SSL_CERT_FILE`, `UV_PYTHON_DOWNLOADS` and `PGPASSWORD` depend on it.
   - Fix: say in `verification.md` which session gave the result, align the reference with it, and link the how-to step to the reference.

2. `[severity: important]` `[type: doc]` `[goal: 3]` **The PostgreSQL test did not cover TLS, and the page does not say so.**
   - Where: `docs/sandbox/network-reference.md:145`.
   - What happened: "with a domain rule, the server answers `N` with strict off". `N` means that the server refuses TLS. So no TLS handshake inside the PostgreSQL protocol was tested, and most remote databases require one. The page states only "A full SQL login is not known."
   - Expected: a clear sentence for a database that requires TLS.
   - Fix: add "`N` means that this server has no TLS: PostgreSQL with TLS is not known", and give PostgreSQL its own row in the test table.

3. `[severity: important]` `[type: doc]` `[goal: 4]` **msb is not in the component table.**
   - Where: `docs/architecture.md:15-21`.
   - What happened: the table lists the CLI, Daemon, Sandbox, MCP Toolset and Builder. msb filters the network, ends TLS and holds the real secret values, but it has no row. The Daemon row does not say that the Daemon creates the sandbox: only the diagrams do.
   - Expected: a row for msb with where it runs, its lifetime and what it holds.
   - Fix: add the msb row, with "not known" for its process layout if needed, and add "creates and stops the sandbox" to the Daemon row.

4. `[severity: minor]` `[type: doc]` `[goal: 4]` **"One vsock channel" is three vsock ports.**
   - Where: `docs/architecture.md:5` and `:41`.
   - What happened: "It has one vsock channel, and the Daemon decides what is on the other end." The code opens one port for each service. The glossary is precise: a route links a Host socket "to one vsock port of the sandbox".
   - Expected: the port model on the architecture page.
   - Fix: write "one vsock device, with one port for each service (registry, SSH agent, MCP)".

5. `[severity: minor]` `[type: doc]` `[goal: 4]` **The architecture page does not give the path of a packet.**
   - Where: `docs/architecture.md:35`.
   - What happened: "Where the TLS of the sandbox ends is in [The cost of TLS interception](sandbox/network.md#the-cost-of-tls-interception)." The same paragraph says "only for the declared domains", but IP and CIDR rules exist too.
   - Expected: one sentence with the answer, then the link.
   - Fix: write "TLS on port 443 ends in msb, which opens a new TLS session to the server", and "declared domains and addresses".

6. `[severity: minor]` `[type: doc]` `[goal: 2]` **Maintainer jargon in user pages.**
   - Where: `examples/python-client/README.md:24` and `docs/agent-guide.md:222`.
   - What happened: "Not known until the replay `ssh-uv-sync`." A reader does not know what a replay is.
   - Expected: the status in plain words.
   - Fix: write "`uv sync` was not run yet; `uv pip install` works".

7. `[severity: minor]` `[type: maintainer-decision]` `[goal: 3]` **The BuildKit port is not bound to the loopback explicitly.**
   - Where: `docs/security-model.md:64` and `:208`, `internal/image/builder.go:346`.
   - What happened: "It has no TLS and no authentication. The msb SDK documentation says that the port is on the loopback: not known on a Host." The code already has `LoopbackPorts`, which binds `127.0.0.1`, and uses it for MCP servers only.
   - Expected: the same explicit binding for the builder.
   - Fix: publish the builder port with `LoopbackPorts`, then remove the "not known".

8. `[severity: minor]` `[type: product]` `[goal: 2]` **The advice of `check` omits the cost of an IP rule.**
   - Where: output of `check`, quoted in `docs/sandbox/how-to-allow-a-domain.md:107`.
   - What happened: "Use an IP or a CIDR rule to keep strict on". If I follow it, `check` is green, but `db.example.com` does not resolve in the sandbox. Only the documentation says so (`network-reference.md:42`).
   - Expected: the consequence in the message.
   - Fix: add "(then connect by address: the name does not resolve)".

9. `[severity: minor]` `[type: doc]` `[goal: 2]` **Wrong direction for a table.**
   - Where: `docs/sandbox/reference.md:165`.
   - What happened: "The table below gives the result for each kind of variable." The table is above, at lines 155-159. The paragraph is also very dense.
   - Expected: a correct pointer and shorter paragraphs.
   - Fix: write "the table above", and split the paragraph by topic.

10. `[severity: important]` `[type: replay-gap]` `[goal: 2]` **No run of my scenario exists.**
    - Where: `<WS>/replays/` is empty. `docs/sandbox/reference.md:167` says "`uv sync` uses the same settings (not run)."
    - What happened: I cannot confirm any step after `plan`.
    - Expected: the runs listed in section 7.
    - Fix: record first `la-boiste ssh -- env` with an interactive `env`, then `uv sync`, then a TLS login to PostgreSQL.

## 11. Out of scope

| What I wanted | Where the limit is stated | Minute | In time? |
|---|---|---|---|
| A database password that the agent cannot read | `docs/sandbox/network.md:56`: "A database password cannot be a secret placeholder (HTTP headers only: see [Behavior](secrets.md#behavior))." | 18 | In time |
| Strict mode on with a domain rule on 5432 | `docs/technical-choices.md:127`: "With la boiste, a protocol that is not HTTP needs strict mode off or an IP rule" | 14 | In time |
| A token limited to some branches | `docs/sandbox/how-to-work-on-a-project.md:165`: "La boiste cannot limit a push to some branches" | 40 | Late in my reading, but no work lost. No finding. |
| A record of denied requests | `docs/sandbox/network-reference.md:49`: "None. msb exposes no such record." | 22 | In time |
| PostgreSQL with TLS known to work | Not stated clearly | 45 | Late: finding 2 |

Opinion: the scope is right for one person on one Mac.

## 12. What works well

- The README says "tested on one Mac" and "largely vibe-coded", and lists what stays open before the install is finished.
- `technical-choices.md` says what a container does better. This convinced me more than any claim.
- The strict mode section: behaviour, field, `check` and `plan` output, then dated tests.
- The four-step HTTPS path in `network.md`.
- The reasons for the outside filter and for no route to the Host, in `architecture.md`.
- Preset 3 of the agent guide is almost my file, and its announced `check` result matches mine exactly.
- `check` and `plan`: the rule is marked `# needs strict off`, secrets show their source and destination, never their value.
- "Not known" is written where it is true.
