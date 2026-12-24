The full report is below and in `/tmp/lb-dr-runner/out-202612231728-4/lea.md`. **`<WS>/replays/` is empty in this round**, so I couldn't compare any stage B step with a real run.

# Léa, careful freelance developer: run 202612231728, round 4

## 0. Context check

1. Before I read the clean copy, did my context contain notes about la boiste? **No.** It held general instructions of the user and a memory folder path, with no note about the project.
2. Did I read a file outside `<WS>`? **No documentation or project file.** One long output of `docs/verification.md` was saved by the tool harness in its own `tool-results` folder, and I read it there. It is a copy of workspace content.

**Problem of the run: `<WS>/replays/` is empty.** No step of stage B could be compared with a real run. All of stage B is therefore a replay gap. This is not a doc defect.

## 1. Verdict

"I have a narrow file that passes `check`, and I can tell my client honestly what the agent reaches. But I had to assemble the answer from four pages, it took all my budget, and three things that I need this week (Codex sign-in, a real agent with my API key, two clients against a hostile agent) are marked as not verified."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 6 | Stage A succeeded at the first `check`. But I opened 11 pages before it (limit 8) and used about 41 minutes (budget 40). The rule of the brief caps this score at 6. |
| Ease | 7 | Good links and good "In short" blocks. The worst case for my file is spread over README, Known limits, Channels, Secrets and the host classes. |
| Clarity | 8 | The security statements are precise and honest, and mostly agree. Two facts are stated as certain on one page and as not verified on another. |
| Time | 5 | Over budget with the security questions included (about 61 minutes). |

The page count includes some choices of mine: I opened both indexes and two examples. The shortest path that gives the same file is 7 pages: README, access how-to, security model, secrets, project how-to, library, parallel agents.

**Product confidence: 5/10.** Steps that limit it:

- Sign-in of Codex: not verified by any method.
- An API key placeholder in a real agent session: not verified (only a simulated agent).
- The `curl` check for a host that sends the header back: not verified on a MicroVM.
- Clone with a fine-grained token: not verified (a broad token was used).
- Separation of two environments against a hostile agent: not tested.
- Claude Code and Codex together on a MicroVM: the `agents` example was only checked with `check`.
- No replay for any step of this round.

## 3. Reading log

Minutes are estimates from the word counts and the persona parameters. "Words read" is approximate.

| # | Page | Words | Careful / skim | Mode | Min |
|---|---|---|---|---|---|
| 1 | `README.md` | 1466 | 900 / 566 | careful + skim | 5.0 |
| 2 | `docs/sandbox/how-to-describe-the-access-of-an-environment.md` | 841 | 0 / 841 | skim (needs a file that passes `check` first) | 1.3 |
| 3 | `docs/README.md` | 785 | 0 / 785 | skim | 1.2 |
| 4 | `examples/README.md` | 779 | 0 / 520 | skim | 0.8 |
| 5 | `docs/security-model.md` | 5526 | 1350 / 1000 | careful on Secrets, Known limits (rows for me), Channels | 7.6 |
| 6 | `docs/sandbox/secrets.md` | 2859 | 900 / 700 | careful on Summary, `secrets` field, Limits | 5.2 |
| 7 | `docs/sandbox/how-to-run-parallel-agents.md` | 611 | 320 / 0 | careful, last section only | 1.5 |
| 8 | `docs/sandbox/how-to-work-on-a-project.md` | 1757 | 750 / 600 | careful + skim | 4.3 |
| 9 | `examples/daily-driver/Boistefile.cue` | 261 | skim | skim | 0.6 |
| 10 | `examples/agents/Boistefile.cue` | 148 | skim | skim | 0.4 |
| 11 | `docs/boiste-library.md` | 2528 | 250 / 1000 | skim + `codex`, build hosts | 2.6 |
| | **First result: `check` passes** | | | | |
| 12 | `docs/sandbox/how-to-sign-in-to-claude-code.md` | 878 | skim | skim | 1.4 |
| 13 | `docs/getting-started.md` | 2212 | 0 / 700 | skim, steps 5, 6, 11 | 1.1 |
| 14 | `docs/verification.md` | 6374 | 0 / 1414 | skim, Secrets and Agents | 2.2 |
| 15 | `docs/sandbox/how-to-describe-…` | 841 | 500 | **return** | 2.3 |
| 16 | `docs/sandbox/secrets.md` | 2859 | 350 | **return** | 1.6 |
| 17 | `docs/security-model.md` | 5526 | 110 | **return** | 0.5 |
| 18 | `examples/secrets/README.md` | 610 | skim | skim | 0.9 |
| 19 | `docs/sandbox/how-to-start-and-stop-a-sandbox.md` | 660 | skim | skim | 1.0 |
| 20 | `docs/cli/troubleshooting.md` | 4427 | 250 | careful, keychain entry only | 1.1 |
| 21 | `docs/cli/commands.md` | 9657 | 260 | skim, `remove` only | 0.4 |

