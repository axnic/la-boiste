# Report of Karim, skeptical backend developer (run 202612231728, round 3)

## 0. Context check

1. Notes about la boiste in my context before I read the clean copy: **no**. My context held general instructions of the user (coding style, tools), with nothing about la boiste except the name of the review folder.
2. Files read outside `<WS>`: **no**.

One limit of the method: my shell calls printed more text than Karim reads. The log below simulates Karim's reading. Findings that need text beyond it are marked "found by the reviewer".

## 1. Verdict

"It tells me where TLS ends, what the CA costs, what strict mode off opens, and what a container does better. That is not marketing. But nobody has done a real SQL login through it, and the 'safer' IP rule that every page recommends skips an obvious question: does my hostname still resolve?"

## 2. Scores

**Doc score: 7.5 / 10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 8 | `check` and `plan` pass at the first try, at about minute 40 of 45. |
| Ease | 7 | The preset for exactly this scenario exists, but in a page "For an AI agent". The database facts are on five pages. |
| Clarity | 8 | Precise, dated, honest. The IP rule advice is incomplete, and one closed-build limit is missing from the preset. |
| Time | 6 | Stage A is in the budget. With the checks for stage B, the total is about 6 minutes over. |

**Product confidence: 5 / 10.** What limits it:

- A full SQL login is not tested. Only an 8-byte `SSLRequest` is, with `msb run`, not in a la boiste sandbox.
- A closed image build with Python from mise is not verified. My file needs it.
- `git push` with a fine-grained token is not verified (a broad token is).
- A changed allow list applied by `start` is verified by unit tests only.
- The replay folder is empty: I saw no real output for any stage B step.
- msb is a 0.8 beta, and the project had one test Mac.

## 3. Reading log

The word counts of the pages come from `wc -w`. The words read and the minutes are estimates, from 250 words/min (careful) and 700 words/min (skim).

| # | Page | Words | Careful | Skimmed | Minutes |
|---|---|---|---|---|---|
| 1 | README.md | 1474 | 0 | 1474 | 2.1 |
| 2 | docs/architecture.md | 1729 | 900 | 829 | 4.8 |
| 3 | docs/technical-choices.md | 2056 | 900 | 1156 | 5.3 |
| 4 | docs/sandbox/network.md | 2194 | 1400 | 794 | 6.7 |
| 5 | docs/sandbox/network-reference.md | 3624 | 1100 | 1200 | 6.1 |
| 6 | docs/agent-guide.md (preset 3 only) | 2714 | 150 | 0 | 0.6 |
| 7 | docs/sandbox/how-to-work-on-a-project.md | 1757 | 600 | 1157 | 4.1 |
| 8 | docs/cli/host-integration.md (Value sources) | 1485 | 250 | 0 | 1.0 |
| | **First `check` that passes** | | | | |
| 9 | docs/sandbox/reference.md (environment variables, what survives) | 3748 | 350 | 300 | 1.8 |
| 10 | docs/sandbox/secrets.md | 2824 | 400 | 500 | 2.3 |
| 11 | docs/cli/commands.md (`start`, `rebuild`) | 9634 | 250 | 0 | 1.0 |
| 12 | docs/verification.md (search, then rows) | 6317 | 250 | 0 | 1.0 |
| R1 | Return to network-reference.md | | | | 2.3 |

| Total | Minutes |
|---|---|
| Reading | 36.8 |
| Page changes (11 x 0.5) | 5.5 |
| Searches (8 x 0.3) | 2.4 |
| Returns (1) | 2.3 |
| Actions (write 3, `check` 0.5, `plan` and read 1) | 4.5 |
| **Total against the budget** | **51.5 / 45** |
| Wait time | Not measured: no replay |

- Time to the first concrete result: about 39 minutes. Stage A complete at about 40 minutes.
- Pages before the first result: 8 (maximum 10). Pages in total: 12. Returns: 1.

**Path:** README > architecture > technical choices > network > network reference > (Ctrl-F `uv`, `postgres`) agent guide, preset 3 > how to work on a project > host integration > `check`, `plan` > sandbox reference > secrets > commands > verification > network reference.

**Reason of the return:** I wanted to try the IP rule that keeps strict mode on, and I looked for what happens to the name `db.example.com`. The page does not say.

**Findability**

| Fact | Pages | Returns |
|---|---|---|
| Where TLS ends | 3 (README, architecture, then the exact path in network.md) | 0 |
| Database on 5432 | 3 to the rule, 5 for the full picture | 1 |
| `uv` trusts the CA | 1 search, 2 pages | 0 |
| Token as a placeholder | 1 (README), then the how-to for the recipe | 0 |
| Clone survives a rebuild | 1 (how-to) | 0 |

