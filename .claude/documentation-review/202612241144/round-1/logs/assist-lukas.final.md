# Sandbox for the Python (uv) project: Boistefile, database access, path to PyPI

Files: `assist/lukas/Boistefile.cue` (the real file), `assist/lukas/Boistefile.test.cue` (the same file with dummy secret files, for `check` and `plan` only).

## 1. The Boistefile

```cue
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "python-uv-pg"

volumes: {
	work:   {kind: "dir"} // the clone of the private repository; kept on rebuild
	claude: {kind: "dir"} // sign-in and history of Claude Code; kept on rebuild
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use & // python 3.13 + uv; opens pypi.org and files.pythonhosted.org
	scm.github.#use & // opens github.com:443 and api.github.com:443
{
	#mise: git: {
		name:  "Your Name"                    // placeholder: your commit identity
		email: "you@users.noreply.github.com" // placeholder: GitHub noreply address
	}

	mounts: "/home/agent/work": volumes.work

	allowOutbound: {
		"api.github.com:443":  false // gh is not used: close the product's rule
		"db.example.com:5432": true  // the test database: TCP, not 443
	}

	// The sandbox gets the placeholder LB_PH_GH_TOKEN. msb puts the real token
	// in the Authorization header, only for github.com.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true}
	}

	// libpq and psycopg read these. PGPASSWORD is NOT a placeholder: the agent
	// can read it. Use a database role with rights to the test schema only.
	env: {
		PGHOST:        "db.example.com"
		PGPORT:        "5432"
		PGSSLMODE:     "verify-full"
		PGSSLROOTCERT: "system" // libpq 16+: trust the system store; untested here
		PGPASSWORD:    from: file: "~/.config/la-boiste/db-password"
		// uv must not download a Python at run time: that needs hosts that are not open.
		UV_PYTHON_DOWNLOADS: "never"
	}
}
```

**Checks run (only `check` and `plan`; nothing started):**

- `check` on the real file fails with two errors: `~/.config/la-boiste/github-token` and `db-password` do not exist on this machine. Expected, and the only failure.
- `check` on the test variant (same file, secrets pointing to dummy files in the work folder): `7 passed, 1 warning, 1 skipped. python-uv-pg can start.` The warning is strict mode off, from `db.example.com:5432`. This matches the result the agent guide gives for Preset 3.
- `plan`: `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` `allow_outbound` is `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `db.example.com:5432`, `github.com:443`, `pypi.org:443`, `files.pythonhosted.org:443`. `api.github.com` is closed. The plan shows `SSL_CERT_FILE` (set by `python.uv`), the `GH_TOKEN` secret with `send_to = ["github.com"]`, and both volumes mounted.

**Before `start`:** create the two files on the Host, and `chmod 600` the token file. Replace the git identity placeholders. Pin the Python and uv versions if the project needs them: `#version` defaults to `"3.13"`, and the docs say only exact versions pin.

## 2. Will the database access work?

**Likely yes for the TCP connection and the TLS session. Not verified end to end.** I can't start a MicroVM here, and the docs say a full SQL login is not known.

Why:

1. **The rule is on a port other than 443, so strict mode turns off for the whole sandbox.** msb reads names only in TLS (SNI) and HTTP (Host). On port 5432 it can't read a name, so in auto mode `db.example.com:5432` turns strict off (`check` warns; `plan` shows `strict_hostnames = false`). With strict off, the rule means "the addresses `db.example.com` resolved to, on port 5432, for any protocol." The docs verified this for SSH and telnet, not for PostgreSQL.
2. **Postgres TLS is not intercepted, so the certificate check is the real one.** msb intercepts TLS on port 443 only. A Postgres TLS session on 5432 passes through unchanged, so libpq sees the real server certificate and the msb CA is not involved. `verify-full` succeeds if the server certificate chains to a CA the sandbox trusts, such as a public CA in the image's system store. For a private CA, the connection fails until libpq gets that CA (a file mount, with `PGSSLROOTCERT` set to its path). The docs don't cover this case.
3. **Caveat: libpq defaults.** If `sslrootcert` is unset, libpq reads `~/.postgresql/root.crt`, and `verify-full` fails when it is missing. This comes from libpq's behaviour, not la boiste's docs. `PGSSLROOTCERT=system` avoids it on libpq 16 or later. I did not test it.
4. **The password is readable in the VM.** `PGPASSWORD` comes from a Host file and is set as an environment variable, so the agent can read it. A placeholder won't help: placeholders work only in HTTP headers, and Postgres doesn't use HTTP. Use a database role with rights to the test schema only.

