package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "idtest"
volumes: claude: kind: "dir"
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
	#mise: git: {name: "Daniel Okafor", email: "daniel@example.com"}
}
