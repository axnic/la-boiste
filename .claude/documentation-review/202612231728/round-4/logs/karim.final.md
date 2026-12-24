# Karim, skeptical backend developer: round 4, run 202612231728

*(Same content as `/tmp/lb-dr-runner/out-202612231728-4/karim.md`.)*

## 0. Context check

1. Notes about la boiste before the clean copy: **no**. My context held generic user instructions and tool lists only. The workspace path contains `lb-documentation-review`.
2. Files read outside `<WS>`: **no**. (I listed the report folder, and opened no file in it.)

Reliability notes:

- To play the persona, I opened more text than Karim reads (all of `network.md`, `network-reference.md` and `how-to-work-on-a-project.md`). The log counts only what he reads. Its minutes are estimates.
- `<WS>/replays/` is **empty**. Every command of stage B is a replay gap, and wait time is unknown.
- Go code: one search, for the text of the strict mode warning (finding 2).

## 1. Verdict

"This one explains how it works: filter outside the VM, TLS that ends in msb, one vsock channel, and a fair comparison with a container behind a proxy. My file passed `check` the first time the token file existed, but nobody has run a real SQL login or built this Python image with a closed network, so I try it on a side project, not on client work."

## 2. Scores

**Doc score: 8/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 9 | Stage A done at about minute 41 of 45. A preset gives almost my exact file. |
| Ease | 7.5 | The preset is in a page "For an AI agent". The TLS answer is one hop away from the architecture page. |
| Clarity | 8 | Honest about what is not tested. The strict mode warning says more than the reference says, and nothing tells me where the password of a remote database goes. |
| Time | 7 | Stage A uses 90 % of the budget. Stage B goes over it. |

**Product confidence: 5/10.** Steps that limit it:

- Closed build with `python`: not verified (stated by the docs).
- Full SQL login: not tested (stated by the docs).
- `uv sync`: not run (stated by the docs; `uv pip install` is verified).
- Push with a fine-grained token: not verified (stated by the docs; a broad token is verified).
- No replay for any step.

## 3. Reading log

| # | Page | Words | Read | Mode | Min |
|---|---|---|---|---|---|
| 1 | `README.md` | 1466 | 800 + 666 | careful + skim | 4.2 |
| 2 | `docs/architecture.md` | 1729 | 800 + 929 | careful + skim | 4.5 |
| 3 | `docs/technical-choices.md` | 2056 | 750 + 1306 | careful + skim | 4.9 |
| 4 | `docs/README.md` | 785 | 785 | skim | 1.1 |
| 5 | `docs/sandbox/network.md` | 2198 | 1000 + 1198 | careful + skim | 5.7 |
| 6 | `docs/sandbox/network-reference.md` | 3671 | 700 + 1100 | careful + skim | 4.4 |
| 7 | `examples/README.md` | 779 | 779 | skim | 1.1 |
| 8 | `docs/agent-guide.md`, preset 3 | 2743 | 250 | careful | 1.0 |
| 9 | `docs/boiste-library.md`, build hosts | 2528 | 250 | careful | 1.0 |
| 10 | `docs/sandbox/how-to-work-on-a-project.md` | 1757 | 500 + 400 | careful + skim | 2.6 |
| | **`check` passes, then `plan`** | | | | |
| 11 | `docs/sandbox/reference.md`, environment variables | 3788 | 300 | careful | 1.2 |
| 12 | `docs/sandbox/secrets.md`, placeholders | 2859 | 350 | careful | 1.4 |
| 13 | `docs/sandbox/how-to-allow-a-domain.md` | 1183 | 500 | skim | 0.7 |
| 14 | `docs/cli/commands.md`, `start` and `rebuild` | 9657 | 700 | skim | 1.0 |
| 15 | `docs/cli/how-to-change-an-environment.md` | 1450 | 400 | skim | 0.6 |
| 16 | `docs/cli/troubleshooting.md`, `uv` | 4427 | | search | 0.3 |
| 17 | `docs/verification.md` | 6374 | | search (2) | 0.6 |

