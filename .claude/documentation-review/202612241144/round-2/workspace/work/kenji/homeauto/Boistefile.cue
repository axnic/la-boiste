package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "homeauto"

volumes: {
	work: kind:   "dir" // clone of the project
	claude: kind: "dir" // sign-in and history of Claude Code
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	#mise: git: {name: "Kenji Watanabe", email: "kenji@example.com"}

	mounts: "/home/agent/work": volumes.work

	env: {
		UV_PYTHON_DOWNLOADS: "never"
		// A secret cannot go to the local network: the agent can read this token.
		GITEA_TOKEN: from: file: "./gitea-token"
	}

	// Gitea only. Home Assistant and the NAS stay closed.
	allowOutbound: "192.168.1.20:3000": true
}
