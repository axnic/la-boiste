The Boistefile is written and passes `la-boiste check`. Nothing was started and no VM ran, so all runtime behaviour below comes from the docs, not from observation. The full answer and log are in `$TMPDIR/tmp.YOpCt2aXY8/assist/ines.md`, with a copy at `assist/ines/ANSWER.md`.

**Files**
- `assist/ines/Boistefile.cue` (environment `audit-untrusted`). Claude Code with `claude.ai` and `platform.claude.com` closed; the service `api.example.com:443` as the only other allowed host; `strict: true`; the key as a placeholder from `env`; one stdio MCP server with no network.
- `assist/ines/mcp/Dockerfile`: a stub, because `check` requires the file. It is not a real MCP server. Replace it.
- `check` passes with one expected warning: `SERVICE_API_KEY` is not set in this shell.

**Seeing the connections the hostile code tried:** the docs give no supported way. There is no audit log. `la-boiste logs` shows only the Daemon log, and msb keeps no record of denied or allowed connections. The one exception is a secret placeholder sent to a host outside its `sendTo`, which msb logs under `block and log`. The command is `msb logs <vm-name> --source all --debug`, but the docs don't give the VM name and the evidence is from an experiment, not the user docs. Plan on having no complete record.

**Exfiltration paths that remain (per the docs):**
1. `api.anthropic.com:443`: any account can receive data, and the filter doesn't read content.
2. `api.example.com:443`: any body or header can leave. Any sandbox process can use the placeholder there. If the service echoes headers, the real key reaches the sandbox.
3. The Claude Code sign-in token in the `claude` volume: readable in the sandbox and sendable to `api.anthropic.com`. **This file does not close it.**
4. Persistent volumes survive rebuilds, so hooks can carry into later sessions.
5. Blocked per docs, but tested only once on a prototype: direct IP, domain fronting, UDP, other TCP ports, undeclared names.

**Verified by me:** the file passes `check`; `plan --all` shows the allow lists; the `secrets.md` list-syntax example is refused by `check`; and by reading code, an empty build `allowOutbound` is closed. `plan` labels it "whole public Internet", which is a display bug.

**Assumed or not known:** Claude Code may fail to start with the sign-in hosts closed, since its first-run check tests `platform.claude.com`. The service host is a placeholder. The `LB_PH_` placeholder name comes from the docs and I did not see it. Runtime behaviour in general is untested.

**Needs your action:** a safety check blocked my attempt to delete the scratch folder `assist/ines/doccheck/`, which holds one test `Boistefile.cue`. I did not work around it. Please delete it.