| Total | Until the first result | All |
|---|---|---|
| Reading (returns included) | 30.5 | 43.0 |
| Page changes | 5.0 | 10.0 |
| Searches | 0.3 (1) | 1.8 (6) |
| Actions | 5.0 | 6.0 |
| **Total** | **about 41** | **about 61** |
| Budget | 40 | 40 |

- Time to the first concrete result: about 41 minutes.
- Different pages: 11 before the first result, 18 in total. Returns: 3.
- Wait time: not measurable, no replay. The documentation announces "some minutes" (README) or "about 1 minute" (tutorial) for the first build, and up to 30 seconds for `stop`.

**Reasons of the returns**

- Access how-to: the first time, I had no file yet. The page says so in "Before you start", so this is a normal return.
- Secrets reference: the Codex sign-in commands are only in this page, not in a how-to.
- Security model: to check the exact words on two environments before I quote them.

**Hidden or late information**

- "A harness that installs from npm already brings Node.js 24 and `npm`" is in the last lines of "Build hosts (`mise`)" (`docs/boiste-library.md:399`). I found it with a search for `node`. Without it, I would have added `tools: {node: ...}` and three more build hosts.
- The macOS keychain holds the real values of `secrets`. The security model names a "keychain item" only as something that msb handles. What it holds is said in the introduction of the Secrets reference and in a troubleshooting entry.

## 4. Assistant moments

None. I was never blocked: the first file passed `check`. If I had stopped at minute 40, I would have done it on `docs/boiste-library.md`, tired of joining pieces from several pages, and typed:

```text
I work for a client in TypeScript with Claude Code and Codex. I want to run them in the box of the "la boiste" repository (current folder), with Node and npm, a private GitHub repository of the client, and an API key for `api.client-example.com` that the agent can use but must not read or send anywhere else. Write the narrowest configuration possible, and explain in three sentences what the agent can and cannot reach.
```

Traps for an assistant: `boiste.github.outbounds` looks natural but adds port 22 and turns strict mode off. `boiste.mise.tools` (hosts) and `image.from.mise.tools` (tools) have almost the same name. Both traps are documented.

## 5. Stage A: success

Files: `<WS>/work/lea/acme/Boistefile.cue` and `<WS>/work/lea/globex/Boistefile.cue`, with dummy token files next to them.

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "acme"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	mounts: "/home/agent/work": volumes.work

	image: from: mise: git: {name: "Lea", email: "lea@example.com"}
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])

	// HTTPS only: no boiste.github.outbounds (it adds port 22)
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		boiste.mise.npm,
		["github.com:443", "api.client-example.com:443"],
	])

	secrets: {
		GH_TOKEN: {
			from: file: "./gh-token"
			sendTo: ["github.com"]
		}
		CLIENT_API_KEY: {
			from: file: "./api-key"
			sendTo: ["api.client-example.com"]
		}
	}
}
```

- **`check`** (exit 0, both files): `9 rules, none opens the local network`, `2 sources: 2 files exist`, `sandbox: managed (claude, codex)`, `Result: 8 passed, 1 skipped. acme is ready: la-boiste start`. No strict mode warning.
- **`plan --all`** (exit 0): nine hosts, all on port 443: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.openai.com`, `auth.openai.com`, `chatgpt.com`, `registry.npmjs.org`, `github.com`, `api.client-example.com`. The two secrets show their source and `send_to`, with no value. Three volumes. `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.`

**For a second client:** a second folder, another `name`, the token and key of that client only, and the API host of that client. The volumes can keep the same names, because the real name includes the environment name.

**What I guessed**

- That Codex needs all three hosts of its helper. The library says what the list covers together, not which host I can remove if I sign in with ChatGPT.
- How the agent sends the client key (see finding 3).
- I put the token files next to the Boistefile, which is documented. On my Mac I would use `~/.config/la-boiste/`, with one file name for each client.

