# Audit of an untrusted repository in la boiste

## Boistefile

Written to `assist/ines/Boistefile.cue`. It was validated with `bin/lb check` in `assist/ines/validate/`, where the key file is a dummy. The real file uses `~/.config/la-boiste/service-key`, which does not exist on this machine, so `check` fails there with "the file does not exist". That is expected.

Summary of the file:
- Volumes: `repo` (dir, for the untrusted code, fetched with `git fetch`, never mounted from the Host) and `claude` (dir, sign-in).
- Sandbox: managed Claude Code, `repo` at `/home/agent/work`.
- Service key: `SERVICE_API_KEY`, from a file on the Host, `sendTo: ["api.service.example"]`. The agent sees a placeholder only.
- `allowOutbound`: the three Claude hosts from `boiste.claude.outbounds`, plus `api.service.example:443`. Nothing else.
- Build allow list: `boiste.mise.base` and `boiste.mise.npm`.
- MCP: one `notes` server, stdio, no `allowOutbound`, no secrets.

Validation:
- `check` (real file, dummy key path): the Secrets line fails only because the file is missing on this machine.
- `check` (validate copy): 8 passed, 1 skipped (host keys). "ready: la-boiste start". `check` is offline and does not start a VM.
- `plan` (validate copy): 4 to add, 1 to build. The allow list is the four hosts above. The build allow list also contains `github.com:443`, `registry.npmjs.org:443` and the cgr.dev hosts (see below).

## Exfiltration paths that remain (according to the docs)

Ordered by risk.

1. **Claude hosts, class A.** `api.anthropic.com`, `claude.ai` and `platform.claude.com` accept data for any account (Files API, conversations). The agent can send repository content to an account of an attacker. A rule cannot narrow this to one account (security-model.md, "Hosts of the helpers"). Not verified: nothing on this list was tested against a hostile account.
2. **The sign-in token of Claude Code.** It is in the `claude` volume, readable by the agent and by every process in the sandbox. The agent can send it to any of the three Claude hosts. Revocation is in the provider account (secrets.md, "Sign-in of an agent CLI").
3. **`api.service.example:443`.** Everything that the sandbox sends to this host is trusted. The service key is a placeholder, and msb substitutes the real value in the HTTP headers for this host. The agent can use the key for any request to this host, including to an account other than yours. The class of the service is unknown: I did not check it.
4. **Reflection of the service key.** If the service sends a request header back in its answer, msb gives the real value to the MicroVM (secrets.md, "Limits"). I did not know whether this service does this. Test with the curl command in secrets.md#limits.
5. **MCP aggregator.** It has no authentication, so each process in the sandbox can call the tools of `notes`. The server has no network rule, so it should not be able to send data out. This is assumed from "each server reaches the hosts of its own allow list" (security-model.md, "Channels"). Not verified for a server with an empty list.
6. **Control path of msb.** The output of commands that root in the sandbox chooses reaches the Daemon and your terminal (Known limits). This is a display path, not a network path. Treat it as output you do not trust.
7. **Build of the image.** The build allow list contains `github.com:443`, `registry.npmjs.org:443` and the cgr.dev hosts through `boiste.mise.base` and `boiste.mise.npm`. These are class A hosts. The agent does not run during the build, and the repository is not part of the build. The list is still a path, and I did not narrow it.
8. **Persistence.** The `repo` and `claude` volumes survive `stop` and `rebuild`. A hook or file that the repository plants can act in the next sessions (Known limits, "Persistence"). Run `la-boiste remove audit`, then `la-boiste volume rm` for its volumes, after the audit.
9. **Not on the allow list, so no path (per the docs).** Registry proxy: absent (no `containerEngine`, no `toolset.registries`). SSH agent filter: absent (no `git.sign`). SSH options `-A`, `RemoteForward`: not added. Non-443 TCP and UDP: no rule, and strict mode stays on. IPv6: schema refuses IPv6 rules; one test on one Host showed no egress.
10. **Inbound, not exfiltration.** The SSH port of the sandbox is on `127.0.0.1` of the Host, so each local process of the Host can reach it (Known limits).

