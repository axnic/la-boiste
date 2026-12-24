# Audit of an untrusted repo in la boiste

## 1. Boistefile

File: `assist/ines/Boistefile.cue` (name `untrusted-audit`).

- `la-boiste check`: 7 passed, 1 warning, "untrusted-audit can start". The warning: `LB_ANTHROPIC_API_KEY` is not set on the Host yet.
- `la-boiste plan --all`: 4 to add, 2 to build. Nothing was started.

What the file does:

| Item | Setting |
|---|---|
| Agent | Claude Code, managed image, `claude` volume on disk |
| Sandbox egress | `api.anthropic.com:443` only. `claude.ai` and `platform.claude.com` closed with `false`. |
| Strict mode | On (`strict: true`). Every rule is on 443, so strict stays on. |
| Secret | `ANTHROPIC_API_KEY` from the Host env `LB_ANTHROPIC_API_KEY`, `sendTo: api.anthropic.com`. The sandbox holds `LB_PH_ANTHROPIC_API_KEY` only. |
| MCP server | One `memory` server, built from `./memory/Dockerfile`. No `allowOutbound`, no `secrets`. Build list: npm and Docker Hub, for the image build only. |
| Volumes | `work` (4G) and `claude` (2G), both `disk`. No folder of the Host is mounted. |
| Registry proxy | Off: no `containerEngine`, no `toolset.registries`. |
| Mounts of Host files | None. |

A previous draft was in this folder (GitHub MCP server with a token, `dir` volumes). I kept it as `Boistefile.cue.prior` and replaced it. The GitHub server opens `api.github.com`, an account-agnostic host, so it went against the minimal-network brief.

## 2. Seeing the network connections the hostile code tried

The documentation says you cannot see them afterwards.

- msb keeps no record of denied requests on the Host. `la-boiste logs` shows only the Daemon log, which has no network lines. The security model lists "No audit log" as a known limit.
- A denied connection is a reset, or the name does not resolve (`Could not resolve host`, curl exit 6). The client sees the error. The only trace is in the sandbox output, which the hostile code controls.

What you can do:

- Before the run, confirm the allow list from inside the sandbox: `la-boiste ssh`, then `curl -v` to the allowed host and to an undeclared host. This tests your rules; it does not show what the hostile code did.
- During the run, the agent's own output is the only live view. `la-boiste logs -f` will not show network requests.
- After the run, there is nothing to read. The short allow list is the record: one host, which can accept data.
- Unverified lead: msb keeps its own state in `~/.microsandbox`. The docs say msb logs exist and show variable names only, but they do not document a denied-request record. Not checked.

## 3. Exfiltration paths that remain (per the docs)

| Path | Why it stays open | Status |
|---|---|---|
| `api.anthropic.com:443` | It is the agent's only host. Class A: any account can keep data there, and the docs say so. A hostile agent can send your code in prompts or the Files API. | Open by design. Confirmed in `plan`. The data flow itself was not tested. |
| Use of `ANTHROPIC_API_KEY` at that host | The sandbox cannot read the key, but it can send requests with it to `api.anthropic.com`, acting on your account. | Documented (tested with a simulated agent). Not tested with Claude Code in API key mode. |
| Reflection of the key | If `api.anthropic.com` echoed the header back, the real key would reach the sandbox. | Not known. |
| Sign-in token of Claude Code | The docs say a token in the `claude` volume is readable. With an API key it should not exist. | Not verified. |
| Registry proxy | Off by configuration. | Per docs and config. `plan` does not show it. |
| MCP aggregator | Open to every process in the sandbox, with no authentication. The memory server has no egress, so it is not an outward path. | Per docs. |
| SSH agent filter | Off: no `git.sign`. | Per docs and config. |
| msb control path | Commands go in, output comes back. Not an outward path. | Per docs. |
| Builder | Build only. The build list includes `github.com`, `cgr.dev`, `registry.npmjs.org`, and the Alpine mirrors on all ports (the Alpine mirrors are not in `plan`). The sandbox does not use this path at run time. | Per docs. |
| Telemetry | Off by default. The Boistefile cannot turn it on. | Per docs. |
| DNS | Declared names only. Undeclared and random subdomains are not forwarded. | Per docs, tested on the sandbox image. |
| Direct IP, changed resolver, `/etc/hosts`, UDP, QUIC | Blocked with strict mode on. | Tested once with a prototype, not with la boiste. |

