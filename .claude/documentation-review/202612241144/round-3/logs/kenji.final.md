I've finished the review as Kenji and written the report to `$TMPDIR/tmp.gi4XtY0UFS/kenji.md`. The brief asks for all of it here, so the full text follows.

---

# Report: Kenji (run 202612241144, round 3)

## 0. Context check

1. Before the clean copy, did my context contain notes about la boiste? **No.** My context held general user instructions (first heading: "CLAUDE: Your Co-pilot"), tool lists and the name of the run folder. None of it describes la boiste.
2. Did I read a file outside `<WS>`? **No.** I listed the names in the report folder, and wrote this report there.

Method notes:
- `<WS>/replays/` is **empty**. Every stage B step is therefore a replay gap, and I could not compare the documentation with real output.
- I read more text than Kenji would, because some shell commands printed whole sections. The log below counts only what Kenji would read. Facts that I saw outside his path are marked "seen by the reviewer".
- Reading and action times are estimates from the persona parameters, not measurements.
- I judged the diagrams from their `.mmd` sources. I did not look at the rendered SVG files.

## 1. Verdict

"My Fedora desktop is the machine I wanted to use, but the README tells me in the first minutes that nobody ran it on Linux, so I take the Mac mini. It also tells me honestly that my Gitea token cannot be a hidden secret, and it gives me another way; but the release that I need is not published yet, and the page with my exact case puts the token command in a confusing place."

## 2. Scores

**Doc score: 7/10**

| Sub-score | /10 | Reason |
|---|---:|---|
| Goal | 8 | Stage A is done at about minute 42 of 45, with almost no margin. |
| Ease | 7 | The Gitea case is documented, but in the README of an example named "Python client". The disk locations are on three pages. |
| Clarity | 7 | The limits are honest. The Gitea variant can be misread, two pages disagree on the processes of msb, and the README sends me to a release that does not exist. |
| Time | 6 | The README and the architecture page take about 24 minutes at my speed. The full scenario goes over 45 minutes. |

**Product confidence: 4/10.** Steps that limit it:

- Version 0.1.0, which the documentation needs, is not released.
- Linux: no MicroVM ran on it.
- Rule for a private address: behavior not known.
- `uv sync` in the sandbox: not known.
- Variables of `env` in a `la-boiste ssh` session: not known. `uv` depends on them.
- Git with no forge, and the Claude Code sign-in: seen once by the maintainer, no command recorded.
- No replay for any step.

## 3. Reading log and path

| # | Page | Words of the page | Words read | Mode | Minutes (page change included) |
|---|---|---:|---:|---|---:|
| 1 | `README.md` | 1500 | 1500 | careful | 10.0 |
| 2 | Search "Linux", "KVM" in the README | | | search ×2 | 0.6 |
| 3 | `docs/verification.md` (Platforms only) | 8151 | ~150 | search, careful | 1.8 |
| 4 | `docs/README.md` | 827 | 827 | skim | 2.6 |
| 5 | `docs/architecture.md` (two diagrams first) | 2112 | 2112 | careful | 14.6 |
| 6 | `docs/sandbox/how-to-work-on-a-project.md` (summary, "Use another forge") | 2064 | ~370 | careful | 3.0 |
| 7 | `examples/python-client/README.md` | 501 | 501 | careful | 3.8 |
| 8 | `examples/python-client/Boistefile.cue` | ~200 | ~150 | careful | 1.0 |
| | **Actions:** write the file 3.0, `check` and `plan` 2.0 | | | | 5.0 |
| | **First concrete result** | | | | **about 42.4** |
| 9 | `docs/sandbox/network.md` ("IP addresses and the local network") | 2228 | ~120 | search, careful | 1.6 |
| 10 | `docs/cli/commands.md` ("Files and code in and out with no forge") | 10000 | ~300 | link, careful | 2.5 |
| 11 | `docs/daemon/reference.md` ("State directory") | not measured | ~200 | link, careful | 1.8 |
| 12 | `docs/sandbox/reference.md` (Builder, msb data) | 5465 | ~250 | link, skim | 1.5 |
| 13 | Return to `README.md` (Install, Quick start) | | ~300 | return | 1.3 |

Totals:

