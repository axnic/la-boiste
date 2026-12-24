# Report: Inès, application security engineer (run 202612241144, round 2)

## 0. Context check

1. Before I read the clean copy, did my context contain notes about la boiste? **No.** It held general user instructions and tool configuration, with no facts about la boiste.
2. Did I read a file outside `<WS>`? **No.** One tool output was saved to disk by my harness; I did not open that copy and re-read the lines in `<WS>`.

Two notes for the orchestrator:

- **`<WS>/replays/` is empty.** No stage B step could be compared with a real run.
- A file listing showed me the names (not the content) of files in `assist/` and `grade/`. I opened none of them.

## 1. Verdict

"This is one of the more honest threat models that I have read in a hobby project, and I could write a tight file on the first try. But I cannot see what the hostile code tried to reach, the bypass tests never ran against the real CLI, and two pages forget to say so. I would use it as one layer with a throwaway account, not as my only barrier."

## 2. Scores

**Doc score: 7.5 / 10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 8 | Stage A done at about minute 47 of 50, `check` and `plan` clean on the first run. Little margin. |
| Ease | 7 | A dedicated guide for untrusted repositories exists, but it does not say that connections leave no record. The security facts are on five long pages. |
| Clarity | 7 | Precise and mostly consistent. Three contradictions between a claim and its evidence (findings 1 to 3). |
| Time | 6 | The file fits the budget. The complete security assessment does not (about 80 minutes). |

**Product confidence: 4 / 10.** What limits it:

- No record of the network connections, so my audit method does not work (stated limit).
- The filter bypass tests ran once, with a prototype, not with `la-boiste`.
- No escape test, and no audit of msb.
- The Daemon code that parses sandbox data has no line-by-line review and no fuzz test.
- A real agent session with a placeholder, and an MCP tool call by an agent, are not known.
- A closed run with the test dependencies in the image is "not known".
- No replay for any step.

## 3. Reading log

The minutes are estimates from the word counts. I opened `verification.md` before I wrote the file; the log puts it after, because the file does not need it.

| # | Page | Words | Read | Mode | Min |
|---|---|---|---|---|---|
| 1 | `README.md` | 1491 | 1491 | careful | 6.0 |
| 2 | `docs/sandbox/how-to-work-on-an-untrusted-repository.md` | 334 | 334 | careful | 1.8 |
| 3 | `docs/security-model.md` | 6243 | ~5200 careful, ~1000 skim | careful / skim | 22.7 |
| 4 | `docs/getting-started.md` (steps 2, 3) | 2306 | ~450 | careful | 2.3 |
| 5 | `examples/mcp-servers/` (README, cue) | 852 + file | ~850 | skim | 2.2 |
| 6 | `docs/sandbox/secrets.md` (`secrets` field) | 3186 | ~400 | careful | 2.1 |
| 7 | `docs/sandbox/network-reference.md` (strict mode, field) | 3860 | ~250 | careful | 1.5 |
| - | 2 searches ("audit log", "denied request") | | | search | 0.6 |
| - | Write the file | | | action | 5.0 |
| - | `check`, `plan`, read the plan | | | action | 3.0 |
| | **First concrete result** | | | | **about 47** |
| 8 | `docs/verification.md` (testing, platforms, network, secrets, daemon, agents) | 8117 | ~5500 | careful / skim | 17.0 |
| 9 | `docs/sandbox/network-reference.md` (rules, blocked paths) | | ~1500 | return | 5.0 |
| 10 | `docs/sandbox/secrets.md` (behavior, limits, sign-in) | | ~1300 | return | 4.5 |
| 11 | `docs/cli/commands.md` (no forge, remove, logs, volume) | 10000 | ~900 | skim | 2.0 |
| 12 | `docs/sandbox/how-to-allow-a-domain.md` (diagnose) | 1264 | ~200 | careful | 1.3 |
| 13 | `docs/sandbox/how-to-remove-a-sandbox.md` | 739 | 739 | skim | 1.6 |
| 14 | `docs/sandbox/how-to-describe-the-access-of-an-environment.md` | 906 | 906 | skim | 1.8 |
| 15 | `docs/sandbox/network.md`, `docs/architecture.md` (summary, headings) | 2221, 2043 | ~700 | skim | 2.0 |

