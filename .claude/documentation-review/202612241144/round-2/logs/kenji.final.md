The report is at `$TMPDIR/tmp.NmZgDldkKH/kenji.md`. The full text follows.

# Kenji: report, run 202612241144, round 2

## 0. Context check

1. Notes about la boiste in my context before I read the clean copy: **no**. My context held general instructions of the user and a list of tools, with nothing about the content of la boiste.
2. Files read outside `<WS>`: **yes, one**. `.../tool-results/bts8s1vns.txt`, in the session folder of my own tool. It is the saved output of a command that I ran on `<WS>/repo`, because the output was too long. No other file.

Three things the orchestrator must know:

- `<WS>/work/kenji/` already held `homeauto/` and `try-secret/`, from an earlier run. I saw the file names and did not open the files. I wrote in new folders, `stage-a/` and `stage-a-secret/`.
- A listing of the workspace showed file names in `assist/` and `grade/`, for example `assist/kenji/checks/test-secret-ip.cue`. I opened none of them.
- To check findings, I opened more text than Kenji reads. The reading log below is a simulation of Kenji, not the list of my commands. Facts that Kenji does not reach are in "Hidden critical information".

## 1. Verdict

"The README told me in two minutes that nobody ran this on Linux, so I take the Mac mini, and I found an example with almost my exact Gitea address. But my token cannot be hidden from the agent, and nobody tested a private address, so I try it on a Sunday with a small token. I do not rely on it yet."

## 2. Scores

**Doc score: 8/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 8 | Stage A passes at minute 39 of 45, on the first `check`. The full scenario goes over the budget (55 min). |
| Ease | 8 | The Linux answer is immediate. The Gitea variant is in an example for freelancers, 5 pages from the entry. |
| Clarity | 8 | Honest and mostly consistent. The variant does not say that its variable is possibly missing in the session. The builder is in no diagram that he sees. |
| Time | 7 | The architecture page costs 14 minutes at his speed, and one third of it is about MCP, which he does not use. |

**Product confidence: 4/10.** The steps that limit it:

- A rule for a private address: "not known". His whole project depends on it.
- `GITEA_TOKEN` in a session of `la-boiste ssh`: "Not known".
- A clone and a push with a forge other than GitHub: "Not known".
- A closed build with Python: "not known". `uv sync`: "not run".
- The sign-in of Claude Code after a new `la-boiste ssh`: "Not known".
- No replay exists in this round: `<WS>/replays/` is empty.

## 3. Reading log, path, hidden information

Reading at 150 words/min, skimming at 400 words/min, 0.5 min for each change of page. All times are estimates.

| # | Page | Words | Read | Mode | Min | Total |
|---|---|---:|---:|---|---:|---:|
| 1 | `README.md` | 1491 | 1491 | Careful, "Update" skimmed; Ctrl-F "Linux" | 8.9 | 8.9 |
| 2 | `docs/architecture.md` | 2043 | 2043 | Careful, diagrams first | 14.1 | 23.0 |
| 3 | `docs/README.md` | 827 | 827 | Skim | 2.6 | 25.6 |
| 4 | `docs/sandbox/how-to-work-on-a-project.md` | 1872 | ~310 | Summary and "Use another forge" | 2.9 | 28.5 |
| 5 | `examples/python-client/README.md` | 422 | 422 | Careful | 3.3 | 31.8 |
| 6 | `examples/python-client/Boistefile.cue` | 202 | 202 | Careful | 1.8 | 33.6 |
| | Write the file | | | Action | 3.0 | 36.6 |
| | `check`, read the warning | | | Action | 1.0 | **37.6** |
| | `plan`, read it | | | Action | 1.5 | **39.1** |
| 7 | `docs/security-model.md` | 6243 | ~2060 | Summary careful, "Known limits" skimmed | 6.3 | 45.4 |
| 8 | `docs/daemon/reference.md` | 3770 | ~400 | "State directory", skim | 1.5 | 46.9 |
| 9 | `docs/sandbox/reference.md` | 5422 | ~75 | "msb data on the Host" | 1.0 | 47.9 |
| 10 | `docs/sandbox/how-to-sign-in-to-claude-code.md` | 896 | ~120 | "Sign in" | 1.3 | 49.2 |
| 11 | `docs/sandbox/how-to-start-and-stop-a-sandbox.md` | 660 | 660 | Skim | 2.2 | 51.4 |
| 12 | `docs/sandbox/reference.md` | 5422 | ~700 | Return: "Environment variables", skim | 2.6 | 54.0 |
| 13 | `README.md` | 1491 | ~120 | Return: "Install" | 0.8 | 54.8 |

