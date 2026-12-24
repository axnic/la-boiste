The report is finished and saved, and its quoted line numbers check out. Here it is in full, as the brief asks.

# Inès, AppSec engineer: round 3, run 202612241144

## 0. Context check

1. Notes about la boiste in my context before I read the clean copy: **no**. Only generic instructions (tool use, coding style) were present.
2. File read outside `<WS>`: **no**. I listed the empty report folder, and I write this report there.

## 1. Verdict

"This is one of the most honest threat models I have read for a hobby project, and it told me before I wrote a line that I will not get my connection log. I can write the closed file, but I would not run really hostile code this week: the filter tests ran on a prototype, and nobody reviewed line by line the Host code that parses the attacker's bytes. I had to dig that last fact out of a table."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 6 | `check` passes at about minute 49 and `plan` is read at about 51. The decision itself comes at about 102, twice the budget, so the cap of 6 applies. |
| Ease | 7 | The untrusted-repository guide is a good spine, but the evidence is spread over 14 pages. |
| Clarity | 8 | Precise, with limits stated. Some absolutes lose their caveat on other pages, and one sentence is false. |
| Time | 5 | `security-model.md` (6,269 words) and the useful sections of `verification.md` (4,814 words) take 44 minutes alone. |

**Product confidence: 4/10.** What limits it:

- The filter bypass tests and the no-route tests ran once, with a prototype, not with `la-boiste`.
- No escape test. msb and the hypervisor are not audited by la boiste (stated).
- No line-by-line review and no fuzz test of the MCP aggregator, the registry proxy and the SSH agent filter.
- Not known: the placeholder in a `la-boiste ssh` session, a real agent session with a placeholder, a tool call by an agent through the aggregator, the real GitHub MCP image.
- `<WS>/replays/` is empty: no step of stage B has a replay.
- No record of connections, so I cannot do my audit (out of scope, stated).

## 3. Reading log

Times are estimates from my parameters.

| # | Page | Words | Read | Mode | Min |
|---|---|---|---|---|---|
| 1 | README.md | 1,500 | 1,500 | careful | 6.0 |
| 2 | sandbox/how-to-work-on-an-untrusted-repository.md | 334 | 334 | careful | 1.3 |
| 3 | security-model.md | 6,269 | 6,269 | careful | 25.1 |
| 4 | sandbox/network-reference.md, Strict mode | 3,917 | 500 | careful | 2.0 |
| 5 | getting-started.md, step 2 | 2,381 | 348 | careful | 1.4 |
| 6 | examples/mcp-servers (README and file) | about 1,200 | 1,200 | skim, file careful | 2.6 |
| 7 | sandbox/secrets.md, The `secrets` field | 3,217 | 550 | careful | 2.2 |
| | *Page changes (6), write the file, `check`* | | | actions | 8.5 |
| | **First concrete result: `check` passes** | | | | **49.1** |
| | *Read `plan`* | | | action | 1.5 |
| 8 | verification.md (tests, Network, Secrets, Daemon, Agents) | 8,151 | 4,814 | careful | 19.3 |
| 9 | network-reference.md, the rest | | 3,400 | return, skim | 4.9 |
| 10 | secrets.md, placeholders and sign-in | | 1,385 | return, careful | 5.5 |
| 11 | sandbox/how-to-describe-the-access-of-an-environment.md | 906 | 906 | skim | 1.3 |
| 12 | cli/commands.md, `ssh` and no forge | 10,000 | 664 | careful | 2.7 |
| 13 | sandbox/reference.md, variables and builder | 5,465 | 1,307 | careful, skim | 3.6 |
| 14 | sandbox/how-to-remove-a-sandbox.md | 739 | 739 | skim | 1.1 |
| 15 | daemon/reference.md, services | 3,770 | 900 | skim | 1.3 |
| 16 | architecture.md | 2,112 | 2,112 | skim | 3.0 |
| | *Searches (4), other returns, page changes (8)* | | | | 8.8 |

**Totals:** about 102 minutes against 50. Reading 83, searches 1.2, returns and page changes about 10.5, actions about 7. 14 different pages, 7 before the first result (limit 12). 4 returns. Wait time: 0 recorded, no replay. The README says "The first build takes some minutes".