**Hidden critical information, or found too late**

- Preset 3 of `docs/agent-guide.md` is almost my file. I found it only by a search, after 25 minutes. No human page on my path links to it. The link is in `examples/README.md`.
- "a closed build with `python` is not verified" is in a table cell of the library reference, not in the preset that uses it.

## 4. Assistant moments

None needed: Karim was not blocked. The nearest moment is minute 25, on `network-reference.md`, tired of reading about strict mode. Karim would have typed the request of the persona file as it is:

```text
I want an as-code sandbox for a Python project (uv) with Claude Code, a private GitHub repository (token as a secret, not in the VM), PyPI, and a remote PostgreSQL database `db.example.com:5432` for the tests. Use the documentation of "la boiste" (current folder). Write the Boistefile, and tell me if the access to the database will work, and why.
```

What can mislead an assistant:

- Preset 3 has no secret and no `DATABASE_URL`. The assistant must merge it with the how-to.
- The preset opens `github.com` for `uv python install`. That is easy to confuse with the access for `git`.
- An assistant can offer the IP rule as "safer" without a warning about name resolution, because the documentation gives none.

## 5. Stage A: success

Files, in `work/karim/`: `Boistefile.cue`, `strict/Boistefile.cue` (same, with `strict: true`), `ip/Boistefile.cue` (same, with an IP rule), and fake `github-token` and `database-url` files.

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "karim-api"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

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
		["github.com:443", "pypi.org:443", "files.pythonhosted.org:443"],
		["db.example.com:5432"], // turns strict mode off
	])
	// readable by the agent: a placeholder works in HTTP headers only
	env: DATABASE_URL: from: file: "./database-url"
	secrets: GH_TOKEN: {
		from: file: "./github-token"
		sendTo: ["github.com"]
	}
}
```

| File | `check` | `plan` |
|---|---|---|
| Main | `Result: 7 passed, 1 warning, 1 skipped. karim-api can start.` Warning: `sandbox: strict is off, because of these rules: db.example.com:5432.` | `"db.example.com:5432",   # needs strict off`, `strict_hostnames = false` |
| `strict: true` | Same result line. Warning: `sandbox: strict is true, so these rules do not work: db.example.com:5432` | `# does not work: strict is true` |
| IP rule | `Result: 8 passed, 1 skipped. karim-api is ready: la-boiste start` | The rule, with no mark |

`plan` of the main file (exit 0) shows what I want: 7 outbound rules, `GH_TOKEN` with its source and `send_to = ["github.com"]`, `DATABASE_URL` with its source, two writable volumes, `python` and `uv`, and a separate build list. It ends with `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` No value is shown. The documentation announced the strict mode warnings word for word.

**Guessed:**

- `env: DATABASE_URL: from: file:`. The page "Value sources" says that a Host value always uses `from`, but I saw no example of `env` with a file on my path. It passed.
- That `uv sync` uses the `python` of mise, so that no Python download is necessary and `release-assets.githubusercontent.com` can stay out of the sandbox list.
- That the name `db.example.com` does not resolve with an IP rule only (finding 1).

## 6. Stage B

`<WS>/replays/` is empty, so each step is a replay gap. The status comes from `docs/verification.md`.

| # | Command | What the documentation says | Status in the documentation |
|---|---|---|---|
| 1 | `la-boiste start`, answer `y` | Shows changes and asks for validation. The first build takes "some minutes". macOS can ask for the keychain password. | A closed build with Python is not verified |
| 2 | `la-boiste ssh`, then `claude` | Open the URL on the Host, paste the code back | Verified |
| 3 | `git config --global credential.https://github.com.helper '!f() { echo username=me; echo "password=$GH_TOKEN"; }; f'` | Gives the placeholder, msb puts the real token in the header | Verified |
| 4 | `git clone https://github.com/<owner>/<project> ~/work/<project>` | Private clone over HTTPS | Verified with a broad token |
| 5 | `cd ~/work/<project> && uv sync` | uv trusts the CA through `SSL_CERT_FILE`, which msb sets | `uv pip install` verified. `uv sync` itself is not named. |
| 6 | `uv run pytest` (database on 5432) | Works at the protocol level with strict mode off | `SSLRequest` only. Full login not tested. |
| 7 | `git push origin <branch>` | HTTPS with the token | Verified with a broad token |
| 8 | `exit`, then `la-boiste rebuild` | New root file system, volumes stay, validation asked again | Volumes documented as kept |
| 9 | `la-boiste ssh -- ls /home/agent/work` | The clone is there | Same |
| 10 | Command 3 again | The how-to says that `~/.gitconfig` is lost | Documented |

