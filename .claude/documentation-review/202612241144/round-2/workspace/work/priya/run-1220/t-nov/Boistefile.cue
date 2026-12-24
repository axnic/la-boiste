package lb
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)
name: "t-nov"
volumes: agents: {kind: "dir"}
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.agents}).#use & (agentic.codex & {#state: volumes.agents}).#use
