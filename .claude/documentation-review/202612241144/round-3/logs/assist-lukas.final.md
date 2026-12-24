# py-db sandbox: Boistefile, database access, path to PyPI

**Status.** Stage A is done: the Boistefile is written and `check` and `plan` ran. Stage B (`start`, `uv sync`, the tests, `git push`, rebuild) is not done. I cannot start a VM here, so nothing below is verified by a run.

## 1. The Boistefile

File: `assist/lukas/Boistefile.cue`. What it declares:

- **Claude Code** (`agentic.claude`), with its sign-in in the volume `claude`.
- **GitHub over HTTPS** (`scm.github`): `github.com:443` and `api.github.com:443`. The token is the secret `GH_TOKEN` from `~/.config/la-boiste/github-token`, with `sendTo: github.com`.
- **Python**: `lang.python.uv` pinned to uv 0.14.0 and Python 3.13.18 (mise). The product opens `pypi.org:443` and `files.pythonhosted.org:443`. `UV_PYTHON_DOWNLOADS=never`, so uv uses mise's Python and downloads none.
- **Database**: the domain rule `db.example.com:5432`.
- **`/home/agent/.pgpass`**, owned by `agent`, mode `0600`, built from `~/.config/la-boiste/db-password`.
- **Volume `work`** mounted at `/home/agent/work`: the clone, which survives a rebuild.

Results:

- `check` on the deliverable, today: 2 errors. The two files in `~/.config/la-boiste/` do not exist yet. This is expected.
- `check` on a copy with dummy files (`assist/lukas/check/`): **7 passed, 1 warning, 1 skipped, "py-db can start"**. The warning is that strict mode is off because of the database rule.
- `plan`: 3 to add, 1 to build. `strict_hostnames = false`. The allow list has 8 rules, one of them marked "needs strict off".

**You must do before `start`:**

1. Replace `Your Name` and `you@example.com` in `#mise.git`.
2. Replace `your_db_user` with the database role.
3. Create `~/.config/la-boiste/github-token` (a fine-grained token on this one repository) and `~/.config/la-boiste/db-password`. I did not read or write either.

**Defaults I chose:**

- uv and Python are pinned to the versions that the documentation ran. `check` does not verify that mise has them.
- Claude Code is not pinned: the documentation says agent CLIs are never pinned.
- `strict` is left unset, as the agent guide asks. The database rule turns it off anyway.
- I did not add the GitHub release hosts from the agent guide's preset 3, because `UV_PYTHON_DOWNLOADS=never` makes uv skip the Python download.

## 2. Will the database access work?

**Probably at the network level. Not proven end to end.** The documentation does not cover a full PostgreSQL login over TLS.

Why:

