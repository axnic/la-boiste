# Python project (uv) with Claude Code, GitHub over HTTPS, PyPI, and db.example.com:5432

The Boistefile is at `$TMPDIR/lb-documentation-review/202612231728/round-2/assist/karim/Boistefile.cue`. `check` passes (7 passed, 1 warning) and `plan` shows 3 volumes/sandbox to add and 1 image to build. I did not start a VM.

## Answer

**Database access: probably the TCP connection works, but a full login is not verified.** Why:

- A domain rule on port 5432 needs strict mode off. With `strict` unset, la boiste turns it off by itself. `check` warns about it: `strict is off, because of these rules: db.example.com:5432`. The Boistefile sets `strict: false` on purpose so the choice is visible.
- The docs say the PostgreSQL `SSLRequest` got an answer with strict off (verified 2026-12-23, msb 0.8.5, public test server). The docs also say a full SQL session from a la boiste sandbox is **not tested**. So the database may answer, and your login and queries may still fail. Test it with a real login first.
- The sandbox image has no PostgreSQL client. `psycopg` from PyPI (bundles libpq) is enough for the tests.
- The password cannot be a secret placeholder: the placeholder only works in HTTP headers. So `PGPASSWORD` is in `env`, and the agent can read it. The file has a placeholder value: replace it with a test-only account, and do not commit the real password.
- Strict off has a cost: for a domain rule on a non-443 port, any service on the address that `db.example.com` resolved to, on port 5432, is reachable, with no name check.
- Better if the server has a stable IP: use an IP rule (`x.x.x.x:5432`). The docs say an IP rule gets the answer with strict on, so you keep strict mode on. I did not write it because I do not know the IP.
- If the database is on your local network (private IP), `check` warns about the local network. `db.example.com` gives no such warning, because `check` does not resolve names.
- Do not use `ssh -R` to reach the database from the Host: the docs say it does not work.

**GitHub (private repo):** the token is in `secrets` with `sendTo: ["github.com"]`. The token file must exist on the Host (`~/.config/la-boiste/github-token`, mode 600). In the sandbox, run the credential helper command from the "Give a token" section of `how-to-work-on-a-project.md`, then clone over HTTPS. Use a fine-grained token limited to the repo: the docs say a run with a fine-grained token is not verified yet. Do not add `github.com:22`: it turns strict mode off for no need.

**PyPI:** `pypi.org:443` and `files.pythonhosted.org:443` are both needed (verified for pip and uv). `uv python install` also needs `release-assets.githubusercontent.com:443`, which is listed.

**Python and uv:** pinned to `python 3.13.18` and `uv 0.14.0`, the versions the docs verified. A closed build with Python is **not verified**, so the build list has the three `boiste.mise` lists, and a build may fail.

**Claude Code:** `boiste.claude.#use` with its own volume `claude`. Its hosts are in `allowOutbound`.

## What you must do before `start`

1. Create the token file on the Host (see `how-to-work-on-a-project.md`).
2. Set your Git identity in `image.from.mise.git`, and the database user and password (or remove the `PG*` values and set them some other way).
3. Run `la-boiste check` and `la-boiste plan`, then `la-boiste start`.

--- LOG ---

Files read (under `/var/folders/.../round-2/repo` unless stated):
- `docs/getting-started.md` (first 2 KB only, the rest was truncated to a file I did not open)
- `docs/configuration.md`
- `docs/sandbox/network.md` (lines 30-70 and the protocol section)
- `docs/sandbox/network-reference.md` (strict mode section, test results, PostgreSQL line)
- `docs/sandbox/secrets.md` (lines 1-140: summary, secrets field, behaviour, constraints, limits)
- `docs/sandbox/how-to-work-on-a-project.md` (all)
- `docs/cli/host-integration.md` (grep, value sources)
- `docs/boiste-library.md` (first 60 lines, plus grep on pypi/uv lines)
- `docs/verification.md` (grep: Python, uv, PostgreSQL, strict mode rows)
- `docs/agent-guide.md` (grep: Preset 3 and Python lines only; I did not read the preset in full)
- `docs/sandbox/reference.md` (grep on the Python line only; I did not read the page)
- `docs/cli/troubleshooting.md` (grep: the uv section, lines 131-138)
- `docs/technical-choices.md`, `docs/security-model.md`, `docs/sandbox/how-to-allow-a-domain.md` (grep lines only)
- `internal/config/schema.cue` (lines 120-160, 255-330)
- `internal/config/boiste/claude.cue`, `internal/config/boiste/mise.cue`, `internal/config/boiste/github.cue` (grep)
- `examples/quickstart/Boistefile.cue`, `examples/daily-driver/Boistefile.cue`
- `examples/secrets/README.md` and `examples/secrets/Boistefile.cue` (grep only, lines 98-109)
- `bin/lb --help`, `lb check`, `lb plan` run on the new file in a temp folder (`HOME` set to a temp folder with a fake token file, so `check` can see the secret file)

Hesitations, guesses and corrections:
- Strict mode: the doc says the PostgreSQL SSLRequest works with strict off, but a full login is not tested. I answered "probably the connection works, login not verified" rather than "it works".
- Strict mode: I chose `strict: false` explicitly; `auto` would give the same result but hides the choice. Hesitated between explicit and auto.
- Password: the docs say the database password cannot be a placeholder, so it goes in `env`. I put a dummy value `change-me-test-only` in the file as a placeholder. I did not commit or store a real password.
- Pinned versions: I took `python 3.13.18` and `uv 0.14.0` from the verification notes, not from a pin policy. The docs say a prefix like `"3.13"` does not pin, so I used the full versions.
- Closed build with Python: the docs say it is not verified; I kept the three `boiste.mise` lists and flagged it, instead of asserting the build works.
- `uv python install` at runtime needs `release-assets.githubusercontent.com:443`, which I found in the docs (troubleshooting and reference.md). I did not confirm that `releases.astral.sh` is optional beyond what the docs say.
- Token: I used `github.com:443` only (no `api.github.com`), since the flow uses `git` over HTTPS, not `gh`. The docs say `gh` needs `api.github.com` in `sendTo` too.
- Git identity: I used placeholder `Your Name` / `you@example.com`, which I must replace; the docs say GitHub gives a noreply address.
- `image.build` vs `image.from`: I placed `build` next to `from` under `sandbox.image`, which matches the docs example in `how-to-work-on-a-project.md`.
- `check` needs the token file to exist, so I created a fake file in a temp `HOME`. The real file is not on this machine.
- The `database` line in `check`: the warning text names the rule, which I used as the reason. I did not test the database.
- Not done: I did not read `docs/sandbox/reference.md` or `docs/getting-started.md` in full, so a detail there (for example an env variable I did not see) could be missing.
