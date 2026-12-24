# Persona review: Karim (skeptical backend developer), run 202612231728, round 1

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy: yes.** My context held the maintainer's private project notes. Their first heading is `# Tech Documentation Analysis`, and auto-memory notes start with `- [Assisted-by trailer](feedback-assisted-by-trailer.md)`. I did not use them. I found every fact through README links or through greps that Karim does (SNI, CA, uv, rebuild). The notes name some of the pages that I opened (network-reference strict mode, reference environment variables). So my path to those pages can be a little shorter than a real reader's path. Read the findability data with this in mind.
2. **File read outside `<WS>`: no.** I only listed the names in the report folder (`assist/`, `meta.md`) to see whether my report already existed. I did not read those files. I read no Go code.

`<WS>/replays/` is empty (0 files). So every stage B step is a replay gap.

## 1. Verdict

"This is the first sandbox README I read that tells me where the filter sits and what stays open. The strict-mode tables use real hosts and real commands, and I trust them. But the PostgreSQL facts contradict each other across three pages. The one Python preset sits in a page 'for an AI agent'. And it took me 62 minutes to be sure of my file, against my 45."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 8 | Stage A passed `check` and `plan` at about 41.6 min, inside 45. The database question stayed ambiguous until after the budget. |
| Ease | 7 | `grep` finds each fact fast. The Python + uv + PostgreSQL preset is only in `docs/agent-guide.md`, and no examples page lists a Python managed-image example. |
| Clarity | 6 | Three contradictions on what is tested (remote DB, non-SSH TCP, Python from mise). The strict-off table and the `check` warning say more than the tests show. |
| Time | 5 | 62 min in total, budget 45. About 19 min went to four explanation pages that repeat the same reasons. |

**Product confidence: 5/10.** Limiting steps:

- Remote PostgreSQL: only an 8-byte `SSLRequest` ran, with bare `msb run` and not in a la boiste sandbox. A full SQL login is not tested.
- Python from mise in a closed build: `docs/verification.md` says both "not verified" and "verified".
- Fine-grained GitHub token push: not verified. The test used a broad token.
- Named `dir` volume after `rebuild`: no explicit verification row.
- No replay of any stage B step.
- msb 0.8 (beta), la boiste pre-1.0, tested on one Mac only.

## 3. Reading log

Speeds: 250 wpm careful, 700 wpm skim. Each page includes 0.5 min for the change of page.

