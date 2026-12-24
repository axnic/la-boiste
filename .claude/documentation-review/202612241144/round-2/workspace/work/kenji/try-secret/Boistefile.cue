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
	}

	secrets: GITEA_TOKEN: {from: file: "./gitea-token", sendTo: "192.168.1.20": true}
	allowOutbound: "192.168.1.20:3000": true
}
