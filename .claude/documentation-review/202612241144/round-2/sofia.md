# Sofia, freelance data engineer: report (run 202612241144, round 2)

## 0. Context check

1. Did my context contain notes about la boiste before I read the clean copy? **No.**
2. Did I read a file outside `<WS>`? **No.** I only listed the names in the report folder (`assist/`, `logs/`) and did not open them.

Method limits: `<WS>/replays/` is **empty**, so stage B has no replay at all. I opened some pages whole; the log counts what Sofia would read. All minutes are estimates.

## 1. Verdict

"The example for a client is almost exactly my case, and the limits are honest enough to quote. But two pages disagree on whether my API key placeholder even reaches the session, and the rule that protects `main` is left to me with one sentence."

## 2. Scores

**Doc score: 7/10**

| Sub-score | Value | Reason |
|---|---|---|
| Goal | 6 | Stage A passes at about minute 34, inside the budget. The full scenario, stage B included, takes about 46 minutes against 35. |
| Ease | 7 | The client example is excellent, but the README links it only near its end. The advice for two clients is under a title about parallel agents. |
| Clarity | 7 | Honest, but there are contradictions on the placeholder, on two files with the same name, and on the status of the sign-in. |
| Time | 6 | Many page changes and dense table cells. |

**Product confidence: 5/10.** Steps that limit it:

- Sign-in of Codex: not known.
- An agent session that uses a placeholder with a real API: not known.
- `secrets` variables in a session of `la-boiste ssh`: not known, according to one page.
- Clone and push with a fine-grained token: not known (verified with a broad token only).
- `uv sync` in this example: not known.
- Separation of two environments against a hostile agent: not known.
- No replay of any step.

## 3. Reading log

| # | Page | Words | Words read | Mode | Minutes |
|---|---|---|---|---|---|
| 1 | `README.md` | 1491 | 700 + 800 | careful + skim | 4.3 |
| 2 | `examples/python-client/` (README and Boistefile) | 624 | 624 | careful | 2.7 |
| 3 | `docs/security-model.md` | 6243 | 500 + 2000 | careful + skim | 5.2 |
| 4 | `docs/sandbox/how-to-describe-the-access-of-an-environment.md` | 906 | 400 + 500 | careful + skim | 2.5 |
| 5 | `docs/sandbox/secrets.md` | 3186 | 900 + 800 | careful + skim | 5.1 |
| 6 | `docs/sandbox/how-to-run-parallel-agents.md` | 613 | 300 + 200 | careful + skim | 1.6 |
| 7 | `docs/sandbox/how-to-work-on-a-project.md` | 1872 | 700 + 600 | careful + skim | 3.9 |
| 8 | Search: how to close `api.github.com` | - | hits | 2 searches | 0.6 |
| 9 | `docs/verification.md` | 8117 | hits | 3 searches + skim | 1.9 |
| 10 | `docs/sandbox/reference.md` (environment variables) | 5422 | 300 | search + careful | 1.6 |
| 11 | `docs/boiste-library.md` (`codex`) | 6151 | 150 | search | 0.5 |
| 12 | `docs/sandbox/how-to-sign-in-to-claude-code.md` | 896 | 800 | skim | 1.2 |
| 13 | `docs/sandbox/how-to-start-and-stop-a-sandbox.md` | 660 | 650 | skim | 1.0 |

| Total | Minutes |
|---|---|
| Reading and searches | 32 |
| Page changes | 5.5 |
| Returns (2) | 2 |
| Actions (write, check, plan, second file) | 6.5 |
| **Total** | **46, against a budget of 35** |
| Wait time | Not measurable (no replay). The README says only "The first build takes some minutes". |

- First concrete result (a file that passes `check`): about minute 34, after 8 pages counting each example folder as one page. This is exactly `max_pages`.
- Different pages: 12. Returns: 2.

**Path:** README > python-client > security model > describe the access > (first `check`) > secrets > parallel agents > work on a project > (own file, `check`, `plan`) > verification > sandbox reference > library > sign in to Claude Code > start and stop.

**Returns:**

1. Security model, row "Two environments at the same time": to check the sentence about two clients before quoting it.
2. Secrets, "Limits": to check the sentence about the header echo before quoting it.

