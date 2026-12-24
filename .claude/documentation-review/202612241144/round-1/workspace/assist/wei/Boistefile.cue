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
	// Go module cache. A "disk" has a fixed size: changing it later means
	// removing the volume (see docs/sandbox/reference.md#volume-lifetime).
	gomod: {kind: "disk", size: "10G"}
}

// The managed image (mise.#Sandbox) and the products: each "#use" adds its hosts
// to the network and its part to the image. Everything that is not listed is
// denied, and the build reaches only the hosts that its content needs.
//
// Port 8080 of the sandbox is not a field of this file: la boiste has no port
// publishing. In a terminal of the Mac, keep this command running, then open
// http://localhost:8080 in the browser of the Mac:
//
//	la-boiste ssh quickstart -L 8080:localhost:8080
sandbox: mise.#Sandbox &

	// Claude Code. Expected, not verified: its sign-in and history survive a
	// rebuild. If it asks you to sign in again, do it again.
	(agentic.claude & {#state: volumes.claude}).#use &

	// GitHub on HTTPS only (clone and push over HTTPS). SSH needs
	// "#ssh: true", which turns strict mode off.
	scm.github.#use &

	// Go 1.26. Opens proxy.golang.org and sum.golang.org (module downloads).
	(lang.go & {#version: "1.26"}).#use &
{
	#mise: {
		// golangci-lint: the version of .mise.toml in the la boiste repository.
		tools: {"golangci-lint": "2.16.0"}
	}

	mounts: {
		"/home/agent/work": volumes.work
		// GOPATH is /home/agent/go by default: the module cache is in pkg/mod.
		"/home/agent/go": volumes.gomod
	}
}