| Item | Value |
|---|---|
| Reading and searches up to the first result | about 37.4 min |
| Actions up to the first result | 5.0 min |
| Reading after the first result | about 8.7 min, returns included |
| Total with no stage B typing | about 51 min against 45: **over budget** |
| Stage B typing | about 10 more minutes (rough estimate) |
| Wait time | Not measured: no replay. The README says only "The first build takes some minutes." |
| Different pages before the first result | 7 (limit: 10) |
| Different pages in total | 11 |
| Returns | 1: the install steps are in the README, and I skipped them until I had chosen my machine |

**Path:** README → verification (Platforms) → docs/README → architecture → how-to-work-on-a-project → python-client README → python-client Boistefile → *(file written)* → network → commands → daemon/reference → sandbox/reference → README (return).

**Hidden critical information**

- `docs/sandbox/reference.md:158` says that it is "Not known" if the `env` variables reach a `la-boiste ssh` session. `uv` needs `SSL_CERT_FILE` from there. Kenji does not open this section before `uv` fails. (Seen by the reviewer.)
- `docs/getting-started.md:28` says what to do while 0.1.0 is not released: "Wait for the release of 0.1.0, or build la boiste from the source". The README has the problem but not this answer. Kenji does not open the tutorial. (Seen by the reviewer.)
- `docs/security-model.md:43` answers "what is a MicroVM on my machine?". The architecture page says "not known". (Seen by the reviewer.)

**Information found too late:** none before the file was written. I learned the Gitea limit before I wrote the configuration.

## 4. Assistant moments

None before the first result. At about minute 51, over budget, on `README.md:96`, Kenji would probably turn to an assistant, because the README asks for a version that does not exist. He would type his standard request:

```text
I have a Fedora Linux desktop (x86_64, KVM) and a Mac mini M2. I want to run Claude Code in "la boiste" (current folder) for a Python project (uv). My code is on my Gitea server at http://192.168.1.20:3000 on my home network, and I use a Gitea token. Tell me which machine to use, write the Boistefile with the token as a secret, and explain in a few lines how la boiste works under the hood.
```

Risks for an assistant:

- The request asks for "the token as a secret", which is not possible. `docs/agent-guide.md:55` says so, so a careful assistant finds it.
- An assistant that writes `sendTo: "192.168.1.20"` gets only `field not allowed` from `check` (finding 5).

## 5. Stage A: success

**Machine: the Mac mini M2.** Linux x64 is "Not known: no MicroVM ran on Linux", and macOS arm64 is "Tested". The mini has 16 GB. The sandbox needs 2G, and the builder needs 4G during a build only.

Files in `<WS>/work/kenji/`:

| File | Purpose | `check` | `plan` |
|---|---|---|---|
| `main/Boistefile.cue` | **My choice.** Claude Code, Python, uv, PyPI. No forge and no token. | Pass: "8 passed, 1 skipped" and "5 rules, none opens the local network" | 3 to add, 1 to build. Hosts: 3 of Claude, `pypi.org:443`, `files.pythonhosted.org:443` |
| `gitea/Boistefile.cue` | Variant: direct access to Gitea, token in `env` | Pass with 1 warning: `"192.168.1.20:3000": opens the local network, and the behavior of such a rule is not known` | The same hosts, plus `"192.168.1.20:3000",   # opens the local network`. `GITEA_TOKEN` is shown by its file path, not its value |
| `secret-attempt/Boistefile.cue` | Test of the limit: token in `secrets` with `sendTo: "192.168.1.20": true` | **Fails:** `"192.168.1.20": "192.168.1.20"   # field not allowed` | `error: sandbox.secrets.GITEA_TOKEN.sendTo."192.168.1.20": field not allowed` |

Why `main`: Kenji wants two things that cannot go together, direct Gitea access and a token that the agent cannot read. The no-forge path keeps the token on the Mac and opens nothing on the home network.

`strict: true` stayed valid with the IP rule, as the documentation says.

Guesses:

- That `lang.python.uv.#use` and `agentic.claude.#use` work without `scm.github.#use`. All the examples that I read include it. `check` accepted the file.
- That `env` can hold a literal and a `from: file:` source in the same file. `check` accepted it.

The binary prints `la-boiste version dev`, so I tested a development build and not a release.

## 6. Stage B

The commands come from the documentation. **No replay exists for any of them.**

