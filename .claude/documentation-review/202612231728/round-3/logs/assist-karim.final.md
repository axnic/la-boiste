# La boiste sandbox for a Python (uv) project: Claude Code, private GitHub, PyPI, PostgreSQL

Files: `assist/karim/Boistefile.cue` (the only file written, besides this report). Nothing was started, no VM was created, and no token or password file was created on the Host.

## Answer

**Will the database access work?** The network path should work, but the full login is not verified. Three things decide it:

1. **The rule turns strict mode off for the whole sandbox.** `db.example.com:5432` is a domain rule on a port other than 443. The docs say such a rule turns strict mode off for the whole machine. A domain rule then opens the addresses the name resolves to, on any port, and any other name sharing one of those addresses passes too, on ports other than 80 and 443 (`docs/sandbox/network-reference.md#strict-mode`). `check` says so: `sandbox: strict is off, because of these rules: db.example.com:5432`. The docs verify a PostgreSQL `SSLRequest` to a public server with strict off; with strict on, the connection closes. A full SQL session is **not** tested.
   - **Better, if you know the database's fixed IP:** use an IP rule `<ip>:5432`. It keeps strict mode on, and the docs verify a PostgreSQL `SSLRequest` through an IP rule. I did not do this: I do not know the IP, and `db.example.com` is a placeholder.
2. **The password cannot be a secret placeholder.** A placeholder works only in HTTP headers (`docs/sandbox/secrets.md#constraints`). The PostgreSQL password goes in as a plain variable read from a Host file, so any process in the sandbox, the agent included, can read it. This is a limit of the tool. The GitHub token is the only real secret in this file.
3. **Outside the sandbox, the docs cannot settle it.** The database must accept connections from the Mac, because traffic leaves through msb on the Host; ask the DBA to allow the Host's address. If `db.example.com` resolves to a private address (VPN, corporate LAN), `plan` cannot mark it and the docs leave it unknown. TLS on 5432 is not intercepted (only 443 is), so the client sees the real certificate. `PGSSLMODE=require` works without a CA; `verify-full` needs the server's CA in the sandbox, which I did not set up.

I tested no connection: there is no VM here, and I did no network probe.

**Does `check` pass?** On the real file it fails only on the two Host files that do not exist yet (expected; I did not create them):

- `~/.config/la-boiste/github-token`
- `~/.config/la-boiste/pg-password`

On a copy with dummy files, `check` gives `7 passed, 1 warning, 1 skipped. python-uv-db can start.` The warning is the strict-off line above. `plan` on the copy shows the three additions, one build, `strict_hostnames = false`, and the allow list.

## The Boistefile

- Claude Code, with its sign-in in the `claude` volume; the project is cloned into `work` (`/home/agent/work`).
- Tools: `python: "3.13"`, `uv: "latest"`.
- Runtime allow list: the Claude Code hosts; `pypi.org` and `files.pythonhosted.org` (both needed by `pip` and `uv`); `github.com` and `release-assets.githubusercontent.com` on 443; `db.example.com:5432`.
- Build allow list: `mise.base`, `mise.tools` (Python and uv come from GitHub through mise), `mise.npm` (Claude Code).
- GitHub token: `secrets: GH_TOKEN` from a Host file, `sendTo: ["github.com"]`. The sandbox holds `LB_PH_GH_TOKEN`; the real token goes only into HTTP headers to github.com.
- PostgreSQL: `PGHOST`, `PGPORT`, `PGSSLMODE=require`, and `PGPASSWORD` from a Host file.

Next steps once `check` passes: create the two Host files, run `la-boiste plan`, then `la-boiste start`. In the sandbox, set the git credential helper from the project how-to once (a rebuild loses `~/.gitconfig`), then sign in to Claude Code.

## Choices and open points (please confirm)

- **Placeholders to replace:** `name` (`python-uv-db`), the git name and email (`Your Name`, `you@example.com`), `PGUSER` (`your_user`), `PGDATABASE` (`your_database`). I did not guess them.
- **Python `3.13` is not pinned** (the docs say a prefix does not pin a tool). Choose an exact Python and uv version, or accept `latest`.
- **Strict mode:** I kept the domain rule, as the docs' preset does. The IP rule above is the alternative that keeps strict mode on. Send me the database IP if it is fixed.
- **GitHub:** `github.com:443` only. Add `api.github.com:443`, and `sendTo` too, only if you use `gh`. The docs say a fine-grained token is not verified (their test used a broad token), so use one limited to this repository.
- **`PGSSLMODE=require`** works without a CA. Switch to `verify-full` once the server's CA is in the sandbox.

## Not verified (from the docs)

- A full PostgreSQL login through a domain rule (only `SSLRequest` is verified).
- A fine-grained GitHub token, and clone/push to a forge other than GitHub.
- Python builds from GitHub through mise: the docs say a closed build with python is not verified; I followed the documented build list.

--- LOG ---

Files read (under `repo/` unless stated):

- `docs/agent-guide.md` (full)
- `docs/sandbox/network-reference.md` (full)
- `docs/sandbox/secrets.md` (full)
- `docs/sandbox/how-to-work-on-a-project.md` (lines 1–121)
- `docs/boiste-library.md` (lines 1–160 and 360–420)
- `docs/configuration.md` (full)
- `docs/README.md` (full)
- `llms.txt` (head)
- `docs/verification.md` (grep of the network and PostgreSQL rows)
- `docs/sandbox/network.md` and `docs/sandbox/how-to-allow-a-domain.md` (grep for database and port rules)
- `internal/config/schema.cue` (grep and sections: `#Env`, `#Source`, `#Secrets`, `#Mounts`, `#Outbound`, `#Mise`)
- `bin/lb` (wrapper script) and `bin/lb --help`

Commands run: `bin/lb.real check` and `plan` in `assist/karim/` (check on the real file), and on a copy with dummy files (check and plan). Nothing was started. The copy was removed afterwards.

Hesitations, guesses and corrections:

1. The agent-guide preset 3 uses a domain rule `db.example.com:5432` with strict mode off. I kept it because I have no database IP, and the answer gives the IP rule as the alternative.
2. I put the PostgreSQL password in `env` from a Host file, not in `secrets`, because the docs say a placeholder works in HTTP headers only. It is readable in the sandbox. This follows the docs; I did not test it.
3. `tools: python "3.13"` is not a pin according to the trap table. I kept it and asked for an exact version rather than inventing one.
4. The git name and email are placeholders: your email is in my context but no name is, and the protocol says never to guess.
5. The `lb` wrapper sets `XDG_RUNTIME_DIR` to the repo's sibling `state` folder. I called `bin/lb.real` with `XDG_RUNTIME_DIR` pointed at a scratch folder in `assist/karim`, so nothing was written outside it. The scratch folder was removed.
6. `check` on the real file fails on the two missing Host files, as expected. The dummy-file copy was only for `check` and `plan`, and was removed. No token or password file was created on the Host.
7. That pip and uv need both `pypi.org` and `files.pythonhosted.org` comes from the docs ("verified"); I did not re-test it.
8. The strict-off consequences (`strict_hostnames = false`, a name sharing an address passes) come from the docs' description of the mode; I did not re-verify them.
9. I did not test the PostgreSQL connection at all: no VM, and no network probe of `db.example.com`.

The report is also saved at `out/assist/karim.md`, and the Boistefile at `assist/karim/Boistefile.cue`.
