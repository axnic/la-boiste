# Answer

## Boistefile

Written to `$TMPDIR/lb-documentation-review/202612231728/round-1/assist/karim/work/Boistefile.cue`. `check` passes (1 warning: strict mode off, expected). `plan` shows 3 to add, 1 to build.

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "python-db"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out

	image: from: mise: {
		tools: {python: "3.13", uv: "latest"}
		git: {name: "Your Name", email: "you@example.com"} // replace before start
	}

	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
	])

	mounts: {
		"/home/agent/work": volumes.work
	}

	env: {
		PGHOST: "db.example.com"
		PGPORT: "5432"
		PGPASSWORD: from: file: "~/.config/la-boiste/pg-password" // in the VM: readable by the agent
	}

	secrets: {
		GH_TOKEN: {
			from: file: "~/.config/la-boiste/github-token" // on the Host; the VM gets LB_PH_GH_TOKEN
			sendTo: ["github.com"]
		}
	}

	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: [
			"github.com",
			"pypi.org",
			"files.pythonhosted.org",
			"release-assets.githubusercontent.com",
		]}).out,
		["db.example.com:5432"], // a domain rule on 5432: strict mode goes off for this sandbox
	])
}
```

Before `start`, create the two files on the Host (`github-token`, `pg-password`) with `chmod 600`, and replace the git name and email.

## Will the database access work?

Probably the connection, not verified end to end. Here is why.

- The rule `db.example.com:5432` is a domain rule on a port other than 443. The docs say such a rule needs strict mode off (`network-reference.md#strict-mode`). The default is auto, so msb turns strict mode off for the whole sandbox. `check` says so.
- With strict off, the docs verified only the PostgreSQL `SSLRequest` on a public server (EBI, `hh-pgsql-public.ebi.ac.uk`): the server answered `N`. That proves the TCP path and the protocol start. It does not prove your server, and no full SQL login was tested. I could not test either: no VM here.
- PostgreSQL TLS on 5432 is not intercepted (msb only intercepts 443), so `psql` and drivers see the real certificate. The msb CA is not involved.
- The password cannot be a `secrets` placeholder: PostgreSQL does not send HTTP headers, so the placeholder would reach the server raw and fail. The password therefore sits in the VM as `PGPASSWORD`. The agent can read it.
- The cost of strict off: any name that shares an address with `db.example.com` can also reach port 5432 on that address. The docs call this the security cost.

If you want strict mode on, use an IP rule (`<ip>:5432`) instead. Resolve the IP yourself on the Host. It can change. A private IP opens the local network, and `check` warns. Strict mode is then on, and the database rule works in both modes.

## Other points

- GitHub: the token is a placeholder in the VM (`LB_PH_GH_TOKEN`). The real value goes to `github.com` only. Clone and push over HTTPS are verified with a broad-scope token. A fine-grained token is not verified yet (`how-to-work-on-a-project.md`). The credential helper step is manual, and `~/.gitconfig` is not in a volume, so it is lost on rebuild.
- PyPI: `pypi.org` and `files.pythonhosted.org` on 443, verified for `pip` and `uv`. `uv python install` also needs `release-assets.githubusercontent.com` (included).
- Defaults I chose and you may change: Python `3.13`, `uv: "latest"` (the docs say pin both), git identity placeholders, `sendTo` only `github.com` (add `api.github.com` if you use `gh`).

---

--- LOG ---

Files read (under the repo, `$TMPDIR/lb-documentation-review/202612231728/round-1/repo/`):
- docs/sandbox/network-reference.md (full)
- docs/sandbox/secrets.md (summary, `secrets` field, placeholders, host files; sign-in section not read)
- docs/configuration.md (full)
- docs/sandbox/reference.md (grep only: Python/uv line 129; image and budget not read in full)
- docs/sandbox/how-to-work-on-a-project.md (full)
- docs/agent-guide.md (protocol, interview, infer, presets 3, traps, output)
- docs/verification.md (grep only: network, PostgreSQL, Python rows)
- docs/security-model.md (grep only: strict mode rows)
- docs/cli/commands.md (grep only: check strict warning, plan)
- docs/cli/troubleshooting.md (uv lines 120-125)
- docs/boiste-library.md (grep only: `#use`, `#OnPort`)
- docs/cli/host-integration.md (headings only; value sources not read)
- internal/config/schema.cue (full)
- internal/config/boiste/claude.cue, github.cue, mise.cue, boiste.cue (OnPort section)
- examples/secrets/Boistefile.cue, examples/secrets/README.md (grep), examples/daily-driver/Boistefile.cue
- internal/runtime/msb/config.go (grep: `LB_PH_` placeholder)
- bin/lb --help
- Offline run: `bin/lb --config Boistefile.cue check` and `plan`, in the work folder (no `start`)

Hesitations, guesses, corrections:
- The docs say `la-boiste`, the binary is `lb`: I used `lb`.
- The agent guide "Preset 3" shows `Result: 7 passed, 1 warning, 1 skipped`: I did not rely on it, I ran `check` myself. My output matched those numbers.
- Initially I thought `secrets` keys might not be env var names: the secrets doc says the key is the variable name and the placeholder is `LB_PH_<NAME>`. Verified in code and examples: `GH_TOKEN` holds `LB_PH_GH_TOKEN`. No correction needed.
- Guess: the DB password. A placeholder cannot carry it (not HTTP), so I chose `env` from a file. The doc does not say how the agent user reads a root-owned file mount, so I did not choose a file mount.
- Guess: Python `3.13` and `uv: "latest"`, the docs want exact pins. Flagged in the answer.
- Guess: git identity placeholders. The user did not give a name or email.
- Guess: `sendTo` only `github.com`, not `api.github.com`, since no `gh` was requested.
- Guess: DB access works at network level. Only the EBI test is verified, not `db.example.com` and no login. Stated as not verified.
- Created dummy files `secrets/github-token` and `secrets/pg-password` (content `x`) in the work folder only so that `check` could pass. Not real credentials; replace them on the Host.
- Did not resolve `db.example.com` or make any network call.
