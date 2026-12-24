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

- `check` on the real file fails with two errors: `~/.config/la-boiste/github-token` and `db-password` do not exist on this machine. Expected, and it is the only failure.
- `check` on the test variant (the same file, secrets pointing to dummy files in the work folder): `7 passed, 1 warning, 1 skipped. python-uv-pg can start.` The warning is strict mode off, from `db.example.com:5432`. This matches the result that the agent guide gives for Preset 3.
- `plan`: `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` `allow_outbound` is `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `db.example.com:5432`, `github.com:443`, `pypi.org:443`, `files.pythonhosted.org:443`. `api.github.com` is closed. The plan shows `SSL_CERT_FILE` (set by `python.uv`), the `GH_TOKEN` secret with `send_to = ["github.com"]`, and the two volumes mounted.

**Before `start`:** create the two files on the Host. `chmod 600` the token file. Put the real values in place of the placeholders in `#mise.git`, and pin the Python and uv versions if the project needs them (`#version` defaults to `"3.13"`, and the docs say only exact versions pin).

## 2. Will the database access work?

**Likely yes for the TCP connection and the TLS session. Not verified end to end**: I can't start a MicroVM here, and the docs say a full SQL login is not known.

Why:

1. **The rule is on a port other than 443, so strict mode turns off for the whole sandbox.** msb reads names only in TLS (SNI) and HTTP (Host). On port 5432 it can't read a name, so in auto mode `db.example.com:5432` turns strict off (`check` warns; `plan` shows `strict_hostnames = false`). With strict off, the rule means "the addresses that `db.example.com` resolved to, on port 5432, for any protocol". The docs verified this for SSH and telnet on other ports, not for PostgreSQL.
2. **Postgres TLS is not intercepted, so the certificate check is the real one.** msb intercepts TLS on port 443 only. A Postgres TLS session on 5432 goes through unchanged, so libpq sees the real server certificate. The msb CA is not involved. `verify-full` therefore succeeds if the server certificate chains to a CA that the sandbox trusts (a public CA in the image's system store). If the database uses a private CA, the connection fails until you give libpq that CA (a file mount, then `PGSSLROOTCERT` set to its path). The docs do not cover this case.
3. **Caveat: libpq defaults.** If `sslrootcert` is not set, libpq reads `~/.postgresql/root.crt`, and `verify-full` fails when that file is missing. This is from libpq's documented behaviour, not from la boiste's docs. `PGSSLROOTCERT=system` avoids it on libpq 16 or later. I did not test it.
4. **The password is in the VM.** `PGPASSWORD` is read from a Host file and set as an environment variable. The agent can read it. A placeholder would not help: placeholders work only in HTTP headers, and Postgres does not use HTTP. Use a database role with rights to the test schema only.

Conditions and open points, each one a reason the access could fail:

- **The address is fixed when the sandbox is created.** The rule covers the addresses that the name resolved to. If the database IP changes, the rule is stale until a new sandbox is created. The docs don't say when msb resolves the name. An IP rule (`203.0.113.10:5432`, a placeholder address) keeps strict mode on, but only if the address is stable.
- **The cost of strict off.** Any service on that address and port is reachable, and another name that shares the address also passes, on ports other than 80 and 443. The docs verified this for SSH on a real forge.
- **If `db.example.com` resolves to a private address** (10.x, 192.168.x, or a `.internal` name), the docs don't say what a domain rule does. `plan` marks only private IP rules and the private domain suffixes, and a name that resolves to a private address is not marked. This needs a test.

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

- **Who sees what.** The sandbox sends TLS to msb. msb sees the request and the headers in clear text, on the Host. Then msb re-encrypts to PyPI.
- **Not on this path:** the Daemon, the registry proxy, the SSH agent filter, and the MCP aggregator. They serve container images, commit signatures and MCP calls over vsock. `uv` does not use them.
- **The Python interpreter.** The docs say `uv` with no `--python` may need `github.com`, `mise-versions.jdx.dev` and `release-assets.githubusercontent.com` at run time. Those are not open here, so I set `UV_PYTHON_DOWNLOADS=never`. Whether uv then finds the mise interpreter through the shim is not verified.

## 4. Components (the components, in short)

- **Host, CLI `la-boiste`**: reads the Boistefile, `check`, `plan`, `start`. It writes a frozen copy of the configuration with no secret value.
- **Host, Daemon** (one per environment, runs only while the environment runs): the registry proxy, the SSH agent filter and the MCP aggregator, all over one vsock channel.
- **Host, msb** (microsandbox 0.8.5): makes the MicroVMs, filters the network, holds the real secret values, and holds the TLS CA for interception.
- **Sandbox MicroVM**: Claude Code, git, uv and Python. It has no route to the Host and no open port.
- **Channels**: the ADE or your terminal reaches the sandbox over SSH through `la-boiste connect` (no port). The sandbox reaches the Daemon over vsock only. The sandbox reaches the Internet only through the msb filter.

## 5. Where the GitHub token lives, and who can read it

- **Host:** the file `~/.config/la-boiste/github-token`. Anything running as your Host user can read it. The CLI reads it at `start`, and the frozen configuration holds no value.
- **msb (Host):** the real value, and it substitutes it in the `Authorization` header for `github.com` only. Whether msb keeps the value on disk is not documented.
- **Sandbox:** only the placeholder `LB_PH_GH_TOKEN`. Root in the sandbox finds no real value. The agent can use the token at `github.com` (the placeholder hides the value, it does not limit use). If a declared host echoes headers back, the real value comes back. Use a fine-grained token scoped to this one repository. The docs say a fine-grained token run is not yet tested; their test used broad scopes.
- **Git setup, after each `start` that rebuilds:** in the sandbox, `git config --global credential.https://github.com.helper '!f() { echo username=YOU; echo "password=$GH_TOKEN"; }; f'`. `~/.gitconfig` is outside the volumes, so it is lost on a rebuild.

## 6. Clone persistence

The clone lives in the volume `work`, mounted at `/home/agent/work`. The docs say declared volumes survive a rebuild. Do not open that volume folder on the Mac with Git, an editor or Finder: the agent can plant hooks that run code on the Host.

## 7. Where the architecture page and the code disagree

I did not read the Go code, so I have no code-level disagreement to report. Between the docs themselves:

- **Preset 3 is incomplete for `uv`.** It says `python-db can start`, but the library page says `uv` without `--python` needs hosts that Preset 3 doesn't open. Add `UV_PYTHON_DOWNLOADS=never` or set `--python`.
- **Preset 3 has no GitHub token.** The private-repository flow is in another page, so a reader who merges presets must find it.

## 8. Not verified, and why

- `start`, the database connection, `uv sync` and `git push`: not run. The task forbids starting a VM. The docs say the same for each step: Postgres over TCP is "not known"; a fine-grained token run is "not known".
- The DNS name `db.example.com` is an example name. I did not resolve it or contact it (only `check` and `plan` were run).
- `PGSSLROOTCERT=system`, `UV_PYTHON_DOWNLOADS=never` with the mise shim, and the libpq root-certificate default: from the tools' documented behaviour, not tested here.

--- LOG ---

Files read (all in the round-1 workspace):

- `personas/lukas.md`
- `agents/persona.md`
- `repo/llms.txt`
- `repo/README.md`
- `repo/docs/README.md`
- `repo/docs/architecture.md`
- `repo/docs/sandbox/network.md` (lines 30–140, and the in-short paragraph)
- `repo/docs/sandbox/network-reference.md` (lines 1–140)
- `repo/docs/agent-guide.md` (headings; lines 72–251)
- `repo/docs/boiste-library.md` (headings; grep for PyPI/uv/SSL; lines 379–400, 412–421, 456–482, 552–560, 604–622)
- `repo/docs/sandbox/secrets.md` (in-short paragraph; grep for header, base64 and token; lines 7 and 139–162 via grep output)
- `repo/docs/sandbox/how-to-work-on-a-project.md` (headings; grep for token, rebuild, volume)
- `repo/` file listing (`find`, `ls`); `repo/examples/` and `repo/skills/` directory listings
- `bin/lb`: `--version`, `--help`, `check`, `plan`, `plan --help`, `check` again after my edits
- Harness-saved copies of the grep output (tool-results) are not separate sources; I did not open them directly.

Hesitations, guesses and corrections:

- First draft used `boiste.#OnPort` for GitHub and imported an unused `boiste` package. Removed both (the docs say an unused import makes `check` fail).
- `check` on the real file fails because the two secret files don't exist on this machine. I used a test variant with dummy files in the work folder to see the rest of the output.
- Preset 3 omits the uv runtime hosts that boiste-library says uv needs without `--python`. I added `UV_PYTHON_DOWNLOADS=never` (documented as the avoidance) but did not verify that uv finds mise's Python through the shim.
- `PGSSLROOTCERT=system` and libpq's default `~/.postgresql/root.crt` behaviour come from libpq knowledge, not from the docs, and are untested.
- `python` `3.13` and `uv` are not pinned; the docs say only exact versions pin. Left as a question for the user.
- Git identity is a placeholder (`Your Name`, a noreply address).
- Closing `api.github.com:443` with `false` in `allowOutbound`: `check` accepted it and `plan` shows it closed; I took the docs' word that the closure works at `start`, which I did not run.
- The docs don't say when msb resolves `db.example.com` (at sandbox creation, or per connection), so the staleness of a rule is a guess.
- A domain that resolves to a private address with a rule: the docs don't say; marked as unknown.
- The answer path given in the task (`tmp.YOpCt2aXY8/assist/lukas.md`) is outside the work folder the environment named. I wrote the answer there, as requested, and a copy in `assist/lukas/`.
- Did not read Go code: the one-claim exception was not needed.
