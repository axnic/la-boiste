# Sofia, round 1, run 202612241144

Report file: `$TMPDIR/tmp.YOpCt2aXY8/sofia.md`

## 0. Context check

1. Notes about la boiste in my context before the clean copy: **no**. (Only the folder name `lb-documentation-review` and general instructions of the user, with no fact about the project.)
2. Files read outside `<WS>`: **no**.

Deviations from the reading rules: some shell calls printed more of a page than Sofia reads (`security-model.md`, `secrets.md`, `boiste-library.md`, `sandbox/reference.md`, `verification.md`). Facts found only that way are marked "hidden" below and are not used in her answers. I opened one source file, `internal/config/boiste/mise/scm/github.cue`, to check one claim (finding 4). The times are estimates from word counts, not measures.

## 1. Verdict

"The `python-client` example is almost my contract, and the limits are written with rare honesty: I can tell Acme what is open. But the page that classifies the hosts forgets PyPI, 'protect `main`' does not give me 'only `agent/*`', and the `uv sync` that the example tells me to run probably fails for a reason written on a page I would never open."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 6 | Stage A done at about minute 27 of 35. The whole goal (stage B commands and the text for the client) goes over the budget, so I applied the cap of the brief. |
| Ease | 7 | A near-perfect example exists, but the README does not name it. The answers for the client are spread over 5 pages. |
| Clarity | 6 | Two examples in the old list syntax, one false statement about port 22, one class table with missing hosts. |
| Time | 6 | About 48 minutes for a budget of 35. `security-model.md` has 6 002 words, more than her patience, but it has a summary and a list of sections. |

**Product confidence: 5/10.** Steps that limit it:

- There are no replays at all in this round: no stage B step was seen.
- `uv sync` in this configuration: the documentation says "not run" and gives a cause of failure.
- Sign-in of Codex: "Not known".
- A real agent session with a placeholder: "Not known".
- Fine-grained GitHub token: "not known yet" (tested with a broad token).
- Separation of two clients against a hostile agent: "not known".
- No record that the `python-client` example ever started on a MicroVM.

## 3. Reading log

| # | Page | Words | Read | Mode | Min |
|---|---|---:|---:|---|---:|
| 1 | `README.md` | 1 496 | ~1 200 | careful | 5.2 |
| 2 | `docs/security-model.md` (summary, Known limits, Channels, What la boiste does not do, Hosts) | 6 002 | ~1 750 careful, ~1 900 skim | careful / skim | 11.0 |
| 3 | `examples/README.md` | 695 | 695 | skim | 1.6 |
| 4 | `examples/python-client/README.md` and `Boistefile.cue` | 517 | 517 | careful | 2.7 |
| – | **Actions**: write the file, two secret files, `check`, `plan` | | | action | 6.5 |
| 5 | `docs/sandbox/secrets.md` (summary, `secrets` field, Limits, Sign-in) | 3 134 | ~1 400 | careful | 6.6 |
| 6 | `docs/sandbox/how-to-work-on-a-project.md` (token, keep in mind) | 1 798 | ~750 | careful | 3.8 |
| 7 | `docs/sandbox/how-to-run-parallel-agents.md` (Keep two projects apart) | 613 | ~300 | careful | 1.8 |
| – | **Action**: file of the second client | | | action | 1.0 |
| 8 | `docs/sandbox/how-to-describe-the-access-of-an-environment.md` | 904 | 904 | skim | 1.9 |
| 9 | `docs/verification.md` (Ctrl-F: codex, placeholder, two environments) | 8 104 | rows | search | 1.4 |
| – | Return to `security-model.md`: class of PyPI | | | return | 1.3 |
| – | Return to `security-model.md`: port 22 of the GitHub helper | | | return | 1.3 |
| – | Return to `python-client/README.md`: exact sentence on the branch | | | return | 0.8 |
| – | Searches in `docs/`: pypi, protect main | | | search | 0.6 |

