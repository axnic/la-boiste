// Spec of T8: the build network allows example.com only. example.org is not
// declared. shell is here only because a managed block with build alone is
// ambiguous for the schema (see DESIGN).
image: managed: {
	shell: "zsh"
	build: network: allow: "example.com": true
}
