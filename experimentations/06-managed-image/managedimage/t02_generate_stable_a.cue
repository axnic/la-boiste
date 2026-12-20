// Spec A of T2. Same values as t02_generate_stable_b.cue, keys in another order.
image: managed: {
	tools: {jq: "1.7.1", ripgrep: "14.1.1", claude: "2.1.352"}
	runtimes: node: "24"
	env: {B: "2", A: "1"}
	alias: {ll: "ls -la", k: "kubectl"}
	packages: {tree: "latest", file: "latest"}
	tasks: {b: run: "echo b", a: run: "echo a"}
	build: secrets: LB_TOKEN: from: env: "LB_MI_T2"
}