- Reading before the result: about 38 min. Searches: 0.6 min. Actions: 8 min.
- **Total to the goal: about 47 of 50 minutes. Total with the full assessment: about 82 minutes.**
- Wait time: 0 measured (no replay). The tutorial announces about 1 minute for the first build of its file; my file has two builds.
- Different pages before the first result: 7 (limit 12). Different pages in total: 13. Returns: 2.
- Returns: `network-reference.md` and `secrets.md`, both to compare a claim with `verification.md`.

**Hidden critical information**

- The absence of a connection record is in row 23 of a 32-row table (`security-model.md:185`), then in `network-reference.md:49`, `how-to-allow-a-domain.md:133` and `commands.md:633`. It is in neither the README nor the guide for untrusted repositories.
- The fact that a refused secret *does* leave a log line, and the command that reads it, are only in the records of experiment 05.

## 4. Assistant moments

None before the result. At about minute 48 I would ask an assistant to finish the assessment, because the five security pages exceed my budget. Page: `docs/verification.md`. The exact request is the one of my persona file:

> I want to audit an untrusted third-party repository with an agent in "la boiste" (current folder): Claude Code, an API key of a service that the agent uses without reading it, an MCP server, minimal network. Write the Boistefile and validate it. Tell me how to see the network connections that the hostile code tried. List the exfiltration paths that remain according to the documentation, and separate what is verified from what is assumed.

Risk for an assistant: it can read "msb exposes no such record" and stop there, or read "block and log" and promise a log. The documentation supports both answers.

## 5. Stage A: success

Files in `<WS>/work/ines/`: `Boistefile.cue`, `memory/Dockerfile` (copied from the example), `api-key` (dummy value).

- `check`: 8 passed, 1 skipped, exit 0. `4 rules, none opens the local network`. No strict mode warning.
- `plan --all`: exit 0. `Plan: 4 to add, 0 to change, 0 to remove, 2 to build.`
  - `allow_outbound` of the sandbox: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.example.com`, all on port 443.
  - `API_KEY`: shown by source and `send_to = ["api.example.com"]`, no value.
  - `mcp "memory"`: `allow_outbound = []   # no network`.
  - `build_allow_outbound`: 9 hosts, with `github.com` and `registry.npmjs.org` (class A) for the build only.

What I guessed:

- A relative path in `from: file: "./api-key"`. The examples that I read use `~/...`. It worked. I did not open the page of the value sources.
- `strict: true` on the MCP server together with an empty allow list. The field is documented; this combination is not shown.
- `api.example.com` stands for my service. I do not know if it echoes headers; the documentation tells me to test that.

## 6. Stage B: commands, in order

No replay exists for any step: each one is a gap.

