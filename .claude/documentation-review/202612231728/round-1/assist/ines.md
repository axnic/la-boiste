# Audit of an untrusted repository in la boiste

## Boistefile

Saved at `$TMPDIR/lb-documentation-review/202612231728/round-1/assist/ines/audit/Boistefile.cue`.

```cue
// Audit of an untrusted third-party repository: Claude Code, one service API key
// the agent never reads, one MCP server, minimal network. No forge, no signing key.
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit-untrusted"

// Sandbox state (Claude sign-in, history) and the work folder with the untrusted code.
volumes: {
	claude: {kind: "dir"}
	work:   {kind: "dir"}
}

// Only the build hosts that a managed image with Claude Code needs.
// No build list would reach the public Internet (see boiste-library.md).
allowOutbound: []

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out

	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])

	mounts: "/home/agent/work": volumes.work

	// The service key: the sandbox gets a placeholder, msb sends the real value to sendTo only.
	secrets: SERVICE_API_KEY: {
		from: file: "~/.config/la-boiste/audit/service-key"
		sendTo: ["api.service.example.com"]
	}

	// Claude Code hosts from the helper, and the one service host. No forge.
	allowOutbound: list.Concat([boiste.claude.outbounds, ["api.service.example.com:443"]])
}

toolset: mcp: servers: notes: {
	transport: "stdio"
	image: from: "ghcr.io/example/notes-mcp:1.0.0"
	sessions: "shared"
	// No network: this server gets no allowOutbound rule.
}
```

Placeholders to replace: `api.service.example.com` (the real service host), `ghcr.io/example/notes-mcp:1.0.0` (the real MCP image). Create the key file `~/.config/la-boiste/audit/service-key` before `start`. I did not create it: this Host has no such file, and I did not write a real key under `~`.

## Validation

- `la-boiste check` on the file as written: **fails** on the Secrets line only, `from = file "~/.config/la-boiste/audit/service-key" # the file does not exist`. Expected, since the key file is absent here. Nothing started.
- `la-boiste check` on a copy in `.../assist/ines/audit-validate/`, where the path is `./service-key` and holds a dummy value: **passes** (Configuration, Volumes, Network with 4 rules and no local network, Secrets, Commands none, Image managed with claude, MCP servers 1, Host msb 0.8.5 with ssh and git). Result: "ready: la-boiste start".
- `la-boiste plan` on the copy: 4 to add, 1 to build. The plan shows `allow_outbound` = `api.anthropic.com:443`, `claude.ai:443`, `platform.claude.com:443`, `api.service.example.com:443`. The build list is `apk.cgr.dev`, `cgr.dev`, the Chainguard R2 host, `github.com:443`, `release-assets.githubusercontent.com`, `registry.npmjs.org:443`. The MCP server `notes` shows no host. Strict mode is not shown, so it stays on: every rule is HTTPS on 443 or a bare domain.

Not checked: `start`, any MicroVM, the image pull, the real `notes-mcp` image (the reference has only its form checked, not its existence).

## Exfiltration paths that remain (per the documentation)

### Verified, or verified by the documentation's own tests on msb 0.8.5 (2026-12-23)

1. **Filter by name only.** The filter checks the domain in DNS, TLS and HTTP. Undeclared names do not resolve, random subdomains of a declared name are not forwarded, IP and HTTP-Host tricks fail, UDP outside DNS gets no answer, and the sandbox has no route to the Host. Strict mode stays on with this file, so a shared-address bypass does not apply.
2. **Placeholder substitution.** The real service key is not in the sandbox (root included). Substitution happens only in HTTP headers, only at `api.service.example.com`. A placeholder sent to another host is reset. Placeholders in a query string or body go out unchanged, so they leak nothing.
3. **Channels outside `allowOutbound`, for this file:**
   - Registry proxy: absent (no `containerEngine`, no `toolset.registries`).
   - SSH agent filter: absent (no `git.sign`).
   - MCP aggregator: present. Its tools are reachable from any process in the sandbox, with no authentication (`plan` does not show it as an egress path).
   - Control path of msb: Host to sandbox only.
   - Denied attempts leave no record on the Host, so you cannot audit blocked attempts.

### Documented, not tested by me or by the docs for this exact setup (assumed)