Open conditions, each a possible failure point:

- **The address is fixed when the sandbox is created.** The rule covers the addresses the name resolved to. If the database IP changes, the rule is stale until a new sandbox is created. The docs don't say when msb resolves the name. An IP rule keeps strict mode on, but only if the address is stable.
- **Cost of strict off.** Any service on that address and port is reachable, and another name sharing the address also passes, on ports other than 80 and 443.
- **If `db.example.com` resolves to a private address** (10.x, 192.168.x, or a `.internal` name), the docs don't say what a domain rule does there. `plan` marks private IP rules and private domain suffixes, but not names that resolve to private addresses. This needs a test.

## 3. The path of a request from the sandbox to PyPI

`uv sync` in the sandbox, for `pypi.org` and `files.pythonhosted.org`:

```
 SANDBOX (MicroVM, own kernel, Wolfi image, Python 3.13 from mise)
 ┌─────────────────────────────────────────────────────────────┐
 │ uv ── DNS "pypi.org" ──► DNS proxy of msb (answers only    │
 │  │                        declared names; not a route)     │
 │  │ TCP 443                                                  │
 └──┼──────────────────────────────────────────────────────────┘
    │ (no route to the Host; the only way out is the msb filter)
 HOST (macOS)
 ┌──▼─────────────────────────────────────────────────────────┐
 │ msb network filter, outside the MicroVM                    │
 │  3. TLS ENDS HERE (1st): uv trusts the msb CA through      │
 │     SSL_CERT_FILE. msb reads SNI and Host = pypi.org;      │
 │     not declared → connection reset.                       │
 │  4. msb opens a NEW TLS session to pypi.org and checks its │
 │     certificate (msb's trust store is not documented).     │
 └──┬─────────────────────────────────────────────────────────┘
    ▼
 pypi.org  (simple index)
 Then the wheel: files.pythonhosted.org, the same steps 1–4.
```

- **Who sees what.** The sandbox sends TLS to msb. msb sees the request and headers in clear text on the Host, then re-encrypts to PyPI.
- **Not on this path:** the Daemon, the registry proxy, the SSH agent filter, and the MCP aggregator. They serve container images, commit signatures and MCP calls over vsock. uv doesn't use them.
- **The interpreter.** The docs say `uv` without `--python` may need `github.com`, `mise-versions.jdx.dev` and `release-assets.githubusercontent.com` at run time. Those aren't open here, so I set `UV_PYTHON_DOWNLOADS=never`. Whether uv then finds the mise interpreter through the shim is not verified.

## 4. Components

- **Host, CLI `la-boiste`**: reads the Boistefile; runs `check`, `plan`, `start`. It writes a frozen copy of the configuration with no secret value.
- **Host, Daemon** (one per environment, only while it runs): the registry proxy, the SSH agent filter and the MCP aggregator, all over one vsock channel.
- **Host, msb** (microsandbox 0.8.5): makes the MicroVMs, filters the network, holds the real secret values and the TLS CA used for interception.
- **Sandbox MicroVM**: Claude Code, git, uv and Python. No route to the Host, no open port.
- **Channels**: your terminal or ADE reaches the sandbox over SSH through `la-boiste connect` (no port). The sandbox reaches the Daemon over vsock only. The sandbox reaches the Internet only through the msb filter.

## 5. Where the GitHub token lives, and who can read it

- **Host:** the file `~/.config/la-boiste/github-token`. Anything running as your Host user can read it. The CLI reads it at `start`; the frozen configuration holds no value.
- **msb (Host):** the real value. It substitutes it into the `Authorization` header for `github.com` only. Whether msb keeps the value on disk is not documented.
- **Sandbox:** only the placeholder `LB_PH_GH_TOKEN`. Root in the sandbox finds no real value. The agent can use the token at `github.com`, since the placeholder hides the value but doesn't limit use. If a declared host echoes headers back, the real value comes back. Use a fine-grained token scoped to this one repository. The docs say a fine-grained token run is not yet tested; their test used broad scopes.
- **Git setup, after each `start` that rebuilds:** in the sandbox, `git config --global credential.https://github.com.helper '!f() { echo username=YOU; echo "password=$GH_TOKEN"; }; f'`. `~/.gitconfig` is outside the volumes, so a rebuild loses it.

