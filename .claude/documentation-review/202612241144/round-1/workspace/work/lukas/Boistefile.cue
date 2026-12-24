// Python (uv) project with a remote PostgreSQL database.
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "pydb"

volumes: {
	work: {kind:   "dir"} // the clone
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use &
	lang.python.uv.#use &
{
	#mise: git: {name: "Lukas Becker", email: "lukas@example.com"}

	mounts: "/home/agent/work": volumes.work

	// Domain rule on 5432: turns strict mode off for the whole sandbox.
	allowOutbound: "db.example.com:5432": true

	// msb puts the real token in the HTTP headers to github.com only.
	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: "github.com": true
	}

	// Not HTTP, so no placeholder: the agent can read it.
	env: PGPASSWORD: from: file: "./db-password"
}
