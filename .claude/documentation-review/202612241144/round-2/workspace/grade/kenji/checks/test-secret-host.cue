package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "gitea-secret-host"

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
	allowOutbound: "gitea.home.lan:3000": true
	secrets: GITEA_TOKEN: {
		from: file: "./gitea-token"
		sendTo: "gitea.home.lan": true
	}
}
