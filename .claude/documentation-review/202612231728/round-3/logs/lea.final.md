# Léa: report, run 202612231728, round 3

*Saved in `out/lea.md`.*

## 0. Context check

1. Before I read the clean copy, did my context contain notes about la boiste? **No.** It held general user instructions and tool lists, with nothing about la boiste. The folder path contains the words "lb-documentation-review".
2. Did I read a file outside `<WS>`? **No.** The harness saved one tool result (the first part of the project how-to) outside `<WS>`. I did not open it. I read the page again in `<WS>`.

Two notes on the reliability of the data:

- `<WS>/replays/` is **empty** (0 files). Stage B has no replay at all.
- My tool calls printed more than Léa reads: parts of `docs/agent-guide.md`, `examples/secrets/`, and search results in `docs/boiste-library.md`. They are not in the reading log, and no Stage A choice depends on them. All times are estimates from the parameters.

## 1. Verdict

"I wrote a narrow file that passes `check` at the first try once my key files exist, and I can tell my client honestly what the agent reaches. But it took all my time budget, one page tells me flatly that the agent cannot read the key while another page explains how it can, and nobody has run Codex sign-in or an agent with a hidden key."

## 2. Scores

**Doc score: 7/10**

| Sub-score | Value | Reason |
|---|---|---|
| Goal | 6 | Stage A succeeded, but at about 42 minutes for a budget of 40. The brief caps this at 6. |
| Ease | 7 | The access how-to is the right page. The answer on two clients sits under "Limits" of a page about parallel agents in one sandbox. |
| Clarity | 7 | Precise and candid in general. "The agent cannot read the value" is false in one documented case. |
| Time | 6 | The security facts are spread over four pages, and one has 5 420 words. |

**Product confidence: 6/10.** Steps that limit it:

- Sign-in of Codex: not verified.
- A real agent session that uses a placeholder: not verified.
- Clone with a fine-grained token: not verified (a broad token worked).
- HTTP/2 with a secret: not verified.
- A hostile agent that tries to reach the other environment: not tested.
- No replay for any step.

## 3. Reading log

| # | Page | Words | Read | Mode | Min |
|---|---|---|---|---|---|
| 1 | `README.md` | 1 474 | 550 + 924 | careful + skim | 3.9 |
| 2 | `docs/sandbox/how-to-describe-the-access-of-an-environment.md` | 831 | 831 | careful | 3.8 |
| 3 | `docs/security-model.md` | 5 420 | 1 500 + 2 168 | careful + skim | 10.1 |
| 4 | `docs/sandbox/secrets.md` | 2 824 | 900 + 1 400 | careful + skim | 6.3 |
| 5 | `examples/README.md` | 779 | 779 | skim | 1.2 |
| 6 | `examples/agents/Boistefile.cue` | 148 | 148 | careful | 0.7 |
| 7 | `docs/sandbox/how-to-work-on-a-project.md` | 1 757 | 800 + 957 | careful + skim | 5.1 |
| | **First result: `check` passes** | | | | |
| 8 | `docs/sandbox/how-to-run-parallel-agents.md` | 540 | 200 + 340 | careful + skim | 1.4 |
| 9 | `docs/getting-started.md`, steps 5 and 6 | 2 149 | 500 | careful | 2.3 |
| 10 | `docs/sandbox/how-to-sign-in-to-claude-code.md` | 878 | 878 | skim | 1.4 |
| 11 | `docs/sandbox/how-to-start-and-stop-a-sandbox.md` | 660 | 660 | skim | 1.0 |
| 12 | `docs/verification.md` | 6 317 | searches only | search | in searches |

| Total | Minutes |
|---|---|
| Reading | 37.2 |
| Page changes (11 × 0.5) | 5.5 |
| Searches (5: node, codex, then 3 in verification) | 1.5 |
| Returns (2) | 2.0 |
| Actions: write and correct the file, `check` (6.0), read `plan` (1.5), client answers and paragraph (5.0) | 12.5 |
| **Total** | **58.7 for a budget of 40** |
| Wait time | Unknown: no replay |

