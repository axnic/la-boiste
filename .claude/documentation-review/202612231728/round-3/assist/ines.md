# Boistefile for auditing an untrusted repository

File: `assist/ines/Boistefile.cue` (folder: `assist/ines/`). A variant `Boistefile.dummykey.cue` differs only in the key path, which points to a dummy file, so that the rest of the checks can run.

```cue
// Audit of an untrusted third-party repository.
// Claude Code in the sandbox, one service API key held by an MCP server
// (the sandbox never holds it), minimal network: Claude Code hosts only.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit-untrusted"

// --- Volumes -----------------------------------------------------------------

volumes: {
	// The repository under audit. A disk volume is an image file on the Host,
	// not a folder that a Host tool can walk.
	work: {kind: "disk", size: "4G"}
	// Claude Code sign-in and settings. Readable by the agent (see security model).
	claude: {kind: "dir"}
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out

	mounts: "/home/agent/work": volumes.work

	// Closed build: no repository code runs at build time.
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.npm,
	])

	// The agent reaches only the Claude Code hosts.
	// No domain rule on another port, so strict mode stays on.
	allowOutbound: boiste.claude.outbounds
}

// --- Toolset: one MCP server that holds the service key ----------------------

toolset: mcp: servers: {
	svc: {
		transport: "stdio"
		// Third-party image: it is untrusted too.
		image: from: "ghcr.io/example/svc-mcp:1.0.0"
		// The key lives only in this MicroVM. The sandbox gets no placeholder.
		secrets: SERVICE_API_KEY: {
			from: file: "~/.config/audit/service-key"
			sendTo: ["api.service.example"]
		}
		// Only the service host, on port 443 (strict mode stays on).
		allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["api.service.example"]}).out
	}
}
```

Placeholders to replace before `start`: the MCP image `ghcr.io/example/svc-mcp:1.0.0`, the service host `api.service.example`, and the key file `~/.config/audit/service-key`. I invented them; they are not real.

## Result of the validation

`la-boiste check` on the file as written: 7 passed, 1 failed. The only failure is `Secrets`: `~/.config/audit/service-key` does not exist. Nothing else fails. The Network line says `4 rules, none opens the local network`. The Commands line says `none`.

With a dummy key file (`Boistefile.dummykey.cue`): `Result: 8 passed, 1 skipped. audit-untrusted is ready: la-boiste start`. Exit 0.

`la-boiste plan` (dummy variant): 4 to add, 1 to build, no command to approve, no warning.
- Sandbox `allow_outbound`: `api.anthropic.com:443`, `claude.ai:443`, `platform.claude.com:443`. No `strict_hostnames = false`.
- Sandbox has no `secrets`, no `env` secret, no `container_engine`.
- MCP `svc`: `allow_outbound` = `api.service.example:443`; `secrets` = `SERVICE_API_KEY` from a file, `send_to` `api.service.example`.
- Volumes: `claude` (dir), `work` (disk, 4G) mounted at `/home/agent/work`.

I did not run `start`. No VM was started, so no runtime behaviour was observed here.

## Start

The user creates `~/.config/audit/service-key` (mode 0600), then runs `cd assist/ines && la-boiste check && la-boiste plan && la-boiste start`. The user reads the plan before answering `y`. Getting the repository in: `git` over `la-boiste ssh` or `tar` through the `ssh_config` of the state directory (CLI commands, "Files and code in and out with no forge"). Read the work tree before you run anything in it.

## Exfiltration paths that remain (per the documentation)

Ordered by what I think matters most for this file.

1. **Claude Code hosts (`api.anthropic.com`, `claude.ai`, `platform.claude.com`, all port 443).** The docs classify them as class A: any account can keep data there (Files API, conversations). A rule cannot pick an account, so the agent can upload repository content to an account the attacker controls. This is the main path and the file cannot close it. The docs suggest a proxy on your side that keeps only your account. la boiste does not supply one.
2. **The Claude Code sign-in token** sits in the `claude` volume, is readable in the sandbox, and can be sent to the hosts in (1). Revocation is in the provider's account. The docs say an API key in `secrets` is the alternative, but that mode is not verified (see below), so I kept the sign-in.
3. **The service host `api.service.example`.** It is the only host the MCP server reaches, and the key's `sendTo`. The MCP aggregator has no authentication: each process in the sandbox can call each MCP tool, so the agent can make the server send data to that host with your key. The docs make no claim about whether this host accepts data for any account. Whatever it is, the docs say an allowed host gets everything sent to it.
4. **Reflection.** If `api.service.example` echoes request headers, the real key goes back into the MCP MicroVM, which runs a third-party image. That image can then read the key. The docs give a `curl` check to test one URL of a host.
5. **Persistence.** `work` and `claude` survive `stop`, rebuild and `remove`. A hostile session can leave a hook in the `claude` volume that runs in a later session. The docs advise one environment per untrusted repository, removed after the work, with `la-boiste volume rm` for its volumes.
6. **Host-side reach (not sandbox egress).** The aggregator is on `127.0.0.1` of the Host only for HTTP servers; this file uses stdio, so there is no published port for the MCP server. The SSH port of the sandbox is on `127.0.0.1` of the Host, and each local process can reach it. The control-path output of root in the sandbox returns to the Daemon and your terminal: do not read it without care.
7. **Build network.** The build list (`boiste.mise.base`, `boiste.mise.npm`) includes `github.com:443`, `registry.npmjs.org`, `cgr.dev` and others. These are build-time hosts, and the repository code does not run at build time. The docs say the sandbox does not use this path.

