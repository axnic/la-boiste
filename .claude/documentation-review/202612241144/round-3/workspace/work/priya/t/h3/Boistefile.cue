package lb
import "la-boiste.dev/boiste/mise"
name: "h"
volumes: c: kind: "dir"
sandbox: mise.#Sandbox & {
	#mise: harness: claude: {npm: ["@anthropic-ai/claude-code@2.0.0"], cmds: []}
}