| # | Command | What the documentation says | Status |
|---|---|---|---|
| 1 | `curl -fsSL https://install.microsandbox.dev \| sh -s -- --version 0.8.5`, then the `PATH` lines | README, Install 1 and 2. Clear. | Gap |
| 2 | The release commands of README, Install 3 | They get the *latest* release. Step 4 then asks for 0.1.0, "not released yet". **Kenji stops here**, or builds from the source. | Gap, finding 1 |
| 3 | `msb --version && la-boiste --version && git --version` | Expected: 0.8.5 and 0.1.0 or newer | Gap |
| 4 | `cd ~/homeauto-box && la-boiste check && la-boiste plan` | Run in this review with the given binary | Done |
| 5 | `la-boiste start`, read, answer `y` | "The first build takes some minutes." No keychain dialog is expected: my file has no `secrets`. | Gap |
| 6 | `la-boiste ssh`, then `claude`, open the URL on the Mac, paste the code, `/exit`, `exit` | README, Quick start 5. The sign-in was "Seen, no command recorded". | Gap |
| 7 | On the Mac: `git clone http://192.168.1.20:3000/kenji/homeauto.git ~/homeauto` | "the Host clones from the forge". Normal git. | Outside la boiste |
| 8 | `la-boiste ssh homeauto -- git init --bare /home/agent/work/proj.git` | `commands.md`, no-forge section | Gap |
| 9 | `cd ~/homeauto && GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/homeauto/ssh_config" git push ssh://homeauto/home/agent/work/proj.git main` | Same section. "Seen, no command recorded". | Gap |
| 10 | `la-boiste ssh homeauto`, then `git clone -b main ~/work/proj.git ~/work/proj && cd ~/work/proj` | Same section, as a comment line | Gap |
| 11 | `uv sync && uv run pytest` | "Not known: `uv sync` in the sandbox. `uv pip install` works." | Gap, the most important for me |
| 12 | `claude`, ask for a branch `agent-work`, then `git push origin agent-work` | Pushes to the bare repository in the sandbox, not to Gitea | Gap |
| 13 | On the Mac: `GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/homeauto/ssh_config" git fetch --no-tags ssh://homeauto/home/agent/work/proj.git agent-work:agent-work` | Same section | Gap |
| 14 | On the Mac: `git log -p main..agent-work`, then `git push origin agent-work` | Read the changes first. The push to Gitea uses my normal token on the Mac. No page writes this last push. | Outside la boiste |
| 15 | `la-boiste stop homeauto` | README, Quick start 6 | Gap |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | First start, Mac, Claude Code and `lang.python.uv`, no `secrets` | Duration of the first build, the questions, and that no keychain dialog appears |
| `la-boiste ssh`, then `printenv SSL_CERT_FILE UV_PYTHON_DOWNLOADS` | Same environment | If the `env` variables are in the session |
| `uv sync` and `uv run pytest` | A real `uv` project, network limited to the two PyPI hosts | Success, or the missing host or certificate error |
| `claude` sign-in, `exit`, new `la-boiste ssh`, `claude` | Quickstart | The code dialog, and that the sign-in stays |
| No-forge `git push`, `git clone`, `git fetch` | A project of the Host | The real output of each command, and any question about a host key |
| `git clone http://192.168.1.20:3000/...` and `curl` to another machine of the network | Rule `"192.168.1.20:3000": true`, `strict: true` | That the one port works, and that `192.168.1.x` and other ports of `.20` stay blocked |
| `la-boiste start` on Fedora x86_64 with KVM | Linux Host | If a MicroVM starts at all |
| `la-boiste stop` | After an agent session | Duration and output |

## 8. Answers to the questions

**1. Does it run on Fedora? On the Mac mini?**

- **Fedora: not known.** `README.md:50`: "Not known: no MicroVM ran on Linux". Learned at about **minute 3**. `docs/verification.md:42` adds that the `linux-amd64` archive only ran `--version`, `--help`, `list` and `check` in emulated containers.
- **Mac mini M2: yes, this is the tested type of Host.** `README.md`, Compatibility: "macOS arm64 (Apple Silicon)", "Tested". Learned at about **minute 3**. All the runs used one Mac, and 16 GB is enough for the stated 2G and 4G.

**2. Under the hood, in my words**

