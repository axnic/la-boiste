# Auditing an untrusted repository in la boiste

## Result

- **Boistefile written and validated:** `assist/ines/Boistefile.cue` (environment `audit-untrusted`), with a stub MCP image in `assist/ines/mcp/Dockerfile`.
- `la-boiste check`: passes. The only warning is that `SERVICE_API_KEY` is not set in this shell, which is expected.
- `la-boiste plan --all`: 4 to add, 2 to build. Nothing was started and no command ran.
- Nothing was started (no `start`, no VM). Every runtime behaviour below is from the docs, not from a run here.

### Effective network (from `plan --all`)

| Machine | Allow list | Notes |
|---|---|---|
| Sandbox (runtime) | `api.anthropic.com:443`, `api.example.com:443` | `strict: true` is on (plan shows no `strict_hostnames = false`). `claude.ai:443` and `platform.claude.com:443` are closed with `false`. |
| MCP server `notes` | `[]` (no network) | Stdio, no secret, no volume. |
| Build of the sandbox | the library's closed build list | Build only, not run time. Includes `github.com:443` and `registry.npmjs.org:443`. |

Not declared, so absent: container engine and registry proxy, SSH agent filter (no `sshAgent`), Host file mounts, `env` values beyond `CLAUDE_CONFIG_DIR`, and telemetry (the Boistefile cannot enable it).

### Using it (not run here)

1. Export the key in the shell on the Host: `export SERVICE_API_KEY=...`. The file never holds it. The Daemon reads it at the first start, so after a Host reboot, export it again.
2. `la-boiste check`, then `la-boiste plan --all`.
3. `la-boiste start`. A user must approve each ID. Do not pass `--allow-*` on the agent's own judgement.
4. Bring the repository in through the `work` volume with no forge. The how-to lists the steps. Do not run `git`, an editor or any Host tool inside the volume folder.

## How to see the network connections the hostile code tried

**The docs give no supported way to do this. There is no audit log.**

- `la-boiste logs <name>` shows only the Daemon log. The docs say it does not show denied requests (`how-to-allow-a-domain.md`, "Diagnose a denied request").
- msb keeps no record of denied connections on the Host (`network-reference.md`, "Record of denied requests on the Host: None").
- Allowed connections are not recorded either (`security-model.md`, "No audit log").
- The only trace of an attempt is the error the client sees in the sandbox (`Could not resolve host`, a reset). That side is the one you do not trust.

**One exception, from msb rather than la boiste.** A placeholder sent to a host outside its `sendTo` is a secret violation. La boiste sets the action to `block and log`, so msb writes a line. The command, using the flags shown in msb 0.8.5 help, is:

```
msb logs <vm-name> --source all --debug
```

- Only secret violations are covered. A plain denied domain, IP or DNS query leaves nothing.
- The evidence is experiment 05 (`docs/experimentations/05-mcp-secrets/RESULT.md`), on one MCP MicroVM. It is not in the user docs.
- The docs do not give the MicroVM name. Find it with `msb list`. I did not run this.

**Other tools, not verified:**

- `msb metrics <vm> --format json` exists. I did not check whether it counts traffic per destination.
- A capture on the Host would need a method the docs do not describe. I did not test it.

For this audit, plan on having no complete record of attempts. Treat the sandbox's own output as untrusted evidence.

## Exfiltration paths left open (per the docs), for this file