The documentation prepared me for each of these steps. It gives no figure for the first build on the page where I start it, only "some minutes". One illustrative output in `commands.md` shows `1m16s`.

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | Closed build with `tools: {python, uv}` and the three `boiste.mise` lists | That the build passes, and its duration |
| `uv sync` | Real project with a lock file, in `~/work` | No `UnknownIssuer`, no Python download |
| `psql` or `uv run pytest` | Domain rule on 5432, strict mode off, server with TLS and a password | A login and a `SELECT 1`, with `sslmode=require` and with `sslmode=verify-full` |
| The same | IP rule, strict mode on | If the name resolves, and which connection string works |
| `git push` | Fine-grained token for one repository | The push, and the refusal for another repository |
| `la-boiste rebuild`, then `ls ~/work` | After a clone | The prompts, the duration, and the clone |

## 8. Answers to the questions

**1. The path of a packet from `uv sync` to PyPI.** `uv` asks for `pypi.org`. The DNS proxy of msb answers, because the name is declared. The connection goes to port 443 through the network filter of msb, on the Host side of the MicroVM. **TLS ends in msb**: `uv` trusts the CA of msb through `SSL_CERT_FILE`. msb checks the SNI and the `Host` header, then opens a new TLS session to PyPI and checks its certificate. The packages come from `files.pythonhosted.org` by the same path. So msb sees the requests in clear text. The Daemon and the vsock channel do not see this traffic. Not known, and stated: the trust store that msb uses for PyPI.

**2. Where the GitHub token lives, and who can read it.** In my file on the Host, and in msb when the environment runs. The sandbox holds `LB_PH_GH_TOKEN`, also for root. msb puts the value in HTTP headers to `github.com` only. Processes with my user rights on the Host can read the file. The agent cannot read the token, but it can use it at `github.com`. If the host sends the header back, the sandbox gets the real value.

**3. Is `db.example.com:5432` possible and safe?** Possible at the protocol level, not proven for a full login.

- Domain rule: strict mode must be off. It is automatic, `check` warns and `plan` marks it. With `strict: true`, the rule does not work.
- Cost: any service on the resolved address and port is reachable, with no check of the name. The names on ports 80 and 443 are still checked.
- msb does not intercept TLS on 5432, so the client sees the real certificate of the server.
- IP rule: strict mode stays on, but the address can change. The documentation does not say what happens to the name.
- The database password is in `env`, so the agent can read it. Use a test database and an account with few rights.

**4. Why not Docker with an egress proxy?** La boiste gives the agent its own kernel and a domain filter outside the machine, so root in the sandbox cannot change it, with secrets as placeholders and one file whose changes I approve before `start`. Docker with a proxy can do much of this if I build the network myself, and it is better for a database, for Linux and for the ecosystem.

## 9. Journal

| Minute | What happens |
|---|---|
| 0 | README. "What stays open" is next to "What it protects": good sign. "largely vibe-coded" worries me, but it is said. |
| 3 | "Why la boiste" is about Orca. This is not my question. A link goes to the technical choices. |
| 5 | Architecture. One vsock channel, no route to the Host, filter outside: clear and argued. |
| 10 | Technical choices. A table against a container with an egress proxy, and "What a container does better" names my database. I trust the author more. |
| 16 | Network. The four steps of an HTTPS request are what I came for. |
| 23 | Network reference. Strict mode has tests, dates and a PostgreSQL row. Dense, but it is evidence. |
| 29 | Ctrl-F `uv`: preset 3 is my project. Why is it in a page for AI agents? |
| 31 | How to work on a project: token, credential helper, clone. Copy and adapt. |
| 37 | I write the file. |
| 39 | `check` passes at the first try. The warning is the one that I expected. |
| 40 | `plan` shows all that I want. Stage A is done. |
| 42 | `uv` and the CA: the answer is exact, with the failure case. |
| 45 | Budget used. The password in `env` and the rebuild are clear. |
| 48 | I go back for the IP rule: does the name resolve? No answer. I stay with the domain rule. |
| 51 | Stop. I would try it one evening with a test database, not with a client project. |

## 10. Findings