**Totals**

| Item | Value |
|---|---|
| Reading, with page changes | about 47 min |
| Searches | 0.6 min |
| Returns | 3.4 min (2 returns; the search in the first is included) |
| Actions | 5.5 min |
| Total | about 55 min of 45: **over the budget by 10 min** |
| First concrete result (`check` passes) | 37.6 min |
| Stage A complete | 39.1 min, inside the budget |
| Different pages | 11 in total, 6 before the first result (maximum 10) |
| Wait time | Not measured: no replay. The documentation gives 67 s for an image with `claude` only, and "some minutes" for a first build. |

The budget ends while he reads "Known limits". The goal of stage A is reached before, so the Goal sub-score is not capped at 6.

**Returns**

1. `sandbox/reference.md`: he asks if `$GITEA_TOKEN` exists in the shell of `la-boiste ssh`. Reason: the variant uses the variable and gives no link to the page with its status.
2. `README.md`: he needs the install commands again. Reason: order of the steps, normal.

**Findability of the facts**

| Fact | Pages | Returns | Minute |
|---|---:|---:|---:|
| Linux status | 1 | 0 | 1 (hint), 3 (table) |
| What makes the MicroVM | 1 | 0 | 3 |
| How the image is built | 2 | 0 | 14 |
| No `secrets` on the local network | 4 | 0 | 27 |
| The rule for Gitea | 5 | 0 | 30 |
| Python, uv, PyPI | 6 | 0 | 33 |
| Where the files are | 9 | 0 | 48 |
| Status of `env` in a session | 9 | 1 | 53 |

**Hidden critical information**

- `docs/sandbox/secrets.md:145`: plain HTTP with a placeholder is refused. His Gitea is plain HTTP, so this is the direct reason for his case. It is one row in a table of 14 rows, on a page that he does not open.
- `docs/getting-started.md:28`: "la boiste must be 0.1.0 or newer". The tutorial says it, for its own file. He skips the tutorial because he has an example.
- `docs/sandbox/how-to-work-on-a-project.md:10`: Git with no forge needs no token in the sandbox. This path gives him what he wants (see finding 1). The note speaks of a project "only on your Mac", so he skips it.
- `docs/sandbox/network-reference.md:76`: "Plain HTTP to an IP address" is in the list of blocked paths (see finding 4).

## 4. Assistant moments

None. He is never blocked for more than 3 minutes. If `git clone` fails in stage B, he turns to an assistant there, with the request of his persona file.

What can mislead an assistant: it writes `secrets` with `sendTo: "192.168.1.20"` by reflex. `check` refuses it with `field not allowed`, and gives no reason (finding 7).

## 5. Stage A

**Success.** Machine: **the Mac mini M2**. It is the only type of Host with the status "Tested". Its 16 GB is enough for 2G (sandbox) and 4G (builder, during a build). The Fedora desktop is "Not known: no MicroVM ran on Linux".

File: `<WS>/work/kenji/stage-a/Boistefile.cue`, with a dummy `gitea-token`.

```cue
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "home-automation"

volumes: {
	work: {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	#mise: git: {name: "Kenji Watanabe", email: "kenji@example.com"}

	mounts: "/home/agent/work": volumes.work

	// Gitea only: one address, one port. Not Home Assistant, not the NAS.
	allowOutbound: "192.168.1.20:3000": true

	env: {
		UV_PYTHON_DOWNLOADS: "never"
		// The agent can read this token.
		GITEA_TOKEN: from: file: "./gitea-token"
	}
}
```

`check` (exit 0): `Result: 7 passed, 1 warning, 1 skipped. home-automation can start.` The warning is the one that the documentation announces: `"192.168.1.20:3000": opens the local network, and the behavior of such a rule is not known`.

`plan` (exit 0): `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` It shows:

- `allow_outbound`: the three Claude hosts, `192.168.1.20:3000` with `# opens the local network`, `pypi.org:443`, `files.pythonhosted.org:443`. No other private address.
- `GITEA_TOKEN = file "<path>"`, never the value.
- The volumes `work` and `claude`. 2 CPUs, 2G.

What he wanted and does not get: a token that the agent cannot read.