| Total | Minutes |
|---|---:|
| Reading | 34.6 |
| Searches | 2.0 |
| Returns | 3.4 |
| Actions | 7.5 |
| **Total against the budget of 35** | **about 47.5** |
| Wait time | Not measured: no replay. The README says "The first build takes some minutes". |

- First concrete result (file that passes `check`): about minute 25. End of stage A: about minute 27.
- Different pages: 9 in total, 4 before the first result (limit: 8). Returns: 3.

**Path**: README → security-model → examples index → python-client → (write, check, plan) → secrets → how-to-work-on-a-project → how-to-run-parallel-agents → how-to-describe-the-access → security-model (return: PyPI has no class) → security-model (return: port 22 contradicts the page that I just read) → python-client (return: sentence to quote) → verification.

**Hidden critical information**

- `docs/boiste-library.md:476`: `uv` with no `--python` needs four hosts at run time, or `UV_PYTHON_DOWNLOADS=never`. It is in a bullet after a table, on a page of 6 137 words. The example that says `uv sync` does not mention it or link to it.
- `docs/sandbox/reference.md` (Python tools): "`uv sync` uses the same settings (not run)".
- `docs/sandbox/reference.md` (Environment variables): "Whether a session of `la-boiste ssh` has the variables is not known". This matters because the API key is used through an environment variable. `docs/verification.md:154` says that `$GH_TOKEN` was the placeholder in the sandbox, which reassures for `secrets`.

**Found too late**: the shared agent account of two clients (after the file was written, in the parallel agents page).

**Findability**

| Fact | Pages before the answer | Returns |
|---|---:|---:|
| API key as a placeholder | 1 (README), form in 4 | 0 |
| Class A hosts | 2 | 0 |
| Class of PyPI | not found | 1 |
| Branch rule | 4 (example README only) | 1 |
| Two clients | 1 (README), detail in 7 | 0 |
| Codex sign-in | 5 | 0 |
| `uv` run-time hosts | not found by Sofia | – |

## 4. Assistant moments

None in stage A: the example was enough. One is probable in stage B, after about 3 minutes on a failed `uv sync`: minute ~45, page `examples/python-client/README.md`, reason "a DNS error, and the example says that this command works". Request:

```text
In my la boiste sandbox (Boistefile.cue in this folder), `uv sync` fails with a DNS error although pypi.org and files.pythonhosted.org are allowed. Find the cause in the documentation and fix it without opening more hosts than necessary.
```

Hard for an assistant: two pages show `sendTo: ["..."]`, which `check` refuses, and `security-model.md:165` tells it to write the GitHub hosts by hand for no reason.

## 5. Stage A: success

Files: `work/sofia/acme/Boistefile.cue`, `work/sofia/globex/Boistefile.cue` (second client), and `work/sofia/t1/` (test of the documented list form, and of the example as it is).

Differences from the example: the git identity, `"api.github.com:443": false` (nothing in her file sends the token there), and secret files in `./secrets/` with fake values, because the review lets me write only in my work folder. In real life she uses `~/.config/acme/`.

