package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "python-uv-pg"

volumes: {
	work:   {kind: "dir"} // the clone of the private repository; kept on rebuild
	claude: {kind: "dir"} // sign-in and history of Claude Code; kept on rebuild
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use & // python 3.13 + uv; opens pypi.org and files.pythonhosted.org
	scm.github.#use & // opens github.com:443 and api.github.com:443
{
	#mise: git: {
		name:  "Your Name"                  // placeholder: your commit identity
		email: "you@users.noreply.github.com" // placeholder: GitHub noreply address
	}

	mounts: "/home/agent/work": volumes.work

	allowOutbound: {
		"api.github.com:443":  false // gh is not used: close the product's rule
		"db.example.com:5432": true  // the test database: TCP, not 443
	}

	// The sandbox gets the placeholder LB_PH_GH_TOKEN. msb puts the real token
	// in the Authorization header, only for github.com.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true}
	}

	// libpq and psycopg read these. PGPASSWORD is NOT a placeholder: the agent
	// can read it. Use a database role with rights to the test schema only.
	env: {
		PGHOST:     "db.example.com"
		PGPORT:     "5432"
		PGSSLMODE:  "verify-full"
		PGSSLROOTCERT: "system" // libpq 16+: trust the system store; untested here
		PGPASSWORD: from: file: "~/.config/la-boiste/db-password"
		// uv must not download a Python at run time: that needs hosts that are not open.
		UV_PYTHON_DOWNLOADS: "never"
	}
}