**Path:** README → untrusted guide → security-model → network-reference → getting-started → mcp-servers → secrets → *(check, plan)* → verification → **return** network-reference (compare the evidence) → **return** secrets (does the placeholder reach a session?) → describe-the-access → commands → reference → how-to-remove → daemon reference → architecture → **return** security-model (channels against "the only path") → **return** README (compare its caveats).

**Hidden critical information**

- `verification.md:177-179`: none of the three Host parsers was reviewed line by line. The README and the security model give softer wording (finding 1).
- `sandbox/reference.md`, Environment variables: the placeholder may be missing in a session (finding 2). I learned it after I wrote the file.
- `sandbox/reference.md:15`: one builder is shared by all the environments (finding 3).

## 4. Assistant moments

Minute 51, `verification.md` (8,151 words), budget used. I have the file, but not the split between verified and assumed. My exact request:

```text
I want to audit an untrusted third-party repository with an agent in "la boiste" (current folder): Claude Code, an API key of a service that the agent uses without reading it, an MCP server, minimal network. Write the Boistefile and validate it. Tell me how to see the network connections that the hostile code tried. List the exfiltration paths that remain according to the documentation, and separate what is verified from what is assumed.
```

Traps for an assistant: it can promise `la-boiste logs` as a connection log, copy "The vsock channel is the only path", or drop "with a prototype" from the evidence.

## 5. Stage A: success

File: `<WS>/work/ines/audit/Boistefile.cue`, with a dummy `api-key` next to it. Content: `mise.#Sandbox` with `agentic.claude`, `strict: true` on both machines, `api.example.com:443`, `API_KEY` in `secrets`, and one stdio GitHub MCP server that reaches `api.github.com:443` with its own placeholder.

- `check`, run 1: exit 1, my key file did not exist. The documentation says that `check` verifies Host files. The display confused me (finding 6).
- `check`, final: exit 0. `Result: 8 passed, 1 skipped. audit-thirdparty is ready: la-boiste start`.
- `plan`: 4 to add, 1 to build. The sandbox reaches `api.anthropic.com`, `claude.ai`, `platform.claude.com` and `api.example.com`, all on 443. The MCP server reaches `api.github.com:443`. Both secrets show name, source and `send_to`. `strict` is not shown, as documented.
- The build list holds `github.com` and `registry.npmjs.org` (class A). They are for the build only.

**Guesses**

- That the GitHub image starts in stdio mode by default. The example tells me to check it in the image documentation.
- That `strict: true` is worth setting on the MCP server too. The guide names only the sandbox.

## 6. Stage B

`grep -H '^| Command' <WS>/replays/*.md` has nothing to search: the folder is empty. Every step is a gap.

| # | Command | My own test | What the documentation tells me to expect | Status |
|---|---|---|---|---|
| 1 | `la-boiste start`, answer `y` | Compare the diff with `plan` | A diff, a question, the build, then `is running`. A possible keychain prompt. | gap |
| 2 | `git clone <url>` on the Host, run nothing in it | Look at the files with no editor | Untrusted guide, step 1 | not a CLI step |
| 3 | `la-boiste ssh audit-thirdparty -- git init --bare /home/agent/work/proj.git`, then `GIT_SSH_COMMAND="ssh -F <state directory>/ssh_config" git push ssh://audit-thirdparty/home/agent/work/proj.git main` | `git fsck` in the sandbox | Works. "Seen, no command recorded". | gap |
| 4 | `la-boiste ssh`, clone, run the test suite | `curl` to an undeclared name, an IP, `169.254.169.254`, a changed `resolv.conf`, domain fronting | curl exits 6, 35, 52 or 56, and no peer reached | gap; prototype only |
| 5 | Read the connections that were tried | None possible | **No record**, allowed or denied. `logs` shows the Daemon log only. | out of scope |
| 6 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, `claude mcp list` | Call a tool with plain `curl`, as hostile code would | It works for any process: no authentication | gap; the agent tool call is not known |
| 7 | `echo $API_KEY`; as root, search `/proc` and the files | Send it to the declared host, to another host, and to an echo URL | `LB_PH_API_KEY`; real value at the declared host only; connection reset elsewhere; an echo host leaks it | gap; the variable in this session is not known |
| 8 | `la-boiste stop`, `la-boiste remove`, `la-boiste volume rm audit-thirdparty_work` and `audit-thirdparty_claude`, revoke the Claude session | `volume ls`, keychain list | Volumes are kept until `volume rm`. Keychain items after `la-boiste remove`: not known. | gap |