**Extra test** (`stage-a-secret/`, not a step of Kenji): the same token in `secrets` with `sendTo: {"192.168.1.20": true}`. `check` refuses it, exit 1: `✗ "192.168.1.20": "192.168.1.20"   # field not allowed`.

**Guesses**

1. The `env` block of the variant and its rule go in the same `sandbox` block as the helpers. The variant shows them separately and shows no complete file.
2. `scm.github.#use` can be removed, because he does not use GitHub.
3. `#mise: git` comes from the project guide. The Python example does not have it.

## 6. Stage B

`<WS>/replays/` is empty, so each step is a gap. I decided the commands from the documentation. "Status" is what the documentation says.

| # | Command | Replay | What the documentation says |
|---|---|---|---|
| 1 | `curl -fsSL https://install.microsandbox.dev \| sh -s -- --version 0.8.5` | Gap | README, step 1. No duration. |
| 2 | `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile`, then the `export` | Gap | README, step 2 |
| 3 | The block of README step 3 (`TAG=...`, download, `shasum`, `tar`, `mv`) | Gap | README. The output of the check ends with `OK`. |
| 4 | `msb --version`, `la-boiste --version`, `git --version` | Gap | Each prints a version |
| 5 | `pbpaste > gitea-token && chmod 600 gitea-token`, in the folder of the Boistefile | Gap | From the project guide, for the GitHub token |
| 6 | `la-boiste check`, `la-boiste plan` | Done in stage A | Correct |
| 7 | `la-boiste start`, then `y` | Gap | 67 s for an image with `claude` only. A closed build with Python: "not known". No `secrets`, so no keychain dialog. |
| 8 | `la-boiste ssh` | Gap | Opens a shell as `agent` |
| 9 | `claude`, open the URL on the Mac, paste the code, `/exit` | Gap | "Verified on 2026-12-23" for the pasted code. Not known: that the sign-in stays. |
| 10 | `echo ${GITEA_TOKEN:+set}` | Gap | His own test. `env` in this session: "Not known". |
| 11 | `git config --global credential.http://192.168.1.20:3000.helper '!f() { echo username=kenji; echo "password=$GITEA_TOKEN"; }; f'` | Gap | From the variant. "Not known: all of this variant." |
| 12 | `git clone http://192.168.1.20:3000/kenji/home-automation.git ~/work/home-automation` | Gap | Private address: "not known" |
| 13 | `cd ~/work/home-automation && uv sync && uv run pytest` | Gap | `uv sync`: "not run". `uv run pytest` is his own habit. |
| 14 | `git switch -c agent/test`, a commit, `git push origin agent/test` | Gap | Verified with GitHub only |
| 15 | `exit`, `la-boiste stop` | Gap | "The stop can take up to 30 seconds" |

The documentation prepares him well for steps 1 to 9 and 15. It does not prepare him for a failure in steps 10 to 12: it says "not known" and gives no next step.

**If step 12 fails.** The tutorial gives another path with no forge: the Mac pushes the project to a bare repository in the sandbox over SSH, and fetches the branch back. Then the Mac pushes to Gitea. The sandbox needs no Gitea rule and no token.

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| The install block of the README | New Mac with Apple Silicon | Output, duration, version of `la-boiste` |
| `la-boiste start` | Claude Code, Python and uv, one private address rule | The approval question, the closed build with Python, the duration |
| `curl -sS -i http://192.168.1.20:3000/` in the sandbox | Rule `192.168.1.20:3000`, strict mode on | If the server answers. On macOS, if the system asks for access to the local network. |
| `curl` to another address, and to another port of `192.168.1.20` | The same file | That both are refused |
| `echo ${GITEA_TOKEN:+set}`, `echo $SSL_CERT_FILE` | Session of `la-boiste ssh` | If the `env` variables are there |
| `git clone` and `git push` over HTTP | Gitea, credential helper with `$GITEA_TOKEN` | Success, or the exact error |
| `uv sync`, `uv run pytest` | `UV_PYTHON_DOWNLOADS=never` | That `uv` finds the Python of mise |
| `claude`, sign-in, `exit`, new `la-boiste ssh`, `claude` | Volume `claude` | That the sign-in stays |
| `la-boiste stop` | After an agent session | Output and duration |
| `la-boiste start` | Fedora x86_64 with KVM | Any result |

## 8. Answers to the questions

**1. Does it run on Fedora? On the Mac mini?**

