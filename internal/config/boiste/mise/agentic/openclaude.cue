package agentic

// OpenClaude (openclaude).
//
// OpenClaude uses the provider that you select. Add the outbounds of that
// provider.
openclaude: #Harness & {
	#harness: "openclaude"
	#npm:     ["@gitlawb/openclaude"]

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		env: {OPENCLAUDE_CONFIG_DIR: "/home/agent/.openclaude", ...}
		mounts: {
			"/home/agent/.openclaude": #state
			...
		}
		...
	}
}