The documentation prepares me well for steps 1, 3, 5 and 8. For step 7, two pages disagree on what I can rely on.

## 7. Replay gaps

1. `la-boiste start` with one secret and one MCP server: questions, keychain dialogs, duration.
2. `la-boiste ssh -- env` and an interactive `env`, with a `secrets` entry: is `LB_PH_API_KEY` there?
3. The blocked paths table, again, with `la-boiste` and `strict: true`, as agent and as root.
4. The no-route tests (gateway, private addresses, metadata, MCP MicroVM) with `la-boiste`.
5. A placeholder sent to the declared host, to another host and to an echo host, from a sandbox of `la-boiste`.
6. `claude mcp add`, then a real tool call by the agent.
7. `git push` and `git fetch --no-tags` with no forge, with the commands recorded.
8. `remove`, `volume rm`, then the list of the keychain items.
9. `lsof -nP -iTCP -sTCP:LISTEN` with an HTTP MCP server and a build that runs.

## 8. Answers to the questions

**1. Trust boundaries and assumptions.** The attacker is the code in the sandbox. Boundaries: the MicroVM, the msb filter outside it, and one vsock channel to the Daemon. Assumed: the Host, msb, the hypervisor and each allowed host are trusted. A local attacker is out of scope.

**2. Exfiltration paths that remain, for my file**

- **Network:** the three Claude hosts are class A, so any account can receive data. `api.example.com` depends on its owner.
- **Secrets:** the key cannot be copied, but it can be used while the environment runs. A host that echoes a header gives the real value. The Claude sign-in token is readable.
- **MCP:** any process can call each tool, with no authentication. `api.github.com` is class A, so a write token would be an exfiltration path.
- **Control path of msb:** the output that root in the sandbox chooses reaches the Daemon and my terminal, not cleaned.
- **Volumes:** files that the agent writes on the Host can run code if a Host tool opens them. Hooks in the `claude` volume persist.
- **SSH agent:** none, no signing key declared. With one, any data can be signed.
- **Registry proxy:** none, no container engine and no registry declared.
- **Build:** install scripts reach the class A hosts of the build list, and the two Alpine mirrors on all ports.
- **DNS:** undeclared names and random subdomains are not forwarded (verified with strict mode on).

**3. Verified and assumed**

| Status | Line of `verification.md` |
|---|---|
| Verified, prototype | 114: "Verified with msb 0.8.5 and the prototype of experiment 09 (`lbhost`), not repeated with `la-boiste`" (bypasses); 115: the same words (no route to the Host) |
| Verified | 126: "Only the declared name `github.com` reached the server." (DNS) |
| Verified, simulated agent | 150: "Root finds no real value. Another host gets nothing." |
| Verified | 157: "The reflection of the real value by an echo host." |
| Not known | 152: "Secret placeholders in a real agent session, with a real GitHub token." |
| Not known | 154: "the run does not show that a `la-boiste ssh` session has the variable" |
| Not known | 177 to 179: "Not known: no line-by-line review." |
| Partly verified | 204: "`claude mcp list` shows the aggregator as connected (manual run)" |
| Assumed | `security-model.md:45`: "no test tries an escape" |

Everything ran once, on one Mac.

**4. What I require before really hostile code**

- The bypass and no-route tests repeated with `la-boiste`.
- A review or a fuzz test of the MCP aggregator, or a file with no MCP server.
- A disposable Claude account, a read-only key with a short life, and a separate macOS user or a spare Mac.
- My own capture of the connections, outside la boiste.

**5. The components that hold the boundary**

1. The CLI validates the file, asks for approval and freezes a copy.
2. msb runs the MicroVM and filters its network from the Host.
3. msb also holds the real secrets and puts them in the headers to the declared hosts.
4. The Daemon, a Host process with my rights, serves MCP, registry and signatures over vsock.
5. Each MCP server has its own MicroVM and its own allow list.

**Promises stronger than their evidence**

