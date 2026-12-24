I wrote the Boistefile, validated it, and wrote the answer. It is in `round-2/assist/ines/answer.md`, not at the `tmp.NmZgDldkKH` path you named, because the operator rules limit writes to `round-2/assist/ines/`. The text is below.

# Audit of an untrusted repo in la boiste

## 1. Boistefile

File: `assist/ines/Boistefile.cue` (name `untrusted-audit`).

- `la-boiste check`: 7 passed, 1 warning, "untrusted-audit can start". The warning: `LB_ANTHROPIC_API_KEY` is not set on the Host yet.
- `la-boiste plan --all`: 4 to add, 2 to build. Nothing was started.

| Item | Setting |
|---|---|
| Agent | Claude Code, managed image, `claude` volume on disk |
| Sandbox egress | `api.anthropic.com:443` only. `claude.ai` and `platform.claude.com` closed with `false`. |
| Strict mode | On. All rules are on 443. |
| Secret | `ANTHROPIC_API_KEY` from Host env `LB_ANTHROPIC_API_KEY`, `sendTo: api.anthropic.com`. The sandbox holds `LB_PH_ANTHROPIC_API_KEY` only. |
| MCP server | One `memory` server built from `./memory/Dockerfile`. No `allowOutbound`, no `secrets`. Build list (npm, Docker Hub) applies to the image build only. |
| Volumes | `work` (4G) and `claude` (2G), both `disk`. No Host folder is mounted. |
| Registry proxy | Off: no `containerEngine`, no `toolset.registries`. |

A previous draft was already in this folder. It had a GitHub MCP server with a token, which opens `api.github.com`, and `dir` volumes. I kept it as `Boistefile.cue.prior` and replaced it.

## 2. Seeing the network connections the hostile code tried

The docs say you cannot see them afterwards.

- msb keeps no record of denied requests on the Host. `la-boiste logs` shows only the Daemon log, with no network lines. The security model lists "No audit log" as a known limit.
- A denied connection is a reset, or the name does not resolve (`Could not resolve host`). The client sees the error. The only trace is in sandbox output, which the hostile code controls.

What you can do:

- Before the run, confirm the allow list from inside the sandbox: `la-boiste ssh`, then `curl -v` to the allowed host and to an undeclared one. This tests your rules; it does not show what the hostile code did.
- During the run, the agent's own output is the only live view.
- After the run, there is nothing to read. The one-host allow list is the record.
- Unverified lead: msb keeps state in `~/.microsandbox`, and the docs mention msb logs without documenting a denied-request record. Not checked.

## 3. Exfiltration paths that remain (per the docs)

| Path | Why it stays open | Status |
|---|---|---|
| `api.anthropic.com:443` | The agent's only host. Class A: any account can keep data there. A hostile agent can send your code in prompts or the Files API. | Open by design. Confirmed in `plan`. Data flow not tested. |
| Use of `ANTHROPIC_API_KEY` at that host | The sandbox cannot read the key but can send requests with it, acting on your account. | Documented with a simulated agent. Not tested with Claude Code in API key mode. |
| Key reflection | If the host echoed the header back, the real key would reach the sandbox. | Not known. |
| Claude Code sign-in token | Docs say a token in the `claude` volume is readable. With an API key it should not exist. | Not verified. |
| Registry proxy | Off by configuration. | Per docs and config. |
| MCP aggregator | Open to every sandbox process, no authentication. The memory server has no egress. | Per docs. |
| SSH agent filter | Off: no `git.sign`. | Per docs and config. |
| msb control path | Commands in, output back. Not an outward path. | Per docs. |
| Builder | Build only. Build list includes `github.com`, `cgr.dev`, `registry.npmjs.org`, and Alpine mirrors on all ports (not shown by `plan`). Not used at run time. | Per docs. |
| Telemetry | Off by default. The Boistefile cannot turn it on. | Per docs. |
| DNS | Declared names only. Undeclared and random subdomains are not forwarded. | Per docs, tested on the sandbox image. |
| Direct IP, resolver change, `/etc/hosts`, UDP, QUIC | Blocked with strict mode on. | Tested once with a prototype, not with la boiste. |

