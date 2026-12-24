The report is saved at `$TMPDIR/tmp.gi4XtY0UFS/sofia.md`. Full text:

# Sofia, round 3, run 202612241144

## 0. Context check

1. Notes about la boiste in the context before reading the clean copy: **No**. (The context held generic user instructions and tool notes, with nothing about la boiste.)
2. File read outside `<WS>`: **No**. I listed the folder of this report, and opened nothing in it.

Limits of the simulation: I opened more text than Sofia does (whole pages, and searches across `docs/`). The reading log counts only what she would read. Facts that I found beyond her path are marked in "Hidden critical information".

## 1. Verdict

"I had a valid, narrow file for Acme in about 18 minutes, and the docs are unusually honest about what stays open. But I went over my time collecting the sentences for my client, and I still do not know if my API key even shows up in the shell where the agent runs."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---:|---|
| Goal | 6 | Both files pass at minute 20. The answers for the client end at minute 42, over the budget of 35 (rule of the brief: 6 or less). |
| Ease | 7 | An example matches my case exactly. The security answers are spread over five pages. |
| Clarity | 7 | Honest and precise, but there is a gap on the branch rule and on the secret variable, and some absolute sentences in the example. |
| Time | 6 | 42 minutes against 35. |

**Product confidence: 5/10.** Steps that limit it:

- The placeholder variables in a `la-boiste ssh` session: not known.
- An agent that uses the API key through a placeholder: not known.
- The sign-in of Codex: not known.
- A fine-grained GitHub token, and a ruleset against the token of the sandbox: not known.
- Isolation of two environments against a hostile agent: not known.
- `uv sync` in the sandbox: not known.
- No replay exists for any step (`<WS>/replays/` is empty).

## 3. Reading log

Speeds: 230 words per minute (careful), 650 (skim). "Change" is 0.5 minutes for each new page.

| # | Page | Words | Words read | Mode | Reading | Change |
|---:|---|---:|---:|---|---:|---:|
| 1 | `README.md` | 1500 | 1500 | careful 700, skim 800 | 4.2 | 0 |
| 2 | `examples/python-client/README.md` | 501 | 501 | careful | 2.2 | 0.5 |
| 3 | `examples/python-client/Boistefile.cue` | 202 | 202 | careful | 0.9 | 0.5 |
| 4 | `docs/sandbox/how-to-work-on-a-project.md` | 2064 | 946 | careful (summary, token, main branch) | 4.1 | 0.5 |
| 5 | `docs/security-model.md` | 6269 | about 3100 | careful 520, skim the tables | 6.7 | 0.5 |
| 6 | `docs/sandbox/how-to-describe-the-access-of-an-environment.md` | 906 | 906 | skim, then the example table | 2.3 | 0.5 |
| 7 | `docs/sandbox/secrets.md` | 3217 | 1064 | careful (summary, limits), skim (sign-in) | 3.4 | 0.5 |
| 8 | `docs/sandbox/how-to-run-parallel-agents.md` | 677 | 335 | careful (last section) | 1.5 | 0.5 |
| 9 | `docs/sandbox/reference.md` | 5465 | 665 | skim (environment variables) | 1.0 | 0.5 |
| 10 | `docs/sandbox/how-to-sign-in-to-claude-code.md` | 892 | 122 | careful ("Sign in") | 0.5 | 0.5 |

| Total | Minutes |
|---|---:|
| Reading | 26.8 |
| Changes of page | 4.5 |
| Returns (2) | 3.1 |
| Searches (2) | 0.6 |
| Actions (write 3, check and plan 2, second client 2) | 7.0 |
| **Total** | **42.0 of 35** |
| Wait time | Not known: no replay. The README says that the first build "takes some minutes". |

- First concrete result: about minute 18, after 4 different files (limit: 8).
- Different pages: 10. Returns: 2.
- The budget ended on page 8, while I looked for the separation of two clients.

**Path**: 1 → 2 → 3 → 4 → (files written) → 5 → 6 → 7 → 8 → return to 4 → 9 → 10 → return to 5.

- Return to 4: to find the credential helper and the `echo $GH_TOKEN` check again. The example only links to them.
- Return to 5: to check the row "Two environments at the same time" before I quote it.

**Hidden critical information**

