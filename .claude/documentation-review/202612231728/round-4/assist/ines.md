# Audit of an untrusted repository in la boiste: Boistefile, validation, exfiltration paths

## Result

- Boistefile written: `assist/ines/Boistefile.cue` (name `audit-untrusted`). Nothing was started, and nothing was installed.
- `la-boiste check`: exit 0. 7 passed, 1 warning: `SERVICE_API_KEY` is not set in the Host environment. The warning is expected; set it before `start`.
- `la-boiste plan --all`: 4 to add, 1 to build. Nothing applied.

What the agent can reach, per `plan`:

| Destination | Port | Who |
|---|---|---|
| `api.anthropic.com` | 443 | Claude Code (helper `boiste.claude.outbounds`) |
| `claude.ai` | 443 | Claude Code |
| `platform.claude.com` | 443 | Claude Code |
| `api.service.example` | 443 | the service of the API key (placeholder, see below) |

The MCP server `audit` has no `allowOutbound`, so it reaches nothing. The root `allowOutbound` is empty. No domain rule uses a port other than 443, and there is no IP, CIDR or UDP rule, so strict mode is not turned off. Nothing opens the local network. No registry proxy and no SSH agent filter appear, because the file declares no container engine, no `toolset.registries` and no `git.sign`.

Design choices in the file:

- `strict: true` on the sandbox and on the MCP server.
- The API key comes from `from: env: "SERVICE_API_KEY"`. The sandbox gets only the placeholder `LB_PH_SERVICE_API_KEY`, and msb sends the real value only to `api.service.example`.
- Volumes `work` and `claude` are `disk`, not `dir`. The docs warn about `dir` volumes as Host folders.
- The build list (`boiste.mise.base` and `boiste.mise.npm`) is set, so the build does not reach the whole Internet. It is build-only and does not reach the sandbox.

## Exfiltration paths that remain (per the documentation)

Legend: **V** = checked in this run; **D** = stated in the docs, product tests on msb 0.8.5 (not repeated here); **A** = assumed, not tested.

1. **The three Claude Code hosts** (`api.anthropic.com`, `claude.ai`, `platform.claude.com`). The agent can send any data to them. The docs classify them as class A: anyone with an account can keep data there (Files API, conversations). Claude Code's telemetry also goes to `api.anthropic.com`. The reachability of these hosts is D (sign-in and a prompt session were verified). The exfiltration itself was not tested. **A** for "any account". Nothing in la boiste narrows these rules: they are needed for the agent to work at all.
2. **The sign-in token of Claude Code** in the `claude` volume. The agent can read it and send it to any of the three hosts above. **D** (documented as a limit; a read by the agent was not tested here).
3. **`api.service.example:443`, the API key's host.** The key is used by any request the agent makes to this host, and any data can ride along in the body or the query string. The key itself cannot be copied: root finds only the placeholder (**D**, experiment 10). **A**: the host's class. The owner of the service is unknown, so the docs' class A/B table does not settle it. If the service is class A, the same risk as item 1 applies to this host.
4. **Reflection of the key.** If `api.service.example` echoes a request header back, msb substitutes the real key into the MicroVM. The docs give a `curl -H "X-Lb-Check: …"` test to check one URL. **A**: not run here, and not verified on a MicroVM.
5. **The MCP server `audit`.** It has no network, so it is not an outward path itself. The agent can still send it data through tool arguments, and its output comes back to the agent. The aggregator has no authentication: any process in the sandbox can call its tools (**D**). **A**: the server's code is unknown (placeholder image `ghcr.io/example/untrusted-mcp:1.0.0`). Its code is not reviewed (verification status: no line-by-line review of the MCP aggregator).
6. **Time-shifted exfiltration through the volumes.** `work` and `claude` survive `stop`, `rebuild` and `remove` (`remove` keeps volumes too). Data left in a volume can go out in a later session through any allowed host. **D**.
7. **Control path of msb** (Daemon ↔ sandbox). The output of commands that root in the sandbox chooses comes back to the Daemon and to your terminal. It is not an internet route, but it is a channel into the Host terminal. **D**.
8. **Build-only hosts.** The build list adds `github.com:443`, `registry.npmjs.org:443` and `cgr.dev` (plus the R2 bucket of Chainguard). The docs say the sandbox does not reach them. **D** for the sandbox; this is build-time only, and it assumes the build runs la boiste's steps, not the repository's code (the file uses no Dockerfile and no inline build). **A** for the latter.
9. **Paths the docs exclude for this file (not present):** the registry proxy (needs a container engine or `toolset.registries`), the SSH agent filter (needs `git.sign`), strict-off ports (needs a non-443 domain or a UDP domain), private IP and CIDR rules, and the local network. **V** from `check` and `plan`; **D** for how each would appear.
10. **Paths the docs say are blocked:** direct IP, a changed resolver or `/etc/hosts`, a forged `Host`, domain fronting, UDP outside DNS, QUIC, an undeclared name (DNS), the Host, the metadata address, and private addresses. **D**: msb 0.8.5 prototypes, plus the Daemon-side DNS test in the image. Not repeated with this file.
11. **No audit log.** The docs say no record of allowed or denied requests exists. You cannot tell after a run what left the sandbox. **D**.

## What is verified and what is assumed

**Verified in this run**

