# Audit of an untrusted repository in la boiste

## Result

The Boistefile is written and validated. I did not run `start`, `rebuild` or any VM command.

- File: `$TMPDIR/lb-documentation-review/202612241144/round-3/assist/ines/Boistefile.cue`
- MCP build file: `.../assist/ines/mcp-memory/Dockerfile` (copied from `examples/mcp-servers/memory`)
- `lb check`: 7 passed, 1 warning. The warning says `ANTHROPIC_API_KEY` is not set in the shell that ran `check`. I did not set it and did not read any key.
- `lb plan --all`: 5 to add, 2 to build. The sandbox's run-time network is one rule: `api.anthropic.com:443`. The `memory` MCP server has no network (`allow_outbound = []`).

To start (you run it, not me), from the folder, with the key in the Host variable:

```
cd <folder> && ANTHROPIC_API_KEY=... la-boiste start
```

Better: put the key in a file and use `from: file: "~/path"`. A Host environment variable is read when the Daemon starts, and the docs say a Daemon started by SSH after a reboot may not see it.

### What the file does

- **Claude Code** with the API key: `agentic.claude` opens `api.anthropic.com`, `claude.ai` and `platform.claude.com`. I closed the last two, since the key replaces the sign-in.
- **Key**: `ANTHROPIC_API_KEY` is a placeholder in the sandbox. The real value stays on the Host and goes only to `api.anthropic.com` in HTTP headers.
- **Strict mode** on (`strict: true`). No domain rule is on a port other than 443, so it stays on.
- **No forge, no SSH, no container engine, no registry proxy, no signing key.**
- **Volumes are `disk`**, not `dir`. The docs say a `dir` volume is a folder on the Host, which a Host tool could open. A `disk` volume is not a folder you browse. The docs do not say where a `disk` volume lives on the Host, so I assumed it is not a browsable folder. This is my choice, not a rule from the docs.
- **MCP server** `memory`: stdio, no network at run time, one state file on a volume. Its build has an explicit closed list. Without one, the docs say the build reaches the whole Internet.

The repository is not in the file. Put it in `work` only after you read the step below.

## How to see the network connections the hostile code tried

The docs say there is no way to list denied connections on the Host.

- `la-boiste logs` shows only the Daemon log: provisioning, MCP servers, and one line per signature request. It does not show denied egress (`docs/cli/commands.md`, `docs/sandbox/how-to-allow-a-domain.md`: "`la-boiste logs` does not show them").
- msb keeps no record of denied requests, except a placeholder sent to a wrong host. The docs' only pointer is `msb logs <vm> --source all --debug`, which showed two WARN lines for a refused placeholder in an MCP server VM. For a `la-boiste` sandbox the docs say "Not known".
- A denied connection is a reset, not an HTTP 403. The only trace inside the sandbox is the tool's error. The hostile code controls that, so it is not evidence.

So the practical answer is:

1. Find the sandbox name msb uses. I did not run `msb list` against this environment, so I don't know it.
2. Read `msb logs <that name> --source all --debug --timestamps` and grep it. This is the documented place to look, and the docs do not say whether plain denied connections appear there.
3. To settle it, make one known denied request from a controlled shell (`la-boiste ssh`, then `curl -v https://example.com`), then search the msb log for it. If it shows, you have a record. If it does not, the docs' gap is real and there is no Host-side record of denied egress.

I have not tested steps 2 and 3, and I did not capture traffic on the Host. A packet capture would be my next step, but the docs say nothing about it.

## Exfiltration paths that remain (per the docs)

Each item cites the doc page. None is tested by me unless marked.

| # | Path | Why it remains | Status |
|---|---|---|---|
| 1 | `api.anthropic.com:443` | The only run-time host. It is class A: any account can keep data there. The hostile code can send repo content, prompts and files to it. It can also bring its own key and send data to its own account. | Class A is documented (`security-model.md#hosts-of-the-helpers...`). The "own key" case is my reading of that class. Not tested. |
| 2 | Your API key at that host | The placeholder works in HTTP headers. The hostile code cannot copy the real key, but it can use it to make any request to `api.anthropic.com` while the sandbox runs. | Documented (`secrets.md`). Not tested. |
| 3 | Header echo | If the host sends a header back, the real key reaches the sandbox. The docs give a `curl` check. | Not checked. Anthropic's behavior is not known. |
| 4 | Terminal output | Output that root in the sandbox writes comes back to the Daemon and your terminal. Escape sequences can reach your terminal. | Documented (`security-model.md`, Channels). Not tested. |
| 5 | Persistence across runs | The `claude` volume keeps settings, hooks and history after `stop`, `rebuild` and `remove`. A hostile hook can act in the next session, which has the same host. | Documented (`security-model.md`, Persistence). |
| 6 | MCP aggregator | Its URL has no authentication. The sandbox can call the `memory` tools. The `memory` server has no egress, so this is a state and injection channel, not a network exit. | Documented. The aggregator does not judge content. |
| 7 | Build-time hosts | The sandbox build list contains `github.com`, `registry.npmjs.org`, `cgr.dev` and others (`lb plan`). They are not in the run-time list. They matter only if a build runs repo code. | `plan` output (verified). Not reachable at run time per the docs. |
| 8 | Alpine mirrors and builder port | The builder adds `cdn.alpinelinux.org` on all ports and binds BuildKit to `127.0.0.1`. Build only. | Documented, not in `plan`. |