## 6. Stage B

No replay exists for any command.

| # | Command | What the documentation says | Replay |
|---|---|---|---|
| 1 | `la-boiste start`, then `y` | Shows the changes, asks `Validate N change(s) and 1 build(s)? [y/N]`, builds in about 1 minute on the test Mac. A keychain window can appear: click **Always Allow**. I was prepared. | Gap |
| 2 | `la-boiste ssh` | The prompt changes, user `agent`. | Gap |
| 3 | `echo $CLIENT_API_KEY; echo $GH_TOKEN` | Prints `LB_PH_CLIENT_API_KEY` and `LB_PH_GH_TOKEN`. Clear, and easy to show to a client. | Gap |
| 4 | `claude`, open the URL on the Mac, paste the code, `/exit` | Verified by the maintainer. | Gap |
| 5 | `codex login --device-auth` | Turn on device code first in the ChatGPT security settings. Not verified, stated clearly. | Gap |
| 6 | `git config --global credential.https://github.com.helper '!f() { echo username=lea; echo "password=$GH_TOKEN"; }; f'` | Run it again after each `start` that recreates the sandbox. | Gap |
| 7 | `git clone https://github.com/acme/project ~/work/project` | Verified with a broad token, not with a fine-grained one. | Gap |
| 8 | In `claude`: "Call `https://api.client-example.com/…` with `Authorization: Bearer $CLIENT_API_KEY`" | The mechanism is documented for a Bearer or custom header. No example for my own API. Not verified with a real agent. | Gap |
| 9 | `curl -sS -i -H "X-Lb-Check: $CLIENT_API_KEY" https://api.client-example.com/<path> \| grep -i x-lb-check` | A line in the output means that the API sends the header back. One URL only. Not verified on a MicroVM. | Gap |
| 10 | `exit`, then `la-boiste stop` | Up to 30 seconds. The volumes and the sandbox stay. | Gap |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | First start, two harnesses, two `secrets` from files | The questions, the build time, the keychain window |
| `echo $CLIENT_API_KEY`, then a search as root for the real value | Same environment | The placeholder, and no real value |
| `claude` sign-in, `exit`, new `la-boiste ssh`, `claude` | Volume `claude` | If the sign-in stays |
| `codex login --device-auth` | ChatGPT account, the three Codex hosts | The full sign-in, then one prompt, and any refused host |
| `git clone` and `git push` | Private repository, fine-grained token with Contents only | Success |
| A request with the API key from Claude Code and from Node `fetch` | A test API that needs a key | The API accepts it. Which HTTP version is used |
| The `X-Lb-Check` command | One host that echoes headers, one that does not | Both outputs |
| A request with the placeholder to another allowed host | For example `registry.npmjs.org` | The reset, and no value sent |
| Two environments at once | An agent in the first tries to reach the second | A refused connection |
| `la-boiste stop`, then `la-boiste remove` | Environment with `secrets` | If the keychain item goes away |

## 8. Answers to the questions

**1. What can a malicious agent do in this sandbox?**
It can read, change and delete everything in the sandbox: the clone of Acme, and the sign-in tokens of Claude Code and Codex. It can send any of this to the hosts of the list. It can use the GitHub token and the API key while the sandbox runs, with all the rights of these keys. It can leave a file or a hook that acts in the next session, or that runs on my Mac if I open the volume folder. It does not see my files, my SSH keys or my local network. This assumes that msb and the hypervisor hold: no test tries an escape. The Daemon on my Mac also receives requests from a sandbox. In my file, its three services for the sandbox are absent.

**2. Where can the code of the client go out?**
To nine hosts on port 443. Seven are class A, which means that an attacker can receive data there with their own account: three for Claude, two for OpenAI, npm and GitHub. `auth.openai.com` is class B. For the API of the client, only the client can say if a third party can keep data on it. My file has no container engine, no MCP server and no signing key, so the registry proxy, the MCP aggregator and the SSH agent filter do not exist. No log of the requests exists, so I could not prove afterwards what left.

**3. Can the API key leak?**
The sandbox holds only a placeholder, and msb puts the real key in the headers of requests to `api.client-example.com`. One case leaks it: if this API sends a request header back in an answer, the agent reads the real key and can send it to any allowed host. The agent can also misuse the key at the API without reading it. So the key needs the fewest rights, and I must ask the client if an endpoint echoes headers.

