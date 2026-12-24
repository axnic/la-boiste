package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "py-db"

volumes: {
	// The clone of the private repository. A named volume: it survives a rebuild.
	work: {kind: "dir"}
	// Claude Code sign-in and settings. Survives a rebuild.
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use & // HTTPS: github.com:443 and api.github.com:443
	(lang.python.uv & {#version: "3.13.18", #uv: "0.14.0"}).#use & // PyPI and files.pythonhosted.org
{
	// Replace both values before "start" (commit identity).
	#mise: git:{name: "Your Name", email: "you@example.com"}

	mounts: "/home/agent/work": volumes.work

	// GitHub token. The VM holds the placeholder LB_PH_GH_TOKEN; msb puts the real
	// value in the headers of requests to github.com only. Create the file first:
	// check fails until it exists.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true}
	}

	// PostgreSQL over TCP with TLS. A domain rule on port 5432 (not 443):
	// strict mode goes off for the whole machine. check warns about it.
	allowOutbound: {"db.example.com:5432": true}

	// libpq reads ~/.pgpass. A database password is not a placeholder (HTTP headers
	// only), so it is in the VM, readable by the agent. Use a role with few rights.
	// The file is owned by agent, mode 0600. The password cannot contain a
	// backslash or a double quote.
	files: "/home/agent/.pgpass": {
		content: "db.example.com:5432:*:{{user}}:{{password}}"
		values: {
			user: "your_db_user"
			password: from: file: "~/.config/la-boiste/db-password"
		}
		mode: "0600"
	}

	// Use the Python of mise, never a download by uv.
	env: UV_PYTHON_DOWNLOADS: "never"
}
