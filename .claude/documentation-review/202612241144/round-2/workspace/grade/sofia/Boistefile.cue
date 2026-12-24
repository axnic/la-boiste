package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "client-agents"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	scm.github.#use &
	lang.python.uv.#use &
{
	// Commit identity: placeholders, replace before `start`.
	#mise: git: {name: "Your Name", email: "you@example.com"}

	mounts: "/home/agent/work": volumes.work

	// Only the client repository is cloned: git needs github.com only.
	// scm.github.#use also opens api.github.com (gh, gists, issues): closed here.
	// The client API is the only extra host.
	allowOutbound: {
		"api.github.com:443": false
		"api.client-example.com:443": true
	}

	// The sandbox sees LB_PH_<NAME>, never the token or key. msb puts the real
	// value in the HTTP headers of requests to the host in sendTo, and nowhere else.
	secrets: {
		GH_TOKEN: {
			from: file: "~/.config/la-boiste/client-github-token"
			sendTo: {"github.com": true}
		}
		CLIENT_API_KEY: {
			from: file: "~/.config/la-boiste/client-api-key"
			sendTo: {"api.client-example.com": true}
		}
	}

	// uv uses the Python of mise and downloads none: no extra hosts at run time.
	env: UV_PYTHON_DOWNLOADS: "never"
}
