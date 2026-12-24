# Karim, round 2 (run 202612231728)

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy: yes.** First heading of the project notes: `# Tech Documentation Analysis` (a map of where each fact lives). There were also memory notes (first line: "[Assisted-by trailer](feedback-assisted-by-trailer.md) — commits use "Assisted-by:"…") and background notes of the coordinator about earlier review rounds and maintainer decisions. I did not use them for the path, the times or the scores. One finding (F7, where msb keeps the real value of a secret) could be primed by them. I mark it, and the orchestrator can drop it.
2. **Files read outside `<WS>`: yes, one.** `~/Library/Application Support/rtk/tee/1798048487_grep_0_cli_commands_md.log`. It is the overflow log of my own `grep '^#'` on `<WS>/repo/docs/cli/commands.md`, so it contains only headings of that page. I read no other file outside `<WS>`.

Code checked (one claim, as the brief allows): `docs/sandbox/secrets.md` says "La boiste sets block and log". `<WS>/repo/internal/runtime/msb/config.go:234` has `SecretViolationAction: ms.ViolationActionBlockAndLog`. The claim is true. I also opened `docs/experimentations/08-persistence/RESULT.md` (grep only) to check the claim "a named volume survives a rebuild".

## 1. Verdict

"The how-it-works part is the best I have seen in a small project. It tells me where TLS ends, what msb sees, and what does not work, with test results and no marketing. But I read the same strict-mode and PostgreSQL facts on five pages, and one page says that the database should be in the sandbox while the preset puts it remote. My file passed `check` a few minutes over my budget."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 6 | Stage A passed `check` and `plan`, but at about 47.6 min against a 45 min budget. |
| Ease | 7 | The links lead to the right sections (architecture → TLS path, errors table → CA variables). The only table of all the Boistefile fields is in the "Agent guide" ("For an AI agent"), and I found it only through the "Python with uv" preset link. |
| Clarity | 8 | Precise and honest: "not tested" and "not known" are explicit. One unclear sentence and one mixed message about a remote database (network.md:56). |
| Time | 5 | 65.8 min in total, 47.6 min to the first result. About 5 min of that was rereading the same facts on other pages. |

**Product confidence: 6/10.** I would try it this week on a side project, not on client work. These steps limit it:

- A full SQL session through a domain rule with strict mode off is not tested. Only the PostgreSQL `SSLRequest` was tested.
- A closed build with Python from mise (the preset I used) is not verified.
- `uv sync` is not named in any test. Only `uv pip install` is.
- The push with a token was verified with a broad token only, not with a fine-grained token.
- Nothing says that the sign-in of Claude Code stays after a rebuild. "Named volume kept after rebuild" has no row in verification.md.
- I cannot build the same image twice: the Wolfi base and the agent CLIs are not pinned, and there is no no-cache rebuild. The docs say it honestly.
- msb checks the certificate of the upstream server, but "the trust store that msb uses for this check is not known".
- Tested on one Mac only, and msb is at version 0.8.
- No replay exists for any step of stage B: the replays folder is empty.

## 3. Reading log