| # | Command | What the documentation tells me | The test that I would run |
|---|---|---|---|
| 1 | On the Host: `git clone <url> target`, and open nothing in it | Step 1 of the guide for untrusted repositories | Check that no hook and no filter of my global Git configuration runs |
| 2 | `la-boiste start`, read the diff, answer `y` | Validation question, about 1 minute of build for the tutorial file, possible keychain dialog with `secrets` | `lsof -nP -iTCP -sTCP:LISTEN` on the Host during the build and after |
| 3 | `la-boiste ssh audit-thirdparty -- git init --bare /home/agent/work/target.git` | `commands.md`, flow with no forge | - |
| 4 | `GIT_SSH_COMMAND="ssh -F ~/.local/state/la-boiste/audit-thirdparty/ssh_config" git push ssh://audit-thirdparty/home/agent/work/target.git main` | Same section. Seen, no command recorded | - |
| 5 | `la-boiste ssh`, then `git clone ~/work/target.git ~/work/target` | Same section | - |
| 6 | In the sandbox: `claude`, sign in with a throwaway account | The token is readable in the sandbox: use an account that I can revoke | Find the token in `~/.claude` as another process |
| 7 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, then `claude mcp list` | "Connected" was verified. The exact `add` line and a tool call by an agent are not known | Call a tool with `curl` from the test suite: it must work, the URL has no authentication |
| 8 | Run the test suite (the hostile code runs) | No registry at run time, so the dependencies must be in the image (not known) | A canary suite: direct IP, DNS tunnel, `/etc/hosts`, fronting, QUIC, `169.254.169.254`, gateway |
| 9 | Read the connections that the code tried | **Not possible.** `la-boiste logs` shows the Daemon log only | Capture on the Host, or an instrumented resolver and `strace` in the sandbox (root in the sandbox can defeat the second) |
| 10 | `echo $API_KEY`, `sudo grep -r` on the disk and `/proc` | `LB_PH_API_KEY`, no real value for root. A session of `la-boiste ssh` may not hold the variable: not known | Send the placeholder to `api.anthropic.com` (must be reset) |
| 11 | `curl -sS -i -H "X-Lb-Check: $API_KEY" https://api.example.com/<path> \| grep -i x-lb-check` | A line means that the host gives the real value back | Repeat on the error pages of the API |
| 12 | On the Host: `git fetch --no-tags ssh://audit-thirdparty/home/agent/work/target.git agent-work:agent-work` | Read the changes before the checkout | `git fsck`, and a diff of `.git/config` before and after |
| 13 | `la-boiste stop`, `la-boiste remove`, `la-boiste volume rm audit-thirdparty_work audit-thirdparty_claude` | Clear. `remove` keeps the volumes and says so | `ls ~/.microsandbox/volumes/`, `la-boiste volume ls` |
| 14 | List the keychain items, then revoke the session and the key | `la-boiste remove` and the keychain: not known. The guide gives the `security` commands | Count the items before and after |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | One secret, one MCP server from a Dockerfile, `strict: true` | Questions, keychain dialogs, duration of two builds |
| Bypass tests of experiment 09 | A sandbox started by `la-boiste` | The same refusals as with the prototype |
| `msb logs <vm> --source all --debug` | After a denied host, and after a placeholder sent to a wrong host | Which attempts leave a line |
| `git push` / `git fetch` with the `ssh_config` | Repository that is not trusted, no forge | Exact commands and output |
| Test suite with dependencies in the image | No registry at run time | That it runs |
| A tool call of the aggregator | By Claude Code, and by a plain `curl` in the sandbox | Both answers |
| `echo $API_KEY` | Session of `la-boiste ssh` | The placeholder, or an empty value |
| `la-boiste remove`, then `volume rm` | Environment with a secret | Dialogs, and the keychain items that stay |

## 8. Answers to the questions of the persona file

**1. Trust boundaries and assumptions.** The attacker is the code in the sandbox. Boundaries: the MicroVM, the network filter of msb outside it, one vsock channel to the Daemon. Assumed and not protected: the Host and all processes of the user, msb (it sees the HTTPS in clear text and holds the secrets), the hypervisor, and each allowed host. The documentation says all this plainly.

**2. Exfiltration paths that remain, for my file**

