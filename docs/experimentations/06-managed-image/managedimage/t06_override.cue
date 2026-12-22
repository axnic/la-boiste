// Spec of T6 (also used by T7): a repository and an override.
// The program adds repo.url (fake repository) at run time; T7 also sets
// another ripgrep version.
image: managed: {
	repo: ref: "main"
	override: {
		tools: ripgrep: *"14.1.0" | string
		env: EDITOR: "nano"
		alias: ll: "ls -l"
	}
	build: network: allow: "example.com": true
}