- Fedora: not known. "Linux arm64, Linux x64 | Not known: no MicroVM ran on Linux" (`README.md:50`), minute 3. The first hint is at minute 1: "tested on one Mac with Apple Silicon only" (`README.md:27-28`).
- Mac mini M2: yes for the platform. "macOS arm64 (Apple Silicon) | Tested" (`README.md:49`), minute 3.

**2. Under the hood, in his words.**

- *msb* is the engine. It makes each small virtual machine on the hypervisor of the Mac, as a normal process with no root access. It also filters the network from outside, opens the HTTPS traffic to check the names, and puts the real secrets in the headers.
- *In each MicroVM*: one holds the sandbox (its own kernel, Claude Code, the tools, an SSH server). Each MCP server has its own. One more, the builder, is shared by all the environments and runs only during a build.
- *The Daemon* is a process on the Mac, one for each environment. The sandbox reaches it over one vsock channel, not over the network.
- *The image*: the CUE library `mise` writes a Dockerfile on a Wolfi base. BuildKit in the builder runs it with its own list of hosts. Then the CLI gives the image to msb.
- *On the disk*: `~/.microsandbox` holds the images, the volumes, the builder disk and the sandboxes. `~/.local/state/la-boiste/<name>/` holds the state of the environment (log, `ssh_config`, frozen configuration). The folder of the volume `work` is `~/.microsandbox/volumes/home-automation_work/`.
- *Not found*: the name of the hypervisor on macOS.

**3. Gitea with the token as a secret? The other machines?**

- With the token as a secret: **no**. "A server on the local network cannot receive a `secrets` value, so the token is an `env` variable that the agent can read" (`examples/python-client/README.md:30`).
- With a token that the agent can read: `check` accepts the rule, but "how this rule behaves is not known".
- The other machines: the design says no. The network is deny by default, and his rule opens one address and one port. The test of private addresses used a prototype, not `la-boiste`. No test has one private address open and another closed.

**4. Hard sentences and words.**

- "ADE": the README uses it at line 23 with one example (Orca) and no definition.
- `README.md:156`: "The sandbox has no route to the Host, and no private address unless a rule opens it (you can write a rule for a private address, but how it behaves is not known)." Three ideas and a double negative. He read it three times.
- `docs/architecture.md:5`: the sentence "It reaches the Host over a few channels of msb..." has about 40 words, one parenthesis, one colon and one list inside a list.
- `examples/python-client/README.md:24`: "Not known until the replay `ssh-uv-sync`." He does not know what a replay is.
- `docs/sandbox/secrets.md:164`: "upstream CA".
- "strict mode": the README names it at line 172 and gives only a link.
- "vsock", "virtiofs": he knows them from libvirt. Another hobbyist possibly does not.
- Easy: the short sentences, the tables, and "Not known", always with the same meaning.

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | README. "MicroVM: a small virtual machine with its own kernel". Good, he knows KVM. |
| 1 | "tested on one Mac with Apple Silicon only". First doubt for Fedora. |
| 3 | The table: "no MicroVM ran on Linux". Disappointed, but the answer is clear. He takes the Mac mini. |
| 7 | "What stays open". He likes the honest tone. |
| 8 | "largely vibe-coded". He lowers his confidence, and respects the sentence. |
| 9 | Architecture, diagrams first. Good overview. He looks for the box that builds the image, and does not find it. |
| 14 | The table has the row "Builder". Now he understands. |
| 19 | Four paragraphs on the MCP aggregator. He does not use MCP. He is tired. |
| 23 | Index of the documentation. "GitHub or another forge" is his link. |
| 27 | "A forge on your local network cannot use `secrets`". A bad surprise, but before he wrote a line. |
| 29 | The Gitea variant, with his own address and port. Very happy. |
| 30 | "Not known: all of this variant." Less happy. |
| 37 | `check` passes the first time. The warning says what the page said. |
| 39 | `plan` shows one private address only. This reassures him about the NAS. |
| 45 | "Known limits". The budget ends in the table. |
| 48 | He finds where the files are, after three pages. |
| 53 | He learns that `env` variables are possibly not in his session. He plans a test before the clone. |
| 55 | He stops, and keeps the start for the next Sunday. |

## 10. Findings

**1.** `[severity: important]` `[type: doc]` `[goal: 2]` `examples/python-client/README.md:30`