- **msb** makes the small virtual machines on the hypervisor of the Host. It also filters their network from outside, opens the HTTPS traffic to check names, and puts real secret values in the HTTP headers.
- **The CLI** reads my file, builds the image and starts one **Daemon** for each environment. The Daemon creates and stops the sandbox. It also serves the registry proxy, the SSH agent filter and the MCP aggregator over one vsock channel. It ends at `stop`.
- **MicroVMs:** one *sandbox* with my agent; one for each *MCP server* (I have none); and one *builder*, shared by all my environments.
- **Image:** the library `mise` writes a Dockerfile on a Wolfi base. The CLI sends it to BuildKit in the builder, which has a closed network and a layer cache. The CLI then gives the image to msb.
- **Files on the disk of the Mac:**

| What | Where |
|---|---|
| State of the environment: log, `ssh_config`, frozen configuration | `~/.local/state/la-boiste/homeauto/` |
| Images, volumes, builder disk | `~/.microsandbox/` |
| My volume `work` | `~/.microsandbox/volumes/homeauto_work/`. I must not open it with git or an editor. |

- What I could not find on my path: which process on my machine is the virtual machine (finding 3).

**3. Gitea with the token as a secret? The other machines?**

- **Token as a secret: no.** `examples/python-client/README.md:30`: "A server on the local network cannot receive a `secrets` value, so the token is an `env` variable that the agent can read". My test confirms that `check` refuses the IP address in `sendTo`.
- **Gitea with a readable token: configurable, but not known to work.** `check` passes with a warning.
- **Token hidden: yes, with the no-forge path.** The Mac speaks to Gitea, and the sandbox does not.
- **Home Assistant and the NAS: blocked by design.** The network is "Deny by default". Private addresses were tested as blocked once, with a prototype and not with la boiste. With the Gitea rule, only port 3000 of `.20` is declared, but how such a rule behaves is not known. This is one more reason to choose the no-forge path.

**4. Hard sentences and words**

| Text | Where | Why it is hard |
|---|---|---|
| "The sandbox has no route to the Host, and no private address unless a rule opens it (you can write a rule for a private address, but how it behaves is not known)." | `README.md:156` | Three ideas and a parenthesis. "No private address" sounds as if the sandbox has no IP address. |
| "The Host has no route from the sandbox" | `docs/sandbox/network.md:5` | Reversed order. Other pages say "The sandbox has no route to the Host". |
| "Its processes: not known" (twice in one row) | `docs/architecture.md:19` | I do not know who does not know: the author, or msb. |
| "A `sendTo` host that is a local HTTPS endpoint" | `docs/sandbox/how-to-work-on-a-project.md:166` | My server uses HTTP. I must guess that HTTP is also impossible. |
| `virtiofs` | `docs/architecture.md:5` | No definition near it. I know it from libvirt; another reader may not. |
| "Toolset", "harness", "ADE", "forge" | Several pages | Words of the project. The glossary defines them, and this helps. |

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | I read the README slowly. "In short" is good for me: short points. |
| 3 | The Host table: Linux "Not known". I am disappointed, but I am glad to know it now. The Mac mini becomes the plan. |
| 5 | "0.1.0 is not released yet". What do I install, then? I continue, but I am worried. |
| 8 | "What stays open" is honest. I trust the author more. |
| 11 | I check Linux in the verification page. Same answer, with details. |
| 13 | The documentation index is long. I choose "About the components". |
| 14–28 | Diagrams first, then the text. I like the table of components. The MCP part is long, and I have no MCP server. I look for the builder in the diagrams, and it is not there. |
| 29 | "How to work on one of your projects". The summary has a link named "the Gitea variant". Excellent! |
| 32 | The example has my exact address, `192.168.1.20:3000`. The token cannot be a secret. |
| 34 | I read the variant twice. The code block after "To keep the token out of the sandbox" puts the token *in* the sandbox. I understand only at the second reading. |
| 37–42 | I write the file from the example. `check` passes the first time. `plan` is very clear. |
| 45 | My time is finished, but I still want the disk locations and the git commands. |
| 51 | I have all the commands. I cannot install, because the version is not released. |

## 10. Findings