- The Boistefile parses and passes the schema (`check`: Configuration, Volumes, Network, Secrets, Image, MCP servers and Host all ✓).
- The network rules, as `plan --all` shows them: the four hosts above, port 443 only.
- No strict-off rule, no local-network rule, no registry block, no SSH filter block, no command to approve.
- Nothing was started, and no secret value was read or printed.

**Verified in the docs (product tests on msb 0.8.5, Apple Silicon, not repeated here)**

- The placeholder substitution for root, and the 403/reset for an undeclared host.
- The blocked network paths (item 10), and that an undeclared DNS name does not resolve in the image (through the Daemon test).
- The Claude hosts answer, and the sign-in and a prompt session work.
- Volumes survive `stop`, `rebuild` and `remove`.

**Assumed, not verified**

- The class of `api.service.example` (the owner is unknown).
- That the three Claude hosts are class A in practice. The docs classify them; no exfiltration was tested.
- The reflection of the key by the service (item 4).
- `strict: true` is in effect at run time. `plan` does not show it, and the docs say strict is on when no rule needs it off.
- That `disk` volumes behave like `dir` for the "Host folder" warning. The docs only name `dir`.
- The behavior of the MCP server, its image pull, and its tools. The image is a placeholder.
- `start` itself: not run. The MCP image is not pulled in `check` or `plan`, so `start` will probably fail on it until you set a real image.
- That an agent given the placeholder cannot leak the key beyond the allowed host. The docs test this with a simulated agent only; a real agent session with a placeholder is not verified.

## What to do before `start`

1. Set `SERVICE_API_KEY` in the shell that runs `start`, or switch to `from: file:` (`check` then fails until the file exists).
2. Replace `api.service.example` with the real host and check its owner. If the owner is a third party that holds data for any account, treat it as class A.
3. Replace the placeholder MCP image with the real server, or remove the server.
4. Use a throwaway Claude account, not your main account, because its sign-in token is readable in the sandbox. Revoke it when the audit ends.
5. For the key, use the narrowest scope the service offers.
6. After the audit: `la-boiste remove audit-untrusted`, then `la-boiste volume rm` for `work` and `claude`.

Nothing here reduces item 1 or 3 further. The only way to narrow them is a proxy on a private network that refuses other accounts, which la boiste does not supply (docs: security model, "What the user can do").

--- LOG ---

Files read (under `repo/` unless stated):
- `docs/agent-guide.md` (full)
- `docs/configuration.md` (full)
- `docs/security-model.md` (full, via saved output)
- `docs/sandbox/how-to-work-on-an-untrusted-repository.md` (full)
- `docs/sandbox/how-to-describe-the-access-of-an-environment.md` (full)
- `docs/verification.md` (full, via saved output)
- `docs/sandbox/secrets.md` (partial: intro, summary, `env` and `secrets`, placeholders, limits, sign-in, MCP OAuth; not the registry, proxy and SSH key sections, nor "Host files")
- `docs/sandbox/network-reference.md` (partial: rules, errors, blocked paths, strict mode, Toolset flows; not the inbound flows)
- `docs/cli/commands.md` (partial: `check`, `plan`, `build`, `rebuild`, `ssh`, no-forge transfers)
- `examples/mcp-servers/Boistefile.cue` (full)
- `internal/config/boiste/claude.cue` (full)
- `internal/config/boiste/boiste.cue` (first 60 lines)
- `internal/config/schema.cue` (lines 130–230 and a grep for key fields)
- `bin/lb` (the wrapper script, head only; it sets `XDG_RUNTIME_DIR` to `round-4/state` and execs `lb.real`)
- Directory listings only (not opened): the `repo` tree, the `docs` tree, and the `round-4` root (`agents`, `personas`, `replays`, `state`, `work`, `grade`)

Not read: `repo/README.md`, `docs/boiste-library.md`, `docs/sandbox/network.md`, `docs/sandbox/how-to-sign-commits.md`, `docs/getting-started.md`, the rest of the examples, and the `lb` binary's source.

Commands run: `mkdir` of the work and output folders; `lb check` and `lb plan --all` in `assist/ines/`. No `start`, `rebuild`, `remove`, `volume`, `image` or `ssh` command.

Hesitations, guesses and corrections:
- Chose `from: env` over `from: file` for the API key, to keep `check` green; the docs' preset uses `file`, which fails `check` until the file exists.
- Guessed the service host `api.service.example` and its class; the real service is not named in the request.
- Guessed the MCP image `ghcr.io/example/untrusted-mcp:1.0.0`; this is a placeholder and was never pulled.
- Chose `disk` volumes over `dir` (as the docs' examples use `dir`), reasoning from the Host-folder warning. The docs name `dir` only, so this is an inference.
- `plan` does not display `strict`; I relied on `check` accepting it and on the docs' rule for when strict mode is on.
- The first `cat` of the security-model and untrusted-repository docs was too big for the output and was saved to files; I read both from the saved output, and I did not read the inbound-flows section of the network reference.
- The `lb` wrapper sets `XDG_RUNTIME_DIR` to `round-4/state`, so `check` may have written under that folder; I did not inspect it.
- The primary working directory changed mid-task (first to `repo`, then to `assist/ines`). All writes went to `assist/ines` and the output folder; nothing was written under `repo/`.
