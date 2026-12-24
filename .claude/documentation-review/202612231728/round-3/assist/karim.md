# La boiste sandbox for a Python (uv) project: Claude Code, private GitHub, PyPI, PostgreSQL

Files: `assist/karim/Boistefile.cue` (the only file written, besides this report). Nothing was started, no VM was created, no token or password file was created on the Host.

## Answer

**Will the database access work?** The network path should work, but the full login is not verified. Three things decide it:

1. **The network rule forces strict mode off for the whole sandbox.** `db.example.com:5432` is a domain rule on a port other than 443. The docs say that such a rule turns strict mode off for the whole machine. Then a domain rule opens the addresses that the name resolves to, on any port, and any other name that shares one of those addresses passes too, on ports other than 80 and 443 (`docs/sandbox/network-reference.md#strict-mode`). `check` says so: `sandbox: strict is off, because of these rules: db.example.com:5432`. Verified in the docs: a PostgreSQL `SSLRequest` to a public server gets its answer with strict off, and the connection is closed with strict on. A full SQL session is **not** tested.
   - **Better if you know the database's fixed IP:** replace the domain rule by `<ip>:5432`. An IP rule keeps strict mode on. The docs verify a PostgreSQL `SSLRequest` through an IP rule. The `plan` then shows no `strict_hostnames = false`. I did not do this: I do not know the IP, and `db.example.com` is a placeholder.
