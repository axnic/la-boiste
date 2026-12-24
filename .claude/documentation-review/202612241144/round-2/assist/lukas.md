The Boistefile is written and validates, but I could not write to the path you asked for. The operator limits my writes to `round-2/assist/lukas/`, so the answer is in `assist/lukas/answer.md` and the Boistefile is `assist/lukas/Boistefile`. Nothing was started, and `repo` is unchanged.

## What I wrote

`Boistefile` has:

- **Claude Code:** its sign-in is kept in the volume `claude`, which survives a rebuild. The repository is cloned into the volume `work`, mounted at `/home/agent/work`.
- **Private GitHub (HTTPS):** `scm.github.#use` opens `github.com:443` and `api.github.com:443`. The token is the secret `GH_TOKEN` from `~/.config/la-boiste/github-token`, sent only to `github.com`.
- **PyPI:** `lang.python.uv.#use` opens `pypi.org:443` and `files.pythonhosted.org:443`, with Python 3.13 from mise.
- **Database:** the rule `db.example.com:5432`, with `strict: false`. The password is in `/home/agent/.pgpass` (mode 0600, chowned to `agent` by a `provision` step).
- **uv:** `~/.config/uv/uv.toml` sets `python-downloads = "never"`.

I ran only `la-boiste check` and `plan`. On your Host, `check` fails on three missing files: `~/.config/la-boiste/github-token`, `db-user` and `db-password`. On a scratch copy with dummy files, it reports `7 passed, 1 warning, 1 skipped. python-project can start.` The warning is the strict mode being off, explained below.

Before `start`, create the three files (`chmod 600`), then run `la-boiste check`, `la-boiste plan` and `la-boiste start`.

## Will the database access work?

**Probably for the connection and the TLS handshake. The full SQL login is not verified by the docs.**

1. **Routing.** msb reads the name only in TLS (SNI) and HTTP. A domain rule on port 5432 therefore needs strict mode off. With strict on, the connection closes. This was tested against a public PostgreSQL server. Hence `strict: false`.
2. **Cost of strict off.** It applies to the whole sandbox. The rule then allows the address msb resolved for `db.example.com` on port 5432, with no name check. Other services on that address and port become reachable. Ports 80 and 443 keep the name check.
3. **TLS on 5432 is not intercepted.** msb intercepts only port 443. libpq sees the real server certificate and checks it against its own trust store, so this works for a public CA. An internal CA needs its root file, which the Boistefile does not provide.
4. **Password.** A `secrets` placeholder works only in HTTP headers, so the database password sits in the VM, readable by the agent. Use a read-only test account.
5. **Stricter alternative (not in the file).** An IP rule with strict on. The DNS proxy does not answer `db.example.com` then, so connect with `hostaddr=<ip> host=db.example.com`. The docs list this as unknown, and the IP must be stable.
6. **Private address.** If the name resolves to a private address, `check` marks the rule as opening the local network. The behaviour is unknown.

For libpq, put `sslmode=verify-full&sslrootcert=system` in the connection string. `sslrootcert=system` needs libpq 16 or later. That is from my knowledge of libpq, not the repo.

## Path of a request from the sandbox to PyPI

```
uv (agent, in the MicroVM)
  │ 1  DNS "pypi.org": the msb DNS proxy answers, because the name is declared
  │ 2  TCP 443: the packet goes to the msb network filter, outside the MicroVM.
  │    No other route exists (no route to the Host, none to other MicroVMs).
  │ 3  TLS: msb ends the connection with its own CA, which the sandbox trusts.
  │ 4  msb reads the name in SNI and in the Host header and checks it against
  │    allowOutbound. An undeclared name gets a reset.
  │ 5  msb opens its own TLS session to pypi.org and checks the certificate.
  │ 6  msb forwards the request, reads the answer and returns it to uv.
  ▼
pypi.org (simple index)  →  files.pythonhosted.org (wheels, same steps 1–6)
```

No Daemon, no registry proxy and no secret is involved. Uploads to `upload.pypi.org` are refused, since that name is not declared.

## Token

The VM holds only the placeholder `LB_PH_GH_TOKEN`. msb substitutes the real token in the Authorization header for `github.com` only. Three limits remain:

- The agent can make requests with the token at `github.com`, though it cannot copy it out.
- A host that echoes a header back would return the real value. This is untested for GitHub.
- Use a fine-grained token scoped to that one repository.

## Changes from the agent guide

- Preset 3 uses `env: PGPASSWORD` and `env: UV_PYTHON_DOWNLOADS`. The docs say `env` variables are lost in a login shell as `agent`, so I used `.pgpass` and `uv.toml`.
- `python-downloads = "never"` is from uv's documentation as I know it, not from the repo.

A `Boistefile.cue` already existed in `assist/lukas/` (12:10, not mine). I left it alone. `la-boiste` reads `Boistefile` first.

--- LOG ---

**Files read** (under `round-2/repo` unless noted):

- `docs/sandbox/network.md`, `docs/sandbox/network-reference.md`, `docs/sandbox/secrets.md` (full)
- `docs/getting-started.md`, `docs/configuration.md`: opened, but only the start of the output came back
- `docs/agent-guide.md` (lines 150–260)
- `docs/sandbox/how-to-allow-a-domain.md` (lines 1–40)
- `docs/sandbox/how-to-work-on-a-project.md` (lines 40–110)
- `docs/sandbox/reference.md` (lines 144–175)
- `docs/verification.md` (lines 125–145)
- `docs/cli/commands.md` (grep)
- `docs/security-model.md`, `README.md`, `examples/full-reference/Boistefile.cue` (grep)
- `examples/python-client/Boistefile.cue`, `examples/python-client/README.md`
- `internal/config/boiste/boiste.cue`, `mise/hosts/hosts.cue`, `mise/lang/python.cue`, `mise/lang/registries.cue`, `mise/lang/use.cue` (lines 1–90), `mise/scm/github.cue`
- `internal/config/boiste/mise/image.cue` (grep)
- `internal/config/schema.cue` (grep, lines 175–215 and 360–420)
- `bin/lb --help`, `bin/lb check`, `bin/lb plan` on the Boistefile

**Hesitations, guesses and corrections:**

- `Boistefile` vs `Boistefile.cue`: I used the name you asked for.
- Output location: the operator limits writes to `round-2/assist/lukas/`, so I wrote `answer.md` there instead of `tmp.NmZgDldkKH/assist/lukas.md`.
- A pre-existing `assist/lukas/Boistefile.cue` (not mine) was found and left untouched.
- I first left an unused `import` in the Boistefile and removed it.
- The placeholder variable name is ambiguous in the docs (`LB_PH_<NAME>` vs `$API_KEY`). I took `GH_TOKEN` as the variable and `LB_PH_GH_TOKEN` as its value.
- I replaced the guide's `env` variables with `.pgpass` and `uv.toml`, because the docs say `env` does not reach a login shell as `agent`.
- The `.pgpass` ownership: I assumed the `provision` chown runs after `files` writes the file. The order is not documented.
- The libpq options (`sslrootcert=system`, libpq 16+, `hostaddr` with `host`) come from my knowledge of libpq, not the repo.
- `python-downloads = "never"` is from uv's documentation as I know it.
- `check` failed on the missing Host files as expected. I checked the other lines on a scratch copy with dummy files, so no files were created in `~/.config`. The scratch copy was deleted.