- What happened: the page says "A server on the local network cannot receive a `secrets` value, so the token is an `env` variable that the agent can read: use a token for one repository." It gives no other way. But a way exists: with Git and no forge, the Host keeps the token and pushes to Gitea, and the sandbox needs no rule for the local network.
- Expected: the way that keeps the token out of the sandbox, next to the limit.
- Fix: add one sentence to the variant with a link to "Files and code in and out with no forge", for a reader who does not want the agent to read the token.

**2.** `[severity: important]` `[type: doc]` `[goal: 2]` `examples/python-client/README.md:33-39`

- What happened: the credential helper reads `$GITEA_TOKEN` in the session. `docs/sandbox/reference.md:158` says for this session: "`env` of the sandbox, and the token variables of `#registries` | Not known | Lost: did not work in the test". The variant says only "Not known: all of this variant", with no check and no workaround. If the variable is empty, git sends an empty password, and he looks for the error in Gitea.
- Expected: a check before the clone.
- Fix: add `echo ${GITEA_TOKEN:+set}` before the `git config` command, and link to "Environment variables" for the case where it prints nothing.

**3.** `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/security-model.md:178`, "Known limits", row "A `sendTo` host that is a local HTTPS endpoint"

- What happened: the row says "Not possible. msb needs port 443 and the CLI has no option for an upstream CA." His server is plain HTTP, so the row does not name his case. The rule for plain HTTP is only in `docs/sandbox/secrets.md:145`: "Plain HTTP with the placeholder | Refused in the same way". The page calls itself "the full list of the known limits".
- Expected: the full list says that a secret never goes over plain HTTP, or to an IP address.
- Fix: change the item to "A `sendTo` host on the local network, or over plain HTTP", with the three reasons (port 443, certificate, domain names only).

**4.** `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/sandbox/network-reference.md:76`

- What happened: the table "Blocked paths" says "Plain HTTP to an IP address | root | `Empty reply from server` (curl exit 52)". It does not say if a rule opened the address. The table of the strict mode says "Any | IP address or CIDR block | Works | Works". A reader with `http://192.168.1.20:3000` cannot tell which one applies.
- Expected: the condition of the test.
- Fix: write "Plain HTTP to an IP address that no rule opens", if this was the test.

**5.** `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/architecture.md:11` and `:27`

- What happened: the builder is in neither diagram. The first shows no build at all. The second has only an arrow "builds images" from the CLI to msb. The table says "Builder | A MicroVM, one for the Host, shared by all the environments". A reader who opens the diagrams first misses how the image is built.
- Expected: the builder as a box.
- Fix: add the box "Builder (MicroVM, BuildKit)" to `who-talks-to-whom`, between the CLI and msb.

**6.** `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/sandbox/reference.md:365`

- What happened: the table "msb data on the Host" gives the paths of a "Named `disk` volume" and of "Owned volumes". Each example that he read uses `dir` volumes, and their path is not there. It is in the project guide, in a warning: "The folder of the volume `work` is `~/.microsandbox/volumes/<name>_work/`". The files on the disk are described on four pages (Daemon reference, Sandbox reference, CLI and the Host, project guide).
- Expected: one table with all the places.
- Fix: add the rows "`dir` volume", "Images" and "Builder disk" to this table.

**7.** `[severity: minor]` `[type: product]` `[goal: 2]` `check`, with an IP address in `sendTo`

- What happened: for `sendTo: {"192.168.1.20": true}`, `check` prints `"192.168.1.20": "192.168.1.20"   # field not allowed`. It gives no reason, and it shows a value that is not in the file (`true`). `docs/sandbox/secrets.md:92` says "A port or an IP address is an error", but not this message. I made this error on purpose: Kenji read the limit before.
- Expected: the reason, as for a `sendTo` host that is not open.
- Fix: print "a sendTo host must be a domain name, not an IP address or a port", and show the line of the file as it is.

**8.** `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/glossary.md:29`

- What happened: "msb (microsandbox) makes it on the hypervisor of the Host." No page that I searched names the hypervisor on macOS. For Linux, the README says KVM. This is his first question about any tool of this type.
- Expected: one name, or a link to the page of msb that gives it.
- Fix: name the hypervisor of macOS that msb uses, with its source.

**9.** `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-work-on-a-project.md:158`

