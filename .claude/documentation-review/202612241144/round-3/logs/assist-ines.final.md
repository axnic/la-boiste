I wrote the Boistefile, validated it with `lb check` and `lb plan --all`, and wrote the full answer and log to `$TMPDIR/tmp.gi4XtY0UFS/assist/ines.md`. I did not run `start`, did not start a VM, and did not read or set any API key.

## Result

- **Boistefile:** `assist/ines/Boistefile.cue`, plus `assist/ines/mcp-memory/Dockerfile` copied from `examples/mcp-servers/memory`.
- **`lb check`:** 7 passed, 1 warning. The warning is that `ANTHROPIC_API_KEY` is not set in my shell. That is expected.
- **`lb plan --all`:** the sandbox's run-time network is one rule, `api.anthropic.com:443`. The `memory` MCP server has no network.
- **Settings:** Claude Code with the API key as a placeholder, `strict: true`, `claude.ai` and `platform.claude.com` closed, no forge, no SSH, no container engine, no registry proxy, and `disk` volumes instead of host folders.

To start, you run `la-boiste start` from that folder. The docs say a Host environment variable is read when the Daemon starts, and may be missing after a reboot. A key file with `from: file:` is more durable.

## Seeing the connections the hostile code tried

The docs say there is no Host-side record of denied connections. `la-boiste logs` shows only the Daemon log, not denied egress. A denied connection is a reset, and the only trace inside the sandbox is the tool's error, which the hostile code controls.

The documented place to look is `msb logs <sandbox> --source all --debug`. The docs only show it recording refused placeholders, and say the behavior for a `la-boiste` sandbox is not known. To settle it, make one known denied request from a shell in the sandbox, then search that log for it. I did not run this, and I did not capture traffic on the Host.

## Exfiltration paths that remain (per the docs)

- **`api.anthropic.com:443`** is class A, so the hostile code can send repo content and files to it. It can also bring its own key and send data to its own account. The second part is my reading of the class, not a tested result.
- **Your API key at that host.** The placeholder hides the value, but the code can use the key for any request to that host while the sandbox runs.
- **Header echo.** If the host echoes a header back, the real key reaches the sandbox. Not checked.
- **Terminal output.** Output that root writes in the sandbox reaches your terminal.
- **Persistence.** The `claude` volume keeps hooks and history across stop and rebuild.
- **MCP aggregator.** Its URL has no authentication. The `memory` server has no egress, so this is a state and injection channel, not a network exit.
- **Build-time hosts** such as `github.com` and `registry.npmjs.org`, and the builder's Alpine mirrors, are build-only. They matter only if a build runs repo code.

## Verified vs assumed

- **Verified here:** the file passes `check`, the run-time network is one host, and `msb` 0.8.5 is installed with the `logs` flags I cited.
- **Documented, not tested by me:** the filter behavior, host classes, and the lack of a Host-side record for denied egress.
- **Assumed:** Claude Code works with an API key and without `claude.ai`; it accepts the placeholder as a key; `api.anthropic.com` does not echo headers; `msb logs` shows denied egress for this sandbox; a `disk` volume is not a browsable folder on the Host.

## Points I could not settle from the docs

- The docs disagree on `strict`: the field table says leave it unset, the untrusted-repo guide says set it. I followed the guide, and `check` accepted it.
- The `memory` MCP server is a stand-in copied from the example. It is not a server you have reviewed.
