package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "lukas-py"

volumes: {
	work: kind:   "dir" // the clone
	claude: kind: "dir" // sign-in and history of Claude Code
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use &
	lang.python.uv.#use &
{
	#mise: git: {name: "Lukas Becker", email: "lukas@example.com"}

	strict: true
	mounts: "/home/agent/work": volumes.work

	// TCP that is not on 443: turns the strict mode off for the whole sandbox.
	allowOutbound: "db.example.com:5432": true

	secrets: GH_TOKEN: {
		from: file: "./github-token"
		sendTo: "github.com": true
	}

	env: {
		UV_PYTHON_DOWNLOADS: "never"
		// Readable by the agent: a placeholder works in HTTP headers only.
		PGPASSWORD: from: file: "./db-password"
	}
}
