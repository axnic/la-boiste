# Sandbox `pydb-uv`: Boistefile and database access

The Boistefile is at `assist/karim/Boistefile.cue`. `la-boiste check` gives 6 passed, 1 failed, 1 warning. `la-boiste plan` gives 3 to add, 1 to build. I did not run `start`: no VM here.

## Will the database access work?

**With `db.example.com` as written: no.** `example.com` is a reserved domain (RFC 2606) and will not resolve to your server. Replace it with the real hostname of the test database.

**With the real hostname, the network part should work.** The rule `db.example.com:5432` is a domain rule on a non-443 port. That turns strict mode off for the whole machine. With strict mode off, the filter allows the addresses that the name resolves to, on that port. msb cannot read names in non-HTTP TCP, so this is the only form that passes PostgreSQL. The repository verified this with a public PostgreSQL server (SSLRequest answered `N`, strict off). The same check failed with strict on.

**Not verified:** a full SQL login (authentication and queries) through the sandbox. Test it before you rely on it.

Points to decide:

1. **Strict mode off.** Any other name that shares the database's IP passes on ports other than 80 and 443. Alternative: an IP rule, `<ip>:5432`. It keeps strict mode on (verified with an IP on the public server). It breaks if the IP changes, and a private IP opens the local network (`check` warns).
2. **The password is in the VM.** A placeholder works only in HTTP headers, so it cannot authenticate to PostgreSQL. The file uses `PGPASSWORD: from: file:`, which copies the value into the environment of the sandbox. The agent and root can read it. Use a throwaway role for tests.
3. **TLS.** `PGSSLMODE` is `verify-full`. msb does not intercept port 5432, so the server presents its real certificate. This works if the certificate chains to a public CA. For a private CA, add the CA file as a mount (`{kind: "file", ...}`) and set `PGSSLROOTCERT`.
4. The database must be reachable from the Mac, because msb makes the connection from the Host.

## GitHub token and PyPI

- **Token.** The sandbox gets the placeholder `LB_PH_GH_TOKEN`. msb puts the real token in the HTTP headers sent to `github.com` and `api.github.com`. Root finds no real value. The placeholder does not limit what the agent does with it, so the agent can use the token on those hosts. Use a fine-grained token with Contents read and write on this repository only.
- **Private clone and push over HTTPS:** not verified with a fine-grained token. The repository verified it with a broad-scope token. Set a credential helper in the sandbox, as in the how-to page (step 4).
- **PyPI.** `pypi.org` and `files.pythonhosted.org` are both listed, as `pip` and `uv` need both.

## Before `start`

1. Create the GitHub token file. This is the Host command from the how-to page:
   `mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste`, then save the token to `~/.config/la-boiste/github-token` with `chmod 600`.
2. Create `~/.config/la-boiste/pg-test-password` with the test role's password.
3. Replace `db.example.com`, `PGUSER`, `PGDATABASE`, and the git name and email.
4. Decide the Python and uv versions. `"3.13"` and `"latest"` do not pin: use exact versions for a repeatable image.
5. Run `la-boiste check` until it has no `✗`, then `la-boiste plan`, then `la-boiste start`.
6. In the sandbox (`la-boiste ssh`): run `claude auth login`, and set the git credential helper.

## Limits

- Nothing here ran in a VM. `check` and `plan` only read the file.
- The GitHub and database steps depend on the verification notes in the repository, not on a test of this exact file.

--- LOG ---

Files read:

- `bin/lb` (wrapper script, to see the binary and its state directory)
- `repo/docs/configuration.md` (full)
- `repo/docs/agent-guide.md` (full)
- `repo/docs/getting-started.md` (first 2 KB preview only; the rest was not read)
- `repo/docs/boiste-library.md` (not read in the output; the helpers were read from the source instead)
- `repo/docs/sandbox/secrets.md` (excerpts from grep, plus the `In short` line)
- `repo/docs/sandbox/network.md` (excerpts from grep)
- `repo/docs/sandbox/network-reference.md` (grep, plus the lines for the test results and the PostgreSQL test)
- `repo/docs/security-model.md` (grep excerpts)
- `repo/docs/verification.md` (grep excerpts)
- `repo/docs/sandbox/how-to-work-on-a-project.md` (lines 58–83, the token steps)
- `repo/internal/config/boiste/boiste.cue`, `claude.cue`, `github.cue`, `mise.cue` (and the file header of the package)
- `repo/examples/secrets/Boistefile.cue` (first 80 lines)
- `repo/internal/config/schema.cue` (grep only)

Hesitations, guesses and corrections:

- The `tools` versions: `"3.13"` and `"latest"` do not pin, and the agent guide asks to pin. I kept them and flagged them.
- The database rule: I chose the domain rule because you asked for it. It turns strict mode off, so I also listed the IP-rule alternative.
- The database password: I first considered `secrets`. The docs say the placeholder works only in HTTP headers, so I used `from: file:` in `env`, and flagged that the value is readable in the VM.
- `sendTo` for the token: I added `api.github.com` next to `github.com`. The how-to page uses only `github.com`. Both are in `allowOutbound`, so `check` accepts it.
- `PGSSLMODE: verify-full`, `PGUSER`, `PGDATABASE`, and the git identity: guesses. The repository has no example for them, and I marked each one as a placeholder.
- The `check` result: 2 errors, both for missing Host files. I expected them and did not create the token or password files: they hold secrets, and they belong to you.
- `check` and `plan` may have written state under the `XDG_RUNTIME_DIR` that the wrapper sets (`round-4/state`). I did not inspect that folder.
- I did not verify the database login, the private GitHub clone with a fine-grained token, or the Claude Code sign-in. The answer states these as not verified.
