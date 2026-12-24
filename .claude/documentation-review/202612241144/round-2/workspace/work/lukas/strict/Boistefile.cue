// Python (uv) project, Claude Code, private GitHub repo, remote PostgreSQL.
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "lukas-py"

volumes: {
	work:   {kind: "dir"} // the clone, survives a rebuild
	claude: {kind: "dir"} // sign-in of Claude Code
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use &
	lang.python.uv.#use &
{
	#mise: git: {name: "Lukas Becker", email: "lukas@example.com"}

	mounts: "/home/agent/work": volumes.work

	// Domain rule on 5432: strict mode goes off for the sandbox.
	strict: true
	allowOutbound: "db.example.com:5432": true

	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: {"github.com": true}
	}

	env: {
		UV_PYTHON_DOWNLOADS: "never"
		// Readable by the agent: use a test account with few rights.
		PGPASSWORD: from: file: "./db-password"
	}
}