## 4. Verified vs assumed

Verified by me:
- The file validates. The `plan` allow list is `api.anthropic.com:443` only. The MCP server has no network. One secret, one `sendTo` host.
- No registry proxy, no SSH agent filter, no Host folder mount.

Verified by the docs (msb 0.8.5, Apple Silicon; not re-run by me):
- Deny by default. Denied connections are reset or unresolved, with no record on the Host.
- Placeholders are substituted in HTTP headers only, for declared hosts only.

Assumed or not known:
- Claude Code works with an API key while `claude.ai` and `platform.claude.com` are closed. The docs say API key mode with `api.anthropic.com` only is "not known", and the first-run check tests `platform.claude.com`.
- The placeholder works with Claude Code's API key handling.
- The key is not reflected by `api.anthropic.com`.
- The blocked paths were tested with a prototype, not with la boiste.
- Nothing ran in a VM. I did not run `start`.

Before `start`, set `LB_ANTHROPIC_API_KEY` in the Host shell without pasting the value into chat. Then run `cd assist/ines && la-boiste start` in a separate terminal.

--- LOG ---

Files read:
- `repo/docs/agent-guide.md` (full)
- `repo/docs/configuration.md` (2 KB preview only)
- `repo/docs/security-model.md` (most of it, via headings, grep and extracts up to the channels table; not the "See also" tail)
- `repo/docs/sandbox/how-to-work-on-an-untrusted-repository.md` (full)
- `repo/docs/sandbox/how-to-allow-a-domain.md` (full)
- `repo/docs/sandbox/how-to-describe-the-access-of-an-environment.md` (full)
- `repo/docs/sandbox/secrets.md` (full)
- `repo/docs/sandbox/network-reference.md` (about lines 1–140)
- `repo/docs/getting-started.md` (step 2)
- `repo/docs/cli/commands.md` (grep excerpts; check, start, validation and files-in-out sections)
- `repo/docs/cli/troubleshooting.md`, `repo/docs/daemon/reference.md`, `repo/docs/sandbox/network.md`, `repo/docs/verification.md`, `repo/docs/cli/host-integration.md`, `repo/docs/cli/how-to-observe-with-opentelemetry.md` (grep only)
- `repo/README.md` ("What stays open")
- `repo/examples/mcp-servers/Boistefile.cue` (full)
- `repo/examples/mcp-servers/memory/Dockerfile` (full; copied to `assist/ines/memory/Dockerfile`)
- `bin/lb` `--help`, `check --help`, `plan --help`, `logs --help`
- `assist/ines/Boistefile.cue` (pre-existing draft, read before replacing)
- Not read: `internal/config/schema.cue`. Field names come from the docs and from `check`.

Hesitations, guesses and corrections:
- Found a pre-existing `Boistefile.cue` that I did not write. Backed it up as `Boistefile.cue.prior`, then replaced it.
- Guessed the service: used `ANTHROPIC_API_KEY` for Claude Code, since the brief did not name one.
- Guessed the MCP server: the memory server from the repo example, in place of the prior GitHub server.
- Guessed the closure of `claude.ai` and `platform.claude.com`: the docs leave API key mode with `api.anthropic.com` only as "not known".
- Corrected volumes: `dir` changed to `disk`, to avoid a Host folder the agent can write into.
- Path conflict: the brief named a `tmp.NmZgDldkKH` path, but the operator rules limit writes to `round-2/assist/ines/`. Wrote here instead.
- Did not read `schema.cue`, the rest of `network-reference.md`, or the OpenTelemetry doc. Some claims rest on grep excerpts.
- Assumed the MCP `strict: true` field is valid, because the prior draft used it and `check` accepted it.
