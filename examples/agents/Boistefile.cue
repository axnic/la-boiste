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

// Each "#use" keeps the state of its harness in its volumes, opens its hosts
// and adds the harness to the managed image. The library closes the build
// network to the hosts that the content needs.
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	(agentic.gemini & {#state: volumes.gemini}).#use &
	(agentic.copilot & {#state: volumes.copilot}).#use &
	(agentic.opencode & {#state: volumes.opencode, #config: volumes["opencode-conf"]}).#use &
{
	mounts: "/home/agent/work": volumes.work
}