| Total | Stage A | Stage B |
|---|---|---|
| Reading | 30.5 | 4.9 |
| Page changes | 4.5 | 3.5 |
| Searches | 0.9 (3) | 0.9 (3) |
| Returns | 0 | 1.6 (2) |
| Actions | 4.8 | not counted: no command could run |
| **Sum** | **40.7** | **10.9** |

- Total: about **51.6 of 45 minutes**. Stage A fits. The budget ends during the preparation of stage B.
- First concrete result (`check` passes): about minute 39.7.
- Pages before it: 10, exactly the limit. Total: 17 pages, 2 returns.
- Wait time: unknown. The README says "The first build takes some minutes". An example output, marked illustrative, shows `1m16s`.

**Path**: 1 to 10, write, `check`, `plan`, 11 to 17, with two returns:

- To `network-reference.md`: how to connect with an IP rule. The page on databases only links to it.
- To `how-to-work-on-a-project.md`: copy the credential helper again, needed after a rebuild.

**Hidden critical information**

- With strict mode off, ports 80 and 443 still check the name. This is in one table cell and in the middle of a paragraph of more than 200 words (`network-reference.md:93` and `:113`). It decides whether my database rule weakens GitHub and PyPI. The warning of `check` does not say it.
- "a database protocol cannot use a secret. Use `env` or a file mount for them" is in `examples/secrets/README.md:43`. Karim does not open this page.

**Too late**: a closed build with `python` is not verified. The note is above the preset, but not in the README or in the examples table that leads to it.

## 4. Assistant moments

None needed: `check` passed without help. If he had missed the preset, he would have asked at about minute 30, on `examples/README.md`, with the request of his persona file:

```text
I want an as-code sandbox for a Python project (uv) with Claude Code, a private GitHub repository (token as a secret, not in the VM), PyPI, and a remote PostgreSQL database `db.example.com:5432` for the tests. Use the documentation of "la boiste" (current folder). Write the Boistefile, and tell me if the access to the database will work, and why.
```

Risk for an assistant: preset 3 says nothing about the database password. An assistant can put it in `secrets`, where it cannot work.

## 5. Stage A: success

File: `work/karim/Boistefile.cue`. Preset 3, plus the token secret, the git identity and a shorter GitHub list.

```cue
sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	image: from: mise: {
		tools: {python: "3.13", uv: "latest"}
		git: {name: "Karim", email: "karim@example.com"}
	}
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm])
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "pypi.org", "files.pythonhosted.org"]}).out,
		["db.example.com:5432"],
	])
	secrets: GH_TOKEN: {from: file: "./gh-token", sendTo: ["github.com"]}
}
```

| Run | Result |
|---|---|
| `check`, no token file | Exit 1, `# the file does not exist`. The documentation announces it. |
| `check`, dummy token file | `Result: 7 passed, 1 warning, 1 skipped. karim-api can start.` The warning is the strict mode one, as documented. |
| `plan` | `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` Shows the 7 rules, `# needs strict off` on the database, `strict_hostnames = false`, the secret by source and `send_to`, and both volumes. |
| Variant `strict: true` | Warning: `strict is true, so these rules do not work: db.example.com:5432`. The verdict is still `can start`. |
| Variant IP rule `203.0.113.10:5432` | `Result: 8 passed, 1 skipped.` No warning, strict stays on. |
| Variant `example.com:80` | Marked `# needs strict off` (finding 8). |

**Guesses**

1. `uv sync` uses the Python of the image, so I removed `release-assets.githubusercontent.com`. If the project asks for another Python version, uv downloads one and needs that host.
2. The database password goes in `env` or in a mounted file.
3. `.venv` is in the clone, so it is in the volume and stays after a rebuild. The documentation says nothing about `.venv` or the uv cache.

