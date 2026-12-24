package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "home-automation"

volumes: {
	work: {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	#mise: git: {name: "Kenji Watanabe", email: "kenji@example.com"}

	mounts: "/home/agent/work": volumes.work

	// Gitea only: one address, one port. Not Home Assistant, not the NAS.
	allowOutbound: "192.168.1.20:3000": true

	env: {
		UV_PYTHON_DOWNLOADS: "never"
		// The agent can read this token.
		GITEA_TOKEN: from: file: "./gitea-token"
	}
}
