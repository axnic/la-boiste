// Agents: several harnesses in one sandbox. Each one keeps its sign-in and
// its history in its own volume.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "agents"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:            {kind: "dir"}
	claude:          {kind: "dir"}
	codex:           {kind: "dir"}
	gemini:          {kind: "dir"}
	copilot:         {kind: "dir"}
	opencode:        {kind: "dir"}
	"opencode-conf": {kind: "dir"}
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out
	(boiste.gemini.#use & {#state: volumes.gemini}).out
	(boiste.copilot.#use & {#state: volumes.copilot}).out
	(boiste.opencode.#use & {#state: volumes.opencode, #config: volumes["opencode-conf"]}).out

	image: from: mise: {
		harness: {claude: true, codex: true, gemini: true, copilot: true, opencode: true}
	}

	mounts: {
		"/home/agent/work": volumes.work
	}

	// Each harness needs the hosts of its provider.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		boiste.gemini.outbounds,
		boiste.copilot.outbounds,
		boiste.opencode.outbounds,
	])
}
