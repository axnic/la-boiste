// Spec of T4 (also used by T10): a managed image with no repository (DESIGN section 4.7).
image: managed: {
	runtimes: node: "24"
	tools: {jq: "1.7.1", ripgrep: "14.1.1"}
	harness: claude: "latest"
	packages: {tree: "latest", curl: "latest"}
	alias: ll: "ls -la"
	env: LB_INLINE: "inline-value"
	tasks: hello: {run: "echo hello-from-inline", description: "Print a marker"}
	shell: "zsh"
	ssh: knownHosts: ["github.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"]
	dotfiles: "~/.vimrc": {source: "files/vimrc", mode: "copy"}
	build: network: allow: "example.com": true
}
