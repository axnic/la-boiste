// Proposed change of examples/quickstart/Boistefile.cue (not applied).
// Adds Go 1.26, golangci-lint 2.16.0 and a 10 GB disk for the Go module cache.
// Port 8080 is NOT here: the CLI has no field to publish a port. See the answer.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "quickstart"
ports: [8080]

// Only the declared volumes survive a rebuild.
volumes: {
	work: kind:   "dir" // your clones
	claude: kind: "dir" // sign-in and history of Claude Code
	// Go module cache. A new volume: the existing ones are not touched.
	gomod: {kind: "disk", size: "10G"}
}

sandbox: mise.#Sandbox &

	// Claude Code. Expected, not verified: its sign-in and history survive a
	// rebuild. If it asks you to sign in again, do it again.
	(agentic.claude & {#state: volumes.claude}).#use &

	// GitHub on HTTPS only (clone and push over HTTPS). SSH needs
	// "#ssh: true", which turns strict mode off.
	scm.github.#use &

	// Go 1.26 (mise "go"), with its module proxy and checksum database.
	(lang.go & {#version: "1.26"}).#use &
{
	// golangci-lint, pinned as in the repository (.mise.toml).
	#mise: tools: {"golangci-lint": "2.16.0"}

	mounts: {
		"/home/agent/work":       volumes.work
		"/home/agent/go/pkg/mod": volumes.gomod
	}
}