1. `[severity: important] [type: doc] [goal: 2]` **The README needs a release that does not exist, and gives no way forward.**
   - File: `README.md:96` (also `README.md:44`).
   - What happened: step 3 installs the latest release. Step 4 then says "la boiste 0.1.0 or newer (0.1.0 is not released yet)." The Compatibility table says "v0.1.x" is "Built and tested". The set syntax in the documentation needs 0.1.0, so a file written from it cannot be used with the release that step 3 installs.
   - Expected: what to do today. `docs/getting-started.md:28` says it ("Wait for the release of 0.1.0, or build la boiste from the source"), but the README and `docs/cli/how-to-install.md` do not.
   - Fix: publish 0.1.0, or copy that sentence to step 4 with the link to the source build, and mark v0.1.x as "not released yet" in the table.

2. `[severity: important] [type: doc] [goal: 2]` **In the Gitea variant, the code that puts the token in the sandbox follows the paragraph about keeping it out.**
   - File: `examples/python-client/README.md:32-36`.
   - What happened: "To keep the token out of the sandbox, use the path with no forge: [...]" is directly followed by the block `sandbox: env: GITEA_TOKEN: from: file: "./gitea-token"`. A reader can copy it and believe that the token is hidden. In fact the agent can read it.
   - Expected: the block next to the `env` paragraph, together with the `allowOutbound` rule.
   - Fix: make two headed options, "A. No forge: the token stays on the Host" and "B. Direct access: the agent can read the token", and put the complete CUE block and the `git config` command under B.

3. `[severity: minor] [type: doc] [goal: 4]` **Two pages disagree on the processes of msb.**
   - Files: `docs/architecture.md:19` and `docs/security-model.md:43`.
   - What happened: the first says "Its processes: not known". The second says "msb runs each MicroVM as a process on the Host, with the rights of the user: the Host needs no root access."
   - Expected: the page that explains the components gives this fact. It is my first question about a virtual machine tool.
   - Fix: in the msb row, write "One process of the Host for each MicroVM, with the rights of the user. Other processes: not known."

4. `[severity: minor] [type: doc] [goal: 4]` **The builder is missing from the two main diagrams.**
   - Files: `docs/assets/diagrams/how-it-works.mmd` and `docs/assets/diagrams/who-talks-to-whom.mmd:27`.
   - What happened: the second diagram has `CLI -->|"builds images"| MSB`. The text of `docs/architecture.md:24` says "The CLI sends the build context to BuildKit in the builder". No box shows the builder, although the component table lists it.
   - Expected: a reader who looks at the diagrams first sees how the image is built.
   - Fix: add a "Builder (MicroVM, BuildKit)" box, with arrows from the CLI to the builder and from the built image to msb.

5. `[severity: minor] [type: product] [goal: 3]` **`check` does not say why an IP address in `sendTo` is refused.**
   - Command: `la-boiste check`. The rule is in `docs/sandbox/secrets.md:92`: "A port or an IP address is an error."
   - What happened: the message is `"192.168.1.20": "192.168.1.20"   # field not allowed`. It looks like a typing error, not like a limit.
   - Expected: a message such as "sendTo takes a domain, not an IP address", with a link, as the network warning has.
   - Fix: add a specific message for an IP address or a port in `sendTo`.

6. `[severity: minor] [type: doc] [goal: 3]` **The limit names only HTTPS, but a home server often uses HTTP.**
   - Files: `docs/sandbox/how-to-work-on-a-project.md:166` and `docs/security-model.md:178`.
   - What happened: "A `sendTo` host that is a local HTTPS endpoint, for example a forge on your local network, is not possible". My Gitea uses plain HTTP on port 3000. Only `docs/sandbox/secrets.md:145` says that plain HTTP with a placeholder is refused.
   - Expected: one sentence that covers the two cases.
   - Fix: write "A server on your local network cannot receive a secret, over HTTP or HTTPS: msb replaces a placeholder only in HTTPS on port 443, to a domain with a certificate that it trusts."

7. `[severity: minor] [type: doc] [goal: 4]` **The disk locations are on three pages, with no single table.**
   - File: `docs/architecture.md:24`.
   - What happened: "For the files on the disk of the Host, see [State directory] and [msb data on the Host]". The second table lists only `disk` and owned volumes, and it sends the reader to a third page, `docs/cli/host-integration.md`. The path of a `dir` volume, the kind that the quickstart uses, is not in that table.
   - Expected: one small table in the architecture page.
   - Fix: add three rows to the architecture page (state directory, `~/.microsandbox`, `~/.microsandbox/volumes/<name>_<volume>/`), and add the `dir` volume to the msb table.