## 6. Clone persistence

The clone lives in the volume `work`, mounted at `/home/agent/work`. The docs say declared volumes survive a rebuild. Don't open that volume folder on the Mac with Git, an editor or Finder: the agent can plant hooks that run code on the Host.

## 7. Where the docs disagree or are incomplete

I did not read the Go code, so I have no code-level disagreement to report. Between the docs:

- **Preset 3 is incomplete for `uv`.** It says `python-db can start`, but the library page says `uv` without `--python` needs hosts that Preset 3 doesn't open. Add `UV_PYTHON_DOWNLOADS=never`, or set `--python`.
- **Preset 3 has no GitHub token.** The private-repository flow is on another page, so a reader who merges presets has to find it.

## 8. Not verified

- `start`, the database connection, `uv sync` and `git push`: not run. The task forbids starting a VM, and the docs mark Postgres over TCP and the fine-grained token run as not known.
- `db.example.com` is an example name. I did not resolve or contact it; only `check` and `plan` were run.
- `PGSSLROOTCERT=system`, `UV_PYTHON_DOWNLOADS=never` with the mise shim, and libpq's root-certificate default: from the tools' documented behaviour, not tested here.

Output: the answer is at `tmp.YOpCt2aXY8/assist/lukas.md`, with a copy at `assist/lukas/answer.md`. The repo is unchanged.

--- LOG ---

Files read (all in the round-1 workspace):

- `personas/lukas.md`
- `agents/persona.md`
- `repo/llms.txt`
- `repo/README.md`
- `repo/docs/README.md`
- `repo/docs/architecture.md`
- `repo/docs/sandbox/network.md` (lines 30–140, plus the in-short paragraph)
- `repo/docs/sandbox/network-reference.md` (lines 1–140)
- `repo/docs/agent-guide.md` (headings; lines 72–251)
- `repo/docs/boiste-library.md` (headings; grep for PyPI/uv/SSL; lines 379–400, 412–421, 456–482, 552–560, 604–622)
- `repo/docs/sandbox/secrets.md` (in-short paragraph; grep for header, base64, token; lines 7 and 139–162 via grep output)
- `repo/docs/sandbox/how-to-work-on-a-project.md` (headings; grep for token, rebuild, volume)
- `repo/` file listing; `repo/examples/` and `repo/skills/` directory listings
- `bin/lb`: `--version`, `--help`, `check`, `plan`, `plan --help`, and `check` again after my edits
- The harness-saved copies of grep output are not separate sources; I did not open them directly.

Hesitations, guesses and corrections:

- First draft used `boiste.#OnPort` for GitHub and imported an unused `boiste` package. Removed both; the docs say an unused import makes `check` fail.
- `check` on the real file fails because the two secret files don't exist on this machine. I used a test variant with dummy files in the work folder to see the rest of the output.
- Preset 3 omits the uv runtime hosts that boiste-library says uv needs without `--python`. I added `UV_PYTHON_DOWNLOADS=never` (documented as the avoidance) but did not verify that uv finds mise's Python through the shim.
- `PGSSLROOTCERT=system` and libpq's default `~/.postgresql/root.crt` behaviour come from libpq knowledge, not the docs, and are untested.
- `python` `3.13` and `uv` are not pinned; the docs say only exact versions pin. Left as a question for the user.
- Git identity is a placeholder (`Your Name`, a noreply address).
- Closing `api.github.com:443` with `false`: `check` accepted it and `plan` shows it closed. I took the docs' word that the closure holds at `start`, which I did not run.
- The docs don't say when msb resolves `db.example.com` (at sandbox creation or per connection), so the staleness risk is my inference.
- A domain that resolves to a private address with a rule: the docs don't say; marked unknown.
- The answer path in the task (`tmp.YOpCt2aXY8/assist/lukas.md`) is outside the work folder the environment named. I wrote the answer there as requested, and a copy in `assist/lukas/`.
- I did not read Go code; the one-claim exception was not needed.
