package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "gitea-secret-ip"

volumes: {
	work:   kind: "dir"
	claude: kind: "dir"
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	strict: true
	mounts: "/home/agent/work": volumes.work
	env: UV_PYTHON_DOWNLOADS: "never"
	allowOutbound: "192.168.1.20:3000": true
	secrets: GITEA_TOKEN: {
		from: file: "./gitea-token"
		sendTo: "192.168.1.20": true
	}
}