2. **The password cannot be a secret placeholder.** A placeholder works in HTTP headers only (`docs/sandbox/secrets.md#constraints`). The PostgreSQL password goes in the sandbox as a plain variable (`PGPASSWORD` read from a Host file). Any process in the sandbox, including the agent, can read it. This is a limit, not a bug. The GitHub token is the only true secret of this file.
3. **Things outside the sandbox that the docs cannot settle:** the database server must accept connections from the Mac (the traffic leaves through msb on the Host, so ask the DBA to allow the Host's public address). If `db.example.com` resolves to a private address (VPN, corporate LAN), `plan` cannot mark it and the docs say it is unknown whether it works. TLS on port 5432 is not intercepted (only 443 is), so the client sees the real server certificate: `PGSSLMODE=require` works without a CA, but `verify-full` needs the server's CA in the sandbox, which I did not set up.

I did not test any connection: there is no VM here and no network check was done.

**Does `check` pass?** On the real file, `check` fails on the two Host files that do not exist yet (expected, I did not create them):

- `~/.config/la-boiste/github-token`
- `~/.config/la-boiste/pg-password`

On a copy with dummy files, `check` gives `7 passed, 1 warning, 1 skipped. python-uv-db can start.` The warning is the strict-off line above. `plan` on the copy shows 3 volumes and sandbox to add, one build, `strict_hostnames = false`, and the allow list.

## The Boistefile

`assist/karim/Boistefile.cue`, short version:

- Claude Code with its sign-in in the `claude` volume; project cloned in `work` (`/home/agent/work`).
- Tools: `python: "3.13"`, `uv: "latest"`.
- Runtime allow list: Claude Code hosts; `pypi.org` and `files.pythonhosted.org` (both needed by `pip` and `uv`); `github.com` and `release-assets.githubusercontent.com` on 443; `db.example.com:5432`.
- Build allow list: `mise.base`, `mise.tools` (Python and uv come from GitHub through mise), `mise.npm` (Claude Code).
- GitHub token: `secrets: GH_TOKEN` from the Host file, `sendTo: ["github.com"]`. The sandbox gets `LB_PH_GH_TOKEN`, the real token goes only into the HTTP headers to github.com.
- PostgreSQL: `PGHOST`, `PGPORT`, `PGSSLMODE=require`, `PGPASSWORD` from a Host file.

After `check` passes, the steps are: create the two Host files, run `la-boiste plan`, then `la-boiste start`. In the sandbox, run the git credential helper from the project how-to once (a rebuild loses `~/.gitconfig`), then sign in to Claude Code.

## Choices and open points (please confirm)

- **Placeholders you must replace:** `name` (`python-uv-db`), `git` name and email (`Your Name`, `you@example.com`), `PGUSER` (`your_user`), `PGDATABASE` (`your_database`). I did not guess them.
- **Python `3.13` is not pinned** (the docs say a prefix does not pin a tool). Choose an exact version, for example `3.13.x`, and an exact `uv` version, or accept `latest`.
- **Strict mode:** kept the domain rule, as the docs' preset does. The alternative is the IP rule above, which keeps strict mode on. Please give me the database IP if it is fixed.
- **GitHub:** `github.com:443` only. Add `api.github.com:443` to the list and to `sendTo` only if you use `gh`. The docs say that the fine-grained token is not verified (the test used a broad token); use a token limited to this repository.
- **`PGSSLMODE=require`:** chosen because it works without a CA. Use `verify-full` once the server's CA is in the sandbox.
- **Sign-in and hosts:** the Claude Code hosts come from the library (`api.anthropic.com`, `claude.ai`, `platform.claude.com`).

## Not verified (from the docs)

- A full PostgreSQL login through a domain rule (only `SSLRequest` is verified).
- A fine-grained GitHub token; a clone and push over HTTPS to a forge other than GitHub.
- Python builds from GitHub through mise (the docs say "not verified" for a closed build with python; I followed the documented build list).

--- LOG ---

Files read (all under `repo/` unless stated):

- `docs/agent-guide.md` (full: protocol, interview, catalog, presets, traps, output)
- `docs/sandbox/network-reference.md` (full: egress rules, strict mode, PostgreSQL verification, unknowns)
- `docs/sandbox/secrets.md` (full: placeholders, constraints, `env` vs `secrets`, sign-in)
- `docs/sandbox/how-to-work-on-a-project.md` (token steps, lines 1–121)
- `docs/boiste-library.md` (lines 1–160 and 360–420: patterns, forges, `claude`, build hosts, `#OnPort`)
- `docs/configuration.md` (full)
- `docs/README.md` (full)
- `llms.txt` (head)
- `docs/verification.md` (grep of the network and PostgreSQL rows)
- `docs/sandbox/network.md` and `docs/sandbox/how-to-allow-a-domain.md` (grep for database and port rules)
- `internal/config/schema.cue` (grep and sections: `#Env`, `#Source`, `#Secrets`, `#Mounts`, `#Outbound`, `#Mise`)
- `bin/lb` (wrapper script) and `bin/lb --help` (run in the context of `lb.real` with `check` and `plan`, see below)

Commands run: `bin/lb.real check` and `bin/lb.real plan` in `assist/karim/` (the real file: check only), and on a copy with dummy files (check and plan). Nothing was started. The copy was removed afterwards.

Hesitations, guesses and corrections:

1. The agent-guide preset 3 uses a domain rule `db.example.com:5432` with strict mode off; I kept it because I have no database IP, and I say so in the answer (IP rule as the alternative).
2. I put the PostgreSQL password in `env` from a Host file, not in `secrets`, because the docs say a placeholder works in HTTP headers only. It is readable in the sandbox. This was a decision on the docs, not a test.
3. `tools: python "3.13"` is not a pin according to the trap table; I kept it and asked for an exact version rather than inventing one.
4. The git name and email are placeholders: the user's email is in my context but no name, and the protocol says never to guess.
5. The `lb` wrapper sets `XDG_RUNTIME_DIR` to the repo's sibling `state` folder; I called `bin/lb.real` with `XDG_RUNTIME_DIR` pointed at a scratch folder in `assist/karim` so nothing was written outside it (this scratch folder was removed).
6. I first ran `check` on the real file, which fails on the two missing Host files (expected). The dummy-file test copy was only for `check` and `plan`, and was removed afterwards. No token or password file was created on the Host.
7. Pip and uv needing both `pypi.org` and `files.pythonhosted.org` is taken from the docs ("verified"), not re-tested here.
8. The `strict_hostnames = false` and "a name that shares an address passes" consequences are from the docs' description of strict-off mode; they are not re-verified.
9. I did not test the PostgreSQL connection at all (no VM, no network probe of `db.example.com`).
