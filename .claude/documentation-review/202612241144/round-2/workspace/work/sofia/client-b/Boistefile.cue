// Client B: Claude Code and Codex on the private repository of the client.
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "client-b"

volumes: {
	work: kind:   "dir"
	claude: kind: "dir"
	codex: kind:  "dir"
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	scm.github.#use &
	lang.python.uv.#use &
{
	strict: true

	#mise: git: {name: "Sofia Lindqvist", email: "sofia@example.com"}

	secrets: {
		GH_TOKEN: {
			from: file:                "./github-token"
			sendTo: "github.com": true
		}
		CLIENT_B_API_KEY: {
			from: file:                         "./api-key"
			sendTo: "api.client-b-example.com": true
		}
	}

	mounts: "/home/agent/work": volumes.work
	env: UV_PYTHON_DOWNLOADS:   "never"

	allowOutbound: {
		"api.client-b-example.com:443": true
		// git over HTTPS needs github.com only; the agent does not use gh.
		"api.github.com:443": false
	}
}
