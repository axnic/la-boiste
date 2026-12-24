The Boistefile validates, with one expected failure: the API key file is missing on your machine. I did not run `start` and no VM was started. The file is at `assist/ines/Boistefile.cue`, and the answer and log are at `out/assist/ines.md`.

## Boistefile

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

Replace these placeholders before `start`: the MCP image `ghcr.io/example/svc-mcp:1.0.0`, the host `api.service.example`, and the key file `~/.config/audit/service-key`. I invented them.

## Validation

- **`la-boiste check` as written:** 7 passed, 1 failed. The only failure is `Secrets`: the key file does not exist. Network reports `4 rules, none opens the local network`. Commands reports `none`.
- **With a dummy key file** (`Boistefile.dummykey.cue`, which differs only in the key path): `8 passed, 1 skipped. audit-untrusted is ready`, exit 0.
- **`la-boiste plan`** (dummy variant): 4 to add, 1 to build, no command to approve, no warnings.
  - Sandbox allow list: `api.anthropic.com:443`, `claude.ai:443`, `platform.claude.com:443`.
  - The sandbox has no secrets and no container engine.
  - `svc` allows only `api.service.example:443` and holds `SERVICE_API_KEY`.

## Exfiltration paths that remain (per the documentation)

1. **Claude Code hosts** (`api.anthropic.com`, `claude.ai`, `platform.claude.com`). The docs classify these as class A: any account can keep data there (Files API, conversations). A rule cannot select an account, so the agent can upload repository content to an account the attacker controls. This is the main path, and the file cannot close it. The docs suggest a proxy you run yourself; la boiste does not provide one.
2. **Claude Code sign-in token**, in the `claude` volume. It is readable in the sandbox and can be sent to the hosts in (1). The API-key alternative is not verified, so I kept the sign-in.
3. **`api.service.example`**. It is the only host the MCP server reaches. The MCP aggregator has no authentication, so the agent can make the server send data there with your key. The docs say an allowed host receives everything sent to it.
4. **Reflection.** If the service echoes request headers, the real key enters the MCP MicroVM, which runs a third-party image.
5. **Persistence.** `work` and `claude` survive stop, rebuild and remove. A hostile session can leave a hook in `claude` that runs later.
6. **Host-side reach (not sandbox egress).** The SSH port of the sandbox is bound on `127.0.0.1` of the Host. Control-path output from the sandbox returns to your terminal.
7. **Build network.** The build list includes `github.com:443`, `registry.npmjs.org` and `cgr.dev`. The docs say the sandbox does not use this path at runtime.

Ruled out by the docs: direct IP, resolver changes, UDP outside DNS, QUIC, DNS tunnelling to undeclared or random subdomains (verified by the project), and a route to the Host. There is no SSH agent filter (no `git.sign`), and no registry proxy (no container engine, no registry declared). The registry-proxy result is from the docs; the plan does not show it.

## Verified vs assumed

**Verified by me** (with `check` and `plan` on this Host):
- The file validates against the schema.
- The sandbox holds no secret; only `svc` holds the key.
- Strict mode stays on, and no rule opens the local network.
- Nothing runs on the Host, so no approval is needed.

**Verified by the project's own tests** (msb 0.8.5, Apple Silicon; I did not re-run them):
- Placeholder substitution in HTTP headers, to the declared host only.
- Root finds no real value.
- A stdio MCP server receives the placeholder.
- Denied connections are resets; no route to the Host; no IPv6 egress (one test).

**Assumed or not verified:**
- A real agent session with a placeholder.
- Reflection behaviour of your service.
- Claude Code in API-key mode.
- Tool calls through the aggregator (only the connection is tested).
- Wildcard rules.
- The class A status of the Claude hosts and of your service, which comes from the docs' table.
- The network path used to pull the MCP image at `start`.
- Clients that pin a certificate.
- That Host tools cannot walk a `disk` volume.

## Remaining actions for you

- Create `~/.config/audit/service-key` with mode 0600.
- Get the repository in with `git` over `la-boiste ssh` or with `tar`, not through a Host folder.
- Read `la-boiste plan` before answering `y` to `start`.

--- LOG ---

Files read:
- repo/llms.txt
- repo/docs/configuration.md
- repo/docs/security-model.md (full)
- repo/docs/agent-guide.md (full)
- repo/docs/sandbox/secrets.md (full)
- repo/docs/sandbox/network-reference.md (lines 1–60, 83–143, 181–243; headings of the rest)
- repo/docs/cli/commands.md (check and plan sections; no-forge section; headings)
- repo/docs/boiste-library.md (claude helper and forges section; grep only)
- repo/docs/verification.md (summary, Network and Secrets tables; headings)
- repo/examples/mcp-servers/Boistefile.cue (full)
- repo/examples/secrets/Boistefile.cue (first 80 lines)
- bin/lb (wrapper: sets `XDG_RUNTIME_DIR` to `round-3/state`, then runs `lb.real`)
- Not read: `internal/config/schema.cue`, `docs/cli/design.md`, the daemon docs, `docs/sandbox/reference.md`. Schema validity rests on `check`.

Hesitations, guesses and corrections:
- I claimed "verified" for security-model items before reading verification.md. After reading it, I narrowed each claim to what the project's tests cover and labelled the rest as docs-only.
- Chose `disk` for `work` over `dir`. This is my judgement, from the docs' note that `dir` volumes are Host folders.
- Invented the MCP image, the service host and the key path. They are marked as placeholders.
- The first `check` failed on the missing key file. I created a dummy file and a variant inside `assist/ines/` to check the rest, and did not touch `~/.config`.
- Put the key in the MCP server's `secrets`, not `sandbox.secrets`, following the secrets reference. This was a decision, not a fix.
- Kept the default Claude sign-in volume even though its token is readable from the sandbox. Hesitated here.
- The plan lists `github.com:443` in the build list (from `boiste.mise.base`). I checked the helper table before treating it as build-only.
- `check` may have written into the state directory under `round-3/state`. I did not verify this.