- First concrete result (`check` passes): about **40.7 min**, after 7 pages. Stage A complete with `plan`: about 42.2 min.
- Different pages: 12 in total. The limit of 8 before the first result was respected.

**Path:** README → access how-to → security model → secrets → examples index → agents example → project how-to → *(check, plan)* → parallel agents → **return** to `secrets.md#limits` (to compare it with "the agent cannot read the value") → **return** to the class table of the security model (to classify my nine hosts) → tutorial steps 5 and 6 → Claude sign-in → start and stop → verification.

**Hidden critical information, or found too late**

- Separation of two clients: the full answer is under "Limits" in `how-to-run-parallel-agents.md`. The title and the index entry ("run several agents in one sandbox") say the opposite of what I need. I found it only through a link in a long table row.
- Reflection of the key: the access how-to says "cannot read" and leaves the exception behind a link. A reader who stops there gives a false guarantee.
- Node.js 24 and npm come with the agent CLIs: I needed a search. The project how-to does not say it.

## 4. Assistant moments

None that I needed to start. The temptation is at **about minute 24**, after `secrets.md`: I had read four security pages and had no file yet. I would type:

```text
I work for a client in TypeScript with Claude Code and Codex. I want to run them in the box of the "la boiste" repository (current folder), with Node and npm, a private GitHub repository of the client, and an API key for `api.client-example.com` that the agent can use but must not read or send anywhere else. Write the narrowest configuration possible, and explain in three sentences what the agent can and cannot reach.
```

Risk for an assistant: it can repeat "The agent cannot read the value" from the access how-to or from the secrets example, without the exception.

## 5. Stage A: success, slightly over budget

Files: `work/lea/acme/Boistefile.cue` and `work/lea/globex/Boistefile.cue` (second client).

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

// One environment for one client. A second client: another folder, another name.
name: "acme"

