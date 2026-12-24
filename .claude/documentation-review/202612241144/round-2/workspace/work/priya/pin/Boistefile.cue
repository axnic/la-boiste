package lb
import ("la-boiste.dev/boiste/mise/agentic"
 "la-boiste.dev/boiste/mise")
name: "pin"
volumes: claude: kind: "dir"
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude, #install: false}).#use & {
	#mise: harness: claude: npm: ["@anthropic-ai/claude-code@2.1.0"]
}