Not in the list, by the docs: registry proxy (no container engine, no `toolset.registries`), SSH agent filter (no signing key), telemetry (off by default, and never from a VM).

**Not known in the docs:** IPv6 egress on Linux, wildcard rules, private-address rules, and whether Claude Code contacts hosts outside the list. Any such attempt is denied, and that denial is the kind of event you would want to see in step 2 above.

## Verified vs assumed

**Verified by me, on this Host:**
- The file parses and passes `lb check` (7 passed, 1 warning).
- `lb plan --all`: the run-time sandbox network is `api.anthropic.com:443` only. The MCP server has no network. Build lists are as shown above.
- `msb` 0.8.5 is installed. `msb logs --help` lists `--source all` and `--debug`.

**Documented by the maintainers, not tested by me:**
- The network filter behavior (DNS, TLS, reset, no IP egress): the docs cite tests on msb 0.8.5, 2026-12-23. I did not rerun them.
- Class A and B classifications of hosts.
- A denied connection is a reset, and no Host record exists.
- A placeholder is replaced only for a host in `sendTo`.

**Assumed, no doc or test settles it:**
- Claude Code works with an API key and without `claude.ai` or `platform.claude.com`. The docs say the API key mode is "not known".
- Claude Code accepts the placeholder as a key. The docs say it may refuse a key that does not look real.
- `api.anthropic.com` does not echo the key header.
- `msb logs` shows denied egress for a `la-boiste` sandbox. The docs say "Not known".
- A `disk` volume is not a browsable folder on the Host.
- The `ANTHROPIC_API_KEY` Host variable is set when the Daemon starts.
- The hostile repository cannot leave the MicroVM. The docs assume the hypervisor holds and do not test it.

--- LOG ---

Files read:

- `repo/docs/agent-guide.md` (full)
- `repo/docs/security-model.md` (full)
- `repo/docs/configuration.md` (first 2 KB only, from a saved preview; I did not read the rest)
- `repo/docs/sandbox/how-to-work-on-an-untrusted-repository.md` (full)
- `repo/docs/sandbox/how-to-describe-the-access-of-an-environment.md` (full)
- `repo/docs/sandbox/how-to-allow-a-domain.md` (lines 131-145)
- `repo/docs/sandbox/network-reference.md` (lines 36-60, plus grep hits)
- `repo/docs/sandbox/secrets.md` (Limits and Sign-in sections, via grep)
- `repo/docs/sandbox/network.md` (grep hits)
- `repo/docs/boiste-library.md` (Forges and Harnesses sections, lines 60-135, plus grep hits)
- `repo/docs/daemon/reference.md` (lines 36-60, plus grep hits)
- `repo/docs/cli/commands.md` (grep hits for logs, plan, validation; the `logs` section at line 629)
- `repo/docs/cli/troubleshooting.md` (grep hits)
- `repo/docs/cli/host-integration.md` (grep hits)
- `repo/internal/config/boiste/mise/agentic/claude.cue` (full)
- `repo/internal/config/boiste/mise/hosts/hosts.cue` (grep hit for `claude`)
- `repo/examples/mcp-servers/Boistefile.cue` (full)
- `repo/examples/mcp-servers/memory/Dockerfile` (full)
- `repo/examples/quickstart/Boistefile.cue` (first 60 lines)
- `bin/lb` help: `--help`, `--version`, `check --help`, `plan --help`, `logs --help`, `start --help`
- `msb` help (read-only): `--version`, `--help`, `logs --help`

Not read: `internal/config/schema.cue` (the `strict` definition is only confirmed by `check` passing), the `plan` and `daemon` sources, and `docs/verification.md`.

Hesitations, guesses and corrections:

1. `strict: true`: the field table in `agent-guide.md` says "leave unset", but `how-to-work-on-an-untrusted-repository.md` step 3 says to set it. I followed the guide. `check` accepted it. The two docs disagree.
2. Secret source: I chose `env` over `file`. No key file exists, and a file source would make `check` fail until one does. This is a guess about the user's setup.
3. Closing `claude.ai:443` and `platform.claude.com:443`: a guess that API-key mode does not need them. Not tested. Docs say the API key mode is not known.
4. The `memory` MCP server: I copied the example Dockerfile instead of using a real image. It is a stand-in, not a server you have reviewed.
5. The MCP server's build list is explicit in the first draft, from the security doc's warning that an unset build list reaches the whole Internet. The four hosts are my copy of the example's list, not checked against the Dockerfile.
6. `disk` volumes instead of `dir`: a choice based on the security doc's note about Host folders. The docs do not say where a `disk` volume lives on the Host. Assumed.
7. The "1 rule" in `check`'s network line looked low to me. I confirmed it with `plan --all`: it is one run-time rule, the Claude host.
8. I ran `msb` help only. I did not run `msb list`, `msb logs` or any command that touches a VM, since the sandbox was never started.
9. The `check` warning about the unset key is expected. I did not set the variable or read any key value.