volumes: {
	work:   {kind: "dir"} // the clone of the Acme repository
	claude: {kind: "dir"} // sign-in and history of Claude Code
	codex:  {kind: "dir"} // sign-in and history of Codex
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	mounts: "/home/agent/work": volumes.work

	// Node 24 and npm come with the harnesses.
	image: from: mise: git: {name: "Lea", email: "lea@example.com"}
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])

	// Each host here is a place where the agent can send data.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		boiste.mise.npm,
		["github.com:443", "api.client-example.com:443"],
	])

	secrets: {
		// Fine-grained token, for the Acme repository only.
		GH_TOKEN: {
			from: file: "./gh-token"
			sendTo: ["github.com"]
		}
		ACME_API_KEY: {
			from: file: "./acme-api-key"
			sendTo: ["api.client-example.com"]
		}
	}
}
```

- **`check`, first run:** exit 1, `7 passed, 1 failed, 1 skipped (2 errors)`. Both secrets showed `# the file does not exist`. The project how-to announces this. I had used `~/.config/la-boiste/...`. I may write only in my work folder, so I made two dummy files there and used the documented `./` form.
- **`check`, second run:** exit 0, `Result: 8 passed, 1 skipped. acme is ready: la-boiste start`. No strict mode warning.
- **`plan --all`:** exit 0, `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.` Three volumes, one sandbox. Each secret shows its source and one `send_to` host, never its value. `allow_outbound` has nine hosts, all on port 443: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.openai.com`, `chatgpt.com`, `auth.openai.com`, `registry.npmjs.org`, `github.com`, `api.client-example.com`.

**Second client:** a new folder, a new `name`, the API host in `allowOutbound` and in `sendTo`, the name and the file of the API key, and a GitHub token for that client's repository only. The globex file also passes `check` (`8 passed, 1 skipped`), and its plan ends with the same line.

**What I guessed**

- That npm packages need no other host. A package that downloads a binary at install can fail.
- That all the hosts of the Codex helper are necessary for my sign-in mode.
- How to call the API with the key: no page shows a request to an API of my own.

## 6. Stage B

No replay exists, so the last column is "gap" for each step.

| # | Command | What the documentation says | Status in `verification.md` | Replay |
|---|---|---|---|---|
| 1 | `la-boiste start`, answer `y` | Shows the changes, asks `Validate N change(s) and 1 build(s)? [y/N]`, can ask for the keychain password, "takes some minutes" | MicroVM runs verified on one Mac; this file is not | gap |
| 2 | `la-boiste ssh` | A shell as `agent` | Verified | gap |
| 3 | `claude`, open the URL, paste the code, `/exit` | Described step by step | Verified. That the sign-in stays in a new session is not | gap |
| 4 | `codex login --device-auth` | One table cell. Turn on device codes first in the ChatGPT security settings | **Not verified** | gap |
| 5 | `git config --global credential.https://github.com.helper '!f() { echo username=me; echo "password=$GH_TOKEN"; }; f'` (with my user name) | Repeat it after a `start` that rebuilds or recreates the sandbox | Verified | gap |
| 6 | `git clone https://github.com/<owner>/<project> ~/work/<project>` | Described | Verified with a broad token, not with a fine-grained one | gap |
| 7 | `cd ~/work/<project>`, `npm install`, `claude` | Described | A session with a prompt is verified | gap |
| 8 | Ask the agent to run `curl -sS -H "Authorization: Bearer $ACME_API_KEY" https://api.client-example.com/<path>` | **My guess.** The headers that work are listed, but there is no example | Placeholder verified with a simulated agent, not with a real one | gap |
| 9 | `echo $ACME_API_KEY` | Prints `LB_PH_ACME_API_KEY` (documented for `GH_TOKEN`) | Verified for `GH_TOKEN` | gap |
| 10 | `curl -sS -i -H "X-Lb-Check: $ACME_API_KEY" https://api.client-example.com/<path> \| grep -i x-lb-check` | A line in the output means that the host sends the header back. One URL only | **Not verified on a MicroVM** | gap |
| 11 | `exit`, `la-boiste stop` | Up to 30 seconds | Verified | gap |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `start` | Claude Code and Codex, two secrets, first build | Questions, keychain prompt, duration, last lines |
| `claude` | First sign-in, then a new `la-boiste ssh` | The sign-in works and stays |
| `codex login --device-auth` | The three Codex hosts of the helper only | The code, the success message, no refused host |
| `git clone` | Private repository, fine-grained token with Contents read and write | The clone succeeds |
| Agent call to the API | Claude Code or Codex uses `$ACME_API_KEY` in a header | The API accepts the real key, the transcript shows the placeholder only |
| `echo` and the reflection `curl` | One host that echoes headers, one that does not | Both outputs |
| Placeholder sent to another host | `curl` to `github.com` with `$ACME_API_KEY` | The connection reset |
| `start` for a second client | `acme` and `globex` at once | Both run, and neither sees the other |
| `stop` | After an agent session | Output and duration |

## 8. Answers to the questions

**1. What can a malicious agent do in this sandbox?**
It can do anything inside the virtual machine: read, change or delete the clone, and read its own Claude and Codex sign-in tokens. It can use my GitHub token on `github.com`, so it can push to the Acme repository. It can send any request to the Acme API with the key. It can leave files or hooks in the volumes that act in later sessions. It does not see my Mac files, SSH keys or local network. Two reservations: no test tries an escape from the virtual machine, and I must never open the volume folder on my Mac, because a planted file can run code there.

**2. Where can the code of the client go out?**
To the nine hosts of the plan. Seven are class A, which means that an attacker can receive data there in an account of their own: the three Claude hosts, `api.openai.com`, `chatgpt.com`, `github.com` and `registry.npmjs.org`. `auth.openai.com` is class B. For the Acme API, I must ask Acme. My file has no registry, MCP server or signing key, so those extra channels do not exist. The control path of msb always exists, and returns command output to my Mac.