## 6. Stage B: commands in order

No replay exists for any of them.

| # | Command | What the documentation says | Status in the docs |
|---|---|---|---|
| 1 | `la-boiste start`, then `y` | Shows changes, asks to validate, builds, may trigger a macOS keychain prompt (**Always Allow**). | Closed build with `python`: not verified |
| 2 | `la-boiste ssh` | Opens a shell as `agent`. | Not looked up |
| 3 | `git config --global credential.https://github.com.helper '!f() { echo username=karim; echo "password=$GH_TOKEN"; }; f'` | Copy as is, change the user name. | Verified with a broad token |
| 4 | `git clone https://github.com/<owner>/<project> ~/work/<project>` | Must be under `~/work`. | Verified, private repository, broad token |
| 5 | `cd ~/work/<project> && uv sync` | uv trusts the CA because msb sets `SSL_CERT_FILE`. Fallback: `--tls-ca-store system`. | `uv pip install` verified, `uv sync` "not run" |
| 6 | `uv run pytest` against `db.example.com:5432` | Strict mode off lets the protocol through. | `SSLRequest` verified, SQL login not tested |
| 7 | `claude`, sign in with the pasted code | Open the URL on the Host, paste the code. | Verified |
| 8 | `git push origin <branch>` | msb puts the token in the `Authorization: Basic` header. | Verified with a broad token |
| 9 | `exit`, then `la-boiste rebuild` | New root file system, new SSH host key, named volumes stay. | Not looked up |
| 10 | `la-boiste ssh -- ls /home/agent/work/<project>` | The clone is still there. | Not looked up |
| 11 | Command 3 again | `~/.gitconfig` is not in a volume. Documented. | |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | This file, closed build with `python` and `uv` | The build succeeds with the three `mise` lists; its duration; the prompts |
| `uv sync` | A project with a lock file, only `pypi.org` and `files.pythonhosted.org` | No `UnknownIssuer`; which Python uv selects |
| `uv run pytest` or `psql` | Domain rule on 5432, strict off, database with TLS | A complete login and a query |
| Same | IP rule, strict on, `hostaddr` | The login works and the certificate name is checked |
| `git clone`, `git push` | Private repository, fine-grained token, strict off | Success, and `echo $GH_TOKEN` prints `LB_PH_GH_TOKEN` |
| `la-boiste rebuild` | Clone and `.venv` in the volume | Duration, questions, clone present, `.venv` still usable |

## 8. Answers to the questions

**1. Path of a packet from `uv sync` to PyPI.** uv asks the DNS proxy of msb, which answers only declared names. The connection leaves the MicroVM and reaches the msb filter, on the Host side. **TLS ends there**: uv sees a certificate signed by the CA of msb, which it trusts through `SSL_CERT_FILE`. msb checks the SNI and the `Host` header, then opens a second TLS session to PyPI and checks its certificate. msb sees the clear text. The Daemon and the vsock channel are not on this path. Unknown, and stated: the trust store of msb for the second session. Found in `network.md`, "The cost of TLS interception": 5th page.

**2. Where the GitHub token lives.** In my file on the Host, then in msb while the sandbox runs. The sandbox holds `LB_PH_GH_TOKEN`, and root finds nothing more. msb puts the real value in HTTP headers to `github.com` only. Who can read it: me and any process of my Host user, through the file, and msb. Two limits are stated: any process in the sandbox can *use* the token at `github.com`, and a host that echoes a header gives the value back.

**3. Access to `db.example.com:5432`.** Probably possible, not proven: the server answered a PostgreSQL `SSLRequest`, but no full login was tested.

| Option | Strict mode | `check` | Cost |
|---|---|---|---|
| Domain rule `db.example.com:5432` | Off for the whole sandbox | 1 warning | Any service at the resolved address on port 5432 is reachable, with no name check. Ports 80 and 443 keep the name check. |
| IP rule | On | No warning for a public address | The name does not resolve: connect by address. The rule is wrong when the address changes. |
| Domain rule and `strict: true` | On | Warning: the rule does not work | The database is unreachable. |

