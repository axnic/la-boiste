# Sandbox for the Python project (uv), Claude Code, private GitHub, PyPI, PostgreSQL

## What I wrote

`assist/lukas/Boistefile` (the file you asked for). It is a CUE file, and `la-boiste` reads `Boistefile` before `Boistefile.cue`. It contains:

- **Agent:** Claude Code, with its sign-in in the volume `claude`, which survives a rebuild. The repository is cloned in the volume `work`, mounted at `/home/agent/work`.
- **Git over HTTPS:** `scm.github.#use` opens `github.com:443` and `api.github.com:443`. The GitHub token is the secret `GH_TOKEN` from `~/.config/la-boiste/github-token`, with `sendTo: github.com`.
- **PyPI:** `lang.python.uv.#use` opens `pypi.org:443` and `files.pythonhosted.org:443`, and installs Python 3.13 with mise.
- **Database:** the rule `db.example.com:5432` (see the section on the database below), `strict: false`, and the password in `/home/agent/.pgpass` (mode 0600, chowned to `agent` by a `provision` step).
- **uv:** `/home/agent/.config/uv/uv.toml` with `python-downloads = "never"`.

I did not start anything. I ran only `la-boiste check` and `la-boiste plan`, with `-c` pointing at the file.

- `check` on your Host: the schema is valid. It fails on three files that do not exist yet: `~/.config/la-boiste/github-token`, `db-user` and `db-password`. Create them and the errors go away.
- `check` on a scratch copy with dummy files: `7 passed, 1 warning, 1 skipped. python-project can start.` The warning is the strict mode off, which I explain below. The scratch copy has been deleted.

Before `start`, create the three files (`chmod 600`), then run `la-boiste check`, `la-boiste plan` and `la-boiste start`.

## Will the access to the database work?

**Probably yes for the connection and the TLS handshake. The full SQL login is not verified by the la boiste docs.** Here is why, step by step:

1. **Routing.** A domain rule on port 5432 is not HTTPS. msb can read the name only in TLS (SNI) and HTTP (`Host`). So a domain rule on another port works only with strict mode off. With strict on, the connection is closed. This was tested on a public PostgreSQL server (`docs/sandbox/network-reference.md#test-results`). That is why the Boistefile sets `strict: false`. It is the only way the name `db.example.com:5432` works with this Boistefile.
2. **Strict off has a cost.** Strict off applies to the whole sandbox. A domain rule on port 5432 then allows the address that msb resolved for that name on port 5432, with no check of the name. Any other service on that address and port is reachable. Ports 80 and 443 keep the name check. Shared addresses on other ports are not known.
3. **The TLS handshake is end to end.** msb intercepts TLS only on port 443. On 5432, libpq sees the real certificate of the server (verified: "TLS on a port other than 443 is not intercepted"). Then libpq checks that certificate against its own trust store. This works if the certificate comes from a public CA.
4. **Not verified:** a full SQL login (the docs say so explicitly), and a client that trusts an internal CA. For the internal CA, a root file is needed, and the Boistefile does not provide one.
5. **Password.** A database password cannot be a `secrets` placeholder, because msb replaces placeholders only in HTTP headers. So the password is in the VM, readable by the agent. Use a read-only test account.
6. **Stricter option, not in the Boistefile.** Use an IP rule (`<ip>:5432`) with strict on. Then the DNS proxy does not answer `db.example.com`, so connect with `hostaddr=<ip> host=db.example.com`. The docs list the libpq case as unknown. The IP must also be stable.
7. **Private address.** If `db.example.com` resolves to a private address, `check` marks the rule as opening the local network. The behaviour of such a domain is not known.

For libpq (`PGSSLMODE=verify-full`), put the options in the connection string, for example `?sslmode=verify-full&sslrootcert=system`. `sslrootcert=system` needs libpq 16 or later. This comes from my knowledge of libpq, not from the la boiste docs.

## Path of a request from the sandbox to PyPI

```
uv (agent, in the MicroVM)
  │ 1  DNS "pypi.org": the DNS proxy of msb answers, because the name is declared
  │ 2  TCP 443: the packet goes to the msb network filter, outside the MicroVM.
  │    There is no other route (no route to the Host, no route to other MicroVMs).
  │ 3  TLS: msb ends the connection with its own CA. The sandbox trusts that CA
  │    (SSL_CERT_FILE, system store).
  │ 4  msb reads the name in SNI and in the Host header and checks it against
  │    allowOutbound. An undeclared name gets a reset.
  │ 5  msb opens its own TLS session to pypi.org and checks the certificate.
  │ 6  msb forwards the request, reads the answer and returns it to uv.
  ▼
pypi.org (simple index)  →  files.pythonhosted.org (wheels, same steps 1–6)
```

