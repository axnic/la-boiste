// Spec B of T2. Same values as t02_generate_stable_a.cue, keys in another order.
image: managed: {
	build: secrets: LB_TOKEN: from: env: "LB_MI_T2"
	tasks: {a: run: "echo a", b: run: "echo b"}
	packages: {file: "latest", tree: "latest"}
	alias: {k: "kubectl", ll: "ls -la"}
	env: {A: "1", B: "2"}
	runtimes: node: "24"
	tools: {claude: "2.1.352", ripgrep: "14.1.1", jq: "1.7.1"}
}
