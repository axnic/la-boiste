// Quickstart: Claude Code in a sandbox. The README of the repository shows
// this file.

package lb

import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "quickstart"

// Only the declared volumes survive a rebuild.
volumes: {
	work: kind:   "dir" // your clones
	claude: kind: "dir" // sign-in and history of Claude Code
}

sandbox: {
	// Claude Code in the managed image. Its sign-in and history survive a rebuild.
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_claude.out

	// The managed image: the library writes its Dockerfile and the hosts that its
	// build needs. The build reaches only these hosts.
	(mise.#Image & _claude.#mise).out

	mounts: "/home/agent/work": volumes.work

	// Everything that is not listed is denied. GitHub is on HTTPS only (clone and
	// push over HTTPS): scm.github.outbounds adds port 22, which turns strict
	// mode off.
	allowOutbound: agentic.claude.outbounds & {"github.com:443": true, "api.github.com:443": true}
}