- **The rule forces strict mode off for the whole machine.** `db.example.com:5432` is a domain rule on a port other than 443. With strict off, msb resolves the name and passes TCP to that address on port 5432. The docs tested this only with a PostgreSQL `SSLRequest` to a public server, which answered `N` (no TLS). Once the server speaks TLS, the handshake is not documented.
- **TLS is not intercepted on 5432.** The docs verified that msb intercepts TLS only on 443. So the PostgreSQL TLS handshake, after the server answers `S`, goes straight to your server. The client sees your real certificate and msb's CA plays no part. This is the main reason I expect it to work.
- **Certificate trust.** The sandbox trusts the system bundle (the Wolfi roots plus msb's CA). A certificate from a public CA validates. A private or corporate CA does not, unless you add it. Mount the CA file read-only at `/home/agent/.postgresql/root.crt`, the libpq default. This is untested.
- **`sslmode`.** libpq's default is `prefer`, which silently falls back to plaintext if TLS fails. Put `sslmode=verify-full` in every connection string.
- **Password.** `.pgpass` is in the VM, readable by the agent. A password is not a placeholder: placeholders work only in HTTP headers. Use a role with few rights.
- **Private address.** If `db.example.com` resolves to a private address, the docs say the rule is not marked and the behaviour is unknown. `check` does not warn about it. An IP rule such as `10.x.x.x:5432` keeps strict mode on. The docs tested that with `SSLRequest`, and `check` warns about the local network instead.
- **The cost of strict off.** Any other name on the same address passes on ports other than 80 and 443. Acceptable for a test database only if you accept it.

First test, once the sandbox runs: `psql "postgresql://your_db_user@db.example.com:5432/<db>?sslmode=verify-full"`. A failure at the TCP step means the rule is wrong. A failure at the certificate step means the trust store. A failure at the authentication step means the role.

## 3. Path of a request from the sandbox to PyPI

```
uv (in the MicroVM, user agent)
 │ 1. DNS "pypi.org"
 ▼
msb DNS proxy (Host side, outside the MicroVM)
 │ answers only declared names → address
 │ 2. TCP 443 leaves the MicroVM
 ▼
msb network filter (Host side)
 │ 3. TLS ENDS HERE: msb presents its own certificate.
 │    The VM trusts msb's CA through SSL_CERT_FILE / the system bundle.
 │    msb reads SNI and Host; allowed only if pypi.org:443 is in allowOutbound.
 │ 4. msb opens its own TLS session to pypi.org and checks its certificate
 │    (msb's trust store for this check is not documented).
 ▼
pypi.org (index). Wheels: files.pythonhosted.org, the same path with its own rule.
```

- **Not on this path:** the Daemon, the registry proxy, the GitHub token and the Claude token. PyPI needs no secret.
- **Who sees the clear text:** msb, on the Host side. The docs say that is the cost of TLS interception.
- **Python trust:** `pip` uses the system store and works. `uv` needs `SSL_CERT_FILE`, which msb sets. The docs did not check `uv sync`, only `uv pip install`. If `uv` reports `UnknownIssuer`, use `uv sync --tls-ca-store system`, or `export SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt`.

## 4. Where the GitHub token lives

1. The file `~/.config/la-boiste/github-token` on the Host. `la-boiste start` reads it.
2. msb keeps the real value. The docs say on the Host it is a macOS login-keychain item, `dev.microsandbox.managed-secret`.
3. The VM gets `GH_TOKEN=LB_PH_GH_TOKEN`, a placeholder.
4. msb swaps the placeholder for the real value only in the `Authorization` header of requests to `github.com`.

**Who can read it:** root in the VM cannot. The agent sees only the placeholder, but it can use the token against `github.com`, which the docs class as a host any account can use. On the Host, processes of your user can read the file and, after a keychain prompt, the item.

**Caveat:** git reads `$GH_TOKEN` from its environment. The docs do not say that this variable reaches a `la-boiste ssh` session. After `ssh`, check with `echo ${#GH_TOKEN}`. If it is empty, the docs give no workaround.

**After `start`** (again after each rebuild): `git config --global credential.https://github.com.helper '!f() { echo username=<your-github-login>; echo "password=$GH_TOKEN"; }; f'`.

## 5. What your request did not ask about

- **The Claude sign-in is in the VM.** The OAuth token sits in the volume `claude`, readable by the agent. "The token is not in the VM" holds for GitHub only.
- **The database password is in the VM** (`.pgpass`), for the reasons above.
- **The clone is a Host folder.** A `dir` volume is a folder at `~/.microsandbox/volumes/py-db_work/`. Do not run `git` or an editor on it from the Host: the docs warn that `.git/hooks` and `.git/config` can run code on the Host.
- **Preset 3 of the agent guide uses `PGPASSWORD` in `env`.** I did not copy that. The docs say `env` does not reliably reach a `la-boiste ssh` session.

## 6. Not verified

Nothing ran in a VM. Not checked: `uv sync`, the test run, a PostgreSQL login over TLS, `git push` with the token, that the clone survives `rebuild`, and whether the placeholder and `SSL_CERT_FILE` reach an SSH session.

---

## --- LOG ---

### Files read

- `$TMPDIR/lb-documentation-review/202612241144/round-3/personas/lukas.md`
- `repo/llms.txt`
- `repo/docs/agent-guide.md`
- `repo/docs/architecture.md`
- `repo/docs/sandbox/network-reference.md`
- `repo/docs/sandbox/network.md`
- `repo/docs/sandbox/secrets.md`
- `repo/docs/sandbox/reference.md`
- `repo/docs/security-model.md`
- `repo/internal/config/schema.cue` (lines 30–410)
- `repo/internal/config/boiste/mise/lang/python.cue`
- `repo/internal/config/boiste/mise/scm/github.cue`
- `repo/internal/config/boiste/mise/agentic/claude.cue`
- `repo/internal/config/boiste/mise/hosts/hosts.cue`
- Listings and CLI help only: the tree, `bin/lb --help`, `bin/lb check --help`.
- Not read: `docs/cli/commands.md`, `docs/configuration.md`, `docs/boiste-library.md`, `docs/cli/host-integration.md`, `docs/sandbox/how-to-work-on-a-project.md`, `docs/verification.md`, `agents/persona.md`.

### Hesitations, guesses and corrections

- `reference.md` says `env` does not reliably reach a `la-boiste ssh` session, while the agent guide's preset 3 relies on `PGPASSWORD` in `env`. I chose the `.pgpass` file instead.
- Whether PostgreSQL's TLS handshake passes through msb on 5432 is not documented. The docs only verify TLS non-interception on other ports in general. I concluded "probably", not "works".
- The exact pins (uv 0.14.0, Python 3.13.18) come from the docs' test runs. I did not confirm that mise offers them. This is a guess.
- `python.cue` says mise's `python` shim needs GitHub hosts at run time. The agent guide says `pip` needs only the index. I did not add the GitHub hosts, because `UV_PYTHON_DOWNLOADS=never` avoids the download. Unverified.
- `uv sync` is not run in the docs, only `uv pip install`. I did not confirm it.
- Whether the `GH_TOKEN` placeholder and `SSL_CERT_FILE` reach an `la-boiste ssh` session is marked "not known" in the docs. Flagged, not resolved.
- The first `Bash` call hit a classifier error because a hook rewrote a `grep` call. I used the `Read` tool for the remaining files.
- `agents/persona.md` is referenced by `personas/lukas.md` and I did not read it. Your request does not mention it, so I followed your request instead.
- `check` on the deliverable fails until the two `~/.config` files exist. I validated the schema on a copy with dummy files in `assist/lukas/check/`.