**4. Are the environments of two clients separated?**
Yes for files, networks, volumes and Daemons: tested with two environments at once. No test has a hostile agent that tries to reach the other environment. If I use the same Claude or ChatGPT account for both, a token stolen in one acts as that account, and what the account shows of the other client is not known.

**Paragraph for the client** (116 words)

> The AI agents run in an isolated virtual machine for your project only. They do not see my files, my SSH keys or my other clients' projects. They can read your code and send it to the services they need: Anthropic, OpenAI, GitHub, npm and your API. These services accept data from any account, so a hijacked agent could leak your code there. Your API key is replaced by a placeholder: the agent can use it with your API but cannot read it, unless your API returns request headers in its answers. Please give me a key with minimal rights. The tool is young, and its isolation has not been tested against a deliberate escape attempt.

**Contradictions and unclear points on these questions**

- The keychain: stated as a fact on one page, as "not verified" on two others (finding 1).
- How long the real key stays on my Mac after `stop` or `remove`: not said (finding 1).
- "The agent sees the value: No" in the secrets example, with the exception only further down (finding 5).
- I found no contradiction on the hosts, the channels or the separation of two environments.

## 9. Journal

| Minute | What happens |
|---|---|
| 0 | README. "What stays open" says that a hostile agent can send my code to GitHub. This honesty reassures me about the rest. |
| 5 | Access how-to: exactly my question, but I need a file first. I keep the link. |
| 7 | The two indexes. "keep two clients apart" is in the description of a page: good. |
| 10 | Known limits: 29 rows. I look for those that concern me. The row on two environments says what I must not promise. |
| 18 | Secrets reference. The placeholder is clear. The header that comes back worries me, and there is a command to check it. |
| 24 | Parallel agents, last section: a second folder and another `name`. Simple. |
| 26 | Project how-to: token, `sendTo`, and "For the narrowest list, with no `gh`, write only `"github.com:443"`". This is what I wanted. |
| 31 | Examples and library, to add Codex. Do I need to install Node? A search gives the answer: no. |
| 36 | I write the file. |
| 41 | `check` passes at the first try. `plan` shows my nine hosts and no value. Over budget, but satisfied. |
| 42 | Sign-in. Claude Code has a guide. For Codex, I search and find one table cell. "Not verified". |
| 48 | Access how-to again: its second example is almost my case. I can fill in the table. |
| 53 | The keychain: my client's key is in it? I read three pages to understand. |
| 60 | I write the paragraph for the client. |

## 10. Findings

1. `[important]` `[doc]` **Where the real key lives on the Mac is stated with two levels of certainty, and its lifetime is missing.**
   - `docs/sandbox/secrets.md:5`: "They did not search the keychain item of msb, which holds the real values". `docs/cli/troubleshooting.md:70`: "(given by the maintainer, not verified: msb 0.8.5 does not document it)". `docs/getting-started.md:129`: "(given by the maintainer, not verified)".
   - Expected: one status everywhere, and what happens to this item after `stop` and `remove`. `docs/security-model.md:73` says "When the environment stops, the access stops", which is about the sandbox and says nothing about the copy on the Mac.
   - Fix: add a row "Real value on the Host" to the Secrets reference with the keychain, its status, and its lifetime or "not known", and link the other pages to it.

2. `[important]` `[doc]` **The worst case for one file is spread over several sections.**
   - `docs/security-model.md:145`: "This is the full list of the known limits." The table has 29 rows with no grouping, and many do not concern a simple file. The access how-to gives the right order, but it says "This page holds no fact of its own", so the reader opens each target.
   - Expected: a short answer to "what can the agent do at worst?" in one place.
   - Fix: add five lines to the access how-to for a file with no MCP server, no container engine and no signing key (read and send the code, read the sign-in tokens, use the keys, leave files for later), and group the rows of Known limits by topic.

3. `[important]` `[doc]` **No example of a key for an API of your own.**
   - The examples use `gh api user` (`examples/secrets/README.md:31`) and the `X-Lb-Check` test (`docs/sandbox/secrets.md:128`). Nothing shows a normal request to a custom API from a shell or from Node. I guessed `Authorization: Bearer $CLIENT_API_KEY`.
   - Expected: the most common use of `secrets`, ready to copy.
   - Fix: add to "The `secrets` field" one entry for `api.example.com`, its rule in `allowOutbound`, one `curl` line, and one Node line that reads `process.env`.

