import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "build"
volumes: claude: {kind: "dir"}
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
{
	#mise: tools: node: "22"
}