msb does not intercept TLS on 5432, so the client checks the real certificate of the server. It also means that nobody inspects what goes to the database. The password cannot be a placeholder, so the agent can read it: use a test account with few rights.

**4. Why not Docker with an egress proxy.** The sandbox has its own kernel, and the filter and the real tokens stay outside it, where root in the sandbox cannot reach them; one file describes everything, and I approve each change before it applies. A container behind a proxy can get close if I build that network myself, and it is better for raw TCP such as a database, for Linux and for the ecosystem: the documentation says so.

## 9. Journal

| Minute | Event |
|---|---|
| 0 to 4 | README. "What stays open" is before the marketing, and "largely vibe-coded" is said openly. I continue. |
| 4 to 9 | Architecture. The reasons for the external filter and for vsock are convincing. The end of TLS is a link, not an answer. |
| 9 to 15 | Technical choices. The comparison says what a container does better. This gains my trust. |
| 15 to 23 | Network. The 4 steps of an HTTPS request are what I wanted. The database section answers directly. |
| 23 to 28 | Reference. Strict mode table: good. The paragraph on its cost: I read it twice. |
| 28 to 32 | I search `postgres` and `uv`. The examples table sends me to a preset in a page for AI agents. It is almost my file. |
| 32 to 36 | Token how-to. It warns about `boiste.github.outbounds` and port 22, which I would have used. |
| 36 to 41 | I write, `check` fails on the missing token file, then passes. `plan` is readable. |
| 41 to 45 | Will uv trust the CA? Yes for `uv pip install`. `uv sync` was not run. |
| 45 to 52 | Over budget. I still look for the database password and the effect of a rebuild. |

## 10. Findings

1. `[important]` `[doc]` `docs/sandbox/network.md:56-58`, `docs/agent-guide.md:194`
   - What happened: the paragraph on a remote database does not mention its password. The next one says "A password for such a service cannot be a secret placeholder", but about a service in the sandbox. Preset 3 says nothing. The clear rule is in `examples/secrets/README.md:43`.
   - Expected: the rule where I declare the remote database.
   - Fix: in `network.md:56` and in preset 3, say that the password goes in `env` or a mounted file, that the agent can read it, and to use an account with few rights.

2. `[important]` `[product]` `internal/diagnostic/semantic.go:142`; same text in `docs/cli/commands.md:172`
   - What happened: `check` says "a name that shares an address with it passes too". The reference limits this: "passes too, on ports other than 80 and 443" (`network-reference.md:93`). From the warning alone, I believe that my database rule weakens the filter for GitHub and PyPI.
   - Expected: the same scope in the message and in the reference.
   - Fix: add "on ports other than 80 and 443" to the message, and to the similar sentence of `docs/sandbox/how-to-allow-a-domain.md`.

3. `[important]` `[replay-gap]` `docs/sandbox/network.md:56`
   - What happened: "A full SQL session is not tested." This is the center of my scenario.
   - Expected: one login and one query.
   - Fix: record a `psql` or `psycopg` session through a domain rule, with TLS, then through an IP rule.

4. `[important]` `[replay-gap]` `docs/agent-guide.md:198`
   - What happened: "Not verified: a closed build with `python`". The only Python preset uses exactly this build.
   - Expected: a preset that was built once.
   - Fix: run `start` on preset 3 and record it.

5. `[important]` `[replay-gap]` `docs/sandbox/reference.md:130`
   - What happened: "`uv sync` uses the same settings (not run)."
   - Expected: a run of the most common uv command.
   - Fix: record `uv sync` on a small project with a lock file.