Ruled out by the docs (not by my run): direct IP, changed resolver or `/etc/hosts`, forged `Host`, UDP outside DNS, QUIC, DNS tunnelling to undeclared names and random subdomains of declared names (verified by the project), no route to the Host, no private address, no SSH agent filter (no `git.sign`), no registry proxy (no container engine, no registry declared; the plan does not show it).

## Verified and assumed

**Verified by me (on this Host, with `la-boiste check` and `plan`):**
- The file parses and validates against the schema (`check` Configuration and Volumes lines pass).
- With the key file present, `check` passes; the only failure on the real path is the missing file.
- The sandbox holds no secret. Only `svc` holds `SERVICE_API_KEY`.
- The sandbox allow list is the three Claude hosts; `svc` reaches only `api.service.example:443`.
- No domain rule on a port other than 443, so strict mode stays on; no rule opens the local network.
- No `from: command`, so nothing runs on the Host and no approval is needed.
- No container engine and no registry in the image.

**Verified by the project's own tests (docs, msb 0.8.5, Apple Silicon only; I did not re-run them):**
- Placeholder substitution in HTTP headers to the declared host only; root finds no real value; another host gets a reset.
- A stdio MCP server process receives the placeholder, not the value.
- Denied connections are resets; no route to the Host; no IPv6 egress (one test); DNS does not forward undeclared names or random subdomains.
- Strict mode behaviour: domain rules on port 443 keep it on.

**Assumed or not verified:**
- A real agent session with a placeholder: not verified by the docs. Here the key is in the MCP server, not the sandbox, so this matters less.
- Reflection behaviour of your service: depends on its code; test with the `curl` check in the secrets reference.
- Claude Code in API-key mode (`ANTHROPIC_API_KEY` with `api.anthropic.com` only): not verified.
- MCP tool calls from the agent through the aggregator: not tested (the docs test connection only).
- Wildcard `sendTo` and wildcard rules: not verified.
- The class A classification of the Claude hosts and of `api.service.example`: from the docs' table, not from a test.
- Pulling the MCP image at `start`: the docs do not say which network path it uses; I assumed it is on the Host, outside the sandbox rules.
- Clients that pin a certificate: not verified (TLS interception).
- The `work` disk volume: I assumed that the Host tools cannot walk it as a folder. The docs describe `dir` volumes as Host folders and say nothing on `disk` volumes beyond "not supported for two sandboxes at once".

--- LOG ---

Files read:
- repo/llms.txt
- repo/docs/configuration.md
- repo/docs/security-model.md (full, via a persisted copy)
- repo/docs/agent-guide.md (full)
- repo/docs/sandbox/secrets.md (full)
- repo/docs/sandbox/network-reference.md (lines 1–60, 83–143, 181–243; headings of the rest)
- repo/docs/cli/commands.md (check and plan sections; the no-forge section; headings)
- repo/docs/boiste-library.md (claude helper; forges section; grep only)
- repo/docs/verification.md (summary, Network and Secrets tables; headings)
- repo/examples/mcp-servers/Boistefile.cue (full)
- repo/examples/secrets/Boistefile.cue (first 80 lines)
- bin/lb (the wrapper script: it sets `XDG_RUNTIME_DIR` to `round-3/state` and runs `lb.real`)
- Not read: `internal/config/schema.cue`, `docs/cli/design.md`, the daemon docs, `docs/sandbox/reference.md`. Schema validity rests on `check`, not on reading the schema.

Hesitations, guesses and corrections:
- Claimed "verified" for the security-model items before reading verification.md; after reading it, I narrowed each claim to what the project's own tests cover and labelled the rest as docs-only.
- Chose `disk` for the `work` volume over `dir`: my judgement, based on the docs' note that `dir` volumes are Host folders. Not from a user instruction.
- Invented the MCP image, the service host and the key path (placeholders, marked as such).
- First `check` failed on the missing key file; created a dummy file and a variant file inside `assist/ines/` to check the rest. I did not touch `~/.config`.
- Put the service key in the MCP server's `secrets`, not in `sandbox.secrets`, following the secrets reference ("a key that only an MCP server uses goes in the secrets of that server"). Decision, not a fix.
- Kept the default Claude sign-in volume although its token is readable from the sandbox; the API-key alternative is unverified, so I did not use it. Hesitated here.
- `plan` lists `github.com:443` in the build list (from `boiste.mise.base`). I expected it, but I checked the helper table before accepting it as build-only.
- `check` may have written into the state directory under `round-3/state` (through the wrapper). I did not verify this.
