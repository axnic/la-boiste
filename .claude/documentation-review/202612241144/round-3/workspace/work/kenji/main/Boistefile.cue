// Home automation: Claude Code + Python (uv). No forge, no token in the sandbox.
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "homeauto"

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
}
