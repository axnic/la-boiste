package lb
import ("la-boiste.dev/boiste/mise/agentic"
 "la-boiste.dev/boiste/mise"
 "la-boiste.dev/boiste/mise/lang")
name: "chez"
volumes: claude: kind: "dir"
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & lang.node.#use & {
	#mise: dotfiles: {repository: "https://github.com/priya/dotfiles", ref: "v1"}
}