**3. Can the API key leak?**
Not by a simple read: the sandbox holds `LB_PH_ACME_API_KEY`, and a request with it to another host is refused. There is one documented exception: if the Acme API returns a request header in an answer, the agent reads the real key and can then send it anywhere in the list. The agent can also misuse the key at the API without reading it.

**4. Are the environments of two clients separated?**
Yes for files and networks, in one test of two environments at once. Each has its own machine, volumes, Daemon and approved commands. They share my Mac and the image builder. A hostile agent that tries to cross was not tested. If I sign in with the same Claude or ChatGPT account in both, they also share that account, and the documentation does not say what this means.

**Paragraph for the client (120 words)**

> Claude Code and Codex work on your project in a virtual machine on my Mac, used for your project only. They do not see my files, my SSH keys or my other projects. They can change the copy of your repository, and reach only Anthropic, OpenAI, GitHub, npm and your API. A manipulated agent could send your code to another account on these services: the tool does not prevent this. Your API key stays outside the virtual machine. The agent can use it with your API, but cannot see it unless your API returns request headers: please confirm it does not, and give me a key with minimal rights. The tool is young: resistance to an escape is not tested.

**Contradictions and unclear points on these questions**

- "The agent cannot read the value" against the reflection limit (finding 1).
- One agent account for two clients is not discussed (finding 2).
- "When the environment stops, the access stops" does not hold for a key that was reflected (finding 5).

## 9. Journal

| Min | What happens |
|---|---|
| 0 to 4 | README. "What stays open" is unusually frank. This reassures me. |
| 4 to 8 | The access how-to answers my exact question. Its second example is almost my case, but with an API key for Codex. |
| 8 to 19 | Security model. Long. The channel table and the host classes are what I need. The row on two clients is honest. |
| 19 to 26 | Secrets. I find the reflection limit, and I doubt the sentence that I had noted for my client. I still have no file. |
| 26 to 34 | The agents example, then the project how-to. The GitHub part copies well. |
| 34 to 41 | I write the file. `check` tells me exactly which files are missing. Then it passes. |
| 41 to 42 | `plan` is readable: nine hosts, two secrets, one destination each. My budget is over. |
| 42 to 54 | Two clients, sign-in, start and stop. Codex is one table cell, not verified. |
| 54 to 59 | I write the paragraph. I must add the header exception myself. |

## 10. Findings

1. `[important] [doc]` `docs/sandbox/how-to-describe-the-access-of-an-environment.md:32`, also `examples/secrets/README.md:44` and `examples/secrets/Boistefile.cue:46`.
   - What happened: "The agent cannot read the value, but it can use the key at each host in `send_to`." The example file says "the agent never sees the value". But `docs/sandbox/secrets.md:128` says "If the declared host sends a request header back in its answer, the MicroVM reads the real value", and `verification.md` marks this reflection as verified.
   - Expected: the same guarantee on each page. This is the sentence that I quote to a client.
   - Fix: write "The agent cannot read the value, unless the host sends the header back" in the three places.

2. `[important] [doc]` `docs/sandbox/how-to-run-parallel-agents.md:31`, `docs/security-model.md:175`.
   - What happened: "To keep two projects apart, for example two clients, use one environment for each project". No page that I read, and no search for "same account", says what happens when both environments sign in to the same Claude or ChatGPT account. The sign-in token is readable in each sandbox.
   - Expected: one sentence on whether a stolen token can reach the history or files of the other client in that account, or "not known".
   - Fix: add the shared agent account to the "Two environments at the same time" row, with its known or unknown effect.