4. `[minor]` `[doc]` **The sign-in after a rebuild is stated as certain in some places and not verified in others.**
   - `docs/sandbox/how-to-sign-in-to-claude-code.md:74`: "The sign-in is in the volume, so a rebuild keeps it." Line 3 of the same page: "Not verified: that the sign-in stays after `exit` and a new `la-boiste ssh`". `docs/boiste-library.md:100` also states it as a fact.
   - Expected: the words of the tutorial, "Expected, not verified".
   - Fix: use these words on the two pages.

5. `[minor]` `[doc]` **The secrets example promises more than its own limits.**
   - `examples/secrets/README.md:9`: "| `secrets` | No |" under "The agent sees the value". Line 44 adds "unless a host in `sendTo` sends the header back".
   - Expected: the exception in the table, because this is the line that a reader quotes.
   - Fix: write "No, unless the host sends the header back".

6. `[minor]` `[doc]` **The Codex sign-in has no how-to.**
   - The steps are in one table cell, `docs/sandbox/secrets.md:166`: "`codex login --device-auth` (device code; turn it on first in the security settings of ChatGPT)."
   - Expected: a short section next to the Claude Code one.
   - Fix: add "Sign in to Codex" to the sign-in guide, with the status "not verified".

7. `[minor]` `[doc]` **Node.js in the image is hard to find.**
   - `docs/boiste-library.md:399`: "A harness that installs from npm already brings Node.js 24 and `npm`." The project how-to runs `npm install` without this fact.
   - Expected: the fact where a Node developer writes the file.
   - Fix: add this sentence to `docs/sandbox/how-to-work-on-a-project.md`, near `boiste.mise.npm`.

8. `[minor]` `[doc]` **The narrowest list for Codex is not known.**
   - `docs/boiste-library.md:174`: "`outbounds` covers the API, the sign-in with ChatGPT and the model stream of a ChatGPT plan".
   - Expected: which host serves which sign-in mode, so that I can remove the others.
   - Fix: say which hosts each mode needs, or write that it is not known.

9. `[minor]` `[doc]` **The page that separates two clients has a title and an introduction about something else.**
   - `docs/sandbox/how-to-run-parallel-agents.md:3`: "This guide shows how to run several agents at the same time in one sandbox."
   - Expected: my case in the first lines.
   - Fix: add one sentence to the introduction with a link to "Keep two projects apart".

10. `[minor]` `[product]` **The git credential helper is lost when the sandbox is recreated.**
    - `docs/sandbox/how-to-work-on-a-project.md:112`: "run this command again after each `start` that rebuilds or recreates the sandbox".
    - Expected: a field of the Boistefile, because the name and email of git already have one.
    - Fix: let the managed image write the helper from a declared secret.

11. `[important]` `[replay-gap]` **Codex sign-in.** `docs/sandbox/secrets.md:166`: "Not verified." It blocks half of my scenario. Record `codex login --device-auth` and one prompt.

12. `[important]` `[replay-gap]` **A real agent with a placeholder.** `docs/verification.md`, Secrets: "Secret placeholders in a real agent session, with a real GitHub token." is "Not verified". This is the guarantee that I sell to my client. Record one API call from Claude Code.

13. `[important]` `[replay-gap]` **Two clients against a hostile agent.** `docs/security-model.md:175`: "For two clients, the separation against a hostile agent is not tested." Record attempts from one sandbox to the other.

14. `[minor]` `[replay-gap]` **The rest of stage B.** `start` with two harnesses and two secrets, the clone with a fine-grained token, the `X-Lb-Check` command and `stop` have no replay in this round, because the folder is empty.

## 11. What works well

- The README says in its first screen that a hostile agent can send my code to an allowed host. This is why I trust the other statements.
- The access how-to. Its second example (Claude Code, Codex, GitHub, two secrets) is almost my file.
- The classes A and B of the hosts: concrete, with a reason for each, and easy to explain to a client.
- "For the narrowest list, with no `gh`, write only `"github.com:443"`", and the warning on `boiste.github.outbounds`, repeated where one writes the list.
- The table of channels with "Exists when": I could exclude three channels in one minute.
- `echo $GH_TOKEN` prints `LB_PH_GH_TOKEN`: a proof that anybody can read.
- The row on two environments: what was tested, what was not, and the case of a shared account.
- `check` and `plan`: correct at the first try, short, and `plan` shows no secret value.