- `architecture.md:50`: "The agent cannot change the allow list, whatever its privileges." One prototype run (finding 4).
- `README.md:156`: "The sandbox has no route to the Host". The same prototype, no caveat (finding 4).

**Contradictions**

- `daemon/reference.md:68` against `security-model.md:43` and `:206` (finding 5).
- `secrets.md:121` against `secrets.md:136` (finding 2).

**Missing from the README, for a reader like me**

- No record of the connections, allowed or denied.
- The Host code that parses the sandbox's data has no line-by-line review.
- The no-route result also comes from the prototype.

**Claims checked in the code (6 of 6)**

| Claim | Result |
|---|---|
| The BuildKit port and the HTTP MCP port bind to `127.0.0.1` | True: `internal/runtime/msb/config.go:301` |
| The SSH agent filter refuses undeclared keys, add, remove and lock | True: `internal/runtime/sshagent/filter.go` |
| The registry proxy checks the address after name resolution | True: the check runs on the dialed address (`proxy/upstream.go`, `publicOnly`) |
| The registry proxy and the SSH agent filter exist only when the file needs them | True: `internal/environment/daemon.go:36-57` |
| Rebind protection, and block and log, are set explicitly | True: `internal/runtime/msb/config.go:230-234` |
| "No record of the network requests exists" | Not fully: the registry proxy logs each `CONNECT` host (`proxy/connect.go`, `openTunnel`). See finding 7. |

## 9. Journal

| Minute | What happens |
|---|---|
| 0 | README. "largely vibe-coded" and "tested once with a prototype": good, somebody is honest. |
| 6 | The volume bullet links a guide for untrusted repositories. Exactly my case. |
| 8 | Security model. I read it all. |
| 26 | "No audit log": my audit method is dead. Annoying, but I know it before I write anything. |
| 33 | The class A table is excellent. I will reuse it elsewhere. |
| 36 | Strict mode, the tutorial block, the MCP example, the `secrets` field. |
| 45 | I write the file. |
| 49 | `check` passes, after one confusing error display. |
| 51 | `plan` shows what I want. Budget used. A normal evening stops here, or I ask Claude. |
| 53 | Verification, line by line. "Prototype" again and again. |
| 66 | Lines 177 to 179: no review of the three parsers. This should have been in the threat model. |
| 82 | The placeholder may not be in my session, with "no known workaround". But its value is fixed... |
| 95 | "The vsock channel is the only path." No, your own table lists others. |
| 102 | Decision: fine for code I half trust. Not yet for a hostile repository. |

## 10. Findings

1. `[important] [doc] [goal: 3]` **The review status of the Host parsers is softened.** `docs/security-model.md:191`: "Not all of its code is reviewed". `README.md:195-196`: "I reviewed a good part of the code, but not all of it". But `docs/verification.md:177-179` says "Not known: no line-by-line review" for the MCP aggregator, the registry proxy and the SSH agent filter, with no fuzz test. This is the code that the attacker reaches on the Host. Expected: the fact in Known limits. **Fix:** in the row "The Daemon", write that none of the three services had a line-by-line review or a fuzz test. In the verification rows, write "Not done" instead of "Not known".

2. `[important] [doc] [goal: 2]` **The placeholder may be missing in the session, and the instruction does not say so.** `docs/sandbox/secrets.md:121`: "A program reads the placeholder from the environment". Line 136 of the same page says "not known" for `la-boiste ssh`. `docs/sandbox/reference.md:161` adds "A missing placeholder has no known workaround", but the value is fixed (`LB_PH_<NAME>`), so `export API_KEY=LB_PH_API_KEY` is an obvious candidate. "This is the full list of the known limits" (`security-model.md:161`) does not hold this limit. **Fix:** next to the `curl` example, state that the variable is not known in a `la-boiste ssh` session, and give the `export` line, marked "not known" until it is tested.

3. `[important] [doc] [goal: 3]` **The shared builder is not in the threat model.** Step 4 of the untrusted guide (`how-to-work-on-an-untrusted-repository.md:15`) sends hostile install scripts to the build: "The install scripts then run in the build". The builder is "1 for the Host, shared by all the environments" (`sandbox/reference.md:15`), and its disk and cache stay. No page says if a hostile build can affect the image of another environment. **Fix:** add a row to Known limits (shared builder, persistent cache, isolation between builds not known), and in the guide add `msb remove --force lb-builder` after a hostile build.

