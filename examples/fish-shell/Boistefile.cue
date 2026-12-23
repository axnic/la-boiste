// Login shell: fish, with an alias and a mise tool. Change "fish" to "bash" to compare.

package lb

import "la-boiste.dev/boiste/mise"

name: "fish-sh"

sandbox: {
	(mise.#Image & {
		shell: "fish"
		tools: jq: "latest"
		aliases: {ll: "ls -la", greet: "echo hello-from-alias"}
	}).out
	resources: {cpus: 2, memory: "2G"}
}
