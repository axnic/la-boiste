// Agents: several harnesses in one sandbox. Each one keeps its sign-in and
// its history in its own volume.

package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/agentic"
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
	// Each #use installs its harness in the managed image and keeps its state
	// in its volumes.
	(agentic.claude.#use & {#state: volumes.claude}).out
	(agentic.codex.#use & {#state: volumes.codex}).out
	(agentic.gemini.#use & {#state: volumes.gemini}).out
	(agentic.copilot.#use & {#state: volumes.copilot}).out
	(agentic.opencode.#use & {#state: volumes.opencode, #config: volumes["opencode-conf"]}).out

	// A closed build: this list is the whole list. base: every image. npm:
	// the harnesses.
	image: build: allowOutbound: boiste.mise.base & boiste.mise.npm

	mounts: "/home/agent/work": volumes.work

	// Each harness needs the hosts of its provider.
	allowOutbound:
		agentic.claude.outbounds &
			agentic.codex.outbounds &
			agentic.gemini.outbounds &
			agentic.copilot.outbounds &
			agentic.opencode.outbounds
}