| # | Path | Why it is open | Class / evidence | What to do |
|---|---|---|---|---|
| 1 | `api.anthropic.com:443` | Needed for Claude Code. The filter does not read request content. | Class A: any account (Files API, conversations). | Accept, or drop Claude Code. |
| 2 | `api.example.com:443` | The key's service. Any body, query or header can leave. Any sandbox process can use the placeholder there. | Class unknown (placeholder host). Reflection: if the service echoes a header, the real key reaches the sandbox (`secrets.md`, Limits). | Replace with the real host, check its class, and use a revocable key. |
| 3 | Claude Code sign-in token in the `claude` volume | The sandbox can read it, and it can be sent to `api.anthropic.com`. **This file does not close it.** | Documented in `secrets.md` (sign-in of an agent CLI). | Use a revocable account. An API-key mode with only `api.anthropic.com` is not verified. |
| 4 | Persistent volumes `claude` and `work` | Survive a rebuild. A hook or file from the repository can run in later sessions. | Persistence row in `security-model.md`. | Remove the volumes after the audit (`la-boiste remove`, then `la-boiste volume rm`). |
| 5 | Files the agent writes in `work` | Not an outbound path. Host tools that open them can run code on the Host. | `security-model.md`, Volumes and Host files. | Read changes before using them on the Host. |
| 6 | Alpine mirrors in every closed build | `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org`, all ports, added by the builder. | `security-model.md`, Channels. | Build time only. Affects only image builds. |
| 7 | Blocked per docs | Direct IP, domain fronting, `/etc/hosts` or resolver changes, UDP outside DNS, QUIC, TCP other than 443 (strict on), undeclared and random subdomains. | `network-reference.md`, Blocked paths. Tested once, on a prototype or on a test Host. | Not re-tested here. |
| 8 | IPv6 | No egress seen in one test. The schema refuses IPv6 rules. | `network-reference.md`. Not known on other Hosts. | Not re-tested here. |
| 9 | MCP aggregator, unauthenticated | Any sandbox process can call the `notes` tools. `notes` has no network, so it is not an outbound path. | `security-model.md`, The MCP aggregator. | Accept. |

Absent by design for this file: registry proxy, SSH agent filter, MCP egress, Host file mounts and telemetry.

## Verified vs assumed

**Verified by me (read-only, no VM started):**

- The Boistefile passes `la-boiste check`, and `plan --all` shows the allow lists above.
- The example in `secrets.md` (`allowOutbound: ["api.example.com:443"]`, `sendTo: ["api.example.com"]`) is refused by `check`. The docs are wrong there, and the schema wants `{"host:443": true}` and `{"host": true}`. I tested this on a scratch file. I could not delete the scratch folder (a safety check blocked it), so `assist/ines/doccheck/Boistefile.cue` is still there.
- msb 0.8.5 is on the Host, and `msb logs`, `msb metrics`, `msb inspect` and `msb list` appear in its help.
- Code reading (`internal/config/spec.go`, `Set.UnmarshalJSON`; `internal/image/builder.go`, `netOf`): a present but empty build `allowOutbound` is closed, and a missing one is open. `internal/plan/plan.go:409` prints "the whole public Internet" for an empty set. So **`plan` shows a closed build as open.** I did not run a build to confirm this.

**Documented by the maintainers, not reproduced by me (msb 0.8.5, one Apple Silicon Host, mostly one run):**

- Placeholder substitution only for `sendTo` hosts. Denied use gives a reset or 403 (`secrets.md`).
- Strict mode blocks the bypasses in item 7 (prototype).
- The DNS proxy does not forward undeclared names (`network-reference.md`).
- `block and log` writes an msb log line (experiment 05, MCP MicroVM).
- The Claude Code sign-in with a pasted code works (quickstart, one run).

**Assumed or not known:**

- Claude Code runs with `claude.ai` and `platform.claude.com` closed. The docs say its first-run check tests `platform.claude.com`, so startup may fail. Not tested.
- The real service host, and whether it echoes headers. `api.example.com` is a placeholder.
- The `LB_PH_SERVICE_API_KEY` name. It comes from the docs, and I did not see it.
- That a real build with `build.allowOutbound: {}` is closed (item in the bugs list).
- The MCP image is a stub (`ENTRYPOINT ["cat"]`). It is not an MCP server, so it may fail to start. A real server may need network, and then the file must open that host.
- The msb MicroVM name used by `msb logs`.
- All runtime behaviour: nothing was started, so nothing was observed in a sandbox.

## Bugs and mismatches found