| # | Page | Words | Words read | Mode | Min |
|---|---|---|---|---|---|
| 1 | README.md | 1600 | 1600 (459 careful: What it protects, What stays open, Why; the rest skimmed) | skim + careful | 3.5 |
| 2 | docs/technical-choices.md | 2069 | ~1400 (800 careful: msb, TLS interception, one channel, Other projects; 600 skim) | careful sections | 4.6 |
| 3 | docs/architecture.md | 1712 | ~1000 (600 careful: who talks to whom, vsock, filter outside, credentials; 400 skim) | careful sections | 3.5 |
| – | search `SNI`, `CA`/`SSL_CERT_FILE` in docs/ | – | – | search ×2 | 0.6 |
| 4 | docs/sandbox/network.md | 2184 | ~1800 (1100 careful: outbound, domains, non-HTTP, TLS cost; 700 skim) | careful sections | 5.9 |
| 5 | docs/sandbox/network-reference.md | 3565 | ~2000 (700 careful: strict mode; 1300 skim: rules, test table, unknown) | careful + skim | 5.2 |
| 6 | docs/README.md | 754 | 754 | skim | 1.6 |
| 7 | examples/README.md | 736 | 736 | skim | 1.6 |
| 8 | examples/daily-driver/Boistefile.cue | 255 | 255 | careful | 1.5 |
| – | search `uv` in docs/ and examples/ | – | – | search | 0.3 |
| 9 | docs/agent-guide.md | 2692 | ~550 (headings, intro, Preset 3) | careful section | 2.3 |
| – | Write the file, run `check` | – | – | action | 3.0 |
| 10 | docs/sandbox/secrets.md | 2791 | ~1500 (900 careful: summary, `secrets` field, behavior, limits; 600 skim) | careful sections | 5.0 |
| – | Add the secret, token file, `check` fails (no file), fix, `plan` | – | – | action | 3.0 |
| 5r | Return: network-reference.md#strict-mode (link of the `check` warning) | 3565 | ~140 | return | 1.1 |
| 11 | docs/sandbox/how-to-work-on-a-project.md | 1724 | ~1000 (700 careful: token, credential helper, push; 300 skim) | careful sections | 3.7 |
| – | search `rebuild` in sandbox/reference.md | – | – | search | 0.3 |
| 12 | docs/sandbox/reference.md | 3496 | ~860 (environment variables, volume kinds, lifetime, what survives) | careful sections | 3.9 |
| – | search `python`, `postgres` in verification.md | – | – | search ×2 | 0.6 |
| 13 | docs/verification.md | 6186 | ~600 (In short, rows 62, 67, 123, 126) | careful rows | 2.9 |
| – | search `rebuild` in commands.md | – | – | search | 0.3 |
| 14 | docs/cli/commands.md | 9578 | ~800 (start, In a terminal, rebuild) | careful sections | 3.7 |
| – | search `env:` examples | – | – | search | 0.3 |
| 15 | examples/secrets/Boistefile.cue | ~400 | ~60 lines | skim | 1.0 |
| – | Add `env` for the DB, IP-rule variant, `check` + `plan` | – | – | action | 2.5 |

**Totals**

| Item | Minutes |
|---|---|
| Reading (pages, changes of page included) | 49.9 |
| Searches (8 × 0.3) | 2.4 |
| Returns (1) | 1.1 |
| Actions | 8.5 |
| **Total** | **61.9 against a budget of 45** |
| Wait time (apart) | Not measurable. No replays. The README says "The first build takes some minutes". |

- Time to the first concrete result (a file that passes `check`): **33.6 min**, after **9 different pages** (max 10).
- Stage A complete (secret included, `plan` correct): **41.6 min**, 10 pages.
- Different pages in total: 15. Returns: 1.

**Path**

README → technical-choices (linked from "Why") → architecture (linked from technical-choices) → grep SNI/CA → network.md → network-reference.md → docs/README.md (index) → examples/README.md → daily-driver Boistefile (the only "tools" example) → grep `uv` → agent-guide.md Preset 3 → **write + check** → secrets.md → add secret, check, plan → **return** to network-reference#strict-mode. Reason of the return: the `check` warning says "A domain rule then applies to the addresses of the domain", and I needed to know whether this also applies to my 443 rules (PyPI is on a CDN). → how-to-work-on-a-project (credential helper) → sandbox/reference (CA variables, volume survival) → verification.md (Python, PostgreSQL) → commands.md (start, rebuild) → examples/secrets (`env` from file).

**Hidden critical information**

- **The Python + uv + PostgreSQL preset** is only in `docs/agent-guide.md` ("For an AI agent. Read it once."). The examples table lists Python only as `custom-dockerfile` ("A Python API with its own image"). I found the preset only because I grep `uv`. A reader who browses would write the tool list from the daily-driver comments.
- **With strict off, ports 443 and 80 still check the name.** This fact is in the middle of the 246-word paragraph at `network-reference.md:112`. The Behaviour table (line 92) and the `check` warning say the opposite at a glance.
- **msb verifies the certificate of the upstream server.** No explanation page says this. It is only implied by a row of the secrets Behavior table (`secrets.md:112`).

**Found too late**

- The DB password cannot be a placeholder and goes in `env`, where the agent can read it. It is in `network.md:58`, in the paragraph about a database *in* the sandbox, after the remote-DB paragraph.
- `~/.gitconfig` is not in a volume, so the credential helper must be set again after each rebuild (how-to-work step 4). I found it at 46 min. It changes my rebuild check.

