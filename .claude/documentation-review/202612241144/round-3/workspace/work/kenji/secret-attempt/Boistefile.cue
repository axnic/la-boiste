// Home automation: Claude Code + Python (uv). Variant: Gitea on the LAN, token readable by the agent.
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "homeauto-secret"

volumes: {
	work: {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	strict: true
	#mise: git: {name: "Kenji", email: "kenji@example.com"}
	mounts: "/home/agent/work": volumes.work
	env: UV_PYTHON_DOWNLOADS: "never"
	secrets: GITEA_TOKEN: {from: file: "./gitea-token", sendTo: "192.168.1.20": true}
	allowOutbound: "192.168.1.20:3000": true
}