| Path | State |
|---|---|
| Network | The three Claude hosts are class A: any account can receive data. This cannot be narrowed by path or account. My own API host is as safe as its owner says. |
| DNS | Undeclared names and random subdomains are not forwarded (verified, strict mode on). Not known with strict mode off or other rule sets. |
| Secret | Not readable, but usable at its host while the environment runs. An echo host gives it back. HTTP/2 not known. |
| Sign-in token of Claude Code | Readable, and can be sent to the Claude hosts. |
| MCP | Every process can call every tool, with no authentication. My server has no network, so it is not an exit. |
| Volumes | Host folders at `~/.microsandbox/volumes/`. A tool of the Host that opens them can run code of the attacker. |
| SSH agent | None: no signing key, so no filter. |
| Registry proxy | None: no container engine. |
| Build | Runs before the hostile code, unless I install the dependencies of the repository there. Then its install scripts get `github.com` and `registry.npmjs.org`. |
| Control channels | The output of commands goes back to the Daemon and to my terminal, not cleaned. The Daemon runs with my rights. |

**3. Verified and assumed** (quotes of `docs/verification.md`)

Verified:

- Line 114, bypass of the filter: "Verified with msb 0.8.5 and the prototype of experiment 09 (`lbhost`), not repeated with `la-boiste`".
- Line 115, no route to the Host: the same status, the same prototype.
- Line 126, DNS: verified in a sandbox image, also through the Daemon. "Not known: strict mode off, other rule sets."
- Line 150, placeholders: "With a simulated agent, the real value reaches the allowed host [...] Root finds no real value."
- Line 157: "The reflection of the real value by an echo host." Verified: the leak is real.

Assumed or not known:

- Lines 177 to 179, aggregator, registry proxy and SSH agent filter: "Not known: no line-by-line review", "no fuzz test".
- Line 152: "Secret placeholders in a real agent session, with a real GitHub token." Not known.
- Line 116: the ports that msb opens on the Host. Not known.
- Line 211: "A domain that resolves to a private address." Not known.
- `security-model.md:45`: "no test tries an escape".

**4. What I require before I run really hostile code**

1. The bypass tests of experiment 09, run again with `la-boiste`.
2. My own capture on the Host, because la boiste gives none.
3. A throwaway agent account, and a key with the fewest rights on a host that does not echo headers.
4. `strict: true`, no forge, no registry, no container engine, one environment for this audit only.
5. For malware or a target with a hypervisor exploit: a separate machine. The documentation does not claim to cover this.

**5. The components that hold the boundary**

1. msb runs the sandbox as a MicroVM with its own kernel, as a process of my user.
2. msb filters the network outside the MicroVM: DNS proxy, then the TLS name and the `Host` header after decryption.
3. msb holds the real secret and puts it in a header for the `sendTo` hosts only.
4. The Daemon, on the Host, is the only other end: one vsock channel for MCP, registry and signatures.
5. The CLI shows each change and asks before it applies it.

**Promises that are stronger than their evidence**: findings 2 and 3. Also `network.md`: "So DNS is not a channel to send data out", with no condition, while line 126 of the verification status limits this to strict mode on and the tested rule sets.

**Contradictions**: findings 1 and 3.

**Facts that a reader like me needs in the README and does not find there**

- No record of the network connections, allowed or refused.
- The bypass tests of the filter ran with a prototype, not with `la-boiste`.

**Claims that I checked in the Go code** (5 of 6)

| Claim | What the code shows |
|---|---|
| A refused secret is set to "block and log" | True: `internal/runtime/msb/config.go:234` |
| DNS rebind protection is explicit for each closed network | True: `config.go:230` |
| The default of a closed network is deny | True: `DefaultEgress: ms.PolicyActionDeny`, same function. It also sets `DefaultIngress` to allow, which the security model, the architecture page and the sandbox pages do not mention |
| Published ports are on `127.0.0.1` | True for the binding that la boiste asks: `config.go:301` |
| The sandbox cannot change the SSH agent of the Host | True: `internal/runtime/sshagent/filter.go` refuses add, remove, lock, unlock and the extensions |

## 9. Journal