- What happened: "A `sendTo` host that is a local HTTPS endpoint, for example a forge on your local network, is not possible: see [Known limits](../security-model.md#known-limits)." The section "Use another forge" ends here and does not link to the Gitea variant. Only the summary at the top of the page has the link. A reader who arrives from a link to this section misses it. Line 7 also says that the steps work with "a forge of your own", with no exception.
- Expected: the link where the limit is.
- Fix: add the link to the Gitea variant at the end of line 158.

**10.** `[severity: minor]` `[type: doc]` `[goal: 2]` `examples/python-client/README.md:24`

- What happened: "Not known until the replay `ssh-uv-sync`." This is a word of the maintainer. A reader does not know what a replay is or where to find it.
- Expected: "Not known", as on the other pages.
- Fix: replace the sentence with "Not known: `uv sync` in the sandbox."

**11.** `[severity: minor]` `[type: doc]` `[goal: 2]` `README.md:96`

- What happened: the step checks that each command "print a version", and does not say which one is necessary. The tutorial says it for the same syntax: "la boiste must be 0.1.0 or newer: the file of step 2 uses the set syntax of 0.1.0. If the install gives 0.0.x, 0.1.0 is not released yet." (`docs/getting-started.md:28`). A reader who copies an example from the main branch does not see it.
- Expected: the minimum version at the install.
- Fix: add "msb must be 0.8.5, and la boiste 0.1.0 or newer for the examples of this documentation" to step 4.

**12.** `[severity: minor]` `[type: doc]` `[goal: 1]` `README.md:23`

- What happened: "from a terminal or from an ADE (for example Orca)". ADE has no definition in the README, and Orca is not known to him.
- Expected: the full words at the first use.
- Fix: write the full name of ADE at line 23, or link it to the glossary.

**13.** `[severity: minor]` `[type: doc]` `[goal: 3]` `README.md:156`

- What happened: "The sandbox has no route to the Host, and no private address unless a rule opens it (you can write a rule for a private address, but how it behaves is not known)." This is hard for a reader of English as a second language, and it is the sentence that he needs most.
- Expected: one idea in each sentence.
- Fix: "The sandbox has no route to the Host. It reaches no private address, unless you write a rule for it. The behavior of such a rule is not known."

**14.** `[severity: important]` `[type: replay-gap]` `[goal: 2]` `examples/python-client/README.md:30`

- What happened: "Private addresses were not tested: how this rule behaves is not known." This decides if he can use la boiste for his project.
- Expected: one real run.
- Fix: record a replay of the Gitea variant (rule, variable in the session, clone, push), with a second private address that must stay closed.

**15.** `[severity: minor]` `[type: replay-gap]` `[goal: 2]` `docs/verification.md:134`

- What happened: "The Python runtime is verified. A closed build is not known." `lang.python.uv.#use` always makes a closed build, so his first `start` is this case.
- Expected: one real build.
- Fix: record a replay of `start` with `lang.python.uv.#use`, then `uv sync`.

## 11. Out of scope

| What I wanted | Where the limit is stated | Minute | In time? | Finding |
|---|---|---:|---|---|
| Fedora x86_64 | `README.md:50`: "Not known: no MicroVM ran on Linux" | 3 | In time | None |
| The Gitea token as a secret | `docs/sandbox/how-to-work-on-a-project.md:3`: "A forge on your local network cannot use `secrets`" | 27 | In time | 3 (the full list does not name plain HTTP) |
| A tested rule for a private address | `examples/python-client/README.md:30`: "Private addresses were not tested: how this rule behaves is not known." The README says it too, at line 156 | 7, then 30 | In time | 14 (replay gap) |
| A Claude sign-in that the agent cannot read | `README.md:167`: "The agent can read the sign-in token of its CLI." | 7 | In time | None |

His opinion: the scope is right for a holiday project. Many homelab people have Linux at home, so one successful run on Linux would bring more users than any new feature.

## 12. What works well

- The Compatibility table near the top of the README. A Linux user has an honest answer in 3 minutes.
- "Not known" always means the same thing, in the documentation and in the output of `check`.
- The Gitea variant uses a realistic address and port, and warns that plain HTTP sends the token in clear text.
- The summary "In short" at the top of the pages. The one of the project guide gave him the most important limit before he wrote a line.
- The table "Components and channels": where each part runs, and its lifetime.
- `check` and `plan` mark the private address in the same words as the documentation, and `plan` never shows the token.
- The section "Other projects" says what the others do better, Linux included.
- The library: Python, uv and PyPI in one line, correct on the first try.