6. `[minor]` `[doc]` `docs/agent-guide.md:3`, `examples/README.md:27`
   - What happened: the only Python and PostgreSQL file is in a page that starts with "For an AI agent". The examples table calls it "a preset, not a folder". A person skips this page.
   - Expected: an example folder, like the others.
   - Fix: move the preset to `examples/python-uv/` and link to it from the guide.

7. `[minor]` `[doc]` `docs/sandbox/network-reference.md:113`
   - What happened: the security cost of strict mode off is one paragraph with the test method, addresses, three ports and the advice.
   - Expected: the conclusion first.
   - Fix: start with two sentences (what becomes reachable, what stays checked), and move the test details to "Test results".

8. `[minor]` `[doc]` `docs/sandbox/network-reference.md:92`
   - What happened: with strict on, the rule applies to "TLS and HTTP", but "A rule with a TCP port other than 443, or with `/udp`, does not work". HTTP on port 80 fits both sentences, and `check` marks `example.com:80` as needing strict off.
   - Expected: a clear answer for port 80.
   - Fix: add a row "HTTP, port 80" to the protocol table, or "not tested".

9. `[minor]` `[doc]` `docs/cli/how-to-change-an-environment.md:99`, `docs/cli/commands.md:597`
   - What happened: "A rebuild builds again only the image steps that changed" against "builds all the images again". The link between them, the layer cache, is on a third page (`sandbox/reference.md:48`).
   - Expected: one statement.
   - Fix: in `commands.md`, say that `rebuild` runs all the builds, and that unchanged steps can come from the cache.

10. `[minor]` `[doc]` `docs/architecture.md`, "Who talks to whom"
    - What happened: "Where the TLS of the sandbox ends is in [The cost of TLS interception]". It is a main question for a reader of this page.
    - Expected: the answer in the sentence.
    - Fix: write "The TLS of the sandbox ends in msb, on the Host", then the link.

11. `[minor]` `[doc]` `docs/technical-choices.md:68`
    - What happened: "The cost is in [About the security model](security-model.md)" opens the top of a page of 5 526 words. The explanation is in `network.md`.
    - Expected: a link to the section.
    - Fix: link to `sandbox/network.md#the-cost-of-tls-interception`.

12. `[minor]` `[doc]` `docs/sandbox/network-reference.md:41`
    - What happened: the only recipe for an IP rule is for `libpq` (`hostaddr`), "Not verified", in a table row with the title "Name of a server with an IP rule". Nothing for a Python driver that does not use `libpq`.
    - Expected: the recipe next to the advice to use an IP rule.
    - Fix: put a connection string example in `network.md`, "Protocols that are not HTTP".

13. `[minor]` `[doc]` `docs/agent-guide.md:54`
    - What happened: the hosts of `uv python install` are given, but not which Python `uv sync` selects, or what happens to `.venv` and the uv cache after a rebuild.
    - Expected: two sentences on uv in the sandbox.
    - Fix: say when `release-assets.githubusercontent.com` is not necessary, and where `.venv` and the cache live.

14. `[minor]` `[product]` `docs/sandbox/how-to-work-on-a-project.md`, step 4
    - What happened: "The file `~/.gitconfig` is not in a volume, so run this command again after each `start` that rebuilds or recreates the sandbox." The docs are clear, but a manual step after each rebuild is not "as code".
    - Expected: a declared credential helper.
    - Fix: add a field to `image.from.mise.git` that writes the helper for a secret.

## 11. What works well

- The 4 steps of an HTTPS request in `network.md`. This is "how it really works".
- "Why the network filter is outside the sandbox": short, and correct reasoning.
- "What a container does better", with the database as the example. This honesty is the best argument of the project.
- "Verified", "not tested" and "not known", with dates and versions, on each important claim.
- The strict mode table by protocol, and the test results with real servers.
- `check` and `plan` mark the exact rule that turns strict mode off, and the result was the one that the documentation announced.
- The warning not to use `boiste.github.outbounds`, at the place where I would have used it.
- The troubleshooting title with the exact uv error, `UnknownIssuer`.