1. `[important]` `[doc]` `docs/sandbox/network.md:56`
   - What happened: "For a remote database, use a domain rule on its port (strict mode off, `check` warns) or an IP rule (strict mode on)." The Network reference says "The DNS proxy of msb answers only the declared names." So with an IP rule only, `db.example.com` should not resolve in the sandbox, and a connection string with the name should fail. No page says so. This is a deduction from the documentation, not a test. The same advice is in `docs/sandbox/how-to-allow-a-domain.md:97`, `docs/security-model.md:152` and the warning of `check`.
   - Expected: the consequence for the client, next to the advice.
   - Fix: say that an IP rule does not make the name resolve, and that the client must use the address (for `libpq`, `hostaddr` with `host` keeps the check of the certificate name), after a test.

2. `[important]` `[replay-gap]` `docs/sandbox/network-reference.md:142`
   - What happened: "A full SQL login is not tested." The limit is honest and repeated on several pages, but it is the center of my scenario.
   - Expected: one real login from a la boiste sandbox.
   - Fix: record a login and a `SELECT 1` with a domain rule, then with an IP rule, on a server with TLS.

3. `[important]` `[doc]` `docs/agent-guide.md:196`
   - What happened: preset 3 gives a closed build with `python` and only the result of `check`: "`Result: 7 passed, 1 warning, 1 skipped. python-db can start.`" The library reference (`docs/boiste-library.md:374`) says "a closed build with `python` is not verified". The preset also does not say that a full SQL login is not tested.
   - Expected: the two limits in the preset, because a reader copies it.
   - Fix: add one line: "Not verified: the closed build with `python`, and a full SQL login."

4. `[important]` `[replay-gap]` `docs/verification.md:62`
   - What happened: "A closed build with Python from mise, private and `ssh://` dotfiles, and an open build that tries the Host are not verified." My first `start` depends on it.
   - Expected: a recorded build.
   - Fix: run preset 3 with `start` and record the result and the duration.

5. `[minor]` `[doc]` `docs/agent-guide.md:3`
   - What happened: "For an AI agent. Read it once." The only complete Python, uv and PostgreSQL file is on this page. A human reader finds it by a search, or in the table of `examples/README.md`.
   - Expected: an example folder, as for the other scenarios.
   - Fix: make `examples/python-uv/` from the preset, or link the preset from "Protocols that are not HTTP" in `network.md`.

6. `[minor]` `[doc]` `docs/cli/commands.md:168`
   - What happened: "When nothing fails, the last line is `Result: 8 passed, 1 skipped. <name> is ready: la-boiste start`." With a warning, nothing fails, but my last line was `Result: 7 passed, 1 warning, 1 skipped. karim-api can start.`
   - Expected: the two forms.
   - Fix: add the form with a warning.

7. `[minor]` `[product]` `check` with `strict: true`
   - What happened: the warning says `these rules do not work: db.example.com:5432`, then the result says `karim-api can start.` The start is possible, but a declared access is known to be dead.
   - Expected: a last line that recalls it.
   - Fix: add "1 rule does not work" to the result line.

8. `[minor]` `[product]` `internal/diagnostic/semantic.go:142`
   - What happened: the warning ends with `(docs/sandbox/network-reference.md#strict-mode)`. A user who installed the binary has no `docs/` folder.
   - Expected: a link that opens.
   - Fix: print the URL of the page. I opened this file only to find the source of the message.

9. `[minor]` `[doc]` `README.md:204`
   - What happened: "I use Orca, which connects to remote machines over SSH. _La boiste_ keeps this model." The section "Why la boiste" does not answer "why not a container with a proxy". The good answer is at the end of `technical-choices.md`.
   - Expected: the answer in one sentence, or a link that names it.
   - Fix: name the comparison in the link, for example "compared with a container behind an egress proxy".

10. `[minor]` `[doc]` `docs/sandbox/reference.md:130`
    - What happened: "`uv pip install` works because msb sets `SSL_CERT_FILE` and `REQUESTS_CA_BUNDLE`." The answer is exact, but it is in a paragraph of about 150 words, and `uv sync`, the usual command of a uv project, is not named.
    - Expected: a short table: tool, trusts the CA, why.
    - Fix: split the paragraph into a table, and test `uv sync`.

## 11. What works well

- The four steps of an HTTPS request in `network.md` ("One HTTPS request on port 443 takes this path"). This is the "how it really works" that I wanted.
- The strict mode section: the behaviour, the cost and the tests, with dates and versions.
- "What a container does better" in `technical-choices.md`. It gives the database as an example against the project itself.
- "What stays open" in the README, next to the promises.
- The warnings of `check` and the marks of `plan` match the documentation word for word.
- The token recipe: the exact credential helper, the check with `echo $GH_TOKEN`, and the warning that `~/.gitconfig` is lost after a rebuild.
- The statement that a database password cannot be a placeholder, with the reason.
- The summaries "In short" at the top of the pages. They let me skim without fear.