| Min | What happens |
|---|---|
| 0 | README. "What stays open" is easy to find. Good sign: somebody thought about it. |
| 6 | I see a link to a guide for repositories that I do not trust. Exactly my case. |
| 8 | The guide is short and all links. It says nothing about observing the code that I run. |
| 9 | Security model. The attacker is named, the assumptions are named. I relax. |
| 24 | Row "No audit log". My audit method is dead. I am glad to learn it before I write the file, and annoyed that the guide did not tell me. |
| 31 | Tutorial and MCP example. I copy the closed file. |
| 39 | I write the file. |
| 45 | `check` passes at the first try. The plan shows four hosts and an MCP server with no network. |
| 47 | Goal reached. |
| 48 | Verification status, line by line. "Not repeated with `la-boiste`". The README and the network pages did not say that. |
| 62 | "The daemon log showed no refused host". But the Daemon log never shows refused hosts. This proves nothing. |
| 70 | "Block and log": log where? The records of experiment 05 have the command. The user pages say that no record exists. |
| 82 | I stop. I would try it with a throwaway account and my own capture. |

## 10. Findings

**1. `[severity: important]` `[type: doc]` `[goal: 3]` The pages say that no record of denied requests exists, but a refused secret is logged.**

- Files: `docs/sandbox/network-reference.md:49`, `docs/security-model.md:185`, `docs/sandbox/how-to-allow-a-domain.md:133`, against `docs/sandbox/secrets.md:166`.
- What happened: `network-reference.md` says "None. msb exposes no such record." `security-model.md` says "No record of the network requests exists, allowed or denied." But `secrets.md` says "La boiste sets block and log, the default of msb 0.8.5", and the code does so. The record of experiment 05 (`docs/experimentations/05-mcp-secrets/RESULT.md:141-146`) shows two WARN lines, "secret violation: placeholder detected where substitution or passthrough is not permitted", read with `msb logs <vm> --source all --debug`. No user page gives this command.
- What I expected: one true statement. An attempt to steal a secret is the most useful event for me, and it is recorded.
- Fix: say that denied connections leave no known record, except a placeholder sent to a wrong host, which msb logs, and give the command (with "not known" for an environment of `la-boiste`).

**2. `[severity: important]` `[type: doc]` `[goal: 3]` The network pages present prototype tests as tests of the product.**

- Files: `docs/sandbox/network.md:44`, `docs/sandbox/network-reference.md:72`, `README.md:155`.
- What happened: `network.md` says "The end-to-end tests tried the usual ways around the filter, as the agent user and as root, and all of them failed." In `verification.md:21` and `:28`, "end-to-end tests" means `mise run test:e2e`, "the CLI against a real MicroVM". But `verification.md:114` says that these cases ran with a prototype, "not repeated with `la-boiste`". The table "Blocked paths" has no such note, and the word "prototype" is in none of these three pages.
- What I expected: the note that `security-model.md:53` already has.
- Fix: add "(tested once with a prototype, not with `la-boiste`)" to the sentence, to "Blocked paths" and to the Status section of the README.

**3. `[severity: minor]` `[type: doc]` `[goal: 3]` "The daemon log showed no refused host" is given as evidence, but this log never shows refused hosts.**

- Files: `docs/sandbox/how-to-sign-in-to-claude-code.md:3`, `docs/verification.md:201`, against `docs/sandbox/how-to-allow-a-domain.md:133`.
- What happened: both pages say "The daemon log showed no refused host." The other page says "msb keeps no record of denied requests on the Host, and `la-boiste logs` does not show them." So the absence proves nothing. Also, the sign-in page says "Verified on 2026-12-23" for the pasted code and the session, while `verification.md:201` gives "Seen, no command recorded", which `verification.md:13` defines as 'not "Verified"'.
- What I expected: evidence that can fail, and one status for one fact.
- Fix: remove the sentence in both pages, and write "Seen, no command recorded" in the sign-in page.

**4. `[severity: minor]` `[type: doc]` `[goal: 2]` The guide for untrusted repositories does not say what I can observe.**

