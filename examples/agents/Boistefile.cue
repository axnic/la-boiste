// Agents: several harnesses in one sandbox. Each one keeps its sign-in and
// its history in its own volume.

package lb

import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "agents"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: kind:            "dir"
	claude: kind:          "dir"
	codex: kind:           "dir"
	gemini: kind:          "dir"
	copilot: kind:         "dir"
	opencode: kind:        "dir"
	"opencode-conf": kind: "dir"
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	// Each #use keeps the state of its harness in its volumes, and its "#mise"
	// adds the harness to the managed image.
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_codex: agentic.codex.#use & {#state: volumes.codex}
	_gemini: agentic.gemini.#use & {#state: volumes.gemini}
	_copilot: agentic.copilot.#use & {#state: volumes.copilot}
	_opencode: agentic.opencode.#use & {#state: volumes.opencode, #config: volumes["opencode-conf"]}
	_claude.out
	_codex.out
	_gemini.out
	_copilot.out
	_opencode.out

	// The managed image, with the five harnesses. The library closes the build
	// network to the hosts that the content needs.
	(mise.#Image & _claude.#mise & _codex.#mise & _gemini.#mise & _copilot.#mise & _opencode.#mise).out

	mounts: "/home/agent/work": volumes.work

	// Each harness needs the hosts of its provider.
	allowOutbound:
		agentic.claude.outbounds &
			agentic.codex.outbounds &
			agentic.gemini.outbounds &
			agentic.copilot.outbounds &
			agentic.opencode.outbounds
}
