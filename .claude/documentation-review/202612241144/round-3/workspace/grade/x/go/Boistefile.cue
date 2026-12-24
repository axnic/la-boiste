package lb
import "la-boiste.dev/boiste/mise"
name: "go"
sandbox: mise.#Sandbox & {#mise: tools: {go: "latest", node: "latest"}}
