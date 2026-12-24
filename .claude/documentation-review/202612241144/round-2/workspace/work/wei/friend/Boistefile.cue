// Quickstart: Claude Code in a sandbox. The README of the repository shows
// this file.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "quickstart"

// Only the declared volumes survive a rebuild.
volumes: {
	work: kind:   "dir" // your clones
	claude: kind: "dir" // sign-in and history of Claude Code
	gomod: {kind: "disk", size: "10G"} // Go module cache
}

// The managed image (mise.#Sandbox) and the products: each "#use" adds its hosts
// to the network and its part to the image. Everything that is not listed is
// denied, and the build reaches only the hosts that its content needs.
sandbox: mise.#Sandbox &

	// Claude Code. Expected, not verified: its sign-in and history survive a
	// rebuild. If it asks you to sign in again, do it again.
	(agentic.claude & {#state: volumes.claude}).#use &

	// GitHub on HTTPS only (clone and push over HTTPS). SSH needs
	// "#ssh: true", which turns strict mode off.
	scm.github.#use &
	lang.go.#use &
{
	allowOutbound: "pkg.go.dev:443": true
	#mise: tools: "golangci-lint": "latest"
	mounts: "/home/agent/work": volumes.work
	mounts: "/home/agent/go/pkg/mod": volumes.gomod
}
