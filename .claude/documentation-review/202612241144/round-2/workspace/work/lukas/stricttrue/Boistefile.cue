package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "pyproject"

volumes: {
	work:   {kind: "dir"} // the clone
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
	scm.github.#use &
{
	#mise: git: {name: "Lukas Becker", email: "lukas@example.com"}

	mounts: "/home/agent/work": volumes.work

	// PostgreSQL. Turns the strict mode of the filter off.
	allowOutbound: "db.example.com:5432": true
	strict: true

	// The agent can read this one: use an account with few rights.
	env: PGPASSWORD: from: file: "./db-password"
	env: UV_PYTHON_DOWNLOADS: "never"

	secrets: GH_TOKEN: {
		from: file: "./github-token"
		sendTo: {"github.com": true}
	}
}
