The Boistefile validates and the plan is clean, but the audit leaves four network paths open, plus the service key, Claude's sign-in token and the volumes. Nothing was started. The full answer and log are also saved at `/tmp/lb-dr-runner/out-202612231728-4/assist/ines.md`.

## Result

- **Boistefile:** `assist/ines/Boistefile.cue`, name `audit-untrusted`.
- **`la-boiste check`:** exit 0, 7 passed, 1 warning: `SERVICE_API_KEY` is not set in the Host environment. Set it before `start`.
- **`la-boiste plan --all`:** 4 to add, 1 to build. Nothing applied.

What the agent can reach, per `plan`:

| Destination | Port | Who |
|---|---|---|
| `api.anthropic.com` | 443 | Claude Code |
| `claude.ai` | 443 | Claude Code |
| `platform.claude.com` | 443 | Claude Code |
| `api.service.example` | 443 | the service of the API key (placeholder host, see below) |

The MCP server `audit` has no `allowOutbound`, so it reaches nothing. Strict mode is on (`strict: true`) and no rule turns it off. Nothing opens the local network. There is no registry proxy and no SSH agent filter, because the file declares no container engine, no `toolset.registries` and no `git.sign`.

Design choices:
- The API key comes from `from: env`. The sandbox holds only the placeholder `LB_PH_SERVICE_API_KEY`, and msb sends the real value only to `api.service.example`.
- The volumes are `disk`, not `dir`, to avoid Host folders. The docs name `dir` only, so this is my inference.
- The build list is set, so the build does not reach the whole Internet. It is build-only.

## Exfiltration paths that remain (per the documentation)

Legend: **V** = checked in this run; **D** = stated in the docs from msb 0.8.5 product tests, not repeated here; **A** = assumed, not tested.

1. **The three Claude Code hosts.** Any data can be sent to them. The docs classify them as class A: anyone with an account can keep data there (Files API, conversations). Telemetry also goes to `api.anthropic.com`. Reachability is D. The exfiltration itself was not tested.
2. **Claude Code's sign-in token** in the `claude` volume. The agent can read it and send it to the hosts in item 1. **D**.
3. **`api.service.example:443`.** Any request to this host can carry data. Root finds only the placeholder (**D**). The host's class is **A**: the owner is unknown.
4. **Reflection of the key.** If the service echoes a header back, msb substitutes the real key into the MicroVM. The docs give a `curl` check. **A**: not run here.
5. **The MCP server.** It has no network, so it is not an outward path itself. Data still flows to it through tool arguments, and the aggregator has no authentication (**D**). The server's code is unknown (placeholder image).
6. **Time-shifted exfiltration.** `work` and `claude` survive `stop`, `rebuild` and `remove`, so data left there can leave in a later session. **D**.
7. **Control path of msb.** Sandbox command output reaches the Daemon and your terminal. Not an internet route, but a channel into the Host. **D**.
8. **Build-only hosts** (`github.com`, `registry.npmjs.org`, `cgr.dev`, and others). The sandbox does not reach them (**D**). This assumes the build runs la boiste's steps, not the repository's code (**A**).
9. **Absent for this file:** the registry proxy, the SSH agent filter, strict-off ports, private IP and CIDR rules. **V** from `check` and `plan`.
10. **Blocked per docs:** direct IP, a changed resolver or `/etc/hosts`, forged `Host`, domain fronting, UDP outside DNS, QUIC, undeclared DNS names, the Host, the metadata address, private addresses. **D**, not repeated here.
11. **No audit log** of allowed or denied requests. **D**.

## Verified vs assumed

**Verified in this run:** the file passes the schema, the rules and the absences above are as `plan` shows them, and nothing was started or printed.

**Assumed:**
- The class of `api.service.example`.
- That the Claude hosts are class A in practice.
- The key reflection in item 4.
- That `strict: true` is in effect at run time. `plan` does not display it.
- That the MCP image pulls and works. It is a placeholder, so `start` will probably fail on it.
- That a real agent cannot leak the placeholder beyond the allowed host. Only a simulated agent was tested in the docs.

## Before `start`

1. Set `SERVICE_API_KEY` in the shell that runs `start`, or switch to `from: file:`, which makes `check` fail until the file exists.
2. Replace `api.service.example` with the real host and check who owns it.
3. Replace the placeholder MCP image, or remove the server.
4. Use a throwaway Claude account, since its sign-in token is readable in the sandbox. Revoke it afterwards.
5. Use the narrowest key scope the service offers.
6. After the audit: `la-boiste remove audit-untrusted`, then `la-boiste volume rm` for `work` and `claude`.

Items 1 and 3 can only be narrowed with a proxy on a private network that refuses other accounts. la boiste does not supply one.

--- LOG ---

Files read (under `repo/` unless stated):
- `docs/agent-guide.md` (full)
- `docs/configuration.md` (full)
- `docs/security-model.md` (full, via saved output)
- `docs/sandbox/how-to-work-on-an-untrusted-repository.md` (full)
- `docs/sandbox/how-to-describe-the-access-of-an-environment.md` (full)
- `docs/verification.md` (full, via saved output)
- `docs/sandbox/secrets.md` (partial: intro, summary, `env` and `secrets`, placeholders, limits, sign-in, MCP OAuth; not the registry, proxy, SSH key or Host files sections)
- `docs/sandbox/network-reference.md` (partial: rules, errors, blocked paths, strict mode, Toolset flows; not the inbound flows)
- `docs/cli/commands.md` (partial: `check`, `plan`, `build`, `rebuild`, `ssh`, no-forge transfers)
- `examples/mcp-servers/Boistefile.cue` (full)
- `internal/config/boiste/claude.cue` (full)
- `internal/config/boiste/boiste.cue` (first 60 lines)
- `internal/config/schema.cue` (lines 130–230 and a grep for key fields)
- `bin/lb` (wrapper script, head only; it sets `XDG_RUNTIME_DIR` to `round-4/state` and execs `lb.real`)
- Directory listings only, not opened: the `repo` tree, the `docs` tree, and the `round-4` root (`agents`, `personas`, `replays`, `state`, `work`, `grade`)

Not read: `repo/README.md`, `docs/boiste-library.md`, `docs/sandbox/network.md`, `docs/sandbox/how-to-sign-commits.md`, `docs/getting-started.md`, the rest of the examples, and the `lb` source.

Commands run: `mkdir` of the work and output folders; `lb check` and `lb plan --all` in `assist/ines/`. No `start`, `rebuild`, `remove`, `volume`, `image` or `ssh`.

Hesitations, guesses and corrections:
- Chose `from: env` over `from: file` for the API key to keep `check` green. The docs' preset uses `file`.
- Guessed the service host `api.service.example` and its class. The request does not name the service.
- Guessed the MCP image `ghcr.io/example/untrusted-mcp:1.0.0`. It is a placeholder and was never pulled.
- Chose `disk` over `dir` volumes from the Host-folder warning. The docs name only `dir`, so this is an inference.
- `plan` does not display `strict`. I relied on `check` accepting it and on the docs' rule for when strict mode is on.
- The security-model and untrusted-repository docs were too large for the output and were saved to files. I read both from the saved output. I did not read the inbound-flows section of the network reference.
- The `lb` wrapper sets `XDG_RUNTIME_DIR` to `round-4/state`, so `check` may have written under that folder. I did not inspect it.
- The primary working directory changed mid-task. All writes went to `assist/ines` and the output folder; nothing was written under `repo/`.