8. `[severity: minor] [type: doc] [goal: 1]` **Some key sentences are hard for a reader of English as a second language.**
   - Files: `README.md:156` and `docs/sandbox/network.md:5`.
   - What happened: "no private address unless a rule opens it (you can write a rule for a private address, but how it behaves is not known)" and "The Host has no route from the sandbox".
   - Expected: one idea for each sentence, and the same words on each page.
   - Fix: write "The sandbox cannot reach the Host. It cannot reach your local network, unless you write a rule for an address. How such a rule behaves is not known."

9. `[severity: important] [type: replay-gap] [goal: 2]` **`uv` in a real `la-boiste ssh` session is not verified.**
   - Files: `examples/python-client/README.md:24` and `docs/sandbox/reference.md:158`.
   - What happened: "Not known: `uv sync` in the sandbox." The reference also says "Not known" for the `env` variables in this session, and that `uv` fails without its certificate variable.
   - Expected: one recorded run of `uv sync` and `uv run pytest`.
   - Fix: record the run. Until then, put the `export SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt` workaround next to `uv sync` in the example.

10. `[severity: important] [type: replay-gap] [goal: 3]` **The rule for a private address is not verified.**
    - File: `docs/sandbox/how-to-allow-a-domain.md:66`.
    - What happened: "The behavior of a rule for a private address is not known." I cannot know if Gitea works, or if the NAS stays blocked when the rule is present.
    - Expected: one run with an allowed and a refused address of the same network.
    - Fix: record that run, and write the result in the network reference.

11. `[severity: minor] [type: replay-gap] [goal: 1]` **No MicroVM ran on Linux.**
    - File: `README.md:50`.
    - What happened: "Not known: no MicroVM ran on Linux". It is stated clearly and early. It decides my machine.
    - Expected: one run on x64 with KVM.
    - Fix: run `mise run test:e2e` on a Linux x64 Host, as `docs/verification.md:42` proposes.

12. `[severity: important] [type: replay-gap] [goal: 2]` **There is no replay for `start`, the sign-in, the no-forge Git path or `stop`.**
    - File: `docs/cli/commands.md`, section "Files and code in and out with no forge".
    - What happened: "Seen, no command recorded: manual run on 2026-12-23". The replay folder of this round is empty.
    - Expected: recorded output and durations.
    - Fix: record the sequence of section 6 on the test Mac.

## 11. Out of scope

| Wanted | File and sentence | Minute | In time? |
|---|---|---:|---|
| Run on Fedora x86_64 | `README.md:50`: "Not known: no MicroVM ran on Linux" (not verified, rather than a refusal) | 3 | In time |
| Gitea token as a secret that the agent cannot read | `examples/python-client/README.md:30`: "A server on the local network cannot receive a `secrets` value, so the token is an `env` variable that the agent can read: use a token for one repository." First seen in the summary of `how-to-work-on-a-project.md:3`: "A forge on your local network cannot use `secrets`" | 30 | In time, before I wrote the file. The missing HTTP case is finding 6. |
| Known behavior of a direct rule to Gitea | `README.md:156`: "you can write a rule for a private address, but how it behaves is not known" | 8 | In time |
| Limit the push to some branches | `examples/python-client/README.md`, Limits: "La boiste cannot limit a push to some branches" | 34 | In time |

Opinion: the scope is reasonable. A forge at home is a common case for a homelab, but the no-forge path answers it well, and it is safer than what I asked for. I would present it as the normal way for a local forge, not as an alternative.

## 12. What works well

- The Host table and the "In short" of the README. I knew in 3 minutes which machine to use.
- "Not known" is written openly, everywhere. This gives me trust.
- The link text "the Gitea variant" in the summary of the project guide, and an example with my exact kind of address.
- The component table of the architecture page, and the "Why..." headings.
- The no-forge path: it keeps the token out, and it needs no hole in the home network.
- `check` and `plan`: the file passed the first time, the rule on the local network is marked in both, and the token value is never shown.
- `lang.python.uv.#use`: one line gives Python, uv and the PyPI hosts.
- The glossary with "Not to confuse with".
