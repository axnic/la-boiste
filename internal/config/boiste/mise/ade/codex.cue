package ade

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/preset"
)

// The Codex app (SSH connection). It starts "codex" of the sandbox, so this
// preset is the harness "agentic.codex": the same state, hosts and install.
// https://developers.openai.com/codex/remote-connections
// Use: (ade.codex & {#state: volumes.codex}).#use
codex: preset.#Preset & {
	#state: _
	_s:     #state
	#use:   (agentic.codex & {#state: _s}).#use
}
