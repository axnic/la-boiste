// Quickstart: Claude Code in a sandbox, with Go and golangci-lint. The README of
// the repository shows this file.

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
	// Go module cache and the "go install" binaries. A disk: its size is a limit
	// (10 GB). It is mounted on the whole GOPATH, so the module cache (pkg/mod) is inside it.
	gomod: {kind: "disk", size: "10G"}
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

	// Go 1.27.5, the version of go.mod of this repository. The module proxy and
	// the checksum database are opened by the product.
	(lang.go & {#version: "1.27.5"}).#use &
{
	// golangci-lint 2.16.0, the version of .mise.toml of this repository.
	#mise: tools: "golangci-lint": "2.16.0"

	mounts: {
		"/home/agent/work": volumes.work
		"/home/agent/go":   volumes.gomod
	}
}
