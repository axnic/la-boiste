// Quickstart: Claude Code in a sandbox.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "quickstart"

// --- Volumes -----------------------------------------------------------------

// Only the declared volumes survive a rebuild.
volumes: {
	work:   {kind: "dir"} // your clones
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	// Claude Code in the managed image. Its sign-in and history survive a rebuild.
	(boiste.claude.#use & {#state: volumes.claude}).out

	mounts: {
		"/home/agent/work": volumes.work
	}

	// Everything that is not listed is denied.
	allowOutbound: list.Concat([boiste.claude.outbounds, [
		"github.com",
	]])
}