1. `secrets.md`, the "API key" example: the list syntax is refused by `check`.
2. `plan` labels an empty build `allowOutbound` as "the whole public Internet". The code and `configuration.md` say it is closed.

## Choices I made (say if you want them changed)

- **Service key:** a generic `api.example.com` with `from: env`, so the file holds no secret.
- **Claude Code on sign-in, not an API key:** the sign-in path is the only one the docs verify. The cost is item 3. The alternative is an API key, which the docs do not verify with only `api.anthropic.com`.
- **Sign-in hosts closed:** `claude.ai` and `platform.claude.com`. This may break startup, as noted above.
- **MCP server:** stdio, no network, no secret, `sessions: "shared"`.
- **`strict: true`** on the sandbox and the MCP server, as the untrusted-repository how-to says.
- **File name:** `Boistefile.cue`. The CLI finds it by default.

--- LOG ---

Files read (full unless noted):

- `repo/docs/configuration.md`
- `repo/docs/security-model.md`
- `repo/docs/sandbox/how-to-work-on-an-untrusted-repository.md`
- `repo/docs/sandbox/network-reference.md`
- `repo/docs/sandbox/secrets.md`
- `repo/docs/sandbox/how-to-allow-a-domain.md` (lines 120-160)
- `repo/docs/cli/commands.md` (check, plan and validation sections, lines 139-268 and 334-455)
- `repo/internal/config/schema.cue`
- `repo/examples/quickstart/Boistefile.cue` and `README.md`
- `repo/examples/smoke/Boistefile.cue`
- `repo/examples/mcp-servers/Boistefile.cue`
- `repo/internal/config/boiste/mise/agentic/claude.cue`
- `repo/internal/config/boiste/mise/agentic/harness.cue` (first 150 lines)
- `repo/internal/config/boiste/boiste.cue` (first 80 lines)
- `repo/internal/config/boiste/mise/hosts/hosts.cue` (grep only)
- `repo/internal/config/boiste/mise/image.cue` (grep and partial)
- `repo/internal/config/spec.go` (lines 168-200)
- `repo/internal/image/builder.go` (lines 75-100)
- `repo/internal/plan/plan.go` (lines 400-420)
- `repo/docs/verification.md`, `repo/docs/cli/troubleshooting.md`, `repo/docs/cli/host-integration.md`, `repo/docs/sandbox/how-to-sign-in-to-claude-code.md` (grep only)
- `repo/docs/experimentations/05-mcp-secrets/RESULT.md` (grep only)
- `lb --help` and subcommand help; `msb --help`, `msb logs --help`, `msb metrics --help`, `msb inspect --help` (help output only)
- Directory listings of the round folder, `repo/` and `repo/docs`.

Hesitations, guesses and corrections:

- Name of the file: I hesitated between `Boistefile` and `Boistefile.cue`, and chose `Boistefile.cue`, the form the docs use.
- Output location: the system rule limits writes to `assist/ines/`, and you asked for `tmp.YOpCt2aXY8/assist/ines.md`. I wrote the answer to your path and to `assist/ines/`.
- Service key: guessed a generic service, `api.example.com`, because the request does not name one.
- Claude Code auth: hesitated between sign-in and API key. Chose sign-in as the only path the docs verify, and flagged the token as an exfiltration path.
- MCP image: guessed a stub, since the request names no server. It is an `alpine` `cat` placeholder, not a real MCP server.
- Empty build set: first assumed `{}` closes the build, as the docs say. `plan` showed "whole public Internet", so I read the code (`Set.UnmarshalJSON`, `builder.go`) to resolve it. The code says closed; the plan output is wrong.
- `secrets.md` example: the docs use the list form, which `check` refuses. Corrected by running `check` on a scratch copy.
- Scratch cleanup: I tried to delete `assist/ines/doccheck/`. A safety check blocked the removal, and I did not get around it. It still holds one test `Boistefile.cue`; please delete it.
- `msb logs` VM name: not documented. I did not guess it, and I did not run `msb logs`.
- `msb metrics`: unsure whether it has per-destination counts. Did not check.