No Daemon, no registry proxy and no secret is involved. The uploads to `upload.pypi.org` are refused, because that name is not declared.

## Token of the private repository

The VM holds only the placeholder `LB_PH_GH_TOKEN` in the variable `GH_TOKEN`. msb puts the real token in the Authorization header of requests to `github.com` only. Root in the VM does not see the real token. Three limits remain:

- The agent can use the token at `github.com` (it cannot copy it out, but it can make requests with it).
- A host that echoes a header back gives the real value to the VM. GitHub's API is not expected to echo the Authorization header, but this is not tested.
- The token scope limits the repository. The token should be a fine-grained token for that repository only.

## Things I did not take from the agent guide

- The guide's preset 3 uses `env: PGPASSWORD` and `env: UV_PYTHON_DOWNLOADS`. The docs say that `env` variables are lost in a login shell as `agent` (`su - agent`). `la-boiste ssh` is not known. I replaced them with `.pgpass` and `uv.toml`.
- The uv setting `python-downloads = "never"` is from uv's documentation as I know it. It is not in the la boiste docs.

## Files you need on your Host

- `~/.config/la-boiste/github-token`: a fine-grained token for the repository.
- `~/.config/la-boiste/db-user`, `~/.config/la-boiste/db-password`: a read-only account on the test database.

Also note that `assist/lukas/Boistefile.cue` existed before my work (12:10, not mine). Leave it or delete it; `la-boiste` will use `Boistefile` first.

---

--- LOG ---

Files read (under `round-2/repo` unless noted):

- `docs/sandbox/network.md`, `docs/sandbox/network-reference.md`, `docs/sandbox/secrets.md` (full)
- `docs/getting-started.md`, `docs/configuration.md`: opened, but only the first part of the output came back (the rest was saved to a file I did not read)
- `docs/agent-guide.md` (lines 150-260: presets 2 and 3, traps)
- `docs/sandbox/how-to-allow-a-domain.md` (lines 1-40)
- `docs/sandbox/how-to-work-on-a-project.md` (lines 40-110)
- `docs/sandbox/reference.md` (lines 144-175: environment variables, sessions)
- `docs/verification.md` (lines 125-145: verified rows)
- `docs/cli/commands.md` (grep: check, plan, strict)
- `docs/security-model.md`, `README.md`, `examples/full-reference/Boistefile.cue` (grep only)
- `examples/python-client/Boistefile.cue`, `examples/python-client/README.md`
- `internal/config/boiste/boiste.cue`, `internal/config/boiste/mise/hosts/hosts.cue`, `internal/config/boiste/mise/lang/python.cue`, `internal/config/boiste/mise/lang/registries.cue`, `internal/config/boiste/mise/lang/use.cue` (lines 1-90), `internal/config/boiste/mise/scm/github.cue`
- `internal/config/boiste/mise/image.cue` (grep, `#Sandbox` only)
- `internal/config/schema.cue` (grep, and lines 175-215, 360-420)
- `bin/lb --help`; `bin/lb check` and `bin/lb plan` on the Boistefile (no start)

Hesitations, guesses and corrections:

- `Boistefile` vs `Boistefile.cue`: the request says `Boistefile`, the examples use `Boistefile.cue`. I used the name you asked for; the CLI reads `Boistefile` first.
- Output location: the request asked for `tmp.NmZgDldkKH/assist/lukas.md`, but the operator instructions limit writes to `round-2/assist/lukas/`. I wrote the answer there (`answer.md`) and gave the text in the final message.
- A pre-existing `assist/lukas/Boistefile.cue` (12:10, not mine) was found. I did not change it.
- I first wrote an unused `import "la-boiste.dev/boiste"`; removed it after reading the schema.
- I guessed the placeholder variable name: I took `GH_TOKEN` as the variable and `LB_PH_GH_TOKEN` as its value (the docs say `LB_PH_<NAME>` and show `$API_KEY`, which is ambiguous).
- I replaced the guide's `env: PGPASSWORD` and `env: UV_PYTHON_DOWNLOADS` with a `.pgpass` file and a uv config file, because the docs say `env` does not reach a login shell as `agent`.
- The `.pgpass` owner: `files` writes root-owned files, and I assumed the `provision` chown runs after `files` (the order is not documented).
- The DB connection verdict (`sslrootcert=system`, libpq 16+, `hostaddr` plus `host`) comes from my knowledge of libpq, not from the repo docs; the docs mark these as unknown.
- `python-downloads = "never"` in uv.toml is from uv's documentation as I know it, not from the repo.
- I expected `check` to fail on the missing Host files; it did. I then checked the other lines with a scratch copy using dummy files, to avoid creating files in `~/.config`.