Not pinned, so the code that runs can change between builds: Claude Code version, the MCP image (`ghcr.io/example/notes-mcp:1.0.0` is a tag, not a digest) and the base image (reference.md#image).

## Verified versus assumed

Verified (docs, 2026-12-23, msb 0.8.5, one Apple Silicon Mac, verification.md):
- Strict mode on: the usual ways around the filter fail, no route to the Host, HTTPS to a declared domain on 443 works.
- Placeholder substitution in `Authorization: Bearer`, a custom header and `Authorization: Basic`, for the declared host only; root finds no real value.
- Claude Code pasted-code sign-in and a session with a prompt. Not verified: that the sign-in stays after a new `la-boiste ssh`.
- IPv6 egress: none in one test.
- MCP aggregator with `curl`, `mcpdo` and `claude mcp list`.
- `check` and `plan` results above (I ran them; they are offline checks, not runtime).

Assumed or not verified:
- The class and account model of `api.service.example` (I invented the host name; replace it).
- Reflection behavior of that service.
- The `notes` MCP server has no network with an empty allow list.
- Claude Code with an API key placeholder (I did not use it: it is not verified, see secrets.md#sign-in-of-an-agent-cli).
- Placeholders in a real agent session with a real tool (verification.md: not verified).
- Wildcards and private-address domains: not used here, not verified.
- The image tags resolve to the content you expect.

## What you must do next

1. Create `~/.config/la-boiste/service-key` with the real key (or change the path), and replace `api.service.example` with the real host.
2. Fetch the repository into the `repo` volume with `git fetch` from the Host (commands.md#code-in-and-out-with-no-forge), not with a clone in the sandbox.
3. Run `la-boiste plan`, read it, then `la-boiste start`.
4. Test reflection of the service key before you trust it (secrets.md#limits).

--- LOG ---

Files read:
- repo/docs/security-model.md (threat, channels, known limits, hosts table, what la boiste does not do)
- repo/docs/sandbox/secrets.md (summary, `secrets` field, behavior, limits, sign-in of an agent CLI)
- repo/docs/verification.md (grep of network, secrets, MCP and agent rows)
- repo/docs/sandbox/network-reference.md (rules, strict mode; grep)
- repo/docs/cli/commands.md (code in and out with no forge)
- repo/internal/config/schema.cue (lines 30-150, 197-248, 353, 407)
- repo/internal/config/boiste/claude.cue (grep for outbounds)
- repo/examples/quickstart/Boistefile.cue
- repo/examples/mcp-servers/Boistefile.cue (lines 1-80)
- bin/lb --help, bin/lb check, bin/lb plan (outputs only)

Hesitations and corrections:
- The request asked for the answer under `~/.local/share/la-boiste/.claude/...`, but the environment limits writes to `assist/ines/`. I wrote the answer to `assist/ines/ines.md` and did not write elsewhere.
- First `check` failed because `~/.config/la-boiste/service-key` does not exist here. I did not change the Boistefile. I validated a copy in `assist/ines/validate/` that points at a dummy key file.
- The service name `api.service.example` is invented; the user did not name the service.
- The MCP image `ghcr.io/example/notes-mcp:1.0.0` is invented; no digest.
- I chose Claude sign-in (verified) over an API key placeholder (not verified). This keeps the token readable in the sandbox, which is a listed exfiltration path.
- `plan` shows `github.com:443` in the build allow list via `boiste.mise.base`. I did not check the content of `mise.base` line by line, and I did not narrow the list.
- The claim that an MCP server with an empty allow list has no network is inferred from the docs, not from a test.
- `check` says "ready", but this is an offline check of the schema and the host. It does not prove runtime behavior.