## 4. Assistant moments

None. Karim did not get blocked and did not turn to an assistant.

Risks for the separate assistant test with my request:

- Preset 3 has no `secrets` block and no DB password. The assistant must merge Preset 1 (`GH_TOKEN`) and find the `env` rule for the password itself. The "Merge presets" section does not mention `secrets` or `env`.
- In the infer table (`agent-guide.md:56`), the only IP example for a database is private (`10.0.0.5:N`), with "opens the local network, and `check` warns". For a remote DB, a weak model can conclude that an IP rule always warns, and choose the domain rule for the wrong reason.
- Preset 3 uses `uv: "latest"`, but the Traps table of the same page says to ask for exact pins.
- The answer to "will the DB access work, and why" depends on which sentence the assistant reads first. `network.md:54` says it worked. `network.md:56` says "A remote database is not tested". `network-reference.md:251` says non-SSH TCP is "Not tested".

## 5. Stage A: success

Files in `<WS>/work/karim/`:

- `Boistefile.cue` (domain rule for the DB)
- `ip/Boistefile.cue` (variant with an IP rule, `203.0.113.10:5432`)
- `gh-token`, `pg-password`, `ip/gh-token`, `ip/pg-password`: dummy values, mode 600

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "pyapi"

volumes: {
	work:   {kind: "dir"} // the clone: a named volume, survives a rebuild
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	image: from: mise: tools: {python: "3.13.18", uv: "0.14.0"}
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["pypi.org", "files.pythonhosted.org", "github.com", "release-assets.githubusercontent.com"]}).out,
		["db.example.com:5432"],
	])
	image: from: mise: git: {name: "Karim", email: "karim@example.com"}
	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: ["github.com"]
	}
	env: {
		PGHOST:     "db.example.com"
		PGPORT:     "5432"
		PGPASSWORD: from: file: "./pg-password"
	}
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm])
}
```

**check (domain rule):** `Result: 7 passed, 1 warning, 1 skipped. pyapi can start.` The warning on the Network line reads `sandbox: strict is off, because of these rules: db.example.com:5432. A domain rule then applies to the addresses of the domain, and a name that shares an address with it passes too. Use an IP or a CIDR rule to keep strict on (docs/sandbox/network-reference.md#strict-mode)`. This matches the line in Preset 3.

**check without the token file:** `✗ Secrets 1 error` … `# the file does not exist`, `Result: 6 passed, 1 failed, 1 warning, 1 skipped (1 error). Nothing was started.`, exit 1. The documentation told me ("`check` fails if the file of the token does not exist"), and the message is clear.

**plan:** `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` It shows:

- the tools `python = "3.13.18"` and `uv = "0.14.0"`
- `GH_TOKEN` from file, `send_to = ["github.com"]`
- `PGPASSWORD = file "…/pg-password"`
- the mounts `/home/agent/.claude` and `/home/agent/work`
- the allow list: the 3 Claude hosts, `db.example.com:5432   # needs strict off`, `github.com:443`, `release-assets.githubusercontent.com:443`, `pypi.org:443`, `files.pythonhosted.org:443`
- `strict_hostnames = false`
- a build list of 9 hosts

All are what Karim wants.

**IP variant:** `Result: 8 passed, 1 skipped. pyapi-ip is ready: la-boiste start`. It has no warning and no `strict_hostnames` line, as `network-reference.md#see-it-in-check-and-plan` says.

**Guesses**

1. That each entry of `volumes` is a "named volume" in the sense of the Volume lifetime table, so that it survives a rebuild. The page never maps "named" or "owned" to the Boistefile.
2. The exact pins `python: "3.13.18"` and `uv: "0.14.0"`. I took them from the versions in the verification text. No page says that mise knows `python@3.13.18`.
3. That `boiste.mise.tools` plus base is enough to build Python from mise. Verification contradicts itself on this point (finding 3).
4. That `env` accepts `from: file:`. I learned it from `examples/secrets/Boistefile.cue`, not from a reference table that I read.
5. Domain rule or IP rule for the DB: a judgement call. The docs give the cost but no recommendation for a remote cloud DB, whose address can change.

## 6. Stage B: commands in order

I decided each command from the documentation. For all of them, the replay is a gap: `<WS>/replays/` is empty.

| # | Command | Documentation said | Replay |
|---|---|---|---|
| 1 | Host: `mkdir -p ~/.config/la-boiste && chmod 700 …; pbpaste > …/github-token && chmod 600 …` (or `./gh-token`). The same for the DB password. | how-to-work-on-a-project step 1 | Gap (Host-only step, low risk) |
| 2 | `la-boiste start`, read the changes, answer `y` | commands.md#start: "Validate N change(s) and 1 build(s)? [y/N]". The example output is "illustrative". The README says "some minutes". | **Gap.** Verification: closed build with `uv` verified. Python from mise: contradictory (row 67 "not verified", row 123 used it). |
| 3 | `la-boiste ssh`, then `claude`, open the URL, paste the code | README Quick start 5 | **Gap.** Verification: the sign-in and a session are verified. |
| 4 | `git config --global credential.https://github.com.helper '!f() { echo username=karim; echo "password=$GH_TOKEN"; }; f'` | how-to-work-on-a-project step 4 | **Gap.** Verified with a broad-scope token. Fine-grained: not verified. |
| 5 | `git clone https://github.com/karim/pyapi ~/work/pyapi` | step 5 | **Gap.** Verified (clone over HTTPS with a placeholder). |
| 6 | `cd ~/work/pyapi && uv sync` | reference.md#environment-variables: msb sets `SSL_CERT_FILE` and `REQUESTS_CA_BUNDLE`, so `uv pip install` works. If it fails with `UnknownIssuer`, see troubleshooting.md:120. | **Gap.** `uv pip install` is verified. `uv sync` itself is not named. |
| 7 | `uv run pytest` (psycopg reads `PGHOST`, `PGPORT`, `PGPASSWORD`). Before it, a probe: `curl telnet://db.example.com:5432`. network.md says that an open TCP connection proves nothing. | network.md:54-58, network-reference.md:141 | **Gap.** Only an `SSLRequest` ran, with `msb run`. No full SQL login, no la boiste sandbox. |
| 8 | `git switch -c feat && git commit -am … && git push origin feat` | how-to-work "Get the work out" | **Gap.** Verified (push over HTTPS with a placeholder). |
| 9 | `exit`, then `la-boiste rebuild`, answer `y` | commands.md#rebuild | **Gap.** Unit tests and a manual run of rebuild. |
| 10 | `la-boiste ssh -- ls ~/work/pyapi`, then set the credential helper again (step 4) | reference.md#what-survives: "Named volume (`dir` or `disk`) \| Kept \| Kept \| Kept". `.gitconfig` is lost. | **Gap.** No explicit row "named volume content after rebuild". |

## 7. Replay gaps

1. **`la-boiste start` with `tools: {python: "3.13.18", uv: "0.14.0"}` and the build list `mise.base + mise.tools + mise.npm`.** Situation: a first build, closed build list. I need to see: the validation prompt, the build duration, and whether Python from mise builds with this list or which host is missing.
2. **`uv sync` in `la-boiste ssh`** on a project with a `uv.lock`. I need to see that it works with the msb CA through `SSL_CERT_FILE` in an SSH login shell, and how long it takes.
3. **Remote PostgreSQL from a la boiste sandbox.** Situation: `db.example.com:5432` as a domain rule (strict off), and as an IP rule (strict on). I need to see a full login and a query (`psql` or psycopg), with `sslmode=verify-full`. I expect the real server certificate, because msb does not intercept TLS on ports other than 443.
4. **`git push` with a fine-grained token**, limited to one repository with Contents read/write, through the credential helper. I need to see the push accepted.
5. **`la-boiste rebuild`, then `ls ~/work/<project>`.** I need to see the clone still there and the image replaced.
6. **The `claude` sign-in** in a sandbox with this allow list. I need to see the URL, the paste of the code, and the duration.

## 8. Answers to the questions of the persona file

**Q1. The path of a packet from `uv sync` to PyPI, which component sees it, and where TLS ends.**
`uv` in the sandbox resolves `pypi.org`. The DNS proxy of msb answers, and it answers only declared names. `uv` opens TCP to port 443. msb sits outside the MicroVM, "on the Host side". It intercepts TLS on port 443, so the TLS session of `uv` ends in msb. `uv` accepts msb's certificate because msb sets `SSL_CERT_FILE` and `REQUESTS_CA_BUNDLE` to a bundle that holds the msb CA. msb reads the SNI and `Host`, and checks them against the allow list. Then it sends the request to the real `pypi.org`, and the downloads go to `files.pythonhosted.org` in the same way. msb sees the requests and headers in clear text. The Daemon and the vsock channel are not on this path. They carry only the registry proxy, SSH signing and MCP.
Two points are not in the explanation pages. First, that msb opens a second TLS session and verifies the server certificate: this is only implied by `secrets.md:112`. Second, which msb process does this.

**Q2. Where the GitHub token lives, and who can read it.**
The real value is in a file on the Host (mode 600), so any process of my Host user can read it. At `start`, the CLI reads the file and gives the value to msb, which holds it on the Host. The value is not in the frozen copy, the Daemon log, the msb state or the logs (`secrets.md`). In the VM, `GH_TOKEN` holds the placeholder `LB_PH_GH_TOKEN`, so root in the sandbox finds no real value. msb puts the real value only in HTTP headers to `github.com`, including inside `Authorization: Basic`.
Limits: the agent can still *use* the token at github.com, with the token's rights. If github.com echoes a request header, the real value reaches the VM (reflection: "Not verified on a MicroVM"). The msb CA key on the Host is readable by each process of the Host user.

**Q3. Is an access to `db.example.com:5432` possible and safe? Under which conditions?**
It is possible on paper. With the domain rule `db.example.com:5432`, auto mode turns strict off for the whole sandbox. `check` warns, and `plan` shows `# needs strict off` and `strict_hostnames = false`. The cost: any service at the resolved address on port 5432 is reachable, and other names on that address pass on that port. Ports 443 and 80 still check the name, but only one dense paragraph says so (`network-reference.md:112`).
With an IP rule (a public IP), strict stays on and `check` gives no warning (I saw this on my variant). The cost: the address can change, and then the rule is out of date.
Evidence: a PostgreSQL `SSLRequest` got the answer `N` through a domain rule with strict off, and through an IP rule with strict on. That test used bare `msb run`. A full SQL login is not tested.
Safety: the password cannot be a placeholder, so it goes in `env`, where the agent can read it and use it. A writable DB is also a path out for data. Use a test-only DB user. The TLS of PostgreSQL on port 5432 is not intercepted ("TLS on a port other than 443 | msb does not intercept it"), so `sslmode=verify-full` should see the real certificate. This is my inference, not tested.

**Q4. Why this tool and not Docker with an egress proxy, in two sentences, from the documentation.**
La boiste gives the agent its own kernel in a MicroVM. msb filters the network on names outside the VM, where root in the sandbox cannot change the filter. Secrets enter only as placeholders, while the real value stays on the Host. One `Boistefile.cue` shows in `plan` and each change is approved by ID. A container behind an egress proxy shares the kernel and holds its secrets unless the proxy adds them. On the other hand, a proxy with `CONNECT` or SOCKS carries any TCP protocol, such as a database, and containers have the ecosystem and Linux (technical-choices.md, Other projects).

## 9. Journal

| Min | What I do | Block or reassurance |
|---|---|---|
| 0–3.5 | README | Reassured: "What stays open" lists the strict-mode trade-off and the trusted-host exfiltration in the first screen. "largely vibe-coded" is honest. |
| 3.5–8 | technical-choices | Good: real numbers (282 ms against 1270 ms), and the container comparison has a "What a container does better" list that names databases. |
| 8–11.5 | architecture | The same reasons as technical-choices (vsock, filter outside, root). "it can block SSH to the forge": "can"? Vague. |
| 11.5–12 | grep SNI, CA | Two hits for SNI, both on strict mode. No page walks one HTTPS request from start to end. |
| 12–18 | network.md | DNS proxy + TLS name check: good. Line 54: PostgreSQL "got the answer of a real server". Line 56: "A remote database is not tested". **Doubt.** "The documented way is a database in the sandbox." That does not fit my case. |
| 18–23 | network-reference | The strict-mode tables with real hosts are excellent. The 246-word paragraph is hard. The Unknown table says non-SSH TCP is "Not tested", but the page above shows IMAPS and PostgreSQL. **Second doubt.** |
| 23–28 | index, examples, daily-driver | No Python managed-image example. I learn the `tools` field from a comment. |
| 28–30 | grep `uv` → agent-guide Preset 3 | Exactly my scenario, but in a page "For an AI agent". Lucky grep. |
| 30–33.6 | Write the file, `check` | Passes with the predicted warning. **First result.** |
| 33.6–38.6 | secrets.md | The summary table answers "who holds what" at a glance. The reflection limit is stated honestly. |
| 38.6–41.6 | Add the secret, `check` fails, fix, `plan` | Clear error. `plan` shows exactly my intent. **Stage A done.** |
| 41.6–42.7 | Return to strict mode | Does strict off weaken my PyPI rules on a CDN? The answer is in the middle of the paragraph: no, for 443. I keep the domain rule and also test an IP variant. |
| 42.7–46.4 | how-to-work-on-a-project | Credential helper. `.gitconfig` is lost on rebuild: noted. |
| 46.4–50.3 | sandbox/reference | `SSL_CERT_FILE` set by msb → `uv` OK, with the exact error if not. Volume survival: "Named volume". Is mine named? I guess yes. |
| 50.3–53.8 | verification | Row 67: "`python` is not verified". Row 123 used a managed image with python and uv. **Third doubt.** The DB test was `msb run`, not a sandbox. |
| 53.8–57.8 | commands start/rebuild | The output is "illustrative", with no real durations. |
| 57.8–62 | DB `env`, IP variant | IP variant: no warning. **Over budget**, and mildly frustrated by the time spent on contradictions. |

## 10. Findings

1. `[severity: important]` `[type: doc]` **docs/sandbox/network.md:56**
   - What happened: the page says "A remote database is not tested. A domain rule or an IP rule can open the port". Two lines earlier, the same page says "the `SSLRequest` of PostgreSQL got the answer of a real server through a domain rule with strict mode off". That server is remote (`hh-pgsql-public.ebi.ac.uk`).
   - Expected: one precise statement of what ran and what did not.
   - Fix: replace the sentence with "A full SQL session with a remote database is not tested: only the PostgreSQL `SSLRequest` ran, with `msb run`, not in a la boiste sandbox."

2. `[severity: important]` `[type: doc]` **docs/sandbox/network-reference.md:251**
   - What happened: the Unknown table says "TCP protocols other than SSH and telnet, to a domain rule | Not tested." The Test results of the same page (lines 121–141) show IMAPS on port 993 and the PostgreSQL `SSLRequest` on port 5432 with a domain rule. network.md:54 also says IMAPS worked.
   - Expected: the Unknown table agrees with the tests.
   - Fix: change the row to "Protocols other than SSH, telnet, IMAPS and the PostgreSQL `SSLRequest`, and full sessions: not tested."

3. `[severity: important]` `[type: doc]` **docs/verification.md:62 and :67** against **docs/verification.md:123** and **docs/sandbox/reference.md:129**
   - What happened: line 62 says "Python from mise, private and `ssh://` dotfiles, and an open build that tries the Host are not verified", and line 67 says "`python` is not verified." But line 123 says "Verified: manual run on 2026-12-23 (msb 0.8.5, managed image with `tools: {python, uv}`, uv 0.14.0)". reference.md:129 says "Python tools (verified 2026-12-23, msb 0.8.5, managed image with `tools: {python: "3.12", uv: "latest"}`".
   - Expected: one status for "Python from mise in a managed image".
   - Fix: if the image of row 123 was built with `tools: {python: …}`, mark row 67 and the summary as verified with that build list. If it was not, say how that image got Python.

4. `[severity: important]` `[type: doc]` **docs/sandbox/network-reference.md:92**, plus the `check` warning text
   - What happened: the Behaviour table says "Strict off | The rule applies to the addresses that the domain resolved to, for every protocol. Another name that shares an address with the domain (CDN, shared hosting) passes too." The `check` warning says "A domain rule then applies to the addresses of the domain, and a name that shares an address with it passes too." Both read as if all domain rules, 443 included, lose the name check. Line 112 shows that ports 443 and 80 still check the name with strict off.
   - Expected: the short forms say which ports lose the name check.
   - Fix: add "on ports other than 80 and 443" to the table cell and to the `check` warning string.

5. `[severity: important]` `[type: doc]` **docs/sandbox/network.md:60–64** ("The cost of TLS interception")
   - What happened: no page says where the TLS of the sandbox ends and what happens on the upstream side. The page says only "msb decrypts the HTTPS traffic of the sandbox. The sandbox trusts a CA of msb." That msb opens its own TLS session and refuses an untrusted server certificate is only implied in secrets.md:112: "HTTPS with a certificate that msb does not trust | Connection reset. No real value leaves."
   - Expected: a 4-step path of one HTTPS request: DNS proxy, TLS ends in msb (msb CA through `SSL_CERT_FILE`), name check, new TLS to the server with certificate verification.
   - Fix: add this sequence to network.md#the-cost-of-tls-interception. State which trust store msb uses for the server certificate, or say "not known".

6. `[severity: important]` `[type: doc]` **docs/agent-guide.md:193** and **examples/README.md:20**
   - What happened: the only Python + uv + PostgreSQL configuration is "### Preset 3: Python with uv, PostgreSQL over TCP" in a page that starts "For an AI agent. Read it once." The examples table lists Python only as "A Python API with its own image" (Dockerfile). A human reader who does not grep `uv` does not find it.
   - Expected: a Python managed-image starting point linked from the examples or from how-to-allow-a-domain.
   - Fix: add a row to examples/README.md that links agent-guide.md#preset-3-python-with-uv-postgresql-over-tcp (or a small `examples/python-uv` folder).

7. `[severity: minor]` `[type: doc]` **docs/agent-guide.md:56**
   - What happened: the row says "A database on port N | rule `host:N` | … An IP rule `10.0.0.5:N` keeps it on, opens the local network, and `check` warns." The only IP example is private. For a remote DB, a public IP rule keeps strict on with no warning (verified on my variant). Preset 3 also has no DB password and no `GH_TOKEN`, and it uses `uv: "latest"` against the Traps row of the same page.
   - Expected: the remote case covered, and the password rule present.
   - Fix: add "A public IP rule keeps strict on with no warning. The DB password goes in `env`, and the agent can read it." Pin `uv` in Preset 3.

8. `[severity: minor]` `[type: doc]` **docs/sandbox/network.md:58**
   - What happened: "A password for such a service cannot be a secret placeholder, because a placeholder works in HTTP headers only. It goes in `env`, and the agent can read it." This sits in the paragraph about a database *in* the sandbox. It also applies to a remote database, which is the paragraph before.
   - Expected: the rule near the remote-DB text, or in secrets.md#constraints.
   - Fix: move the sentence to line 56, or say "for a database in or out of the sandbox".

9. `[severity: minor]` `[type: doc]` **docs/architecture.md:23**
   - What happened: "The egress filter is for HTTP and TLS, so it can block SSH to the forge." "Can" is vague. network-reference.md#strict-mode shows that SSH to a forge works with a domain rule on port 22 when strict is off, and that the push works with the declared key.
   - Expected: the condition, not "can".
   - Fix: "SSH to a forge needs a domain rule on port 22, which turns strict mode off (see Strict mode)."

10. `[severity: minor]` `[type: doc]` **docs/sandbox/reference.md:168–169**
    - What happened: the lifetime table uses "Named volume … Survives a rebuild." and "Owned volume … Does not survive a rebuild." No page, glossary included, says which Boistefile entries are named, or how one gets an owned volume.
    - Expected: the link from `volumes: {work: {kind: "dir"}}` to "named".
    - Fix: add one sentence: "Each entry of `volumes` is a named volume. msb makes owned volumes itself, and the Boistefile cannot declare one."

11. `[severity: minor]` `[type: doc]` **docs/architecture.md:27–37**, docs/sandbox/network.md:33, docs/technical-choices.md:58–60
    - What happened: the same rationale appears in three explanation pages: "A root user can change firewall rules, routes and DNS settings", "A network route to the Host exposes every service", "msb applies the filter outside". About 5 minutes of rereading for a reader who opens all three.
    - Expected: one place for the full rationale. The others give one sentence and a link.
    - Fix: keep the full text in network.md, and cut architecture.md to one sentence per point with a link.

12. `[severity: important]` `[type: replay-gap]` **docs/verification.md:126**
    - What happened: the DB evidence is "Verified: manual run on 2026-12-23 (msb 0.8.5, `msb run`, macOS arm64). Test: the PostgreSQL `SSLRequest` message (8 bytes)". It used no la boiste sandbox and no full login.
    - Expected: a replay of `psql`/psycopg from a la boiste sandbox with `db.…:5432`, domain rule and IP rule.
    - Fix: record that run.

13. `[severity: important]` `[type: replay-gap]` **Stage B steps 2, 6 and 10**
    - What happened: no replay exists of a start with `tools: {python, uv}`, of `uv sync`, or of a rebuild followed by `ls ~/work/<project>`.
    - Expected: these three replays.
    - Fix: record them.

## 11. What works well (do not break it)

- **README "What stays open"**: the strict-mode trade-off, the trusted-host exfiltration and "`allowOutbound` is not the only path out" are in the first screen, with links. This made me keep reading.
- **technical-choices "Other projects"**: the container comparison table plus "What a container does better", which names the database case. It answers "why not Docker + egress proxy" honestly.
- **network-reference strict mode**: the Mode/Protocol tables and the Test results table use real hosts, real commands and real errors. A skeptic trusts this.
- **`check` and `plan`**: the warning names the exact rule and links the page. `plan` marks `# needs strict off` and prints `strict_hostnames = false`. The missing-file error points at the exact secret. The IP variant behaves as documented.
- **secrets.md Summary table** ("Real value lives in / The MicroVM holds / Used by"): it answers "who holds what" in one look. The Limits table (reflection, HTTP/2, use at the allowed host) is honest.
- **reference.md#environment-variables and troubleshooting.md:120**: the `uv` + msb CA question gets the exact error (`invalid peer certificate: UnknownIssuer`), the cause and two fixes. The hosts for `uv python install` are given too.
- **Preset 3 of agent-guide**: its predicted `check` result matched the real output word for word.
