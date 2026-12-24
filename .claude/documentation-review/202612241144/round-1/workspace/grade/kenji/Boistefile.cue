package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "gitea-python"

volumes: {
	work:   {kind: "dir"} // your clones, in ~/work of the sandbox
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

// Claude Code and Python with uv. No forge helper: the forge is Gitea, not GitHub.
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	// Strict mode stays on: the Gitea rule below is an IP rule, which works in both modes.
	strict: true

	// The name and email of the commits made in the sandbox. Replace them.
	#mise: git: {name: "Your Name", email: "you@example.com"}

	mounts: "/home/agent/work": volumes.work

	// Gitea on the home network, plain HTTP on port 3000. plan marks this rule as
	// opening the local network. Nothing else on the LAN is meant to be reachable.
	allowOutbound: "192.168.1.20:3000": true

	// The token is NOT in "secrets": msb only substitutes a secret in HTTPS headers
	// to a domain in "sendTo", and Gitea is an IP over plain HTTP. So the agent can read it.
	// Use a token that you can revoke, with the fewest scopes that work.
	env: GITEA_TOKEN: from: file: "~/.config/la-boiste/gitea-token"
}
