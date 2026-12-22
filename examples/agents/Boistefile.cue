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
	(boiste.#ClaudeCode & {#volume: volumes.claude}).out
	(boiste.#Codex & {#volume: volumes.codex}).out
	(boiste.#GeminiCLI & {#volume: volumes.gemini}).out
	(boiste.#CopilotCLI & {#volume: volumes.copilot}).out
	(boiste.#OpenCode & {#volume: volumes.opencode, #configVolume: volumes["opencode-conf"]}).out

	image: from: mise: {
		harness: ["claude", "codex", "gemini", "copilot", "opencode"]
	}

	mounts: {
		"/home/agent/work": volumes.work
	}

	// Each harness needs the hosts of its provider.
	allowOutbound: list.Concat([
		boiste.outbounds.Anthropic,
		boiste.outbounds.OpenAI,
		boiste.outbounds.Google,
		boiste.outbounds.GitHubCopilot,
		boiste.outbounds.OpenCode,
	])
}