- `docs/sandbox/reference.md:161`: "A missing placeholder has no known workaround." It is in a page of 5465 words, below a table. The example that depends on the placeholder does not say it.
- `docs/boiste-library.md:478`: "An `env` variable does not reach a login shell as `agent`: this did not work in the test". The example relies on the `env` variable `UV_PYTHON_DOWNLOADS`. Sofia does not open this page.

**Found too late**: the doubt about the variable in a `la-boiste ssh` session, met on page 4 and understood only on page 9 (minute 38).

## 4. Assistant moments

One moment. Minute 38, `docs/sandbox/reference.md`, environment variables. Reason: the budget is over, and the page says that a missing placeholder has no known workaround. Sofia types the request of her persona file:

```text
I am a freelance data engineer. For a client, I want to run Claude Code and Codex in the box of the "la boiste" repository (current folder), with Python, uv and PyPI, a private GitHub repository of the client, and an API key for `api.client-example.com` that the agent can use but must not read or send anywhere else. The agent must push only to branches `agent/*`, never to `main`. Write the narrowest configuration possible, and explain in three sentences what the agent can and cannot reach.
```

Risks for an assistant:

- It can copy the comment "It never reads the key" as a guarantee.
- It can say that the ruleset for `main` satisfies "only `agent/*`".
- It can leave `api.github.com` open, because the example does.

## 5. Stage A: success

Files: `work/sofia/acme/Boistefile.cue` and `work/sofia/client-b/Boistefile.cue`, each with two dummy secret files.

**First try**, the example copied with no change. `check` exits with code 1:

```text
  ✗ Secrets        2 errors
  ✗           "ACME_API_KEY" = { from = file "~/.config/acme/api-key"   # the file does not exist
  ✗           "GH_TOKEN" = { from = file "~/.config/acme/github-token"   # the file does not exist
```

The documentation prepared me: the example says to save the files first, and the how-to says that `check` fails without the file. The message is clear.

**Final files.** Changes from the example: secret sources in `./secrets/` (the review can write only in the work folder), a git identity, and `"api.github.com:443": false`.

- `check`, both files: `Result: 8 passed, 1 skipped.`, with 10 network rules and "none opens the local network".
- `plan --all`, `allow_outbound` of Acme: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.openai.com`, `auth.openai.com`, `chatgpt.com`, `github.com`, `pypi.org`, `files.pythonhosted.org`, `api.client-example.com`. All on port 443.
- `plan --all`, secrets: `ACME_API_KEY` to `api.client-example.com` only, `GH_TOKEN` to `github.com` only. No value is shown.
- `plan --all`, volumes: `work`, `claude`, `codex`.

**For a second client**: a new folder, another `name`, other secret files, another API host. I also renamed the key variable. The volumes keep their short names, because la boiste puts the environment name in front of them.

**Guesses**

1. The example has no git identity. I took `#mise: git:` from the how-to.
2. Closing `api.github.com`: the how-to says that `git` sends the token to `github.com` only, and that `false` closes a host. No page says "close it if you do not use `gh`".
3. That Codex works with only the three OpenAI hosts of the library.
4. That `UV_PYTHON_DOWNLOADS` reaches the shell of the agent.

## 6. Stage B

`<WS>/replays/` is empty, so each step is a gap. The table gives the commands from the documentation, and the status that it states.

| # | Command | What the documentation says | Status in the documentation |
|---:|---|---|---|
| 1 | `la-boiste start`, read, answer `y` | Asks for approval, builds for "some minutes". macOS can ask for the keychain password: click **Always Allow**. | When macOS asks: not known |
| 2 | `la-boiste ssh`, then `claude` | Open the URL on the Host, paste the code back | Seen, no command recorded |
| 3 | `codex login --device-auth` | Turn on the device code first in the security settings of ChatGPT | Not known |
| 4 | `echo $GH_TOKEN` | Must print `LB_PH_GH_TOKEN` | Not known for a `la-boiste ssh` session |
| 5 | `git config --global credential.https://github.com.helper '!f() { echo username=me; echo "password=$GH_TOKEN"; }; f'` | Run it again when the sandbox is created again | Verified in one run, kind of session not known |
| 6 | `git clone https://github.com/<owner>/<project> ~/work/<project>` | Works with a private repository | Verified with a broad token, not with a fine-grained token |
| 7 | `uv sync` | `uv pip install` works | `uv sync`: not known |
| 8 | `curl -sS -H "Authorization: Bearer $ACME_API_KEY" https://api.client-example.com/<path>` | msb replaces the placeholder in the header | Verified with a simulated agent. A real agent session: not known |
| 9 | `echo $ACME_API_KEY`, which must print `LB_PH_ACME_API_KEY` | Same check as step 4 | Not known for a `la-boiste ssh` session |
| 10 | `curl -sS -i -H "X-Lb-Check: $ACME_API_KEY" https://api.client-example.com/<path> \| grep -i x-lb-check` | A line in the output means that the API sends the header back, so the key can leak. It checks one URL only. | Not known on a MicroVM |
| 11 | On GitHub, a ruleset for `main`. Then `git push origin HEAD:main`, which must fail | Test it with a harmless commit | Not known with the token of the sandbox |
| 12 | `git push origin agent/<task>` | Pushes the branch | Verified with a broad token |
| 13 | In the folder of the second client: `la-boiste start` | Two environments can run at once | Verified for files and networks. Hostile agent: not known |
| 14 | `la-boiste stop acme`, `la-boiste stop client-b` | Up to 30 seconds. The files stay. | Stop of one leaves the other running: verified |

The documentation told me the status of nearly every step before I needed it. Steps 4 and 9 are the exception: the example does not warn about them.

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | First start of the Acme file, with two secrets | The approval questions, the keychain dialog, the duration |
| `la-boiste ssh`, then `echo $GH_TOKEN $ACME_API_KEY $UV_PYTHON_DOWNLOADS` | Interactive session, managed image | The two placeholders and `never` |
| `codex login --device-auth` | Codex with the three OpenAI hosts | The sign-in, then one prompt |
| `claude`, `exit`, `la-boiste ssh`, `claude` | Second session | That the sign-in stays |
| `git clone`, `git push origin agent/x` | Fine-grained token, one private repository | Success |
| `git push origin HEAD:main` | Ruleset active, token of the repository owner | A refusal |
| An agent that calls the API with `$ACME_API_KEY` | Real Claude Code session | The call works, and the agent sees only the placeholder |
| The `X-Lb-Check` command | A host that echoes, and a host that does not | Both outputs |
| `uv sync` | Example file | Success with only the PyPI hosts |
| `la-boiste start` for the second client, then `la-boiste stop` | Acme is running | Both run, and one stop leaves the other running |

## 8. Answers to the questions

**1. What can a malicious agent do in this sandbox?** It can read, change and delete everything in this environment: the clone, and the sign-in tokens of Claude Code and Codex. It can use the GitHub token and the API key, with all their rights, while the environment runs. It can send data to the allowed hosts. It can leave a hook or a file that acts in a later session. It does not see my files, my SSH keys or my local network. This assumes that msb and the hypervisor have no defect: no test tried an escape.

**2. Where can the code or the data go out?** To the ten hosts of the plan. Six accept data for any account, also the account of an attacker: `github.com`, `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.openai.com`, `chatgpt.com`. Three are classed as vendor-only: `auth.openai.com`, and the two PyPI hosts (this class is not tested for PyPI). For the API of the client, the client must say if a third party can keep data there. With this file, there is no registry proxy, no MCP server and no SSH agent filter. The control path of msb always exists. No log of the network requests exists, so I could not prove afterwards that nothing left.

**3. Can the API key leak?** By design, the agent sees only a placeholder, and msb adds the key only in HTTP headers to `api.client-example.com`. The known exception: if the API sends a request header back in its answer, the agent reads the real key. In all cases the agent can use the key at that API. So the key needs the fewest rights.

**4. Can the agent push to `main`?** Yes, as far as la boiste is concerned: "La boiste cannot limit a push to some branches." A GitHub ruleset must block it, and the documentation does not know if the ruleset stops a token whose owner can bypass the rule. The documented ruleset protects `main` only. It does not enforce "only `agent/*`", which is my contract.

**5. Are the environments of two clients separated?** Each has its own MicroVM, volumes, network list and Daemon. A test with two running environments found the files and the networks isolated. The separation against a hostile agent is not known. If I use the same Claude or OpenAI account for two clients, a stolen sign-in token acts as that account in both. The same applies to a GitHub token that covers more than one client.

**Paragraph for the client** (112 words)

> The AI agents run in a separate virtual machine used only for Acme. They cannot see my other files, my SSH keys or my other clients' projects. They can reach only a short list of services: Anthropic, OpenAI, GitHub, the Python package index and your API. A manipulated agent could still send your code or data to some of these services, so this reduces the risk but does not remove it. The agent can use your API key but normally cannot read it, unless your API returns request headers. Please give the key minimal rights, and protect your branches on GitHub. The tool is a young open-source project without a security audit.

**Contradictions and unclear points on these questions**

- The example says that the agent "cannot read" the key. Its own README says that a host which echoes a header gives the value back (finding 4).
- "Protect the main branch" does not cover "only `agent/*`" (finding 2).
- The separation of clients: `examples/python-client/README.md:11` says "the data of two clients is never in the same volume". This is true, but the reader needs the row of Known limits to learn that a hostile agent was not tested.

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | README. "What stays open" is at the top. I trust a project that says this first. |
| 4 | The last section links to an example, "work for a client". This is exactly me. |
| 8 | I have read the example. It fits: two agents, uv, a key, a token. |
| 13 | How-to for the token. I learn that the branch rule is GitHub's job. In time, but my `agent/*` rule is not covered. |
| 18 | `check` passes, after one clear error about missing secret files. |
| 20 | The second client passes too. Very easy. |
| 27 | Security model. The limits are honest, but the table has 30 rows, and most do not concern my file. |
| 30 | "How to describe the access" is the page that I wanted. Its second example is almost my file. |
| 34 | Secrets. I understand the header problem, and there is a command to test it. |
| 36 | Two clients: separated in a test, not known against a hostile agent. My budget is over. |
| 38 | "A missing placeholder has no known workaround." I worry: my whole setup depends on it. |
| 42 | I have my five answers and my paragraph. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` `examples/python-client/README.md:24`, `docs/sandbox/reference.md:161`
   - What happened: the example says "In the sandbox, tell `git` to send the token", with no warning that the variables may be missing in a `la-boiste ssh` session. The how-to says "Not known: that a session of `la-boiste ssh` has this variable." Only the reference says "A missing placeholder has no known workaround."
   - Expected: the example tells me to check `echo $GH_TOKEN` and `echo $ACME_API_KEY` first, and what to do if they are empty. The placeholder is a fixed text, `LB_PH_<NAME>`, so an `export` by hand looks possible, but no page says if it works.
   - Fix: add this check and its "not known" status to the "Run" section of the example, and test or rule out `export GH_TOKEN=LB_PH_GH_TOKEN` as a workaround.

2. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-work-on-a-project.md:131`
   - What happened: "add a ruleset for the branch `main` that requires a pull request. The agent then pushes to a branch such as `agent/<task>`." This protects `main`, but the token can still push to every other branch.
   - Expected: a way to allow only `agent/*`, or a sentence that says that this rule does not do it.
   - Fix: say that the ruleset protects `main` only, and describe a second ruleset for all branches except `agent/**`, marked "not known" until it is tested.

3. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/security-model.md:161`
   - What happened: "This is the full list of the known limits." The table has 30 rows and 1548 words, in one order for all files. To answer five client questions, I used five pages, and this put me over my budget. The guide that puts the answer together, `how-to-describe-the-access-of-an-environment.md`, is not linked from the python-client example.
   - Expected: the finished access summary for the example that is made for client work.
   - Fix: add to `examples/python-client/README.md` a short table "What the agent can reach with this file" (hosts and class, keys, readable tokens, not known), and link the guide.

4. `[severity: minor]` `[type: doc]` `[goal: 3]` `examples/python-client/Boistefile.cue:2` and `:44`
   - What happened: "with an API key that the agent uses and cannot read" and "It never reads the key." The README of the same example says: "A host in `sendTo` that echoes a header gives the value back to the agent".
   - Expected: the same limit in the file, because this is the file that I copy and quote.
   - Fix: write "It does not see the key, unless the API sends the header back."

5. `[severity: minor]` `[type: doc]` `[goal: 2]` `examples/python-client/README.md:9`
   - What happened: "The narrowest network: the hosts of the products, and one domain of the client on port 443." The file leaves `api.github.com:443` open, a class A host, although the how-to says "`api.github.com` is for `gh`, the GitHub CLI". With `"api.github.com:443": false`, `check` passes with 10 rules in place of 11.
   - Expected: the narrowest list, or a comment on how to close this host.
   - Fix: set `"api.github.com:443": false` in the example, with a comment for users of `gh`.

6. `[severity: minor]` `[type: doc]` `[goal: 2]` `examples/python-client/Boistefile.cue:33`
   - What happened: the `sandbox` block has no `#mise: git: {name, email}`, although the example is for work in a repository. The how-to and the tutorial have it.
   - Expected: an example that is ready for a commit. I expect that the first commit asks for an identity (not tested).
   - Fix: add the `#mise: git:` line to the example.

7. `[severity: minor]` `[type: doc]` `[goal: 2]` `examples/python-client/Boistefile.cue:13`
   - What happened: "One file for each client: change the name, the volumes and the hosts." The README says: "change `name`, the files of the secrets and the host of the API". The volumes need no change, and the comment forgets the secrets. A reader who follows only the comment gives the token of Acme to the second client.
   - Expected: the same list in both places.
   - Fix: replace the comment with the list of the README.

8. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/sandbox/how-to-run-parallel-agents.md:57`
   - What happened: "Not known: the memory pressure of two machines of 4G". The default sandbox has 2G, and 4G is the default of the builder. The same words are in `docs/security-model.md:192`.
   - Expected: a number that matches the default, or the reason for 4G.
   - Fix: say "two sandboxes (2G each by default)", or explain the 4G.

9. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/verification.md:187` and `:191`
   - What happened: the row "Two environments at once, with the same volume names" is there twice, with the same text.
   - Expected: one row.
   - Fix: delete one, and keep both links in the other.

10. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `docs/verification.md:152` and `:154`
    - What happened: "Secret placeholders in a real agent session, with a real GitHub token." is "Not known", and the run "does not show that a `la-boiste ssh` session has the variable".
    - Expected: one recorded run of the python-client example.
    - Fix: record the replay `ssh-env-variables`, then an agent that calls an API with the placeholder.

11. `[severity: important]` `[type: replay-gap]` `[goal: 2]` `docs/verification.md:155`
    - What happened: the sign-in of Codex is "Not known". It is half of my setup.
    - Expected: one recorded sign-in and one prompt.
    - Fix: record `codex login --device-auth` in the python-client example.

12. `[severity: minor]` `[type: replay-gap]` `[goal: 3]` `docs/sandbox/how-to-work-on-a-project.md:132`
    - What happened: "Not known: that the rule refuses a push with the token of the sandbox when the owner of the token can bypass the rule."
    - Expected: the result of one push to `main` with a fine-grained token.
    - Fix: record this push, with and without the owner on the bypass list.

No `product` finding: `check` and `plan` did what the documentation says.

## 11. Out of scope

| What I wanted | Where the limit is stated | Minute | In time? | Finding |
|---|---|---:|---|---|
| Limit the push to `agent/*` | `examples/python-client/README.md:49`: "La boiste cannot limit a push to some branches" | 6 | In time | 2 (only for the advice about the forge) |
| Stop the agent from sending code to another GitHub account | `README.md:32`: "An allowed host, for example GitHub or the Claude API, accepts data for any account." | 1 | In time | None |
| Hide the sign-in tokens of the agents | `README.md:167`: "The agent can read the sign-in token of its CLI." | 3 | In time | None |
| A key that can never leak | `examples/python-client/README.md:50`: "A host in `sendTo` that echoes a header gives the value back to the agent" | 6 | In time | 4 (the file contradicts it) |
| A log of the network requests, as evidence for the client | `docs/security-model.md:185`: "No record of the network requests exists, allowed or denied" | 24 | In time: it changes no line of my file | None |
| Proven separation of clients against a hostile agent | `docs/security-model.md:192`: "For two clients, the separation against a hostile agent is not known." | 24 | In time: before any `start` | None |

Opinion: the scope is right for one person. The branch rule belongs on the forge.

## 12. What works well

- The README states "What stays open" next to "What it protects", in the first screen.
- The python-client example matches a real freelance need, and passes `check` as soon as the secret files exist.
- `check` names the exact line and the reason ("the file does not exist").
- `plan` shows the hosts, the secrets with `send_to`, and the volumes in a form that I can show to a client.
- The table of host classes (A and B) answers "where can my code go?" better than any general warning.
- "How to describe the access of an environment", with its second worked example.
- "Not known" is written next to the claim itself, not hidden in another page.
- The advice to test the push to `main`, in place of trusting the ruleset.
- The second client needs four edits.
