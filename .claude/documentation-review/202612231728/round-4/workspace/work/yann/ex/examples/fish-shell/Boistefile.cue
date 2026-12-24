// Login shell: fish, with an alias and a mise tool. Change "fish" to "bash" to compare.

package lb

name: "fish-sh"

sandbox: {
	image: from: mise: {
		shell: "fish"
		tools: jq: "latest"
		aliases: {ll: "ls -la", greet: "echo hello-from-alias"}
	}
	resources: {cpus: 2, memory: "2G"}
}
