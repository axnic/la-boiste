// Quickstart: Claude Code in a sandbox. The README of the repository shows
// this file.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

// In the sandbox ("la-boiste ssh"), clone your project into ~/work, then run "claude".
// A private repository or a push needs a token (docs/tutorials/private-repository.md).
// GitHub and the Claude hosts accept data for any account (docs/security/limits.md).

name: "quickstart"

// Only the declared volumes survive a rebuild.
volumes: {
	work: {kind: "dir"}   // your clones
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

// The managed image (mise.#Sandbox) and the products: each "#use" adds its hosts
// to the network and its part to the image. Everything that is not listed is
// denied, and the build reaches only the hosts that its content needs.
sandbox: mise.#Sandbox &

	// Claude Code. Its sign-in and history are in the volume. If it asks you to
	// sign in again, do it.
	(agentic.claude & {#state: volumes.claude}).#use &

	// GitHub on HTTPS only (clone and push over HTTPS). SSH needs
	// "#ssh: true", which turns strict mode off.
	scm.github.#use &
{
	mounts: "/home/agent/work": volumes.work
}