4. **Allowed hosts take data for any account (class A).** `api.anthropic.com`, `claude.ai` and `platform.claude.com` accept data with any account (Files API, conversations). So does `api.service.example.com` unless it is your own service. A rule cannot narrow an account. The filter does not read request bodies. Source: the security-model class A table. Consequence: the agent can send any file it reads to these hosts, and the model provider sees the repository by design.
5. **Service key use.** The placeholder hides the key; it does not limit requests. The agent can send any request with the key to `api.service.example.com`, on any path. Verified for headers in general; not verified with a real agent session (verification.md, Secrets).
6. **Reflection.** If the service echoes a request header, the real key returns to the sandbox. Verified with an echo host (experiment 05). For your service, unknown until you run the `curl -H "X-Lb-Check: $NAME"` check from the Secrets reference.
7. **Claude sign-in token.** It sits in the `claude` volume, readable by the agent and every sandbox process, and can be sent to any allowed Claude host. Documented by design (secrets.md, sign-in table); the sign-in with a pasted code is verified, but the exfiltration path is not tested. The API key mode (`ANTHROPIC_API_KEY` as placeholder) is not verified, so this file does not use it.
8. **MCP server `notes`.** It has no egress rule, so it should reach no host. I did not test this server. Its image is an example reference. With `sessions: "shared"` its state is shared across sessions. A hostile server image could hold data or return it to the agent, which is a path only if the server is hostile. The MCP aggregator path is verified with `curl` and `mcpdo`, not for this server.
9. **Build list, not the sandbox.** `github.com:443` and `registry.npmjs.org:443` are in the build list (class A). The build runs on the Host builder, not on the agent's code, so the path is limited to image builds. The builder also adds `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org` on all ports. `plan` does not show these two, so they are documented only.
10. **Persistence and Host execution.** The `work` and `claude` volumes survive a rebuild. A hook or `.envrc` written by the agent into the `work` volume can run when a Host tool opens it. Do not run `git`, an editor or a task runner of the Host in that folder. Read the code before you run it. Source: security-model "Volumes and Host files" and "Known limits: Persistence".
11. **Daemon.** It runs with your user's rights and is not fully reviewed (Known limits). A defect there is outside this audit.
12. **IPv6.** No egress seen, from one manual test on a quickstart sandbox. Not tested on a Host with IPv6.

### Not in this file, so not a path

Local network (no private range, no `.local` name); the `sendTo` host is declared with a rule; no `/udp` rule; no port other than 443.

## Verified vs assumed, in short

- Verified by me today: `check` and `plan` on the file (with a dummy key in a copy), and the rejection of the missing key file.
- Verified by the documentation's tests: the network filter behavior, placeholder substitution in headers, the no-route, the echo reflection, the strict-mode results.
- Assumed or not tested: the class A behavior of the model hosts, the Claude token exfiltration path, real agent sessions with a placeholder, the `notes` server behavior, the reflection of your service, IPv6 beyond one test, the Daemon code.

## How to get code in and out

In: `tar -c . | ssh -F <state dir>/ssh_config <name> 'mkdir -p ~/work/dir && tar -x -C ~/work/dir'`. The folder itself cannot be mounted (the schema refuses a folder; only a file can be mounted). Out: `git fetch` (preferred over `tar -x` for code you do not trust), then read the changes before you check them out.

--- LOG ---

Files read (all under `$TMPDIR/lb-documentation-review/202612231728/round-1/repo/`):
- `docs/configuration.md` (full)
- `docs/sandbox/secrets.md` (full)
- `docs/sandbox/network-reference.md` (full)
- `docs/security-model.md` (outline; sections Known limits, Channels not in allowOutbound, Hosts of helpers, Volumes and Host files, the MCP aggregator)
- `docs/boiste-library.md` (first 200 lines: patterns, forges, harnesses, claude helper)
- `docs/sandbox/reference.md` (first lines and grep)
- `docs/cli/commands.md` (no-forge section, check section, build/rebuild/remove text)
- `docs/cli/host-integration.md` (value sources)
- `docs/verification.md` (grep of the network, secrets and MCP rows)
- `examples/mcp-servers/Boistefile.cue` and `README.md`
- `internal/config/schema.cue` (top, machines, volumes, mounts, MCP server)
- CLI help output of `bin/lb`

Hesitations, guesses and corrections:
- The `check` on the file as written fails: the key file does not exist here. I did not create it under `~`; I validated a copy with a dummy key in a separate folder.
- My first shell command piped `check` to `head`, so the `EXIT=0` I printed was `head`'s status, not `lb`'s. The output itself shows "1 failed", so the result stands; I did not rely on the exit code.
- I hesitated on keeping Claude: its helper hosts (`claude.ai`, `platform.claude.com`) are class A, but Claude Code needs them, so I kept them and listed them as exfiltration paths.
- I guessed `sessions: "shared"` for the MCP server because the server is assumed stateless. The docs say to choose by the server's real state; this is a guess.
- The MCP image `ghcr.io/example/notes-mcp:1.0.0` is a placeholder. `check` validates only its form, not its existence.
- The build list: I took `mise.base` and `mise.npm` from the boiste-library note for harness-only images. `plan` confirmed them, and showed `github.com:443` inside `mise.base`, which I had not expected.
- The repo location: the task says "current folder", but the schema refuses a folder mount. I used a `dir` volume for `work` and documented tar in and `git fetch` out.
- Path conflict: the work rule says to write only under `assist/ines/`, and the request names the answer path under `la-boiste/.claude/...`. I wrote the answer to the path the request names, and the Boistefile and validation copy under `assist/ines/`.
- The `plan` does not show the MCP aggregator or the builder's Alpine mirrors as paths; I took those from `security-model.md` and marked them as documented only.