**Hidden critical information, or found too late:**

- "For two clients, the separation against a hostile agent is not known." It is in the last column of a very long row, close to the end of a table of about 30 rows (`docs/security-model.md:192`). The README says only "tested for files and networks only".
- "A missing placeholder has no known workaround." It is in the middle of a reference page (`docs/sandbox/reference.md:161`), and no how-to of my path mentions it.
- The Git identity is missing in the client example. I learned the field in another page.

## 4. Assistant moments

One possible moment: minute 35, `docs/sandbox/reference.md`. The budget is used, and the pages disagree about the placeholder in a session. Sofia could type the request of her persona file:

```text
I am a freelance data engineer. For a client, I want to run Claude Code and Codex in the box of the "la boiste" repository (current folder), with Python, uv and PyPI, a private GitHub repository of the client, and an API key for `api.client-example.com` that the agent can use but must not read or send anywhere else. The agent must push only to branches `agent/*`, never to `main`. Write the narrowest configuration possible, and explain in three sentences what the agent can and cannot reach.
```

Risks for an assistant: it can copy the comment "It never reads the key" as a guarantee, keep `api.github.com` open, and forget the Git identity.

## 5. Stage A: success

Files: `work/sofia/acme/Boistefile.cue` and `work/sofia/client-b/Boistefile.cue`, with dummy secret files.

**First try, the example with no change.** `check` fails with exit code 1, `plan` works:

```text
  ✗ Secrets        2 errors
  ✗           "ACME_API_KEY" = { from = file "~/.config/acme/api-key"   # the file does not exist
  ✗           "GH_TOKEN" = { from = file "~/.config/acme/github-token"   # the file does not exist
```

The message is clear, and the documentation announces it ("`check` fails if the file of the token does not exist").

**My changes to the example:**

- `#mise: git: {name, email}`, from the project guide.
- `"api.github.com:443": false`, because git over HTTPS uses `github.com` only.
- Secret files next to the Boistefile (`./`), because this review can write only in the work folder. Sofia would keep `~/.config/acme/`.

**Result.** `check`: `8 passed, 1 skipped. acme is ready`, exit 0. `plan`: 4 to add, 1 to build.

- `allow_outbound`, 10 rules, all on port 443: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.openai.com`, `auth.openai.com`, `chatgpt.com`, `github.com`, `pypi.org`, `files.pythonhosted.org`, `api.client-example.com`.
- `secrets`: `ACME_API_KEY` to `api.client-example.com`, `GH_TOKEN` to `github.com`. Names and sources only.
- Volumes: `work`, `claude`, `codex`. Strict mode is on (the plan shows no `strict_hostnames = false`).

**Second client:** a new folder, another `name`, other secret files, another API host in **both** `sendTo` and `allowOutbound`, and another key name. It passes `check` and `plan` too.

**Guesses:**

1. That Codex works with a ChatGPT sign-in and these three hosts (the page says "Not known").
2. That nothing needs `api.github.com` when the agent does not use `gh`. The project guide supports this for `git`.
3. How to write the branch rule on GitHub.

## 6. Stage B

No replay exists for any step. The commands come from the documentation.

| # | Command | What the documentation says | Replay |
|---|---|---|---|
| 1 | `la-boiste start`, read, `y` | Asks to approve the image and the plan. With a secret, macOS can ask for the keychain password: **Always Allow**. "Some minutes" for the first build. | Gap |
| 2 | `la-boiste ssh`, then `claude`; open the URL on the Host, paste the code | Clear steps. That the sign-in stays in a new session is not known. | Gap |
| 3 | In the sandbox: `codex login --device-auth` | Turn on device code in the ChatGPT security settings first. Not known. | Gap |
| 4 | `echo $GH_TOKEN` and `echo $ACME_API_KEY` | Expected: `LB_PH_GH_TOKEN` and `LB_PH_ACME_API_KEY`. Another page says "Not known" for this session (finding 1). | Gap |
| 5 | `git config --global credential.https://github.com.helper '!f() { echo username=<user>; echo "password=$GH_TOKEN"; }; f'` | Again after each `start` that recreates the sandbox. | Gap |
| 6 | `git clone https://github.com/<owner>/<project> ~/work/<project>`, then `uv sync` | Clone verified with a broad token. `uv sync` not known. | Gap |
| 7 | `curl -sS -H "Authorization: Bearer $ACME_API_KEY" https://api.client-example.com/<path>`, then from an agent session | The form is given. A real agent session is not known. | Gap |
| 8 | `curl -sS -i -H "X-Lb-Check: $ACME_API_KEY" https://api.client-example.com/<path> \| grep -i x-lb-check` | A line in the output means that the host echoes the key. One URL only. Not known on a MicroVM. | Gap |
| 9 | On GitHub: a rule that allows only `agent/*` | One sentence, no steps (finding 2). | Not a CLI step |
| 10 | `git switch -c agent/<task>`, commit, `git push origin agent/<task>` | Push of a new branch verified with a broad token. | Gap |
| 11 | On the Host: `cd ../client-b && la-boiste check && la-boiste plan && la-boiste start` | Two environments at once are verified, not against a hostile agent. | Gap |
| 12 | `la-boiste stop acme`, `la-boiste stop client-b` | Up to 30 seconds. Keeps the sandbox and the volumes. | Gap |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | This example, two secrets | Questions, keychain dialog, duration of the first build |
| `echo $ACME_API_KEY`, `env` | A session of `la-boiste ssh` | The placeholder, not an empty value |
| `codex login --device-auth` | In the sandbox | Success with the three hosts, then one prompt |
| `claude` | First session, then a new `la-boiste ssh` | The sign-in stays |
| `git clone`, `git push origin agent/x` | Fine-grained token, `api.github.com` closed | Success |
| `git push origin main` | A forge rule is set | The refusal message |
| API call with the placeholder | From Claude Code and from Codex | HTTP 200, and a reset for another host |
| Header echo check | A host that echoes, and one that does not | Both outputs |
| `uv sync` | `UV_PYTHON_DOWNLOADS=never` | Success with PyPI only |
| Second `start`, then `stop` | Two clients at once | Both run, memory use, and one stop leaves the other running |

## 8. Answers to the questions

**1. What can a malicious agent do in this sandbox?**
It can read, change or delete everything in the sandbox: the clone of Acme and the sign-in tokens of Claude Code and Codex. It can call the Acme API and GitHub with the rights of the two tokens, and send data to the allowed hosts. It can leave files that act in the next session, or that run code on my Mac if I open the volume folder with a tool. It does not see my other files, my SSH keys or my local network. This assumes that msb and the hypervisor have no defect: no test tries an escape.

**2. Where can the code or the data go out?**
To the 10 allowed hosts. GitHub, the Claude hosts, and `api.openai.com` and `chatgpt.com` accept data for any account, also an attacker's. `auth.openai.com` and the two PyPI hosts are classified as unable to keep a third party's data (PyPI: "not tested"). For the Acme API, I must ask Acme. In this file there is no registry proxy, MCP server or signing key, so those channels do not exist. The control path of msb always exists, and the build uses its own list. There is no log of the requests, so I could not prove afterwards that nothing left.

**3. Can the API key leak?**
The sandbox holds a placeholder, and msb adds the key only in the headers of requests to `api.client-example.com`. The agent can use the key there as it likes. If that host sends a request header back, the agent reads the real key, and could then send it to an allowed host. So: protected, with one exception that I must check with Acme.

**4. Can the agent push to `main`?**
Yes, as far as la boiste is concerned. The token limits the repository, not the branch. Only a rule on GitHub can refuse it, and Acme or I must create and test it.

**5. Are the environments of two clients separated?**
Yes for normal use: separate machines, volumes, networks, secrets and Daemons, tested once with two at the same time. Against a hostile agent that tries to reach the other environment: not known. If I use one Claude or OpenAI account for both, a stolen token acts as that account.

**Paragraph for the client (114 words):**

> The AI agents work in a virtual machine used only for Acme, separate from my files and my other clients. They can reach only ten hosts, including GitHub, Anthropic, OpenAI, PyPI and your API. A manipulated agent could still send your code to an account on GitHub, Anthropic or OpenAI, and no log would show it. It can use your API key but sees only a placeholder, unless your API returns request headers: please confirm that it does not. The tool cannot block pushes to `main`, so we need a GitHub rule that allows only `agent/*`. The tool is young, tested on one Mac, and its isolation has not been tested against an active attack. Please give me tokens with minimal rights.

**Contradictions and unclear points on these questions:** findings 1, 2, 3, 4, 7 and 8.

## 9. Journal

| Minute | What happens |
|---|---|
| 0 to 4 | README. "What stays open" is direct and reassures me. Codex sign-in "Not known": noted. |
| 5 to 8 | "work for a client" at the end of the README: this is my case. |
| 8 to 14 | Known limits. Long, but it answers the `main` question at once. |
| 14 to 17 | The page about describing the access has a result table close to my file. Very useful. |
| 17 to 18 | First `check`: two missing files. Clear. |
| 18 to 24 | Secrets. I find the header echo, and I doubt the comment "It never reads the key". |
| 24 to 26 | Two clients: found under "parallel agents". |
| 26 to 34 | Project guide, Git identity, `api.github.com` closed. `check` and `plan` pass. |
| 35 | Budget used. |
| 35 to 46 | Stage B. "A missing placeholder has no known workaround": I doubt that my API key works at all. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` The pages contradict each other on the placeholder in a session.
   - `docs/sandbox/reference.md:157`: "Not known: `su agent -c` stood in for it", and `:161`: "A missing placeholder has no known workaround."
   - `docs/sandbox/how-to-work-on-a-project.md:119`: "in the sandbox, `echo $GH_TOKEN` prints `LB_PH_GH_TOKEN`, not the token." `docs/verification.md:154` marks as verified: "`$GH_TOKEN` in the sandbox was the placeholder `LB_PH_GH_TOKEN`, not the real value."
   - What happened: I cannot tell if my key works in `la-boiste ssh`, the step on which my scenario depends.
   - Expected: one status. If the verified run used `la-boiste ssh`, the reference is out of date.
   - Fix: say in `verification.md` which kind of session the run used, and align `reference.md` and `secrets.md:136` with it.

2. `[severity: important]` `[type: doc]` `[goal: 2]` The remedy for `main` has no steps.
   - `examples/python-client/README.md:46` and `docs/security-model.md:181`: "Add a rule on the forge that refuses the token on each branch except `agent/*`."
   - What happened: the limit is clear and in time, but my contract depends on this rule, and no page says how to make or test it. The wording can also mislead. From my general knowledge of GitHub, not checked here: a branch rule applies to branches and people, not to one token, and a person who can bypass the rule bypasses it with their token too.
   - Expected: short steps and a test, for example a push to `main` that must fail.
   - Fix: add a short section "Protect the main branch" to `how-to-work-on-a-project.md`, with the bypass caveat and a test, and link it from both places.

3. `[severity: minor]` `[type: doc]` `[goal: 3]` The example file promises more than the documentation.
   - `examples/python-client/Boistefile.cue:44`: "It never reads the key." and `:2`: "with an API key that the agent uses and cannot read."
   - What happened: this is the sentence that I would quote, and the README of the same example says that a host that echoes a header gives the value back.
   - Expected: the exception next to the promise.
   - Fix: write "It does not see the key, unless the host sends the header back."

4. `[severity: minor]` `[type: doc]` `[goal: 3]` Two files with the same name: a defined behavior is listed as not known.
   - `docs/sandbox/how-to-run-parallel-agents.md:48`: "Two files with the same `name` are one environment: `start` refuses the second file." Line 52 of the same page: "Not known: the memory pressure of two machines of 4G, the same Boistefile name in two folders". Same text in `docs/security-model.md:192`.
   - Expected: one answer. This is the error that I would make when I copy the folder for a second client.
   - Fix: write "refused by `start` (not tested on a MicroVM)" in the three places, `verification.md` included.

5. `[severity: minor]` `[type: doc]` `[goal: 2]` The client example has no Git identity.
   - `examples/python-client/Boistefile.cue`: no `#mise: git`. The project guide has it ("The name and email of the commits").
   - What happened: the plan of the example writes no `/etc/gitconfig`, so I expect the first commit of the agent to stop on a missing identity (not run).
   - Fix: add `#mise: git: {name: "Your Name", email: "you@example.com"}` to the example.

6. `[severity: minor]` `[type: doc]` `[goal: 3]` The example is not the narrowest.
   - `examples/python-client/README.md:9`: "The narrowest network: the hosts of the products, and one domain of the client on port 443."
   - What happened: `plan` shows `api.github.com:443`, a host where any account can keep data. The project guide says that it is for `gh`, and the token of the example is not sent there. With `"api.github.com:443": false`, `check` passes.
   - Fix: close it in the example, with a comment for users of `gh`.

7. `[severity: minor]` `[type: doc]` `[goal: 3]` The same sign-in has two statuses.
   - `docs/sandbox/how-to-sign-in-to-claude-code.md:3`: "Verified on 2026-12-23: the sign-in with the pasted code and a session with a prompt". `docs/security-model.md:170`: "was seen, with no command recorded".
   - Fix: use the "seen" wording in the how-to.

8. `[severity: minor]` `[type: doc]` `[goal: 3]` The key sentence for two clients is buried.
   - `docs/security-model.md:192`: "For two clients, the separation against a hostile agent is not known."
   - What happened: it is in the last cell of a very long row. `README.md:178` says only "tested for files and networks only".
   - Fix: put this sentence in the README bullet, and in the "Limits" of the python-client example.

9. `[severity: minor]` `[type: doc]` `[goal: 2]` The advice for two clients is under a title about something else.
   - `docs/sandbox/how-to-run-parallel-agents.md` starts with "how to run several agents at the same time in one sandbox". What I need is its last section, "Keep two projects apart".
   - Fix: make it a short page of its own, or link the example directly to `#keep-two-projects-apart`.

10. `[severity: minor]` `[type: doc]` `[goal: 2]` Memory of two environments is unclear.
    - `docs/sandbox/how-to-run-parallel-agents.md:52`: "two machines of 4G". The README says "2G for the sandbox", and my plan shows `memory = "2G"`.
    - Fix: give the default (2G each, plus the builder during a build), and say where 4G comes from.

11. `[severity: minor]` `[type: doc]` `[goal: 2]` Maintainer jargon in a user page.
    - `examples/python-client/README.md:24`: "Not known until the replay `ssh-uv-sync`."
    - What happened: a reader does not know what a replay is, or where to find this one.
    - Fix: write "Not tested yet", with a link to the verification status.

12. `[severity: important]` `[type: replay-gap]` `[goal: 2]` No replay covers this scenario: `<WS>/replays/` is empty. The three most useful runs are the API call with the placeholder from an agent session in `la-boiste ssh`, the sign-in of Codex, and a clone and push with a fine-grained token.

## 11. Out of scope

| What I wanted | Where the limit is stated | Minute | In time? |
|---|---|---|---|
| Push only to `agent/*` | `docs/security-model.md:181`: "La boiste cannot limit a push to some branches." | 7 (example README) | In time. Finding 2 is about the remedy only. |
| Stop data from going to another account on an allowed host | `README.md`: "GitHub, npm and the Claude hosts accept data for any account." | 3 | In time |
| Hide the sign-in token from the agent | `README.md`: "The agent can read the sign-in token of its CLI." | 3 | In time |
| Limit what the agent does with the key | `docs/sandbox/secrets.md`: "It does not limit the requests." The README says it too: "A secret is usable while the sandbox runs". | 3 | In time |
| Proof of what left the sandbox | `docs/security-model.md`: "No record of the network requests exists, allowed or denied." | 12 | In time |
| Tested separation against a hostile agent | `docs/security-model.md:192`: "For two clients, the separation against a hostile agent is not known." | 12 | In time, but hard to see: finding 8 |

Opinion: the scope is reasonable for one person. Leaving the branch rule to the forge is the right place for it.

## 12. What works well

- "What stays open" in the README: direct, early, easy to quote.
- `examples/python-client`: nearly my exact case, and valid after I supplied the two secret files.
- `how-to-describe-the-access-of-an-environment.md` and its example result tables: the base of my client paragraph.
- The A and B classes of hosts, and the table of channels outside `allowOutbound`.
- The table of known limits with "What it means for you", and "not known" said plainly.
- `check` names the exact missing file. `plan` shows each host and each secret with its destination, and never the value.