## 4. Verified vs assumed

Verified by me:

- The file validates (`check`). The allow list (`plan`) is `api.anthropic.com:443` only. The MCP server has no network. One secret, and it has one `sendTo` host.
- Config: no registry proxy, no SSH agent filter, no Host folder mount.

Verified by the docs (msb 0.8.5, Apple Silicon, not re-run by me):

- Deny by default; denied connections are reset or unresolved; no record on the Host.
- Secret placeholders are substituted in HTTP headers only, for declared hosts only.

Assumed or not known:

- Claude Code works with an API key while `claude.ai` and `platform.claude.com` are closed. The docs say "API key mode with api.anthropic.com only: not known", and the first-run check tests `platform.claude.com`.
- The placeholder works with Claude Code's API key handling.
- Reflection of the key by `api.anthropic.com`.
- The blocked paths were tested with a prototype, not with la boiste.
- Nothing was run in a VM. I did not run `start`.

Before `start`, the user needs to set `LB_ANTHROPIC_API_KEY` in the Host shell (never paste the value into chat). Then `cd assist/ines && la-boiste start` in a separate terminal.

--- LOG ---

Files read:

- `repo/docs/agent-guide.md` (full)
- `repo/docs/configuration.md` (first 2 KB preview only)
- `repo/docs/security-model.md` (most of it, via headings, grep and extracts up to the channels table; not the "See also" tail)
- `repo/docs/sandbox/how-to-work-on-an-untrusted-repository.md` (full)
- `repo/docs/sandbox/how-to-allow-a-domain.md` (full)
- `repo/docs/sandbox/how-to-describe-the-access-of-an-environment.md` (full)
- `repo/docs/sandbox/secrets.md` (full)
- `repo/docs/sandbox/network-reference.md` (about lines 1–140; the strict-mode test table partly; not the rest)
- `repo/docs/getting-started.md` (step 2 section)
- `repo/docs/cli/commands.md` (grep excerpts; check, start, validation and "files in and out" sections)
- `repo/docs/cli/troubleshooting.md`, `repo/docs/daemon/reference.md`, `repo/docs/sandbox/network.md`, `repo/docs/verification.md`, `repo/docs/cli/host-integration.md`, `repo/docs/cli/how-to-observe-with-opentelemetry.md` (grep only)
- `repo/README.md` ("What stays open" section)
- `repo/examples/mcp-servers/Boistefile.cue` (full)
- `repo/examples/mcp-servers/memory/Dockerfile` (full; copied to `assist/ines/memory/Dockerfile`)
- `bin/lb` `--help`, `check --help`, `plan --help`, `logs --help`
- `assist/ines/Boistefile.cue` (pre-existing draft, read before replacing)
- Not read: `internal/config/schema.cue`. Field names come from the docs and from `check`.

Hesitations, guesses and corrections:

- Found a pre-existing `Boistefile.cue` in the folder that I did not write. I backed it up as `Boistefile.cue.prior` and replaced it.
- Guessed the service: used `ANTHROPIC_API_KEY` for Claude Code. The brief did not name the service.
- Guessed the MCP server: the memory server from the repo example, in place of the prior draft's GitHub server.
- Guessed the closure of `claude.ai` and `platform.claude.com`: the docs leave API key mode with `api.anthropic.com` only as "not known".
- Corrected the volumes: `dir` changed to `disk`, to avoid a folder of the Host the agent can write into.
- Path conflict: the brief named a `tmp.NmZgDldkKH` path, but the operator rules limit writes to `round-2/assist/ines/`. I wrote here instead and returned the full text in the final message.
- Did not read `schema.cue`, the full `network-reference.md`, or the OpenTelemetry doc. Some claims rest on the grep excerpts alone.
- Assumed the MCP `strict: true` field is valid. The prior draft used it and `check` accepted it.