3. `[important] [doc]` `docs/sandbox/how-to-run-parallel-agents.md:3` and `docs/README.md:44`.
   - What happened: the page says "how to run several agents at the same time in one sandbox", and the index says "run several agents in one sandbox". The answer on separate environments for two clients is in its "Limits" section.
   - Expected: a title or an index entry for "one environment for each client".
   - Fix: give this content its own heading, "Keep two clients apart", with the list of what to change in the second file, and link it from the README and the index.

4. `[important] [replay-gap]` `docs/sandbox/secrets.md:166`.
   - What happened: the sign-in of Codex is "Not verified. The commands come from the" authentication page of Codex.
   - Expected: one real run, because Codex is half of my need. The statement itself is honest.
   - Fix: record `codex login --device-auth` in a sandbox with `boiste.codex.outbounds` only.

5. `[minor] [doc]` `docs/security-model.md:73`.
   - What happened: "When the environment stops, the access stops." The sentence before it gives the reflection exception. A key that was reflected and sent out still works after the stop.
   - Expected: the exception, and what to do then.
   - Fix: add "except for a value that a host sent back: revoke that key at its provider".

6. `[minor] [doc]` `docs/sandbox/secrets.md:128`.
   - What happened: the check command prints the reflected header, so a positive result shows the real key in the sandbox terminal. The page says only "A line in the output shows that the host sends the header back."
   - Expected: a warning, and the next step after a positive result.
   - Fix: say to run it before any agent session, and to replace the key if a line appears.

7. `[minor] [doc]` `docs/sandbox/secrets.md:86`.
   - What happened: the only example of the `secrets` field is `GH_TOKEN`. The page lists the headers that work, but shows no request to an API of my own.
   - Expected: my most common case, an API key for one host.
   - Fix: add a short example with the rule in `allowOutbound`, the secret, and `curl -H "Authorization: Bearer $API_KEY"`.

8. `[minor] [doc]` `docs/sandbox/how-to-work-on-a-project.md:66`.
   - What happened: "pbpaste > ~/.config/la-boiste/github-token" uses one name for every environment. With three clients, I overwrite one token with another, or give a client's sandbox the wrong token.
   - Expected: a file name for each environment.
   - Fix: use `<name>-github-token` in the example.

9. `[minor] [doc]` `docs/sandbox/how-to-work-on-a-project.md:124`.
   - What happened: "Ask the agent to work on a branch, not on the main branch." This is a request to the agent, not a limit. The token has "**Contents** to read and write access" (line 43). My search for "branch protection" found nothing.
   - Expected: a statement that a hostile agent can push to the main branch.
   - Fix: say so in "What to keep in mind", and advise protecting the main branch on the forge.

10. `[minor] [doc]` `docs/sandbox/how-to-describe-the-access-of-an-environment.md:61`.
    - What happened: the second example uses Codex "in API key mode", which is not verified. With a ChatGPT sign-in, the Codex token is also readable, and the example result does not show it.
    - Expected: the common sign-in, or a line for both modes.
    - Fix: add "With a ChatGPT sign-in: the token of Codex, in the volume `codex`" to the tokens row.

11. `[important] [replay-gap]` `docs/verification.md:141`.
    - What happened: "Secret placeholders in a real agent session, with a real GitHub token." is "Not verified". This is my main use of the API key.
    - Expected: one run where an agent calls an API with a placeholder.
    - Fix: record it with a test API, and show that the transcript holds the placeholder only.

## 11. What works well

- "What stays open" in the README is next to "What it protects". I did not have to dig for the bad news.
- The access how-to, with its example results, is the best page for me. Keep its order and its tables.
- The class A and class B table turns "allowed host" into a concrete risk.
- The channel table with "Exists when" let me rule out three channels in one minute.
- "For the narrowest list, with no `gh`, write only `"github.com:443"`" answers my question exactly, and explains the port 22 trap.
- `check` names each missing file, and `plan` shows each secret with its only destination.
- "For two clients, the separation against a hostile agent is not tested" is honest and easy to quote.
