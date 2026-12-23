// Quickstart: Claude Code in a sandbox. The README of the repository shows
// this file.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "quickstart"

// Only the declared volumes survive a rebuild.
volumes: {
	work:   {kind: "dir"} // your clones
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	// Claude Code in the managed image. Its sign-in and history survive a rebuild.
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work

	// Everything that is not listed is denied. GitHub is on HTTPS only (clone and
	// push over HTTPS): boiste.github.outbounds adds port 22, which turns strict
	// mode off.
	allowOutbound: list.Concat([boiste.claude.outbounds, ["github.com:443", "api.github.com:443"]])

	// The build of the image reaches only these hosts. Without this list, it
	// reaches the whole public Internet.
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