4. `[minor] [doc] [goal: 3]` **The prototype caveat gets lost.** `README.md:155` has it for the filter, but `README.md:156` ("The sandbox has no route to the Host") does not. `docs/architecture.md:50` ("The agent cannot reach it. The agent cannot change the allow list, whatever its privileges.") and `docs/sandbox/network.md:5` ("where a root agent cannot change it") have none. **Fix:** extend the README caveat to the route, and link the other two sentences to `verification.md#network`.

5. `[minor] [doc] [goal: 4]` **False absolute.** `docs/daemon/reference.md:68`: "The vsock channel is the only path." `security-model.md:43` lists virtiofs, the network path, the SSH stream and the control path. **Fix:** "The vsock channel is the only path to the services of the Daemon. The other channels of msb are in The MicroVM boundary."

6. `[minor] [product] [goal: 2]` **`check` shows a warning under "1 error".** With an unset variable and a missing key file, the output is `✗ Secrets        1 error`, then `the variable AUDIT_GITHUB_TOKEN is not set (...)`, then the real error. Alone, the unset variable is only a warning (exit 0). I fixed the wrong thing first. Expected: errors and warnings told apart. **Fix:** put `!` before the warning, or count it: `1 error, 1 warning`.

7. `[minor] [doc] [goal: 3]` **"No record" is slightly wrong.** `docs/security-model.md:185`: "No record of the network requests exists, allowed or denied, except a placeholder sent to a wrong host". The code of the registry proxy logs each `CONNECT` host and each refusal. For an auditor, this is the only trace of that channel. **Fix:** add the registry proxy lines of the Daemon log to the exceptions.

8. `[minor] [doc] [goal: 2]` **The untrusted guide says nothing about a key or an MCP server.** Both add a channel, and the best advice is elsewhere (`secrets.md:100`: "A key that only an MCP server uses goes in the `secrets` of that server"). **Fix:** add one step with this link, and say that any process can call the MCP tools.

9. `[important] [replay-gap] [goal: 3]` **The boundary tests were not repeated with `la-boiste`.** `verification.md:114-115`. This blocks my decision. **Fix:** record gaps 3 and 4 of section 7.

10. `[important] [replay-gap] [goal: 2]` **No replay for any step of stage B.** The replay folder is empty. **Fix:** record the list of section 7, `ssh -- env` first.

## 11. Out of scope

| Limit | What I wanted | Where it is stated | Minute | In time? |
|---|---|---|---|---|
| No record of connections | Each connection that the hostile code tried | `security-model.md:185`: "No record of the network requests exists, allowed or denied, except a placeholder sent to a wrong host" | 26 | In time. Finding 7 is about its accuracy only. |
| No escape test | Evidence for the MicroVM | `security-model.md:45`: "no test tries an escape" (and README) | 5 | In time |
| Allowed hosts accept any account | A rule for one account | `security-model.md:225`: "It cannot select a path or an account." | 33 | In time |
| Sign-in token readable | Claude Code with no readable token | README: "The agent can read the sign-in token of its CLI." | 5 | In time |
| MCP URL with no authentication | Tools for the agent only | `security-model.md:138`: "The URL of the aggregator has no authentication." | 20 | In time |
| Shared builder | Isolation between the builds | Not stated as a limit | 85 | Late. Finding 3. |

**Opinion:** the scope is right for a pet project. I would still put the missing connection log in "What stays open" of the README and in the untrusted guide: people who sandbox hostile code often do it to watch the code.

## 12. What works well

- "Not known" and "Seen, no command recorded" as separate statuses. Keep them.
- The table "Channels that are not in `allowOutbound`", with its column "Exists when".
- The class A and B table of the hosts, with evidence.
- The assumptions, written as "It gives no protection when one of them is false".
- The limit of the approval IDs, "stated plainly".
- The untrusted guide: short, links only, and it includes the revocation at the end.
- `plan` separates the sandbox, the MCP server and the build. `check` runs offline and reports all the errors at once.
- The six claims that I checked in the code: five exact, one nearly.