- `check`: exit 0, "8 passed, 1 skipped. acme is ready: la-boiste start". 10 rules, 2 secrets.
- `plan`: "Plan: 4 to add, 0 to change, 0 to remove, 1 to build."
  - `allow_outbound`, all on 443: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.openai.com`, `auth.openai.com`, `chatgpt.com`, `github.com`, `pypi.org`, `files.pythonhosted.org`, `api.client-example.com`.
  - `ACME_API_KEY` goes to `api.client-example.com` only, `GH_TOKEN` to `github.com` only. No value is shown.
  - Volumes `work`, `claude`, `codex`. No `strict_hostnames = false`, so strict mode is on.
- The example as it is fails only because the two secret files do not exist. The message is clear, and the example tells her to save them first.
- The list form of `secrets.md:109-119` fails: "this field is a set: write {"value": true} instead of ["value"]", exit 1.

**Second client**: copy the folder; change `name`, the name and file of the API key, the file of the GitHub token, and the API host in `sendTo` and in `allowOutbound`. The volumes need no change: they get the prefix of `name`. The second file passes `check` and `plan`.

**Guesses**

1. That closing `api.github.com:443` does not break `git` over HTTPS. The how-to supports it ("`api.github.com` is for `gh`").
2. That PyPI does not accept data from any account. No page gives its class.
3. That all six Claude and OpenAI hosts are necessary for the sign-in with an account.
4. How to make the forge accept only `agent/*`.

## 6. Stage B

`<WS>/replays/` is empty, so each step is a replay gap. The commands come from the documentation.

| # | Command | What the documentation says | Status in the documentation |
|---|---|---|---|
| 1 | `mkdir -p ~/.config/acme && chmod 700 ~/.config/acme`, then `pbpaste > ~/.config/acme/github-token && chmod 600 ...`, same for `api-key` | Clear, with the trap of TextEdit | – |
| 2 | `la-boiste start`, read, answer `y` | One question, "some minutes" for the build, a possible keychain prompt (**Always Allow**) | No run of this example recorded |
| 3 | `la-boiste ssh`, then `claude`, open the URL on the Host, paste the code | Clear | Works in the quickstart; that it stays after a new `ssh` is not known |
| 4 | `codex login --device-auth` (after turning it on in the security settings of ChatGPT) | One table cell in `secrets.md:200`, no how-to | Not known |
| 5 | `git config --global credential.https://github.com.helper '!f() { echo username=<user>; echo "password=$GH_TOKEN"; }; f'`, then `git clone https://github.com/<owner>/<project> ~/work/<project>` | Clear. To repeat after each sandbox that is created again. | Verified with a broad token; fine-grained not known |
| 6 | `cd ~/work/<project> && uv sync` | The example tells her to run it | Not run; `boiste-library.md:476` predicts a failure |
| 7 | In the agent: `curl -sS -H "Authorization: Bearer $ACME_API_KEY" https://api.client-example.com/<path>` | Clear | Verified with a simulated agent only |
| 8 | `echo $ACME_API_KEY`, expected `LB_PH_ACME_API_KEY`; then the `X-Lb-Check` reflection test of `secrets.md:162` | Good: a concrete check that she can show to her client | The reflection command is not known on a MicroVM |
| 9 | `git switch -c agent/<topic>`, commit, `git push origin agent/<topic>` | Clear. The branch rule must be on the forge. | Push of a new branch verified |
| 10 | In the folder of the second client: `la-boiste start` | Own files, networks, Daemon and volumes | Verified for files and networks; hostile agent and memory not known |
| 11 | `la-boiste stop acme`, `la-boiste stop globex` | Up to 30 seconds. Volumes stay. | Stop of one leaves the other running: verified |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | `python-client`, first start, two secrets | Questions, keychain dialogs, duration of the build |
| `codex login --device-auth` | Only the three Codex hosts open | The code, the end of the sign-in, no refused host |
| `claude`, then `exit`, `ssh`, `claude` | Two agents in one sandbox | That the sign-in stays |
| `git clone` and `git push origin agent/x` | Fine-grained token, `api.github.com` closed | Success; then a push to `main` refused by the rule of GitHub |
| `uv sync` | Only the two PyPI hosts at run time | Success or the exact error, also with `UV_PYTHON_DOWNLOADS=never` |
| `curl` with `$ACME_API_KEY`, typed by a real agent | Session of Claude Code and of Codex | The API answers; the same header to `github.com` is refused |
| `echo $ACME_API_KEY` | Interactive `la-boiste ssh` | `LB_PH_ACME_API_KEY` |
| `la-boiste start` of a second client | The first one runs | Memory, no name conflict, a try to reach the other sandbox |
| `la-boiste stop` | An agent session is open | Output and duration |

## 8. Answers for the client

1. **What can a malicious agent do?** Everything inside its virtual machine: read, change or delete the Acme code and data there, use the API key and the GitHub token at their own hosts, read the sign-in tokens of Claude Code and Codex, and leave a file or a hook that acts in a later session. It has no access to my other files, my SSH keys or my local network. This assumes that the virtualization software has no defect: no test tries an escape.
2. **Where can code or data go out?** To the ten hosts of the plan. GitHub, the Claude hosts, and the OpenAI hosts `api.openai.com` and `chatgpt.com` accept data for any account, so a hostile agent can send the code to an account of an attacker. No log of the network requests exists, so I could not see it afterwards. For PyPI the documentation gives no answer. In this configuration the other channels (registry proxy, MCP, SSH agent) do not exist; the control path of msb always does.
3. **Can the API key leak?** The sandbox holds only a placeholder, and the real key is added in the headers to `api.client-example.com` only. It can leak in one case: the API returns a request header in its answer. I can test this for one URL at a time. The agent can still do with the API all that the key permits. The key itself is on my Mac, in a file and in the keychain.
4. **Can the agent push to `main`?** Yes, unless GitHub refuses it. La boiste has no branch rule. The protection must be on the repository of Acme.
5. **Are two clients separated?** Each has its own virtual machine, volumes, network rules and secrets. Two environments at once were tested once, for files and networks. Against a hostile agent the separation is not known. If I use the same Claude or OpenAI account for both clients, a token read in one sandbox acts as that account.

**Paragraph for the client (103 words)**

> The AI agents work in an isolated virtual machine used only for Acme. They have no access to my other files, SSH keys or other clients' volumes. They reach only a short list of hosts: Claude, OpenAI, GitHub, PyPI and your API. This is not a leak-proof system: a manipulated agent could send your code to another account on GitHub or an AI service, and no network log exists. The agents use your API key without seeing it, unless your API returns it in a response. Please give the key minimal rights, and configure GitHub to accept my token only on `agent/*` branches.

**Contradictions and unclear points on these questions**

- Q2: PyPI is missing from the class table (finding 2).
- Q4: "protect `main`" is not "only `agent/*`" (finding 3). The main how-to says only "Ask the agent to work on a branch", which is not a protection.
- Q2 and Q4: `security-model.md:165` says that the GitHub helper opens port 22. The plan and two other pages say the opposite (finding 4).
- Q3 and Q5: no contradiction. The README, the security model and the secrets page agree.

## 9. Journal

| Min | What happens |
|---:|---|
| 0–5 | README. "In short" gives the good and the bad news in four bullets. She trusts the tone. "largely vibe-coded" worries her, but she prefers to know. |
| 5–16 | Security model. The column "Applies to" lets her skip half of the table. "For two clients, the separation against a hostile agent is not known": bad news, clearly said. |
| 16–20 | Examples index: "Work for a client: Python, two agents, a private repository, an API key". Relief: this is her case. She wishes the README had said so. |
| 20 | "The token limits the repository, not the branch." She learns it before she writes. |
| 20–27 | She copies, closes `api.github.com`, runs `check` and `plan`. Both pass the first time. The plan is easy to show to a client. |
| 27–34 | Secrets page. The example for "an API of your own" uses `[...]`, her file uses `{...: true}`. She doubts which one is right. |
| 34–38 | Token how-to: excellent commands. The budget ends here. |
| 38–47 | Parallel agents, access guide, verification. She looks for the class of PyPI, does not find it, and writes "not documented". |
| later | `uv sync` probably fails. She does not know why. |

## 10. Findings

1. `[severity: important] [type: doc] [goal: 2]` `examples/python-client/README.md:24`
   - Quote: "clone the repository and run `uv sync`". But `docs/boiste-library.md:476` says: "`uv` with no `--python`, and Poetry, need `github.com`, `mise-versions.jdx.dev`, `release-assets.githubusercontent.com` and `tuf-repo-cdn.sigstore.dev` at run time too. [...] it did not work in the test without them." The example opens only `github.com` of these four.
   - Expected: the command of the example works with the file of the example, or the page warns. `uv sync` itself is "not run", so the failure is predicted by the documentation, not seen.
   - Fix: set `UV_PYTHON_DOWNLOADS=never` (or use `uv sync --python <interpreter>`) in the example after a real run, and say why in one line.

2. `[severity: important] [type: doc] [goal: 3]` `docs/security-model.md:219`
   - Quote: "This table classifies each host of the helpers of `la-boiste.dev/boiste`." `pypi.org` and `files.pythonhosted.org`, opened by `lang.python.uv.#use`, are not in the table. `how-to-describe-the-access-of-an-environment.md:26` sends her there for "the class of each host".
   - Expected: a class for each host that `plan` shows, because this is the answer to "where can the data go out?".
   - Fix: add the hosts of the `lang` products (PyPI first) with their class and evidence.

3. `[severity: important] [type: doc] [goal: 3]` `examples/python-client/README.md:34`
   - Quote: "To let the agent push only `agent/*`, protect `main` on the forge: la boiste has no rule for it."
   - What happened: the limit is clear, but the remedy is not sufficient. Protecting `main` still permits a push to `develop` or `release/1`. Also, this limit is only in this example: `how-to-work-on-a-project.md:129` says "Ask the agent to work on a branch, not on the main branch", which a hostile agent ignores.
   - Expected: a remedy that gives the stated result, on the page about tokens and pushes.
   - Fix: write "add a rule on the forge that blocks the token on every branch except `agent/*`", and put the limit in the section "What to keep in mind" of the how-to.

4. `[severity: important] [type: doc] [goal: 3]` `docs/security-model.md:165`
   - Quote: "The helpers of all forges, also `scm.github.outbounds`, have a port 22 rule, and it turns strict mode off." and "For GitHub, write the HTTPS hosts by hand."
   - What happened: false. `how-to-work-on-a-project.md:97` says "`scm.github.#use` opens no SSH rule", `plan` shows no port 22, and `github.cue` keeps port 22 in `sshOutbounds`, opened only by `#ssh: true`.
   - Expected: the page that owns the limits agrees with the product.
   - Fix: say that only `#ssh: true` adds port 22 and turns strict mode off, and remove the advice to write the hosts by hand.

5. `[severity: important] [type: doc] [goal: 2]` `docs/sandbox/secrets.md:113` and `:116`
   - Quote: `allowOutbound: ["api.example.com:443"]` and `sendTo: ["api.example.com"]`.
   - What happened: this is the only example of the reference for "a key for an API of your own", my exact need. `check` refuses it with exit 1. The block just above uses the correct form. The error message gives the fix, so the cost is small, but the example does not work.
   - Fix: write `allowOutbound: "api.example.com:443": true` and `sendTo: {"api.example.com": true}`.

6. `[severity: minor] [type: doc] [goal: 3]` `docs/sandbox/how-to-describe-the-access-of-an-environment.md:61`
   - Quote: "A second file uses `boiste.claude` and `boiste.codex`" and "`sendTo: ["github.com"]`".
   - What happened: old names and old syntax. `boiste-library.md:33` says that these names "do not exist any more".
   - Fix: use `agentic.claude`, `agentic.codex` and the set form.

7. `[severity: minor] [type: doc] [goal: 2]` `README.md:215-217`
   - Quote: "and the [examples](examples/README.md)".
   - What happened: the example that fits a freelancer is two links away and the README does not name it. I read 11 minutes of security model before I found it.
   - Fix: name `python-client` ("work for a client: private repository and API key") in the README.

8. `[severity: minor] [type: doc] [goal: 2]` `examples/python-client/README.md:9`
   - Quote: "The narrowest network: the hosts of the products, and one domain of the client on port 443."
   - What happened: it is not the narrowest. `api.github.com:443` is open, is class A, and nothing in the file uses it.
   - Fix: add `"api.github.com:443": false` to the example, with the comment "only `gh` needs it", or remove the word "narrowest".

9. `[severity: minor] [type: doc] [goal: 2]` `examples/python-client/Boistefile.cue:13`
   - Quote: "One file for each client: change the name, the volumes and the hosts." The README of the example says: "change `name`, the files of the secrets and the host of the API".
   - What happened: two different lists. The volumes need no change, and the comment forgets the secrets, which is the dangerous one to forget.
   - Fix: use the list of the README in the comment.

10. `[severity: minor] [type: doc] [goal: 2]` `docs/sandbox/secrets.md:200`
    - Quote: "`codex login --device-auth` (device code; turn it on first in the security settings of ChatGPT)".
    - What happened: the only steps for Codex are in one cell of a reference table. The example with Codex does not link to it.
    - Fix: link this section from the `python-client` README, with the status "not known".

11. `[severity: minor] [type: doc] [goal: 3]` `README.md:175`
    - Quote: "run code on the Host, Do not open it with `git`, an editor or Finder."
    - What happened: a typo in a security sentence that I want to quote.
    - Fix: replace the comma with a period.

12. `[severity: important] [type: replay-gap] [goal: 2]` `examples/python-client/`
    - What happened: no replay, and I found no row in `docs/verification.md` that says that this example started on a MicroVM. Row 152 says "Not known" for a real agent session with a placeholder.
    - Fix: run the example from `start` to `stop`, with `uv sync`, Codex and a fine-grained token, and record it.

13. `[severity: important] [type: replay-gap] [goal: 3]` `docs/security-model.md:191`
    - Quote: "For two clients, the separation against a hostile agent is not known."
    - What happened: stated clearly, so it is not a doc defect, but it blocks the sentence that my contract needs.
    - Fix: from one sandbox, try to reach the other one, and record the result.

## 11. Out of scope

| Limit | What I wanted | Where it is stated | Minute | In time? |
|---|---|---|---:|---|
| No branch rule | Push only to `agent/*` | `examples/python-client/README.md:34`: "la boiste has no rule for it." | 20 | In time; the remedy is wrong (finding 3) |
| A class A host cannot be narrowed to one account | GitHub for the Acme repository only | `docs/security-model.md:224`: "It cannot select a path or an account." | 14 | In time |
| The sign-in token of the agent CLI is readable | Hide all tokens | `README.md:167`: "**The agent can read the sign-in token of its CLI.**" | 4 | In time |
| A host that returns the header reveals the key | A key that cannot leak | `README.md:169-170`: "A host that sends the header back gives the real value to the sandbox." | 4 | In time |
| No network log | Proof for the client after an incident | `docs/security-model.md:184`: "No record of the network requests exists, allowed or denied." | 10 | In time |
| Separation of two environments against a hostile agent | A guarantee between clients | `docs/security-model.md:191`: "the separation against a hostile agent is not known" | 11 | In time |
| Class of PyPI | Know if data can go out there | Not stated | 41 | Late (finding 2) |

Opinion: the scope is right for one person. The branch rule belongs to the forge.

## 12. What works well

- "In short" and "What stays open" in the README: the bad news comes before the install.
- The `python-client` example: it passes `check` as soon as the secret files exist.
- The column "Applies to" in Known limits, and "Exists when" in the table of the channels: I can drop the rows that are not about me.
- The classes A and B of the hosts: the clearest explanation of exfiltration for a person who is not a specialist.
- `plan`: hosts, `send_to` and volumes in a form that I can show to a client.
- The error message for the old list syntax gives the exact correction.
- "Not known" is written plainly, and the pages agree on two environments and on the API key.
- The token how-to: `pbpaste`, `chmod 600`, the credential helper and `echo $GH_TOKEN` as a check.