| # | Page | Words | Words read | Mode | Min |
|---|---|---:|---|---|---:|
| 1 | README.md | 1494 | 550 careful + 944 skim | careful/skim | 3.6 |
| 2 | docs/architecture.md | 1729 | 1229 careful + 500 skim (MCP bullets) | careful | 6.1 |
| 3 | docs/technical-choices.md | 2069 | 850 careful (TLS, one channel, other projects) + 1219 skim | careful/skim | 5.6 |
| 4 | docs/sandbox/network.md | 2243 | 900 careful (protocols not HTTP, cost of TLS) + 1343 skim | careful/skim | 6.0 |
| 5 | docs/sandbox/network-reference.md | 3630 | 1100 careful (strict mode) + 1000 skim (rules, errors, blocked paths), 1 search "uv" | careful/skim/search | 6.6 |
| 6 | docs/sandbox/reference.md (#environment-variables) | 3510 | 250 first look + 550 careful | careful | 3.1 |
| 7 | examples/README.md | 760 | 760 skim | skim | 1.6 |
| 8 | docs/agent-guide.md (#catalog-fields, #preset-3) | 2692 | 250 first look + 900 skim catalog + 200 careful preset 3 + 400 skim traps | skim/careful | 3.6 |
| 9 | docs/sandbox/network.md | (2243) | ~450 reread | return | 1.4 |
| 10 | docs/sandbox/secrets.md | 2821 | 450 careful (In short, the `secrets` field) + 600 skim (behavior), 1 search | careful/search | 3.5 |
| – | Actions: write the file, `check` (token file missing), switch to `./gh-token`, `check`, `plan`, read the plan | | | action | 6.5 |
| **First result** | | | | | **47.6** |
| 11 | docs/sandbox/how-to-work-on-a-project.md | 1737 | 250 first look + 800 careful | careful | 4.1 |
| 12 | docs/cli/commands.md (#start, #rebuild) | 9578 | 1 search + 450 careful | search/careful | 2.6 |
| 13 | docs/sandbox/reference.md (#what-survives) | (3510) | ~200 | return | 1.3 |
| 14 | docs/verification.md | 6150 | 250 first look + 4 searches + ~700 careful (rows) | search/careful | 4.9 |
| 15 | docs/security-model.md (filter, secrets, channels) | 5476 | 250 first look + 1100 careful | careful | 5.3 |

Totals:

| Item | Min |
|---|---:|
| Reading, page changes included | 54.5 |
| Searches (7 × 0.3) | 2.1 |
| Returns (2) | 2.7 |
| Actions | 6.5 |
| **Total** | **65.8** (budget 45) |
| Time to first concrete result | 47.6 |
| Wait time | None measured: no replay. The docs give "The first build takes some minutes" (README), an illustrative `1m16s` (commands.md#start), a 180 s wait for the Daemon, and about 1 min to make the builder again. |

- Different pages before the first result: 9 (max 10). Different pages in total: 13. Returns: 2.

**Path:** README → architecture → technical-choices → network.md → network-reference → reference.md#environment-variables → examples/README → agent-guide#preset-3 → **network.md (return 1)** → secrets.md → [file, check, plan] → how-to-work-on-a-project → commands.md#rebuild → **reference.md#what-survives (return 2)** → verification.md → security-model.md.

- Return 1: preset 3 puts PostgreSQL on a remote host `db.example.com:5432`, but network.md:56 said "The documented way is a database in the sandbox." I came back to check if a remote database is supported or only tolerated.
- Return 2: `rebuild` says "Only the declared volumes stay". I came back to the "What survives" table to confirm the `dir` volume, and to see what is lost (`~/.gitconfig`, the files of the root file system).

**Findability:**

| Fact | Pages | Returns |
|---|---:|---:|
| Where TLS ends | 2 (architecture → network.md) | 0 |
| uv trusts the CA of msb | 2 (network-reference errors table → reference.md) | 0 |
| Remote TCP database | 3 (technical-choices, network.md, network-reference) | 1 |
| `secrets` syntax and `sendTo` | 2 (agent-guide catalog, secrets.md) | 0 |
| Python and uv in the image | 2 (examples/README → agent-guide preset 3) | 0 |
| Credential helper of git | 1 (how-to-work-on-a-project) | 0 |
| The clone survives a rebuild | 2 (commands#rebuild, reference#what-survives) | 1 |

**Hidden critical information:** none that I needed and missed.

**Information found too late, or far from where I needed it:**

- "A closed build with `python` is not verified" is in verification.md and in a long paragraph of reference.md. It is not next to preset 3, which uses exactly such a build.
- Nothing in stage A tells me that the `git config` of the credential helper is lost at each rebuild. I learned it in stage B (how-to-work-on-a-project step 4). That is acceptable.

## 4. Assistant moments

None. I was never blocked for more than 3 minutes, and preset 3 gave me a working start. If Karim had started with an assistant (the request of the persona file), these points could make a weak model fail:

- network.md:56 "The documented way is a database in the sandbox." can make an assistant say that a remote database is not supported, or add a PostgreSQL container.
- Preset 3 has no token. The assistant must merge it with preset 1 ("Merge presets" explains how).
- The catalog says `sandbox.strict` "Use when: never". So an assistant does not offer the IP rule with strict on, which is the safer choice for a database with a stable address.

## 5. Stage A: success (with the budget overrun)

Files in `<WS>/work/karim/`:

- `Boistefile.cue`:
  - Preset 3, plus the secret `GH_TOKEN` from `./gh-token` with `sendTo: ["github.com"]`, a `git` identity, and `env: PGPASSWORD: {from: file: "./pg-password"}`.
  - Rules: `boiste.claude.outbounds`, `#OnPort 443` for `github.com`, `pypi.org`, `files.pythonhosted.org` and `release-assets.githubusercontent.com`, then `db.example.com:5432`.
  - Build list: `mise.base` + `mise.tools` + `mise.npm`.
- `gh-token`, `pg-password`: dummy values, mode 600.
- `ip/Boistefile.cue`: the same file with `203.0.113.10:5432` in place of the domain rule.
- `p1/`: preset 1 as written, to check its documented result line.

`check` results:

1. With `~/.config/la-boiste/github-token`: `✗ Secrets 1 error … # the file does not exist`, exit 1. That is expected: how-to-work-on-a-project says "`check` fails if the file of the token does not exist", and the message is clear.
2. With `./gh-token`: `Result: 7 passed, 1 warning, 1 skipped. karim-api can start.`
   - Warning: `sandbox: strict is off, because of these rules: db.example.com:5432. A domain rule then applies to the addresses of the domain, and a name that shares an address with it passes too. Use an IP or a CIDR rule to keep strict on (docs/sandbox/network-reference.md#strict-mode)`.
   - This is the same result line as the documented line of preset 3.
3. IP variant: `Result: 8 passed, 1 skipped. karim-api is ready: la-boiste start`, with no strict warning. This matches network-reference "It shows nothing when strict is on".
4. Preset 1 (`p1/`): `Result: 8 passed, 1 skipped. claude-github is ready: la-boiste start`, exactly as documented.

`plan` results:

- Human format: `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`
  - Volumes `claude` and `work`.
  - The image has `tools python=3.13, uv=latest` and harness `claude`.
  - `env PGPASSWORD = file "<abs path>"`.
  - `secrets GH_TOKEN send_to ["github.com"]`.
  - `allow_outbound` holds the 3 Claude hosts, `db.example.com:5432 # needs strict off`, and the 443 rules.
  - `strict_hostnames = false`.
  - The build list has 9 hosts.
- `plan --format mermaid`: it draws the same rules, but with no strict-off mark (see F8).

What I guessed:

1. That `uv sync` behaves as the verified `uv pip install` for the CA.
2. Domain rule or IP rule for the database. I kept the domain rule of the preset and accepted the warning, because a managed database can change its address.
3. That the database password goes in `env` from a `file` source. network.md says "It goes in `env`, and the agent can read it". The syntax comes from the catalog.
4. That `github.com:443` is enough for `git push` (no `api.github.com`). how-to-work-on-a-project confirms this later.
5. `python: "3.13"` and `uv: "latest"` from the preset, although Karim wants exact pins. The docs say that only an exact version pins.

## 6. Stage B

The replays folder is empty: `grep -H '^| Command' <WS>/replays/*.md` finds no file. Each step is a replay gap. The status of each step comes from verification.md.

| # | Command (from the docs) | Documentation | Replay | Status in verification.md |
|---|---|---|---|---|
| 1 | `mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste` then `pbpaste > ~/.config/la-boiste/github-token && chmod 600 …`, the same for the database password | how-to-work-on-a-project step 1 | none | Not a la-boiste step |
| 2 | `la-boiste check`, `la-boiste plan` | Ran for real (stage A) | n/a | Verified |
| 3 | `la-boiste start`, read the changes, answer `y` | README quick start, commands#start. Wait: "some minutes", example `1m16s` (quickstart) | none | Start verified in general. "A closed build with `python` is not verified." |
| 4 | `la-boiste ssh`, then `claude`, open the URL on the Host, paste the code | README quick start | none | Verified (quickstart, pasted code, a session with a prompt) |
| 5 | In the sandbox: `echo $GH_TOKEN` (expect `LB_PH_GH_TOKEN`), then `git config --global credential.https://github.com.helper '!f() { echo username=karim; echo "password=$GH_TOKEN"; }; f'` | how-to-work-on-a-project step 4 | none | Verified (manual run, broad token) |
| 6 | `git clone https://github.com/karim/api ~/work/api` | step 5 | none | Verified (private repository, broad token) |
| 7 | `cd ~/work/api && uv sync` | reference.md#environment-variables (`uv pip install` works because msb sets `SSL_CERT_FILE`) | none | `uv pip install` verified. `uv sync` not named. |
| 8 | `curl -v telnet://db.example.com:5432` (only proves that a TCP connection opens), then `PGHOST=db.example.com PGPORT=5432 PGUSER=app uv run pytest` | network.md "Protocols that are not HTTP" | none | `SSLRequest` verified. "A full SQL login: not tested." |
| 9 | `git switch -c feat && git commit -am "…" && git push origin feat` | how-to-work-on-a-project, "Get the work out" | none | Verified (broad token). Fine-grained token: not verified. |
| 10 | `exit`, then `la-boiste rebuild`, answer `y` | commands#rebuild: "The root file system is new. Only the declared volumes stay." No duration given for a rebuild with a cache. | none | `rebuild` verified by tests and e2e |
| 11 | `la-boiste ssh -- ls /home/agent/work/api` | reference#what-survives: named volume Kept after a rebuild | none | No row in verification.md. Evidence in experiment 08 (T2 `rebuild-new-image` PASS, an msb run). |
| 12 | `la-boiste ssh`, run the `git config … helper` again ("run this command again after a rebuild"), `claude` (sign-in in the volume `claude`?) | how-to-work-on-a-project step 4, verification.md | none | "That the sign-in stays after `exit` and a new `la-boiste ssh`" is not verified. After a rebuild: not stated. |
| 13 | `la-boiste stop` | README | none | Verified |

## 7. Replay gaps

1. **`la-boiste start` of preset 3** (closed build, `tools: {python: "3.13", uv: "latest"}`, `mise.base`, `mise.tools`, `mise.npm`). I need to see the build steps, the duration, whether the build reaches every host that Python from mise needs, and the image size.
2. **`uv sync` in the sandbox** on a project with `pyproject.toml` and `uv.lock`, with `pypi.org:443` and `files.pythonhosted.org:443`. I need to see that no `UnknownIssuer` error comes, and what happens when `requires-python` asks for a Python that is not in the image.
3. **A full PostgreSQL session** through `db.example.com:5432` with strict mode off. I need `psql` or `uv run pytest` with TLS (`sslmode=require`) and a login, and the certificate that the client sees (the real one, because msb intercepts port 443 only). The same with an IP rule and strict mode on.
4. **`git push` with a fine-grained token** limited to one repository.
5. **`la-boiste rebuild`, then `ls ~/work/<project>`.** I need to see the clone still there, the duration of a rebuild with a cache, and that `~/.gitconfig` is lost (so the push fails until I set the credential helper again).
6. **The sign-in of Claude Code after a rebuild** (volume `claude`). I need to see if `claude` opens with no new sign-in.

## 8. Answers to the questions of my persona file

**1. The path of a packet from `uv sync` to PyPI, which component sees it, and where TLS ends.**

1. `uv` asks the DNS proxy of msb for `pypi.org`. The proxy answers only the declared names, and does not forward other names upstream.
2. The TCP connection on port 443 leaves the MicroVM and reaches msb, on the Host side. Root in the sandbox cannot change this filter.
3. **TLS ends in msb.** `uv` trusts the CA of msb because msb sets `SSL_CERT_FILE` and `REQUESTS_CA_BUNDLE` to `/etc/ssl/certs/ca-certificates.crt`, and the CA of msb is in that bundle.
4. msb checks the name in the SNI and in the `Host` header.
5. msb opens a new TLS session to `pypi.org` and checks its certificate. Which trust store msb uses is "not known".

`files.pythonhosted.org` takes the same path. The Daemon and the vsock channel do not see this traffic. msb sees the requests and the headers in clear text. The CA key of msb is in `~/.microsandbox/sandbox-tls/<id>/`, mode 0600, so each process of the Host user can read it.

The docs do not say which msb process does this, which upstream resolver it uses, or whether the traffic leaves through the network stack of the Host (F4).

**2. Where the GitHub token lives, and who can read it.**

- The real value is in a file of the Host (mode 600). At `start`, msb gets it and holds it on the Host. It is not in the frozen copy, not in the Daemon log, and not in the database, run files, logs or volumes of msb. Which memory or store msb uses is not said (F7).
- The sandbox holds only `LB_PH_GH_TOKEN`. msb puts the real value only in HTTP headers to `github.com`, also inside the base64 of `Authorization: Basic`, which is what `git` sends.
- Who can read the real value: me, any process of my Host user (through the file), and msb.
- Who can *use* it: every process in the sandbox, at `github.com`, while the sandbox runs, with the rights of the token. GitHub also accepts a push to any account.
- Residual risks: a host that echoes a header gives the real value to the sandbox (reflection). HTTP/2 substitution is not verified.

**3. Is access to `db.example.com:5432` possible and safe? Under which conditions?**

- **Possible.** A domain rule `db.example.com:5432` turns strict mode off for the whole sandbox.
  - `check` gives the warning, and `plan` shows `# needs strict off` and `strict_hostnames = false`.
  - With strict mode off, the rule allows the address that msb resolved for the name, on port 5432, with no check of the name. Another name on the same address passes on 5432. PostgreSQL TLS on 5432 is not intercepted: the client sees the real certificate.
  - Verified: the `SSLRequest` got an answer. A full SQL login is not tested.
  - The 443 rules still check the name with strict mode off (tested).
- **Alternative.** An IP rule `<ip>:5432` keeps strict mode on. The `SSLRequest` got an answer in the test, and `check` gives no warning (I ran it). The cost: the rule goes out of date when the address changes.
- **Safety.**
  - The password goes in `env`, and the agent can read it.
  - The database is one more host that accepts the data of the agent.
  - On shared hosting or a database pooler, other tenants on the same address and port become reachable.
  - Use a database user with the fewest rights, and use the IP rule if the address is stable.

**4. Why this tool and not Docker with an egress proxy, from the docs, in two sentences.**

"La boiste adds a closed network with a domain list, secrets of any HTTP service as placeholders, approval of each change by ID, and MCP servers in their own MicroVM", and each sandbox has its own kernel, while a container shares the kernel of the Linux VM of the engine. In return, "it is tested only on macOS with Apple Silicon, and it relies on msb, which is a 0.8 version", and a container behind a `CONNECT` or SOCKS proxy carries a database protocol more easily.

## 9. Journal

| Min | Action | Reaction |
|---:|---|---|
| 0 | README | "Pre-1.0, tested on one Mac", "largely vibe-coded", and a "What stays open" list. Honest. I keep reading. |
| 3.6 | architecture | The Mermaid "Who talks to whom" shows what is on the Host and what is in the MicroVM. The vsock argument is solid. TLS goes to a link. |
| 9.7 | technical-choices | Data behind msb (27 tests, 282 ms against 1270 ms). The container comparison is fair: "What a container does better" names my database case. |
| 15.3 | network.md | The 4-step HTTPS path is what I wanted. "Protocols that are not HTTP" repeats itself in two paragraphs, and "The documented way is a database in the sandbox" worries me: my database is remote. |
| 21.3 | network-reference | The strict-mode tables, the security cost with a real test, and PostgreSQL `SSLRequest` verified. A search for "uv" gives the errors row "`uv` needs `SSL_CERT_FILE`, which msb sets". Reassured. |
| 27.9 | reference.md#environment-variables | Who sets the CA variables, and a uv test with exact errors. "A closed build is not verified" is noted. |
| 31.0 | examples/README | "Python with uv (a preset, not a folder)" is my exact case. |
| 32.6 | agent-guide | Written for an AI, but the catalog table is the field reference that I wanted. Preset 3 has a remote `db.example.com:5432`. This contradicts network.md. |
| 36.2 | Return to network.md | Reread. I conclude that a remote database is possible and that "documented way" means "the tested way". The text does not say this. |
| 37.6 | secrets.md | The `secrets` field and `Authorization: Basic` inside base64. Good: that is how git sends a token. |
| 41.1 | Write, `check`, `plan` | The token file is missing, and the message is clear. Then 7 passed and 1 precise warning. The plan marks the rule. Done at 47.6, over budget. Frustrated by the time, not by the content. |
| 47.6 | how-to-work-on-a-project | Credential helper, the `echo $GH_TOKEN` check, "run this command again after a rebuild". Clear. |
| 51.7 | commands#rebuild, return to reference#what-survives | Volumes kept, root file system lost. |
| 55.6 | verification.md | Python closed build not verified, full SQL not tested, fine-grained token not tested. The table is honest, but it is long to search. |
| 60.5 | security-model | Secrets stay on the Host, and the list of channels outside the allow list. It confirms what I knew, and repeats it. |
| 65.8 | Stop | |

## 10. Findings

1. `[severity: important]` `[type: doc]` **docs/sandbox/network.md:56**
   - What happened: the page says "The documented way is a database in the sandbox." But docs/agent-guide.md:193 "### Preset 3: Python with uv, PostgreSQL over TCP" uses `["db.example.com:5432"]` for a remote database, and examples/README.md:26 lists that preset as an example. For a remote database, I could not tell if the docs support it or only tolerate it. I returned to the page.
   - Expected: one clear statement for a remote TCP service.
   - Fix: replace the sentence with "For a remote database, use a domain rule on its port (strict mode off, `check` warns) or an IP rule (strict mode on). A full SQL session is not tested. To avoid the rule, run the database in the sandbox."
2. `[severity: minor]` `[type: doc]` **docs/sandbox/network.md:56**
   - What happened: "A domain rule or an IP rule can open the port, and a forward from the sandbox to the Host (`ssh -R`) does not work". "The port" has no referent, and the sentence joins two facts that are not related.
   - Expected: two separate sentences.
   - Fix: "A domain rule (strict off) or an IP rule (strict on) opens the port of a remote service. `ssh -R` does not work, so a service of the Host stays unreachable."
3. `[severity: important]` `[type: doc]` **docs/sandbox/network.md:54 and :56**
   - What happened: two consecutive paragraphs give the same result. :54 says "SSH, telnet, IMAPS and NTP worked (verified 2026-12-23, msb 0.8.5)" and :56 says "SSH, telnet, IMAPS, NTP and the PostgreSQL `SSLRequest` worked with strict mode off". The same fact is also in network-reference.md:52, :142 and :251, in technical-choices.md:127 ("SSH and telnet to a domain rule work when strict mode is off"), and in verification.md. "The filter is outside, root cannot change it" is in README, architecture, network.md, security-model and technical-choices ("One channel, not a network" repeats architecture). It cost me about 5 min of rereading, and pushed stage A over budget.
   - Expected: one owner for each fact, and a link from the other pages.
   - Fix: keep the non-HTTP results in network-reference.md#test-results, and replace the other copies with one sentence and a link.
4. `[severity: minor]` `[type: doc]` **docs/sandbox/network-reference.md:39**
   - What happened: "| Place of the filter | msb, on the Host side of the MicroVM |". The packet path stops at "msb". The docs do not say which process of msb terminates TLS and filters, which upstream resolver answers a declared name, or whether the traffic leaves through the network stack of the Host (Host VPN, firewall). README only says "A corporate HTTP proxy is not supported."
   - Expected: one sentence on the process and the exit, or "not known".
   - Fix: add a row "Exit to the Internet: the msb process of the sandbox, through the network and the resolver of the Host (or: not known)".
5. `[severity: minor]` `[type: doc]` **docs/sandbox/reference.md:129**
   - What happened: "`uv pip install` works because msb sets `SSL_CERT_FILE` and `REQUESTS_CA_BUNDLE`." My scenario runs `uv sync`, which this paragraph does not name. I assumed it uses the same TLS path.
   - Expected: the status of `uv sync`.
   - Fix: add "`uv sync` uses the same TLS settings, and it was not run."
6. `[severity: minor]` `[type: doc]` **docs/agent-guide.md:195 and :275**
   - What happened: :195 says "Result: `Result: 7 passed, 1 warning, 1 skipped. python-db can start.`" and :275 says "Not tested: Linux, 8 GB Mac, SSH push outside GitHub, API key mode." Preset 3 uses a closed build with Python from mise, which verification.md calls "not verified", and a database session that is "not tested". Neither fact is next to the preset, and examples/README.md:26 sends readers to it as an example.
   - Expected: the status next to the preset.
   - Fix: add to preset 3 "Not verified: the closed build with `python`, a full SQL session."
7. `[severity: minor]` `[type: doc]` **docs/architecture.md, "Why credentials and keys stay on the Host"** (possibly primed by my context, see section 0)
   - What happened: the page says "A value in `secrets` enters the MicroVM as a placeholder only. msb holds the real value on the Host." secrets.md says only where the value is *not* ("None in the database, the run files, the sandboxes, the TLS files and the volumes of msb"). For "who can read my token", I do not know if msb keeps it in process memory or in a store of the OS.
   - Expected: where msb keeps it.
   - Fix: add one row to secrets.md#behavior: "Where msb keeps the real value: <process memory / store of the OS>, or not known".
8. `[severity: minor]` `[type: product]` **`la-boiste plan --format mermaid`**
   - What happened: the node `db.example.com:5432` has a plain `allow` edge, with no "needs strict off" mark and no strict state. The human plan shows `# needs strict off` and `strict_hostnames = false`. The `github.com` node also lists a bare `github.com` line next to `github.com:443`, probably the `sendTo` of the secret. It reads like a rule with no port.
   - Expected: the same strict information as the human format.
   - Fix: add the strict-off mark to the diagram, and label the `sendTo` line as such.
9. `[severity: minor]` `[type: doc]` **docs/sandbox/reference.md:233**
   - What happened: "| Named volume (`dir` or `disk`) | Kept | Kept | Kept |". The key promise "my clone survives a rebuild" has no row in verification.md. The evidence is in experiment 08 (an msb run), and I found it only by opening the experiment.
   - Expected: a verification row for it.
   - Fix: add a verification.md row "Named volume after `la-boiste rebuild`" with its status.
10. `[severity: minor]` `[type: doc]` **docs/README.md, Reference section**
    - What happened: no page lists the fields of a Boistefile for a human. examples/README.md:9 says "The schema is in [`internal/config/schema.cue`]". The only field table is "Catalog fields" in docs/agent-guide.md, which opens with "For an AI agent. Read it once." I found it only through the "Python with uv" preset link.
    - Expected: a link to a field table from the Reference section.
    - Fix: list "Fields of a Boistefile: [Catalog fields](agent-guide.md#catalog-fields)" in the Reference section of docs/README.md.
11. `[severity: important]` `[type: maintainer-decision]` **docs/sandbox/reference.md:45 and :48**
    - What happened: :45 says "Agent CLI versions | Not pinned. … The schema has no version field for a harness. To pin a version, use a Dockerfile image." and :48 says "La boiste has no option to build with no cache." Karim wants a sandbox "described as code" that he can build again identically. Only `tools` can pin. The docs state the limit honestly, so it is not a doc defect, but it blocks the reproducibility goal.
    - Expected: a way to pin each input of the image.
    - Fix: a version field for each harness and a digest for the Wolfi base, or document the Dockerfile route as the pinned path.
12. `[severity: important]` `[type: replay-gap]` **Full PostgreSQL session**
    - Situation: a domain rule `db.example.com:5432` with strict mode off, and an IP rule with strict mode on.
    - What I need to see: a `psql` or `pytest` login with `sslmode=require`, and the certificate that the client sees. network-reference.md:142 says "A full SQL login is not tested."
13. `[severity: important]` `[type: replay-gap]` **Closed build of preset 3 with `python`**
    - Situation: `la-boiste start` with the build list `mise.base` + `mise.tools` + `mise.npm`.
    - What I need to see: the build steps, the duration and the size.
14. `[severity: minor]` `[type: replay-gap]` **`uv sync` in the sandbox**
    - Situation: a project with `uv.lock`.
    - What I need to see: no TLS error, and the hosts used.
15. `[severity: minor]` `[type: replay-gap]` **`la-boiste rebuild`, then `ls ~/work/<project>`**
    - What I need to see: the clone, the duration with a cache, the lost credential helper, and the sign-in of Claude Code after the rebuild.
16. `[severity: minor]` `[type: replay-gap]` **The replays folder of this round is empty**
    - What happened: no step of stage B has a replay, including steps that verification.md calls verified (start, ssh, sign-in, clone and push with a token).

## 11. What works well

- architecture.md "Who talks to whom" (Mermaid source with Host and MicroVM subgraphs) answers "what runs where" in one look.
- network.md#the-cost-of-tls-interception: the 4-step HTTPS path, with "The trust store that msb uses for this check is not known". This honesty is what makes a skeptic trust the rest.
- network-reference.md#strict-mode:
  - the behaviour tables;
  - the security cost with a concrete test (`curl --resolve gist.github.com…`);
  - the test results table;
  - the PostgreSQL `SSLRequest` test with an IP-rule variant.
- The `check` warning text is precise, gives the remedy (IP or CIDR) and the doc link. `plan` marks `# needs strict off` and `strict_hostnames = false`.
- network-reference.md errors table row "`uv` needs `SSL_CERT_FILE`, which msb sets", and the uv paragraph of reference.md with the exact error (`UnknownIssuer`) and the hosts for `uv python install`.
- technical-choices.md#other-projects: a fair comparison with a container behind an egress proxy, including "What a container does better" (a `CONNECT` or SOCKS proxy for a database).
- secrets.md: the substitution inside the base64 of `Authorization: Basic`, the reflection limit with a check command, and the violation action. The code matches the text (`ViolationActionBlockAndLog`).
- how-to-work-on-a-project.md: a fine-grained token, the credential helper, the `echo $GH_TOKEN` check, and "run this command again after a rebuild".
- agent-guide.md presets 1 and 3 pass `check` with the exact result lines that they document.
