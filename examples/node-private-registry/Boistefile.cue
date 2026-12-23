// Private npm registry: the agent installs from your registry and never sees
// its token.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "private-npm"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: kind:   "dir"
	claude: kind: "dir"
}

// --- Sandbox -----------------------------------------------------------------

// The "default" registry replaces registry.npmjs.org: the product closes the
// public host and opens npm.example.com:443. The "token" is a source on the
// Host. The product makes a secret of it, with "sendTo" set to the host of the
// entry: the sandbox holds a placeholder, and msb puts the real value in the
// headers of the requests to that host only.
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(lang.node.pnpm & {
		#version: "24"
		#registries: corp: {
			url:     "https://npm.example.com/"
			host:    "npm.example.com"
			default: true
			token: env: "NPM_CORP_TOKEN"
		}
	}).#use &
{
	mounts: "/home/agent/work": volumes.work
}