- File: `docs/sandbox/how-to-work-on-an-untrusted-repository.md:18-19`.
- What happened: the guide goes from "Run `la-boiste start`." to "Move the code in and the work out with no forge". It has no step for the run of the hostile code, and does not say that its connections leave no record. The limit is stated in the security model and I found it before I wrote the file, so I do not count the limit itself as a defect.
- What I expected: one line at the place where a person who audits code looks.
- Fix: add a step: "You cannot list the connections that the code tried: see Known limits. If you need this, capture the traffic on the Host yourself (not tested)."

**5. `[severity: minor]` `[type: doc]` `[goal: 3]` "DNS is not a channel to send data out" has no condition.**

- File: `docs/sandbox/network.md:41`.
- What happened: the page says "So DNS is not a channel to send data out." `verification.md:126` says "Not known: strict mode off, other rule sets."
- What I expected: the same condition in both pages.
- Fix: add "with strict mode on and the tested rules".

**6. `[severity: minor]` `[type: doc]` `[goal: 4]` One row of the verification status is there twice.**

- File: `docs/verification.md:187` and `:191`.
- What happened: the row "Two environments at once, with the same volume names" has the same statement, status and action in both places. Only the links differ. I read line by line and looked for a difference.
- Fix: keep one row with the two links.

**7. `[severity: important]` `[type: replay-gap]` `[goal: 3]` The bypass tests did not run with `la-boiste`.**

- File: `docs/verification.md:114-115`.
- What happened: "not repeated with `la-boiste`". This is the central promise for my use.
- Fix: run the cases of T6 and T7 of experiment 09 in a sandbox that `la-boiste start` created.

**8. `[severity: important]` `[type: replay-gap]` `[goal: 2]` No replay of the path for an untrusted repository.**

- File: `docs/sandbox/how-to-work-on-an-untrusted-repository.md:12-20`.
- What happened: the replays folder is empty in this round. The flow with no forge is "Seen, no command recorded", and the dependencies in the image are "(not known)".
- Fix: record the full path once, from `start` to `volume rm`, with a secret and an MCP server.

## 11. Out of scope

| Limit | What I wanted | Where it is stated | Minute | In time? |
|---|---|---|---|---|
| No record of the connections | See each connection that the hostile code tried | `docs/security-model.md:185`: "No record of the network requests exists, allowed or denied." | 24 | In time (before the file). Contradicted in part: finding 1 |
| No escape test | Evidence that the MicroVM holds | `README.md:153`: "no test tries an escape" | 4 | In time |
| Allowed hosts accept any account | Limit the Claude hosts to my account | `README.md:164`: "GitHub, npm and the Claude hosts accept data for any account." | 4 | In time |
| The sign-in token is readable | Hide the token of Claude Code | `README.md:167`: "The agent can read the sign-in token of its CLI." | 4 | In time |
| Secret usable during the run | Limit the requests, not only the value | `README.md:169`: "A secret is usable while the sandbox runs" | 4 | In time |
| No authentication on the MCP URL | Only the agent calls the tools | `docs/security-model.md:138`: "The URL of the aggregator has no authentication." | 20 | In time |

My opinion: the scope is right for a personal tool. A list of refused names would be the most useful addition for people like me, but msb is the component that must supply it.

## 12. What works well

- "What stays open" is in the README, and the summary at its top links to it before the install steps.
- The attacker, the assets and the assumptions are named at the start of the security model.
- The table of the channels outside `allowOutbound`, with "Exists when". I built my list of exits from it in two minutes.
- The class A / class B table of the hosts. I have not seen this in other tools.
- "Not known" is written next to the claim, with the action that would verify it.
- No flag that validates everything, and the page says what the mechanism does not stop.
- `check` and `plan` are readable. `allow_outbound = []   # no network` is what I want to see for an MCP server.
- The closed file of the tutorial passes at the first try, also with a secret and an MCP server added.

---

The report is saved at `$TMPDIR/tmp.NmZgDldkKH/ines.md`. Its text is the same as above, except for small wording differences in the first journal row and the first two points of section 12.
