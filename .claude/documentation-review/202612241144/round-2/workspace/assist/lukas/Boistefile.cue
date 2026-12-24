// Python project (uv): Claude Code, a private GitHub repository over HTTPS,
// PyPI for the packages, and a remote PostgreSQL server for the tests.
// Derived from preset 3 of docs/agent-guide.md and examples/python-client.

package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "python-db"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use & // api.anthropic.com, claude.ai, platform.claude.com
	scm.github.#use & // github.com:443, api.github.com:443 (HTTPS only)
	lang.python.uv.#use & // pypi.org, files.pythonhosted.org; python and uv from mise (defaults: 3.13, latest)
{
	// Commit identity. Replace the placeholders before `start`.
	#mise: git: {
		name:  "Your Name"
		email: "you@example.com"
	}

	mounts: "/home/agent/work": volumes.work

	// The sandbox gets the placeholder LB_PH_GH_TOKEN. msb puts the real token
	// in the Authorization header of requests to github.com only. Token: one
	// fine-grained token, one repository, Contents read and write.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true}
	}

	// The database. A domain rule on a port other than 443 turns strict mode
	// off for the whole sandbox (check warns). Alternative with strict mode on:
	// an IP rule "<ip>:5432": true, then libpq hostaddr=<ip> host=db.example.com.
	allowOutbound: "db.example.com:5432": true

	// A database password cannot be a placeholder (secrets work in HTTP
	// headers only), so it is a plain value in the sandbox. The agent can read
	// it: use a role with rights on the test database only.
	env: {
		PGPASSWORD:          from: file: "~/.config/la-boiste/db-password"
		PGHOST:              "db.example.com"
		PGPORT:              "5432"
		PGSSLMODE:           "verify-full"
		UV_PYTHON_DOWNLOADS: "never" // uv uses the mise Python; downloads need more hosts
	}
}
