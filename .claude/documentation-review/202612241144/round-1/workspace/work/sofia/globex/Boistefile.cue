// Globex: Claude Code and Codex, Python with uv, one private GitHub repository, one API key.
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "globex"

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
	#mise: git: {name: "Sofia Lindqvist", email: "sofia@example.com"}

	strict: true

	secrets: {
		GH_TOKEN: {
			from: file:           "./secrets/github-token"
			sendTo: "github.com": true
		}
		GLOBEX_API_KEY: {
			from: file:                       "./secrets/api-key"
			sendTo: "api.globex-example.com": true
		}
	}

	mounts: "/home/agent/work": volumes.work

	allowOutbound: {
		"api.globex-example.com:443": true
		"api.github.com:443":         false // only gh needs it
	}
}
