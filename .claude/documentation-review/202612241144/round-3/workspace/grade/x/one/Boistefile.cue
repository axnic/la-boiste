package lb
import "la-boiste.dev/boiste/mise"
name: "one"
volumes: {
	work: kind: "disk", size: "10G"
}
sandbox: mise.#Sandbox & {mounts: "/home/agent/work": volumes.work}
